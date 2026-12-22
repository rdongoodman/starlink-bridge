package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChaosFleetAlert(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "fleet"})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.routes()
	target := fleetDeviceID(100)

	req := httptest.NewRequest(http.MethodPost, chaosPath, bytes.NewBufferString(
		`{"action":"alert","device_id":"`+target+`"}`,
	))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("chaos status: %d %s", rec.Code, rec.Body.String())
	}
	var resp map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp["device_id"] != target || resp["action"] != "alert" {
		t.Fatalf("resp: %v", resp)
	}

	out := postBatch(t, h, `{"maxLingerMs":0}`, "")
	found := false
	for _, v := range out["data"].(map[string]any)["values"].([]any) {
		row := v.([]any)
		if row[2].(string) != target {
			continue
		}
		found = true
		alerts := row[3].([]any)
		if len(alerts) == 0 || codeInt(alerts[0]) != 82 {
			t.Fatalf("expected forced alert on %s", target)
		}
	}
	if !found {
		t.Fatalf("device %s missing from batch", target)
	}
}

func TestChaosRequiresFleet(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "normal"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, chaosPath, bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", rec.Code)
	}
}