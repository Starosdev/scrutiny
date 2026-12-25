package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestBuildPushMessage_AllHealthy(t *testing.T) {
	devices := []models.Device{
		{DeviceName: "/dev/sda", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed},
		{DeviceName: "/dev/sdb", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed},
		{DeviceName: "/dev/nvme0", DeviceProtocol: "NVMe", DeviceStatus: pkg.DeviceStatusPassed},
	}

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "up", status)
	require.Equal(t, "All 3 monitored drives healthy", msg)
}

func TestBuildPushMessage_WithFailures(t *testing.T) {
	devices := []models.Device{
		{DeviceName: "/dev/sda", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed},
		{DeviceName: "/dev/sdb", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusFailedSmart},
		{DeviceName: "/dev/nvme0", DeviceProtocol: "NVMe", DeviceStatus: pkg.DeviceStatusFailedScrutiny},
	}

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "down", status)
	require.Contains(t, msg, "2 of 3 drives failing")
	require.Contains(t, msg, "/dev/sdb (ATA)")
	require.Contains(t, msg, "/dev/nvme0 (NVMe)")
}

func TestBuildPushMessage_MessageTruncation(t *testing.T) {
	// Create many failing devices with long names to exceed 250 chars
	var devices []models.Device
	for i := 0; i < 30; i++ {
		devices = append(devices, models.Device{
			DeviceName:     "/dev/very-long-device-name-" + strings.Repeat("x", 10),
			DeviceProtocol: "ATA",
			DeviceStatus:   pkg.DeviceStatusFailedSmart,
		})
	}

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "down", status)
	require.LessOrEqual(t, len(msg), 250)
	require.True(t, strings.HasSuffix(msg, "..."), "truncated message should end with ellipsis")
}

func TestBuildPushMessage_NoDevices(t *testing.T) {
	var devices []models.Device

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "up", status)
	require.Equal(t, "No monitored drives found", msg)
}

func TestBuildPushMessage_SkipsArchivedAndMuted(t *testing.T) {
	devices := []models.Device{
		{DeviceName: "/dev/sda", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed},
		{DeviceName: "/dev/sdb", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusFailedSmart, Archived: true},
		{DeviceName: "/dev/sdc", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusFailedSmart, Muted: true},
	}

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "up", status)
	require.Equal(t, "All 1 monitored drives healthy", msg)
}

func TestBuildPushMessage_AllArchivedOrMuted(t *testing.T) {
	devices := []models.Device{
		{DeviceName: "/dev/sda", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed, Archived: true},
		{DeviceName: "/dev/sdb", DeviceProtocol: "ATA", DeviceStatus: pkg.DeviceStatusPassed, Muted: true},
	}

	status, msg := BuildPushMessage(devices)

	require.Equal(t, "up", status)
	require.Equal(t, "No monitored drives found", msg)
}

func TestUptimeKumaEnabledConfigOverridesSavedSetting(t *testing.T) {
	for _, tc := range []struct {
		name, env   string
		saved, push bool
	}{
		{"not set, saved off", "", false, false},
		{"not set, saved on", "", true, true},
		{"on, saved off", "true", false, true},
		{"off, saved on", "false", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pushed := false
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { pushed = true }))
			defer server.Close()
			t.Setenv("SCRUTINY_WEB_UPTIME_KUMA_ENABLED", tc.env)
			t.Setenv("SCRUTINY_WEB_UPTIME_KUMA_PUSH_URL", server.URL)
			appConfig, err := config.Create()
			require.NoError(t, err)

			settings := &models.Settings{}
			settings.Metrics.UptimeKumaEnabled = tc.saved
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(settings, nil)
			if tc.push {
				repo.EXPECT().GetDevices(gomock.Any()).Return(nil, nil)
			}

			monitor := NewUptimeKumaMonitor(&AppEngine{Config: appConfig, Logger: logrus.WithField("test", t.Name())})
			monitor.deviceRepo = repo
			monitor.checkAndPush()

			require.Equal(t, tc.push, pushed)
		})
	}
}

func TestSendPush_ErrorOmitsToken(t *testing.T) {
	for _, pushURL := range []string{"http://127.0.0.1:1/api/push/hunter2", "http://127.0.0.1:hunter2/api/push"} {
		err := sendPush(pushURL, "up", "ok", time.Now(), false)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "hunter2")
	}
}
