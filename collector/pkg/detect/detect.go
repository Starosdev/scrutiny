package detect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/common/shell"
	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/emmc"
	"github.com/analogj/scrutiny/collector/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/smartctl"
	"github.com/analogj/scrutiny/webapp/backend/pkg/version"
	"github.com/sirupsen/logrus"
)

type Detect struct {
	Logger *logrus.Entry
	Config config.Interface
	Shell  shell.Interface

	// Skipped lists devices the last Start() left out because smartctl --info failed.
	Skipped []SkippedDevice

	// EmmcHost locates eMMC chips; the zero value is the running system.
	EmmcHost emmc.Host

	// blockWWNFallback replaces the platform wwnFallback in tests; nil uses wwnFallback.
	blockWWNFallback func(*models.Device)
}

// stripDevicePrefix removes the platform-specific device prefix from a device path.
// On platforms where DevicePrefix() is empty (e.g., Windows), it falls back to
// stripping the common "/dev/" prefix to avoid storing paths like "/dev/sda" as
// the device name, which would cause doubling in the UI (e.g., "/dev//dev/sda").
// IOService/IODeviceTree paths are returned unchanged since they have no prefix.
func stripDevicePrefix(devicePath string) string {
	if isIOPath(devicePath) {
		return devicePath
	}
	prefix := DevicePrefix()
	if prefix != "" {
		return strings.TrimPrefix(devicePath, prefix)
	}
	// Fallback: strip "/dev/" if present (handles Windows where smartctl
	// outputs /dev/sda but DevicePrefix() is empty)
	return strings.TrimPrefix(devicePath, "/dev/")
}

// isIOPath reports whether name is a macOS IOService or IODeviceTree path.
// These paths must be passed verbatim to smartctl without a /dev/ prefix
// and without case modification.
func isIOPath(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasPrefix(lower, "ioservice:") || strings.HasPrefix(lower, "iodevicetree:")
}

// DeviceFullPath returns the full path used when invoking smartctl for a device.
// For standard devices it prepends DevicePrefix() (e.g. "/dev/"); IOService and
// IODeviceTree paths are returned verbatim because they are self-contained
// identifiers that must not be prefixed.
func DeviceFullPath(deviceName string) string {
	if isIOPath(deviceName) {
		return deviceName
	}
	return fmt.Sprintf("%s%s", DevicePrefix(), deviceName)
}

func isStandardDeviceType(deviceType string) bool {
	switch strings.ToLower(strings.TrimSpace(deviceType)) {
	case "", "ata", "scsi", "nvme":
		return true
	default:
		return false
	}
}

func normalizeDeviceName(deviceName string) string {
	return strings.TrimSpace(stripDevicePrefix(deviceName))
}

// isAutoDetectedDeviceType reports whether a device type is one that smartctl
// determines on its own just as well as we can. "ata" and "scsi" are the two
// values `smartctl --scan` hands back for ordinary disks, and in docker an ATA
// drive is frequently reported as scsi; forcing "--device scsi" on it loses
// metadata. "nvme" is not in this set because it has always been passed through.
func isAutoDetectedDeviceType(deviceType string) bool {
	switch strings.ToLower(strings.TrimSpace(deviceType)) {
	case "ata", "scsi":
		return true
	default:
		return false
	}
}

// IsConfiguredDeviceType reports whether deviceType was written by the user in the
// 'devices' section of collector.yaml for fullDeviceName, rather than derived from
// `smartctl --scan`. The device path is matched case-insensitively, matching
// config.GetCommandMetricsInfoArgs; the type is matched trimmed and
// case-insensitively, because the configured value is what ends up in
// models.Device.DeviceType verbatim.
func IsConfiguredDeviceType(overrides []models.ScanOverride, fullDeviceName string, deviceType string) bool {
	wanted := strings.ToLower(strings.TrimSpace(deviceType))
	if wanted == "" {
		return false
	}
	for _, override := range overrides {
		if !strings.EqualFold(strings.TrimSpace(override.Device), strings.TrimSpace(fullDeviceName)) {
			continue
		}
		for _, configuredType := range override.DeviceType {
			if strings.ToLower(strings.TrimSpace(configuredType)) == wanted {
				return true
			}
		}
	}
	return false
}

