package btrfs

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/statfs"
	"github.com/sirupsen/logrus"
)

type Detect struct {
	Logger         *logrus.Entry
	Config         config.Interface
	ReadMountsFile func(string) ([]byte, error)
	LookPath       func(string) (string, error)
	RunCommand     func(name string, args ...string) ([]byte, error)
	Statfs         func(path string) (statfs.Result, error)
}

type mountedFilesystem struct {
	source     string
	mountPoint string
}

// mountPaths lists the proc mounts files to check in priority order.
// /host/proc/mounts is used when running in Docker with the host file bind-mounted in.
// /proc/mounts is the native path on bare metal.
var mountPaths = []string{"/host/proc/mounts", "/proc/mounts"}

const scrubNoErrorsFound = "no errors found"

func (d *Detect) Start() ([]Filesystem, error) {
	if d.Logger == nil {
		d.Logger = logrus.NewEntry(logrus.New())
	}
	if d.ReadMountsFile == nil {
		d.ReadMountsFile = os.ReadFile
	}
	if d.LookPath == nil {
		d.LookPath = exec.LookPath
	}
	if d.RunCommand == nil {
		d.RunCommand = func(name string, args ...string) ([]byte, error) {
			return exec.Command(name, args...).Output()
		}
	}

	if d.Statfs == nil {
		d.Statfs = statfs.Stat
	}

	btrfsPath, err := d.LookPath("btrfs")
	if err != nil {
		d.Logger.Warnf("btrfs command not found: %v", err)
		return nil, fmt.Errorf("btrfs command not found: %w", err)
	}
	d.Logger.Debugf("Found btrfs at: %s", btrfsPath)

	mountPoints, err := d.listBtrfsMountPoints()
	if err != nil {
		return nil, err
	}
	if len(mountPoints) == 0 {
		return nil, nil
	}

	filesystems := make([]Filesystem, 0, len(mountPoints))
	seen := make(map[string]struct{})
	for _, mount := range mountPoints {
		fs, err := d.inspectFilesystem(mount)
		if err != nil {
			d.Logger.Warnf("Failed to inspect Btrfs filesystem at %s: %v", mount.mountPoint, err)
			continue
		}
		if fs.UUID == "" {
			d.Logger.Warnf("Skipping Btrfs filesystem at %s with empty UUID", mount.mountPoint)
			continue
		}
		if _, ok := seen[fs.UUID]; ok {
			continue
		}
		seen[fs.UUID] = struct{}{}
		filesystems = append(filesystems, fs)
	}

	sort.Slice(filesystems, func(i, j int) bool {
		return filesystems[i].MountPoint < filesystems[j].MountPoint
	})

	return filesystems, nil
}

func (d *Detect) listBtrfsMountPoints() ([]mountedFilesystem, error) {
	var data []byte
	var err error
	var mountPath string
	for _, candidate := range mountPaths {
		data, err = d.ReadMountsFile(candidate)
		if err == nil {
			mountPath = candidate
			break
		}
	}
	if mountPath == "" {
		return nil, fmt.Errorf("failed to read proc mounts from any of %v: %w", mountPaths, err)
	}

	seenMounts := make(map[string]struct{})
	sourceMounts := make(map[string][]string)
	mountPoints := make([]mountedFilesystem, 0)
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 || fields[2] != "btrfs" {
			continue
		}
		source := unescapeMountField(fields[0])
		mountPoint := unescapeMountField(fields[1])
		if _, ok := seenMounts[mountPoint]; ok {
			continue
		}
		seenMounts[mountPoint] = struct{}{}
		sourceMounts[source] = append(sourceMounts[source], mountPoint)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to scan %s: %w", mountPath, err)
	}

	for source, mounts := range sourceMounts {
		mountPoints = append(mountPoints, mountedFilesystem{
			source:     source,
			mountPoint: preferredMountPoint(mounts),
		})
	}

	sort.Slice(mountPoints, func(i, j int) bool {
		return mountPoints[i].mountPoint < mountPoints[j].mountPoint
	})
	return mountPoints, nil
}

