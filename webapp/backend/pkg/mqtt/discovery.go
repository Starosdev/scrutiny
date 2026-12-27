package mqtt

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
)

const entityIDFormat = "scrutiny_%s_%s"

// DiscoveryMessage represents an MQTT discovery message to publish.
type DiscoveryMessage struct {
	Topic   string
	Payload string // JSON string (empty string = remove from HA)
}

// deviceInfo builds the HA device grouping block shared by all entities for a drive.
func deviceInfo(device *models.Device) map[string]interface{} {
	name := device.Label
	if name == "" {
		switch {
		case device.ModelName != "" && device.DeviceName != "":
			name = fmt.Sprintf("%s (%s)", device.ModelName, device.DeviceName)
		case device.ModelName != "":
			name = device.ModelName
		case device.DeviceName != "":
			name = device.DeviceName
		default:
			name = fmt.Sprintf("Drive %s", device.DeviceID)
		}
	}

	info := map[string]interface{}{
		"identifiers":  []string{fmt.Sprintf("scrutiny_%s", safeID(device.DeviceID))},
		"name":         name,
		"manufacturer": device.Manufacturer,
		"model":        device.ModelName,
		"via_device":   "scrutiny",
	}
	if device.SerialNumber != "" {
		info["serial_number"] = device.SerialNumber
	}
	if device.Firmware != "" {
		info["sw_version"] = device.Firmware
	}
	return info
}

// safeID strips the 0x prefix and dashes from an identifier for use in MQTT topics.
func safeID(id string) string {
	s := strings.TrimPrefix(id, "0x")
	return strings.ReplaceAll(s, "-", "")
}

// stateTopic returns the MQTT topic for a device's state updates.
func stateTopic(deviceID string) string {
	return fmt.Sprintf("scrutiny/device/%s/state", safeID(deviceID))
}

// BuildDiscoveryMessages generates HA MQTT Discovery config messages for all entities of a device.
func BuildDiscoveryMessages(device *models.Device, topicPrefix string) []DiscoveryMessage {
	safe := safeID(device.DeviceID)
	devInfo := deviceInfo(device)
	st := stateTopic(device.DeviceID)

	messages := []DiscoveryMessage{
		buildSensorDiscovery(topicPrefix, safe, "temperature", devInfo, st, &sensorConfig{
			Name:          "Temperature",
			DeviceClass:   "temperature",
			UnitOfMeasure: "\u00b0C",
			StateClass:    "measurement",
			ValueTemplate: "{{ value_json.temperature }}",
			Icon:          "mdi:thermometer",
		}),
		buildSensorDiscovery(topicPrefix, safe, "status", devInfo, st, &sensorConfig{
			Name:          "Health Status",
			ValueTemplate: "{{ value_json.status }}",
			Icon:          "mdi:harddisk",
		}),
		buildSensorDiscovery(topicPrefix, safe, "power_on_hours", devInfo, st, &sensorConfig{
			Name:          "Power On Hours",
			DeviceClass:   "duration",
			UnitOfMeasure: "h",
			StateClass:    "total_increasing",
			ValueTemplate: "{{ value_json.power_on_hours }}",
			Icon:          "mdi:clock-outline",
		}),
		buildSensorDiscovery(topicPrefix, safe, "power_cycle_count", devInfo, st, &sensorConfig{
			Name:          "Power Cycle Count",
			StateClass:    "total_increasing",
			ValueTemplate: "{{ value_json.power_cycle_count }}",
			Icon:          "mdi:restart",
		}),
		buildBinarySensorDiscovery(topicPrefix, safe, "problem", "Drive Problem", devInfo, st),
	}

	if device.IsEmmc() {
		// eMMC reports no temperature, power-on hours or power cycles, only a status and problem state.
		return []DiscoveryMessage{messages[1], messages[4]}
	}
	return messages
}

// BuildRemoveMessages generates empty-payload messages to remove a device from HA discovery.
func BuildRemoveMessages(device *models.Device, topicPrefix string) []DiscoveryMessage {
	safe := safeID(device.DeviceID)
	messages := buildRemoveMessagesForSafeID(safe, topicPrefix)

	// Also remove legacy WWN-based topics if device has a WWN
	if device.WWN != "" {
		legacyMessages := BuildRemoveMessagesForWWN(device.WWN, topicPrefix)
		messages = append(messages, legacyMessages...)
	}

	return messages
}