// AppendDeviceTypeArgs appends "--device <type>" to args when the type has to reach
// smartctl. A type written in collector.yaml is always passed verbatim, including
// "ata" and "scsi", because an explicit type is the documented remedy for drives
// (some Hitachi and Toshiba models) that report a false failure and zero SMART
// values under auto-detection. A type that only came from `smartctl --scan` keeps
// the historical behavior and is suppressed when it is "ata" or "scsi".
//
// This is the single place where the device type is turned into smartctl arguments;
// the detection, SMART collection and FARM calls all route through it so they cannot
// drift apart. Fixes #664.
func AppendDeviceTypeArgs(args []string, overrides []models.ScanOverride, fullDeviceName string, deviceType string) []string {
	if strings.TrimSpace(deviceType) == "" {
		return args
	}
	if !IsConfiguredDeviceType(overrides, fullDeviceName, deviceType) && isAutoDetectedDeviceType(deviceType) {
		return args
	}
	return append(args, "--device", deviceType)
}

// configKeyExclude lists regular expressions matched against a device path, model name or
// device type. configKeyExcludeVirtualDisks toggles the built-in virtual disk patterns.
const (
	configKeyExclude             = "exclude"
	configKeyExcludeVirtualDisks = "exclude_virtual_disks"
)

// defaultVirtualDiskPatterns match the model names hypervisors give emulated disks. Those
// return no SMART data, so registering them only produces failed or empty devices.
var defaultVirtualDiskPatterns = []string{
	`(?i)^QEMU HARDDISK$`,
	`(?i)^VBOX HARDDISK$`,
	`(?i)^(Msft )?Virtual Disk$`,
}

// SkippedDevice is a scanned device that was left out of registration because smartctl
// --info could not identify it. The metrics collector reports each one as a scan error so
// a failing drive still raises an alert.
type SkippedDevice struct {
	DeviceName string
	Reason     string
}

// excluder decides which devices are left out by the exclude list. Patterns are compiled
// once per scan so an invalid one warns once per run.
type excluder struct {
	explicit func(*models.Device) bool
	user     []*regexp.Regexp
	defaults []*regexp.Regexp
}

func (d *Detect) newExcluder() *excluder {
	e := &excluder{explicit: d.isExplicitDevice}
	for _, pattern := range d.Config.GetStringSlice(configKeyExclude) {
		re, err := regexp.Compile(pattern)
		if err != nil {
			d.Logger.Warnf("Ignoring invalid 'exclude' pattern %q: %v", pattern, err)
			continue
		}
		e.user = append(e.user, re)
	}
	if d.Config.GetBool(configKeyExcludeVirtualDisks) {
		for _, pattern := range defaultVirtualDiskPatterns {
			e.defaults = append(e.defaults, regexp.MustCompile(pattern))
		}
	}
	return e
}

// isExplicitDevice reports whether the user named this device in collector.yaml: a
// non-ignored 'devices' entry, or a non-empty allow_listed_devices list containing it.
func (d *Detect) isExplicitDevice(device *models.Device) bool {
	full := DeviceFullPath(device.DeviceName)
	for _, o := range d.Config.GetDeviceOverrides() {
		if !o.Ignore && strings.EqualFold(strings.TrimSpace(o.Device), full) {
			return true
		}
	}
	return len(d.Config.GetStringSlice("allow_listed_devices")) > 0 && d.Config.IsAllowlistedDevice(full)
}

