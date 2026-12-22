package main

import (
	"bytes"
	"embed"
	"html/template"
	"net/http"
)

//go:embed status.html
var statusHTML embed.FS

type statusPage struct {
	tmpl *template.Template
}

type statusView struct {
	Health         string
	HealthClass    string
	LastPoll       string
	TrackedDishes  int
	ActiveAlerts   int
	DLQDepth       int
	Dishes         []dishView
}

type dishView struct {
	DeviceID      string
	DeviceTypeKey string
	RowClass      string
	StateLabel    string
	Details       string
}

func newStatusPage() (*statusPage, error) {
	raw, err := statusHTML.ReadFile("status.html")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.New("status").Parse(string(raw))
	if err != nil {
		return nil, err
	}
	return &statusPage{tmpl: tmpl}, nil
}

func (p *statusPage) handler(store *statusStore) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var buf bytes.Buffer
		if err := p.tmpl.Execute(&buf, store.snapshot()); err != nil {
			http.Error(w, "render", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(buf.Bytes())
	}
}