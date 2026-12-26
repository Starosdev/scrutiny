package notify

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func writeExecutable(t *testing.T, dir, name, content string) string {
	t.Helper()
	scriptPath := filepath.Join(dir, name)
	err := os.WriteFile(scriptPath, []byte(content), 0755)
	require.NoError(t, err)
	return scriptPath
}

func TestShouldNotify_MustSkipPassingDevices(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusPassed,
	}
	smartAttrs := measurements.Smart{}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll

	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MustSkipMutedDevices(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
		Muted:        true,
	}
	smartAttrs := measurements.Smart{}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll

	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusThresholdBoth_FailingSmartDevice(t *testing.T) {
	t.Parallel()
	//setupD
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusThresholdSmart_FailingSmartDevice(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{}
	statusThreshold := pkg.MetricsStatusThresholdSmart
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusThresholdScrutiny_FailingSmartDevice(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{}
	statusThreshold := pkg.MetricsStatusThresholdScrutiny
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusFilterAttributesCritical_WithCriticalAttrs(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusFailedSmart,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesCritical
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_NvmeCriticalWarning_SmartThreshold(t *testing.T) {
	t.Parallel()
	smartAttrs := measurements.Smart{}
	smartAttrs.ProcessNvmeSmartInfo(nil, collector.NvmeSmartHealthInformationLog{CriticalWarning: 1, AvailableSpare: 100, AvailableSpareThreshold: 10})
	device := models.Device{DeviceStatus: smartAttrs.Status, DeviceProtocol: pkg.DeviceProtocolNvme}
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, pkg.MetricsStatusThresholdSmart, pkg.MetricsStatusFilterAttributesCritical, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusFilterAttributesCritical_WithMultipleCriticalAttrs(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusPassed,
		},
		"10": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusFailedScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesCritical
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_ATAManufacturerFailureRespectsAttributeFilter(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		id            int
		overallPassed bool
		wantCritical  bool
	}{
		{1, true, false}, // Read Error Rate is non-critical.
		{5, true, true},  // Reallocated Sectors Count is critical.
		{1, false, true}, // Overall failure qualifies regardless of attribute metadata.
	} {
		var info collector.SmartInfo
		info.Device.Protocol = pkg.DeviceProtocolAta
		info.SmartStatus.Passed = tc.overallPassed
		info.AtaSmartAttributes.Table = []collector.AtaSmartAttributesTableItem{{ID: tc.id, WhenFailed: "now"}}
		var smart measurements.Smart
		require.NoError(t, smart.FromCollectorSmartInfoWithOverrides(nil, "test", info, nil))
		require.Equal(t, pkg.DeviceStatusFailedSmart, smart.Status)
		require.Equal(t, !tc.overallPassed, smart.OverallHealthFailed)
		require.Equal(t, NotifyFailureTypeSmartFailure, (&Payload{}).GenerateFailureType(smart.Status))
		device := models.Device{DeviceStatus: smart.Status, DeviceProtocol: pkg.DeviceProtocolAta}
		repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
		repo.EXPECT().GetPreviousSmartSubmission(gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()
		for _, level := range []pkg.MetricsNotifyLevel{pkg.MetricsNotifyLevelWarn, pkg.MetricsNotifyLevelFail} {
			for _, repeat := range []bool{true, false} {
				notify := func(filter pkg.MetricsStatusFilterAttributes) bool {
					return shouldNotify(logrus.StandardLogger(), &device, &smart, level, pkg.MetricsStatusThresholdSmart, filter, repeat, "", &gin.Context{}, repo, nil, pkg.DeviceStatusPassed)
				}
				require.True(t, notify(pkg.MetricsStatusFilterAttributesAll))
				require.Equal(t, tc.wantCritical, notify(pkg.MetricsStatusFilterAttributesCritical),
					"id=%d overallPassed=%t level=%d repeat=%t", tc.id, tc.overallPassed, level, repeat)
			}
		}
	}
}

func TestShouldNotify_MetricsStatusFilterAttributesCritical_WithNoFailingCriticalAttrs(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusPassed,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesCritical
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_MetricsStatusFilterAttributesCritical_MetricsStatusThresholdSmart_WithCriticalAttrsFailingScrutiny(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedSmart,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusPassed,
		},
		"10": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusFailedScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdSmart
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesCritical
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}
func TestShouldNotify_NoRepeat_DatabaseFailure(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusFailedScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(&gin.Context{}, "").Return([]measurements.Smart{}, errors.New("")).Times(1)

	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, false, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_NoRepeat_NoDatabaseData(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusFailedScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(&gin.Context{}, "").Return([]measurements.Smart{}, nil).Times(1)

	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, false, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}
func TestShouldNotify_NoRepeat(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status:           pkg.AttributeStatusFailedScrutiny,
			TransformedValue: 0,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(&gin.Context{}, "").Return([]measurements.Smart{smartAttrs}, nil).Times(1)

	//assert
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, false, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

// shouldNotifyNoRepeat runs ShouldNotify with repeat notifications off against a previous
// submission, so each case below only has to describe the two attribute sets.
func shouldNotifyNoRepeat(t *testing.T, notifyLevel pkg.MetricsNotifyLevel, previous, current map[string]measurements.SmartAttribute) bool {
	t.Helper()
	device := models.Device{DeviceStatus: pkg.DeviceStatusFailedScrutiny}
	smartAttrs := measurements.Smart{Attributes: current}
	previousSmart := measurements.Smart{Attributes: previous}
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(&gin.Context{}, "").Return([]measurements.Smart{previousSmart}, nil).Times(1)
	return shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, notifyLevel, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, false, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed)
}

// ATA attributes without a Transform function have TransformedValue 0 on every submission, so
// the repeat check must compare the raw value the attribute is evaluated on.
func TestShouldNotify_NoRepeat_AtaPassedToFailedWithoutTransform(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusPassed, RawValue: 0},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

func TestShouldNotify_NoRepeat_AtaFailingValueChanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusFailedScrutiny, RawValue: 12},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

func TestShouldNotify_NoRepeat_AtaFailingValueUnchanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{Status: pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// Same value, status moved from passed to failed (for example WhenFailed on a steady raw
// value): only the status comparison can see this one.
func TestShouldNotify_NoRepeat_AtaStatusChangedValueUnchanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusPassed, RawValue: 8},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusFailedSmart, RawValue: 8, WhenFailed: "FAILING_NOW"},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// A warning bit appearing next to an already-set failure bit is not a new failure.
func TestShouldNotify_NoRepeat_AtaExtraWarningBitIsNotChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusFailedScrutiny | pkg.AttributeStatusWarningScrutiny, RawValue: 8},
	}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// At warn level a warning that becomes a failure is the first time the user sees a failure,
// so it must notify even when the evaluated value did not move (for example a new fail_above
// override on an attribute that was already warning).
func TestShouldNotify_NoRepeat_AtaWarnLevelWarningEscalatesToFailure(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusWarningScrutiny, RawValue: 8},
	}
	current := map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{AttributeId: 5, Status: pkg.AttributeStatusWarningScrutiny | pkg.AttributeStatusFailedScrutiny, RawValue: 8},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelWarn, previous, current))
}