func (d *Detect) inspectFilesystem(mount mountedFilesystem) (Filesystem, error) {
	fs := Filesystem{
		MountPoint: mount.mountPoint,
		Status:     FilesystemStatusOnline,
		ScrubState: ScrubStateUnknown,
	}
	if d.Config != nil {
		fs.HostID = d.Config.GetHostID()
	}

	showOutput, err := d.RunCommand("btrfs", "filesystem", "show", "--raw", mount.mountPoint)
	if err != nil {
		return fs, fmt.Errorf("btrfs filesystem show failed: %w", err)
	}
	if parseErr := parseFilesystemShow(&fs, string(showOutput)); parseErr != nil {
		return fs, parseErr
	}

	usageOutput, err := d.RunCommand("btrfs", "filesystem", "usage", "--raw", mount.mountPoint)
	if err != nil {
		return fs, fmt.Errorf("btrfs filesystem usage failed: %w", err)
	}
	if parseErr := parseFilesystemUsage(&fs, string(usageOutput)); parseErr != nil {
		return fs, parseErr
	}

	reconcileMountedSingleDevice(&fs, mount.source)

	// statfs(2) gives df's used and available figures. Both count one copy of the data, so usage
	// computed from them is right for every profile, unlike btrfs-progs' raw Used.
	if stat, statErr := d.Statfs(mount.mountPoint); statErr != nil {
		d.Logger.Warnf("statfs failed for %s: %v", mount.mountPoint, statErr)
	} else {
		fs.StatfsUsed = stat.Used
		fs.StatfsAvailable = stat.Available
	}

	deviceStatsOutput, err := d.RunCommand("btrfs", "device", "stats", mount.mountPoint)
	if err != nil {
		d.Logger.Warnf("btrfs device stats failed for %s: %v", mount.mountPoint, err)
		fs.DeviceStatsUnread = true
	} else {
		parseDeviceStats(&fs, string(deviceStatsOutput))
	}

	scrubOutput, err := d.RunCommand("btrfs", "scrub", "status", "--raw", mount.mountPoint)
	if err != nil {
		d.Logger.Warnf("btrfs scrub status failed for %s: %v", mount.mountPoint, err)
		fs.ScrubUnread = true
	} else {
		parseScrubStatus(&fs, string(scrubOutput))
	}

	if hasMissingDevice(fs.Devices) || fs.DeviceMissing > 0 {
		fs.Status = FilesystemStatusDegraded
	}

	return fs, nil
}

func parseFilesystemShow(fs *Filesystem, output string) error {
	scanner := bufio.NewScanner(strings.NewReader(output))
	headerPattern := regexp.MustCompile(`(?i)^Label:\s*(?:(?:'([^']*)')|none)\s+uuid:\s*([a-f0-9-]+)$`)
	devicePattern := regexp.MustCompile(`^\s*devid\s+(\d+)\s+size\s+(\d+)\s+used\s+\d+\s+path\s+(.+)$`)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if matches := headerPattern.FindStringSubmatch(line); matches != nil {
			fs.Label = matches[1]
			fs.UUID = matches[2]
			continue
		}

		if matches := devicePattern.FindStringSubmatch(line); matches != nil {
			id, _ := strconv.Atoi(matches[1])
			size, _ := strconv.ParseInt(matches[2], 10, 64)
			path := strings.TrimSpace(matches[3])
			missing := path == "missing"
			fs.Devices = append(fs.Devices, Device{
				ID:      id,
				Size:    size,
				Path:    path,
				Missing: missing,
			})
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to scan btrfs filesystem show output: %w", err)
	}
	fs.DeviceCount = len(fs.Devices)
	if fs.UUID == "" {
		return fmt.Errorf("btrfs filesystem show output missing UUID")
	}
	return nil
}

func parseFilesystemUsage(fs *Filesystem, output string) error {
	scanner := bufio.NewScanner(strings.NewReader(output))
	var currentSection string
	for scanner.Scan() {
		rawLine := scanner.Text()
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "WARNING:") {
			continue
		}

		switch {
		case strings.HasSuffix(line, ":") && !strings.Contains(line, ","):
			currentSection = strings.TrimSuffix(line, ":")
		case currentSection == "Overall" && strings.Contains(line, ":") && !strings.Contains(line, ","):
			key, value := splitUsageKV(line)
			assignOverallUsage(fs, key, value)
		case strings.Contains(line, ","):
			assignAllocationUsage(fs, line)
		}
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf("failed to scan btrfs filesystem usage output: %w", err)
	}
	return nil
}

