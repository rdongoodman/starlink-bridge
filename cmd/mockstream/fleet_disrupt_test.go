package main

import (
	"testing"
	"time"
)

func TestFleetDisruptPhases(t *testing.T) {
	t.Parallel()
	id := fleetDeviceID(1)
	ov := &fleetOverrides{
		disruptPhase: map[string]int{id: 1},
	}

	omit, _ := fleetRowState(1, 0, id, ov)
	if !omit {
		t.Fatal("phase 1 silent: expected omit")
	}

	ov.disruptPhase[id] = 2
	var alerts []int
	omit, alerts = fleetRowState(1, 0, id, ov)
	if omit || len(alerts) != 1 || alerts[0] != 82 {
		t.Fatalf("phase 2 alert: omit=%v alerts=%v", omit, alerts)
	}

	ov.disruptPhase[id] = 3
	omit, alerts = fleetRowState(1, 0, id, ov)
	if omit || len(alerts) != 0 {
		t.Fatalf("phase 3 resolved: omit=%v alerts=%v", omit, alerts)
	}
}

func TestFleetControllerAdvanceDisrupt(t *testing.T) {
	t.Parallel()
	c := newFleetController(time.Minute)
	c.advanceDisrupt()
	c.mu.Lock()
	ph := c.disruptPhase[fleetDeviceID(1)]
	c.mu.Unlock()
	if ph != 1 {
		t.Fatalf("expected phase 1 after first advance, got %d", ph)
	}
}