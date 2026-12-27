package database

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/deviceid"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Device
////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

// insert device into DB (and update specified columns if device is already registered)
// update device fields that may change: (DeviceType, HostID)
func (sr *scrutinyRepository) RegisterDevice(ctx context.Context, dev models.Device) error {
	// Reject devices with no identifying information. A device must have at least
	// one of: device_name, model_name, serial_number, or wwn. Without any of these,
	// the generated device_id would be a deterministic UUID for the all-empty input,
	// which would create an orphan blank row in the devices table.
	if strings.TrimSpace(dev.DeviceName) == "" &&
		strings.TrimSpace(dev.ModelName) == "" &&
		strings.TrimSpace(dev.SerialNumber) == "" &&
		strings.TrimSpace(dev.WWN) == "" {
		return fmt.Errorf("cannot register device with no identifying information (device_name, model_name, serial_number, and wwn are all empty)")
	}

	// Compute deterministic device ID from model, serial, and WWN
	if dev.DeviceID == "" {
		dev.DeviceID = deviceid.GenerateWithFallback(dev.ModelName, dev.SerialNumber, dev.WWN, dev.DeviceName, dev.HostId)
	}

	updateColumns := []string{
		"host_id", "device_name", "device_type", "device_uuid",
		"device_serial_id", "device_label", "collector_version",
		"model_family", "model_name", "manufacturer", "wwn", "smart_support",
		"device_protocol", "interface_type", "interface_speed", "serial_number",
		"firmware", "rotation_speed", "capacity", "form_factor",
	}

	// Only update the custom label if the collector explicitly provides one.
	// This preserves labels set via the web UI when no config label is specified,
	// while allowing config-set labels to take precedence on every collector run.
	if len(dev.Label) > 0 {
		updateColumns = append(updateColumns, "label")
	}

	return sr.gormClient.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := sr.reconcileLegacyDeviceIdentity(tx, &dev); err != nil {
			return err
		}

		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "device_id"}},
			DoUpdates: clause.AssignmentColumns(updateColumns),
		}).Create(&dev).Error
	})
}

func (sr *scrutinyRepository) reconcileLegacyDeviceIdentity(tx *gorm.DB, incoming *models.Device) error {
	if strings.TrimSpace(incoming.WWN) == "" {
		return nil
	}

	var sameWWN []models.Device
	if err := tx.Where("wwn = ?", incoming.WWN).Find(&sameWWN).Error; err != nil {
		return fmt.Errorf("could not query existing devices by wwn: %w", err)
	}
	if len(sameWWN) == 0 {
		return nil
	}

	canonical, legacyCandidates := matchLegacyDeviceCandidates(sameWWN, incoming)
	if len(legacyCandidates) != 1 {
		return nil
	}

	return sr.mergeLegacyDevice(tx, canonical, &legacyCandidates[0], incoming)
}

// matchLegacyDeviceCandidates partitions devices sharing the incoming WWN into the canonical row
// (same DeviceID) and the legacy-identity candidates eligible for reconciliation.
func matchLegacyDeviceCandidates(sameWWN []models.Device, incoming *models.Device) (*models.Device, []models.Device) {
	var canonical *models.Device
	legacyCandidates := make([]models.Device, 0, len(sameWWN))
	for i := range sameWWN {
		if sameWWN[i].DeviceID == incoming.DeviceID {
			canonical = &sameWWN[i]
			continue
		}
		if isLegacyIdentityCandidate(&sameWWN[i], incoming) {
			legacyCandidates = append(legacyCandidates, sameWWN[i])
		}
	}
	return canonical, legacyCandidates
}