// reason returns why device must not be collected, or "" if it should be kept. Empty
// fields never match, so calling it before smartctl --info (no model yet) only applies
// path and type patterns. The built-in virtual disk patterns never apply to explicit devices.
func (e *excluder) reason(device *models.Device) string {
	fields := []struct{ name, value string }{
		{"path", DeviceFullPath(device.DeviceName)},
		{"model", device.ModelName},
		{"type", device.DeviceType},
	}
	for _, re := range e.user {
		for _, f := range fields {
			if f.value != "" && re.MatchString(f.value) {
				return fmt.Sprintf("%s %q matches exclude pattern %q", f.name, f.value, re.String())
			}
		}
	}
	if len(e.defaults) == 0 || e.explicit(device) {
		return ""
	}
	for _, re := range e.defaults {
		if device.ModelName != "" && re.MatchString(device.ModelName) {
			return fmt.Sprintf("model %q is a virtual disk (set exclude_virtual_disks: false, or list the device under 'devices', to include it)", device.ModelName)
		}
	}
	return ""
}

// inflateDevices fills in device identity with smartctl --info (and the optional per-platform
// extra), then drops devices that are excluded or whose --info call failed. A device without
// identity would be registered under a device_name:host_id fallback and later duplicate the
// real model:serial:wwn row, so it is not registered. Each such device is recorded in
// d.Skipped so the caller can still report the failure.
func (d *Detect) inflateDevices(devices []models.Device, extra func(*models.Device)) []models.Device {
	d.Skipped = nil
	ex := d.newExcluder()
	kept := make([]models.Device, 0, len(devices))
	for ndx := range devices {
		device := &devices[ndx]
		if reason := ex.reason(device); reason != "" {
			d.Logger.Infof("Skipping %s: %s", device.DeviceName, reason)
			continue
		}
		if err := d.SmartCtlInfo(device); err != nil {
			d.Logger.Warnf("Skipping %s: smartctl --info failed (%v); it is not registered until identification succeeds", device.DeviceName, err)
			d.Skipped = append(d.Skipped, SkippedDevice{DeviceName: device.DeviceName, Reason: fmt.Sprintf("smartctl --info failed for %s: %v", device.DeviceName, err)})
			continue
		}
		if extra != nil {
			extra(device)
		}
		if reason := ex.reason(device); reason != "" {
			d.Logger.Infof("Skipping %s: %s", device.DeviceName, reason)
			continue
		}
		kept = append(kept, *device)
	}
	return kept
}

//private/common functions

// This function calls smartctl --scan which can be used to detect storage devices.
// It has a couple of issues however:
// - --scan does not return any results on mac
//
// To handle these issues, we have OS specific wrapper functions that update/modify these detected devices.
// models.Device returned from this function only contain the minimum data for smartctl to execute: device type and device name (device file).
func (d *Detect) SmartctlScan() ([]models.Device, error) {
	//we use smartctl to detect all the drives available.
	args := strings.Split(d.Config.GetString("commands.metrics_scan_args"), " ")
	timeout := time.Duration(d.Config.GetInt("commands.metrics_smartctl_timeout")) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	detectedDeviceConnJson, err := d.Shell.CommandContext(ctx, d.Logger, d.Config.GetString("commands.metrics_smartctl_bin"), args, "", os.Environ())
	if err != nil {
		d.Logger.Errorf("Error scanning for devices: %v", err)
		return nil, err
	}

	var detectedDeviceConns models.Scan
	err = json.Unmarshal([]byte(detectedDeviceConnJson), &detectedDeviceConns)
	if err != nil {
		d.Logger.Errorf("Error decoding detected devices: %v", err)
		return nil, err
	}

	detectedDevices := d.TransformDetectedDevices(detectedDeviceConns)

	return detectedDevices, nil
}

