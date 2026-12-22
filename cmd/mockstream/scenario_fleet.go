package main

import "fmt"

const (
	fleetTotal       = 840
	fleetHealthyEnd  = 740
	fleetAlertStart  = 741
	fleetAlertEnd    = 807
	fleetSilentStart = 808
	fleetSilentEnd   = 840
	fleetSilentPolls = 2
)

func fleetDeviceID(n int) string {
	return fmt.Sprintf("ut-fleet-%04d", n)
}

func fleetBatch(seq int, ov *fleetOverrides) []any {
	rows := make([]any, 0, fleetTotal)
	for n := 1; n <= fleetTotal; n++ {
		id := fleetDeviceID(n)
		omit, alerts := fleetRowState(n, seq, id, ov)
		if omit {
			continue
		}
		rows = append(rows, utRowDevice(id, alerts))
	}
	return rows
}

func fleetRowState(n, seq int, id string, ov *fleetOverrides) (omit bool, alerts []int) {
	alerts = fleetActiveAlerts(n)
	if n >= fleetSilentStart && n <= fleetSilentEnd && seq >= fleetSilentPolls {
		omit = true
	}
	if ov != nil {
		if ov.chaos[id] == "silent" {
			omit = true
		}
		if ov.chaos[id] == "alert" {
			omit = false
			alerts = []int{82}
		}
		if ph, ok := ov.disruptPhase[id]; ok {
			switch ph % 4 {
			case 0, 3:
				omit = false
				if ov.chaos[id] != "alert" {
					alerts = nil
				}
			case 1:
				omit = true
			case 2:
				omit = false
				alerts = []int{82}
			}
		}
	}
	return omit, alerts
}

func fleetActiveAlerts(n int) []int {
	if n < fleetAlertStart || n > fleetAlertEnd {
		return nil
	}
	if n >= fleetAlertEnd-1 {
		return []int{999}
	}
	return []int{82}
}

func fleetAlertsEnum() map[string]map[string]string {
	return map[string]map[string]string{
		"u": {"82": "software_update_reboot_pending"},
	}
}