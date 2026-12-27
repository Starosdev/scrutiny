package measurements

import (
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func emmcSmart(t *testing.T, health *collector.EmmcHealth, rules ...overrides.AttributeOverride) Smart {
	t.Helper()
	info := collector.SmartInfo{EmmcHealth: health}
	info.Device.Protocol = pkg.DeviceProtocolEmmc
	info.SmartStatus.Passed = true
	sm := Smart{}
	require.NoError(t, sm.FromCollectorSmartInfoWithOverrides(nil, "cid", info, rules))
	return sm
}

func TestEmmcStatus(t *testing.T) {
	const (
		warn   = pkg.AttributeStatusWarningScrutiny
		failed = pkg.AttributeStatusFailedScrutiny
		both   = pkg.AttributeStatusFailedScrutiny | pkg.AttributeStatusFailedSmart
	)
	for _, test := range []struct {
		id     string
		health collector.EmmcHealth
		attr   pkg.AttributeStatus
		device pkg.DeviceStatus
	}{
		{"life_time_a", collector.EmmcHealth{LifeTimeA: 1}, 0, 0},
		{"life_time_a", collector.EmmcHealth{LifeTimeA: 9}, 0, 0},
		{"life_time_a", collector.EmmcHealth{LifeTimeA: 10}, warn, 0},
		{"life_time_a", collector.EmmcHealth{LifeTimeA: 11}, failed, pkg.DeviceStatusFailedScrutiny},
		{"life_time_b", collector.EmmcHealth{LifeTimeB: 11}, failed, pkg.DeviceStatusFailedScrutiny},
		{"pre_eol_info", collector.EmmcHealth{PreEOLInfo: 1}, 0, 0},
		{"pre_eol_info", collector.EmmcHealth{PreEOLInfo: 2}, warn, 0},
		{"pre_eol_info", collector.EmmcHealth{PreEOLInfo: 3}, both, pkg.DeviceStatusFailedSmart | pkg.DeviceStatusFailedScrutiny},
	} {
		sm := emmcSmart(t, &test.health)
		require.Len(t, sm.Attributes, 1, "a value of 0 is not defined and must be left out")
		require.Equal(t, test.attr, sm.Attributes[test.id].GetStatus(), "%+v", test.health)
		require.Equal(t, test.device, sm.Status, "%+v", test.health)
		require.Equal(t, test.attr != 0, sm.Attributes[test.id].(*SmartNvmeAttribute).StatusReason != "")
	}
}

func TestEmmcIgnoresReservedAndMissingValues(t *testing.T) {
	sm := emmcSmart(t, &collector.EmmcHealth{LifeTimeA: 12, LifeTimeB: -1, PreEOLInfo: 4})
	require.Empty(t, sm.Attributes)
	require.Empty(t, emmcSmart(t, nil).Attributes)
}

func TestEmmcOverride(t *testing.T) {
	sm := emmcSmart(t, &collector.EmmcHealth{LifeTimeA: 11}, overrides.AttributeOverride{Protocol: "eMMC", AttributeId: "life_time_a", Action: "ignore"})
	require.Equal(t, pkg.DeviceStatusPassed, sm.Status)
}

func TestEmmcSurvivesStorage(t *testing.T) {
	sm := emmcSmart(t, &collector.EmmcHealth{LifeTimeA: 10, PreEOLInfo: 1})
	tags, fields := sm.Flatten()
	stored := map[string]interface{}{"_time": time.Now()}
	for key, value := range tags {
		stored[key] = value
	}
	for key, value := range fields {
		stored[key] = value
	}
	loaded, err := NewSmartFromInfluxDB(stored, logrus.New())
	require.NoError(t, err)
	require.Equal(t, sm.Attributes, loaded.Attributes)
	require.Equal(t, "Life Used, Memory Type A", AttributeAlertDetails("life_time_a", loaded.Attributes["life_time_a"]).Name)
}
