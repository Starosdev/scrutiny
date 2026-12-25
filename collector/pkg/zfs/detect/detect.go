package detect

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/analogj/scrutiny/collector/pkg/config"
	"github.com/analogj/scrutiny/collector/pkg/zfs/models"
	"github.com/sirupsen/logrus"
)

// Detect handles ZFS pool detection
type Detect struct {
	Logger *logrus.Entry
	Config config.Interface
}

// Start detects all ZFS pools on the system
func (d *Detect) Start() ([]models.ZFSPool, error) {
	// Check if zpool command exists
	zpoolPath, err := exec.LookPath("zpool")
	if err != nil {
		d.Logger.Warnf("zpool command not found: %v", err)
		return nil, fmt.Errorf("zpool command not found: %w", err)
	}
	d.Logger.Debugf("Found zpool at: %s", zpoolPath)

	// List all pools with basic properties
	pools, err := d.listPools()
	if err != nil {
		return nil, err
	}

	// Get detailed status for each pool (vdevs, scrub, errors) and its usable capacity
	for i := range pools {
		if err := d.getPoolStatus(&pools[i]); err != nil {
			d.Logger.Warnf("Failed to get status for pool %s: %v", pools[i].Name, err)
			pools[i].StatusUnread = true
		}
		if err := d.getUsableSpace(&pools[i]); err != nil {
			d.Logger.Warnf("Failed to get usable space for pool %s: %v", pools[i].Name, err)
		}
	}

	return pools, nil
}

// listPools lists all ZFS pools with their properties
func (d *Detect) listPools() ([]models.ZFSPool, error) {
	// zpool list -H -p -o name,guid,size,alloc,free,frag,cap,health,ashift
	cmd := exec.Command("zpool", "list", "-H", "-p", "-o",
		"name,guid,size,alloc,free,frag,cap,health,ashift")
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && strings.Contains(strings.ToLower(string(exitErr.Stderr)), "no pools available") {
			return []models.ZFSPool{}, nil
		}
		return nil, fmt.Errorf("failed to list pools: %w", err)
	}

	var pools []models.ZFSPool
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) < 9 {
			d.Logger.Warnf("Unexpected zpool list output: %s", line)
			continue
		}

		size, _ := strconv.ParseInt(fields[2], 10, 64)
		alloc, _ := strconv.ParseInt(fields[3], 10, 64)
		free, _ := strconv.ParseInt(fields[4], 10, 64)
		frag, _ := strconv.Atoi(fields[5])
		cap, _ := strconv.Atoi(fields[6])
		ashift, _ := strconv.Atoi(fields[8])

		pool := models.ZFSPool{
			Name:            fields[0],
			GUID:            fields[1],
			Size:            size,
			Allocated:       alloc,
			Free:            free,
			Fragmentation:   frag,
			CapacityPercent: float64(cap),
			Health:          fields[7],
			Status:          models.ZFSPoolStatus(fields[7]),
			Ashift:          ashift,
			ScrubState:      models.ZFSScrubStateNone,
		}

		if d.Config != nil {
			pool.HostID = d.Config.GetHostID()
		}

		pools = append(pools, pool)
	}

	return pools, nil
}

// getUsableSpace reads the pool's post-parity capacity from its root dataset.
// zpool list reports raw vdev capacity, which counts parity and so overstates
// what a raidz pool can store; zfs list reports the usable figure. The fields
// stay at zero when zfs is unavailable or the pool has no root dataset, so a
// failure here leaves consumers on the raw values.
func (d *Detect) getUsableSpace(pool *models.ZFSPool) error {
	// zfs list -H -p -o used,available <poolname>
	//nolint:gosec // pool name comes from zpool list on this host, and exec.Command passes argv directly without a shell
	cmd := exec.Command("zfs", "list", "-H", "-p", "-o", "used,available", pool.Name)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to list root dataset: %w", err)
	}

	used, available, err := parseUsableSpace(string(output))
	if err != nil {
		return err
	}

	pool.UsableUsed = used
	pool.UsableFree = available

	return nil
}