// updates a device model with information from smartctl --scan
// It has a couple of issues however:
// - WWN is provided as component data, rather than a "string". We'll have to generate the WWN value ourselves
// - WWN from smartctl only provided for ATA protocol drives, NVMe and SCSI drives do not include WWN.
func (d *Detect) SmartCtlInfo(device *models.Device) error {
	if strings.TrimSpace(device.DeviceName) == "" {
		return fmt.Errorf("device name is empty; skipping smartctl info call")
	}
	fullDeviceName := DeviceFullPath(device.DeviceName)
	args := strings.Split(d.Config.GetCommandMetricsInfoArgs(fullDeviceName), " ")
	args = AppendDeviceTypeArgs(args, d.Config.GetDeviceOverrides(), fullDeviceName, device.DeviceType)
	args = append(args, fullDeviceName)

	timeout := time.Duration(d.Config.GetInt("commands.metrics_smartctl_timeout")) * time.Second
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	availableDeviceInfoJson, err := d.Shell.CommandContext(ctx, d.Logger, d.Config.GetString("commands.metrics_smartctl_bin"), args, "", os.Environ())
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			// not a smartctl exit status at all (binary missing, context deadline, ...), so there is no output to salvage.
			d.Logger.Errorf("Could not retrieve device information for %s: %v", device.DeviceName, err)
			return err
		}
		exitCode := exitErr.ExitCode()
		if smartctl.IsFatal(exitCode) {
			d.Logger.Errorf("Could not retrieve device information for %s: smartctl exited with fatal code %d: %v", device.DeviceName, exitCode, err)
			return err
		}
		// Every non-fatal bit describes a condition of the disk rather than of the
		// output, and smartctl still prints a complete JSON document alongside it.
		// QNAP TR-004 enclosures behind the jmb39x-q backend report
		// "Read Device Statistics page 0x00 failed" and exit 4 on every run.
		d.Logger.Warnf("smartctl returned non-fatal exit code %d while reading device information for %s; using the returned JSON", exitCode, device.DeviceName)
	}

	if strings.TrimSpace(availableDeviceInfoJson) == "" {
		d.Logger.Errorf("Could not retrieve device information for %s: smartctl returned no output", device.DeviceName)
		return fmt.Errorf("smartctl returned no output for device %s", device.DeviceName)
	}

	var availableDeviceInfo collector.SmartInfo
	// shadow err deliberately: the outer err may still hold a tolerated *exec.ExitError.
	if err := json.Unmarshal([]byte(availableDeviceInfoJson), &availableDeviceInfo); err != nil {
		d.Logger.Errorf("Could not decode device information for %s: %v", device.DeviceName, err)
		return err
	}

	//WWN: this is a serial number/world-wide number that will not change.
	//DeviceType and DeviceName are already populated, however may change between collector runs (eg. config/host restart)
	//InterfaceType:
	device.ModelName = availableDeviceInfo.ModelName
	device.InterfaceSpeed = availableDeviceInfo.InterfaceSpeed.Current.String
	device.SerialNumber = availableDeviceInfo.SerialNumber
	// Only overwrite a previously known firmware/revision when this run actually
	// reported one; smartctl omits both firmware_version and scsi_revision when
	// the drive doesn't answer that inquiry (e.g. transient errors, permissions,
	// or invocation args that didn't include -i/-x), and we don't want to blank
	// out a value we already have on file.
	if firmware := availableDeviceInfo.Firmware(); firmware != "" {
		device.Firmware = firmware
	}
	device.RotationSpeed = availableDeviceInfo.RotationRate
	device.Capacity = availableDeviceInfo.Capacity()
	device.FormFactor = availableDeviceInfo.FormFactor.Name
	device.DeviceProtocol = availableDeviceInfo.Device.Protocol
	device.SmartSupport = availableDeviceInfo.SmartSupport
	device.ResolvedDeviceName = normalizeDeviceName(availableDeviceInfo.Device.Name)
	// Only set DeviceType if not already populated (e.g., from user override or scan)
	if len(device.DeviceType) == 0 {
		device.DeviceType = availableDeviceInfo.Device.Type
	}
	if len(availableDeviceInfo.Vendor) > 0 {
		device.Manufacturer = availableDeviceInfo.Vendor
	}

	//populate WWN is possible if present
	if availableDeviceInfo.Wwn.Naa != 0 { //valid values are 1-6 (5 is what we handle correctly)
		d.Logger.Info("Generating WWN")
		wwn := Wwn{
			Naa: availableDeviceInfo.Wwn.Naa,
			Oui: availableDeviceInfo.Wwn.Oui,
			Id:  availableDeviceInfo.Wwn.ID,
		}
		device.WWN = strings.ToLower(wwn.ToString())
		d.Logger.Debugf("NAA: %d OUI: %d Id: %d => WWN: %s", wwn.Naa, wwn.Oui, wwn.Id, device.WWN)
	} else if device.SharedDeviceFile {
		// Several drives are addressed through this one device file (cciss,N, megaraid,N
		// on /dev/sdX, ...). Its block device WWN belongs to the controller volume, so
		// every drive would get the same WWN (#850). Use the serial, which is also what
		// wwnFallback yields for controller paths with no block device (/dev/bus/N).
		d.Logger.Info("Device file is shared by several drives; using serial number as WWN")
		device.WWN = strings.ToLower(device.SerialNumber)
	} else {
		d.Logger.Info("Using WWN Fallback")
		if d.blockWWNFallback != nil {
			d.blockWWNFallback(device)
		} else {
			d.wwnFallback(device)
		}
	}
	if len(device.WWN) == 0 {
		d.Logger.Warnf("no WWN populated for device: %s. Device will be registered using model+serial as identifier.", device.DeviceName)
	}

	return nil
}

