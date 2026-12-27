package collector

import (
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/detect"
	"github.com/analogj/scrutiny/collector/pkg/emmc"
	"github.com/analogj/scrutiny/webapp/backend/pkg"
)

// collectEmmc reads the health of one eMMC chip and publishes it in the layout smartctl uses.
func (mc *MetricsCollector) collectEmmc(deviceID string, deviceName string) {
	mc.logger.Infof("Collecting eMMC health for %s", deviceName)

	fullDeviceName := detect.DeviceFullPath(deviceName)
	card, ok := mc.emmcHost.Card(filepath.Base(deviceName))
	if !ok {
		mc.ReportDeviceError(deviceID, "xall", fullDeviceName+" is no longer an eMMC chip that reports health")
		return
	}
	health, err := mc.readEmmcHealth(fullDeviceName)
	if err != nil {
		mc.logger.Errorf("Could not read eMMC health for %s: %v", deviceName, err)
		mc.ReportDeviceError(deviceID, "xall", err.Error())
		return
	}

	payload, err := json.Marshal(map[string]any{
		"device":           map[string]any{"name": fullDeviceName, "type": emmc.DeviceType, "protocol": pkg.DeviceProtocolEmmc},
		"model_name":       card.Model,
		"serial_number":    card.Serial,
		"firmware_version": card.Firmware,
		"user_capacity":    map[string]any{"bytes": card.Capacity},
		"local_time":       map[string]any{"time_t": time.Now().Unix()},
		"smart_support":    map[string]any{"available": true},
		// eMMC has no overall verdict. The server derives one from the readings.
		"smart_status": map[string]any{"passed": true},
		"emmc_health":  health,
	})
	if err != nil {
		mc.logger.Errorf("Could not encode eMMC health for %s: %v", deviceName, err)
		return
	}
	if err := mc.Publish(deviceID, payload); err != nil {
		mc.logger.Errorf("Failed to publish eMMC health for %s: %v", deviceName, err)
	}
}
