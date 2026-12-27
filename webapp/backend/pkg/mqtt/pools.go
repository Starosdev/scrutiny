package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg/database"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
)

// poolDevice is a ZFS pool or Btrfs filesystem as one Home Assistant device.
type poolDevice struct {
	id    string // topic-safe and unique across drives, pools and filesystems
	name  string
	model string
	state PoolStatePayload
}

// PoolStatePayload is the JSON state published for a ZFS pool or Btrfs filesystem.
type PoolStatePayload struct {
	// LastScrub is null until a scrub ends, which Home Assistant shows as unknown.
	LastScrub *string `json:"last_scrub"`
	// MissingDevices is set for Btrfs only.
	MissingDevices *int64  `json:"missing_devices,omitempty"`
	Status         string  `json:"status"`
	Problem        string  `json:"problem"`
	UsedPercent    float64 `json:"used_percent"`
	FreeBytes      int64   `json:"free_bytes"`
	SizeBytes      int64   `json:"size_bytes"`
	Errors         int64   `json:"errors"`
	ScrubErrors    int64   `json:"scrub_errors"`
}

func zfsPoolDevice(pool *models.ZFSPool) *poolDevice {
	// Usable figures exclude parity; collectors that predate them send only raw capacity.
	used, free, size := pool.UsableUsed, pool.UsableFree, pool.UsableUsed+pool.UsableFree
	if size <= 0 {
		used, free, size = pool.Allocated, pool.Free, pool.Size
	}
	poolErrors := pool.TotalReadErrors + pool.TotalWriteErrors + pool.TotalChecksumErrors

	return &poolDevice{
		id:    "zfs_" + safeID(pool.GUID),
		name:  poolName(pool.HostID, pool.Label, pool.Name, pool.GUID),
		model: "ZFS pool",
		state: PoolStatePayload{
			Status:      string(pool.Status),
			Problem:     onOff(!pool.IsHealthy() || poolErrors > 0 || pool.ScrubErrorsCount > 0),
			UsedPercent: usedPercent(used, size),
			FreeBytes:   free,
			SizeBytes:   size,
			Errors:      poolErrors,
			ScrubErrors: pool.ScrubErrorsCount,
			LastScrub:   scrubTime(pool.ScrubEndTime),
		},
	}
}

func btrfsFilesystemDevice(filesystem *models.BtrfsFilesystem) *poolDevice {
	// statfs figures match df; collectors that predate them send only raw capacity.
	used, free, size := filesystem.StatfsUsed, filesystem.StatfsAvailable, filesystem.StatfsUsed+filesystem.StatfsAvailable
	if size <= 0 {
		used, free, size = filesystem.Used, filesystem.FreeEstimated, filesystem.DeviceSize
	}
	var deviceErrors int64
	for i := range filesystem.Devices {
		device := &filesystem.Devices[i]
		deviceErrors += device.ReadIOErrors + device.WriteIOErrors + device.FlushIOErrors + device.CorruptionErrors + device.GenerationErrors
	}
	scrubErrors := filesystem.ScrubReadErrors + filesystem.ScrubCsumErrors + filesystem.ScrubVerifyErrors + filesystem.ScrubSuperErrors
	missing := filesystem.DeviceMissing

	return &poolDevice{
		id:    "btrfs_" + safeID(filesystem.UUID),
		name:  poolName(filesystem.HostID, filesystem.Label, filesystem.MountPoint, filesystem.UUID),
		model: "Btrfs filesystem",
		state: PoolStatePayload{
			Status:         string(filesystem.Status),
			Problem:        onOff(!filesystem.IsHealthy() || missing > 0 || deviceErrors > 0 || scrubErrors > 0),
			UsedPercent:    usedPercent(used, size),
			FreeBytes:      free,
			SizeBytes:      size,
			Errors:         deviceErrors,
			ScrubErrors:    scrubErrors,
			LastScrub:      scrubTime(filesystem.ScrubFinishedAt),
			MissingDevices: &missing,
		},
	}
}

// poolName is the host followed by the first non-empty name, so equal pool names on two hosts stay apart.
func poolName(hostID string, names ...string) string {
	for _, name := range names {
		if name != "" {
			return strings.TrimSpace(hostID + " " + name)
		}
	}
	return hostID
}

func usedPercent(used, size int64) float64 {
	if size <= 0 {
		return 0
	}
	return math.Round(float64(used)/float64(size)*1000) / 10
}

func onOff(on bool) string {
	if on {
		return "ON"
	}
	return "OFF"
}

func scrubTime(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	formatted := t.Format(time.RFC3339)
	return &formatted
}

func (d *poolDevice) stateTopic() string {
	return fmt.Sprintf("scrutiny/pool/%s/state", d.id)
}

