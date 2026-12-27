package collector

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/emmc"
	smartmodel "github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/stretchr/testify/require"
)

// collectFakeEmmc collects one chip and returns the path and body of each request. The shell
// is nil, so a smartctl call would panic.
func collectFakeEmmc(t *testing.T, health smartmodel.EmmcHealth, readErr error) map[string][]byte {
	t.Helper()
	requests := map[string][]byte{}
	mc := newTestCollectCollector(t, nil, func(req *http.Request) {
		body, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		requests[req.URL.Path] = body
	})
	mc.shell = nil
	mc.emmcHost = emmc.Host{SysBlock: t.TempDir(), Dev: t.TempDir()}
	card := filepath.Join(mc.emmcHost.SysBlock, "mmcblk0")
	require.NoError(t, os.WriteFile(filepath.Join(mc.emmcHost.Dev, "mmcblk0"), nil, 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(card, "device"), 0o755))
	for file, value := range map[string]string{
		"size": "61071360", "device/type": "MMC", "device/name": "A3A551", "device/fwrev": "0x11", "device/life_time": "0x01 0x01",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(card, file), []byte(value), 0o600))
	}
	mc.readEmmcHealth = func(path string) (smartmodel.EmmcHealth, error) {
		require.Equal(t, "/dev/mmcblk0", path)
		return health, readErr
	}
	mc.Collect("some-device-id", "mmcblk0", emmc.DeviceType)
	return requests
}

func TestCollectEmmcPublishesHealth(t *testing.T) {
	want := smartmodel.EmmcHealth{LifeTimeA: 1, LifeTimeB: 2, PreEOLInfo: 1}
	requests := collectFakeEmmc(t, want, nil)
	require.Len(t, requests, 1)

	var info smartmodel.SmartInfo
	require.NoError(t, json.Unmarshal(requests["/api/device/some-device-id/smart"], &info))
	require.Equal(t, &want, info.EmmcHealth, "the live values are sent, not the ones in sysfs")
	require.Equal(t, "eMMC", info.Device.Protocol)
	require.Equal(t, "A3A551", info.ModelName)
	require.Equal(t, "0x11", info.Firmware())
	require.Equal(t, int64(31268536320), info.Capacity())
	require.True(t, info.SmartStatus.Passed)
	require.NotZero(t, info.LocalTime.TimeT)
}

func TestCollectEmmcReportsRefusedRead(t *testing.T) {
	requests := collectFakeEmmc(t, smartmodel.EmmcHealth{}, errors.New("the container needs the SYS_RAWIO capability"))
	require.Len(t, requests, 1, "no health is published when the chip could not be read")
	require.Contains(t, string(requests["/api/device/some-device-id/collector-error"]), "SYS_RAWIO")
}
