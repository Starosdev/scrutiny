package m20261225000000

import "gorm.io/gorm"

// ZFSPool holds only the column this migration adds.
type ZFSPool struct {
	AcknowledgedErrors *string `gorm:"type:text"`
}

func (ZFSPool) TableName() string {
	return "zfs_pools"
}

// BtrfsFilesystem holds only the column this migration adds.
type BtrfsFilesystem struct {
	AcknowledgedErrors *string `gorm:"type:text"`
}

func (BtrfsFilesystem) TableName() string {
	return "btrfs_filesystems"
}

// Migrate adds acknowledged_errors, the error counters a user acknowledged as JSON, to zfs_pools
// and btrfs_filesystems.
func Migrate(db *gorm.DB) error {
	for _, table := range []interface{}{&ZFSPool{}, &BtrfsFilesystem{}} {
		if db.Migrator().HasColumn(table, "AcknowledgedErrors") {
			continue
		}
		if err := db.Migrator().AddColumn(table, "AcknowledgedErrors"); err != nil {
			return err
		}
	}
	return nil
}