// Attribute 195 is evaluated on its normalized value. The raw counter climbing every poll
// must not count as a change.
func TestShouldNotify_NoRepeat_AtaNormalizedAttributeRawChurnIsNotChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"195": &measurements.SmartAtaAttribute{AttributeId: 195, Status: pkg.AttributeStatusFailedScrutiny, Value: 100, RawValue: 1000},
	}
	current := map[string]measurements.SmartAttribute{
		"195": &measurements.SmartAtaAttribute{AttributeId: 195, Status: pkg.AttributeStatusFailedScrutiny, Value: 100, RawValue: 1500},
	}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// ...and a normalized value that moves while the raw value is static is a change.
func TestShouldNotify_NoRepeat_AtaNormalizedAttributeValueChanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"195": &measurements.SmartAtaAttribute{AttributeId: 195, Status: pkg.AttributeStatusFailedScrutiny, Value: 100, RawValue: 1000},
	}
	current := map[string]measurements.SmartAttribute{
		"195": &measurements.SmartAtaAttribute{AttributeId: 195, Status: pkg.AttributeStatusFailedScrutiny, Value: 80, RawValue: 1000},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// Attribute 194 is evaluated on the transformed (current temperature) value; the raw value also
// packs min/max, which can change at a constant temperature.
func TestShouldNotify_NoRepeat_AtaTemperatureMinMaxChurnIsNotChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"194": &measurements.SmartAtaAttribute{AttributeId: 194, Status: pkg.AttributeStatusFailedScrutiny, TransformedValue: 60, RawValue: 0x1001E3C},
	}
	current := map[string]measurements.SmartAttribute{
		"194": &measurements.SmartAtaAttribute{AttributeId: 194, Status: pkg.AttributeStatusFailedScrutiny, TransformedValue: 60, RawValue: 0x2001E3C},
	}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// NVMe attributes never set TransformedValue, so media_errors going 0 -> 3 was invisible.
func TestShouldNotify_NoRepeat_NvmeMediaErrorsChanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"media_errors": &measurements.SmartNvmeAttribute{AttributeId: "media_errors", Status: pkg.AttributeStatusFailedScrutiny, Value: 3},
	}
	current := map[string]measurements.SmartAttribute{
		"media_errors": &measurements.SmartNvmeAttribute{AttributeId: "media_errors", Status: pkg.AttributeStatusFailedScrutiny, Value: 5},
	}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

func TestShouldNotify_NoRepeat_NvmeMediaErrorsUnchanged(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"media_errors": &measurements.SmartNvmeAttribute{AttributeId: "media_errors", Status: pkg.AttributeStatusFailedScrutiny, Value: 3},
	}
	current := map[string]measurements.SmartAttribute{
		"media_errors": &measurements.SmartNvmeAttribute{AttributeId: "media_errors", Status: pkg.AttributeStatusFailedScrutiny, Value: 3},
	}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelFail, previous, current))
}