// function will remove devices that are marked for "ignore" in config file
// will also add devices that are specified in config file, but "missing" from smartctl --scan
// this function will also update the deviceType to the option specified in config.
func (d *Detect) TransformDetectedDevices(detectedDeviceConns models.Scan) []models.Device {
	groupedDevices := d.buildScannedDeviceGroups(&detectedDeviceConns)

	// now that we've "grouped" all the devices, lets override any groups specified in the config file.
	d.applyDeviceOverrides(groupedDevices)

	// flatten map. Several devices on one device file (cciss,0..N on /dev/sda, or megaraid,0
	// and megaraid,1 configured on aliases of one file) are drives behind one controller, so
	// none of them may take that file's block WWN.
	devicesPerFile := map[string]int{}
	for deviceFile, group := range groupedDevices {
		devicesPerFile[sharedFileKey(deviceFile)] += len(group)
	}
	detectedDevices := []models.Device{}
	for deviceFile, group := range groupedDevices {
		for i := range group {
			group[i].SharedDeviceFile = devicesPerFile[sharedFileKey(deviceFile)] > 1
		}
		detectedDevices = append(detectedDevices, group...)
	}

	return detectedDevices
}

// buildScannedDeviceGroups builds the initial device groups from a smartctl --scan result,
// keyed by the (case-preserved) device path and filtered by the configured allow list.
func (d *Detect) buildScannedDeviceGroups(scan *models.Scan) map[string][]models.Device {
	groupedDevices := map[string][]models.Device{}
	for _, scannedDevice := range scan.Devices {
		if strings.TrimSpace(scannedDevice.Name) == "" {
			d.Logger.Warnf("smartctl --scan returned a device entry with an empty name; skipping to avoid invoking smartctl with path %q", DevicePrefix())
			continue
		}

		// Preserve case for all device paths — filesystem paths are case-sensitive.
		// /dev/disk/by-id/ paths may contain uppercase characters from manufacturer
		// names and serial numbers that must be passed verbatim to smartctl.
		deviceFile := scannedDevice.Name

		// If the user has defined a device allow list, and this device isnt there, then ignore it
		if !d.Config.IsAllowlistedDevice(deviceFile) {
			continue
		}

		groupedDevices[deviceFile] = append(groupedDevices[deviceFile], models.Device{
			HostId:           d.Config.GetHostID(),
			CollectorVersion: version.VERSION,
			DeviceType:       scannedDevice.Type,
			DeviceName:       stripDevicePrefix(deviceFile),
		})
	}
	return groupedDevices
}

