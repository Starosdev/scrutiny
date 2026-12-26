package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

// collectorRouter serves the ZFS and Btrfs collector routes over a repository that keeps the last
// registered state, and counts delivered notifications.
func collectorRouter(t *testing.T, repeat bool, settingsErr error) (router *gin.Engine, deliveries *atomic.Int32) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	deliveries = &atomic.Int32{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		deliveries.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	cfg, err := config.Create()
	require.NoError(t, err)
	cfg.Set("notify.urls", []string{server.URL})
	var settings *models.Settings
	if settingsErr == nil {
		settings = &models.Settings{}
		settings.ApplyDefaults()
		settings.Metrics.RepeatNotifications = repeat
	}

	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	repo.EXPECT().LoadSettings(gomock.Any()).Return(settings, settingsErr).AnyTimes()
	repo.EXPECT().GetNotifyUrls(gomock.Any()).Return(nil, nil).AnyTimes()

	pools := map[string]models.ZFSPool{}
	repo.EXPECT().GetZFSPoolDetails(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, guid string) (models.ZFSPool, error) {
		if pool, ok := pools[guid]; ok {
			return pool, nil
		}
		return models.ZFSPool{}, gorm.ErrRecordNotFound
	}).AnyTimes()
	store := func(_ context.Context, pool models.ZFSPool) error {
		pool.Muted = pools[pool.GUID].Muted
		if pool.Name == "muted" {
			pool.Muted = true
		}
		pools[pool.GUID] = pool
		return nil
	}
	repo.EXPECT().RegisterZFSPool(gomock.Any(), gomock.Any()).DoAndReturn(store).AnyTimes()
	repo.EXPECT().RegisterZFSPoolInventory(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, _ string, reported []models.ZFSPool) error {
		for i := range reported {
			_ = store(ctx, reported[i])
		}
		return nil
	}).AnyTimes()
	repo.EXPECT().SaveZFSPoolMetrics(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	filesystems := map[string]models.BtrfsFilesystem{}
	repo.EXPECT().GetBtrfsFilesystemDetails(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, uuid string) (models.BtrfsFilesystem, error) {
		if filesystem, ok := filesystems[uuid]; ok {
			return filesystem, nil
		}
		return models.BtrfsFilesystem{}, gorm.ErrRecordNotFound
	}).AnyTimes()
	repo.EXPECT().RegisterBtrfsFilesystem(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, filesystem *models.BtrfsFilesystem) error {
		filesystems[filesystem.UUID] = *filesystem
		return nil
	}).AnyTimes()
	repo.EXPECT().SaveBtrfsMetrics(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	router = gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("DEVICE_REPOSITORY", repo)
		c.Set("LOGGER", logrus.WithField("test", t.Name()))
		c.Set("CONFIG", cfg)
		c.Set("NOTIFICATION_GATE", notify.NewNotificationGate(logrus.New()))
		c.Next()
	})
	router.POST("/zfs/pools/register", handler.RegisterZFSPools)
	router.POST("/zfs/pool/:guid/metrics", handler.UploadZFSPoolMetrics)
	router.POST("/btrfs/filesystems/register", handler.RegisterBtrfsFilesystems)
	router.POST("/btrfs/filesystem/:uuid/metrics", handler.UploadBtrfsMetrics)
	return router, deliveries
}

func postCollectorJSON(t *testing.T, router *gin.Engine, path string, payload interface{}) {
	t.Helper()
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	w := httptest.NewRecorder()
	req, err := http.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code, path)
}

// The collectors register the full state and then upload the same state as metrics, so the state
// before the run is gone by the time the metrics arrive.
func TestCollectorRunNotifiesOncePerProblem(t *testing.T) {
	const guid = "1234567890"
	const uuid = "11111111-2222-3333-4444-555555555555"
	pool := func(status models.ZFSPoolStatus, checksum int64) models.ZFSPool {
		return models.ZFSPool{GUID: guid, Status: status, TotalChecksumErrors: checksum}
	}
	zfsRun := func(hostID string) func(*testing.T, *gin.Engine, models.ZFSPoolStatus, int64) {
		return func(t *testing.T, router *gin.Engine, status models.ZFSPoolStatus, errorCount int64) {
			t.Helper()
			current := pool(status, errorCount)
			current.HostID = hostID
			postCollectorJSON(t, router, "/zfs/pools/register", models.ZFSPoolWrapper{HostID: hostID, Complete: hostID != "", Data: []models.ZFSPool{current}})
			postCollectorJSON(t, router, "/zfs/pool/"+guid+"/metrics", current)
		}
	}
	btrfsRun := func(t *testing.T, router *gin.Engine, status models.ZFSPoolStatus, errorCount int64) {
		t.Helper()
		current := models.BtrfsFilesystem{UUID: uuid, Status: models.BtrfsFilesystemStatus(status), Devices: []models.BtrfsDevice{{DeviceID: 1, WriteIOErrors: errorCount}}}
		postCollectorJSON(t, router, "/btrfs/filesystems/register", models.BtrfsFilesystemWrapper{Data: []models.BtrfsFilesystem{current}})
		postCollectorJSON(t, router, "/btrfs/filesystem/"+uuid+"/metrics", current)
	}

	for name, run := range map[string]func(*testing.T, *gin.Engine, models.ZFSPoolStatus, int64){
		"zfs inventory":       zfsRun("host-a"),
		"zfs without host id": zfsRun(""),
		"btrfs":               btrfsRun,
	} {
		t.Run(name+" repeat off", func(t *testing.T) {
			router, deliveries := collectorRouter(t, false, nil)
			run(t, router, models.ZFSPoolStatusOnline, 0)
			require.Equal(t, int32(0), deliveries.Load(), "healthy")
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			require.Equal(t, int32(1), deliveries.Load(), "became degraded")
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			require.Equal(t, int32(1), deliveries.Load(), "still degraded")
			run(t, router, models.ZFSPoolStatusDegraded, 2)
			require.Equal(t, int32(2), deliveries.Load(), "new errors")
		})
		t.Run(name+" first run with a problem, repeat off", func(t *testing.T) {
			router, deliveries := collectorRouter(t, false, nil)
			run(t, router, models.ZFSPoolStatusDegraded, 1)
			require.Equal(t, int32(1), deliveries.Load())
		})
		t.Run(name+" repeat on", func(t *testing.T) {
			router, deliveries := collectorRouter(t, true, nil)
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			require.Equal(t, int32(2), deliveries.Load(), "one per run, not one per request")
		})
		t.Run(name+" unreadable settings", func(t *testing.T) {
			router, deliveries := collectorRouter(t, false, errors.New("settings unavailable"))
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			run(t, router, models.ZFSPoolStatusDegraded, 0)
			require.Equal(t, int32(1), deliveries.Load(), "treated as repeat off by both requests")
		})
	}
}

