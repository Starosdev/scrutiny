package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	mock_config "github.com/analogj/scrutiny/webapp/backend/pkg/config/mock"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func setupNotifyUrlsRouter(t *testing.T, mockRepo *mock_database.MockDeviceRepo, mockCfg *mock_config.MockInterface) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger := logrus.WithField("test", t.Name())

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("LOGGER", logger)
		c.Set("DEVICE_REPOSITORY", mockRepo)
		c.Set("CONFIG", mockCfg)
		c.Next()
	})
	r.GET("/api/settings/notify-urls", handler.GetNotifyUrls)
	r.POST("/api/settings/notify-urls", handler.SaveNotifyUrl)
	r.PATCH("/api/settings/notify-urls/:id", handler.UpdateNotifyUrlHeartbeat)
	r.POST("/api/settings/notify-urls/:id/test", handler.TestNotifyUrl)
	return r
}

func TestGetNotifyUrls_IncludesHeartbeatEnabled(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockCfg := mock_config.NewMockInterface(mockCtrl)

	mockCfg.EXPECT().GetStringSlice("notify.urls").Return([]string{})
	mockRepo.EXPECT().GetNotifyUrls(gomock.Any()).Return([]models.NotifyUrl{
		{ID: 1, URL: "slack://token", Label: "Slack", Source: "ui", HeartbeatEnabled: false},
	}, nil)

	router := setupNotifyUrlsRouter(t, mockRepo, mockCfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/settings/notify-urls", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp struct {
		Success bool `json:"success"`
		Data    []struct {
			HeartbeatEnabled bool `json:"heartbeat_enabled"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.True(t, resp.Success)
	require.Len(t, resp.Data, 1)
	require.False(t, resp.Data[0].HeartbeatEnabled)
}

func TestGetNotifyUrls_FlagsOnlySkippedDatabaseTargets(t *testing.T) {
	ctrl := gomock.NewController(t)
	repo := mock_database.NewMockDeviceRepo(ctrl)
	cfg := mock_config.NewMockInterface(ctrl)
	cfg.EXPECT().GetStringSlice("notify.urls").Return([]string{"script:///configured"})
	repo.EXPECT().GetNotifyUrls(gomock.Any()).Return([]models.NotifyUrl{
		{ID: 1, URL: "script:///private-path", Source: "ui", HeartbeatEnabled: true},
		{ID: 2, URL: "apprise+ -c private-path", Source: "ui"},
		{ID: 3, URL: "apprise+mailto://test@example.org", Source: "ui"},
	}, nil)

	w := httptest.NewRecorder()
	setupNotifyUrlsRouter(t, repo, cfg).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/settings/notify-urls", nil))
	require.Equal(t, http.StatusOK, w.Code)
	var response struct {
		Data []map[string]any
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Len(t, response.Data, 4)
	require.NotContains(t, response.Data[0], "skip_reason")
	require.Contains(t, response.Data[1]["skip_reason"], "notify.urls")
	require.Contains(t, response.Data[2]["skip_reason"], "Apprise")
	for _, row := range response.Data[1:3] {
		require.NotContains(t, row["skip_reason"], "private-path")
	}
	require.NotContains(t, response.Data[3], "skip_reason")
}

func TestSaveNotifyUrl_PersistsHeartbeatEnabled(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockCfg := mock_config.NewMockInterface(mockCtrl)

	mockRepo.EXPECT().SaveNotifyUrl(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ interface{}, u *models.NotifyUrl) error {
			require.True(t, u.HeartbeatEnabled)
			u.ID = 42
			return nil
		},
	)

	router := setupNotifyUrlsRouter(t, mockRepo, mockCfg)

	body, _ := json.Marshal(map[string]interface{}{
		"url":               "generic://healthchecks.io/ping/abc",
		"label":             "HC",
		"heartbeat_enabled": true,
	})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/settings/notify-urls", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateNotifyUrlHeartbeat_Success(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockCfg := mock_config.NewMockInterface(mockCtrl)

	mockRepo.EXPECT().UpdateNotifyUrlHeartbeat(gomock.Any(), uint(1), false).Return(nil)

	router := setupNotifyUrlsRouter(t, mockRepo, mockCfg)

	body, _ := json.Marshal(map[string]bool{"enabled": false})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("PATCH", "/api/settings/notify-urls/1", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Equal(t, true, resp["success"])
}

func TestSaveNotifyUrl_RejectsScriptUrl(t *testing.T) {
	for _, u := range []string{"script:///usr/bin/env", "SCRIPT:///usr/bin/env", " script:///usr/bin/env"} {
		mockCtrl := gomock.NewController(t)
		mockRepo := mock_database.NewMockDeviceRepo(mockCtrl) // no SaveNotifyUrl expectation: must not be reached
		router := setupNotifyUrlsRouter(t, mockRepo, mock_config.NewMockInterface(mockCtrl))

		body, _ := json.Marshal(map[string]interface{}{"url": u, "label": "x"})
		w := httptest.NewRecorder()
		req, _ := http.NewRequest("POST", "/api/settings/notify-urls", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code, u)
		require.Contains(t, w.Body.String(), "scrutiny.yaml")
		mockCtrl.Finish()
	}
}

func TestTestNotifyUrl_RefusesStoredScriptUrl(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().GetNotifyUrls(gomock.Any()).Return([]models.NotifyUrl{{ID: 7, URL: "script:///usr/bin/env"}}, nil)
	router := setupNotifyUrlsRouter(t, mockRepo, mock_config.NewMockInterface(mockCtrl))

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/settings/notify-urls/7/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSaveNotifyUrl_RejectsOptionLikeAppriseTarget(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	router := setupNotifyUrlsRouter(t, mock_database.NewMockDeviceRepo(mockCtrl), mock_config.NewMockInterface(mockCtrl))

	body, _ := json.Marshal(map[string]interface{}{"url": "apprise+--plugin-path=/tmp/evil"})
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/settings/notify-urls", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestTestNotifyUrl_FailureResponseIsGeneric(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().GetNotifyUrls(gomock.Any()).Return([]models.NotifyUrl{{ID: 9, URL: "https://user:secret@127.0.0.1:1/hook"}}, nil)
	mockCfg := mock_config.NewMockInterface(mockCtrl)
	mockCfg.EXPECT().GetString(gomock.Any()).Return("").AnyTimes()
	mockCfg.EXPECT().GetBool(gomock.Any()).Return(false).AnyTimes()
	mockCfg.EXPECT().GetInt(gomock.Any()).Return(0).AnyTimes()
	mockCfg.EXPECT().GetStringSlice(gomock.Any()).Return(nil).AnyTimes()
	router := setupNotifyUrlsRouter(t, mockRepo, mockCfg)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/settings/notify-urls/9/test", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusInternalServerError, w.Code)
	require.NotContains(t, w.Body.String(), "secret")
	require.NotContains(t, w.Body.String(), "127.0.0.1")
}
