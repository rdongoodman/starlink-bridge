package main

import "time"

const mockDeviceID = "ut-mock-scenario-1"

var utColumnNames = []string{
	"DeviceType",
	"UtcTimestampNs",
	"DeviceId",
	"ActiveAlerts",
}

func utRow(active []int) []any {
	return utRowDevice(mockDeviceID, active)
}

func utRowDevice(deviceID string, active []int) []any {
	codes := make([]any, len(active))
	for i, c := range active {
		codes[i] = c
	}
	return []any{
		"u",
		time.Now().UnixNano(),
		deviceID,
		codes,
	}
}