package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
)

func TestGETStatusHTML(t *testing.T) {
	t.Parallel()

	page, err := newStatusPage()
	if err != nil {
		t.Fatal(err)
	}
	store := newStatusStore(time.Minute)
	pollAt := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	store.recordCycle(poller.ParsedBatch{
		FetchedAt: pollAt,
		Rows:      []poller.ParsedRow{{DeviceID: "alpha", DeviceTypeKey: "ut"}},
	}, resolver.Result{
		Alerts: []resolver.ResolvedAlert{
			{DeviceID: "alpha", AlertName: "obstruction", AlertCode: 1, Known: false},
		},
	}, nil, 0)

	srv := httptest.NewServer(page.handler(store))
	t.Cleanup(srv.Close)

	res, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status=%d", res.StatusCode)
	}
	ct := res.Header.Get("Content-Type")
	if !strings.Contains(ct, "text/html") {
		t.Fatalf("content-type=%q", ct)
	}
	html := string(body)
	for _, want := range []string{
		"http-equiv=\"refresh\" content=\"5\"",
		"<span class=\"ok\">OK</span>",
		pollAt.Format(time.RFC3339),
		"row-active",
		"obstruction (1) known=false",
		"alpha",
	} {
		if !strings.Contains(html, want) {
			t.Fatalf("missing %q in html", want)
		}
	}

	res, err = http.Post(srv.URL, "text/plain", nil)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("post status=%d", res.StatusCode)
	}
}