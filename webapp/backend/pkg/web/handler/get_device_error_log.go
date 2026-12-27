package handler

import (
	"net/http"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// GetDeviceErrorLog returns the ATA or NVMe error log a device last reported.
func GetDeviceErrorLog(c *gin.Context) {
	deviceRepo := c.MustGet("DEVICE_REPOSITORY").(database.DeviceRepo)
	logger := c.MustGet("LOGGER").(*logrus.Entry)

	device, err := ResolveDevice(c, logger, deviceRepo)
	if err != nil {
		return
	}

	errorLog, err := deviceRepo.GetDeviceErrorLog(c, device.DeviceID)
	if err != nil {
		logger.Errorln("An error occurred while retrieving the device error log", err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true, "data": gin.H{"error_log": errorLog}})
}
