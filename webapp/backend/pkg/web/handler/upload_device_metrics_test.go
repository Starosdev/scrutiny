package handler_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// smartPayload builds a minimal smartctl JSON payload with the given exit_status.
func smartPayload(exitStatus int) string {
	payload := map[string]interface{}{
		"json_format_version": []int{1, 0},
		"smartctl": map[string]interface{}{
			"version":     []int{7, 3},
			"exit_status": exitStatus,
		},
		"device": map[string]interface{}{
			"name":     "/dev/sda",
			"type":     "ata",
			"protocol": "ATA",
		},
	}
	b, _ := json.Marshal(payload)
	return string(b)
}

// setupMetricsRouter creates a minimal router for UploadDeviceMetrics exit_status
// rejection tests. The mock repo resolves the device but no further DB calls are
// expected because the handler should reject before reaching them.
func setupMetricsRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	mockCtrl := gomock.NewController(t)
	t.Cleanup(func() { mockCtrl.Finish() })

	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeRepo := mock_database.NewMockDeviceRepo(mockCtrl)

	device := models.Device{DeviceID: testDeviceWWN, DeviceName: "/dev/sda"}
	fakeRepo.EXPECT().GetDeviceDetails(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
	fakeRepo.EXPECT().GetDeviceByWWN(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()

	// CONFIG and DEVICE_REPOSITORY are required by the handler middleware.
	// No further mock expectations are set because the handler must reject
	// before calling UpdateDevice or SaveSmartAttributes.
	_ = fakeConfig

	logger := logrus.WithField("test", t.Name())
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("CONFIG", fakeConfig)
		c.Set("DEVICE_REPOSITORY", fakeRepo)
		c.Set("LOGGER", logger)
		c.Next()
	})
	r.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
	return r
}

