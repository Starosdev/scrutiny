package models

import "time"

// DeviceErrorLog is the error log a drive last reported, one row per device. It is informational:
// it never changes a drive's status, because drives also log harmless errors such as commands
// they do not support.
type DeviceErrorLog struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	// LastIncreaseAt is when an upload first showed the latest rise of Count, nil when none was seen.
	LastIncreaseAt *int64 `json:"last_increase_at"`
	DeviceID       string `json:"device_id" gorm:"primaryKey"`
	Source         string `json:"source"`
	// Entries holds the newest errors, newest first. A drive keeps fewer entries than it counts.
	Entries        []DeviceErrorLogEntry `json:"entries" gorm:"type:text;serializer:json"`
	Count          int64                 `json:"count"`
	LastIncreaseBy int64                 `json:"last_increase_by"`
	ObservedAt     int64                 `json:"observed_at"`
}

type DeviceErrorLogEntry struct {
	// LifetimeHours is the raw 16-bit counter of an ATA drive, nil on NVMe.
	LifetimeHours *int `json:"lifetime_hours"`
	// EffectiveLifetimeHours is nil when a rollover of LifetimeHours cannot be ruled out.
	EffectiveLifetimeHours *int64 `json:"effective_lifetime_hours"`
	Description            string `json:"description"`
	Number                 int64  `json:"number"`
}
