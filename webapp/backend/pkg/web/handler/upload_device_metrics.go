package handler

import (
	"fmt"
	"net/http"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/metrics"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/analogj/scrutiny/webapp/backend/pkg/mqtt"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/analogj/scrutiny/webapp/backend/pkg/smartctl"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func UploadDeviceMetrics(c *gin.Context) {
	//db := c.MustGet("DB").(*gorm.DB)
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	appConfig := c.MustGet("CONFIG").(config.Interface)
	//influxWriteDb := c.MustGet("INFLUXDB_WRITE").(*api.WriteAPIBlocking)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)

	//appConfig := c.MustGet("CONFIG").(config.Interface)

	device, resolveErr := ResolveDevice(c, logger, deviceRepo)
	if resolveErr != nil {
		return
	}

	collectorSmartData, ok := bindAndValidateSmartInfo(c, logger, device.WWN)
	if !ok {
		return
	}

	// update the device information if necessary (SQLite - uses deviceID)
	updatedDevice, err := deviceRepo.UpdateDevice(c, device.DeviceID, &collectorSmartData)
	if err != nil {
		logger.Errorln("An error occurred while updating device data from smartctl metrics:", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	// insert smart info (InfluxDB, tagged with device_id and device_wwn)
	smartData, err := deviceRepo.SaveSmartAttributes(c, device.DeviceID, &collectorSmartData)
	if err != nil {
		logger.Errorln("An error occurred while saving smartctl metrics", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	if device.AutoArchived {
		unarchiveReportingDevice(c, logger, deviceRepo, &updatedDevice)
	}

	// Update device's forced failure flag based on override processing (SQLite - uses deviceID)
	if ffErr := deviceRepo.UpdateDeviceHasForcedFailure(c, device.DeviceID, smartData.HasForcedFailure); ffErr != nil {
		logger.Warnf("Failed to update has_forced_failure for device %s: %v", device.DeviceID, ffErr)
	}

	updatedDevice, ok = reconcileDeviceStatus(c, logger, deviceRepo, device.DeviceID, &updatedDevice, smartData.Status)
	if !ok {
		return
	}

	// save smart temperature data (InfluxDB - uses WWN)
	err = deviceRepo.SaveSmartTemperature(
		c,
		device.WWN,
		updatedDevice.DeviceID,
		&collectorSmartData,
		appConfig.GetBool(fmt.Sprintf("%s.collector.retrieve_sct_temperature_history", config.DB_USER_SETTINGS_SUBKEY)),
		appConfig.GetBool(fmt.Sprintf("%s.collector.store_temperature_history", config.DB_USER_SETTINGS_SUBKEY)),
	)
	if err != nil {
		logger.Errorln("An error occurred while saving smartctl temp data", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	clearCollectorErrorState(c, updatedDevice.DeviceID)
	settings := loadNotificationSettings(c, logger, deviceRepo)

	// check for error
	shouldNotify, attributes := notify.ShouldNotify(
		logger,
		&updatedDevice,
		&smartData,
		pkg.MetricsNotifyLevel(appConfig.GetInt(fmt.Sprintf("%s.metrics.notify_level", config.DB_USER_SETTINGS_SUBKEY))),
		pkg.MetricsStatusThreshold(appConfig.GetInt(fmt.Sprintf("%s.metrics.status_threshold", config.DB_USER_SETTINGS_SUBKEY))),
		pkg.MetricsStatusFilterAttributes(appConfig.GetInt(fmt.Sprintf("%s.metrics.status_filter_attributes", config.DB_USER_SETTINGS_SUBKEY))),
		appConfig.GetBool(fmt.Sprintf("%s.metrics.repeat_notifications", config.DB_USER_SETTINGS_SUBKEY)),
		device.DeviceID,
		c,
		deviceRepo,
		appConfig,
		device.DeviceStatus, // stored status from ResolveDevice, before reconcileDeviceStatus
	)
	if shouldNotify {
		sendDeviceNotification(c, logger, appConfig, deviceRepo, device.DeviceID, &updatedDevice, attributes, settings)
	}

	updateReplacementRisk(c, logger, appConfig, deviceRepo, &updatedDevice, smartData.Attributes, settings)
	if settings != nil {
		maybeNotifyTemperature(c, logger, appConfig, deviceRepo, &updatedDevice, &smartData, settings, time.Now())
	}

	refreshPrometheusMetrics(c, logger, deviceRepo, device.DeviceID, &updatedDevice, &smartData)

	publishMQTTDeviceState(c, device.DeviceID, &updatedDevice, &smartData)

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// unarchiveReportingDevice restores a device the missed-ping monitor archived, now that it reports
// again. A device archived by a person is not auto-archived and stays archived.
func unarchiveReportingDevice(c *gin.Context, logger *logrus.Entry, deviceRepo database.DeviceRepo, device *models.Device) {
	if err := deviceRepo.UpdateDeviceArchived(c, device.DeviceID, false); err != nil {
		logger.Warnf("Failed to unarchive device %s, which reports again: %v", device.DeviceID, err)
		return
	}
	device.Archived = false
	device.AutoArchived = false
	logger.Infof("Unarchived device %s (%s): it was archived automatically and reports again", device.DeviceID, device.DeviceName)
	publishMqttDeviceDiscovery(c, device)
}

func clearCollectorErrorState(c *gin.Context, deviceID string) {
	if gateVal, exists := c.Get("NOTIFICATION_GATE"); exists {
		if gate, ok := gateVal.(*notify.NotificationGate); ok && gate != nil {
			gate.ClearCollectorErrorState("device:" + deviceID)
		}
	}
}

func bindAndValidateSmartInfo(c *gin.Context, logger *logrus.Entry, deviceWWN string) (collector.SmartInfo, bool) {
	var collectorSmartData collector.SmartInfo
	if err := c.BindJSON(&collectorSmartData); err != nil {
		logger.Errorln("Cannot parse SMART data", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return collector.SmartInfo{}, false
	}
	if !validateSmartExitStatus(c, logger, deviceWWN, collectorSmartData.Smartctl.ExitStatus) {
		return collector.SmartInfo{}, false
	}
	return collectorSmartData, true
}

func validateSmartExitStatus(c *gin.Context, logger *logrus.Entry, deviceWWN string, exitStatus int) bool {
	if smartctl.IsFatal(exitStatus) {
		logger.Warnf("Rejecting SMART data for device %s: smartctl exit_status %d has fatal bits set (mask 0x%02x)", deviceWWN, exitStatus, smartctl.FatalMask)
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"success": false,
			"error":   fmt.Sprintf("smartctl exit_status %d indicates unreliable data (bits 0-1 set)", exitStatus),
		})
		return false
	}
	if exitStatus != 0 {
		logger.Warnf("Device %s: smartctl exit_status %d has informational bits set; persisting data", deviceWWN, exitStatus)
	}
	return true
}

func reconcileDeviceStatus(c *gin.Context, logger *logrus.Entry, deviceRepo database.DeviceRepo, deviceID string, updatedDevice *models.Device, smartStatus pkg.DeviceStatus) (models.Device, bool) {
	var (
		device models.Device
		err    error
	)
	if smartStatus != pkg.DeviceStatusPassed {
		device, err = deviceRepo.UpdateDeviceStatus(c, deviceID, smartStatus)
		if err != nil {
			logger.Errorln("An error occurred while updating device status", err)
			c.JSON(http.StatusInternalServerError, gin.H{"success": false})
			return models.Device{}, false
		}
		return device, true
	}
	if updatedDevice.DeviceStatus == pkg.DeviceStatusPassed {
		return *updatedDevice, true
	}
	device, err = deviceRepo.ResetDeviceStatus(c, deviceID)
	if err != nil {
		logger.Errorln("An error occurred while resetting device status", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return models.Device{}, false
	}
	logger.Infof("Device %s status reset to passed - all SMART attributes now within thresholds", deviceID)
	return device, true
}

func sendDeviceNotification(c *gin.Context, logger *logrus.Entry, appConfig config.Interface, deviceRepo database.DeviceRepo, deviceID string, updatedDevice *models.Device, attributes []notify.NotificationAttribute, settings *models.Settings) {
	liveNotify := notify.New(logger, appConfig, *updatedDevice, false)
	liveNotify.Payload.SetAttributes(attributes)
	liveNotify.LoadDatabaseUrls(c, deviceRepo)
	if gateVal, exists := c.Get("NOTIFICATION_GATE"); exists {
		if gate, ok := gateVal.(*notify.NotificationGate); ok && gate != nil && settings != nil {
			gate.TrySend(&liveNotify, settings, false)
			return
		}
	}
	if sendErr := liveNotify.Send(); sendErr != nil {
		logger.Warnf("Failed to send notification for device %s: %v", deviceID, sendErr)
	}
}

func loadNotificationSettings(c *gin.Context, logger *logrus.Entry, deviceRepo database.DeviceRepo) *models.Settings {
	settings, err := deviceRepo.LoadSettings(c)
	if err != nil {
		logger.Warnf("Could not load notification settings: %v", err)
		return nil
	}
	return settings
}

func refreshPrometheusMetrics(c *gin.Context, logger *logrus.Entry, deviceRepo database.DeviceRepo, deviceID string, updatedDevice *models.Device, smartData *measurements.Smart) {
	if collectorVal, exists := c.Get("METRICS_COLLECTOR"); exists {
		if collector, ok := collectorVal.(*metrics.Collector); ok && collector != nil {
			selfTestHealth := models.DeviceSelfTestHealth{Status: models.DeviceSelfTestStatusUnknown}
			if updatedDevice.IsAta() {
				latestSelfTest, err := deviceRepo.GetLatestDeviceSelfTest(c, deviceID)
				if err != nil {
					logger.Warnf("Failed to load latest self-test for Prometheus metrics for device %s: %v", deviceID, err)
				} else if latestSelfTest != nil {
					selfTestHealth = models.SummarizeDeviceSelfTests([]models.DeviceSelfTest{*latestSelfTest})
				}
			}
			collector.UpdateDeviceMetrics(updatedDevice, smartData, selfTestHealth)
			if err := collector.RefreshWorkloadMetrics(deviceRepo, c); err != nil {
				logger.Warnf("Failed to refresh Prometheus workload metrics for device %s: %v", deviceID, err)
			}
		}
	}
}

func publishMQTTDeviceState(c *gin.Context, deviceID string, updatedDevice *models.Device, smartData *measurements.Smart) {
	if pubVal, exists := c.Get("MQTT_PUBLISHER"); exists {
		if pub, ok := pubVal.(*mqtt.Publisher); ok && pub != nil {
			pub.PublishDeviceState(deviceID, updatedDevice, smartData)
		}
	}
}
