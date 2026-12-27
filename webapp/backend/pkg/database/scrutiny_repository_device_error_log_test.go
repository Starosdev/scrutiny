package database

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/stretchr/testify/require"
)

func ataErrorLogUpload(t *testing.T, log string, count int, observedAt int64) *collector.SmartInfo {
	t.Helper()
	table := ""
	if count > 0 {
		table = fmt.Sprintf(`{"error_number":%d,"lifetime_hours":100,"error_description":"Error: UNC"}`, count)
	}
	var info collector.SmartInfo
	require.NoError(t, json.Unmarshal([]byte(fmt.Sprintf(
		`{"device":{"protocol":"ATA"},"local_time":{"time_t":%d},"ata_smart_error_log":{%q:{"count":%d,"table":[%s]}}}`,
		observedAt, log, count, table)), &info))
	return &info
}

func TestSaveSmartAttributesPersistsErrorLog(t *testing.T) {
	repo := createDeviceSelfTestRepository(t)
	ctx := context.Background()
	require.NoError(t, repo.gormClient.Create(&models.Device{DeviceID: "device-1", WWN: "wwn-1", DeviceProtocol: "ATA"}).Error)

	missing, err := repo.GetDeviceErrorLog(ctx, "device-1")
	require.NoError(t, err)
	require.Nil(t, missing)

	info := loadSmartInfoFixture(t, filepath.Join("..", "models", "testdata", "smart-fail2.json"))
	_, err = repo.SaveSmartAttributes(ctx, "device-1", &info)
	require.NoError(t, err)

	log, err := repo.GetDeviceErrorLog(ctx, "device-1")
	require.NoError(t, err)
	require.Equal(t, int64(56), log.Count)
	require.Len(t, log.Entries, 5)
	require.Equal(t, "Error: IDNF at LBA = 0x06f57ae8 = 116751080", log.Entries[0].Description)
	require.Equal(t, 61957, *log.Entries[0].LifetimeHours)
	require.Nil(t, log.LastIncreaseAt, "the first upload is not a rise")
}

