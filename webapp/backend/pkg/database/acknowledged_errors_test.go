package database

import (
	"context"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database/migrations/m20261225000000"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestZFSPoolAcknowledgedErrors(t *testing.T) {
	repo := createZFSTestRepository(t)
	ctx := context.Background()
	scrubbed := time.Date(2026, 12, 1, 3, 0, 0, 0, time.UTC)
	upload := func(checksum int64) models.ZFSPool {
		return models.ZFSPool{GUID: "1", Status: models.ZFSPoolStatusOnline, TotalReadErrors: 1, TotalChecksumErrors: checksum,
			ScrubState: models.ZFSScrubStateFinished, ScrubErrorsCount: 2, ScrubEndTime: &scrubbed}
	}
	details := func() models.ZFSPool {
		pool, err := repo.GetZFSPoolDetails(ctx, "1")
		require.NoError(t, err)
		return pool
	}

	first := upload(5)
	first.AcknowledgedErrors = first.ErrorState(time.Now())
	require.NoError(t, repo.RegisterZFSPool(ctx, first))
	require.Nil(t, details().AcknowledgedErrors, "an upload cannot acknowledge")
	require.True(t, details().UnacknowledgedErrors)

	require.NoError(t, repo.UpdateZFSPoolAcknowledged(ctx, "1", true))
	acknowledged := details().AcknowledgedErrors
	require.NotNil(t, acknowledged)
	require.Equal(t, int64(5), acknowledged.ChecksumErrors)
	require.True(t, scrubbed.Equal(*acknowledged.ScrubEndTime))
	require.False(t, acknowledged.At.IsZero())
	require.False(t, details().UnacknowledgedErrors)

	require.NoError(t, repo.RegisterZFSPool(ctx, upload(5)))
	require.False(t, details().UnacknowledgedErrors, "an unchanged upload keeps the acknowledgment")

	require.NoError(t, repo.RegisterZFSPool(ctx, upload(0)))
	require.Equal(t, int64(0), details().AcknowledgedErrors.ChecksumErrors, "a host reset drops the acknowledged counter")
	require.Equal(t, int64(1), details().AcknowledgedErrors.ReadErrors, "the other counters stay acknowledged")
	require.False(t, details().UnacknowledgedErrors)
	require.NoError(t, repo.RegisterZFSPool(ctx, upload(3)))
	require.True(t, details().UnacknowledgedErrors, "errors after the reset are new even below the old value")

	require.NoError(t, repo.UpdateZFSPoolAcknowledged(ctx, "1", false))
	require.Nil(t, details().AcknowledgedErrors)
	require.True(t, details().UnacknowledgedErrors)

	require.Error(t, repo.UpdateZFSPoolAcknowledged(ctx, "missing", true))
}

func TestBtrfsFilesystemAcknowledgedErrors(t *testing.T) {
	repo := createBtrfsTestRepository(t)
	ctx := context.Background()
	const uuid = "11111111-2222-3333-4444-555555551136"
	upload := func(write int64) *models.BtrfsFilesystem {
		return &models.BtrfsFilesystem{UUID: uuid, Status: models.BtrfsFilesystemStatusOnline,
			Devices: []models.BtrfsDevice{{DeviceID: 1, ReadIOErrors: 1}, {DeviceID: 2, WriteIOErrors: write}}}
	}
	details := func() models.BtrfsFilesystem {
		filesystem, err := repo.GetBtrfsFilesystemDetails(ctx, uuid)
		require.NoError(t, err)
		return filesystem
	}

	first := upload(5)
	first.AcknowledgedErrors = first.ErrorState(time.Now())
	require.NoError(t, repo.RegisterBtrfsFilesystem(ctx, first))
	require.Nil(t, details().AcknowledgedErrors, "an upload cannot acknowledge")
	require.True(t, details().UnacknowledgedErrors)

	require.NoError(t, repo.UpdateBtrfsFilesystemAcknowledged(ctx, uuid, true))
	require.Len(t, details().AcknowledgedErrors.Devices, 2)
	require.False(t, details().UnacknowledgedErrors)

	require.NoError(t, repo.RegisterBtrfsFilesystem(ctx, upload(0)))
	require.Equal(t, []models.BtrfsDeviceState{{DeviceID: 1, ReadIOErrors: 1}, {DeviceID: 2}}, details().AcknowledgedErrors.Devices)
	require.False(t, details().UnacknowledgedErrors)
	require.NoError(t, repo.RegisterBtrfsFilesystem(ctx, upload(3)))
	require.True(t, details().UnacknowledgedErrors, "errors after the reset are new even below the old value")

	require.NoError(t, repo.UpdateBtrfsFilesystemAcknowledged(ctx, uuid, false))
	require.Nil(t, details().AcknowledgedErrors)

	require.Error(t, repo.UpdateBtrfsFilesystemAcknowledged(ctx, "missing", true))
}

func TestMigrateAcknowledgedErrorsAddsColumns(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE zfs_pools (guid text PRIMARY KEY)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE btrfs_filesystems (uuid text PRIMARY KEY)`).Error)
	require.NoError(t, db.Exec(`INSERT INTO zfs_pools (guid) VALUES ('1')`).Error)

	require.NoError(t, m20261225000000.Migrate(db))
	require.NoError(t, m20261225000000.Migrate(db), "running it again changes nothing")

	require.True(t, db.Migrator().HasColumn("zfs_pools", "acknowledged_errors"))
	require.True(t, db.Migrator().HasColumn("btrfs_filesystems", "acknowledged_errors"))
	var pool models.ZFSPool
	require.NoError(t, db.Select("guid", "acknowledged_errors").First(&pool).Error)
	require.Nil(t, pool.AcknowledgedErrors)
}
