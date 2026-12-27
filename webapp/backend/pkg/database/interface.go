package database

import (
	"context"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
)

// HealthCheckStatus represents the status of a single health check
type HealthCheckStatus struct {
	Status    string `json:"status"`          // "ok" or "error"
	LatencyMs int64  `json:"latency_ms"`      // Response time in milliseconds
	Error     string `json:"error,omitempty"` // Error message if status is "error"
}

// HealthCheckResult contains the results of all health checks
type HealthCheckResult struct {
	Status string                       `json:"status"` // "healthy" or "unhealthy"
	Checks map[string]HealthCheckStatus `json:"checks"`
}

// Create mock using:
// mockgen -source=webapp/backend/pkg/database/interface.go -destination=webapp/backend/pkg/database/mock/mock_database.go
type DeviceRepo interface {
	Close() error
	HealthCheck(ctx context.Context) (*HealthCheckResult, error)

	// Leases elect one replica to run background jobs. See pkg/leader.
	TryAcquireLease(ctx context.Context, name string, holder string, ttl time.Duration) (bool, error)
	ReleaseLease(ctx context.Context, name string, holder string) error

	// Notification outbox: any replica enqueues, the leader delivers. See notify.NotificationGate.
	EnqueueNotification(ctx context.Context, row *models.NotificationOutbox) error
	ListNotifications(ctx context.Context, state string, limit int) ([]models.NotificationOutbox, error)
	TransitionNotification(ctx context.Context, id uint, from string, to string) (bool, error)
	DeleteNotifications(ctx context.Context, ids []uint) error
	DeleteStaleNotifications(ctx context.Context, states []string, createdBeforeUnixMs int64) (int64, error)

	RegisterDevice(ctx context.Context, dev models.Device) error
	GetDevices(ctx context.Context) ([]models.Device, error)
	UpdateDevice(ctx context.Context, deviceID string, collectorSmartData *collector.SmartInfo) (models.Device, error)
	UpdateDeviceStatus(ctx context.Context, deviceID string, status pkg.DeviceStatus) (models.Device, error)
	ResetDeviceStatus(ctx context.Context, deviceID string) (models.Device, error)
	GetDeviceDetails(ctx context.Context, deviceID string) (models.Device, error)
	// GetDeviceByID is an alias for GetDeviceDetails (kept for backward compatibility).
	GetDeviceByID(ctx context.Context, deviceID string) (models.Device, error)
	// GetDeviceByWWN looks up a device by its WWN. Used for backward-compatible device resolution.
	// It returns ErrAmbiguousWWN when more than one device holds the WWN.
	GetDeviceByWWN(ctx context.Context, wwn string) (models.Device, error)
	UpdateDeviceArchived(ctx context.Context, deviceID string, archived bool) error
	// AutoArchiveDevice archives a device on behalf of the missed-ping monitor and sets its
	// auto_archived flag, which UpdateDeviceArchived clears.
	AutoArchiveDevice(ctx context.Context, deviceID string) error
	UpdateDeviceMuted(ctx context.Context, deviceID string, muted bool) error
	UpdateDeviceLabel(ctx context.Context, deviceID string, label string) error
	UpdateDeviceMaxTBW(ctx context.Context, deviceID string, maxTBW float64) error
	UpdateDeviceSmartDisplayMode(ctx context.Context, deviceID string, mode string) error
	UpdateDeviceHasForcedFailure(ctx context.Context, deviceID string, hasForcedFailure bool) error
	UpdateDeviceReplacementRiskScore(ctx context.Context, deviceID string, score int) error
	UpdateDeviceMissedPingTimeout(ctx context.Context, deviceID string, timeoutMinutes int) error
	MergeDevices(ctx context.Context, sourceDeviceID string, destinationDeviceID string) error
	DeleteDevice(ctx context.Context, deviceID string) error
	GetHosts(ctx context.Context) ([]models.HostSummary, error)
	UpdateHostArchived(ctx context.Context, hostID string, archived bool) (int64, error)
	PurgeHosts(ctx context.Context, hostIDs []string) ([]models.HostActionResult, error)
	// RecalculateDeviceStatusFromHistory re-evaluates device status from stored SMART data
	// with current overrides applied. Used when overrides are added/modified/deleted.
	RecalculateDeviceStatusFromHistory(ctx context.Context, deviceID string) error

	// SMART history methods take a device_id. A WWN is not an identity: several devices can share one.
	SaveSmartAttributes(ctx context.Context, deviceID string, collectorSmartData *collector.SmartInfo) (measurements.Smart, error)
	GetSmartAttributeHistory(ctx context.Context, deviceID string, durationKey string, selectEntries int, selectEntriesOffset int, attributes []string) ([]measurements.Smart, error)
	GetDeviceSelfTests(ctx context.Context, deviceID string) ([]models.DeviceSelfTest, error)
	GetLatestDeviceSelfTest(ctx context.Context, deviceID string) (*models.DeviceSelfTest, error)
	// GetDeviceErrorLog returns the error log the drive last reported, or nil when it never reported one.
	GetDeviceErrorLog(ctx context.Context, deviceID string) (*models.DeviceErrorLog, error)
	// GetPreviousSmartSubmission returns the previous raw SMART submission (without daily aggregation)
	// for use in repeat notification detection. Returns the submission before the most recent one.
	GetPreviousSmartSubmission(ctx context.Context, deviceID string) ([]measurements.Smart, error)
	// GetLatestSmartSubmission returns the most recent raw SMART submission (without daily aggregation)
	// for use in delta evaluation before writing a new submission.
	GetLatestSmartSubmission(ctx context.Context, deviceID string) ([]measurements.Smart, error)

	SaveSmartTemperature(ctx context.Context, wwn string, deviceID string, collectorSmartData *collector.SmartInfo, retrieveSCTTemperatureHistory bool, storeTemperatureHistory bool) error

	GetSummary(ctx context.Context) (map[string]*models.DeviceSummary, error)
	GetSummaryPage(ctx context.Context, options models.DeviceSummaryPageOptions) (*models.DeviceSummaryPage, error)
	GetSmartTemperatureHistory(ctx context.Context, durationKey string) (map[string][]measurements.SmartTemperature, error)
	GetSmartTemperatureHistoryForDevices(ctx context.Context, durationKey string, deviceIDs []string) (map[string][]measurements.SmartTemperature, error)
	GetTemperatureNotificationHistory(ctx context.Context, deviceID string) ([]measurements.SmartTemperature, error)
	SaveFilesystemSummary(ctx context.Context, payload models.FilesystemSummaryUpload) error
	GetFilesystemSummary(ctx context.Context) (map[string][]models.FilesystemCapacity, map[string]*models.FilesystemHostStatus, error)

	RegisterBtrfsFilesystem(ctx context.Context, filesystem *models.BtrfsFilesystem) error
	GetBtrfsFilesystems(ctx context.Context) ([]models.BtrfsFilesystem, error)
	GetAllBtrfsFilesystems(ctx context.Context) ([]models.BtrfsFilesystem, error)
	GetBtrfsFilesystemDetails(ctx context.Context, uuid string) (models.BtrfsFilesystem, error)
	UpdateBtrfsFilesystemArchived(ctx context.Context, uuid string, archived bool) error
	UpdateBtrfsFilesystemMuted(ctx context.Context, uuid string, muted bool) error
	UpdateBtrfsFilesystemAcknowledged(ctx context.Context, uuid string, acknowledged bool) error
	UpdateBtrfsFilesystemLabel(ctx context.Context, uuid string, label string) error
	DeleteBtrfsFilesystem(ctx context.Context, uuid string) error
	GetBtrfsFilesystemsSummary(ctx context.Context) (map[string]*models.BtrfsFilesystem, error)
	SaveBtrfsMetrics(ctx context.Context, filesystem *models.BtrfsFilesystem) error
	GetBtrfsMetricsHistory(ctx context.Context, uuid string, durationKey string) ([]measurements.BtrfsMetrics, error)

	// GetDevicesLastSeenTimes returns a map of device_id to the timestamp of the device's last SMART submission.
	// This is used for missed collector ping detection.
	GetDevicesLastSeenTimes(ctx context.Context) (map[string]time.Time, error)

	// GetWorkloadInsights computes workload metrics (daily rates, intensity, endurance, spikes)
	// from existing SMART attribute history for all devices.
	GetWorkloadInsights(ctx context.Context, durationKey string) (map[string]*models.WorkloadInsight, error)

	// GetAvailableInfluxDBBuckets returns a list of bucket names available in InfluxDB.
	// This is used for diagnostics to verify required buckets exist.
	GetAvailableInfluxDBBuckets(ctx context.Context) ([]string, error)

	LoadSettings(ctx context.Context) (*models.Settings, error)
	SaveSettings(ctx context.Context, settings models.Settings) error

	// GetSettingValue retrieves a single setting value by key name.
	// Returns the string representation of the value, or empty string if not found.
	GetSettingValue(ctx context.Context, key string) (string, error)
	// SetSettingValue sets a single setting value by key name.
	// Creates the entry if it doesn't exist, updates it if it does.
	SetSettingValue(ctx context.Context, key string, value string) error
	// CompareAndSetSettingValue sets a string setting only if it still holds expected.
	CompareAndSetSettingValue(ctx context.Context, key string, expected string, value string) (bool, error)

	// ZFS Pool operations
	RegisterZFSPool(ctx context.Context, pool models.ZFSPool) error
	RegisterZFSPoolInventory(ctx context.Context, hostID string, pools []models.ZFSPool) error
	GetZFSPools(ctx context.Context) ([]models.ZFSPool, error)
	GetZFSPoolDetails(ctx context.Context, guid string) (models.ZFSPool, error)
	UpdateZFSPoolArchived(ctx context.Context, guid string, archived bool) error
	UpdateZFSPoolMuted(ctx context.Context, guid string, muted bool) error
	UpdateZFSPoolAcknowledged(ctx context.Context, guid string, acknowledged bool) error
	UpdateZFSPoolLabel(ctx context.Context, guid string, label string) error
	DeleteZFSPool(ctx context.Context, guid string) error
	GetZFSPoolsSummary(ctx context.Context) (map[string]*models.ZFSPool, error)
	GetAllZFSPoolsSummary(ctx context.Context) (map[string]*models.ZFSPool, error)

	// ZFS Pool metrics
	SaveZFSPoolMetrics(ctx context.Context, pool models.ZFSPool) error
	GetZFSPoolMetricsHistory(ctx context.Context, guid string, durationKey string) ([]measurements.ZFSPoolMetrics, error)

	// MDADM Array operations
	RegisterMdadmArray(ctx context.Context, array models.MDADMArray) error
	GetMdadmArrays(ctx context.Context) ([]models.MDADMArray, error)
	GetMdadmArrayDetails(ctx context.Context, uuid string) (models.MDADMArray, error)
	UpdateMdadmArrayArchived(ctx context.Context, uuid string, archived bool) error
	UpdateMdadmArrayMuted(ctx context.Context, uuid string, muted bool) error
	UpdateMdadmArrayLabel(ctx context.Context, uuid string, label string) error
	DeleteMdadmArray(ctx context.Context, uuid string) error
	GetMdadmArraysSummary(ctx context.Context) (map[string]*models.MDADMArray, error)

	// MDADM Array metrics
	SaveMdadmMetrics(ctx context.Context, uuid string, metrics collector.MDADMMetrics) error
	GetMdadmMetricsHistory(ctx context.Context, uuid string, durationKey string) ([]measurements.MDADMMetrics, error)
	GetLatestMdadmMetrics(ctx context.Context, uuid string) (*measurements.MDADMMetrics, error)

	// Attribute Override operations
	GetAttributeOverrides(ctx context.Context) ([]models.AttributeOverride, error)
	// GetAllOverridesForDisplay returns all overrides for display in the settings UI.
	// It merges DB overrides (source: "ui") with config file overrides (source: "config"),
	// so users can see everything that is active. Config overrides have ID=0 and cannot
	// be deleted via the UI.
	GetAllOverridesForDisplay(ctx context.Context) ([]models.AttributeOverride, error)
	GetAttributeOverrideByID(ctx context.Context, id uint) (*models.AttributeOverride, error)
	SaveAttributeOverride(ctx context.Context, override *models.AttributeOverride) error
	DeleteAttributeOverride(ctx context.Context, id uint) error
	GetMergedOverrides(ctx context.Context) []overrides.AttributeOverride

	// Performance benchmark operations
	SavePerformanceResults(ctx context.Context, deviceID string, perfData *measurements.Performance) error
	GetPerformanceHistory(ctx context.Context, deviceID string, durationKey string) ([]measurements.Performance, error)
	GetPerformanceBaseline(ctx context.Context, deviceID string, count int) (*measurements.PerformanceBaseline, error)

	// Notify URL operations (UI-configurable notification endpoints)
	GetNotifyUrls(ctx context.Context) ([]models.NotifyUrl, error)
	SaveNotifyUrl(ctx context.Context, notifyUrl *models.NotifyUrl) error
	DeleteNotifyUrl(ctx context.Context, id uint) error
	UpdateNotifyUrlHeartbeat(ctx context.Context, id uint, enabled bool) error

	// API token operations (named, scoped bearer tokens; only the hash is stored)
	CreateAPIToken(ctx context.Context, token *models.ApiToken) error
	ListAPITokens(ctx context.Context) ([]models.ApiToken, error)
	// RevokeAPIToken marks the token revoked; it returns gorm.ErrRecordNotFound for an unknown id.
	RevokeAPIToken(ctx context.Context, id uint) error
	// GetActiveAPITokenByHash returns the token with this hash if it is neither revoked nor expired.
	GetActiveAPITokenByHash(ctx context.Context, tokenHash string) (*models.ApiToken, error)
	// TouchAPIToken records a use of the token, writing at most once per minute.
	TouchAPIToken(ctx context.Context, id uint) error
}
