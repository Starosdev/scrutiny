package handler

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/mqtt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// mqttPublisher returns the publisher, or nil when the MQTT integration is off.
func mqttPublisher(c *gin.Context) *mqtt.Publisher {
	pubVal, exists := c.Get("MQTT_PUBLISHER")
	if !exists {
		return nil
	}
	pub, ok := pubVal.(*mqtt.Publisher)
	if !ok {
		return nil
	}
	return pub
}

// removeMqttDevice removes a device from Home Assistant via MQTT discovery.
func removeMqttDevice(c *gin.Context, device *models.Device) {
	if pub := mqttPublisher(c); pub != nil {
		pub.RemoveDevice(device)
	}
}

// publishMqttDeviceDiscovery publishes MQTT discovery for a single device.
func publishMqttDeviceDiscovery(c *gin.Context, device *models.Device) {
	if pub := mqttPublisher(c); pub != nil {
		pub.PublishDiscovery(device)
	}
}

// publishMqttZFSPool publishes the stored pool to Home Assistant. It reads the pool back because the
// label and archived state are only in the database, not in an upload.
func publishMqttZFSPool(c *gin.Context, deviceRepo database.DeviceRepo, logger *logrus.Entry, guid string) {
	pub := mqttPublisher(c)
	if pub == nil || !pub.PoolsEnabled() {
		return
	}
	pool, err := deviceRepo.GetZFSPoolDetails(c, guid)
	if err != nil {
		logger.Warnf("MQTT: could not read ZFS pool %s: %v", guid, err)
		return
	}
	pub.PublishZFSPool(&pool)
}

// removeMqttZFSPool removes a pool from Home Assistant.
func removeMqttZFSPool(c *gin.Context, guid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.RemoveZFSPool(guid)
	}
}

// publishMqttBtrfsFilesystem publishes the stored filesystem to Home Assistant.
func publishMqttBtrfsFilesystem(c *gin.Context, deviceRepo database.DeviceRepo, logger *logrus.Entry, uuid string) {
	pub := mqttPublisher(c)
	if pub == nil || !pub.PoolsEnabled() {
		return
	}
	filesystem, err := deviceRepo.GetBtrfsFilesystemDetails(c, uuid)
	if err != nil {
		logger.Warnf("MQTT: could not read Btrfs filesystem %s: %v", uuid, err)
		return
	}
	pub.PublishBtrfsFilesystem(&filesystem)
}

// removeMqttBtrfsFilesystem removes a filesystem from Home Assistant.
func removeMqttBtrfsFilesystem(c *gin.Context, uuid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.RemoveBtrfsFilesystem(uuid)
	}
}