// mergeLegacyDevice reconciles a single legacy device row against the incoming identity: when a
// canonical row exists the legacy row is deleted (preserving the earlier created_at), otherwise the
// legacy row is re-keyed to the incoming DeviceID.
func (sr *scrutinyRepository) mergeLegacyDevice(tx *gorm.DB, canonical, legacy, incoming *models.Device) error {
	// Self-test history is keyed by device_id, so carry it to the surviving identity.
	if err := tx.Model(&models.DeviceSelfTest{}).
		Where("device_id = ?", legacy.DeviceID).
		Updates(map[string]interface{}{"device_id": incoming.DeviceID, "device_identity": incoming.DeviceID}).Error; err != nil {
		return fmt.Errorf("could not move self-test history to the reconciled device: %w", err)
	}
	if err := moveDeviceErrorLog(tx, legacy.DeviceID, incoming.DeviceID); err != nil {
		return err
	}

	if canonical != nil {
		if legacy.CreatedAt.Before(canonical.CreatedAt) {
			if err := tx.Model(&models.Device{}).
				Where(queryDeviceID, canonical.DeviceID).
				Update("created_at", legacy.CreatedAt).Error; err != nil {
				return fmt.Errorf("could not preserve created_at while deleting legacy device row: %w", err)
			}
		}
		if err := tx.Where(queryDeviceID, legacy.DeviceID).Delete(&models.Device{}).Error; err != nil {
			return fmt.Errorf("could not delete legacy device row: %w", err)
		}
		return nil
	}

	return tx.Model(&models.Device{}).
		Where(queryDeviceID, legacy.DeviceID).
		Update("device_id", incoming.DeviceID).Error
}

func isLegacyIdentityCandidate(existing *models.Device, incoming *models.Device) bool {
	if !strings.EqualFold(strings.TrimSpace(existing.WWN), strings.TrimSpace(incoming.WWN)) {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(existing.ModelName), strings.TrimSpace(incoming.ModelName)) {
		return false
	}
	if existing.HostId != "" && incoming.HostId != "" && existing.HostId != incoming.HostId {
		return false
	}

	existingSerial := strings.TrimSpace(existing.SerialNumber)
	incomingSerial := strings.TrimSpace(incoming.SerialNumber)
	if existingSerial != "" {
		return strings.EqualFold(existingSerial, incomingSerial)
	}
	return incomingSerial != ""
}

// get a list of all devices (only device metadata, no SMART data)
func (sr *scrutinyRepository) GetDevices(ctx context.Context) ([]models.Device, error) {
	//Get a list of all the active devices.
	devices := []models.Device{}
	if err := sr.gormClient.WithContext(ctx).Find(&devices).Error; err != nil {
		return nil, fmt.Errorf("Could not get device summary from DB: %v", err)
	}
	if err := sr.attachDeviceEnduranceOverrides(ctx, devices); err != nil {
		return nil, err
	}
	return devices, nil
}

// update device (only metadata) from collector
func (sr *scrutinyRepository) UpdateDevice(ctx context.Context, deviceID string, collectorSmartData *collector.SmartInfo) (models.Device, error) {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return device, fmt.Errorf(errDeviceNotFound, err)
	}

	err := device.UpdateFromCollectorSmartInfo(*collectorSmartData)
	if err != nil {
		return device, err
	}
	if err := sr.gormClient.Model(&device).Updates(device).Error; err != nil {
		return device, err
	}
	// Explicitly update device_status to handle zero values, since GORM's Updates(struct)
	// silently skips zero-value fields and DeviceStatusPassed is 0.
	return device, sr.gormClient.Model(&device).Update("device_status", device.DeviceStatus).Error
}

// Update Device Status
func (sr *scrutinyRepository) UpdateDeviceStatus(ctx context.Context, deviceID string, status pkg.DeviceStatus) (models.Device, error) {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return device, fmt.Errorf(errDeviceNotFound, err)
	}

	device.DeviceStatus = pkg.DeviceStatusSet(device.DeviceStatus, status)
	return device, sr.gormClient.Model(&device).Updates(device).Error
}

// ResetDeviceStatus clears all failure flags when device SMART data shows all attributes passing
func (sr *scrutinyRepository) ResetDeviceStatus(ctx context.Context, deviceID string) (models.Device, error) {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return device, fmt.Errorf(errDeviceNotFound, err)
	}

	device.DeviceStatus = pkg.DeviceStatusPassed
	// Use map-based update because GORM's Updates(struct) silently skips zero-value fields,
	// and DeviceStatusPassed is 0. Without this, the device_status column is never actually
	// reset in the database.
	return device, sr.gormClient.Model(&device).Updates(map[string]interface{}{
		"device_status": pkg.DeviceStatusPassed,
	}).Error
}

