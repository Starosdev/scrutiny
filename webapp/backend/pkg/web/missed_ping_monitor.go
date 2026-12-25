package web

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/sirupsen/logrus"
)

const (
	// Default values for missed ping configuration
	DefaultMissedPingTimeoutMinutes    = models.DefaultMissedPingTimeoutMinutes
	DefaultMissedPingCheckIntervalMins = 5
)

// MissedPingMonitor monitors devices for missed collector pings and sends notifications
type MissedPingMonitor struct {
	appEngine *AppEngine
	logger    logrus.FieldLogger

	// Track which devices we've already notified about to avoid spam
	// Key: device ID, Value: last notification time
	notifiedDevices map[string]time.Time
	mu              sync.RWMutex

	// Persistent repository connection (created once, reused)
	deviceRepo database.DeviceRepo
	repoMu     sync.Mutex

	// Channel to signal shutdown and context for cancellation
	stopCh chan struct{}
	ctx    context.Context
	cancel context.CancelFunc

	// WaitGroup to track when the run goroutine has finished
	wg sync.WaitGroup

	// Status tracking for diagnostics
	lastCheckTime time.Time
	nextCheckTime time.Time
	lastError     error
	lastErrorTime time.Time
	statusMu      sync.RWMutex // Separate mutex for status fields

	warnOnce sync.Once // auto-archive threshold warning
}

// NewMissedPingMonitor creates a new missed ping monitor
func NewMissedPingMonitor(ae *AppEngine) *MissedPingMonitor {
	ctx, cancel := context.WithCancel(context.Background())
	return &MissedPingMonitor{
		appEngine:       ae,
		logger:          ae.Logger,
		notifiedDevices: make(map[string]time.Time),
		stopCh:          make(chan struct{}),
		ctx:             ctx,
		cancel:          cancel,
	}
}

// Start begins the background monitoring loop
func (m *MissedPingMonitor) Start() {
	m.wg.Add(1)
	go m.run()
}

// Stop signals the monitor to stop and waits for it to finish
func (m *MissedPingMonitor) Stop() {
	m.logger.Debug("Stopping missed ping monitor...")
	m.cancel() // Cancel the context first to interrupt any in-flight operations
	close(m.stopCh)
	m.wg.Wait() // Wait for the run goroutine to finish

	// Close the persistent repository connection if it exists
	m.repoMu.Lock()
	if m.deviceRepo != nil {
		m.deviceRepo.Close()
		m.deviceRepo = nil
	}
	m.repoMu.Unlock()

	m.logger.Info("Missed ping monitor stopped")
}

func (m *MissedPingMonitor) run() {
	defer m.wg.Done()

	// Load initial settings to get check interval
	checkInterval := m.getCheckInterval()
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	m.logger.Infof("Missed ping monitor started with check interval: %v", checkInterval)

	// Set initial next check time
	m.statusMu.Lock()
	m.nextCheckTime = time.Now().Add(checkInterval)
	m.statusMu.Unlock()

	for {
		select {
		case <-m.stopCh:
			return
		case <-ticker.C:
			if m.appEngine.isLeader() {
				m.checkMissedPings()
				m.autoArchiveStaleDevices(time.Now())
			}

			// Update ticker interval in case settings changed
			newInterval := m.getCheckInterval()
			if newInterval != checkInterval {
				ticker.Reset(newInterval)
				checkInterval = newInterval
				m.logger.Debugf("Missed ping check interval updated to: %v", checkInterval)
			}

			// Update next check time
			m.statusMu.Lock()
			m.nextCheckTime = time.Now().Add(checkInterval)
			m.statusMu.Unlock()
		}
	}
}

// getOrCreateRepo returns the persistent repository, creating it if necessary
func (m *MissedPingMonitor) getOrCreateRepo() (database.DeviceRepo, error) {
	m.repoMu.Lock()
	defer m.repoMu.Unlock()

	if m.deviceRepo != nil {
		return m.deviceRepo, nil
	}

	repo, err := database.NewScrutinyRepositoryWithoutMigration(m.appEngine.Config, m.logger)
	if err != nil {
		return nil, err
	}

	m.deviceRepo = repo
	return m.deviceRepo, nil
}

