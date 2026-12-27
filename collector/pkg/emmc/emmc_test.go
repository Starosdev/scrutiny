package emmc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/stretchr/testify/require"
)

// fakeHost builds a sysfs tree. Values are the ones a NanoPi Zero2 prints for its 5.1 chip.
func fakeHost(t *testing.T, name string, withNode bool, change map[string]string) Host {
	t.Helper()
	host := Host{SysBlock: t.TempDir(), Dev: t.TempDir()}
	files := map[string]string{
		"size":                "61071360\n",
		"device/type":         "MMC\n",
		"device/name":         "A3A551\n",
		"device/serial":       "0x1a2b3c4d\n",
		"device/cid":          "D6010341334135353110112A2B3C4D00\n",
		"device/fwrev":        "0x1100000000000000\n",
		"device/life_time":    "0x01 0x01\n",
		"device/pre_eol_info": "0x01\n",
	}
	for file, value := range change {
		files[file] = value
	}
	for file, value := range files {
		path := filepath.Join(host.SysBlock, name, file)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(value), 0o600))
	}
	if withNode {
		require.NoError(t, os.WriteFile(filepath.Join(host.Dev, name), nil, 0o600))
	}
	return host
}

func TestCardsReadsIdentity(t *testing.T) {
	require.Equal(t, []Card{{
		Name:     "mmcblk0",
		Model:    "A3A551",
		Serial:   "0x1a2b3c4d",
		CID:      "d6010341334135353110112a2b3c4d00",
		Firmware: "0x1100000000000000",
		Capacity: 31268536320,
	}}, fakeHost(t, "mmcblk0", true, nil).Cards())
}

func TestCardsLeavesOutWhatHasNoHealth(t *testing.T) {
	notReported := map[string]string{"device/life_time": "0x00 0x00\n", "device/pre_eol_info": "0x00\n"}
	for name, host := range map[string]Host{
		"SD card":                 fakeHost(t, "mmcblk1", true, map[string]string{"device/type": "SD\n"}),
		"old eMMC":                fakeHost(t, "mmcblk0", true, notReported),
		"boot area":               fakeHost(t, "mmcblk0boot0", true, nil),
		"not passed to us":        fakeHost(t, "mmcblk0", false, nil),
		"no sysfs, such as macOS": {SysBlock: filepath.Join(t.TempDir(), "missing")},
	} {
		require.Empty(t, host.Cards(), name)
	}
}

func TestCardsKeepsChipWithOneMemoryType(t *testing.T) {
	require.Len(t, fakeHost(t, "mmcblk0", true, map[string]string{"device/life_time": "0x02 0x00\n"}).Cards(), 1)
}

func TestFirmwareVersion(t *testing.T) {
	for raw, want := range map[string]string{
		"0xb35233305502ca1c": "R30U (0xb35233305502ca1c)", // NanoPi Zero2, 64 GB
		"0x3132333435363738": "12345678 (0x3132333435363738)",
		"0x1100000000000000": "0x1100000000000000",
		"0x4142430000000000": "0x4142430000000000", // three characters can be chance
		"0x6":                "0x6",
		"":                   "",
	} {
		require.Equal(t, want, firmwareVersion(raw), raw)
	}
}

func TestParseHealth(t *testing.T) {
	register := make([]byte, 512)
	register[192], register[267], register[268], register[269] = 8, 2, 10, 11
	health, err := parseHealth(register)
	require.NoError(t, err)
	require.Equal(t, collector.EmmcHealth{LifeTimeA: 10, LifeTimeB: 11, PreEOLInfo: 2}, health)

	register[192] = 6
	_, err = parseHealth(register)
	require.ErrorIs(t, err, errNoHealth, "revision 6 does not define these bytes")

	_, err = parseHealth(make([]byte, 512))
	require.ErrorIs(t, err, errNoHealth)
	_, err = parseHealth(nil)
	require.ErrorIs(t, err, errNoHealth)
}