// applyDeviceOverrides mutates groupedDevices according to the config device overrides, either
// removing ignored devices or replacing the scanned group with the configured one.
func (d *Detect) applyDeviceOverrides(groupedDevices map[string][]models.Device) {
	typedDeviceFiles := map[string]bool{}
	for _, overrideDevice := range d.Config.GetDeviceOverrides() {
		// Preserve case for the override device path — filesystem paths are case-sensitive.
		// Map lookups use case-insensitive comparison to match scanned devices without mutating paths.
		overrideDeviceFile := overrideDevice.Device

		if overrideDevice.Ignore {
			deleteGroupedDeviceFold(groupedDevices, overrideDeviceFile, nil)
			for typedDeviceFile := range typedDeviceFiles {
				if sameDeviceFile(typedDeviceFile, overrideDeviceFile) {
					delete(typedDeviceFiles, typedDeviceFile)
				}
			}
			continue
		}

		// smartctl cannot read eMMC, so EmmcDevices applies the entries for it.
		if d.isEmmc(overrideDeviceFile) {
			continue
		}

		// A typed override wins over an untyped alias of the same file in either order, so an
		// alias that only adds a label or commands cannot drop drives behind a controller.
		if overrideDevice.DeviceType == nil {
			if typedKey := typedAliasKey(typedDeviceFiles, overrideDeviceFile); typedKey != "" {
				if d.Logger != nil {
					d.Logger.Warnf("Ignoring config device %q: it addresses the same device file as %q, which sets device types", overrideDeviceFile, typedKey)
				}
				continue
			}
			// The same path configured again without types replaces its typed group.
			delete(typedDeviceFiles, overrideDeviceFile)
		}

		// create a new device group, and replace the one generated by smartctl --scan
		overrideDeviceGroup := d.buildOverrideDeviceGroup(&overrideDevice, groupedDevices)

		// Remove any scanned entry stored under a different case or reached through a symlink
		// to prevent duplicates. The group keeps the path the user configured. When this and an
		// earlier override both set device types, the earlier group is kept: two aliases of one
		// file may address different drives (megaraid,0 on /dev/sda, megaraid,1 on its link).
		// An untyped override reaching this point matches no typed override, so it keeps only itself.
		keep := map[string]bool{overrideDeviceFile: true}
		if overrideDevice.DeviceType != nil {
			for typedDeviceFile := range typedDeviceFiles {
				keep[typedDeviceFile] = true
			}
			typedDeviceFiles[overrideDeviceFile] = true
		}
		deleteGroupedDeviceFold(groupedDevices, overrideDeviceFile, keep)
		groupedDevices[overrideDeviceFile] = overrideDeviceGroup
	}
}

// buildOverrideDeviceGroup constructs the replacement device group for a non-ignored override,
// expanding explicit device types or defaulting to the scanned (or "ata") type.
func (d *Detect) buildOverrideDeviceGroup(overrideDevice *models.ScanOverride, groupedDevices map[string][]models.Device) []models.Device {
	overrideDeviceGroup := []models.Device{}
	if overrideDevice.DeviceType != nil {
		for _, overrideDeviceType := range overrideDevice.DeviceType {
			overrideDeviceGroup = append(overrideDeviceGroup, models.Device{
				HostId:           d.Config.GetHostID(),
				CollectorVersion: version.VERSION,
				DeviceType:       overrideDeviceType,
				DeviceName:       stripDevicePrefix(overrideDevice.Device),
				Label:            overrideDevice.Label,
			})
		}
		return overrideDeviceGroup
	}

	// user may have specified device in config file without device type (default to scanned device type)
	overrideDeviceGroup = append(overrideDeviceGroup, models.Device{
		HostId:           d.Config.GetHostID(),
		CollectorVersion: version.VERSION,
		DeviceType:       scannedDeviceType(groupedDevices, overrideDevice.Device),
		DeviceName:       stripDevicePrefix(overrideDevice.Device),
		Label:            overrideDevice.Label,
	})
	return overrideDeviceGroup
}