// TestShouldNotify_NoRepeat_AttributeAbsentFromPreviousSubmission covers a failing attribute
// that the previous submission did not carry at all, which is what a release decoding a log
// page it previously ignored produces on its first collection. Attributes is a map of
// interfaces, so the missing key yields a nil SmartAttribute: reading a value off it would
// panic rather than notify.
func TestShouldNotify_NoRepeat_AttributeAbsentFromPreviousSubmission(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"sas_port_0_phy_0_invalid_dword_count": &measurements.SmartScsiAttribute{
			AttributeId:      "sas_port_0_phy_0_invalid_dword_count",
			Status:           pkg.AttributeStatusFailedScrutiny,
			TransformedValue: 32,
		},
	}}
	previousSmartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"read_total_uncorrected_errors": &measurements.SmartScsiAttribute{
			AttributeId: "read_total_uncorrected_errors",
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(&gin.Context{}, "").Return([]measurements.Smart{previousSmartAttrs}, nil).Times(1)

	//assert
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, false, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_WarnLevel_PassedDeviceWithWarnAttr(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusPassed,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusWarningScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert: warn level should trigger on a device with only warning attributes
	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelWarn, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

// A when_failed "past" attribute is a Scrutiny warning: it notifies at warn level and not at fail level.
func TestShouldNotify_WarnLevel_WhenFailedPastAttribute(t *testing.T) {
	t.Parallel()
	attr := (&measurements.SmartAtaAttribute{AttributeId: 5, WhenFailed: "past"}).PopulateAttributeStatus(nil, false)
	require.Equal(t, pkg.AttributeStatusWarningScrutiny, attr.Status)
	device := models.Device{DeviceStatus: pkg.DeviceStatusPassed}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{"5": attr}}
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	require.True(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelWarn, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestShouldNotify_WarnLevel_PassedDeviceWithFailLevelSetting(t *testing.T) {
	t.Parallel()
	//setup
	device := models.Device{
		DeviceStatus: pkg.DeviceStatusPassed,
	}
	smartAttrs := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"5": &measurements.SmartAtaAttribute{
			Status: pkg.AttributeStatusWarningScrutiny,
		},
	}}
	statusThreshold := pkg.MetricsStatusThresholdBoth
	notifyFilterAttributes := pkg.MetricsStatusFilterAttributesAll
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	//assert: fail level should not trigger on a device with only warning attributes
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelFail, statusThreshold, notifyFilterAttributes, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

// shouldNotifyOverallHealthFailed runs ShouldNotify for a submission whose smartctl overall health
// check failed while no attribute is flagged (#1108): for example a vendor attribute without Scrutiny
// thresholds, or one an override ignores.
func shouldNotifyOverallHealthFailed(t *testing.T, notifyLevel pkg.MetricsNotifyLevel, statusThreshold pkg.MetricsStatusThreshold, filter pkg.MetricsStatusFilterAttributes, repeat bool, previousDeviceStatus pkg.DeviceStatus) bool {
	t.Helper()
	device := models.Device{DeviceStatus: pkg.DeviceStatusFailedSmart}
	smartAttrs := measurements.Smart{
		Status:              pkg.DeviceStatusFailedSmart,
		OverallHealthFailed: true,
		Attributes: map[string]measurements.SmartAttribute{
			"22": &measurements.SmartAtaAttribute{AttributeId: 22, Status: pkg.AttributeStatusPassed, Value: 20, Threshold: 25},
		},
	}
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	fakeDatabase.EXPECT().GetPreviousSmartSubmission(gomock.Any(), gomock.Any()).Return([]measurements.Smart{smartAttrs}, nil).AnyTimes()
	return shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, notifyLevel, statusThreshold, filter, repeat, "", &gin.Context{}, fakeDatabase, nil, previousDeviceStatus)
}

func TestShouldNotify_OverallHealthFailed_QualifiesAtEveryLevelAndFilter(t *testing.T) {
	t.Parallel()
	for _, level := range []pkg.MetricsNotifyLevel{pkg.MetricsNotifyLevelWarn, pkg.MetricsNotifyLevelFail} {
		for _, filter := range []pkg.MetricsStatusFilterAttributes{pkg.MetricsStatusFilterAttributesAll, pkg.MetricsStatusFilterAttributesCritical} {
			for _, threshold := range []pkg.MetricsStatusThreshold{pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusThresholdSmart} {
				require.True(t, shouldNotifyOverallHealthFailed(t, level, threshold, filter, true, pkg.DeviceStatusFailedSmart),
					"level=%d filter=%d threshold=%d", level, filter, threshold)
			}
		}
	}
}

func TestShouldNotify_OverallHealthFailed_ScrutinyThresholdIgnoresIt(t *testing.T) {
	t.Parallel()
	require.False(t, shouldNotifyOverallHealthFailed(t, pkg.MetricsNotifyLevelWarn, pkg.MetricsStatusThresholdScrutiny, pkg.MetricsStatusFilterAttributesAll, true, pkg.DeviceStatusPassed))
}

func TestShouldNotify_OverallHealthFailed_NoRepeatNotifiesOnlyOnTransition(t *testing.T) {
	t.Parallel()
	for _, level := range []pkg.MetricsNotifyLevel{pkg.MetricsNotifyLevelWarn, pkg.MetricsNotifyLevelFail} {
		// newly failing: the stored status before this submission did not carry FailedSmart
		require.True(t, shouldNotifyOverallHealthFailed(t, level, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, false, pkg.DeviceStatusPassed))
		require.True(t, shouldNotifyOverallHealthFailed(t, level, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, false, pkg.DeviceStatusFailedScrutiny))
		// already failing, nothing else changed
		require.False(t, shouldNotifyOverallHealthFailed(t, level, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, false, pkg.DeviceStatusFailedSmart))
	}
}

func TestShouldNotify_OverallHealthFailed_MutedDeviceStaysSilent(t *testing.T) {
	t.Parallel()
	device := models.Device{DeviceStatus: pkg.DeviceStatusFailedSmart, Muted: true}
	smartAttrs := measurements.Smart{Status: pkg.DeviceStatusFailedSmart, OverallHealthFailed: true, Attributes: map[string]measurements.SmartAttribute{}}
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)
	require.False(t, shouldNotify(logrus.StandardLogger(), &device, &smartAttrs, pkg.MetricsNotifyLevelWarn, pkg.MetricsStatusThresholdBoth, pkg.MetricsStatusFilterAttributesAll, true, "", &gin.Context{}, fakeDatabase, nil, pkg.DeviceStatusPassed))
}

func TestNewPayload(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceType:   pkg.DeviceProtocolAta,
		DeviceName:   "/dev/sda",
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	currentTime := time.Now()
	//test

	payload := NewPayload(device, false, currentTime)

	//assert
	require.Equal(t, "Scrutiny SMART error (ScrutinyFailure) detected on device: /dev/sda", payload.Subject)
	require.Equal(t, fmt.Sprintf(`Scrutiny SMART error notification for device: /dev/sda
Failure Type: ScrutinyFailure
Device Name: /dev/sda
Device Serial: FAKEWDDJ324KSO
Device Type: ATA

Date: %s`, currentTime.Format(time.RFC3339)), payload.Message)
}

func TestNewPayload_TestMode(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceType:   pkg.DeviceProtocolAta,
		DeviceName:   "/dev/sda",
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
	}
	currentTime := time.Now()
	//test

	payload := NewPayload(device, true, currentTime)

	//assert
	require.Equal(t, "Scrutiny SMART error (EmailTest) detected on device: /dev/sda", payload.Subject)
	require.Equal(t, fmt.Sprintf(`TEST NOTIFICATION:
Scrutiny SMART error notification for device: /dev/sda
Failure Type: EmailTest
Device Name: /dev/sda
Device Serial: FAKEWDDJ324KSO
Device Type: ATA

Date: %s`, currentTime.Format(time.RFC3339)), payload.Message)
	require.Contains(t, payload.HTMLMessage, "<!DOCTYPE html>")
	require.Contains(t, payload.HTMLMessage, "TEST NOTIFICATION")
	require.Contains(t, payload.HTMLMessage, "Scrutiny SMART error (EmailTest) detected on device: /dev/sda")
	require.Contains(t, payload.HTMLMessage, "Failure Type")
	require.Contains(t, payload.HTMLMessage, "EmailTest")
	require.Contains(t, payload.HTMLMessage, currentTime.Format(time.RFC3339))
	require.NotContains(t, payload.HTMLMessage, ">Device Name</td>")
	require.NotContains(t, payload.HTMLMessage, ">Device Label</td>")
}

