package dispatcher

import "testing"

func TestSignHMACDeterministic(t *testing.T) {
	t.Parallel()
	body := []byte(`{"event_id":"abc"}`)
	ts := "1734883200"
	secret := "test-secret"
	sig1 := signHMAC(secret, ts, body)
	sig2 := signHMAC(secret, ts, body)
	if sig1 != sig2 || sig1 == "" {
		t.Fatalf("sig: %q", sig1)
	}
	if len(sig1) < len("sha256=")+64 {
		t.Fatalf("short sig: %q", sig1)
	}
}