package state

import "time"

type alertTrack struct {
	confirmed  bool
	name       string
	known      bool
	openStreak int
	clearStreak int
	firstSeen  time.Time
	lastSeen   time.Time
}

type deviceState struct {
	seen           bool
	deviceTypeKey  string
	lastSeenAt     time.Time
	lastCodes      []int
	silentActive   bool
	silentSince    time.Time
	alerts         map[int]*alertTrack
}

func newDeviceState() *deviceState {
	return &deviceState{alerts: make(map[int]*alertTrack)}
}

func (d *deviceState) track(code int) *alertTrack {
	if d.alerts[code] == nil {
		d.alerts[code] = &alertTrack{}
	}
	return d.alerts[code]
}