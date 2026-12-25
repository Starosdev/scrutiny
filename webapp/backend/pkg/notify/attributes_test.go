package notify

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
)

func crcWarning(raw int64) *measurements.SmartAtaAttribute {
	return &measurements.SmartAtaAttribute{
		AttributeId: 199, Value: 200, RawValue: raw,
		Status: pkg.AttributeStatusWarningScrutiny, StatusReason: "status forced by user configuration",
	}
}

func reallocatedFailure(raw int64) *measurements.SmartAtaAttribute {
	return &measurements.SmartAtaAttribute{
		AttributeId: 5, Value: 100, RawValue: raw,
		Status: pkg.AttributeStatusFailedScrutiny, StatusReason: "too many",
	}
}

func attributeIDs(attributes []NotificationAttribute) []string {
	ids := []string{}
	for _, attribute := range attributes {
		ids = append(ids, attribute.AttributeID)
	}
	return ids
}

func TestShouldNotify_ReturnsTriggeringAttributes(t *testing.T) {
	passed := &measurements.SmartAtaAttribute{AttributeId: 9, Status: pkg.AttributeStatusPassed}
	current := map[string]measurements.SmartAttribute{"5": reallocatedFailure(8), "9": passed, "199": crcWarning(3)}

	for _, tt := range []struct {
		name          string
		level         pkg.MetricsNotifyLevel
		filter        pkg.MetricsStatusFilterAttributes
		repeat        bool
		healthFailed  bool
		previous      map[string]measurements.SmartAttribute
		current       map[string]measurements.SmartAttribute
		wantAttribute []string
	}{
		{name: "fail level lists failures only", level: pkg.MetricsNotifyLevelFail, repeat: true, current: current, wantAttribute: []string{"5"}},
		{name: "warn level lists failures before warnings", level: pkg.MetricsNotifyLevelWarn, repeat: true, current: current, wantAttribute: []string{"5", "199"}},
		{name: "critical filter drops non-critical attributes", level: pkg.MetricsNotifyLevelWarn, filter: pkg.MetricsStatusFilterAttributesCritical, repeat: true, current: current, wantAttribute: []string{"5"}},
		{name: "without repeat only the changed attribute is listed", level: pkg.MetricsNotifyLevelWarn, current: current,
			previous: map[string]measurements.SmartAttribute{"5": reallocatedFailure(8), "199": crcWarning(2)}, wantAttribute: []string{"199"}},
		{name: "overall health failure lists the current failures", level: pkg.MetricsNotifyLevelFail, healthFailed: true, current: current, wantAttribute: []string{"5"}},
		{name: "overall health failure without a failing attribute", level: pkg.MetricsNotifyLevelFail, healthFailed: true,
			current: map[string]measurements.SmartAttribute{"9": passed}, wantAttribute: []string{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			device := models.Device{DeviceStatus: pkg.DeviceStatusFailedScrutiny}
			smart := measurements.Smart{Attributes: tt.current, OverallHealthFailed: tt.healthFailed}
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().GetPreviousSmartSubmission(gomock.Any(), "").Return([]measurements.Smart{{Attributes: tt.previous}}, nil).AnyTimes()

			notify, attributes := ShouldNotify(logrus.StandardLogger(), &device, &smart, tt.level, pkg.MetricsStatusThresholdBoth, tt.filter, tt.repeat, "", &gin.Context{}, repo, nil, pkg.DeviceStatusPassed)

			require.True(t, notify)
			require.Equal(t, tt.wantAttribute, attributeIDs(attributes))
		})
	}
}

func TestPayload_WarningNamesAttributeAndIsNotAnError(t *testing.T) {
	now := time.Date(2026, 11, 5, 0, 0, 4, 0, time.UTC)
	payload := NewPayload(models.Device{
		HostId: "NAS", DeviceName: "sata1", SerialNumber: "SERIAL", DeviceType: "sat", DeviceStatus: pkg.DeviceStatusPassed,
	}, false, now)
	smart := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{"199": crcWarning(0)}}
	payload.SetAttributes(notificationAttributes(&smart, []string{"199"}))

	require.Equal(t, NotifyFailureTypeScrutinyWarning, payload.FailureType)
	require.Equal(t, "Scrutiny SMART warning detected on device: sata1 (host: NAS)", payload.Subject)
	require.Equal(t, `Scrutiny SMART warning notification for device: sata1
Host Id: NAS
Failure Type: ScrutinyWarning
Device Name: sata1
Device Serial: SERIAL
Device Type: sat

Attributes:
  - 199 UltraDMA CRC Error Count = 0 (warning: status forced by user configuration)

Date: 2026-11-05T00:00:04Z`, payload.Message)
	require.Contains(t, payload.HTMLMessage, "DRIVE WARNING")
	require.Contains(t, payload.HTMLMessage, "199 UltraDMA CRC Error Count = 0")
	require.NotContains(t, payload.HTMLMessage, "SMART error")

	body, err := json.Marshal(payload)
	require.NoError(t, err)
	require.Contains(t, string(body), `"attributes":[{"attribute_id":"199","name":"UltraDMA CRC Error Count","status":"warning","status_reason":"status forced by user configuration","value":0}]`)
}

func TestNotificationAttributeString(t *testing.T) {
	require.Equal(t, "3 Spin-Up Time = 1, threshold 21 (failed: too low)",
		NotificationAttribute{AttributeID: "3", Name: "Spin-Up Time", Value: 1, Threshold: 21, Status: "failed", StatusReason: "too low"}.String())
	require.Equal(t, "unknown_id = 1 (warning)",
		NotificationAttribute{AttributeID: "unknown_id", Name: "unknown_id", Value: 1, Status: "warning"}.String())
}

func TestEmailSubject_Prefix(t *testing.T) {
	for prefix, want := range map[string]string{
		"":                            "Alert",
		"[Scrutiny]":                  "[Scrutiny] Alert",
		" [Scrutiny] ":                "[Scrutiny] Alert",
		"[NAS]\r\nBcc: x@example.com": "[NAS] Bcc: x@example.com Alert",
	} {
		t.Setenv("SCRUTINY_NOTIFY_SUBJECT_PREFIX", prefix)
		cfg, err := config.Create()
		require.NoError(t, err)
		n := Notify{Config: cfg, Payload: Payload{Subject: "Alert"}}
		require.Equal(t, want, n.emailSubject())
		require.Equal(t, "Alert", n.Payload.Subject, "other targets keep the plain subject")
	}

	n := Notify{Payload: Payload{Subject: "Alert on\r\nBcc: x@example.com"}}
	require.Equal(t, "Alert on Bcc: x@example.com", n.emailSubject(), "line breaks cannot end the header")
}
