package poller

import "testing"

func TestParseTelemetryResponse(t *testing.T) {
	t.Parallel()
	body := []byte(`{
	  "data": {
	    "columnNamesByDeviceType": {
	      "u": ["DeviceType","UtcTimestampNs","DeviceId","ActiveAlerts"]
	    },
	    "values": [["u",1691192352000000000,"ut-mock-1",[82,79]]]
	  },
	  "metadata": {"enums":{"AlertsByDeviceType":{"u":{"82":"software_update_reboot_pending"}}}}
	}`)
	batch, err := parseTelemetryResponse(body)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Rows) != 1 {
		t.Fatalf("rows: %d", len(batch.Rows))
	}
	row := batch.Rows[0]
	if row.DeviceID != "ut-mock-1" || row.DeviceTypeKey != "u" {
		t.Fatalf("row: %+v", row)
	}
	if len(row.ActiveAlertCodes) != 2 || row.ActiveAlertCodes[0] != 82 {
		t.Fatalf("alerts: %v", row.ActiveAlertCodes)
	}
	if len(row.Metadata) == 0 || len(batch.Metadata) == 0 {
		t.Fatal("metadata missing")
	}
}