package mounts

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/analogj/scrutiny/collector/pkg/blockdev"
	"golang.org/x/sys/unix"
)

const sysDevBlock = "/sys/dev/block"

// DeviceMounts returns all mounts of the device first, then its partitions,
// preserving mountinfo order in each group. The caller decides suitability.
func DeviceMounts(devicePath string) ([]string, error) {
	id, err := deviceID(devicePath, blockdev.SysBlock)
	if err != nil {
		return nil, err
	}
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return nil, err
	}
	defer f.Close()

	return deviceMounts(f, id, filepath.Join(sysDevBlock, id), blockdev.SysBlock)
}

var deviceNumber = regexp.MustCompile(`^[0-9]+:[0-9]+$`)

func readDeviceID(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "dev"))
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(data))
	if !deviceNumber.MatchString(id) {
		return "", fmt.Errorf("invalid device number in %s/dev", dir)
	}
	return id, nil
}

func deviceID(path, sysBlock string) (string, error) {
	var stat unix.Stat_t
	err := unix.Stat(path, &stat)
	if err == nil {
		if stat.Mode&unix.S_IFMT != unix.S_IFBLK {
			return "", fmt.Errorf("%s is not a block device", path)
		}
		return fmt.Sprintf("%d:%d", unix.Major(stat.Rdev), unix.Minor(stat.Rdev)), nil
	}
	// A container may omit the node. Only a flat kernel name can be
	// looked up in sysfs without following a /dev symlink.
	name, ok := strings.CutPrefix(path, blockdev.DevRoot+"/")
	if !os.IsNotExist(err) || !ok || !filepath.IsLocal(name) || name == "." || strings.Contains(name, "/") {
		return "", fmt.Errorf("stat %s: %w", path, err)
	}
	return readDeviceID(filepath.Join(sysBlock, name))
}

func partitionIDs(dir string) (map[string]bool, error) {
	// Only immediate children with a partition attribute belong here.
	// Following holders or slaves would attribute a volume to its members.
	partitions := make(map[string]bool)
	children, readErr := os.ReadDir(dir)
	if readErr != nil && !os.IsNotExist(readErr) {
		return nil, readErr
	}
	for _, child := range children {
		if !child.IsDir() {
			continue
		}
		path := filepath.Join(dir, child.Name())
		if _, err := os.Stat(filepath.Join(path, "partition")); err != nil {
			continue
		}
		partID, err := readDeviceID(path)
		if err != nil {
			return nil, err
		}
		partitions[partID] = true
	}

	return partitions, nil
}

func deviceMounts(r io.Reader, id, dir, sysBlock string) ([]string, error) {
	partitions, err := partitionIDs(dir)
	if err != nil {
		return nil, err
	}
	var direct, parts []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		before, after, ok := strings.Cut(scanner.Text(), " - ")
		fields := strings.Fields(before)
		if !ok || len(fields) < 6 {
			continue
		}
		mountedID := fields[2]
		// Btrfs gives subvolumes anonymous device numbers. Resolve only
		// the reported member, even when its node is absent in a container.
		if strings.HasPrefix(mountedID, "0:") && strings.HasPrefix(after, "btrfs ") {
			fs := strings.Fields(after)
			if len(fs) < 2 {
				continue
			}
			mountedID, err = deviceID(Unescape(fs[1]), sysBlock)
			if err != nil {
				continue
			}
		}
		switch {
		case mountedID == id:
			direct = append(direct, Unescape(fields[4]))
		case partitions[mountedID]:
			parts = append(parts, Unescape(fields[4]))
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return append(direct, parts...), nil
}
