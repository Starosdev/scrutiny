package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/notify"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// CollectorErrorRequest is the JSON payload sent by the collector when smartctl
// returns an unrecoverable error during --scan, --info, or --xall.
type CollectorErrorRequest struct {
	// ErrorType is a short tag identifying which operation failed: "scan", "info", "xall", or "selftest".
	ErrorType string `json:"error_type" binding:"required"`
	// ErrorMessage is the human-readable description of the failure.
	ErrorMessage string `json:"error_message" binding:"required"`
	// DeviceName is an optional hint used when no WWN is available (e.g. during --info).
	// It is included in the notification subject so operators can identify the device.
	DeviceName string `json:"device_name"`
	// HostID is the collector's host.id. Only scan errors use it; older collectors do not send it.
	HostID string `json:"host_id"`
}

// sendNotificationViaGate dispatches n through the NOTIFICATION_GATE middleware if present,
// falling back to a direct send. Errors are logged but do not affect the HTTP response.
func sendNotificationViaGate(c *gin.Context, logger *logrus.Entry, n *notify.Notify, deviceRepo database.DeviceRepo, identity string, errorType string, errorMessage string) {
	if gateVal, exists := c.Get("NOTIFICATION_GATE"); exists {
		if gate, ok := gateVal.(*notify.NotificationGate); ok {
			settings, settingsErr := deviceRepo.LoadSettings(c)
			if settingsErr != nil {
				logger.Warnf("Failed to load settings for notification gate: %v", settingsErr)
			}
			if settings != nil {
				gate.TrySendCollectorError(identity, errorType, errorMessage, n, settings)
				return
			}
		}
	}
	if sendErr := n.Send(); sendErr != nil {
		logger.Warnf("Failed to send notification: %v", sendErr)
	}
}

// UploadCollectorError handles POST /api/device/:id/collector-error.
// The collector calls this endpoint when smartctl returns an error during
// device detection or SMART data collection. When the notify_on_collector_error
// setting is enabled the backend forwards the error through the notification pipeline.
func UploadCollectorError(c *gin.Context) {
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	appConfig := c.MustGet("CONFIG").(config.Interface)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)

	device, resolveErr := ResolveDevice(c, logger, deviceRepo)
	if resolveErr != nil {
		return
	}

	var req CollectorErrorRequest
	if err := c.BindJSON(&req); err != nil {
		logger.Errorln("Cannot parse collector error payload", err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false})
		return
	}

	notifyEnabled := appConfig.GetBool(fmt.Sprintf("%s.metrics.notify_on_collector_error", config.DB_USER_SETTINGS_SUBKEY))
	if !notifyEnabled {
		logger.Debugf("notify_on_collector_error is disabled; skipping notification for device %s", device.DeviceID)
		c.JSON(http.StatusOK, gin.H{"success": true})
		return
	}

	if device.Muted {
		logger.Debugf("Device %s is muted; skipping collector error notification", device.DeviceID)
		c.JSON(http.StatusOK, gin.H{"success": true})
		return
	}

	errorNotify := notify.NewCollectorError(logger, appConfig, &device, req.ErrorType, req.ErrorMessage)
	errorNotify.LoadDatabaseUrls(c, deviceRepo)
	sendNotificationViaGate(c, logger, &errorNotify, deviceRepo, "device:"+device.DeviceID, req.ErrorType, req.ErrorMessage)

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// UploadCollectorScanError handles POST /api/collector/scan-error.
// The collector calls this endpoint when smartctl --scan itself fails, and when --info
// cannot identify a device, so there is no registered device to attach the error to.
// The optional device_name and host_id in the payload say where the error happened.
func UploadCollectorScanError(c *gin.Context) {
	logger := c.MustGet("LOGGER").(*logrus.Entry)
	appConfig := c.MustGet("CONFIG").(config.Interface)
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)

	var req CollectorErrorRequest
	if err := c.BindJSON(&req); err != nil {
		logger.Errorln("Cannot parse collector scan error payload", err)
		c.JSON(http.StatusBadRequest, gin.H{"success": false})
		return
	}

	notifyEnabled := appConfig.GetBool(fmt.Sprintf("%s.metrics.notify_on_collector_error", config.DB_USER_SETTINGS_SUBKEY))
	if !notifyEnabled {
		logger.Debugf("notify_on_collector_error is disabled; skipping scan error notification")
		c.JSON(http.StatusOK, gin.H{"success": true})
		return
	}

	// There is no registered device, so the notification names the request's device and host.
	hostID := strings.TrimSpace(req.HostID)
	device := models.Device{DeviceName: req.DeviceName, HostId: hostID}
	errorNotify := notify.NewCollectorError(logger, appConfig, &device, req.ErrorType, req.ErrorMessage)
	errorNotify.LoadDatabaseUrls(c, deviceRepo)
	sendNotificationViaGate(c, logger, &errorNotify, deviceRepo, "scan:"+hostID+":"+req.DeviceName, req.ErrorType, req.ErrorMessage)

	c.JSON(http.StatusOK, gin.H{"success": true})
}
