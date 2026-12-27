package detect

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSysfsBlockName(t *testing.T) {
	sysRoot := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(sysRoot, "dev/block"), 0o750))
	for number, name := range map[string]string{"259:0": "nvme0n1", "259:1": "nvme1n1"} {
		require.NoError(t, os.MkdirAll(filepath.Join(sysRoot, "class/block", name), 0o750))
		require.NoError(t, os.Symlink("../../devices/pci/nvme/"+name, filepath.Join(sysRoot, "dev/block", number)))
	}

	require.Equal(t, "nvme0n1", sysfsBlockName(sysRoot, "nvme0n1", 259, 0), "same name on the host")
	require.Equal(t, "nvme1n1", sysfsBlockName(sysRoot, "nvme0n1", 259, 1), "the container calls the host's nvme1n1 nvme0n1")
	require.Equal(t, "nvme0n1", sysfsBlockName(sysRoot, "nvme0n1", 8, 0), "unknown device number")
	require.Equal(t, "disk/by-id/nvme-x", sysfsBlockName(sysRoot, "disk/by-id/nvme-x", 259, 1), "a path keeps its current identity")
}

func TestKernelBlockName_NotABlockDevice(t *testing.T) {
	require.Equal(t, "null", kernelBlockName("null"))
	require.Equal(t, "does-not-exist", kernelBlockName("does-not-exist"))
}
