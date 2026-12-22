package resolver

import (
	"encoding/json"
	"fmt"
)

func alertsTableFromMetadata(meta json.RawMessage, deviceTypeKey string) map[string]string {
	if len(meta) == 0 {
		return map[string]string{}
	}
	var root struct {
		Enums struct {
			AlertsByDeviceType map[string]map[string]string `json:"AlertsByDeviceType"`
		} `json:"enums"`
	}
	if err := json.Unmarshal(meta, &root); err != nil {
		return map[string]string{}
	}
	if root.Enums.AlertsByDeviceType == nil {
		return map[string]string{}
	}
	table, ok := root.Enums.AlertsByDeviceType[deviceTypeKey]
	if !ok || table == nil {
		return map[string]string{}
	}
	return table
}

func lookupAlertName(table map[string]string, code int) (name string, known bool) {
	key := fmt.Sprintf("%d", code)
	name, ok := table[key]
	if !ok || name == "" {
		return unknownAlertName(code), false
	}
	return name, true
}

func unknownAlertName(code int) string {
	return fmt.Sprintf("unknown:%d", code)
}