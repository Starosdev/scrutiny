package handler

import (
	"fmt"
	"net/http"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/version"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func SaveSettings(c *gin.Context) {
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)

	// Decode over the saved settings so values missing from the request are kept.
	settings, err := deviceRepo.LoadSettings(c)
	if err != nil {
		logger.Errorln("An error occurred while retrieving settings", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}
	err = c.BindJSON(settings)
	if err != nil {
		logger.Errorln("Cannot parse updated settings", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}
	if !validTemperatureNotifySettings(settings) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("temperature_threshold_celsius must be %d..%d and temperature_duration_minutes must be 0..%d", models.MinTemperatureThresholdCelsius, models.MaxTemperatureThresholdCelsius, models.MaxTemperatureDurationMinutes)})
		return
	}
	if settings.Metrics.FilesystemUsageThresholdPercent < 0 || settings.Metrics.FilesystemUsageThresholdPercent > models.MaxFilesystemUsageThresholdPercent {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("filesystem_usage_threshold_percent must be 0..%d", models.MaxFilesystemUsageThresholdPercent)})
		return
	}
	if settings.Metrics.AutoArchiveStaleDays < 0 || settings.Metrics.AutoArchiveStaleDays > models.MaxAutoArchiveStaleDays {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("auto_archive_stale_days must be 0..%d", models.MaxAutoArchiveStaleDays)})
		return
	}
	if settings.Metrics.SelfTestMaxAgeDays < 0 || settings.Metrics.SelfTestMaxAgeDays > models.MaxSelfTestAgeDays {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": fmt.Sprintf("self_test_max_age_days must be 0..%d", models.MaxSelfTestAgeDays)})
		return
	}
	settings.ApplyDefaults()
	if !validSummaryPageSize(settings.DashboardPageSize) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "dashboard_page_size must be one of 25, 50, 100, or 250"})
		return
	}
	if !validSummaryHostPageSize(settings.DashboardHostPageSize) {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "dashboard_host_page_size must be one of 5, 10, 25, or 50"})
		return
	}

	err = deviceRepo.SaveSettings(c, *settings)
	if err != nil {
		logger.Errorln("An error occurred while saving settings", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":                        true,
		"settings":                       settings,
		"server_version":                 version.VERSION,
		"collector_trigger_enabled":      collectorTriggerEnabled(),
		"zfs_pool_modifications_allowed": zfsPoolModificationsAllowed(c),
		"uptime_kuma_config":             uptimeKumaConfig(c),
		"auto_archive_stale_days_config": autoArchiveStaleDaysConfig(c),
	})
}

func validTemperatureNotifySettings(settings *models.Settings) bool {
	return settings.Metrics.TemperatureThresholdCelsius >= models.MinTemperatureThresholdCelsius &&
		settings.Metrics.TemperatureThresholdCelsius <= models.MaxTemperatureThresholdCelsius &&
		settings.Metrics.TemperatureDurationMinutes >= 0 &&
		settings.Metrics.TemperatureDurationMinutes <= models.MaxTemperatureDurationMinutes
}
