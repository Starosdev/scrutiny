package handler_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestGetDeviceErrorLog(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, test := range map[string]struct {
		log  *models.DeviceErrorLog
		err  error
		body string
		code int
	}{
		"reported":       {log: &models.DeviceErrorLog{DeviceID: "device-1", Count: 342, Entries: []models.DeviceErrorLogEntry{{Number: 342}}}, code: http.StatusOK, body: `"count":342`},
		"never reported": {code: http.StatusOK, body: `{"data":{"error_log":null},"success":true}`},
		"failure":        {err: errors.New("db failed"), code: http.StatusInternalServerError, body: `{"success":false}`},
	} {
		t.Run(name, func(t *testing.T) {
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().GetDeviceDetails(gomock.Any(), "device-1").Return(models.Device{DeviceID: "device-1"}, nil)
			repo.EXPECT().GetDeviceErrorLog(gomock.Any(), "device-1").Return(test.log, test.err)
			r := gin.New()
			r.Use(func(c *gin.Context) {
				c.Set("DEVICE_REPOSITORY", repo)
				c.Set("LOGGER", logrus.WithField("test", t.Name()))
			})
			r.GET("/api/device/:id/error-log", handler.GetDeviceErrorLog)

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/device/device-1/error-log", http.NoBody))

			require.Equal(t, test.code, w.Code)
			require.Contains(t, w.Body.String(), test.body)
		})
	}
}
