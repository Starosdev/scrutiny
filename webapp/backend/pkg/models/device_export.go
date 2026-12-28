package models

import (
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
)

// DeviceExport is the stored history of one or more devices.
type DeviceExport struct {
	ExportedAt      time.Time             `json:"exported_at"`
	ScrutinyVersion string                `json:"scrutiny_version"`
	DurationKey     string                `json:"duration_key"`
	Resolution      []ExportPeriod        `json:"resolution"`
	Devices         []DeviceExportHistory `json:"devices"`
}

// ExportPeriod states how much detail is stored between From and To. Older data is downsampled.
type ExportPeriod struct {
	From        time.Time `json:"from"`
	To          time.Time `json:"to"`
	Smart       string    `json:"smart"`
	Temperature string    `json:"temperature"`
}

type DeviceExportHistory struct {
	Device       Device                          `json:"device"`
	SmartResults []measurements.Smart            `json:"smart_results"`
	TempHistory  []measurements.SmartTemperature `json:"temp_history"`
}
