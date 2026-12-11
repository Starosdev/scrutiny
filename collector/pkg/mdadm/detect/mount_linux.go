//go:build linux
// +build linux

package detect

import (
	"fmt"
	"syscall"

	"github.com/analogj/scrutiny/collector/pkg/mounts"
)

func (d *Detect) getMountUsage(devicePath string) (int64, error) {
	points, err := mounts.DeviceMounts(devicePath)
	if err != nil {
		return 0, err
	}
	if len(points) == 0 {
		return 0, fmt.Errorf("no mount point found in container for RAID device or partitions")
	}

	mountPoint := points[0]
	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountPoint, &stat); err != nil {
		return 0, fmt.Errorf("statfs(%s): %w", mountPoint, err)
	}

	usedBlocks := stat.Blocks - stat.Bfree
	return int64(usedBlocks) * int64(stat.Bsize), nil //nolint:gosec // filesystem block counts fit in int64
}