// resetRepo closes and clears the persistent repository (called on connection errors)
func (m *MissedPingMonitor) resetRepo() {
	m.repoMu.Lock()
	defer m.repoMu.Unlock()

	if m.deviceRepo != nil {
		m.deviceRepo.Close()
		m.deviceRepo = nil
	}
}

func (m *MissedPingMonitor) getCheckInterval() time.Duration {
	// Check if context is already cancelled
	if m.ctx.Err() != nil {
		return time.Duration(DefaultMissedPingCheckIntervalMins) * time.Minute
	}

	// Try to get or create repository
	deviceRepo, err := m.getOrCreateRepo()
	if err != nil {
		m.logger.Warnf("Failed to create repository for settings: %v, using default interval", err)
		return time.Duration(DefaultMissedPingCheckIntervalMins) * time.Minute
	}

	settings, err := deviceRepo.LoadSettings(m.ctx)
	if err != nil {
		// On error, reset the repo so it will be recreated next time
		m.resetRepo()
		return time.Duration(DefaultMissedPingCheckIntervalMins) * time.Minute
	}
	if settings == nil {
		return time.Duration(DefaultMissedPingCheckIntervalMins) * time.Minute
	}

	interval := settings.Metrics.MissedPingCheckIntervalMins
	if interval <= 0 {
		interval = DefaultMissedPingCheckIntervalMins
	}

	return time.Duration(interval) * time.Minute
}

// checkMissedPingsData holds the data needed to check for missed pings
type checkMissedPingsData struct {
	timeoutMinutes  int
	timeout         time.Duration
	cooldownMinutes int // 0 = use timeoutMinutes for cooldown (backward compat)
	settings        *models.Settings
	devices         []models.Device
	lastSeenTimes   map[string]time.Time
}

// loadCheckData loads settings, flushes pending quiet-hours notifications, then
// loads device data if missed ping checks are enabled.
func (m *MissedPingMonitor) loadCheckData() (*checkMissedPingsData, error) {
	deviceRepo, err := m.getOrCreateRepo()
	if err != nil {
		m.logger.Errorf("Failed to get/create repository: %v", err)
		return nil, err
	}

	settings, err := deviceRepo.LoadSettings(m.ctx)
	if err != nil {
		m.resetRepo()
		m.logger.Errorf("Failed to load settings from database: %v", err)
		return nil, err
	}

	// Quiet-hours delivery is independent of missed ping alerts and device queries.
	if gate := m.appEngine.NotificationGate; gate != nil && settings != nil && gate.QueueLength() > 0 {
		flushNotify := notify.Notify{Logger: m.logger, Config: m.appEngine.Config}
		flushNotify.LoadDatabaseUrls(m.ctx, deviceRepo)
		gate.FlushQuietQueue(&flushNotify, settings)
	}

	if settings == nil || !settings.Metrics.NotifyOnMissedPing {
		return nil, nil // Feature disabled, not an error
	}

	timeoutMinutes := settings.Metrics.MissedPingTimeoutMinutes
	if timeoutMinutes <= 0 {
		timeoutMinutes = DefaultMissedPingTimeoutMinutes
	}

	devices, err := deviceRepo.GetDevices(m.ctx)
	if err != nil {
		m.resetRepo()
		m.logger.Errorf("Failed to load devices from database: %v", err)
		return nil, err
	}

	lastSeenTimes, err := deviceRepo.GetDevicesLastSeenTimes(m.ctx)
	if err != nil {
		m.resetRepo()
		m.logger.Errorf("Failed to query last seen times from InfluxDB: %v (Check InfluxDB connection and bucket configuration)", err)
		return nil, err
	}

	cooldownMinutes := settings.Metrics.MissedPingCooldownMinutes

	m.logger.Debugf("Loaded missed ping check data: %d devices, timeout=%dm, cooldown=%dm", len(devices), timeoutMinutes, cooldownMinutes)

	return &checkMissedPingsData{
		timeoutMinutes:  timeoutMinutes,
		timeout:         time.Duration(timeoutMinutes) * time.Minute,
		cooldownMinutes: cooldownMinutes,
		settings:        settings,
		devices:         devices,
		lastSeenTimes:   lastSeenTimes,
	}, nil
}