// RecalculateDeviceStatusFromHistory re-evaluates device status from stored SMART data
// with current overrides applied. Used when overrides are added/modified/deleted.
func (sr *scrutinyRepository) RecalculateDeviceStatusFromHistory(ctx context.Context, deviceID string) error {
	// 1. Get device to know its protocol and current status
	device, err := sr.GetDeviceDetails(ctx, deviceID)
	if err != nil {
		return fmt.Errorf("could not get device: %w", err)
	}

	// 2. Get latest SMART entry from InfluxDB
	smartHistory, err := sr.GetSmartAttributeHistory(ctx, device.DeviceID, "week", 1, 0, nil)
	if err != nil {
		return fmt.Errorf("could not get SMART history: %w", err)
	}
	if len(smartHistory) == 0 {
		// No SMART data yet, nothing to recalculate
		return nil
	}
	latestSmart := smartHistory[0]

	// 3. Get merged overrides (config + database)
	mergedOverrides := sr.GetMergedOverrides(ctx)

	newStatus, hasForcedFailure := recalculateStatusFromSmart(sr.appConfig, &device, &latestSmart, mergedOverrides)

	// Note: Delta evaluation for cumulative counter attributes (e.g., attribute 199) is already
	// reflected in the stored InfluxDB data. When SaveSmartAttributes writes to InfluxDB, the
	// delta-suppressed status is persisted, so no additional delta evaluation is needed here.
	// Re-applying it would overwrite the override-computed newStatus above.

	// 5. Update device status if changed
	if err := sr.persistRecalculatedDeviceStatus(ctx, deviceID, &device, newStatus); err != nil {
		return err
	}

	// 6. Update has_forced_failure flag if changed
	if hasForcedFailure != device.HasForcedFailure {
		if err := sr.UpdateDeviceHasForcedFailure(ctx, deviceID, hasForcedFailure); err != nil {
			return fmt.Errorf("could not update has_forced_failure: %w", err)
		}
		sr.logger.Infof("Device %s has_forced_failure updated to %v after override change", deviceID, hasForcedFailure)
	}

	return nil
}

func recalculateStatusFromSmart(cfg config.Interface, device *models.Device, latestSmart *measurements.Smart, mergedOverrides []overrides.AttributeOverride) (pkg.DeviceStatus, bool) {
	newStatus := pkg.DeviceStatusPassed
	hasForcedFailure := false
	attrFailedSmart := false
	ignoredFailedSmart := false
	for attrID, attr := range latestSmart.Attributes {
		originalStatus := attr.GetStatus()
		attrStatus, ignored, forcedFailure := recalculatedAttributeStatus(device, attrID, attr, mergedOverrides)
		if ignored {
			if pkg.AttributeStatusHas(originalStatus, pkg.AttributeStatusFailedSmart) {
				ignoredFailedSmart = true
			}
			continue
		}
		if forcedFailure {
			hasForcedFailure = true
		}
		// Match ingest: failures.transient.ata attributes never fail the device.
		if isTransientForDevice(cfg, device, attrID) {
			continue
		}
		if pkg.AttributeStatusHas(attrStatus, pkg.AttributeStatusFailedScrutiny) {
			newStatus = pkg.DeviceStatusSet(newStatus, pkg.DeviceStatusFailedScrutiny)
		}
		if pkg.AttributeStatusHas(attrStatus, pkg.AttributeStatusFailedSmart) {
			attrFailedSmart = true
		}
	}
	// Measurements stored before smart_status_failed existed do not say whether smartctl's overall
	// status failed. For those, keep the device's FailedSmart bit unless the only evidence for it was
	// an attribute that an override now ignores.
	if latestSmart.OverallHealthFailed || attrFailedSmart || (pkg.DeviceStatusHas(device.DeviceStatus, pkg.DeviceStatusFailedSmart) && !ignoredFailedSmart) {
		newStatus = pkg.DeviceStatusSet(newStatus, pkg.DeviceStatusFailedSmart)
	}
	return newStatus, hasForcedFailure
}

func isTransientForDevice(cfg config.Interface, device *models.Device, attrID string) bool {
	if device.DeviceProtocol != pkg.DeviceProtocolAta {
		return false
	}
	id, err := strconv.Atoi(attrID)
	return err == nil && measurements.IsTransientAtaAttribute(cfg, id)
}

func recalculatedAttributeStatus(device *models.Device, attrID string, attr measurements.SmartAttribute, mergedOverrides []overrides.AttributeOverride) (pkg.AttributeStatus, bool, bool) {
	attrStatus := attr.GetStatus()
	result := overrides.ApplyWithOverrides(mergedOverrides, device.DeviceProtocol, attrID, device.DeviceID, device.WWN)
	if result == nil {
		return attrStatus, false, false
	}
	ignored, forcedFailure := measurements.ApplyOverrideToAttribute(attr, result)
	return attr.GetStatus(), ignored, forcedFailure
}

