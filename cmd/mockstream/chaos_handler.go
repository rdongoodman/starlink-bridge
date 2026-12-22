package main

import (
	"encoding/json"
	"io"
	"net/http"
)

const chaosPath = "/chaos"

type chaosRequest struct {
	Action   string `json:"action"`
	DeviceID string `json:"device_id"`
}

func (s *server) chaosHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.fleet == nil {
		http.Error(w, "chaos requires fleet scenario", http.StatusBadRequest)
		return
	}
	var req chaosRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil && err != io.EOF {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	id, action := s.fleet.applyChaos(req.Action, req.DeviceID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"device_id": id,
		"action":    action,
	})
}