// parseUsableSpace parses one tab-separated "used\tavailable" row of byte
// counts, as printed by zfs list -H -p.
func parseUsableSpace(output string) (int64, int64, error) {
	trimmed := strings.TrimSpace(output)
	fields := strings.Split(trimmed, "\t")
	if len(fields) < 2 {
		return 0, 0, fmt.Errorf("unexpected zfs list output: %q", trimmed)
	}

	used, err := strconv.ParseInt(fields[0], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("unable to parse used bytes %q: %w", fields[0], err)
	}

	available, err := strconv.ParseInt(fields[1], 10, 64)
	if err != nil {
		return 0, 0, fmt.Errorf("unable to parse available bytes %q: %w", fields[1], err)
	}

	return used, available, nil
}

// getPoolStatus gets detailed status for a pool including vdevs and scrub
func (d *Detect) getPoolStatus(pool *models.ZFSPool) error {
	// zpool status -p <poolname>
	cmd := exec.Command("zpool", "status", "-p", pool.Name)
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to get pool status: %w", err)
	}

	statusStr := string(output)

	// Parse vdev tree
	pool.Vdevs = d.parseVdevTree(statusStr, pool.Name)

	// Calculate total errors from vdevs
	d.calculateTotalErrors(pool)

	// Parse scrub status
	d.parseScrubStatus(pool, statusStr)

	return nil
}

// parseVdevTree parses the vdev configuration from zpool status output
func (d *Detect) parseVdevTree(output string, poolName string) []models.ZFSVdev {
	var vdevs []models.ZFSVdev
	var currentParent *models.ZFSVdev
	var inConfig bool
	var baseIndent int

	// Pattern to match vdev lines with status and errors
	// Example: "  mirror-0  ONLINE       0     0     0"
	vdevPattern := regexp.MustCompile(`^(\s*)(\S+)\s+(ONLINE|DEGRADED|FAULTED|OFFLINE|REMOVED|UNAVAIL|AVAIL|INUSE)\s+(\d+)\s+(\d+)\s+(\d+)`)

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()

		if strings.Contains(line, "config:") {
			inConfig = true
			continue
		}

		if isVdevHeaderLine(line) {
			continue
		}

		if inConfig && isVdevSectionTerminator(line) {
			break
		}

		if !inConfig {
			continue
		}

		matches := vdevPattern.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		indent := len(matches[1])
		name := matches[2]

		if name == poolName {
			baseIndent = indent
			continue
		}

		vdev := d.buildZFSVdev(matches)
		vdevs, currentParent = attachVdev(vdevs, currentParent, &vdev, indent, baseIndent)
	}

	return vdevs
}

func isVdevHeaderLine(line string) bool {
	return strings.Contains(line, "NAME") && strings.Contains(line, "STATE")
}

func isVdevSectionTerminator(line string) bool {
	return strings.Contains(line, "errors:") || strings.Contains(line, "scan:")
}

func (d *Detect) buildZFSVdev(matches []string) models.ZFSVdev {
	name := matches[2]
	readErr, _ := strconv.ParseInt(matches[4], 10, 64)
	writeErr, _ := strconv.ParseInt(matches[5], 10, 64)
	ckErr, _ := strconv.ParseInt(matches[6], 10, 64)
	vdev := models.ZFSVdev{
		Name:           name,
		Status:         models.ZFSPoolStatus(matches[3]),
		ReadErrors:     readErr,
		WriteErrors:    writeErr,
		ChecksumErrors: ckErr,
		Type:           d.detectVdevType(name),
	}
	if isZFSDevicePath(name) {
		vdev.Type = models.ZFSVdevTypeDisk
		vdev.Path = d.resolveDevicePath(name)
	}
	return vdev
}

func isZFSDevicePath(name string) bool {
	return strings.HasPrefix(name, "/dev/") ||
		strings.Contains(name, "sd") ||
		strings.Contains(name, "nvme") ||
		strings.Contains(name, "ada") ||
		strings.Contains(name, "da") ||
		strings.Contains(name, "disk")
}

