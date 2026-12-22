package resolver

// ResolvedAlert is one active alert after enum lookup (contracts §2).
type ResolvedAlert struct {
	DeviceTypeKey string `json:"device_type_key"`
	DeviceID      string `json:"device_id"`
	AlertCode     int    `json:"alert_code"`
	AlertName        string `json:"alert_name"`
	Known            bool   `json:"known"`
	SuggestedAction  string `json:"suggested_action,omitempty"`
}

// AlertRemap surfaces a mid-stream enum name change while a code stays active (§2.3).
type AlertRemap struct {
	DeviceTypeKey string
	DeviceID      string
	AlertCode     int
	OldName       string
	NewName       string
	Known         bool
}

// Result is resolver output for one batch of rows.
type Result struct {
	Alerts []ResolvedAlert
	Remaps []AlertRemap
}