func (sr *scrutinyRepository) persistRecalculatedDeviceStatus(ctx context.Context, deviceID string, device *models.Device, newStatus pkg.DeviceStatus) error {
	if newStatus == device.DeviceStatus {
		return nil
	}
	if newStatus == pkg.DeviceStatusPassed {
		if _, err := sr.ResetDeviceStatus(ctx, deviceID); err != nil {
			return fmt.Errorf("could not reset device status: %w", err)
		}
		sr.logger.Infof("Device %s status recalculated to passed after override change", deviceID)
		return nil
	}
	// Map-based update writes the exact bitset, so a bit can also be cleared.
	if err := sr.gormClient.WithContext(ctx).Model(&models.Device{}).Where(queryDeviceID, deviceID).
		Update("device_status", newStatus).Error; err != nil {
		return fmt.Errorf("could not update device status: %w", err)
	}
	sr.logger.Infof("Device %s status recalculated to %d after override change", deviceID, newStatus)
	return nil
}

func (sr *scrutinyRepository) GetDeviceDetails(ctx context.Context, deviceID string) (models.Device, error) {
	var device models.Device

	sr.logger.Debugln("GetDeviceDetails from GORM")

	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return models.Device{}, err
	}
	devices := []models.Device{device}
	if err := sr.attachDeviceEnduranceOverrides(ctx, devices); err != nil {
		return models.Device{}, err
	}
	device = devices[0]

	return device, nil
}

func (sr *scrutinyRepository) GetDeviceByID(ctx context.Context, deviceID string) (models.Device, error) {
	return sr.GetDeviceDetails(ctx, deviceID)
}

// GetDeviceByWWN returns the one device holding a WWN. It returns ErrAmbiguousWWN when
// several devices share the WWN, instead of picking one of them.
func (sr *scrutinyRepository) GetDeviceByWWN(ctx context.Context, wwn string) (models.Device, error) {
	var devices []models.Device
	if err := sr.gormClient.WithContext(ctx).Where("wwn = ?", wwn).Limit(2).Find(&devices).Error; err != nil {
		return models.Device{}, fmt.Errorf("could not find device by wwn: %w", err)
	}
	switch len(devices) {
	case 0:
		return models.Device{}, fmt.Errorf("could not find device by wwn: %w", gorm.ErrRecordNotFound)
	case 1:
		return devices[0], nil
	default:
		return models.Device{}, fmt.Errorf("%w: %s", ErrAmbiguousWWN, wwn)
	}
}

// UpdateDeviceArchived sets a device's archived state on a user's request, or unarchives an
// auto-archived device that reports again. It clears
// auto_archived, so a device the user archived or unarchived is never treated as auto-archived.
func (sr *scrutinyRepository) UpdateDeviceArchived(ctx context.Context, deviceID string, archived bool) error {
	return sr.setDeviceArchived(ctx, deviceID, archived, false)
}

// AutoArchiveDevice archives a device for the missed-ping monitor and records that it did so.
func (sr *scrutinyRepository) AutoArchiveDevice(ctx context.Context, deviceID string) error {
	return sr.setDeviceArchived(ctx, deviceID, true, true)
}

func (sr *scrutinyRepository) setDeviceArchived(ctx context.Context, deviceID string, archived, auto bool) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf(errDeviceNotFound, err)
	}

	return sr.gormClient.WithContext(ctx).Model(&device).
		Updates(map[string]interface{}{"archived": archived, "auto_archived": auto}).Error
}

// Update Device Muted State
func (sr *scrutinyRepository) UpdateDeviceMuted(ctx context.Context, deviceID string, muted bool) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf(errDeviceNotFound, err)
	}

	return sr.gormClient.Model(&device).Update("muted", muted).Error
}

// Update Device Label (custom user-provided name)
func (sr *scrutinyRepository) UpdateDeviceLabel(ctx context.Context, deviceID string, label string) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf(errDeviceNotFound, err)
	}

	return sr.gormClient.Model(&device).Update("label", label).Error
}

