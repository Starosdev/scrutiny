package emmc

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"golang.org/x/sys/unix"
)

// mmcIocCmd mirrors struct mmc_ioc_cmd in linux/mmc/ioctl.h.
type mmcIocCmd struct {
	writeFlag      int32
	isACmd         int32
	opcode         uint32
	arg            uint32
	response       [4]uint32
	flags          uint32
	blockSize      uint32
	blocks         uint32
	postsleepMinUS uint32
	postsleepMaxUS uint32
	dataTimeoutNS  uint32
	cmdTimeoutMS   uint32
	_              uint32
	dataPtr        uint64
}

const (
	// MMC_IOC_CMD: _IOWR(MMC_BLOCK_MAJOR, 0, struct mmc_ioc_cmd)
	mmcIocCmdRequest = 3<<30 | unsafe.Sizeof(mmcIocCmd{})<<16 | 179<<8

	// SEND_EXT_CSD reads the register. It changes nothing on the chip.
	mmcSendExtCSD = 8

	// MMC_RSP_SPI_R1 | MMC_RSP_R1 | MMC_CMD_ADTC in linux/mmc/core.h
	mmcReadFlags = 1<<7 | 1<<0 | 1<<2 | 1<<4 | 1<<5
)

// ReadHealth asks the chip behind a device node, such as /dev/mmcblk0, for its current health.
func ReadHealth(path string) (collector.EmmcHealth, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return collector.EmmcHealth{}, fmt.Errorf("cannot open %s (%w): pass the device to the container, for example with --device=%s", path, err, path)
		}
		return collector.EmmcHealth{}, fmt.Errorf("cannot open %s: %w", path, err)
	}
	defer unix.Close(fd)

	register := make([]byte, extCSDSize)
	var pinner runtime.Pinner
	pinner.Pin(&register[0])
	defer pinner.Unpin()

	command := mmcIocCmd{
		opcode:    mmcSendExtCSD,
		flags:     mmcReadFlags,
		blockSize: extCSDSize,
		blocks:    1,
		dataPtr:   uint64(uintptr(unsafe.Pointer(&register[0]))),
	}
	if _, _, errno := unix.Syscall(unix.SYS_IOCTL, uintptr(fd), mmcIocCmdRequest, uintptr(unsafe.Pointer(&command))); errno != 0 {
		if errors.Is(errno, os.ErrPermission) {
			return collector.EmmcHealth{}, fmt.Errorf("the kernel refused to read the health of %s (%w): the container needs the SYS_RAWIO capability", path, errno)
		}
		return collector.EmmcHealth{}, fmt.Errorf("cannot read the health of %s: %w", path, errno)
	}
	return parseHealth(register)
}
