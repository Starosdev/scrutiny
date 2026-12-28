package handler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"gorm.io/gorm"
)

const (
	exportDriveA = "11111111-1111-5111-8111-111111111111"
	exportDriveB = "22222222-2222-5222-8222-222222222222"
)

func exportRequest(t *testing.T, query string, expect func(repo *mock_database.MockDeviceRepoMockRecorder)) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	expect(repo.EXPECT())
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set("LOGGER", logrus.WithField("test", t.Name()))
		c.Set("DEVICE_REPOSITORY", repo)
	})
	router.GET("/api/devices/export", handler.ExportDevices)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/devices/export?"+query, nil))
	return response
}

func TestExportDevicesReturnsHistoryAndItsDetail(t *testing.T) {
	response := exportRequest(t, "duration_key=month&device_id="+exportDriveB+"&device_id="+exportDriveA+"&device_id="+exportDriveB, func(repo *mock_database.MockDeviceRepoMockRecorder) {
		for _, id := range []string{exportDriveA, exportDriveB} {
			repo.GetDeviceDetails(gomock.Any(), id).Return(models.Device{DeviceID: id, SerialNumber: "serial-" + id[:1]}, nil)
			repo.GetSmartAttributeHistory(gomock.Any(), id, "month", 0, 0, nil).Return([]measurements.Smart{{DeviceID: id, PowerOnHours: 5}}, nil)
		}
		repo.GetSmartTemperatureHistoryForDevices(gomock.Any(), "month", []string{exportDriveA, exportDriveB}).
			Return(map[string][]measurements.SmartTemperature{exportDriveA: {{Date: time.Now(), Temp: 32}, {Date: time.Now().Add(-time.Hour), Temp: 31}}}, nil)
		repo.GetMergedOverrides(gomock.Any()).Return([]overrides.AttributeOverride{})
	})
	require.Equal(t, http.StatusOK, response.Code)
	require.Contains(t, response.Header().Get("Content-Disposition"), "attachment")
	require.NotContains(t, response.Body.String(), `"temp_history":null`)

	var body struct{ Data models.DeviceExport }
	require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
	require.Len(t, body.Data.Devices, 2)
	require.Equal(t, "serial-1", body.Data.Devices[0].Device.SerialNumber)
	require.Equal(t, int64(31), body.Data.Devices[0].TempHistory[0].Temp)
	require.Empty(t, body.Data.Devices[1].TempHistory)

	// A reader must be able to tell that data older than a week has less detail.
	periods := body.Data.Resolution
	require.Len(t, periods, 2)
	require.Equal(t, []string{"daily", "hourly", "weekly", "weekly"},
		[]string{periods[0].Smart, periods[0].Temperature, periods[1].Smart, periods[1].Temperature})
	require.Equal(t, body.Data.ExportedAt, periods[0].To)
	require.Equal(t, periods[0].From, periods[1].To)
}

func TestExportDevicesRejectsBadRequests(t *testing.T) {
	none := func(*mock_database.MockDeviceRepoMockRecorder) {}
	for name, query := range map[string]string{
		"no device":        "",
		"too many devices": strings.Repeat("device_id="+exportDriveA+"&", 51),
		"unknown period":   "duration_key=decade&device_id=" + exportDriveA,
		"invalid id":       "device_id=%22%29",
	} {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, http.StatusBadRequest, exportRequest(t, query, none).Code)
		})
	}
}

func TestExportDevicesNeverReturnsAPartialFile(t *testing.T) {
	for err, status := range map[error]int{
		gorm.ErrRecordNotFound:      http.StatusNotFound,
		errors.New("lookup failed"): http.StatusInternalServerError,
	} {
		response := exportRequest(t, "device_id="+exportDriveA, func(repo *mock_database.MockDeviceRepoMockRecorder) {
			repo.GetDeviceDetails(gomock.Any(), exportDriveA).Return(models.Device{}, err)
		})
		require.Equal(t, status, response.Code)
	}

	failed := exportRequest(t, "device_id="+exportDriveA, func(repo *mock_database.MockDeviceRepoMockRecorder) {
		repo.GetDeviceDetails(gomock.Any(), exportDriveA).Return(models.Device{DeviceID: exportDriveA}, nil)
		repo.GetSmartTemperatureHistoryForDevices(gomock.Any(), "forever", []string{exportDriveA}).Return(nil, nil)
		repo.GetMergedOverrides(gomock.Any()).Return(nil)
		repo.GetSmartAttributeHistory(gomock.Any(), exportDriveA, "forever", 0, 0, nil).Return(nil, errors.New("query failed"))
	})
	require.Equal(t, http.StatusInternalServerError, failed.Code)
	require.Empty(t, failed.Header().Get("Content-Disposition"))
}