// checkDevice checks a single device for missed pings and returns digest data if missed.
// Returns nil if the device is not missed (healthy, skipped, or already notified recently).
func (m *MissedPingMonitor) checkDevice(device *models.Device, data *checkMissedPingsData, now time.Time) *notify.MissedPingDigestDevice {
	if device.Archived || device.Muted {
		m.logger.Debugf("Skipping device %s (wwn: %s) - archived: %v, muted: %v", device.DeviceID, device.WWN, device.Archived, device.Muted)
		return nil
	}

	lastSeen, exists := data.lastSeenTimes[device.DeviceID]
	if !exists {
		m.logger.Debugf("Device %s (wwn: %s) has no last seen time (newly registered?)", device.DeviceID, device.WWN)
		return nil
	}

	// Use per-device timeout override if set, otherwise use global timeout
	deviceTimeout := device.MissedPingTimeout(data.timeoutMinutes)
	deviceTimeoutMinutes := int(deviceTimeout / time.Minute)

	if now.Sub(lastSeen) <= deviceTimeout {
		m.clearNotificationState(device.DeviceID)
		return nil
	}

	// Device has missed pings -- check dedup before including in digest
	m.mu.RLock()
	lastNotified, alreadyNotified := m.notifiedDevices[device.DeviceID]
	m.mu.RUnlock()

	if alreadyNotified {
		// Use configurable cooldown, or fall back to device timeout (backward compat)
		cooldownMinutes := data.cooldownMinutes
		if cooldownMinutes <= 0 {
			cooldownMinutes = deviceTimeoutMinutes
		}
		timeSinceNotification := time.Since(lastNotified)
		if timeSinceNotification < time.Duration(cooldownMinutes)*time.Minute {
			m.logger.Debugf("Already notified about device %s %v ago (cooldown: %dm), skipping", device.DeviceID, timeSinceNotification.Round(time.Minute), cooldownMinutes)
			return nil
		}
	}

	m.logger.Warnf("Device %s (%s) has not sent data for %v (threshold: %d minutes)",
		device.DeviceID, device.DeviceName, time.Since(lastSeen).Round(time.Minute), deviceTimeoutMinutes)

	return &notify.MissedPingDigestDevice{
		DeviceID:     device.DeviceID,
		WWN:          device.WWN,
		DeviceName:   device.DeviceName,
		SerialNumber: device.SerialNumber,
		HostId:       device.HostId,
		Label:        device.Label,
		LastSeen:     lastSeen,
	}
}

func (m *MissedPingMonitor) checkMissedPings() {
	if m.ctx.Err() != nil {
		return
	}

	// Update last check time
	m.statusMu.Lock()
	m.lastCheckTime = time.Now()
	m.statusMu.Unlock()

	data, err := m.loadCheckData()
	if err != nil {
		m.logger.Errorf("Failed to load data for missed ping check: %v", err)

		// Store error for diagnostics
		m.statusMu.Lock()
		m.lastError = err
		m.lastErrorTime = time.Now()
		m.statusMu.Unlock()
		return
	}
	if data == nil {
		m.logger.Info("Missed ping notifications are disabled")

		// Clear error since feature is intentionally disabled
		m.statusMu.Lock()
		m.lastError = nil
		m.statusMu.Unlock()
		return
	}

	// Clear previous error on successful data load
	m.statusMu.Lock()
	m.lastError = nil
	m.statusMu.Unlock()

	now := time.Now()
	currentDeviceIDs := make(map[string]bool, len(data.devices))
	var missed []notify.MissedPingDigestDevice

	for _, device := range data.devices {
		currentDeviceIDs[device.DeviceID] = true
		if md := m.checkDevice(&device, data, now); md != nil {
			missed = append(missed, *md)
		}
	}

	if len(missed) > 0 {
		m.sendMissedPingDigest(missed, data)
	}

	m.cleanupStaleNotifications(currentDeviceIDs)
}

// configKeyAutoArchiveStaleDays is the config key for auto-archiving silent devices. 0 (default) disables it.
const configKeyAutoArchiveStaleDays = "web.devices.auto_archive_stale_days"