// setupMetricsRouterAccept creates a router for UploadDeviceMetrics tests where the
// exit_status validation passes and the handler proceeds to persist data. The mock
// repo stubs all DB calls that occur after validation.
func setupMetricsRouterAccept(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	mockCtrl := gomock.NewController(t)
	t.Cleanup(func() { mockCtrl.Finish() })

	fakeConfig := mock_config.NewMockInterface(mockCtrl)
	fakeRepo := mock_database.NewMockDeviceRepo(mockCtrl)

	device := models.Device{DeviceID: testDeviceWWN, DeviceName: "/dev/sda", DeviceStatus: pkg.DeviceStatusPassed}
	fakeRepo.EXPECT().GetDeviceDetails(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
	fakeRepo.EXPECT().GetDeviceByWWN(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
	fakeRepo.EXPECT().UpdateDevice(gomock.Any(), gomock.Any(), gomock.Any()).Return(device, nil).AnyTimes()
	fakeRepo.EXPECT().SaveSmartAttributes(gomock.Any(), gomock.Any(), gomock.Any()).Return(measurements.Smart{Status: pkg.DeviceStatusPassed}, nil).AnyTimes()
	fakeRepo.EXPECT().UpdateDeviceHasForcedFailure(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	fakeRepo.EXPECT().SaveSmartTemperature(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
	fakeRepo.EXPECT().LoadSettings(gomock.Any()).Return(&models.Settings{}, nil).AnyTimes()

	fakeConfig.EXPECT().GetBool(gomock.Any()).Return(false).AnyTimes()
	fakeConfig.EXPECT().GetInt(gomock.Any()).Return(0).AnyTimes()

	logger := logrus.WithField("test", t.Name())
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("CONFIG", fakeConfig)
		c.Set("DEVICE_REPOSITORY", fakeRepo)
		c.Set("LOGGER", logger)
		c.Next()
	})
	r.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
	return r
}

func TestUploadDeviceMetrics_ExitStatus_FatalBit0(t *testing.T) {
	router := setupMetricsRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(1)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
	require.Contains(t, w.Body.String(), "unreliable data")
}

func TestUploadDeviceMetrics_ExitStatus_FatalBit1(t *testing.T) {
	router := setupMetricsRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(2)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
	require.Contains(t, w.Body.String(), "unreliable data")
}

func TestUploadDeviceMetrics_ExitStatus_FatalBits0And1(t *testing.T) {
	// exit_status 3 = bits 0x01 | 0x02; both are fatal
	router := setupMetricsRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(3)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
	require.Contains(t, w.Body.String(), "unreliable data")
}

func TestUploadDeviceMetrics_ExitStatus_ChecksumNotFatal(t *testing.T) {
	// exit_status 4 = bit 0x04 (checksum error). This is intentionally
	// treated as non-fatal because the JSON data is usually still valid
	// and many drives behind RAID/HBA controllers intermittently return it.
	router := setupMetricsRouterAccept(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(4)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "success")
}

func TestUploadDeviceMetrics_ExitStatus_ChecksumWithInfoBitsNotFatal(t *testing.T) {
	// exit_status 0x44 = bit 0x04 (checksum) + bit 0x40 (error log has errors).
	// Neither is fatal; data should be accepted.
	router := setupMetricsRouterAccept(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(0x44)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "success")
}

func TestUploadDeviceMetrics_ExitStatus_ErrorLogNotFatal(t *testing.T) {
	// exit_status 64 = bit 0x40 (error log contains records of errors).
	// This is informational and should not block data persistence.
	router := setupMetricsRouterAccept(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(64)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "success")
}

func TestUploadDeviceMetrics_ExitStatus_SelfTestLogNotFatal(t *testing.T) {
	// exit_status 128 = bit 0x80 (self-test log contains errors).
	// This is informational and should not block data persistence.
	router := setupMetricsRouterAccept(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(128)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Contains(t, w.Body.String(), "success")
}

func TestUploadDeviceMetrics_ExitStatus_FatalBitWithInfoBits(t *testing.T) {
	// exit_status 0x43 = bits 0, 1, and 6 set; bits 0-1 are fatal
	router := setupMetricsRouter(t)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", fmt.Sprintf("/api/device/%s/smart", testDeviceWWN), strings.NewReader(smartPayload(0x43)))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

// A warning on a passed drive reaches the target as a warning that names the attribute.
func TestUploadDeviceMetrics_WarningNotificationNamesAttribute(t *testing.T) {
	gin.SetMode(gin.TestMode)
	received := make(chan notify.Payload, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload notify.Payload
		if err := json.NewDecoder(r.Body).Decode(&payload); err == nil {
			received <- payload
		}
	}))
	defer server.Close()

	cfg, err := config.Create()
	require.NoError(t, err)
	cfg.Set("notify.urls", []string{server.URL})
	cfg.Set(config.DB_USER_SETTINGS_SUBKEY+".metrics.notify_level", int(pkg.MetricsNotifyLevelWarn))
	cfg.Set(config.DB_USER_SETTINGS_SUBKEY+".metrics.status_threshold", int(pkg.MetricsStatusThresholdBoth))
	cfg.Set(config.DB_USER_SETTINGS_SUBKEY+".metrics.repeat_notifications", true)

	device := models.Device{DeviceID: testDeviceWWN, DeviceName: "/dev/sda", DeviceProtocol: pkg.DeviceProtocolAta, DeviceStatus: pkg.DeviceStatusPassed}
	smart := measurements.Smart{Status: pkg.DeviceStatusPassed, Attributes: map[string]measurements.SmartAttribute{
		"199": &measurements.SmartAtaAttribute{AttributeId: 199, RawValue: 3, Status: pkg.AttributeStatusWarningScrutiny, StatusReason: "reason"},
	}}
	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	repo.EXPECT().GetDeviceDetails(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
	repo.EXPECT().GetDeviceByWWN(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
	repo.EXPECT().UpdateDevice(gomock.Any(), gomock.Any(), gomock.Any()).Return(device, nil)
	repo.EXPECT().SaveSmartAttributes(gomock.Any(), gomock.Any(), gomock.Any()).Return(smart, nil)
	repo.EXPECT().UpdateDeviceHasForcedFailure(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	repo.EXPECT().SaveSmartTemperature(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	repo.EXPECT().GetSmartAttributeHistory(gomock.Any(), testDeviceWWN, gomock.Any(), 0, 0, nil).Return(nil, nil).AnyTimes()
	repo.EXPECT().UpdateDeviceReplacementRiskScore(gomock.Any(), testDeviceWWN, gomock.Any()).Return(nil).AnyTimes()
	repo.EXPECT().LoadSettings(gomock.Any()).Return(&models.Settings{}, nil).AnyTimes()
	repo.EXPECT().GetNotifyUrls(gomock.Any()).Return(nil, nil)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("CONFIG", cfg)
		c.Set("DEVICE_REPOSITORY", repo)
		c.Set("LOGGER", logrus.WithField("test", t.Name()))
	})
	r.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/device/"+testDeviceWWN+"/smart", strings.NewReader(smartPayload(0))))
	require.Equal(t, http.StatusOK, w.Code)

	require.Len(t, received, 1)
	payload := <-received
	require.Equal(t, notify.NotifyFailureTypeScrutinyWarning, payload.FailureType)
	require.Equal(t, "Scrutiny SMART warning detected on device: /dev/sda", payload.Subject)
	require.Equal(t, []notify.NotificationAttribute{{AttributeID: "199", Name: "UltraDMA CRC Error Count", Value: 3, Status: "warning", StatusReason: "reason"}}, payload.Attributes)
	require.Contains(t, payload.Message, "  - 199 UltraDMA CRC Error Count = 3 (warning: reason)")
}

func TestUploadDeviceMetrics_UnarchivesOnlyAutoArchivedDevices(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, tc := range map[string]struct {
		auto    bool
		saveErr error
		want    int
	}{
		"auto-archived":                    {auto: true, want: 1},
		"archived by a person":             {auto: false, want: 0},
		"auto-archived, metrics not saved": {auto: true, saveErr: errors.New("influxdb down"), want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			cfg, err := config.Create()
			require.NoError(t, err)
			device := models.Device{DeviceID: testDeviceWWN, DeviceName: "/dev/sda", Archived: true, AutoArchived: tc.auto}
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().GetDeviceDetails(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
			repo.EXPECT().GetDeviceByWWN(gomock.Any(), testDeviceWWN).Return(device, nil).AnyTimes()
			repo.EXPECT().UpdateDevice(gomock.Any(), gomock.Any(), gomock.Any()).Return(device, nil)
			repo.EXPECT().SaveSmartAttributes(gomock.Any(), gomock.Any(), gomock.Any()).Return(measurements.Smart{}, tc.saveErr)
			repo.EXPECT().UpdateDeviceArchived(gomock.Any(), testDeviceWWN, false).Return(nil).Times(tc.want)
			repo.EXPECT().UpdateDeviceHasForcedFailure(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			repo.EXPECT().SaveSmartTemperature(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			repo.EXPECT().GetSmartAttributeHistory(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Return(nil, nil).AnyTimes()
			repo.EXPECT().UpdateDeviceReplacementRiskScore(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
			repo.EXPECT().LoadSettings(gomock.Any()).Return(&models.Settings{}, nil).AnyTimes()

			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("CONFIG", cfg)
				c.Set("DEVICE_REPOSITORY", repo)
				c.Set("LOGGER", logrus.WithField("test", t.Name()))
			})
			r.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/device/"+testDeviceWWN+"/smart", strings.NewReader(smartPayload(0))))
			require.Equal(t, tc.saveErr == nil, w.Code == http.StatusOK)
		})
	}
}