func splitUsageKV(line string) (string, string) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func assignOverallUsage(fs *Filesystem, key, value string) {
	switch key {
	case "Device size":
		fs.DeviceSize = parseLeadingInt(value)
	case "Device allocated":
		fs.DeviceAllocated = parseLeadingInt(value)
	case "Device unallocated":
		fs.DeviceUnallocated = parseLeadingInt(value)
	case "Device missing":
		fs.DeviceMissing = parseLeadingInt(value)
	case "Used":
		fs.Used = parseLeadingInt(value)
	case "Free (estimated)":
		fs.FreeEstimated, fs.FreeMin = parseFreeEstimated(value)
	case "Data ratio":
		fs.DataRatio = parseLeadingFloat(value)
	case "Metadata ratio":
		fs.MetadataRatio = parseLeadingFloat(value)
	case "Multiple profiles":
		fs.MultipleProfiles = strings.EqualFold(value, "yes")
	}
}

func assignAllocationUsage(fs *Filesystem, line string) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return
	}
	label := strings.TrimSpace(parts[0])
	body := strings.TrimSpace(parts[1])
	labelParts := strings.SplitN(label, ",", 2)
	if len(labelParts) != 2 {
		return
	}

	section := strings.TrimSpace(labelParts[0])
	profile := strings.TrimSpace(labelParts[1])
	totalMatch := regexp.MustCompile(`(?:total=|Size:\s*)(\d+)`).FindStringSubmatch(body)
	usedMatch := regexp.MustCompile(`(?:used=|Used:\s*)(\d+)`).FindStringSubmatch(body)
	total := int64(0)
	used := int64(0)
	if len(totalMatch) == 2 {
		total, _ = strconv.ParseInt(totalMatch[1], 10, 64)
	}
	if len(usedMatch) == 2 {
		used, _ = strconv.ParseInt(usedMatch[1], 10, 64)
	}

	switch section {
	case "Data":
		fs.DataProfile = profile
		fs.DataTotal = total
		fs.DataUsed = used
	case "Metadata":
		fs.MetadataProfile = profile
		fs.MetadataTotal = total
		fs.MetadataUsed = used
	case "System":
		fs.SystemProfile = profile
		fs.SystemTotal = total
		fs.SystemUsed = used
	}
}

func parseDeviceStats(fs *Filesystem, output string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	statPattern := regexp.MustCompile(`^\[(.+)\]\.(\w+)\s+(\d+)$`)
	for scanner.Scan() {
		matches := statPattern.FindStringSubmatch(strings.TrimSpace(scanner.Text()))
		if matches == nil {
			continue
		}

		path := matches[1]
		statKey := matches[2]
		value, _ := strconv.ParseInt(matches[3], 10, 64)

		device := findDeviceByPath(fs.Devices, path)
		if device == nil {
			continue
		}
		switch statKey {
		case "write_io_errs":
			device.WriteIOErrors = value
		case "read_io_errs":
			device.ReadIOErrors = value
		case "flush_io_errs":
			device.FlushIOErrors = value
		case "corruption_errs":
			device.CorruptionErrors = value
		case "generation_errs":
			device.GenerationErrors = value
		}
	}
}

func parseScrubStatus(fs *Filesystem, output string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parseScrubStatusLine(fs, line)
	}
	finalizeScrubStatus(fs)
}

