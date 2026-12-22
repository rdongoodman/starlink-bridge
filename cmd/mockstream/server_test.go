package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func postBatch(t *testing.T, h http.Handler, body string, auth string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, telemetryPath, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if auth != "" {
		req.Header.Set("Authorization", auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d body %s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestScenarioNormal(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "normal"})
	if err != nil {
		t.Fatal(err)
	}
	out := postBatch(t, srv.routes(), `{"maxLingerMs":0}`, "")
	assertEnvelope(t, out)
	values := out["data"].(map[string]any)["values"].([]any)
	if len(values) != 1 {
		t.Fatalf("rows: %d", len(values))
	}
}

func TestScenarioFlapAlternates(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "flap"})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.routes()
	a := activeCodes(t, postBatch(t, h, `{"maxLingerMs":0}`, ""))
	b := activeCodes(t, postBatch(t, h, `{"maxLingerMs":0}`, ""))
	if len(a) == 0 && len(b) == 0 {
		t.Fatal("expected flap")
	}
	if (len(a) > 0) == (len(b) > 0) {
		t.Fatalf("flap did not alternate: %v %v", a, b)
	}
}

func TestScenarioBlackoutEmptyBatch(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "blackout"})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.routes()
	postBatch(t, h, `{"maxLingerMs":0}`, "")
	postBatch(t, h, `{"maxLingerMs":0}`, "")
	out := postBatch(t, h, `{"maxLingerMs":0}`, "")
	values := out["data"].(map[string]any)["values"].([]any)
	if len(values) != 0 {
		t.Fatalf("expected blackout rows, got %d", len(values))
	}
}

func TestScenarioEnumRemap(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "enum_remap"})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.routes()
	for i := 0; i < 3; i++ {
		postBatch(t, h, `{"maxLingerMs":0}`, "")
	}
	out := postBatch(t, h, `{"maxLingerMs":0}`, "")
	meta := out["metadata"].(map[string]any)["enums"].(map[string]any)
	byType := meta["AlertsByDeviceType"].(map[string]any)["u"].(map[string]any)
	if byType["79"] != "software_update_reboot_pending_v2" {
		t.Fatalf("remap name: %v", byType["79"])
	}
}

func TestBearerRequired(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "normal", RequireBearer: true})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, telemetryPath, bytes.NewBufferString(`{"maxLingerMs":0}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status: %d", rec.Code)
	}
	out := postBatch(t, srv.routes(), `{"maxLingerMs":0}`, "Bearer test-token")
	assertEnvelope(t, out)
}

func assertEnvelope(t *testing.T, out map[string]any) {
	t.Helper()
	data, ok := out["data"].(map[string]any)
	if !ok {
		t.Fatal("missing data")
	}
	if _, ok := data["columnNamesByDeviceType"]; !ok {
		t.Fatal("missing columnNamesByDeviceType")
	}
	if _, ok := data["values"]; !ok {
		t.Fatal("missing values")
	}
	meta, ok := out["metadata"].(map[string]any)
	if !ok {
		t.Fatal("missing metadata")
	}
	enums, ok := meta["enums"].(map[string]any)
	if !ok {
		t.Fatal("missing enums")
	}
	if _, ok := enums["AlertsByDeviceType"]; !ok {
		t.Fatal("missing AlertsByDeviceType")
	}
}

func activeCodes(t *testing.T, out map[string]any) []any {
	t.Helper()
	values := out["data"].(map[string]any)["values"].([]any)
	if len(values) == 0 {
		return nil
	}
	row := values[0].([]any)
	alerts := row[3].([]any)
	return alerts
}