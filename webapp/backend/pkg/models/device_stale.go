package models

import "time"

// DefaultMissedPingTimeoutMinutes is used when the global missed-ping timeout is zero or negative.
const DefaultMissedPingTimeoutMinutes = 60

// MissedPingTimeout returns how long the device may stay silent before it counts as missed:
// the per-device override when set, otherwise globalMinutes (DefaultMissedPingTimeoutMinutes if <= 0).
func (d *Device) MissedPingTimeout(globalMinutes int) time.Duration {
	minutes := globalMinutes
	if minutes <= 0 {
		minutes = DefaultMissedPingTimeoutMinutes
	}
	if d.MissedPingTimeoutOverride > 0 {
		minutes = d.MissedPingTimeoutOverride
	}
	return time.Duration(minutes) * time.Minute
}

// IsStale reports whether a device last seen at lastSeen has been silent longer than its timeout.
// A zero lastSeen (never reported, e.g. newly registered) is not stale. Archived devices are never stale.
func (d *Device) IsStale(lastSeen, now time.Time, globalMinutes int) bool {
	if d.Archived || lastSeen.IsZero() {
		return false
	}
	return now.Sub(lastSeen) > d.MissedPingTimeout(globalMinutes)
}

// Staleness holds what is needed to tell whether a device stopped reporting.
type Staleness struct {
	LastSeen       map[string]time.Time
	TimeoutMinutes int
	// Enabled follows missed ping monitoring. The collector runs daily by default, so without a
	// timeout chosen for its schedule the 60 minute default would mark every device most of the day.
	Enabled bool
}

// Check returns nil when staleness is unknown: no data, monitoring off, or a device that never reported.
func (s *Staleness) Check(d *Device, now time.Time) *bool {
	if s == nil || !s.Enabled {
		return nil
	}
	lastSeen, ok := s.LastSeen[d.DeviceID]
	if !ok {
		return nil
	}
	stale := d.IsStale(lastSeen, now, s.TimeoutMinutes)
	return &stale
}