func TestNewPayload_WithHostId(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceType:   pkg.DeviceProtocolAta,
		DeviceName:   "/dev/sda",
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
		HostId:       "custom-host",
	}
	currentTime := time.Now()
	//test

	payload := NewPayload(device, false, currentTime)

	//assert
	require.Equal(t, "Scrutiny SMART error (ScrutinyFailure) detected on device: /dev/sda (host: custom-host)", payload.Subject)
	require.Equal(t, fmt.Sprintf(`Scrutiny SMART error notification for device: /dev/sda
Host Id: custom-host
Failure Type: ScrutinyFailure
Device Name: /dev/sda
Device Serial: FAKEWDDJ324KSO
Device Type: ATA

Date: %s`, currentTime.Format(time.RFC3339)), payload.Message)
}

func TestNewPayload_WithDeviceLabel(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceType:   pkg.DeviceProtocolAta,
		DeviceName:   "/dev/sda",
		DeviceStatus: pkg.DeviceStatusFailedScrutiny,
		Label:        "Parity Drive 1",
	}
	currentTime := time.Now()
	//test

	payload := NewPayload(device, false, currentTime)

	//assert
	require.Equal(t, "FAKEWDDJ324KSO", payload.DeviceSerial)
	require.Equal(t, "Parity Drive 1", payload.DeviceLabel)
	require.Equal(t, "Scrutiny SMART error (ScrutinyFailure) detected on device: Parity Drive 1 (/dev/sda)", payload.Subject)
	require.Equal(t, fmt.Sprintf(`Scrutiny SMART error notification for device: /dev/sda
Failure Type: ScrutinyFailure
Device Name: /dev/sda
Device Serial: FAKEWDDJ324KSO
Device Type: ATA
Device Label: Parity Drive 1

Date: %s`, currentTime.Format(time.RFC3339)), payload.Message)
}

func TestGenShoutrrrNotificationParams_Zulip_ShortSubject(t *testing.T) {
	t.Parallel()

	//setup
	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Short subject under 60 chars",
		},
	}

	//test
	serviceName, params, err := notify.GenShoutrrrNotificationParams("zulip://bot@example.com:token@zulip.example.com:443/?stream=alerts")

	//assert
	require.NoError(t, err)
	require.Equal(t, "zulip", serviceName)
	require.Equal(t, "Short subject under 60 chars", (*params)["topic"])
}

func TestGenShoutrrrNotificationParams_Zulip_LongSubjectTruncation(t *testing.T) {
	t.Parallel()

	//setup - subject is 67 characters, should be truncated to 60
	longSubject := "Scrutiny SMART error (ScrutinyFailure) detected on device: /dev/sda"
	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: longSubject,
		},
	}

	//test
	serviceName, params, err := notify.GenShoutrrrNotificationParams("zulip://bot@example.com:token@zulip.example.com:443/?stream=alerts")

	//assert
	require.NoError(t, err)
	require.Equal(t, "zulip", serviceName)
	require.Equal(t, 60, len((*params)["topic"]))
	require.Equal(t, longSubject[:60], (*params)["topic"])
}

func TestGenShoutrrrNotificationParams_Zulip_ForceTopic(t *testing.T) {
	t.Parallel()

	//setup
	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Scrutiny SMART error (ScrutinyFailure) detected on device: /dev/sda",
		},
	}

	//test - force_topic should override the subject
	serviceName, params, err := notify.GenShoutrrrNotificationParams("zulip://bot@example.com:token@zulip.example.com:443/?stream=alerts&force_topic=scrutiny")

	//assert
	require.NoError(t, err)
	require.Equal(t, "zulip", serviceName)
	require.Equal(t, "scrutiny", (*params)["topic"])
}

func TestGenShoutrrrNotificationParams_Zulip_EmptyForceTopic(t *testing.T) {
	t.Parallel()

	//setup
	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Short subject",
		},
	}

	//test - empty force_topic should fall back to subject
	serviceName, params, err := notify.GenShoutrrrNotificationParams("zulip://bot@example.com:token@zulip.example.com:443/?stream=alerts&force_topic=")

	//assert
	require.NoError(t, err)
	require.Equal(t, "zulip", serviceName)
	require.Equal(t, "Short subject", (*params)["topic"])
}

func TestGenShoutrrrNotificationParams_Zulip_ForceTopicTruncation(t *testing.T) {
	t.Parallel()

	//setup
	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Short subject",
		},
	}
	longForceTopic := "this-is-a-very-long-force-topic-that-exceeds-sixty-characters-limit"

	//test - force_topic over 60 chars should also be truncated
	serviceName, params, err := notify.GenShoutrrrNotificationParams("zulip://bot@example.com:token@zulip.example.com:443/?stream=alerts&force_topic=" + longForceTopic)

	//assert
	require.NoError(t, err)
	require.Equal(t, "zulip", serviceName)
	require.Equal(t, 60, len((*params)["topic"]))
	require.Equal(t, longForceTopic[:60], (*params)["topic"])
}

// Missed Ping Notification Tests

func TestNewMissedPingPayload_Basic(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
	}
	lastSeen := time.Now().Add(-2 * time.Hour)
	timeoutMinutes := 60

	//test
	payload := NewMissedPingPayload(device, lastSeen, timeoutMinutes)

	//assert
	require.Equal(t, NotifyFailureTypeMissedPing, payload.FailureType)
	require.Equal(t, "0x5000cca264eb01d7", payload.DeviceWWN)
	require.Equal(t, "/dev/sda", payload.DeviceName)
	require.Equal(t, "FAKEWDDJ324KSO", payload.DeviceSerial)
	require.Equal(t, 60, payload.TimeoutMinutes)
	require.Equal(t, "Scrutiny collector missed ping on device: /dev/sda", payload.Subject)
	require.Contains(t, payload.Message, "Scrutiny has not received data from collector for device: /dev/sda")
	require.Contains(t, payload.Message, "Device WWN: 0x5000cca264eb01d7")
	require.Contains(t, payload.Message, "Timeout threshold: 60 minutes")
}

