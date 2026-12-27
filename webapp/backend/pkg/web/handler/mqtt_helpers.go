package handler

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/mqtt"
	"github.com/gin-gonic/gin"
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

// publishMqttZFSPool publishes the stored pool to Home Assistant.
func publishMqttZFSPool(c *gin.Context, deviceRepo database.DeviceRepo, guid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.PublishZFSPool(c, deviceRepo, guid)
	}
}

// removeMqttZFSPool removes a pool from Home Assistant.
func removeMqttZFSPool(c *gin.Context, guid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.RemoveZFSPool(guid)
	}
}

// publishMqttBtrfsFilesystem publishes the stored filesystem to Home Assistant.
func publishMqttBtrfsFilesystem(c *gin.Context, deviceRepo database.DeviceRepo, uuid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.PublishBtrfsFilesystem(c, deviceRepo, uuid)
	}
}

// removeMqttBtrfsFilesystem removes a filesystem from Home Assistant.
func removeMqttBtrfsFilesystem(c *gin.Context, uuid string) {
	if pub := mqttPublisher(c); pub != nil {
		pub.RemoveBtrfsFilesystem(uuid)
	}
}