// parseScrubStatusLine applies a single (non-empty) line of `btrfs scrub status` output to fs.
func parseScrubStatusLine(fs *Filesystem, line string) {
	if strings.HasPrefix(line, "scrub status for ") {
		fs.UUID = strings.TrimSpace(strings.TrimPrefix(line, "scrub status for "))
		return
	}
	if strings.HasPrefix(line, "scrub started at ") || strings.HasPrefix(line, "scrub resumed at ") {
		parseSynologyScrubTiming(fs, line)
		return
	}
	if strings.EqualFold(line, "no stats available") {
		fs.ScrubState = ScrubStateIdle
		fs.ScrubErrorSummary = scrubNoErrorsFound
		return
	}

	key, value := splitUsageKV(line)
	switch key {
	case "UUID":
		if fs.UUID == "" {
			fs.UUID = value
		}
	case "Scrub started":
		if ts, err := parseBtrfsTime(value); err == nil {
			fs.ScrubStartedAt = &ts
		}
	case "Status":
		fs.ScrubState = parseScrubState(value)
	case "Duration":
		fs.ScrubDuration = value
	case "Total to scrub":
		fs.ScrubTotalBytes = parseLeadingInt(value)
	case "Bytes scrubbed":
		fs.ScrubScrubbedBytes = parseLeadingInt(value)
	case "Error summary":
		fs.ScrubErrorSummary = value
		parseScrubErrorSummary(fs, value)
	case "data_bytes_scrubbed", "tree_bytes_scrubbed":
		fs.ScrubScrubbedBytes += parseLeadingInt(value)
	case "read_errors":
		fs.ScrubReadErrors = parseLeadingInt(value)
	case "csum_errors":
		fs.ScrubCsumErrors = parseLeadingInt(value)
	case "verify_errors":
		fs.ScrubVerifyErrors = parseLeadingInt(value)
	case "super_errors":
		fs.ScrubSuperErrors = parseLeadingInt(value)
	}
}

// finalizeScrubStatus fills in derived scrub fields (default error summary, total bytes, and
// finished timestamp) once all status lines have been parsed.
func finalizeScrubStatus(fs *Filesystem) {
	if fs.ScrubErrorSummary == "" && fs.ScrubReadErrors == 0 && fs.ScrubCsumErrors == 0 && fs.ScrubVerifyErrors == 0 && fs.ScrubSuperErrors == 0 {
		fs.ScrubErrorSummary = scrubNoErrorsFound
	}
	if fs.ScrubTotalBytes == 0 {
		fs.ScrubTotalBytes = fs.ScrubScrubbedBytes
	}
	// btrfs-progs prints "Bytes scrubbed" only while a scrub is running or interrupted. A
	// finished scrub covered everything it reported as "Total to scrub".
	if fs.ScrubState == ScrubStateFinished && fs.ScrubScrubbedBytes == 0 {
		fs.ScrubScrubbedBytes = fs.ScrubTotalBytes
	}
	if fs.ScrubState == ScrubStateFinished && fs.ScrubStartedAt != nil && fs.ScrubDuration != "" {
		if duration, err := parseClockDuration(fs.ScrubDuration); err == nil {
			finished := fs.ScrubStartedAt.Add(duration)
			fs.ScrubFinishedAt = &finished
		}
	}
}

func parseSynologyScrubTiming(fs *Filesystem, line string) {
	pattern := regexp.MustCompile(`^scrub (?:started|resumed) at (.+) and finished after (\d{2}:\d{2}:\d{2})$`)
	matches := pattern.FindStringSubmatch(line)
	if matches == nil {
		return
	}

	if ts, err := parseBtrfsTime(strings.TrimSpace(matches[1])); err == nil {
		fs.ScrubStartedAt = &ts
	}
	fs.ScrubDuration = matches[2]
	fs.ScrubState = ScrubStateFinished
}

func parseScrubErrorSummary(fs *Filesystem, value string) {
	if strings.EqualFold(value, scrubNoErrorsFound) {
		return
	}
	parts := strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ' '
	})
	for _, part := range parts {
		if !strings.Contains(part, "=") {
			continue
		}
		kv := strings.SplitN(part, "=", 2)
		if len(kv) != 2 {
			continue
		}
		count, _ := strconv.ParseInt(kv[1], 10, 64)
		switch kv[0] {
		case "read":
			fs.ScrubReadErrors = count
		case "csum":
			fs.ScrubCsumErrors = count
		case "verify":
			fs.ScrubVerifyErrors = count
		case "super":
			fs.ScrubSuperErrors = count
		}
	}
}

