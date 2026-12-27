package handler_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// The mock has no UpdateDeviceReplacementRiskScore call, so storing a score fails the test.
func TestEmmcGetsNoReplacementRisk(t *testing.T) {
	cfg, err := config.Create()
	require.NoError(t, err)
	device := models.Device{DeviceID: "chip", WWN: "cid", DeviceProtocol: pkg.DeviceProtocolEmmc}
	smart := measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"life_time_a": &measurements.SmartNvmeAttribute{AttributeId: "life_time_a", Value: 1},
	}}
	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	repo.EXPECT().GetDeviceDetails(gomock.Any(), "chip").Return(device, nil).Times(2)
	repo.EXPECT().UpdateDevice(gomock.Any(), "chip", gomock.Any()).Return(device, nil)
	repo.EXPECT().SaveSmartAttributes(gomock.Any(), "chip", gomock.Any()).Return(smart, nil)
	repo.EXPECT().UpdateDeviceHasForcedFailure(gomock.Any(), "chip", false).Return(nil)
	repo.EXPECT().SaveSmartTemperature(gomock.Any(), "cid", "chip", gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	repo.EXPECT().LoadSettings(gomock.Any()).Return(nil, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("LOGGER", logrus.WithField("test", t.Name()))
		c.Set("CONFIG", cfg)
		c.Set("DEVICE_REPOSITORY", repo)
	})
	router.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
	router.GET("/api/device/:id/replacement-risk", handler.GetDeviceReplacementRisk)

	request := httptest.NewRequest(http.MethodPost, "/api/device/chip/smart", strings.NewReader(smartPayload(0)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/device/chip/replacement-risk", http.NoBody))
	require.Equal(t, http.StatusOK, response.Code)
	require.JSONEq(t, `{"success":true,"data":null}`, response.Body.String())
}
