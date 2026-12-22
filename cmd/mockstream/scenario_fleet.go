package main

import "fmt"

const (
	fleetTotal       = 250
	fleetHealthyEnd  = 220
	fleetAlertStart  = 221
	fleetAlertEnd    = 240
	fleetSilentStart = 241
	fleetSilentEnd   = 250
	fleetSilentPolls = 2
)

func fleetBatch(seq int) []any {
	rows := make([]any, 0, fleetTotal)
	for n := 1; n <= fleetTotal; n++ {
		if n >= fleetSilentStart && n <= fleetSilentEnd && seq >= fleetSilentPolls {
			continue
		}
		id := fmt.Sprintf("ut-fleet-%03d", n)
		rows = append(rows, utRowDevice(id, fleetActiveAlerts(n)))
	}
	return rows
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