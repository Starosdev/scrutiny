package handler_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	mock_database "github.com/analogj/scrutiny/webapp/backend/pkg/database/mock"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/web/handler"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestSaveSettingsTemperatureValidation(t *testing.T) {
	for _, tc := range []struct {
		name                        string
		enabled                     bool
		threshold, duration, status int
	}{
		{"zero threshold", true, 0, 30, http.StatusBadRequest},
		{"negative threshold", true, -1, 30, http.StatusBadRequest},
		{"high threshold", true, 151, 30, http.StatusBadRequest},
		{"negative duration", true, 55, -1, http.StatusBadRequest},
		{"overflow duration", true, 55, models.MaxTemperatureDurationMinutes + 1, http.StatusBadRequest},
		{"immediate", true, 55, 0, http.StatusOK},
		{"minimum", true, 1, 30, http.StatusOK},
		{"maximum", true, 150, models.MaxTemperatureDurationMinutes, http.StatusOK},
		{"disabled zero threshold", false, 0, 30, http.StatusBadRequest},
		{"disabled negative threshold", false, -1, 30, http.StatusBadRequest},
		{"disabled high threshold", false, 151, 30, http.StatusBadRequest},
		{"disabled negative duration", false, 55, -1, http.StatusBadRequest},
		{"disabled overflow duration", false, 55, models.MaxTemperatureDurationMinutes + 1, http.StatusBadRequest},
		{"disabled immediate", false, 55, 0, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
			if tc.status == http.StatusOK {
				repo.EXPECT().SaveSettings(gomock.Any(), gomock.Any()).Return(nil)
			}
			router := setupSettingsRouter(t, repo, false)
			body := fmt.Sprintf(`{"metrics":{"notify_on_temperature":%t,"temperature_threshold_celsius":%d,"temperature_duration_minutes":%d}}`, tc.enabled, tc.threshold, tc.duration)
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(response, request)
			require.Equal(t, tc.status, response.Code, response.Body.String())
		})
	}
}

func TestSaveSettingsFilesystemUsageThresholdValidation(t *testing.T) {
	for _, tc := range []struct {
		name      string
		threshold int
		status    int
	}{
		{"disabled", 0, http.StatusOK},
		{"minimum", 1, http.StatusOK},
		{"maximum", 100, http.StatusOK},
		{"negative", -1, http.StatusBadRequest},
		{"over 100", 101, http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
			if tc.status == http.StatusOK {
				repo.EXPECT().SaveSettings(gomock.Any(), gomock.Any()).Return(nil)
			}
			router := setupSettingsRouter(t, repo, false)
			body := fmt.Sprintf(`{"metrics":{"filesystem_usage_threshold_percent":%d}}`, tc.threshold)
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body))
			request.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(response, request)
			require.Equal(t, tc.status, response.Code, response.Body.String())
		})
	}
}

func TestSaveSettingsAutoArchiveValidation(t *testing.T) {
	for days, status := range map[int]int{0: http.StatusOK, 3650: http.StatusOK, -1: http.StatusBadRequest, 3651: http.StatusBadRequest} {
		t.Run(fmt.Sprint(days), func(t *testing.T) {
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
			if status == http.StatusOK {
				repo.EXPECT().SaveSettings(gomock.Any(), gomock.Any()).Return(nil)
			}
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(fmt.Sprintf(`{"metrics":{"auto_archive_stale_days":%d}}`, days)))
			request.Header.Set("Content-Type", "application/json")
			setupSettingsRouter(t, repo, false).ServeHTTP(response, request)
			require.Equal(t, status, response.Code, response.Body.String())
		})
	}
}

func TestSaveSettingsSelfTestMaxAgeValidation(t *testing.T) {
	for days, status := range map[int]int{0: http.StatusOK, 3650: http.StatusOK, -1: http.StatusBadRequest, 3651: http.StatusBadRequest} {
		t.Run(fmt.Sprint(days), func(t *testing.T) {
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
			if status == http.StatusOK {
				repo.EXPECT().SaveSettings(gomock.Any(), gomock.Any()).Return(nil)
			}
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(fmt.Sprintf(`{"metrics":{"self_test_max_age_days":%d}}`, days)))
			request.Header.Set("Content-Type", "application/json")
			setupSettingsRouter(t, repo, false).ServeHTTP(response, request)
			require.Equal(t, status, response.Code, response.Body.String())
		})
	}
}

