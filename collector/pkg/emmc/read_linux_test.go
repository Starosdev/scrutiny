package emmc

import (
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
)

// The kernel checks the struct size through the request number, so a wrong layout never works.
func TestCommandMatchesKernelLayout(t *testing.T) {
	require.Equal(t, uintptr(72), unsafe.Sizeof(mmcIocCmd{}))
	require.Equal(t, uintptr(64), unsafe.Offsetof(mmcIocCmd{}.dataPtr))
	require.Equal(t, uintptr(0xC048B300), uintptr(mmcIocCmdRequest))
}

func TestReadHealthRejectsOtherFiles(t *testing.T) {
	_, err := ReadHealth("/dev/null")
	require.Error(t, err)
	_, err = ReadHealth("/dev/does-not-exist")
	require.ErrorContains(t, err, "cannot open")
}