func TestNewMissedPingPayload_WithHostId(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
		HostId:       "nas-server-01",
	}
	lastSeen := time.Now().Add(-90 * time.Minute)
	timeoutMinutes := 60

	//test
	payload := NewMissedPingPayload(device, lastSeen, timeoutMinutes)

	//assert
	require.Equal(t, "nas-server-01", payload.HostId)
	require.Equal(t, "Scrutiny collector missed ping on device: /dev/sda (host: nas-server-01)", payload.Subject)
	require.Contains(t, payload.Message, "Host Id: nas-server-01")
}

func TestNewMissedPingPayload_WithDeviceLabel(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
		Label:        "Parity Drive 1",
	}
	lastSeen := time.Now().Add(-90 * time.Minute)
	timeoutMinutes := 60

	//test
	payload := NewMissedPingPayload(device, lastSeen, timeoutMinutes)

	//assert
	require.Equal(t, "Parity Drive 1", payload.DeviceLabel)
	require.Equal(t, "Scrutiny collector missed ping on device: Parity Drive 1 (/dev/sda)", payload.Subject)
	require.Contains(t, payload.Message, "Device Label: Parity Drive 1")
}

func TestNewMissedPingPayload_WithHostIdAndLabel(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
		HostId:       "nas-server-01",
		Label:        "Parity Drive 1",
	}
	lastSeen := time.Now().Add(-90 * time.Minute)
	timeoutMinutes := 60

	//test
	payload := NewMissedPingPayload(device, lastSeen, timeoutMinutes)

	//assert
	require.Equal(t, "Scrutiny collector missed ping on device: Parity Drive 1 (/dev/sda) (host: nas-server-01)", payload.Subject)
	require.Contains(t, payload.Message, "Host Id: nas-server-01")
	require.Contains(t, payload.Message, "Device Label: Parity Drive 1")
}

func TestMissedPingPayload_MessageContainsLastSeen(t *testing.T) {
	t.Parallel()

	//setup
	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
	}
	lastSeen := time.Now().Add(-90 * time.Minute)
	timeoutMinutes := 60

	//test
	payload := NewMissedPingPayload(device, lastSeen, timeoutMinutes)

	//assert
	require.Contains(t, payload.Message, "Last seen:")
	require.Contains(t, payload.Message, lastSeen.Format(time.RFC3339))
	require.Contains(t, payload.Message, "Please check that the collector is running")
}

func TestNewMissedPing_HTMLMessage(t *testing.T) {
	t.Parallel()

	device := models.Device{
		WWN:          "0x5000cca264eb01d7",
		SerialNumber: "FAKEWDDJ324KSO",
		DeviceName:   "/dev/sda",
		Label:        "Parity Drive 1",
	}

	notify := NewMissedPing(logrus.StandardLogger(), nil, device, time.Now().Add(-2*time.Hour), 60)

	require.Contains(t, notify.Payload.HTMLMessage, "<!DOCTYPE html>")
	require.Contains(t, notify.Payload.HTMLMessage, "COLLECTOR OFFLINE")
	require.Contains(t, notify.Payload.HTMLMessage, "Parity Drive 1 (/dev/sda)")
	require.Contains(t, notify.Payload.HTMLMessage, "Last Seen")
	require.Contains(t, notify.Payload.HTMLMessage, "Timeout Threshold")
}

func TestNewHeartbeatPayload_HTMLMessage(t *testing.T) {
	t.Parallel()

	payload := NewHeartbeatPayload(12, 14)

	require.Contains(t, payload.HTMLMessage, "<!DOCTYPE html>")
	require.Contains(t, payload.HTMLMessage, "ALL CLEAR")
	require.Contains(t, payload.HTMLMessage, "Monitored Devices")
	require.Contains(t, payload.HTMLMessage, "12")
}

func TestNewCollectorError_HTMLMessage(t *testing.T) {
	t.Parallel()

	device := &models.Device{
		DeviceName:   "/dev/sda",
		DeviceType:   pkg.DeviceProtocolAta,
		SerialNumber: "FAKEWDDJ324KSO",
		HostId:       "nas-01",
		Label:        "Parity Drive 1",
	}

	notify := NewCollectorError(logrus.StandardLogger(), nil, device, "scan", "smartctl failed")

	require.Contains(t, notify.Payload.HTMLMessage, "<!DOCTYPE html>")
	require.Contains(t, notify.Payload.HTMLMessage, "COLLECTOR ERROR")
	require.Contains(t, notify.Payload.HTMLMessage, "smartctl failed")
	require.Contains(t, notify.Payload.HTMLMessage, "nas-01")
}

func TestNewReplacementRisk_HTMLMessage(t *testing.T) {
	t.Parallel()

	device := &models.Device{
		DeviceName:   "/dev/sda",
		DeviceType:   pkg.DeviceProtocolAta,
		SerialNumber: "FAKEWDDJ324KSO",
		Label:        "Parity Drive 1",
	}

	notify := NewReplacementRisk(logrus.StandardLogger(), nil, device, 88, models.RiskCategoryReplaceSoon)

	require.Contains(t, notify.Payload.HTMLMessage, "<!DOCTYPE html>")
	require.Contains(t, notify.Payload.HTMLMessage, "REPLACEMENT RISK")
	require.Contains(t, notify.Payload.HTMLMessage, "88/100")
	require.Contains(t, notify.Payload.HTMLMessage, "replace_soon")
}

func TestFormatNotificationHTML_UsesResponsiveAlertLayout(t *testing.T) {
	t.Parallel()

	message := formatNotificationHTML(
		"<drive alert>",
		"<subtitle>",
		"",
		"",
		[][2]string{{"Error", "<smartctl failure>"}},
		"<footer>",
	)

	require.Contains(t, message, `class="scrutiny-shell"`)
	require.Contains(t, message, `max-width:640px`)
	require.Contains(t, message, `@media only screen and (max-width: 640px)`)
	require.Contains(t, message, "DRIVE ALERT")
	require.Contains(t, message, "Alert details")
	require.Contains(t, message, "&lt;drive alert&gt;")
	require.Contains(t, message, "&lt;smartctl failure&gt;")
	require.NotContains(t, message, "<smartctl failure>")
}