// discoveryMessages generates the HA MQTT Discovery config messages for all entities of the pool.
func (d *poolDevice) discoveryMessages(topicPrefix string) []DiscoveryMessage {
	devInfo := map[string]interface{}{
		"identifiers": []string{"scrutiny_" + d.id},
		"name":        d.name,
		"model":       d.model,
		"via_device":  "scrutiny",
	}
	st := d.stateTopic()
	sensor := func(entityID string, cfg *sensorConfig) DiscoveryMessage {
		return buildSensorDiscovery(topicPrefix, d.id, entityID, devInfo, st, cfg)
	}

	messages := []DiscoveryMessage{
		sensor("status", &sensorConfig{
			Name:          "Status",
			ValueTemplate: "{{ value_json.status }}",
			Icon:          "mdi:database",
		}),
		sensor("used_percent", &sensorConfig{
			Name:          "Used",
			UnitOfMeasure: "%",
			StateClass:    "measurement",
			ValueTemplate: "{{ value_json.used_percent }}",
			Icon:          "mdi:chart-donut",
		}),
		sensor("free", &sensorConfig{
			Name:          "Free Space",
			DeviceClass:   "data_size",
			UnitOfMeasure: "GB",
			StateClass:    "measurement",
			ValueTemplate: "{{ (value_json.free_bytes / 1000000000) | round(1) }}",
		}),
		sensor("size", &sensorConfig{
			Name:          "Total Size",
			DeviceClass:   "data_size",
			UnitOfMeasure: "GB",
			StateClass:    "measurement",
			ValueTemplate: "{{ (value_json.size_bytes / 1000000000) | round(1) }}",
		}),
		sensor("errors", &sensorConfig{
			Name:          "Errors",
			StateClass:    "measurement",
			ValueTemplate: "{{ value_json.errors }}",
			Icon:          "mdi:alert-circle-outline",
		}),
		sensor("scrub_errors", &sensorConfig{
			Name:          "Scrub Errors",
			StateClass:    "measurement",
			ValueTemplate: "{{ value_json.scrub_errors }}",
			Icon:          "mdi:alert-circle-outline",
		}),
		sensor("last_scrub", &sensorConfig{
			Name:          "Last Scrub",
			DeviceClass:   "timestamp",
			ValueTemplate: "{{ value_json.last_scrub }}",
		}),
		buildBinarySensorDiscovery(topicPrefix, d.id, "problem", "Problem", devInfo, st),
	}
	if d.state.MissingDevices != nil {
		messages = append(messages, sensor("missing_devices", &sensorConfig{
			Name:          "Missing Devices",
			StateClass:    "measurement",
			ValueTemplate: "{{ value_json.missing_devices }}",
			Icon:          "mdi:harddisk-remove",
		}))
	}
	return messages
}

// PoolsEnabled reports whether ZFS pools and Btrfs filesystems are published to Home Assistant.
func (p *Publisher) PoolsEnabled() bool {
	return p.pools
}

// PublishZFSPool publishes discovery and state for a pool, or removes it from HA when it is archived or pools are turned off.
func (p *Publisher) PublishZFSPool(pool *models.ZFSPool) {
	p.syncPool(zfsPoolDevice(pool), pool.Archived)
}

// PublishBtrfsFilesystem publishes discovery and state for a filesystem, or removes it from HA when it is archived or pools are turned off.
func (p *Publisher) PublishBtrfsFilesystem(filesystem *models.BtrfsFilesystem) {
	p.syncPool(btrfsFilesystemDevice(filesystem), filesystem.Archived)
}

// RemoveZFSPool removes a pool from HA by publishing empty retained messages.
func (p *Publisher) RemoveZFSPool(guid string) {
	p.removePool(zfsPoolDevice(&models.ZFSPool{GUID: guid}))
}

// RemoveBtrfsFilesystem removes a filesystem from HA by publishing empty retained messages.
func (p *Publisher) RemoveBtrfsFilesystem(uuid string) {
	p.removePool(btrfsFilesystemDevice(&models.BtrfsFilesystem{UUID: uuid}))
}

func (p *Publisher) syncPool(device *poolDevice, archived bool) {
	if archived || !p.pools {
		p.removePool(device)
		return
	}

	state, err := json.Marshal(device.state)
	if err != nil {
		p.logger.Warnf("MQTT: failed to marshal state for %s: %v", device.id, err)
		return
	}
	for _, msg := range device.discoveryMessages(p.topicPrefix) {
		if !p.publishPoolMessage(device, msg.Topic, msg.Payload, true) {
			return
		}
	}
	p.publishPoolMessage(device, device.stateTopic(), string(state), p.retain)
}

func (p *Publisher) removePool(device *poolDevice) {
	for _, msg := range device.discoveryMessages(p.topicPrefix) {
		if !p.publishPoolMessage(device, msg.Topic, "", true) {
			return
		}
	}
	p.publishPoolMessage(device, device.stateTopic(), "", true)
}

// publishPoolMessage returns false on failure so callers stop there: an upload must not wait for a timeout per message.
func (p *Publisher) publishPoolMessage(device *poolDevice, topic, payload string, retain bool) bool {
	if !p.client.IsConnected() {
		return false
	}
	if err := p.client.Publish(topic, payload, retain); err != nil {
		p.logger.Warnf("MQTT: failed to publish %s: %v", device.id, err)
		return false
	}
	return true
}

// syncPools publishes every active pool and filesystem and removes the archived ones.
func (p *Publisher) syncPools(ctx context.Context, deviceRepo database.DeviceRepo) error {
	pools, err := deviceRepo.GetAllZFSPoolsSummary(ctx)
	if err != nil {
		return fmt.Errorf("MQTT: failed to load ZFS pools: %w", err)
	}
	for _, pool := range pools {
		p.PublishZFSPool(pool)
	}

	filesystems, err := deviceRepo.GetAllBtrfsFilesystems(ctx)
	if err != nil {
		return fmt.Errorf("MQTT: failed to load Btrfs filesystems: %w", err)
	}
	for i := range filesystems {
		p.PublishBtrfsFilesystem(&filesystems[i])
	}
	return nil
}
