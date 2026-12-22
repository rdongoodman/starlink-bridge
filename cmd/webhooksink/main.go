// webhooksink is a local Discord webhook stand-in for E2E verification (no secrets).
package main

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"os"
	"sync/atomic"
)

var posts atomic.Int32

func main() {
	addr := "127.0.0.1:9999"
	if v := os.Getenv("WEBHOOKSINK_LISTEN_ADDR"); v != "" {
		addr = v
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/status", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"posts": posts.Load()})
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method", http.StatusMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read", http.StatusBadRequest)
			return
		}
		posts.Add(1)
		slog.Info("webhook received", "bytes", len(body), "posts", posts.Load())
		w.WriteHeader(http.StatusNoContent)
	})

	slog.Info("webhooksink listening", "addr", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		slog.Error("listen", "err", err)
		os.Exit(1)
	}
}