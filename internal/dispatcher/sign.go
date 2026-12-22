package dispatcher

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

func unixTimestamp(t time.Time) string {
	return strconv.FormatInt(t.Unix(), 10)
}

func signHMAC(secret string, timestamp string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(append([]byte(timestamp+"."), body...))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}