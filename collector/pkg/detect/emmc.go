package detect

import (
	"path/filepath"

	"github.com/analogj/scrutiny/collector/pkg/emmc"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/common"
	"github.com/analogj/scrutiny/webapp/backend/pkg/version"
)

// EmmcDevices lists the eMMC chips to collect, following the same allow list, exclude list
// and 'devices' settings as the drives smartctl finds. It is separate from Start because the
// performance collector also uses Start, and its benchmark writes would wear the chip.
func (d *Detect) EmmcDevices() []models.Device {
	devices := []models.Device{}
	cards := d.EmmcHost.Cards()
	if len(cards) == 0 {
		return devices
	}
	ex := d.newExcluder()
	for i := range cards {
		card := &cards[i]
		full := DeviceFullPath(card.Name)
		// As with smartctl drives, a 'devices' entry wins over the allow list.
		include, label := d.Config.IsAllowlistedDevice(full), ""
		for _, override := range d.Config.GetDeviceOverrides() {
			if sameDeviceFile(override.Device, full) {
				include, label = !override.Ignore, override.Label
			}
		}
		if !include {
			continue
		}
		device := models.Device{
			HostId:           d.Config.GetHostID(),
			CollectorVersion: version.VERSION,
			DeviceName:       card.Name,
			DeviceType:       emmc.DeviceType,
			DeviceProtocol:   pkg.DeviceProtocolEmmc,
			ModelName:        card.Model,
			SerialNumber:     card.Serial,
			// Serial numbers are only 32 bits, so the full identity register keeps chips apart.
			WWN:          card.CID,
			Firmware:     card.Firmware,
			Capacity:     card.Capacity,
			SmartSupport: common.SmartSupport{Available: true},
			Label:        label,
		}
		if reason := ex.reason(&device); reason != "" {
			d.Logger.Infof("Skipping %s: %s", device.DeviceName, reason)
			continue
		}
		devices = append(devices, device)
	}
	return devices
}

// isEmmc reports whether a configured device path is an eMMC chip that EmmcDevices handles.
func (d *Detect) isEmmc(deviceFile string) bool {
	_, ok := d.EmmcHost.Card(filepath.Base(resolveDeviceFile(deviceFile)))
	return ok
}