func TestFormatHTMLMissedPingDigest_UsesResponsiveAlertLayout(t *testing.T) {
	t.Parallel()

	message := formatHTMLMissedPingDigest([]MissedPingDigestDevice{
		{
			LastSeen:     time.Now().Add(-90 * time.Minute),
			DeviceName:   "/dev/sda",
			SerialNumber: "SERIAL-01",
			HostId:       "nas-01",
			Label:        "<parity drive>",
		},
	}, 1, 60)

	require.Contains(t, message, `class="scrutiny-shell"`)
	require.Contains(t, message, "CONNECTIVITY ALERT")
	require.Contains(t, message, "Affected devices")
	require.Contains(t, message, "&lt;parity drive&gt;")
	require.NotContains(t, message, "<parity drive>")
}

func TestNormalizeGotifyURL_Port8080_AddsDisableTLS(t *testing.T) {
	t.Parallel()
	result := normalizeGotifyURL("gotify://192.168.2.135:8080/A-iI4ewTwguZo_V")
	require.Equal(t, "gotify://192.168.2.135:8080/A-iI4ewTwguZo_V?disabletls=Yes", result)
}

func TestNormalizeGotifyURL_Port80_AddsDisableTLS(t *testing.T) {
	t.Parallel()
	result := normalizeGotifyURL("gotify://gotify-host:80/mytoken123456789")
	require.Equal(t, "gotify://gotify-host:80/mytoken123456789?disabletls=Yes", result)
}

func TestNormalizeGotifyURL_Port443_NoChange(t *testing.T) {
	t.Parallel()
	raw := "gotify://gotify-host:443/mytoken123456789"
	require.Equal(t, raw, normalizeGotifyURL(raw))
}

func TestNormalizeGotifyURL_NoPort_NoChange(t *testing.T) {
	t.Parallel()
	raw := "gotify://gotify-host/mytoken123456789"
	require.Equal(t, raw, normalizeGotifyURL(raw))
}

func TestNormalizeGotifyURL_AlreadyHasDisableTLS_NoChange(t *testing.T) {
	t.Parallel()
	raw := "gotify://192.168.2.135:8080/token?disabletls=No"
	require.Equal(t, raw, normalizeGotifyURL(raw))
}

func TestNormalizeGotifyURL_NonGotifyURL_NoChange(t *testing.T) {
	t.Parallel()
	raw := "slack://token-a/token-b/token-c"
	require.Equal(t, raw, normalizeGotifyURL(raw))
}

func TestMaskNotifyUrl_AppriseNestedURL(t *testing.T) {
	raw := "apprise+mailto://user:pass@example.com?to=alerts@example.com"
	require.Equal(t, "apprise+mailto://***:***@example.com?to=alerts%40example.com", MaskNotifyUrl(raw))
}

func TestMaskNotifyUrl_AppriseMailtoQueryCredentials(t *testing.T) {
	raw := "apprise+mailtos://example.com?smtp=smtp.example.com&from=alerts@example.com&to=admin@example.com&user=alerts@example.com&pass=secret"
	require.Equal(t, "apprise+mailtos://example.com?from=alerts%40example.com&pass=***&smtp=smtp.example.com&to=admin%40example.com&user=***", MaskNotifyUrl(raw))
}

func TestMaskNotifyUrl_AppriseDiscordWebhook(t *testing.T) {
	raw := "apprise+https://discord.com/api/webhooks/123456789/token-secret"
	require.Equal(t, "apprise+https://discord.com/api/webhooks/123456789/***", MaskNotifyUrl(raw))
}

func TestMaskNotifyUrl_AppriseSlackWebhook(t *testing.T) {
	raw := "apprise+https://hooks.slack.com/services/T000/B000/SECRET"
	require.Equal(t, "apprise+https://hooks.slack.com/services/***/***/***", MaskNotifyUrl(raw))
}

func TestMaskNotifyUrl_AppriseTelegram(t *testing.T) {
	raw := "apprise+tgram://123456789:ABCDEF/12345/"
	require.Equal(t, "apprise+tgram://***/12345/", MaskNotifyUrl(raw))
}

func TestSendAppriseNotification_Text(t *testing.T) {
	tempDir := t.TempDir()
	argsPath := filepath.Join(tempDir, "args.txt")
	bodyPath := filepath.Join(tempDir, "body.txt")
	scriptPath := writeExecutable(t, tempDir, "mock-apprise.sh", "#!/bin/sh\nprintf '%s\n' \"$@\" > \"$SCRUTINY_ARGS_PATH\"\ncat > \"$SCRUTINY_BODY_PATH\"\n")

	originalExec := execCommandContext
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, scriptPath, args...)
		cmd.Env = append(os.Environ(),
			"SCRUTINY_ARGS_PATH="+argsPath,
			"SCRUTINY_BODY_PATH="+bodyPath,
		)
		return cmd
	}
	t.Cleanup(func() {
		execCommandContext = originalExec
	})

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Scrutiny test",
			Message: "plain text body",
		},
	}

	err := notify.SendAppriseNotification("apprise+mailto://example.com?to=alerts@example.com")
	require.NoError(t, err)

	argsData, err := os.ReadFile(argsPath)
	require.NoError(t, err)
	bodyData, err := os.ReadFile(bodyPath)
	require.NoError(t, err)

	require.Equal(t, "plain text body", string(bodyData))
	require.Contains(t, string(argsData), "--title")
	require.Contains(t, string(argsData), "Scrutiny test")
	require.Contains(t, string(argsData), "--input-format")
	require.Contains(t, string(argsData), "text")
	require.Contains(t, string(argsData), "mailto://example.com?to=alerts@example.com")
	require.NotContains(t, string(argsData), "apprise+mailto://")
	// "--" must come right before the target so it can never be parsed as an option.
	require.Regexp(t, `--\s+mailto://example\.com`, string(argsData))
}

