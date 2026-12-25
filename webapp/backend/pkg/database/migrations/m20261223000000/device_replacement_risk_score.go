package m20261223000000

import "gorm.io/gorm"

// Device holds only the column this migration adds.
type Device struct {
	ReplacementRiskScore *int
}

func (Device) TableName() string {
	return "devices"
}

// Migrate adds devices.replacement_risk_score, which holds the score from the last SMART upload.
func Migrate(db *gorm.DB) error {
	if db.Migrator().HasColumn(&Device{}, "ReplacementRiskScore") {
		return nil
	}
	return db.Migrator().AddColumn(&Device{}, "ReplacementRiskScore")
}