func attachVdev(vdevs []models.ZFSVdev, currentParent *models.ZFSVdev, vdev *models.ZFSVdev, indent int, baseIndent int) ([]models.ZFSVdev, *models.ZFSVdev) {
	if indent == baseIndent+2 {
		vdevs = append(vdevs, *vdev)
		return vdevs, &vdevs[len(vdevs)-1]
	}
	if indent > baseIndent+2 && currentParent != nil {
		currentParent.Children = append(currentParent.Children, *vdev)
	}
	return vdevs, currentParent
}

// detectVdevType determines the vdev type from its name
func (d *Detect) detectVdevType(name string) models.ZFSVdevType {
	nameLower := strings.ToLower(name)

	switch {
	case strings.HasPrefix(nameLower, "mirror"):
		return models.ZFSVdevTypeMirror
	case strings.HasPrefix(nameLower, "raidz3"):
		return models.ZFSVdevTypeRaidz3
	case strings.HasPrefix(nameLower, "raidz2"):
		return models.ZFSVdevTypeRaidz2
	case strings.HasPrefix(nameLower, "raidz1"), strings.HasPrefix(nameLower, "raidz"):
		return models.ZFSVdevTypeRaidz1
	case strings.HasPrefix(nameLower, "draid3"):
		return models.ZFSVdevTypeDraid3
	case strings.HasPrefix(nameLower, "draid2"):
		return models.ZFSVdevTypeDraid2
	case strings.HasPrefix(nameLower, "draid1"), strings.HasPrefix(nameLower, "draid"):
		return models.ZFSVdevTypeDraid1
	case nameLower == "spare" || nameLower == "spares":
		return models.ZFSVdevTypeSpare
	case nameLower == "log" || nameLower == "logs":
		return models.ZFSVdevTypeLog
	case nameLower == "cache":
		return models.ZFSVdevTypeCache
	case nameLower == "special":
		return models.ZFSVdevTypeSpecial
	case nameLower == "dedup":
		return models.ZFSVdevTypeDedup
	default:
		return models.ZFSVdevTypeDisk
	}
}

// resolveDevicePath resolves a device name to its full path
func (d *Detect) resolveDevicePath(name string) string {
	if strings.HasPrefix(name, "/dev/") {
		return name
	}
	// Common Linux device names
	if strings.HasPrefix(name, "sd") || strings.HasPrefix(name, "nvme") ||
		strings.HasPrefix(name, "hd") || strings.HasPrefix(name, "vd") {
		return "/dev/" + name
	}
	// FreeBSD device names
	if strings.HasPrefix(name, "ada") || strings.HasPrefix(name, "da") ||
		strings.HasPrefix(name, "nda") {
		return "/dev/" + name
	}
	return name
}

// calculateTotalErrors calculates total errors from all vdevs
func (d *Detect) calculateTotalErrors(pool *models.ZFSPool) {
	pool.TotalReadErrors = 0
	pool.TotalWriteErrors = 0
	pool.TotalChecksumErrors = 0

	var addErrors func(vdevs []models.ZFSVdev)
	addErrors = func(vdevs []models.ZFSVdev) {
		for _, vdev := range vdevs {
			pool.TotalReadErrors += vdev.ReadErrors
			pool.TotalWriteErrors += vdev.WriteErrors
			pool.TotalChecksumErrors += vdev.ChecksumErrors
			if len(vdev.Children) > 0 {
				addErrors(vdev.Children)
			}
		}
	}

	addErrors(pool.Vdevs)
}

