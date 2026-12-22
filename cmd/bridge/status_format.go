package main

import (
	"fmt"
	"strings"
	"time"

	"starlink-bridge/internal/resolver"
)

func groupAlerts(resolved resolver.Result) map[string][]resolver.ResolvedAlert {
	out := make(map[string][]resolver.ResolvedAlert)
	for _, a := range resolved.Alerts {
		out[a.DeviceID] = append(out[a.DeviceID], a)
	}
	return out
}

func codesFromAlerts(alerts []resolver.ResolvedAlert) []int {
	out := make([]int, 0, len(alerts))
	for _, a := range alerts {
		out = append(out, a.AlertCode)
	}
	return out
}

func unixOrBatch(ns int64, fallback time.Time) time.Time {
	if ns > 0 {
		return time.Unix(0, ns).UTC()
	}
	return fallback
}

func formatActive(alerts []resolver.ResolvedAlert) string {
	parts := make([]string, 0, len(alerts))
	for _, a := range alerts {
		parts = append(parts, fmt.Sprintf("%s (%d) known=%t", a.AlertName, a.AlertCode, a.Known))
	}
	return strings.Join(parts, "; ")
}

func formatCodes(codes []int) string {
	if len(codes) == 0 {
		return "none"
	}
	parts := make([]string, len(codes))
	for i, c := range codes {
		parts[i] = fmt.Sprintf("%d", c)
	}
	return strings.Join(parts, ",")
}