func TestSendAppriseNotification_HTML(t *testing.T) {
	tempDir := t.TempDir()
	argsPath := filepath.Join(tempDir, "args.txt")
	bodyPath := filepath.Join(tempDir, "body.txt")
	scriptPath := writeExecutable(t, tempDir, "mock-apprise.sh", "#!/bin/sh\nprintf '%s\n' \"$@\" > \"$SCRUTINY_ARGS_PATH\"\ncat > \"$SCRUTINY_BODY_PATH\"\n")

	originalExec := execCommandContext
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, scriptPath, args...)
		cmd.Env = append(os.Environ(),
			"SCRUTINY_ARGS_PATH="+argsPath,
			"SCRUTINY_BODY_PATH="+bodyPath,
		)
		return cmd
	}
	t.Cleanup(func() {
		execCommandContext = originalExec
	})

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject:     "Scrutiny HTML test",
			Message:     "plain text body",
			HTMLMessage: "<p>html body</p>",
		},
	}

	err := notify.SendAppriseNotification("apprise+discord://123/abc")
	require.NoError(t, err)

	argsData, err := os.ReadFile(argsPath)
	require.NoError(t, err)
	bodyData, err := os.ReadFile(bodyPath)
	require.NoError(t, err)

	require.Equal(t, "<p>html body</p>", string(bodyData))
	require.Contains(t, string(argsData), "html")
	require.Contains(t, string(argsData), "discord://123/abc")
}

func TestSendAppriseNotification_Failure(t *testing.T) {
	tempDir := t.TempDir()
	scriptPath := writeExecutable(t, tempDir, "mock-apprise-fail.sh", "#!/bin/sh\necho 'failed to send' >&2\nexit 1\n")

	originalExec := execCommandContext
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		return exec.CommandContext(ctx, scriptPath, args...)
	}
	t.Cleanup(func() {
		execCommandContext = originalExec
	})

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Scrutiny fail test",
			Message: "plain text body",
		},
	}

	err := notify.SendAppriseNotification("apprise+mailto://example.com")
	require.Error(t, err)
	require.Contains(t, err.Error(), "failed to send Apprise notification")
	require.Contains(t, err.Error(), "failed to send")
}

func TestSendToUrls_AppriseAndScript(t *testing.T) {
	tempDir := t.TempDir()
	scriptNotifyPath := writeExecutable(t, tempDir, "notify-script.sh", "#!/bin/sh\nexit 0\n")
	appriseLogPath := filepath.Join(tempDir, "apprise-targets.txt")
	appriseScriptPath := writeExecutable(t, tempDir, "mock-apprise.sh", "#!/bin/sh\nprintf '%s\n' \"$@\" > \"$SCRUTINY_ARGS_PATH\"\ncat >/dev/null\n")

	originalExec := execCommandContext
	execCommandContext = func(ctx context.Context, name string, args ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, appriseScriptPath, args...)
		cmd.Env = append(os.Environ(), "SCRUTINY_ARGS_PATH="+appriseLogPath)
		return cmd
	}
	t.Cleanup(func() {
		execCommandContext = originalExec
	})

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject: "Scrutiny mix test",
			Message: "plain text body",
		},
	}

	err := notify.SendToUrls([]string{
		"apprise+mailto://example.com?to=alerts@example.com",
		"script://" + scriptNotifyPath,
	})
	require.NoError(t, err)

	argsData, err := os.ReadFile(appriseLogPath)
	require.NoError(t, err)
	require.Contains(t, string(argsData), "mailto://example.com?to=alerts@example.com")
	require.False(t, strings.Contains(string(argsData), "script://"))
}

func TestSendSMTPNotification_MultipartAlternative(t *testing.T) {
	server := newMockSMTPServer(t)
	defer server.Close()

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject:     "Scrutiny HTML test",
			Message:     "plain text body",
			HTMLMessage: "<p>html body</p>",
		},
	}

	err := notify.SendSMTPNotification(server.URL())
	require.NoError(t, err)

	data := server.LastData()
	require.Contains(t, data, "Content-Type: multipart/alternative;")
	require.Contains(t, data, "Content-Type: text/plain; charset=UTF-8")
	require.Contains(t, data, "Content-Type: text/html; charset=UTF-8")
	require.Contains(t, data, "plain text body")
	require.Contains(t, data, "<p>html body</p>")
}

func TestSendToUrls_ShoutrrrGeneric(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil || r.Method != http.MethodPost || string(body) != "Drive warning" || r.URL.Path != "/notify" {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	n := Notify{Logger: logrus.StandardLogger(), Payload: Payload{Message: "Drive warning"}}
	target := "generic://" + server.Listener.Addr().String()
	require.NoError(t, n.SendToUrls([]string{target + "/notify?disabletls=yes"}))
	require.Error(t, n.SendToUrls([]string{target + "/missing?disabletls=yes"}))
}

func TestSendToUrls_SMTPUsesNativeSender(t *testing.T) {
	server := newMockSMTPServer(t)
	defer server.Close()

	notify := &Notify{
		Logger: logrus.StandardLogger(),
		Payload: Payload{
			Subject:     "Scrutiny SMTP route test",
			Message:     "plain text body",
			HTMLMessage: "<p>html body</p>",
		},
	}

	err := notify.SendToUrls([]string{server.URL()})
	require.NoError(t, err)

	data := server.LastData()
	require.Contains(t, data, "Content-Type: multipart/alternative;")
	require.Contains(t, data, "plain text body")
	require.Contains(t, data, "<p>html body</p>")
}

type mockSMTPServer struct {
	listener net.Listener
	mu       sync.Mutex
	lastData string
}

func newMockSMTPServer(t *testing.T) *mockSMTPServer {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)

	server := &mockSMTPServer{listener: listener}
	go server.serve(t)
	return server
}

func (s *mockSMTPServer) URL() string {
	return "smtp://" + s.listener.Addr().String() + "/?fromaddress=sender@example.com&toaddresses=recipient@example.com&usestarttls=No&auth=None"
}

func (s *mockSMTPServer) Close() {
	_ = s.listener.Close()
}

func (s *mockSMTPServer) LastData() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastData
}

func (s *mockSMTPServer) serve(t *testing.T) {
	t.Helper()

	conn, err := s.listener.Accept()
	if err != nil {
		return
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	writeSMTPLine(t, writer, "220 mock-smtp ESMTP")

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")

		switch {
		case strings.HasPrefix(line, "EHLO"), strings.HasPrefix(line, "HELO"):
			writeSMTPLine(t, writer, "250-mock-smtp")
			writeSMTPLine(t, writer, "250 OK")
		case strings.HasPrefix(line, "MAIL FROM:"):
			writeSMTPLine(t, writer, "250 OK")
		case strings.HasPrefix(line, "RCPT TO:"):
			writeSMTPLine(t, writer, "250 OK")
		case strings.HasPrefix(line, "DATA"):
			if !s.handleSMTPData(t, reader, writer) {
				return
			}
		case strings.HasPrefix(line, "QUIT"):
			writeSMTPLine(t, writer, "221 Bye")
			return
		default:
			writeSMTPLine(t, writer, "250 OK")
		}
	}
}

