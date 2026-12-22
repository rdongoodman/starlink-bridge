package state

const ContractVersion = "1"

const (
	EventAlertOpened    = "alert.opened"
	EventAlertCleared   = "alert.cleared"
	EventTerminalSilent = "terminal.silent"
)

// Event is an outbound transition (contracts §3).
type Event struct {
	BridgeContractVersion string `json:"bridge_contract_version"`
	EventType             string `json:"event_type"`
	EventID               string `json:"event_id"`
	OccurredAt            string `json:"occurred_at"`
	DeviceID              string `json:"device_id"`
	DeviceTypeKey         string `json:"device_type_key"`
	AccountPollSeq        int    `json:"account_poll_seq"`

	AlertCode   int    `json:"alert_code,omitempty"`
	AlertName        string `json:"alert_name,omitempty"`
	Known            bool   `json:"known,omitempty"`
	SuggestedAction  string `json:"suggested_action,omitempty"`
	FirstSeenAt string `json:"first_seen_at,omitempty"`
	ConfirmedAt string `json:"confirmed_at,omitempty"`
	ClearedAt   string `json:"cleared_at,omitempty"`
	LastSeenAt  string `json:"last_seen_at,omitempty"`

	SilentSince          string `json:"silent_since,omitempty"`
	TimeoutSec           int    `json:"timeout_sec,omitempty"`
	LastKnownAlertCodes []int  `json:"last_known_alert_codes,omitempty"`
}