// zpool status "scan:" line patterns. Examples:
//
//	scan: scrub repaired 0B in 00:10:30 with 0 errors on Sun Jan  5 00:34:31 2026
//	scan: scrub repaired 0B in 1 days 00:12:08 with 0 errors on Mon Jan 12 00:36:38 2026
//	scan: scrub in progress since Sun Jan  5 00:24:01 2026
//	scan: scrub canceled on Sun Jan  5 00:30:00 2026
//	scan: resilver repaired 1.5K in 00:05:30 with 0 errors on Tue Jan  6 12:00:00 2026
//	scan: resilver in progress since Tue Jan  6 11:54:30 2026
//	scan: none requested
var (
	zfsScanInProgress = regexp.MustCompile(`scan:\s+(?:scrub|resilver) in progress since (.+)`)
	zfsScanFinished   = regexp.MustCompile(`scan:\s+(?:scrub|resilver) repaired (\S+) in (.+?) with (\d+) errors on (.+)`)
	zfsScanCanceled   = regexp.MustCompile(`scan:\s+(?:scrub|resilver) canceled on (.+)`)
	zfsScanProgress   = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*%\s+done`)
)

// parseScrubStatus parses scrub information from zpool status output
func (d *Detect) parseScrubStatus(pool *models.ZFSPool, output string) {
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		d.parseZFSScanLine(pool, scanner.Text())
	}
}

// parseZFSScanLine applies a single "scan:" status line to the pool's scrub fields.
func (d *Detect) parseZFSScanLine(pool *models.ZFSPool, line string) {
	if matches := zfsScanInProgress.FindStringSubmatch(line); matches != nil {
		pool.ScrubState = models.ZFSScrubStateScanning
		if t, err := d.parseZFSDate(matches[1]); err == nil {
			pool.ScrubStartTime = &t
		}
		return
	}

	if matches := zfsScanFinished.FindStringSubmatch(line); matches != nil {
		pool.ScrubState = models.ZFSScrubStateFinished
		pool.ScrubIssuedBytes = parseZFSBytes(matches[1])
		pool.ScrubErrorsCount, _ = strconv.ParseInt(matches[3], 10, 64)
		if t, err := d.parseZFSDate(matches[4]); err == nil {
			pool.ScrubEndTime = &t
		}
		pool.ScrubPercentComplete = 100.0
		return
	}

	if matches := zfsScanCanceled.FindStringSubmatch(line); matches != nil {
		pool.ScrubState = models.ZFSScrubStateCanceled
		if t, err := d.parseZFSDate(matches[1]); err == nil {
			pool.ScrubEndTime = &t
		}
		return
	}

	// Parse progress percentage if scanning
	if pool.ScrubState == models.ZFSScrubStateScanning {
		if matches := zfsScanProgress.FindStringSubmatch(line); matches != nil {
			pool.ScrubPercentComplete, _ = strconv.ParseFloat(matches[1], 64)
		}
	}
}

// parseZFSBytes parses a ZFS human-readable byte string like "0B", "1.5K", "2.3M", "4.7G", "1.2T"
// into a byte count. Returns 0 if parsing fails.
func parseZFSBytes(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "0" || s == "0B" {
		return 0
	}

	multipliers := map[byte]int64{
		'B': 1,
		'K': 1024,
		'M': 1024 * 1024,
		'G': 1024 * 1024 * 1024,
		'T': 1024 * 1024 * 1024 * 1024,
		'P': 1024 * 1024 * 1024 * 1024 * 1024,
		'E': 1024 * 1024 * 1024 * 1024 * 1024 * 1024,
	}

	suffix := s[len(s)-1]
	mult, ok := multipliers[suffix]
	if !ok {
		val, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return val
	}

	numStr := s[:len(s)-1]
	val, err := strconv.ParseFloat(numStr, 64)
	if err != nil {
		return 0
	}
	return int64(val * float64(mult))
}

// parseZFSDate parses a date string from ZFS output. zpool status prints scrub and
// resilver times in the host's local time with no zone, so they are read in time.Local.
func (d *Detect) parseZFSDate(dateStr string) (time.Time, error) {
	// ZFS uses format like: "Sun Jan  5 00:34:31 2026"
	layouts := []string{
		"Mon Jan  2 15:04:05 2006",
		"Mon Jan 2 15:04:05 2006",
		time.ANSIC,
		time.UnixDate,
	}

	dateStr = strings.TrimSpace(dateStr)

	for _, layout := range layouts {
		if t, err := time.ParseInLocation(layout, dateStr, time.Local); err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unable to parse date: %s", dateStr)
}