// autoArchiveStaleDevices archives devices whose last SMART submission is older than
// web.devices.auto_archive_stale_days. It archives through AutoArchiveDevice, which also marks the
// device auto-archived, and removes archived devices from MQTT and Prometheus. Devices that never
// reported are left alone. This includes devices dropped by a failed smartctl --info scan (#969),
// which stop reporting and so age out like any other silent device.
func (m *MissedPingMonitor) autoArchiveStaleDevices(now time.Time) {
	days := m.appEngine.Config.GetInt(configKeyAutoArchiveStaleDays)
	if days <= 0 || m.ctx.Err() != nil {
		return
	}

	repo, err := m.getOrCreateRepo()
	if err != nil {
		m.logger.Errorf("Auto-archive: failed to get repository: %v", err)
		return
	}
	devices, err := repo.GetDevices(m.ctx)
	if err != nil {
		m.resetRepo()
		m.logger.Errorf("Auto-archive: failed to load devices: %v", err)
		return
	}
	lastSeenTimes, err := repo.GetDevicesLastSeenTimes(m.ctx)
	if err != nil {
		m.resetRepo()
		m.logger.Errorf("Auto-archive: failed to load last seen times: %v", err)
		return
	}

	settings, err := repo.LoadSettings(m.ctx)
	if err != nil || settings == nil {
		m.resetRepo()
		m.logger.Errorf("Auto-archive: failed to load settings: %v", err)
		return
	}
	globalMinutes := settings.Metrics.MissedPingTimeoutMinutes
	daysCutoff := time.Duration(days) * 24 * time.Hour
	m.warnOnce.Do(func() {
		global := (&models.Device{}).MissedPingTimeout(globalMinutes)
		if daysCutoff < global {
			m.logger.Warnf("%s (%d days) is shorter than the missed ping timeout (%v); devices are archived only after their own timeout", configKeyAutoArchiveStaleDays, days, global)
		}
	})

	var archived []notify.MissedPingDigestDevice
	for i := range devices {
		device := &devices[i]
		lastSeen, ok := lastSeenTimes[device.DeviceID]
		cutoff := max(daysCutoff, device.MissedPingTimeout(globalMinutes))
		if device.Archived || !ok || now.Sub(lastSeen) <= cutoff {
			continue
		}
		if err := repo.AutoArchiveDevice(m.ctx, device.DeviceID); err != nil {
			m.logger.Errorf("Auto-archive: failed to archive device %s: %v", device.DeviceID, err)
			continue
		}
		m.logger.Warnf("Auto-archived device %s (%s): not seen since %s (threshold: %d days)",
			device.DeviceID, device.DeviceName, lastSeen.Format(time.RFC3339), days)
		m.removeArchivedDeviceFromExports(device)
		archived = append(archived, notify.MissedPingDigestDevice{
			DeviceID: device.DeviceID, WWN: device.WWN, DeviceName: device.DeviceName,
			SerialNumber: device.SerialNumber, HostId: device.HostId, Label: device.Label, LastSeen: lastSeen,
		})
	}
	if len(archived) > 0 {
		m.sendAutoArchiveNotification(repo, archived, days, settings)
	}
}

func (m *MissedPingMonitor) removeArchivedDeviceFromExports(device *models.Device) {
	if m.appEngine.MqttPublisher != nil {
		m.appEngine.MqttPublisher.RemoveDevice(device)
	}
	if m.appEngine.MetricsCollector != nil {
		m.appEngine.MetricsCollector.RemoveDevice(device.DeviceID)
	}
}

func (m *MissedPingMonitor) sendAutoArchiveNotification(repo database.DeviceRepo, devices []notify.MissedPingDigestDevice, days int, settings *models.Settings) {
	notification := notify.NewAutoArchiveDigest(m.logger, m.appEngine.Config, devices, days)
	notification.LoadDatabaseUrls(m.ctx, repo)
	if gate := m.appEngine.NotificationGate; gate != nil {
		gate.TrySend(&notification, settings, false)
		return
	}
	if err := notification.Send(); err != nil {
		m.logger.Warnf("Auto-archive notification not sent: %v", err)
	}
}

