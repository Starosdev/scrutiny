package performance

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/analogj/scrutiny/collector/pkg/mounts"
	"github.com/stretchr/testify/require"
)

func TestIsMountEntrySuitable(t *testing.T) {
	tests := []struct {
		name       string
		entry      mounts.Entry
		suitable   bool
		wantReason string
	}{
		{
			name:     "writable real filesystem",
			entry:    mounts.Entry{MountPoint: "/data", FSType: "ext4", Options: "rw,relatime"},
			suitable: true,
		},
		{
			name:       "devtmpfs is not a real filesystem",
			entry:      mounts.Entry{MountPoint: "/dev", FSType: "devtmpfs", Options: "rw,nosuid"},
			wantReason: "not mounted as a real filesystem",
		},
		{
			name:       "tmpfs is not a real filesystem",
			entry:      mounts.Entry{MountPoint: "/run", FSType: "tmpfs", Options: "rw,nosuid"},
			wantReason: "not mounted as a real filesystem",
		},
		{
			name:       "container overlay is not host storage",
			entry:      mounts.Entry{MountPoint: "/", FSType: "overlay", Options: "rw,relatime"},
			wantReason: "not mounted as a real filesystem",
		},
		{
			name:       "container runtime file bind is not host storage",
			entry:      mounts.Entry{MountPoint: "/etc/resolv.conf", FSType: "ext4", Options: "rw,relatime"},
			wantReason: "container runtime mount",
		},
		{
			name:       "scrutiny config volume is not a benchmark target",
			entry:      mounts.Entry{MountPoint: "/opt/scrutiny/config", FSType: "ext4", Options: "rw,relatime"},
			wantReason: "container runtime mount",
		},
		{
			// Only the capacity collector skips zfs, because the dedicated zfs
			// collector reports those pools. A dataset is a real filesystem and
			// a benchmark can write a test file to it.
			name:     "zfs dataset is a benchmark target",
			entry:    mounts.Entry{MountPoint: "/tank/data", FSType: "zfs", Options: "rw,noatime"},
			suitable: true,
		},
		{
			name:       "read-only mount cannot hold a test file",
			entry:      mounts.Entry{MountPoint: "/mnt/disk1", FSType: "xfs", Options: "ro,noatime"},
			wantReason: "mounted read-only",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			suitable, reason := isMountEntrySuitable(test.entry)
			require.Equal(t, test.suitable, suitable)
			if test.wantReason == "" {
				require.Empty(t, reason)
				return
			}
			require.Contains(t, reason, test.wantReason)
		})
	}
}

func TestIsMountPointSuitable_RejectsNonDirectory(t *testing.T) {
	// Defence in depth behind the exclusion list: a file can never hold the
	// test file, whatever the mount table says.
	file := t.TempDir() + "/not-a-directory"
	require.NoError(t, os.WriteFile(file, []byte("x"), 0o600))

	suitable, reason := isMountPointSuitable(file, 1)
	require.False(t, suitable)
	require.Contains(t, reason, "not a directory")
}

func TestIsMountPointSuitable_RejectsMissingPath(t *testing.T) {
	suitable, reason := isMountPointSuitable(t.TempDir()+"/absent", 1)
	require.False(t, suitable)
	require.Contains(t, reason, "could not inspect")
}

// TestSpaceRejection covers the headroom rule directly. It takes no filesystem,
// so unlike the integration test below it runs on every runner: the mount entry
// checks reject a tmpfs before isMountPointSuitable reaches the space check, and
// CI runners put the temporary directory on tmpfs.
func TestSpaceRejection(t *testing.T) {
	const headroom = uint64(spaceHeadroomBytes)

	// Exactly enough, and one byte short of enough.
	require.Empty(t, spaceRejection(headroom+10, 10))
	require.NotEmpty(t, spaceRejection(headroom+9, 10))

	// An empty filesystem cannot hold even a zero-byte test file, because the
	// headroom is required on top of it.
	require.NotEmpty(t, spaceRejection(0, 0))
	require.Empty(t, spaceRejection(headroom, 0))

	// The rejection has to name both the shortfall and the headroom, because
	// that is what tells an operator the free space is not the whole budget.
	// The required figure is asserted numerically: it has to be the test file
	// plus the headroom, not the test file alone, or the message implies the
	// free space is the entire budget.
	const requested = uint64(1) << 60
	reason := spaceRejection(1024, requested)
	require.Contains(t, reason, "insufficient space")
	require.Contains(t, reason, "1024 bytes available")
	require.Contains(t, reason, fmt.Sprintf("%d bytes required", requested+headroom))
	require.Contains(t, reason, fmt.Sprintf("plus %d bytes headroom", headroom))
}

func TestIsMountPointSuitable_RequiresHeadroomAboveTestFile(t *testing.T) {
	dir := t.TempDir()

	// Confirm isMountPointSuitable actually consults the space rule. Some CI
	// runners put the temporary directory on a tmpfs, which the mount entry
	// checks reject first, and that is an environment difference rather than a
	// failure of the rule; TestSpaceRejection covers the rule itself. An
	// "insufficient space" rejection is not a reason to skip, because reaching
	// it means the space check ran.
	if suitable, reason := isMountPointSuitable(dir, 1); !suitable && !strings.Contains(reason, "insufficient space") {
		t.Skipf("temporary directory %s is not a benchmark target: %s", dir, reason)
	}

	// No filesystem has this much free, so the rejection must name the
	// headroom the check adds on top of the test file size.
	suitable, reason := isMountPointSuitable(dir, 1<<60)
	require.False(t, suitable)
	require.Contains(t, reason, "insufficient space")
	require.Contains(t, reason, "headroom")
}