func parseScrubState(value string) ScrubState {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "running":
		return ScrubStateRunning
	case "finished":
		return ScrubStateFinished
	case "aborted", "cancelled", "canceled":
		return ScrubStateAborted
	case "not running", "idle":
		return ScrubStateIdle
	default:
		return ScrubStateUnknown
	}
}

func findDeviceByPath(devices []Device, path string) *Device {
	for i := range devices {
		if devices[i].Path == path {
			return &devices[i]
		}
	}
	return nil
}

func hasMissingDevice(devices []Device) bool {
	for _, device := range devices {
		if device.Missing {
			return true
		}
	}
	return false
}

func reconcileMountedSingleDevice(fs *Filesystem, mountSource string) {
	if mountSource == "" || mountSource == "none" || mountSource == "missing" {
		return
	}
	if len(fs.Devices) != 1 {
		return
	}

	device := &fs.Devices[0]
	if device.Path == "" || device.Missing || fs.DeviceMissing == fs.DeviceSize {
		device.Path = mountSource
		device.Missing = false
	}
	if fs.Devices[0].Size == 0 && fs.DeviceSize > 0 {
		fs.Devices[0].Size = fs.DeviceSize
	}
	if fs.DeviceMissing == fs.DeviceSize || (fs.DeviceMissing > 0 && fs.Devices[0].Size > 0 && fs.DeviceMissing == fs.Devices[0].Size) {
		fs.DeviceMissing = 0
	}
}

func preferredMountPoint(mountPoints []string) string {
	best := ""
	bestScore := -1
	for _, mountPoint := range mountPoints {
		score := mountPointPreferenceScore(mountPoint)
		if score > bestScore || (score == bestScore && (best == "" || mountPoint < best)) {
			best = mountPoint
			bestScore = score
		}
	}
	return best
}

func mountPointPreferenceScore(mountPoint string) int {
	switch {
	case regexp.MustCompile(`^/volume\d+$`).MatchString(mountPoint):
		return 40
	case strings.HasPrefix(mountPoint, "/mnt/"):
		return 30
	case mountPoint == "/":
		return 20
	case strings.HasPrefix(mountPoint, "/etc/"):
		return 5
	case strings.HasPrefix(mountPoint, "/opt/"):
		return 4
	default:
		return 10
	}
}

func parseLeadingInt(value string) int64 {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return 0
	}
	clean := strings.TrimSuffix(fields[0], ".")
	parsed, _ := strconv.ParseInt(clean, 10, 64)
	return parsed
}

func parseLeadingFloat(value string) float64 {
	fields := strings.Fields(value)
	if len(fields) == 0 {
		return 0
	}
	parsed, _ := strconv.ParseFloat(strings.TrimSuffix(fields[0], "."), 64)
	return parsed
}

func parseFreeEstimated(value string) (int64, int64) {
	mainValue := parseLeadingInt(value)
	minPattern := regexp.MustCompile(`min:\s*(\d+)`)
	matches := minPattern.FindStringSubmatch(value)
	if len(matches) != 2 {
		return mainValue, 0
	}
	minValue, _ := strconv.ParseInt(matches[1], 10, 64)
	return mainValue, minValue
}

// parseBtrfsTime parses the timestamps btrfs-progs prints for scrubs. They carry no zone
// because btrfs-progs formats them in the host's local time, so they are read in time.Local.
func parseBtrfsTime(value string) (time.Time, error) {
	layouts := []string{
		time.ANSIC,
		"Mon Jan _2 15:04:05 2006",
	}
	for _, layout := range layouts {
		if ts, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return ts, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported time format: %s", value)
}

func parseClockDuration(value string) (time.Duration, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 3 {
		return 0, fmt.Errorf("unsupported duration format: %s", value)
	}
	hours, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, err
	}
	minutes, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, err
	}
	seconds, err := strconv.Atoi(parts[2])
	if err != nil {
		return 0, err
	}
	return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute + time.Duration(seconds)*time.Second, nil
}

func unescapeMountField(value string) string {
	replacer := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return replacer.Replace(value)
}