// scannedDeviceType returns the device type of the scanned group matching deviceFile
// (case-insensitive or through a symlink), defaulting to "ata" when no scanned device is present.
func scannedDeviceType(groupedDevices map[string][]models.Device, deviceFile string) string {
	if scannedKey := groupedDeviceKey(groupedDevices, deviceFile); scannedKey != "" {
		if scanned := groupedDevices[scannedKey]; len(scanned) > 0 {
			return scanned[0].DeviceType
		}
	}
	return "ata"
}

// deleteGroupedDeviceFold deletes every map entry that addresses the same device file as
// deviceFile (see sameDeviceFile), except the keys in keep.
func deleteGroupedDeviceFold(groupedDevices map[string][]models.Device, deviceFile string, keep map[string]bool) {
	for key := range groupedDevices {
		if keep[key] || !sameDeviceFile(key, deviceFile) {
			continue
		}
		delete(groupedDevices, key)
	}
}

// sameDeviceFile reports whether two device paths address the same device: they match
// case-insensitively, or both resolve to the same file, as a /dev/disk/by-id or by-path
// symlink and the kernel name smartctl --scan reports do. Paths that cannot be resolved
// (IOService paths, missing devices) only match by name.
func sameDeviceFile(a, b string) bool {
	if strings.EqualFold(a, b) {
		return true
	}
	return resolveDeviceFile(a) == resolveDeviceFile(b)
}

// typedAliasKey returns a typed override's device file that addresses the same device as
// deviceFile under another path, or "" if there is none.
func typedAliasKey(typedDeviceFiles map[string]bool, deviceFile string) string {
	for typedDeviceFile := range typedDeviceFiles {
		if typedDeviceFile != deviceFile && sameDeviceFile(typedDeviceFile, deviceFile) {
			return typedDeviceFile
		}
	}
	return ""
}

// sharedFileKey is the key under which device files that sameDeviceFile would match count
// as one file.
func sharedFileKey(deviceFile string) string {
	return strings.ToLower(resolveDeviceFile(deviceFile))
}

func resolveDeviceFile(deviceFile string) string {
	if resolved, err := filepath.EvalSymlinks(deviceFile); err == nil {
		return resolved
	}
	return deviceFile
}

func FilterRedundantDevices(devices []models.Device) []models.Device {
	controllerResolvedNames := map[string]struct{}{}
	for i := range devices {
		device := devices[i]
		if isStandardDeviceType(device.DeviceType) {
			continue
		}
		if normalizeDeviceName(device.DeviceName) == normalizeDeviceName(device.ResolvedDeviceName) {
			continue
		}
		if resolved := normalizeDeviceName(device.ResolvedDeviceName); resolved != "" {
			controllerResolvedNames[resolved] = struct{}{}
		}
	}

	if len(controllerResolvedNames) == 0 {
		return devices
	}

	filtered := make([]models.Device, 0, len(devices))
	for i := range devices {
		device := devices[i]
		if isStandardDeviceType(device.DeviceType) {
			if _, redundant := controllerResolvedNames[normalizeDeviceName(device.DeviceName)]; redundant {
				continue
			}
		}
		filtered = append(filtered, device)
	}
	return filtered
}

// groupedDeviceKey returns the key in groupedDevices that addresses the same device file as
// target (see sameDeviceFile), without mutating stored paths.
// Returns an empty string if no match is found.
func groupedDeviceKey(groupedDevices map[string][]models.Device, target string) string {
	for key := range groupedDevices {
		if sameDeviceFile(key, target) {
			return key
		}
	}
	return ""
}
