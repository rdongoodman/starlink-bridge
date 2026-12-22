package main

import "fmt"

type scenarioKind string

const (
	scenarioNormal    scenarioKind = "normal"
	scenarioFlap      scenarioKind = "flap"
	scenarioBlackout  scenarioKind = "blackout"
	scenarioEnumRemap scenarioKind = "enum_remap"
	scenarioFleet     scenarioKind = "fleet"
)

func parseScenario(name string) (scenarioKind, error) {
	switch scenarioKind(name) {
	case scenarioNormal, scenarioFlap, scenarioBlackout, scenarioEnumRemap, scenarioFleet:
		return scenarioKind(name), nil
	default:
		return "", fmt.Errorf("unknown scenario %q", name)
	}
}

type scenarioEngine struct {
	kind scenarioKind
	seq  int
}

func newScenarioEngine(kind scenarioKind) *scenarioEngine {
	return &scenarioEngine{kind: kind}
}

func (e *scenarioEngine) next() (values []any, alertsByDevice map[string]map[string]string) {
	defer func() { e.seq++ }()

	alertsByDevice = baseAlertsEnum(e.kind, e.seq)

	switch e.kind {
	case scenarioNormal:
		return []any{utRow([]int{82})}, alertsByDevice
	case scenarioFlap:
		if e.seq%2 == 0 {
			return []any{utRow([]int{82})}, alertsByDevice
		}
		return []any{utRow(nil)}, alertsByDevice
	case scenarioBlackout:
		if e.seq%5 < 2 {
			return []any{utRow([]int{82})}, alertsByDevice
		}
		return []any{}, alertsByDevice
	case scenarioEnumRemap:
		return []any{utRow([]int{79})}, alertsByDevice
	case scenarioFleet:
		return fleetBatch(e.seq, nil), fleetAlertsEnum()
	default:
		return []any{utRow([]int{82})}, alertsByDevice
	}
}

func baseAlertsEnum(kind scenarioKind, seq int) map[string]map[string]string {
	u := map[string]string{
		"82": "software_update_reboot_pending",
	}
	if kind == scenarioEnumRemap {
		u["79"] = "software_update_reboot_pending"
		if seq >= 3 {
			u["79"] = "software_update_reboot_pending_v2"
		}
	}
	return map[string]map[string]string{"u": u}
}