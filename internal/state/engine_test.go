package state

import (
	"testing"
	"time"

	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
)

func testEngine(cfg Config) (*Engine, *time.Time) {
	t0 := time.Date(2025, 6, 1, 12, 0, 0, 0, time.UTC)
	now := t0
	e := NewEngine(cfg)
	e.clock = func() time.Time { return now }
	return e, &now
}

func row(dev string, codes []int, at time.Time) poller.ParsedRow {
	return poller.ParsedRow{
		DeviceTypeKey:    "u",
		DeviceID:         dev,
		UtcTimestampNs:   at.UnixNano(),
		ActiveAlertCodes: codes,
	}
}

func resolved(dev string, codes []int, name string) resolver.Result {
	var alerts []resolver.ResolvedAlert
	for _, c := range codes {
		alerts = append(alerts, resolver.ResolvedAlert{
			DeviceTypeKey: "u",
			DeviceID:      dev,
			AlertCode:     c,
			AlertName:     name,
			Known:         true,
		})
	}
	return resolver.Result{Alerts: alerts}
}

func TestScenarioNormalOpenAfterDebounce(t *testing.T) {
	t.Parallel()
	e, now := testEngine(DefaultConfig())
	dev := "ut-mock-scenario-1"
	at := *now

	batch := poller.ParsedBatch{FetchedAt: at, Rows: []poller.ParsedRow{row(dev, []int{82}, at)}}
	evs, err := e.ProcessPoll(batch, resolved(dev, []int{82}, "software_update_reboot_pending"))
	if err != nil || len(evs) != 0 {
		t.Fatalf("poll1: evs=%v err=%v", evs, err)
	}
	*now = now.Add(15 * time.Second)
	batch.FetchedAt = *now
	evs, err = e.ProcessPoll(batch, resolved(dev, []int{82}, "software_update_reboot_pending"))
	if err != nil || len(evs) != 1 || evs[0].EventType != EventAlertOpened {
		t.Fatalf("poll2: %+v err=%v", evs, err)
	}
}

func TestScenarioFlapSuppressed(t *testing.T) {
	t.Parallel()
	e, now := testEngine(DefaultConfig())
	dev := "ut-mock-scenario-1"

	poll := func(codes []int) ([]Event, error) {
		at := *now
		batch := poller.ParsedBatch{FetchedAt: at, Rows: []poller.ParsedRow{row(dev, codes, at)}}
		var res resolver.Result
		if len(codes) > 0 {
			res = resolved(dev, codes, "software_update_reboot_pending")
		}
		evs, err := e.ProcessPoll(batch, res)
		*now = now.Add(15 * time.Second)
		return evs, err
	}

	if _, err := poll([]int{82}); err != nil {
		t.Fatal(err)
	}
	if _, err := poll([]int{82}); err != nil {
		t.Fatal(err)
	}
	if _, err := poll(nil); err != nil {
		t.Fatal(err)
	}
	evs, err := poll(nil)
	if err != nil {
		t.Fatal(err)
	}
	cleared := 0
	for _, ev := range evs {
		if ev.EventType == EventAlertCleared {
			cleared++
		}
	}
	if cleared != 1 {
		t.Fatalf("expected one cleared on second absent poll, got %#v", evs)
	}
}

func TestScenarioBlackoutNoClear(t *testing.T) {
	t.Parallel()
	e, now := testEngine(DefaultConfig())
	dev := "ut-mock-scenario-1"

	for i := 0; i < 2; i++ {
		at := *now
		_, err := e.ProcessPoll(
			poller.ParsedBatch{FetchedAt: at, Rows: []poller.ParsedRow{row(dev, []int{82}, at)}},
			resolved(dev, []int{82}, "software_update_reboot_pending"),
		)
		if err != nil {
			t.Fatal(err)
		}
		*now = now.Add(15 * time.Second)
	}

	at := *now
	evs, err := e.ProcessPoll(poller.ParsedBatch{FetchedAt: at, Rows: nil}, resolver.Result{})
	if err != nil {
		t.Fatal(err)
	}
	for _, ev := range evs {
		if ev.EventType == EventAlertCleared {
			t.Fatalf("blackout must not clear: %+v", ev)
		}
	}
}

func TestScenarioBlackoutTerminalSilent(t *testing.T) {
	t.Parallel()
	cfg := DefaultConfig()
	cfg.SilenceTimeout = 2 * time.Second
	e, now := testEngine(cfg)
	dev := "ut-mock-scenario-1"

	at := *now
	_, err := e.ProcessPoll(
		poller.ParsedBatch{FetchedAt: at, Rows: []poller.ParsedRow{row(dev, []int{82}, at)}},
		resolved(dev, []int{82}, "software_update_reboot_pending"),
	)
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(3 * time.Second)
	evs, err := e.ProcessPoll(poller.ParsedBatch{FetchedAt: *now}, resolver.Result{})
	if err != nil {
		t.Fatal(err)
	}
	silent := 0
	for _, ev := range evs {
		if ev.EventType == EventTerminalSilent {
			silent++
		}
		if ev.EventType == EventAlertCleared {
			t.Fatal("silence is not mass clear")
		}
	}
	if silent != 1 {
		t.Fatalf("expected terminal.silent, got %#v", evs)
	}
}

func TestScenarioEnumRemap(t *testing.T) {
	t.Parallel()
	e, now := testEngine(Config{FlapOpenPolls: 1, FlapClearPolls: 2, SilenceTimeout: time.Minute})
	dev := "ut-mock-scenario-1"
	at := *now

	_, err := e.ProcessPoll(
		poller.ParsedBatch{FetchedAt: at, Rows: []poller.ParsedRow{row(dev, []int{79}, at)}},
		resolver.Result{Alerts: []resolver.ResolvedAlert{{
			DeviceTypeKey: "u", DeviceID: dev, AlertCode: 79, AlertName: "name_a", Known: true,
		}}},
	)
	if err != nil {
		t.Fatal(err)
	}

	*now = now.Add(15 * time.Second)
	evs, err := e.ProcessPoll(
		poller.ParsedBatch{FetchedAt: *now, Rows: []poller.ParsedRow{row(dev, []int{79}, *now)}},
		resolver.Result{
			Alerts: []resolver.ResolvedAlert{{
				DeviceTypeKey: "u", DeviceID: dev, AlertCode: 79, AlertName: "name_b", Known: true,
			}},
			Remaps: []resolver.AlertRemap{{
				DeviceTypeKey: "u", DeviceID: dev, AlertCode: 79, OldName: "name_a", NewName: "name_b", Known: true,
			}},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	var cleared, opened int
	for _, ev := range evs {
		switch ev.EventType {
		case EventAlertCleared:
			cleared++
			if ev.AlertName != "name_a" {
				t.Fatalf("cleared name: %s", ev.AlertName)
			}
		case EventAlertOpened:
			opened++
			if ev.AlertName != "name_b" {
				t.Fatalf("opened name: %s", ev.AlertName)
			}
		}
	}
	if cleared != 1 || opened != 1 {
		t.Fatalf("remap events: cleared=%d opened=%d all=%#v", cleared, opened, evs)
	}
}