func (sr *scrutinyRepository) UpdateDeviceMaxTBW(ctx context.Context, deviceID string, maxTBW float64) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf(errDeviceNotFound, err)
	}
	if device.WWN == "" {
		return fmt.Errorf("could not update max_tbw for device without WWN")
	}
	override := models.DeviceEnduranceOverride{
		WWN:    device.WWN,
		MaxTBW: maxTBW,
	}
	return sr.gormClient.WithContext(ctx).Save(&override).Error
}

// Update Device Smart Display Mode (user preference for attribute value display)
func (sr *scrutinyRepository) UpdateDeviceSmartDisplayMode(ctx context.Context, deviceID string, mode string) error {
	// Validate mode is one of the allowed values
	validModes := map[string]bool{"scrutiny": true, "raw": true, "normalized": true}
	if !validModes[mode] {
		return fmt.Errorf("invalid smart_display_mode: %s (must be 'scrutiny', 'raw', or 'normalized')", mode)
	}

	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf(errDeviceNotFound, err)
	}

	return sr.gormClient.Model(&device).Update("smart_display_mode", mode).Error
}

// UpdateDeviceHasForcedFailure updates the has_forced_failure flag for a device.
// This flag indicates when an override with action=force_status, status=failed was applied.
// When true, the frontend should show the device as failed regardless of threshold setting.
func (sr *scrutinyRepository) UpdateDeviceHasForcedFailure(ctx context.Context, deviceID string, hasForcedFailure bool) error {
	return sr.gormClient.WithContext(ctx).Model(&models.Device{}).Where(queryDeviceID, deviceID).Update("has_forced_failure", hasForcedFailure).Error
}

// UpdateDeviceReplacementRiskScore stores the replacement risk score computed for a SMART upload.
func (sr *scrutinyRepository) UpdateDeviceReplacementRiskScore(ctx context.Context, deviceID string, score int) error {
	return sr.gormClient.WithContext(ctx).Model(&models.Device{}).Where(queryDeviceID, deviceID).Update("replacement_risk_score", score).Error
}

// Update Device Missed Ping Timeout Override (0 = use global setting)
func (sr *scrutinyRepository) UpdateDeviceMissedPingTimeout(ctx context.Context, deviceID string, timeoutMinutes int) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf("could not get device from DB: %v", err)
	}

	return sr.gormClient.Model(&device).Update("missed_ping_timeout_override", timeoutMinutes).Error
}

func (sr *scrutinyRepository) DeleteDevice(ctx context.Context, deviceID string) error {
	var device models.Device
	if err := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).First(&device).Error; err != nil {
		return fmt.Errorf("could not find device: %w", err)
	}
	// Decide before the row goes: once it is deleted, a WWN it shared would look unique.
	wwnUnique, err := sr.wwnIsUnique(ctx, device.WWN)
	if err != nil {
		return err
	}

	// Delete the history first and keep the row until that succeeds. With the row gone, history left by
	// a failed delete would belong to no device, or to whichever device later holds the WWN alone, and
	// the delete could not be retried.
	if err := sr.deleteDeviceInfluxHistory(ctx, &device, wwnUnique); err != nil {
		return err
	}

	return sr.gormClient.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where(queryDeviceID, deviceID).Delete(&models.DeviceErrorLog{}).Error; err != nil {
			return fmt.Errorf("could not delete the error log: %w", err)
		}
		return tx.Where(queryDeviceID, deviceID).Delete(&models.Device{}).Error
	})
}

func (sr *scrutinyRepository) attachDeviceEnduranceOverrides(ctx context.Context, devices []models.Device) error {
	if len(devices) == 0 {
		return nil
	}

	wwns := make([]string, 0, len(devices))
	for i := range devices {
		if devices[i].WWN != "" {
			wwns = append(wwns, devices[i].WWN)
		}
	}
	if len(wwns) == 0 {
		return nil
	}

	overrides := []models.DeviceEnduranceOverride{}
	if err := sr.gormClient.WithContext(ctx).Where("wwn IN ?", wwns).Find(&overrides).Error; err != nil {
		return fmt.Errorf("could not get device endurance overrides from DB: %v", err)
	}

	overrideByWWN := make(map[string]float64, len(overrides))
	for _, override := range overrides {
		overrideByWWN[override.WWN] = override.MaxTBW
	}

	for i := range devices {
		if maxTBW, ok := overrideByWWN[devices[i].WWN]; ok {
			value := maxTBW
			devices[i].MaxTBW = &value
		}
	}
	return nil
}
