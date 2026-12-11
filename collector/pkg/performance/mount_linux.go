package performance

import (
	"fmt"
	"os"
	"syscall"

	"github.com/analogj/scrutiny/collector/pkg/mounts"
)

// spaceHeadroomBytes is kept free above the benchmark test file, so filling a
// filesystem to zero available bytes is never a possible outcome of a benchmark.
const spaceHeadroomBytes = 64 * 1024 * 1024

// isMountPointSuitable checks whether a mount point is appropriate for benchmarking.
// It rejects a path that is not a directory, a pseudo-filesystem or container
// runtime mount, a read-only mount, and a filesystem without room for the test
// file. A mount table that cannot be read is also a rejection: the alternative is
// writing to a filesystem whose properties are unknown.
func isMountPointSuitable(mountPoint string, requiredBytes uint64) (bool, string) {
	info, err := os.Stat(mountPoint)
	if err != nil {
		return false, fmt.Sprintf("could not inspect %s: %v", mountPoint, err)
	}
	if !info.IsDir() {
		return false, fmt.Sprintf("%s is not a directory (benchmark test file cannot be created inside it)", mountPoint)
	}

	entries, err := mounts.Load()
	if err != nil {
		return false, fmt.Sprintf("could not read %s: %v", mounts.ProcMounts, err)
	}
	entry, found := mounts.FindForPath(entries, mountPoint)
	if !found {
		return false, fmt.Sprintf("no mount point in %s owns %s", mounts.ProcMounts, mountPoint)
	}
	if suitable, reason := isMountEntrySuitable(entry); !suitable {
		return false, reason
	}

	var stat syscall.Statfs_t
	if err := syscall.Statfs(mountPoint, &stat); err != nil {
		return false, fmt.Sprintf("could not check available space: %v", err)
	}
	bsize := stat.Bsize
	if bsize <= 0 {
		return false, fmt.Sprintf("unexpected block size %d for mount point %s", bsize, mountPoint)
	}
	availableBytes := stat.Bavail * uint64(bsize)
	if reason := spaceRejection(availableBytes, requiredBytes); reason != "" {
		return false, reason
	}

	return true, ""
}

// spaceRejection reports why a mount point with availableBytes free cannot hold
// a benchmark test file of requiredBytes, or "" when it can. It is separate from
// isMountPointSuitable so the headroom rule can be tested without a filesystem
// of a particular type: the mount entry checks above reject a tmpfs before
// reaching this point, and CI runners put the temporary directory on tmpfs.
func spaceRejection(availableBytes, requiredBytes uint64) string {
	neededBytes := requiredBytes + spaceHeadroomBytes
	if availableBytes >= neededBytes {
		return ""
	}

	return fmt.Sprintf("insufficient space: %d bytes available, %d bytes required (test file plus %d bytes headroom)",
		availableBytes, neededBytes, uint64(spaceHeadroomBytes))
}

// isMountEntrySuitable rejects mounts that cannot hold a benchmark test file:
// pseudo-filesystems and container runtime mounts, which are not host storage,
// and read-only mounts, where the write tests cannot create their test file.
func isMountEntrySuitable(entry mounts.Entry) (bool, string) {
	if mounts.PseudoFSType(entry.FSType) {
		return false, fmt.Sprintf("filesystem type is %s (device not mounted as a real filesystem)", entry.FSType)
	}
	if mounts.ExcludedMountPoint(entry.MountPoint) {
		return false, fmt.Sprintf("%s is a container runtime mount, not host storage", entry.MountPoint)
	}
	if entry.ReadOnly() {
		return false, fmt.Sprintf("%s is mounted read-only (benchmark test file cannot be created)", entry.MountPoint)
	}
	return true, ""
}

func deviceMountCandidates(devicePath string) ([]string, error) {
	return mounts.DeviceMounts(devicePath)
}
