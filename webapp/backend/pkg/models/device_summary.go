package models

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"time"
)

type DeviceSummaryWrapper struct {
	Data struct {
		Summary    map[string]*DeviceSummary `json:"summary"`
		Pagination *PaginationMetadata       `json:"pagination,omitempty"`
	} `json:"data"`
	Errors  []error `json:"errors"`
	Success bool    `json:"success"`
}

// Register metadata is opt-in. Totals and host counts span the selected archive
// scope, before search, health and host filters. Order contains just this page.
type RegisterCounts struct {
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Unknown int `json:"unknown"`
}

type RegisterHost struct {
	Host  string   `json:"host"`
	Marks []string `json:"marks,omitempty"`
	RegisterCounts
}

type RegisterMetadata struct {
	// NotReporting is nil when staleness is unknown, for example with missed ping monitoring off.
	NotReporting *int           `json:"not_reporting,omitempty"`
	Order        []string       `json:"order"`
	Hosts        []RegisterHost `json:"hosts"`
	RegisterCounts
}

type PaginationMetadata struct {
	Register            *RegisterMetadata `json:"register,omitempty"`
	Page                int               `json:"page"`
	PageSize            int               `json:"page_size"`
	TotalItems          int               `json:"total_items"`
	UnfilteredHostCount int               `json:"unfiltered_host_count"`
	TotalPages          int               `json:"total_pages"`
	AttentionCount      int               `json:"attention_count"`
}

type DeviceSummaryPageOptions struct {
	// Staleness is only used by the register, for its count and the NotReporting filter.
	Staleness   *Staleness
	Register    bool
	Health      string
	Search      string
	ExactHost   string
	Sort        string
	Display     string
	HostSearch  string
	Page        int
	PageSize    int
	Archived    bool
	GroupByHost bool
	// NotReporting keeps only devices past their missed ping timeout.
	NotReporting bool
	// StatusThreshold masks DeviceStatus for the status sort, matching the dashboard badge.
	StatusThreshold pkg.MetricsStatusThreshold
}

type DeviceSummaryPage struct {
	Summary    map[string]*DeviceSummary
	Pagination PaginationMetadata
}

type TemperatureDeviceOption struct {
	DeviceID     string `json:"device_id"`
	HostID       string `json:"host_id"`
	Label        string `json:"label"`
	DeviceName   string `json:"device_name"`
	ModelName    string `json:"model_name"`
	SerialNumber string `json:"serial_number"`
}

type DeviceSummary struct {
	// LastSeen is the time of the device's last SMART submission; nil when it never reported.
	LastSeen     *time.Time                      `json:"last_seen,omitempty"`
	SmartResults *SmartSummary                   `json:"smart,omitempty"`
	TempHistory  []measurements.SmartTemperature `json:"temp_history,omitempty"`
	// Filesystems are the mounted filesystems this drive backs, as reported by
	// the filesystem collector. Absent when nothing is attributed to the drive,
	// which is a different fact from a drive whose filesystems are full.
	Filesystems []FilesystemCapacity `json:"filesystems,omitempty"`
	Device      Device               `json:"device"`
	// Stale is true when the device has been silent longer than its missed-ping timeout. Nil means
	// staleness could not be determined (last-seen query failed) or the device never reported.
	Stale *bool `json:"stale,omitempty"`
}
type SmartSummary struct {
	Reallocated    *int64    `json:"reallocated,omitempty"`
	Pending        *int64    `json:"pending,omitempty"`
	Uncorrectable  *int64    `json:"uncorrectable,omitempty"`
	MediaErrors    *int64    `json:"media_errors,omitempty"`
	GrownDefects   *int64    `json:"grown_defects,omitempty"`
	CollectorDate  time.Time `json:"collector_date,omitempty"`
	PercentageUsed *int64    `json:"percentage_used,omitempty"`
	WearoutValue   *int64    `json:"wearout_value,omitempty"`
	// EmmcHealth is separate from PercentageUsed because the chip reports steps of 10%, not a percentage.
	EmmcHealth   *collector.EmmcHealth `json:"emmc_health,omitempty"`
	RiskScore    *int                  `json:"risk_score,omitempty"`
	RiskCategory string                `json:"risk_category,omitempty"`
	// Temp is a pointer because a device with no temperature reading and one
	// reading 0C are different facts, same as PercentageUsed and WearoutValue
	// above. omitempty on a pointer omits only nil, so a genuine 0 still
	// serializes and the frontend renders it rather than "--".
	Temp         *int64 `json:"temp,omitempty"`
	PowerOnHours int64  `json:"power_on_hours,omitempty"`
}
