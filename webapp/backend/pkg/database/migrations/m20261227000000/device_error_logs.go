package m20261227000000

import (
	"time"

	"gorm.io/gorm"
)

// DeviceErrorLog is frozen at the schema this migration creates.
type DeviceErrorLog struct {
	CreatedAt      time.Time
	UpdatedAt      time.Time
	LastIncreaseAt *int64
	DeviceID       string `gorm:"primaryKey"`
	Source         string
	Entries        string `gorm:"type:text"`
	Count          int64
	LastIncreaseBy int64
	ObservedAt     int64
}

func (DeviceErrorLog) TableName() string {
	return "device_error_logs"
}

// Migrate adds the device_error_logs table, which holds the error log each drive last reported (#919).
func Migrate(db *gorm.DB) error {
	return db.AutoMigrate(&DeviceErrorLog{})
}