func (m *MissedPingMonitor) sendMissedPingDigest(devices []notify.MissedPingDigestDevice, data *checkMissedPingsData) {
	notification := notify.NewMissedPingDigest(m.logger, m.appEngine.Config, devices, data.timeoutMinutes)
	notification.LoadDatabaseUrls(m.ctx, m.deviceRepo)

	// Route through the notification gate for rate limiting and quiet hours
	sent := false
	if gate := m.appEngine.NotificationGate; gate != nil && data.settings != nil {
		sent = gate.TrySend(&notification, data.settings, false)
	} else {
		// Fallback: send directly if gate not available
		if err := notification.Send(); err != nil {
			if err.Error() == "no notification endpoints configured" {
				m.logger.Warnf("Missed pings detected for %d device(s) but no notification endpoints are configured.", len(devices))
				return
			}
			m.logger.Errorf("Failed to send missed ping digest notification: %v", err)
			return
		}
		sent = true
	}

	if sent {
		// Mark all devices as notified
		m.mu.Lock()
		now := time.Now()
		for _, d := range devices {
			m.notifiedDevices[d.DeviceID] = now
		}
		m.mu.Unlock()

		m.logger.Infof("Sent missed ping digest notification for %d device(s)", len(devices))
	}
}

func (m *MissedPingMonitor) clearNotificationState(deviceID string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.notifiedDevices[deviceID]; exists {
		delete(m.notifiedDevices, deviceID)
		m.logger.Debugf("Cleared missed ping notification state for device %s (device is now healthy)", deviceID)
	}
}

// cleanupStaleNotifications removes entries from notifiedDevices for devices that no longer exist
func (m *MissedPingMonitor) cleanupStaleNotifications(currentDeviceIDs map[string]bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	for deviceID := range m.notifiedDevices {
		if !currentDeviceIDs[deviceID] {
			delete(m.notifiedDevices, deviceID)
			m.logger.Debugf("Cleaned up stale notification state for deleted device %s", deviceID)
		}
	}
}

// GetStatus returns a comprehensive snapshot of the monitor's current status for diagnostics
func (m *MissedPingMonitor) GetStatus(ctx context.Context) (*models.MissedPingStatusData, error) {
	// Get status timing information
	m.statusMu.RLock()
	lastCheck := m.lastCheckTime
	nextCheck := m.nextCheckTime
	lastErr := m.lastError
	lastErrTime := m.lastErrorTime
	m.statusMu.RUnlock()

	// Load current settings
	deviceRepo, err := m.getOrCreateRepo()
	if err != nil {
		return nil, fmt.Errorf("failed to access repository: %w", err)
	}

	settings, err := deviceRepo.LoadSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to load settings: %w", err)
	}
	timeoutMinutes, checkInterval, enabled := resolveMissedPingSettings(settings)

	// Get device counts
	devices, err := deviceRepo.GetDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get devices: %w", err)
	}
	monitoredDevices := countMonitoredDevices(devices)

	// Get last seen times from InfluxDB, then build the notified-device details
	lastSeenTimes, _ := deviceRepo.GetDevicesLastSeenTimes(ctx)
	notifiedDevices, notifiedDetails := m.buildNotifiedDeviceDetails(devices, lastSeenTimes)

	// Validate InfluxDB buckets
	influxStatus := m.validateInfluxDBBuckets(ctx, deviceRepo)

	// Check notification configuration
	notifyUrls := m.appEngine.Config.GetStringSlice("notify.urls")

	status := &models.MissedPingStatusData{
		Enabled:                enabled,
		TimeoutMinutes:         timeoutMinutes,
		CheckIntervalMinutes:   checkInterval,
		NotifyConfigured:       len(notifyUrls) > 0,
		NotifyEndpointCount:    len(notifyUrls),
		LastCheckTime:          lastCheck.Format(time.RFC3339),
		NextCheckTime:          nextCheck.Format(time.RFC3339),
		MonitorRunning:         m.ctx.Err() == nil,
		TotalDevices:           len(devices),
		MonitoredDevices:       monitoredDevices,
		NotifiedDevices:        notifiedDevices,
		NotifiedDevicesDetails: notifiedDetails,
		InfluxDBStatus:         influxStatus,
	}

	if lastErr != nil {
		status.LastError = lastErr.Error()
		status.LastErrorTime = lastErrTime.Format(time.RFC3339)
	}

	return status, nil
}

