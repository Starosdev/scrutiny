package database

import (
	"context"
	"fmt"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"gorm.io/gorm"
)

// maxDeviceErrorLogEntries bounds the stored entries for collectors that request more than the
// 8 (ATA) or 16 (NVMe) that smartctl --xall reports.
const maxDeviceErrorLogEntries = 20

// syncDeviceErrorLog replaces the stored error log of a device with the one in the upload. An
// upload without an error log keeps the stored one.
func (sr *scrutinyRepository) syncDeviceErrorLog(ctx context.Context, device *models.Device, collectorSmartData *collector.SmartInfo, powerOnHours int64) error {
	log := collectorSmartData.ErrorLog()
	if log == nil {
		return nil
	}
	observedAt := collectorSmartData.LocalTime.TimeT
	if observedAt <= 0 {
		observedAt = time.Now().Unix()
	}
	row := models.DeviceErrorLog{
		DeviceID: device.DeviceID, Source: log.Source, Count: log.Count, ObservedAt: observedAt,
		Entries: deviceErrorLogEntries(log.Entries, powerOnHours),
	}

	return sr.gormClient.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var previous models.DeviceErrorLog
		found := tx.Where(queryDeviceID, device.DeviceID).Limit(1).Find(&previous)
		if found.Error != nil {
			return fmt.Errorf("could not read the stored error log: %w", found.Error)
		}
		if found.RowsAffected > 0 {
			// Replayed older collections must not replace a newer log.
			if previous.ObservedAt > observedAt {
				return nil
			}
			row.CreatedAt = previous.CreatedAt
			// A lower count means the counter was reset or wrapped, and another source counts
			// separately. Both start over from the new count.
			if previous.Source == row.Source && row.Count >= previous.Count {
				row.LastIncreaseAt, row.LastIncreaseBy = previous.LastIncreaseAt, previous.LastIncreaseBy
				if row.Count > previous.Count {
					row.LastIncreaseAt, row.LastIncreaseBy = &observedAt, row.Count-previous.Count
				}
			}
		}
		if err := tx.Save(&row).Error; err != nil {
			return fmt.Errorf("could not save the error log: %w", err)
		}
		return nil
	})
}

func deviceErrorLogEntries(entries []collector.ErrorLogEntry, powerOnHours int64) []models.DeviceErrorLogEntry {
	entries = entries[:min(len(entries), maxDeviceErrorLogEntries)]
	rows := make([]models.DeviceErrorLogEntry, len(entries))
	// ATA error log and self-test log entries carry the same wrapping lifetime counter.
	var lifetimes []collector.AtaSmartSelfTestLogEntry
	for i, entry := range entries {
		rows[i] = models.DeviceErrorLogEntry{Number: entry.Number, Description: entry.Description, LifetimeHours: entry.LifetimeHours}
		if entry.LifetimeHours != nil {
			lifetimes = append(lifetimes, collector.AtaSmartSelfTestLogEntry{LifetimeHours: *entry.LifetimeHours})
		}
	}
	if len(lifetimes) != len(rows) {
		return rows
	}
	minimum, maximum := selfTestLifetimeBounds(lifetimes, powerOnHours)
	for i := range rows {
		if maximum[i] >= 0 && minimum[i] == maximum[i] {
			rows[i].EffectiveLifetimeHours = &maximum[i]
		}
	}
	return rows
}

// GetDeviceErrorLog returns the error log a device last reported, or nil when it never reported one.
func (sr *scrutinyRepository) GetDeviceErrorLog(ctx context.Context, deviceID string) (*models.DeviceErrorLog, error) {
	var log models.DeviceErrorLog
	found := sr.gormClient.WithContext(ctx).Where(queryDeviceID, deviceID).Limit(1).Find(&log)
	if found.Error != nil {
		return nil, fmt.Errorf("could not get device error log from DB: %w", found.Error)
	}
	if found.RowsAffected == 0 {
		return nil, nil
	}
	return &log, nil
}

// moveDeviceErrorLog carries the error log to the device_id that survives a merge or re-key. A log
// the surviving device already has is kept. The table is absent when a migration older than it runs.
func moveDeviceErrorLog(tx *gorm.DB, from, to string) error {
	if !tx.Migrator().HasTable(&models.DeviceErrorLog{}) {
		return nil
	}
	var existing int64
	if err := tx.Model(&models.DeviceErrorLog{}).Where(queryDeviceID, to).Count(&existing).Error; err != nil {
		return fmt.Errorf("could not look up the error log of device %s: %w", to, err)
	}
	moved := tx.Model(&models.DeviceErrorLog{}).Where(queryDeviceID, from)
	if existing > 0 {
		moved = moved.Delete(&models.DeviceErrorLog{})
	} else {
		moved = moved.Update("device_id", to)
	}
	if moved.Error != nil {
		return fmt.Errorf("could not move the error log of device %s: %w", from, moved.Error)
	}
	return nil
}