func TestSyncDeviceErrorLogTracksIncreases(t *testing.T) {
	repo := createDeviceSelfTestRepository(t)
	ctx := context.Background()
	device := &models.Device{DeviceID: "device-1"}
	at := func(value int64) *int64 { return &value }

	for _, step := range []struct {
		increaseAt *int64
		name       string
		log        string
		count      int
		observedAt int64
		wantCount  int64
		increaseBy int64
	}{
		{name: "first upload", log: "extended", count: 5, observedAt: 100, wantCount: 5},
		{name: "unchanged", log: "extended", count: 5, observedAt: 200, wantCount: 5},
		{name: "rise", log: "extended", count: 7, observedAt: 300, wantCount: 7, increaseAt: at(300), increaseBy: 2},
		{name: "same upload again keeps the rise", log: "extended", count: 7, observedAt: 300, wantCount: 7, increaseAt: at(300), increaseBy: 2},
		{name: "unchanged keeps the rise", log: "extended", count: 7, observedAt: 400, wantCount: 7, increaseAt: at(300), increaseBy: 2},
		{name: "older upload is ignored", log: "extended", count: 9, observedAt: 350, wantCount: 7, increaseAt: at(300), increaseBy: 2},
		{name: "lower count starts over", log: "extended", count: 1, observedAt: 500, wantCount: 1},
		{name: "rise after starting over", log: "extended", count: 2, observedAt: 600, wantCount: 2, increaseAt: at(600), increaseBy: 1},
		{name: "another log starts over", log: "summary", count: 50, observedAt: 700, wantCount: 50},
		{name: "cleared log", log: "summary", count: 0, observedAt: 800, wantCount: 0},
	} {
		require.NoError(t, repo.syncDeviceErrorLog(ctx, device, ataErrorLogUpload(t, step.log, step.count, step.observedAt), 200), step.name)
		log, err := repo.GetDeviceErrorLog(ctx, "device-1")
		require.NoError(t, err, step.name)
		require.Equal(t, step.wantCount, log.Count, step.name)
		require.Equal(t, step.increaseAt, log.LastIncreaseAt, step.name)
		require.Equal(t, step.increaseBy, log.LastIncreaseBy, step.name)
	}

	log, err := repo.GetDeviceErrorLog(ctx, "device-1")
	require.NoError(t, err)
	require.Empty(t, log.Entries, "entries are replaced, not added to")
	encoded, err := json.Marshal(log)
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"entries":[]`)

	// An upload without an error log keeps the stored one.
	require.NoError(t, repo.syncDeviceErrorLog(ctx, device, &collector.SmartInfo{}, 200))
	kept, err := repo.GetDeviceErrorLog(ctx, "device-1")
	require.NoError(t, err)
	require.Equal(t, int64(800), kept.ObservedAt)
}

func TestDeviceErrorLogEntriesResolveLifetime(t *testing.T) {
	entry := func(hours int) collector.ErrorLogEntry { return collector.ErrorLogEntry{LifetimeHours: &hours} }

	rows := deviceErrorLogEntries([]collector.ErrorLogEntry{entry(120), entry(100)}, 200)
	require.Equal(t, int64(120), *rows[0].EffectiveLifetimeHours)
	require.Equal(t, int64(100), *rows[1].EffectiveLifetimeHours)

	rows = deviceErrorLogEntries([]collector.ErrorLogEntry{entry(120)}, 70000)
	require.Nil(t, rows[0].EffectiveLifetimeHours, "120 hours or 120 hours after a rollover")
	require.Equal(t, 120, *rows[0].LifetimeHours)

	rows = deviceErrorLogEntries([]collector.ErrorLogEntry{{Number: 1}}, 200)
	require.Nil(t, rows[0].EffectiveLifetimeHours)

	require.Len(t, deviceErrorLogEntries(make([]collector.ErrorLogEntry, 256), 200), maxDeviceErrorLogEntries)
}

func TestMoveDeviceErrorLog(t *testing.T) {
	repo := createDeviceSelfTestRepository(t)
	ctx := context.Background()
	count := func(deviceID string) int64 {
		log, err := repo.GetDeviceErrorLog(ctx, deviceID)
		require.NoError(t, err)
		if log == nil {
			return -1
		}
		return log.Count
	}
	require.NoError(t, repo.gormClient.Create(&[]models.DeviceErrorLog{{DeviceID: "old", Count: 3}, {DeviceID: "older", Count: 1}}).Error)

	require.NoError(t, moveDeviceErrorLog(repo.gormClient, "old", "new"))
	require.Equal(t, int64(3), count("new"))
	require.Equal(t, int64(-1), count("old"))

	require.NoError(t, moveDeviceErrorLog(repo.gormClient, "older", "new"))
	require.Equal(t, int64(3), count("new"), "the surviving device keeps its own log")
	require.Equal(t, int64(-1), count("older"))
	require.Equal(t, int64(1), func() int64 {
		var rows int64
		require.NoError(t, repo.gormClient.Model(&models.DeviceErrorLog{}).Count(&rows).Error)
		return rows
	}())

	require.NoError(t, repo.gormClient.Migrator().DropTable(&models.DeviceErrorLog{}))
	require.NoError(t, moveDeviceErrorLog(repo.gormClient, "old", "new"))
}

func TestDeletingDevicesDeletesErrorLogs(t *testing.T) {
	repo := createDeviceRegisterTestRepository(t)
	withInfluxDeleteRecorder(t, repo)
	ctx := context.Background()
	createSharedWWNDevices(t, repo)
	require.NoError(t, repo.gormClient.Create(&[]models.DeviceErrorLog{{DeviceID: "device-a"}, {DeviceID: "device-unique"}}).Error)

	require.NoError(t, repo.DeleteDevice(ctx, "device-a"))

	var left []string
	require.NoError(t, repo.gormClient.Model(&models.DeviceErrorLog{}).Pluck("device_id", &left).Error)
	require.Equal(t, []string{"device-unique"}, left)
}