// BuildRemoveMessagesForWWN generates empty-payload messages to clean up legacy WWN-based topics.
func BuildRemoveMessagesForWWN(wwn string, topicPrefix string) []DiscoveryMessage {
	safe := strings.TrimPrefix(wwn, "0x")
	return buildRemoveMessagesForSafeID(safe, topicPrefix)
}

func buildRemoveMessagesForSafeID(safe string, topicPrefix string) []DiscoveryMessage {
	topics := []string{
		fmt.Sprintf("%s/sensor/scrutiny/%s_temperature/config", topicPrefix, safe),
		fmt.Sprintf("%s/sensor/scrutiny/%s_status/config", topicPrefix, safe),
		fmt.Sprintf("%s/sensor/scrutiny/%s_power_on_hours/config", topicPrefix, safe),
		fmt.Sprintf("%s/sensor/scrutiny/%s_power_cycle_count/config", topicPrefix, safe),
		fmt.Sprintf("%s/binary_sensor/scrutiny/%s_problem/config", topicPrefix, safe),
	}

	messages := make([]DiscoveryMessage, len(topics))
	for i, topic := range topics {
		messages[i] = DiscoveryMessage{Topic: topic, Payload: ""}
	}
	return messages
}

type sensorConfig struct {
	Name           string
	DeviceClass    string
	UnitOfMeasure  string
	StateClass     string
	ValueTemplate  string
	Icon           string
	EntityCategory string
}

func buildSensorDiscovery(topicPrefix, safeDeviceID, entityID string, devInfo map[string]interface{}, st string, cfg *sensorConfig) DiscoveryMessage {
	id := fmt.Sprintf(entityIDFormat, safeDeviceID, entityID)

	payload := map[string]interface{}{
		"name":               cfg.Name,
		"unique_id":          id,
		"default_entity_id":  fmt.Sprintf("sensor.%s", id),
		"state_topic":        st,
		"value_template":     cfg.ValueTemplate,
		"availability_topic": availabilityTopic,
		"device":             devInfo,
	}

	if cfg.DeviceClass != "" {
		payload["device_class"] = cfg.DeviceClass
	}
	if cfg.UnitOfMeasure != "" {
		payload["unit_of_measurement"] = cfg.UnitOfMeasure
	}
	if cfg.StateClass != "" {
		payload["state_class"] = cfg.StateClass
	}
	if cfg.Icon != "" {
		payload["icon"] = cfg.Icon
	}
	if cfg.EntityCategory != "" {
		payload["entity_category"] = cfg.EntityCategory
	}

	topic := fmt.Sprintf("%s/sensor/scrutiny/%s_%s/config", topicPrefix, safeDeviceID, entityID)
	payloadJSON, _ := json.Marshal(payload)

	return DiscoveryMessage{
		Topic:   topic,
		Payload: string(payloadJSON),
	}
}

func buildBinarySensorDiscovery(topicPrefix, safeDeviceID, entityID, name string, devInfo map[string]interface{}, st string) DiscoveryMessage {
	id := fmt.Sprintf(entityIDFormat, safeDeviceID, entityID)

	payload := map[string]interface{}{
		"name":               name,
		"unique_id":          id,
		"default_entity_id":  fmt.Sprintf("binary_sensor.%s", id),
		"state_topic":        st,
		"value_template":     "{{ value_json.problem }}",
		"payload_on":         "ON",
		"payload_off":        "OFF",
		"device_class":       "problem",
		"availability_topic": availabilityTopic,
		"device":             devInfo,
		"icon":               "mdi:alert-circle",
	}

	topic := fmt.Sprintf("%s/binary_sensor/scrutiny/%s_%s/config", topicPrefix, safeDeviceID, entityID)
	payloadJSON, _ := json.Marshal(payload)

	return DiscoveryMessage{
		Topic:   topic,
		Payload: string(payloadJSON),
	}
}
