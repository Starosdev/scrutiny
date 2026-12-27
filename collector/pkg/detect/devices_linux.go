package detect

import (
	"fmt"
	"github.com/analogj/scrutiny/collector/pkg/common/shell"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/jaypipes/ghw"
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"strings"
)

func DevicePrefix() string {
	return "/dev/"
}

func (d *Detect) Start() ([]models.Device, error) {
	d.Shell = shell.Create()
	// call the base/common functionality to get a list of devices
	detectedDevices, err := d.SmartctlScan()
	if err != nil {
		return nil, err
	}

	//inflate device info for detected devices.
	detectedDevices = d.inflateDevices(detectedDevices, func(device *models.Device) {
		_ = populateUdevInfo(device) // ignore errors.
	})

	return FilterRedundantDevices(detectedDevices), nil
}

// kernelBlockName returns the name sysfs uses for a device node. A container sees the sysfs of the
// host, but its nodes can have other names (--device /dev/nvme1n1:/dev/nvme0n1), so looking a node
// up by its own name can find a different drive.
func kernelBlockName(deviceName string) string {
	var stat unix.Stat_t
	if err := unix.Stat(DeviceFullPath(deviceName), &stat); err != nil || stat.Mode&unix.S_IFMT != unix.S_IFBLK {
		return deviceName
	}
	return sysfsBlockName("/sys", deviceName, unix.Major(uint64(stat.Rdev)), unix.Minor(uint64(stat.Rdev))) //nolint:unconvert // Rdev is 32 bits wide on some platforms
}

func sysfsBlockName(sysRoot, deviceName string, major, minor uint32) string {
	// A name the host does not have, such as disk/by-id/..., cannot find a wrong drive. Its WWN
	// already falls back to the serial number, and finding the real one now would register the
	// drive a second time.
	if _, err := os.Stat(filepath.Join(sysRoot, "class", "block", deviceName)); err != nil {
		return deviceName
	}
	target, err := os.Readlink(filepath.Join(sysRoot, "dev", "block", fmt.Sprintf("%d:%d", major, minor)))
	if err != nil {
		return deviceName
	}
	return filepath.Base(target)
}

// WWN values NVMe and SCSI
func (d *Detect) wwnFallback(detectedDevice *models.Device) {
	block, err := ghw.Block()
	if err == nil {
		kernelName := kernelBlockName(detectedDevice.DeviceName)
		for _, disk := range block.Disks {
			if disk.Name == kernelName && !strings.EqualFold(disk.WWN, "unknown") {
				d.Logger.Debugf("Found matching block device. WWN: %s", disk.WWN)
				detectedDevice.WWN = disk.WWN
				break
			}
		}
	}

	//no WWN found, or could not open Block devices. Either way, fallback to serial number
	if len(detectedDevice.WWN) == 0 {
		d.Logger.Debugf("WWN is empty, falling back to serial number: %s", detectedDevice.SerialNumber)
		detectedDevice.WWN = detectedDevice.SerialNumber
	}

	//wwn must always be lowercase.
	detectedDevice.WWN = strings.ToLower(detectedDevice.WWN)
}

// as discussed in
// - https://github.com/AnalogJ/scrutiny/issues/225
// - https://github.com/jaypipes/ghw/issues/59#issue-361915216
// udev exposes its data in a standardized way under /run/udev/data/....
func populateUdevInfo(detectedDevice *models.Device) error {
	// Get device major:minor numbers
	// `cat /sys/class/block/sda/dev`
	devNo, err := os.ReadFile(filepath.Join("/sys/class/block", kernelBlockName(detectedDevice.DeviceName), "dev")) //nolint:gocritic // absolute sysfs path
	if err != nil {
		return err
	}

	// Look up block device in udev runtime database
	// `cat /run/udev/data/b8:0`
	udevID := "b" + strings.TrimSpace(string(devNo))
	udevBytes, err := os.ReadFile(filepath.Join("/run/udev/data", udevID)) //nolint:gocritic,gosec // absolute udev path; udevID is the kernel major:minor read from sysfs
	if err != nil {
		return err
	}

	deviceMountPaths := []string{}
	udevInfo := make(map[string]string)
	for _, udevLine := range strings.Split(string(udevBytes), "\n") {
		if strings.HasPrefix(udevLine, "E:") {
			if s := strings.SplitN(udevLine[2:], "=", 2); len(s) == 2 {
				udevInfo[s[0]] = s[1]
			}
		} else if strings.HasPrefix(udevLine, "S:") {
			deviceMountPaths = append(deviceMountPaths, udevLine[2:])
		}
	}

	//Set additional device information.
	if deviceLabel, exists := udevInfo["ID_FS_LABEL"]; exists {
		detectedDevice.DeviceLabel = deviceLabel
	}
	if deviceUUID, exists := udevInfo["ID_FS_UUID"]; exists {
		detectedDevice.DeviceUUID = deviceUUID
	}
	if deviceSerialID, exists := udevInfo["ID_SERIAL"]; exists {
		detectedDevice.DeviceSerialID = fmt.Sprintf("%s-%s", udevInfo["ID_BUS"], deviceSerialID)
	}

	return nil
}
