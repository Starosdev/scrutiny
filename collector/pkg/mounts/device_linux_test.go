package mounts

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"
)

func TestDeviceMounts(t *testing.T) {
	// Only sysfs knows the partitions. Neither their names nor their
	// numbers can be derived from the parent device number.
	sysBlock := t.TempDir()
	disk := filepath.Join(sysBlock, "md1")
	for name, id := range map[string]string{"md1p1": "259:0", "other": "259:4097", "holders": "252:1"} {
		dir := filepath.Join(disk, name)
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "dev"), []byte(id+"\n"), 0o600))
		if name != "holders" {
			require.NoError(t, os.WriteFile(filepath.Join(dir, "partition"), []byte("1\n"), 0o600))
		}
	}

	const table = `20 1 259:0 / /mnt/disk1 rw shared:1 - xfs /dev/disk/by-uuid/abc rw
21 1 259:4097 / /mnt/my\040disk rw - ext4 /dev/disk/by-id/xyz rw
22 1 9:1 / /mnt/readonly ro - xfs /dev/md1 ro
23 1 259:0 /hosts /etc/hosts rw - xfs /dev/md1p1 rw
24 1 9:1 / /mnt/whole rw - xfs /dev/root rw
25 1 9:11 / /unrelated rw - xfs /dev/md1 rw
26 1 252:1 / /volume rw - ext4 /dev/mapper/vg-lv rw
27 1 8:2 / / rw - ext4 rootfs rw
28 1 9:1 / /truncated
`
	for _, tc := range []struct {
		id   string
		want []string
	}{
		{"9:1", []string{"/mnt/readonly", "/mnt/whole", "/mnt/disk1", "/mnt/my disk", "/etc/hosts"}},
		{"259:0", []string{"/mnt/disk1", "/etc/hosts"}},
		{"252:1", []string{"/volume"}},
		{"8:2", []string{"/"}},
		{"8:0", nil},
	} {
		t.Run(tc.id, func(t *testing.T) {
			dir := filepath.Join(sysBlock, tc.id)
			if tc.id == "9:1" {
				dir = disk
			}
			got, err := deviceMounts(strings.NewReader(table), tc.id, dir, sysBlock)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestDeviceMountsBtrfs(t *testing.T) {
	sysBlock := t.TempDir()
	member := filepath.Join(sysBlock, "scrutiny-missing-member")
	require.NoError(t, os.Mkdir(member, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(member, "dev"), []byte("8:17\n"), 0o600))
	const table = "20 1 0:25 / /pool rw - btrfs /dev/scrutiny-missing-member rw\n"
	got, err := deviceMounts(strings.NewReader(table), "8:17", member, sysBlock)
	require.NoError(t, err)
	require.Equal(t, []string{"/pool"}, got)
	got, err = deviceMounts(strings.NewReader(table), "8:33", member, sysBlock)
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestDeviceMountsErrors(t *testing.T) {
	dir := t.TempDir()
	_, err := DeviceMounts("/dev/null")
	require.ErrorContains(t, err, "not a block device")
	_, err = deviceID("/dev/mapper/scrutiny-missing", dir)
	require.Error(t, err)

	r := io.MultiReader(strings.NewReader("20 1 8:0 / /data rw - ext4 /dev/root rw\n"), iotest.ErrReader(io.ErrUnexpectedEOF))
	got, err := deviceMounts(r, "8:0", dir, dir)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
	require.Empty(t, got)

	require.NoError(t, os.WriteFile(filepath.Join(dir, "dev"), []byte("../bad"), 0o600))
	_, err = readDeviceID(dir)
	require.Error(t, err)
}
