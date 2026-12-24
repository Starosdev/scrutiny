package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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

// The dashboard shows the score stored on upload, so it has to be the score the drive page
// computes, trend included (#1260). Muted drives are scored too: mute only stops notifications.
func TestUploadStoresTheReplacementRiskTheDrivePageShows(t *testing.T) {
	cfg, err := config.Create()
	require.NoError(t, err)
	smart := func(mediaErrors int64, date time.Time) measurements.Smart {
		return measurements.Smart{Date: date, Status: pkg.DeviceStatusPassed, Attributes: map[string]measurements.SmartAttribute{
			"percentage_used": &measurements.SmartNvmeAttribute{AttributeId: "percentage_used", Value: 52},
			"media_errors":    &measurements.SmartNvmeAttribute{AttributeId: "media_errors", Value: mediaErrors},
		}}
	}
	latest, oldest := smart(60, time.Now()), smart(0, time.Now().AddDate(0, 0, -20))
	device := models.Device{DeviceID: "drive", WWN: "wwn", DeviceProtocol: pkg.DeviceProtocolNvme, Muted: true}

	stored := -1
	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	repo.EXPECT().GetDeviceDetails(gomock.Any(), "drive").Return(device, nil).Times(2)
	repo.EXPECT().UpdateDevice(gomock.Any(), "drive", gomock.Any()).Return(device, nil)
	repo.EXPECT().SaveSmartAttributes(gomock.Any(), "drive", gomock.Any()).Return(latest, nil)
	repo.EXPECT().UpdateDeviceHasForcedFailure(gomock.Any(), "drive", false).Return(nil)
	repo.EXPECT().SaveSmartTemperature(gomock.Any(), "wwn", "drive", gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)
	repo.EXPECT().LoadSettings(gomock.Any()).Return(nil, nil)
	repo.EXPECT().GetSmartAttributeHistory(gomock.Any(), "drive", "month", 0, 0, nil).Return([]measurements.Smart{latest, oldest}, nil).Times(2)
	repo.EXPECT().UpdateDeviceReplacementRiskScore(gomock.Any(), "drive", gomock.Any()).DoAndReturn(
		func(_ any, _ string, score int) error { stored = score; return nil })
	repo.EXPECT().GetLatestSmartSubmission(gomock.Any(), "drive").Return([]measurements.Smart{latest}, nil)

	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("LOGGER", logrus.WithField("test", t.Name()))
		c.Set("CONFIG", cfg)
		c.Set("DEVICE_REPOSITORY", repo)
	})
	router.POST("/api/device/:id/smart", handler.UploadDeviceMetrics)
	router.GET("/api/device/:id/replacement-risk", handler.GetDeviceReplacementRisk)

	request := httptest.NewRequest(http.MethodPost, "/api/device/drive/smart", strings.NewReader(smartPayload(0)))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	require.Equal(t, http.StatusOK, response.Code, response.Body.String())

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/device/drive/replacement-risk", http.NoBody))
	require.Equal(t, http.StatusOK, response.Code)
	var page models.ReplacementRiskResponse
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &page))
	require.Positive(t, page.Data.TrendBonus)
	require.Equal(t, page.Data.Score, stored)
}
