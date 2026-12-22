package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	telemetryPath = "/api/public/v2/telemetry-stream"
	tokenPath     = "/api/auth/connect/token"
)

type pollRequest struct {
	BatchSize   *int `json:"batchSize"`
	MaxLingerMs *int `json:"maxLingerMs"`
}

type server struct {
	cfg    config
	engine *scenarioEngine
	fleet  *fleetController
	mu     sync.Mutex
}

func newServer(cfg config) (*server, error) {
	kind, err := parseScenario(cfg.Scenario)
	if err != nil {
		return nil, err
	}
	s := &server{cfg: cfg, engine: newScenarioEngine(kind)}
	if kind == scenarioFleet {
		s.fleet = newFleetController(cfg.DisruptInterval)
	}
	return s, nil
}

func (s *server) runBackground(ctx context.Context) {
	if s.fleet != nil {
		go s.fleet.runDisrupt(ctx)
	}
}

func (s *server) nextBatch() ([]any, map[string]map[string]string) {
	if s.fleet != nil {
		return s.fleet.poll()
	}
	return s.engine.next()
}

func (s *server) handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost || r.URL.Path != telemetryPath {
		http.NotFound(w, r)
		return
	}
	if s.cfg.RequireBearer && !bearerOK(r.Header.Get("Authorization")) {
		http.Error(w, "missing or invalid bearer token", http.StatusUnauthorized)
		return
	}

	var req pollRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	linger := 15000
	if req.MaxLingerMs != nil {
		linger = *req.MaxLingerMs
	}
	if linger > 65000 {
		linger = 65000
	}
	if linger > 0 {
		t := time.NewTimer(time.Duration(linger) * time.Millisecond)
		select {
		case <-r.Context().Done():
			t.Stop()
			return
		case <-t.C:
		}
	}

	s.mu.Lock()
	values, alerts := s.nextBatch()
	s.mu.Unlock()

	resp := map[string]any{
		"data": map[string]any{
			"columnNamesByDeviceType": map[string]any{"u": utColumnNames},
			"values":                  values,
		},
		"metadata": map[string]any{
			"enums": map[string]any{
				"DeviceType":         map[string]string{"u": "UserTerminal"},
				"AlertsByDeviceType": alerts,
			},
		},
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.Error("encode response", "err", err)
	}
}

func bearerOK(auth string) bool {
	if !strings.HasPrefix(auth, "Bearer ") {
		return false
	}
	return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer ")) != ""
}

func tokenStubHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"access_token": "mockstream-dev-token",
		"expires_in":   900,
	})
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(telemetryPath, s.handler)
	mux.HandleFunc(tokenPath, tokenStubHandler)
	mux.HandleFunc(chaosPath, s.chaosHandler)
	return mux
}