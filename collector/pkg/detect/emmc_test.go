package detect_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/detect"
	"github.com/analogj/scrutiny/collector/pkg/emmc"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func emmcDetect(t *testing.T, settings map[string]any) detect.Detect {
	t.Helper()
	host := emmc.Host{SysBlock: t.TempDir(), Dev: t.TempDir()}
	require.NoError(t, os.WriteFile(filepath.Join(host.Dev, "mmcblk0"), nil, 0o600))
	card := filepath.Join(host.SysBlock, "mmcblk0", "device")
	require.NoError(t, os.MkdirAll(card, 0o755))
	for file, value := range map[string]string{
		"type": "MMC", "name": "A3A551", "serial": "0x1a2b3c4d", "cid": "d6010341334135353110112a2b3c4d00", "life_time": "0x01 0x01",
	} {
		require.NoError(t, os.WriteFile(filepath.Join(card, file), []byte(value+"\n"), 0o600))
	}
	cfg, err := config.Create()
	require.NoError(t, err)
	cfg.Set("host.id", "nanopi")
	for key, value := range settings {
		cfg.Set(key, value)
	}
	return detect.Detect{Logger: logrus.NewEntry(logrus.New()), Config: cfg, EmmcHost: host}
}

func deviceEntry(entry map[string]any) map[string]any {
	entry["device"] = "/dev/mmcblk0"
	return map[string]any{"devices": []map[string]any{entry}}
}

func TestEmmcDevices(t *testing.T) {
	d := emmcDetect(t, nil)
	devices := d.EmmcDevices()
	require.Len(t, devices, 1)
	require.Equal(t, "mmcblk0", devices[0].DeviceName)
	require.Equal(t, "eMMC", devices[0].DeviceProtocol)
	require.Equal(t, "mmc", devices[0].DeviceType)
	require.Equal(t, "nanopi", devices[0].HostId)
	require.Equal(t, "d6010341334135353110112a2b3c4d00", devices[0].WWN)
}

func TestEmmcDevicesFollowsSettings(t *testing.T) {
	for name, settings := range map[string]map[string]any{
		"ignore":         deviceEntry(map[string]any{"ignore": true}),
		"allow list":     {"allow_listed_devices": []string{"/dev/sda"}},
		"exclude path":   {"exclude": []string{"^/dev/mmcblk"}},
		"exclude model":  {"exclude": []string{"^A3A551$"}},
		"exclude device": {"exclude": []string{"^mmc$"}},
	} {
		d := emmcDetect(t, settings)
		require.Empty(t, d.EmmcDevices(), name)
	}

	labeled := deviceEntry(map[string]any{"label": "Boot chip"})
	labeled["allow_listed_devices"] = []string{"/dev/sda"}
	d := emmcDetect(t, labeled)
	devices := d.EmmcDevices()
	require.Len(t, devices, 1, "a 'devices' entry wins over the allow list")
	require.Equal(t, "Boot chip", devices[0].Label)
}

// Start is shared with the performance collector, so an entry for the chip must not reach
// smartctl or a benchmark through it.
func TestConfiguredEmmcIsNotGivenToSmartctl(t *testing.T) {
	for _, entry := range []map[string]any{{"label": "Boot chip"}, {"type": "sat"}} {
		d := emmcDetect(t, deviceEntry(entry))
		require.Empty(t, d.TransformDetectedDevices(models.Scan{}))
	}
}