func TestRegisterZFSPoolsStaysSilentForAMutedPool(t *testing.T) {
	router, deliveries := collectorRouter(t, false, nil)
	register := func(status models.ZFSPoolStatus) {
		postCollectorJSON(t, router, "/zfs/pools/register", models.ZFSPoolWrapper{Data: []models.ZFSPool{{GUID: "1234567890", Name: "muted", Status: status}}})
	}
	register(models.ZFSPoolStatusOnline)
	register(models.ZFSPoolStatusDegraded)
	require.Equal(t, int32(0), deliveries.Load())
}

// A failed zpool status or btrfs device stats leaves zeros in the upload. They must not replace the
// stored counters: the next good read would report the old errors as new and drop the acknowledgment.
func TestCollectorRunKeepsErrorsItCouldNotRead(t *testing.T) {
	const guid = "1234567890"
	const uuid = "11111111-2222-3333-4444-555555555555"
	finished := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

	zfsRun := func(hostID string) func(*testing.T, *gin.Engine, bool) {
		return func(t *testing.T, router *gin.Engine, unread bool) {
			t.Helper()
			current := models.ZFSPool{GUID: guid, HostID: hostID, Status: models.ZFSPoolStatusOnline, ScrubState: models.ZFSScrubStateNone, StatusUnread: true}
			if !unread {
				current = models.ZFSPool{GUID: guid, HostID: hostID, Status: models.ZFSPoolStatusOnline, TotalChecksumErrors: 5,
					ScrubState: models.ZFSScrubStateFinished, ScrubErrorsCount: 2, ScrubEndTime: &finished}
			}
			postCollectorJSON(t, router, "/zfs/pools/register", models.ZFSPoolWrapper{HostID: hostID, Complete: hostID != "", Data: []models.ZFSPool{current}})
			postCollectorJSON(t, router, "/zfs/pool/"+guid+"/metrics", current)
		}
	}
	btrfsRun := func(t *testing.T, router *gin.Engine, unread bool) {
		t.Helper()
		current := models.BtrfsFilesystem{UUID: uuid, Status: models.BtrfsFilesystemStatusOnline, ScrubState: models.BtrfsScrubStateUnknown,
			Devices: []models.BtrfsDevice{{DeviceID: 1}}, DeviceStatsUnread: true, ScrubUnread: true}
		if !unread {
			current = models.BtrfsFilesystem{UUID: uuid, Status: models.BtrfsFilesystemStatusOnline, ScrubState: models.BtrfsScrubStateFinished,
				ScrubCsumErrors: 2, ScrubFinishedAt: &finished, Devices: []models.BtrfsDevice{{DeviceID: 1, WriteIOErrors: 5}}}
		}
		postCollectorJSON(t, router, "/btrfs/filesystems/register", models.BtrfsFilesystemWrapper{Data: []models.BtrfsFilesystem{current}})
		postCollectorJSON(t, router, "/btrfs/filesystem/"+uuid+"/metrics", current)
	}

	for name, run := range map[string]func(*testing.T, *gin.Engine, bool){
		"zfs inventory":       zfsRun("host-a"),
		"zfs without host id": zfsRun(""),
		"btrfs":               btrfsRun,
	} {
		t.Run(name, func(t *testing.T) {
			router, deliveries := collectorRouter(t, false, nil)
			run(t, router, false)
			require.Equal(t, int32(1), deliveries.Load(), "first seen with errors")
			run(t, router, true)
			run(t, router, false)
			require.Equal(t, int32(1), deliveries.Load(), "the same errors after a failed read")
		})
	}
}
