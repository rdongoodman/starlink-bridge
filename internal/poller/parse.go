package poller

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
)

func parseTelemetryResponse(body []byte) (ParsedBatch, error) {
	var raw struct {
		Data struct {
			ColumnNamesByDeviceType map[string][]string `json:"columnNamesByDeviceType"`
			Values                  []json.RawMessage   `json:"values"`
		} `json:"data"`
		Metadata json.RawMessage `json:"metadata"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return ParsedBatch{}, fmt.Errorf("poller: decode telemetry: %w", err)
	}

	batch := ParsedBatch{Metadata: raw.Metadata}
	for _, rowRaw := range raw.Data.Values {
		var row []json.RawMessage
		if err := json.Unmarshal(rowRaw, &row); err != nil {
			return ParsedBatch{}, fmt.Errorf("poller: decode row: %w", err)
		}
		if len(row) == 0 {
			continue
		}
		var deviceType string
		if err := json.Unmarshal(row[0], &deviceType); err != nil {
			return ParsedBatch{}, fmt.Errorf("poller: device type key: %w", err)
		}
		cols := raw.Data.ColumnNamesByDeviceType[deviceType]
		parsed, err := parseDeviceRow(deviceType, cols, row, raw.Metadata)
		if err != nil {
			return ParsedBatch{}, err
		}
		batch.Rows = append(batch.Rows, parsed)
	}
	return batch, nil
}

func parseDeviceRow(deviceType string, cols []string, row []json.RawMessage, metadata json.RawMessage) (ParsedRow, error) {
	idx := func(name string) int {
		for i, c := range cols {
			if c == name {
				return i
			}
		}
		return -1
	}

	out := ParsedRow{DeviceTypeKey: deviceType, Metadata: metadata}

	if i := idx("DeviceId"); i >= 0 && i < len(row) {
		if err := json.Unmarshal(row[i], &out.DeviceID); err != nil {
			return ParsedRow{}, fmt.Errorf("poller: DeviceId: %w", err)
		}
	}
	if i := idx("UtcTimestampNs"); i >= 0 && i < len(row) {
		if err := json.Unmarshal(row[i], &out.UtcTimestampNs); err != nil {
			return ParsedRow{}, fmt.Errorf("poller: UtcTimestampNs: %w", err)
		}
	}

	alertIdx := idx("ActiveAlerts")
	if alertIdx < 0 {
		alertIdx = idx("ActiveAlert")
	}
	if alertIdx < 0 {
		slog.Warn("poller: missing ActiveAlerts column", "device_type", deviceType)
		out.ActiveAlertCodes = nil
		return out, nil
	}
	if alertIdx >= len(row) {
		return out, nil
	}
	codes, err := parseAlertCodes(row[alertIdx])
	if err != nil {
		return ParsedRow{}, err
	}
	out.ActiveAlertCodes = codes
	return out, nil
}

func parseAlertCodes(raw json.RawMessage) ([]int, error) {
	var arr []any
	if err := json.Unmarshal(raw, &arr); err != nil {
		return nil, fmt.Errorf("poller: ActiveAlerts: %w", err)
	}
	out := make([]int, 0, len(arr))
	for _, v := range arr {
		switch n := v.(type) {
		case float64:
			out = append(out, int(n))
		case json.Number:
			i, err := strconv.Atoi(n.String())
			if err != nil {
				return nil, err
			}
			out = append(out, i)
		default:
			return nil, fmt.Errorf("poller: unexpected alert code type %T", v)
		}
	}
	return out, nil
}