func TestSettingsResponsesReportConfiguredAutoArchive(t *testing.T) {
	for configured, expected := range map[string]string{"": "0", "-5": "0", "30": "30"} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(configured+" "+method, func(t *testing.T) {
				t.Setenv("SCRUTINY_WEB_DEVICES_AUTO_ARCHIVE_STALE_DAYS", configured)
				repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
				repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
				if method == http.MethodPost {
					// The configured value must not replace the saved one.
					repo.EXPECT().SaveSettings(gomock.Any(), *defaultSettings()).Return(nil)
				}
				response := httptest.NewRecorder()
				request := httptest.NewRequest(method, "/api/settings", strings.NewReader(`{}`))
				request.Header.Set("Content-Type", "application/json")
				setupSettingsRouter(t, repo, false).ServeHTTP(response, request)

				require.Equal(t, http.StatusOK, response.Code)
				var body map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
				require.Equal(t, expected, string(body["auto_archive_stale_days_config"]))
			})
		}
	}
}

func TestSaveSettingsKeepsOmittedValues(t *testing.T) {
	saved := func() *models.Settings {
		settings := defaultSettings()
		settings.Theme = "dark"
		settings.Metrics.UptimeKumaEnabled = true
		settings.Metrics.TemperatureThresholdCelsius = 60
		settings.Metrics.TemperatureDurationMinutes = 45
		settings.Navigation.ShowZFSPools = true
		return settings
	}
	for _, tc := range []struct {
		name, body string
		change     func(*models.Settings)
	}{
		{"empty object", `{}`, func(*models.Settings) {}},
		{"one metric", `{"metrics":{"notify_on_temperature":true}}`, func(s *models.Settings) { s.Metrics.NotifyOnTemperature = true }},
		{"explicit false", `{"navigation":{"show_zfs_pools":false}}`, func(s *models.Settings) { s.Navigation.ShowZFSPools = false }},
		{"explicit zero", `{"metrics":{"temperature_duration_minutes":0}}`, func(s *models.Settings) { s.Metrics.TemperatureDurationMinutes = 0 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected := saved()
			tc.change(expected)
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(saved(), nil)
			repo.EXPECT().SaveSettings(gomock.Any(), *expected).Return(nil)
			response := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			setupSettingsRouter(t, repo, false).ServeHTTP(response, request)
			require.Equal(t, http.StatusOK, response.Code, response.Body.String())
		})
	}
}

