// Package emmc finds eMMC chips and reads the health values they report. smartctl has no
// eMMC support, so the collector asks the chip itself.
package emmc

import (
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
)

// DeviceType is the collector device type of an eMMC chip. It selects this package instead
// of smartctl when the chip is read.
const DeviceType = "mmc"

// Offsets in the 512 byte EXT_CSD register (JEDEC JESD84-B51, section 7.4).
const (
	extCSDSize     = 512
	extCSDRevision = 192
	extCSDPreEOL   = 267
	extCSDLifeA    = 268
	extCSDLifeB    = 269

	// The health bytes were added in revision 7 (eMMC 5.0) and are undefined before it.
	extCSDRevisionHealth = 7
)

// diskName matches the whole chip only. Its partitions (mmcblk0p1), boot areas (mmcblk0boot0)
// and RPMB are not separate chips, and the kernel refuses the health command on them.
var diskName = regexp.MustCompile(`^mmcblk\d+$`)

// readableText matches text in a firmware version. Four characters or more, because a shorter
// match is often chance.
var readableText = regexp.MustCompile(`[0-9A-Za-z.]{4,}`)

var errNoHealth = errors.New("the eMMC chip does not report health values")

// Card is the identity the kernel read from an eMMC chip.
type Card struct {
	Name     string // kernel name, such as mmcblk0
	Model    string
	Serial   string
	CID      string // the chip's full 128 bit identity register, in hexadecimal
	Firmware string
	Capacity int64
}

// Host locates sysfs and the device nodes. The zero value is the running system.
type Host struct {
	SysBlock string
	Dev      string
}

func (h Host) sysBlock() string {
	if h.SysBlock == "" {
		return "/sys/block"
	}
	return h.SysBlock
}

func (h Host) dev() string {
	if h.Dev == "" {
		return "/dev"
	}
	return h.Dev
}

// Cards lists the eMMC chips that report health and have a device node here. A container
// sees every chip of the host in sysfs, but only the nodes that were passed to it.
func (h Host) Cards() []Card {
	entries, err := os.ReadDir(h.sysBlock())
	if err != nil {
		return nil // not Linux, or no sysfs
	}
	cards := []Card{}
	for _, entry := range entries {
		if card, ok := h.Card(entry.Name()); ok {
			cards = append(cards, card)
		}
	}
	sort.Slice(cards, func(i, j int) bool { return cards[i].Name < cards[j].Name })
	return cards
}

// Card describes one eMMC chip. It reports false for anything else: an SD card, a partition,
// a chip that reports no health, or a chip whose device node is missing.
func (h Host) Card(name string) (Card, bool) {
	if !diskName.MatchString(name) || h.attribute(name, "device/type") != "MMC" {
		return Card{}, false
	}
	if _, err := os.Stat(filepath.Join(h.dev(), name)); err != nil {
		return Card{}, false
	}
	// The kernel fills these in once, when it finds the chip, so they show whether the chip
	// reports health but can be months old. ReadHealth gets the current values.
	if !hasReading(h.attribute(name, "device/life_time")) && !hasReading(h.attribute(name, "device/pre_eol_info")) {
		return Card{}, false
	}
	sectors, _ := strconv.ParseInt(h.attribute(name, "size"), 10, 64)
	return Card{
		Name:     name,
		Model:    h.attribute(name, "device/name"),
		Serial:   h.attribute(name, "device/serial"),
		CID:      strings.ToLower(h.attribute(name, "device/cid")),
		Firmware: firmwareVersion(h.attribute(name, "device/fwrev")),
		Capacity: sectors * 512, // sysfs counts 512 byte sectors whatever the block size is
	}, true
}

func (h Host) attribute(name, attribute string) string {
	value, err := os.ReadFile(filepath.Join(h.sysBlock(), name, attribute))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(value))
}

// firmwareVersion puts the readable part of a firmware version before the raw value. The kernel
// prints the version as hexadecimal bytes, and some makers store text in them.
func firmwareVersion(raw string) string {
	version, err := hex.DecodeString(strings.TrimPrefix(raw, "0x"))
	if err != nil {
		return raw // kernels print a version older than eMMC 5.0 as a number, such as 0x6
	}
	if text := readableText.Find(version); text != nil {
		return string(text) + " (" + raw + ")"
	}
	return raw
}

// hasReading reports whether a sysfs value such as "0x01 0x00" has a part that is not zero,
// which the standard defines as "not defined".
func hasReading(value string) bool {
	for _, part := range strings.Fields(value) {
		if n, err := strconv.ParseUint(part, 0, 8); err == nil && n != 0 {
			return true
		}
	}
	return false
}

// parseHealth extracts the health values from an EXT_CSD register.
func parseHealth(register []byte) (collector.EmmcHealth, error) {
	if len(register) != extCSDSize || register[extCSDRevision] < extCSDRevisionHealth {
		return collector.EmmcHealth{}, errNoHealth
	}
	health := collector.EmmcHealth{
		LifeTimeA:  int64(register[extCSDLifeA]),
		LifeTimeB:  int64(register[extCSDLifeB]),
		PreEOLInfo: int64(register[extCSDPreEOL]),
	}
	if health == (collector.EmmcHealth{}) {
		return collector.EmmcHealth{}, errNoHealth
	}
	return health, nil
}
