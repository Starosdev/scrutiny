package thresholds

// IDs of the health values an eMMC chip reports (JEDEC JESD84-B51, section 7.4).
const (
	EmmcLifeTimeA  = "life_time_a"
	EmmcLifeTimeB  = "life_time_b"
	EmmcPreEOLInfo = "pre_eol_info"
)

const emmcLifeTimeSteps = " The chip reports 10% steps, stored as 1 (0-10% used) to 10 (90-100% used) and 11 (past the estimated life). Scrutiny warns at 10 and fails at 11."

// EmmcMetadata describes the eMMC health values. They have the same shape as NVMe attributes.
var EmmcMetadata = map[string]NvmeAttributeMetadata{
	EmmcLifeTimeA: {
		ID:          EmmcLifeTimeA,
		DisplayName: "Life Used, Memory Type A",
		Ideal:       "low",
		Critical:    true,
		Description: "The manufacturer's estimate of how much of the life of the chip's type A memory is used, based on write and erase cycles. Which memory is type A depends on the manufacturer." + emmcLifeTimeSteps,
	},
	EmmcLifeTimeB: {
		ID:          EmmcLifeTimeB,
		DisplayName: "Life Used, Memory Type B",
		Ideal:       "low",
		Critical:    true,
		Description: "The manufacturer's estimate of how much of the life of the chip's type B memory is used, based on write and erase cycles. Which memory is type B depends on the manufacturer." + emmcLifeTimeSteps,
	},
	EmmcPreEOLInfo: {
		ID:          EmmcPreEOLInfo,
		DisplayName: "Reserved Blocks",
		Ideal:       "low",
		Critical:    true,
		Description: "The chip's own warning about the spare blocks that replace worn blocks (pre-EOL information). It is stored as 1 (normal), 2 (warning, 80% of the reserved blocks are used) or 3 (urgent, 90% are used). Scrutiny warns at 2 and fails at 3.",
	},
}