func TestSaveSettingsStopsWhenSavedSettingsCannotBeLoaded(t *testing.T) {
	repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
	repo.EXPECT().LoadSettings(gomock.Any()).Return(nil, errors.New("database unavailable"))
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"theme":"dark"}`))
	request.Header.Set("Content-Type", "application/json")
	setupSettingsRouter(t, repo, false).ServeHTTP(response, request)
	require.Equal(t, http.StatusInternalServerError, response.Code)
}

// defaultSettings mirrors LoadSettings, which always applies the defaults.
func defaultSettings() *models.Settings {
	settings := &models.Settings{}
	settings.ApplyDefaults()
	return settings
}

// setupSettingsRouter creates a minimal Gin router wired to the settings handlers.
func setupSettingsRouter(t *testing.T, mockRepo *mock_database.MockDeviceRepo, zfsPoolModificationsAllowed bool) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	logger := logrus.WithField("test", t.Name())
	appConfig, err := config.Create()
	require.NoError(t, err)
	appConfig.Set(config.WebZFSAllowPoolModificationsKey, zfsPoolModificationsAllowed)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("LOGGER", logger)
		c.Set("DEVICE_REPOSITORY", mockRepo)
		c.Set("CONFIG", appConfig)
		c.Next()
	})
	r.GET("/api/settings", handler.GetSettings)
	r.POST("/api/settings", handler.SaveSettings)
	return r
}

func TestGetSettings_IncludesServerCapabilityFlags(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().LoadSettings(gomock.Any()).Return(&models.Settings{}, nil)

	router := setupSettingsRouter(t, mockRepo, false)

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/api/settings", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Equal(t, true, response["success"])
	require.NotNil(t, response["settings"])
	require.NotEmpty(t, response["server_version"])
	_, hasFlag := response["collector_trigger_enabled"]
	require.True(t, hasFlag, "GET response must carry collector_trigger_enabled")
	_, isBool := response["collector_trigger_enabled"].(bool)
	require.True(t, isBool, "collector_trigger_enabled must be a boolean")
	require.Equal(t, false, response["zfs_pool_modifications_allowed"])
}

// TestSaveSettings_PreservesServerCapabilityFlags is the regression guard for the
// "Run collectors" button vanishing after any settings save. The button is gated
// on collector_trigger_enabled; the save response must echo the same server
// capability flags as GET, otherwise the frontend overwrites them with undefined.
func TestSaveSettings_PreservesServerCapabilityFlags(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
	mockRepo.EXPECT().SaveSettings(gomock.Any(), gomock.Any()).Return(nil)

	router := setupSettingsRouter(t, mockRepo, false)

	body := strings.NewReader(`{"temperature_unit": "celsius"}`)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Equal(t, true, response["success"])
	require.NotNil(t, response["settings"])
	require.NotEmpty(t, response["server_version"], "save response must echo server_version")
	_, hasFlag := response["collector_trigger_enabled"]
	require.True(t, hasFlag, "save response must carry collector_trigger_enabled so the Run collectors button survives a save")
	_, isBool := response["collector_trigger_enabled"].(bool)
	require.True(t, isBool, "collector_trigger_enabled must be a boolean")
	require.Equal(t, false, response["zfs_pool_modifications_allowed"])
}

func TestSaveSettingsRejectsUnsupportedDashboardPageSize(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
	router := setupSettingsRouter(t, mockRepo, true)

	body := strings.NewReader(`{"dashboard_page_size": 10}`)
	response := httptest.NewRecorder()
	request, _ := http.NewRequest(http.MethodPost, "/api/settings", body)
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	require.Contains(t, response.Body.String(), "dashboard_page_size")
}

func TestSaveSettingsRejectsUnsupportedDashboardHostPageSize(t *testing.T) {
	mockCtrl := gomock.NewController(t)
	t.Cleanup(mockCtrl.Finish)
	mockRepo := mock_database.NewMockDeviceRepo(mockCtrl)
	mockRepo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
	router := setupSettingsRouter(t, mockRepo, true)

	body := strings.NewReader(`{"dashboard_host_page_size": 100}`)
	response := httptest.NewRecorder()
	request, _ := http.NewRequest(http.MethodPost, "/api/settings", body)
	request.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(response, request)

	require.Equal(t, http.StatusBadRequest, response.Code)
	require.Contains(t, response.Body.String(), "dashboard_host_page_size")
}

func TestSettingsResponsesReportUptimeKumaConfiguration(t *testing.T) {
	for _, tc := range []struct{ name, enabled, url, expected string }{
		{"not set", "", "", `{"enabled":null,"push_url_set":false}`},
		{"on with a URL", "true", "https://kuma.example.com/api/push/secret-token", `{"enabled":true,"push_url_set":true}`},
		{"off", "false", "", `{"enabled":false,"push_url_set":false}`},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(tc.name+" "+method, func(t *testing.T) {
				t.Setenv("SCRUTINY_WEB_UPTIME_KUMA_ENABLED", tc.enabled)
				t.Setenv("SCRUTINY_WEB_UPTIME_KUMA_PUSH_URL", tc.url)
				repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
				repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
				if method == http.MethodPost {
					// The configured values must not replace the saved ones.
					repo.EXPECT().SaveSettings(gomock.Any(), *defaultSettings()).Return(nil)
				}
				response := httptest.NewRecorder()
				request := httptest.NewRequest(method, "/api/settings", strings.NewReader(`{}`))
				request.Header.Set("Content-Type", "application/json")
				setupSettingsRouter(t, repo, false).ServeHTTP(response, request)

				require.Equal(t, http.StatusOK, response.Code)
				require.NotContains(t, response.Body.String(), "secret-token")
				var body map[string]json.RawMessage
				require.NoError(t, json.Unmarshal(response.Body.Bytes(), &body))
				require.JSONEq(t, tc.expected, string(body["uptime_kuma_config"]))
			})
		}
	}
}

func TestUptimeKumaPushErrorsDoNotExposeConfiguredURL(t *testing.T) {
	for _, tc := range []struct {
		name, url string
		status    int
	}{
		{"unreachable", "http://127.0.0.1:1/api/push/secret-token", http.StatusBadGateway},
		{"invalid", "http://127.0.0.1:port/api/push/secret-token", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SCRUTINY_WEB_UPTIME_KUMA_PUSH_URL", tc.url)
			repo := mock_database.NewMockDeviceRepo(gomock.NewController(t))
			repo.EXPECT().LoadSettings(gomock.Any()).Return(defaultSettings(), nil)
			router := setupSettingsRouter(t, repo, false)
			router.POST("/api/health/uptime-kuma-test", handler.TestUptimeKumaPush)
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/health/uptime-kuma-test", nil))

			require.Equal(t, tc.status, response.Code)
			require.NotContains(t, response.Body.String(), "secret-token")
		})
	}
}