// handleSMTPData consumes a DATA payload up to the terminating "." line and records it.
// Returns false when the connection should be closed (read error).
func (s *mockSMTPServer) handleSMTPData(t *testing.T, reader *bufio.Reader, writer *bufio.Writer) bool {
	t.Helper()
	writeSMTPLine(t, writer, "354 End data with <CR><LF>.<CR><LF>")

	var data strings.Builder
	for {
		part, readErr := reader.ReadString('\n')
		if readErr != nil {
			return false
		}
		if part == ".\r\n" {
			break
		}
		data.WriteString(part)
	}

	s.mu.Lock()
	s.lastData = data.String()
	s.mu.Unlock()

	writeSMTPLine(t, writer, "250 OK")
	return true
}

func writeSMTPLine(t *testing.T, writer *bufio.Writer, line string) {
	t.Helper()
	_, err := writer.WriteString(line + "\r\n")
	require.NoError(t, err)
	require.NoError(t, writer.Flush())
}

func TestLoadHeartbeatDatabaseUrls_FiltersDisabled(t *testing.T) {
	t.Parallel()
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	fakeDatabase.EXPECT().
		GetNotifyUrls(gomock.Any()).
		Return([]models.NotifyUrl{
			{ID: 1, URL: "slack://token", HeartbeatEnabled: true},
			{ID: 2, URL: "discord://token", HeartbeatEnabled: false},
			{ID: 3, URL: "generic://healthchecks.io", HeartbeatEnabled: true},
		}, nil).
		Times(1)

	n := Notify{Logger: logrus.StandardLogger()}
	n.LoadHeartbeatDatabaseUrls(context.Background(), fakeDatabase)

	require.Equal(t, []string{"slack://token", "generic://healthchecks.io"}, n.DatabaseUrls)
}

func TestLoadHeartbeatDatabaseUrls_RepoError_Degrades(t *testing.T) {
	t.Parallel()
	mockCtrl := gomock.NewController(t)
	defer mockCtrl.Finish()
	fakeDatabase := mock_database.NewMockDeviceRepo(mockCtrl)

	fakeDatabase.EXPECT().
		GetNotifyUrls(gomock.Any()).
		Return(nil, errors.New("db error")).
		Times(1)

	n := Notify{Logger: logrus.StandardLogger()}
	n.LoadHeartbeatDatabaseUrls(context.Background(), fakeDatabase)

	require.Empty(t, n.DatabaseUrls)
}

// pastOnlyAirflowTemp builds attribute 190 as smartctl reports it after an old over-temperature
// excursion: when_failed "past", Value tracking the current temperature, Worst stuck at the low.
func pastOnlyAirflowTemp(value, worst int64) *measurements.SmartAtaAttribute {
	attr := &measurements.SmartAtaAttribute{AttributeId: 190, Value: value, Worst: worst, Threshold: 40, WhenFailed: "past"}
	attr.PopulateAttributeStatus(nil, false)
	return attr
}

// Issue #1143: Value moves between runs under a "past" mark; that is not a change.
func TestShouldNotify_NoRepeat_AtaPastFailureValueMovesIsNotChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{"190": pastOnlyAirflowTemp(72, 37)}
	current := map[string]measurements.SmartAttribute{"190": pastOnlyAirflowTemp(71, 37)}
	require.False(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelWarn, previous, current))
}

// A lower Worst under a "past" mark is a new excursion since the previous submission.
func TestShouldNotify_NoRepeat_AtaPastFailureNewWorstIsChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{"190": pastOnlyAirflowTemp(72, 37)}
	current := map[string]measurements.SmartAttribute{"190": pastOnlyAirflowTemp(72, 35)}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelWarn, previous, current))
}

// The first submission with the mark still notifies once: the status bit is new.
func TestShouldNotify_NoRepeat_AtaPastFailureFirstSeenIsChange(t *testing.T) {
	t.Parallel()
	previous := map[string]measurements.SmartAttribute{
		"190": &measurements.SmartAtaAttribute{AttributeId: 190, Value: 72, Worst: 37, Threshold: 40, Status: pkg.AttributeStatusPassed},
	}
	current := map[string]measurements.SmartAttribute{"190": pastOnlyAirflowTemp(72, 37)}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelWarn, previous, current))
}

// An attribute with a finding of its own besides the "past" mark keeps the Value comparison.
func TestShouldNotify_NoRepeat_AtaPastFailureWithOwnWarningValueChanged(t *testing.T) {
	t.Parallel()
	withOwnWarning := func(value int64) *measurements.SmartAtaAttribute {
		attr := pastOnlyAirflowTemp(value, 37)
		attr.StatusReason += "Observed Failure Rate for Non-Critical Attribute is greater than 10%"
		return attr
	}
	previous := map[string]measurements.SmartAttribute{"190": withOwnWarning(72)}
	current := map[string]measurements.SmartAttribute{"190": withOwnWarning(71)}
	require.True(t, shouldNotifyNoRepeat(t, pkg.MetricsNotifyLevelWarn, previous, current))
}

// shouldNotify keeps the tests that only check the decision to one return value.
func shouldNotify(logger logrus.FieldLogger, device *models.Device, smartAttrs *measurements.Smart, notifyLevel pkg.MetricsNotifyLevel, statusThreshold pkg.MetricsStatusThreshold, statusFilterAttributes pkg.MetricsStatusFilterAttributes, repeatNotifications bool, deviceID string, c *gin.Context, deviceRepo database.DeviceRepo, cfg config.Interface, previousDeviceStatus pkg.DeviceStatus) bool {
	notify, _ := ShouldNotify(logger, device, smartAttrs, notifyLevel, statusThreshold, statusFilterAttributes, repeatNotifications, deviceID, c, deviceRepo, cfg, previousDeviceStatus)
	return notify
}