// resolveMissedPingSettings derives the effective timeout/interval/enabled values from settings,
// applying defaults when settings is nil or unset.
func resolveMissedPingSettings(settings *models.Settings) (timeoutMinutes, checkInterval int, enabled bool) {
	timeoutMinutes = DefaultMissedPingTimeoutMinutes
	checkInterval = DefaultMissedPingCheckIntervalMins
	if settings == nil {
		return timeoutMinutes, checkInterval, false
	}

	enabled = settings.Metrics.NotifyOnMissedPing
	if settings.Metrics.MissedPingTimeoutMinutes > 0 {
		timeoutMinutes = settings.Metrics.MissedPingTimeoutMinutes
	}
	if settings.Metrics.MissedPingCheckIntervalMins > 0 {
		checkInterval = settings.Metrics.MissedPingCheckIntervalMins
	}
	return timeoutMinutes, checkInterval, enabled
}

// countMonitoredDevices counts devices that are neither archived nor muted.
func countMonitoredDevices(devices []models.Device) int {
	count := 0
	for i := range devices {
		if !devices[i].Archived && !devices[i].Muted {
			count++
		}
	}
	return count
}

// buildNotifiedDeviceDetails snapshots the currently-notified devices with their names, WWNs, and
// last-seen times for the status response.
func (m *MissedPingMonitor) buildNotifiedDeviceDetails(devices []models.Device, lastSeenTimes map[string]time.Time) ([]string, []models.NotifiedDeviceInfo) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	notifiedDevices := make([]string, 0, len(m.notifiedDevices))
	notifiedDetails := make([]models.NotifiedDeviceInfo, 0, len(m.notifiedDevices))

	for devID, notifyTime := range m.notifiedDevices {
		notifiedDevices = append(notifiedDevices, devID)

		deviceName, deviceWWN := deviceNameAndWWN(devices, devID)

		// Get last seen time from InfluxDB (keyed by DeviceID)
		var lastSeenTime time.Time
		if lst, ok := lastSeenTimes[devID]; ok {
			lastSeenTime = lst
		}

		notifiedDetails = append(notifiedDetails, models.NotifiedDeviceInfo{
			DeviceID:         devID,
			WWN:              deviceWWN,
			DeviceName:       deviceName,
			NotificationTime: notifyTime.Format(time.RFC3339),
			LastSeenTime:     lastSeenTime.Format(time.RFC3339),
		})
	}
	return notifiedDevices, notifiedDetails
}

// deviceNameAndWWN returns the device name and WWN for the given device ID, or empty strings.
func deviceNameAndWWN(devices []models.Device, devID string) (string, string) {
	for i := range devices {
		if devices[i].DeviceID == devID {
			return devices[i].DeviceName, devices[i].WWN
		}
	}
	return "", ""
}

// validateInfluxDBBuckets checks if all required InfluxDB buckets exist
func (m *MissedPingMonitor) validateInfluxDBBuckets(ctx context.Context, repo database.DeviceRepo) models.InfluxDBStatusInfo {
	// Get base bucket name from config
	baseBucket := m.appEngine.Config.GetString("web.influxdb.bucket")

	// Expected buckets (same as used in GetDevicesLastSeenTimes query)
	expectedBuckets := []string{
		baseBucket,
		baseBucket + "_weekly",
		baseBucket + "_monthly",
		baseBucket + "_yearly",
	}

	// Query available buckets from InfluxDB
	availableBuckets, err := repo.GetAvailableInfluxDBBuckets(ctx)
	if err != nil {
		return models.InfluxDBStatusInfo{
			Available:      false,
			BucketsFound:   []string{},
			BucketsMissing: expectedBuckets,
			Error:          err.Error(),
		}
	}

	// Check which buckets exist
	bucketSet := make(map[string]bool)
	for _, bucket := range availableBuckets {
		bucketSet[bucket] = true
	}

	bucketsFound := []string{}
	bucketsMissing := []string{}

	for _, expected := range expectedBuckets {
		if bucketSet[expected] {
			bucketsFound = append(bucketsFound, expected)
		} else {
			bucketsMissing = append(bucketsMissing, expected)
		}
	}

	return models.InfluxDBStatusInfo{
		Available:      len(bucketsMissing) == 0,
		BucketsFound:   bucketsFound,
		BucketsMissing: bucketsMissing,
	}
}

// GetNotifiedDevicesCount returns the number of devices currently in the notified state (for testing)
func (m *MissedPingMonitor) GetNotifiedDevicesCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.notifiedDevices)
}

// IsDeviceNotified returns whether a device is currently in the notified state (for testing)
func (m *MissedPingMonitor) IsDeviceNotified(deviceID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, exists := m.notifiedDevices[deviceID]
	return exists
}
