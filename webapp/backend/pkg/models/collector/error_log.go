package collector

import (
	"fmt"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
)

// Sources of an error log. ATA drives keep two logs with separate counters.
const (
	ErrorLogSourceAtaExtended = "ata_extended"
	ErrorLogSourceAtaSummary  = "ata_summary"
	ErrorLogSourceNvme        = "nvme"
)

// AtaSmartErrorLog holds the ATA error log. smartctl --xall reports the extended log and falls
// back to the summary log on drives without it; smartctl --all reports only the summary log.
type AtaSmartErrorLog struct {
	Extended AtaSmartErrorLogTable `json:"extended"`
	Summary  AtaSmartErrorLogTable `json:"summary"`
}

type AtaSmartErrorLogTable struct {
	// Count is nil when smartctl could not read the log.
	Count *int64                   `json:"count"`
	Table []*AtaSmartErrorLogEntry `json:"table"`
}

type AtaSmartErrorLogEntry struct {
	// LifetimeHours is a 16-bit counter that wraps.
	LifetimeHours       *int   `json:"lifetime_hours"`
	ErrorDescription    string `json:"error_description"`
	ErrorNumber         int64  `json:"error_number"`
	CompletionRegisters struct {
		Error  int `json:"error"`
		Status int `json:"status"`
	} `json:"completion_registers"`
}

type NvmeErrorInformationLog struct {
	// A slot the controller left unused is null.
	Table []*NvmeErrorInformationLogEntry `json:"table"`
}

type NvmeErrorInformationLogEntry struct {
	StatusField struct {
		String string `json:"string"`
	} `json:"status_field"`
	Lba struct {
		Value uint64 `json:"value"`
	} `json:"lba"`
	ErrorCount uint64 `json:"error_count"`
}

// ErrorLog is the drive's own error log in one shape for ATA and NVMe, newest entry first.
type ErrorLog struct {
	Source  string
	Entries []ErrorLogEntry
	Count   int64
}

type ErrorLogEntry struct {
	// LifetimeHours is nil on NVMe, which does not record when an error happened.
	LifetimeHours *int
	Description   string
	Number        int64
}

// ErrorLog returns the error log of an ATA or NVMe drive, or nil when the upload has none.
func (s *SmartInfo) ErrorLog() *ErrorLog {
	switch s.Device.Protocol {
	case pkg.DeviceProtocolAta:
		if s.AtaSmartErrorLog.Extended.Count != nil {
			return s.AtaSmartErrorLog.Extended.errorLog(ErrorLogSourceAtaExtended)
		}
		if s.AtaSmartErrorLog.Summary.Count != nil {
			return s.AtaSmartErrorLog.Summary.errorLog(ErrorLogSourceAtaSummary)
		}
	case pkg.DeviceProtocolNvme:
		if s.NvmeHealthReported {
			return &ErrorLog{
				Source:  ErrorLogSourceNvme,
				Count:   s.NvmeSmartHealthInformationLog.NumErrLogEntries,
				Entries: s.NvmeErrorInformationLog.entries(),
			}
		}
	}
	return nil
}

func (t *AtaSmartErrorLogTable) errorLog(source string) *ErrorLog {
	log := &ErrorLog{Source: source, Count: *t.Count}
	for _, entry := range t.Table {
		// smartctl reports only a number for a log slot that holds no error.
		if entry == nil || entry.LifetimeHours == nil {
			continue
		}
		// The description carries the full LBA. The summary log's register holds only part of it.
		description := entry.ErrorDescription
		if description == "" {
			description = fmt.Sprintf("Error register 0x%02x, status register 0x%02x", entry.CompletionRegisters.Error, entry.CompletionRegisters.Status)
		}
		log.Entries = append(log.Entries, ErrorLogEntry{Number: entry.ErrorNumber, Description: description, LifetimeHours: entry.LifetimeHours})
	}
	return log
}

func (l *NvmeErrorInformationLog) entries() []ErrorLogEntry {
	var entries []ErrorLogEntry
	for _, entry := range l.Table {
		if entry == nil {
			continue
		}
		description := entry.StatusField.String
		if description == "" {
			description = "No status reported"
		}
		// Commands that address no block report LBA 0.
		if entry.Lba.Value > 0 {
			description += fmt.Sprintf(" at LBA = %d", entry.Lba.Value)
		}
		number := int64(entry.ErrorCount) //nolint:gosec // a running count, nowhere near the int64 limit
		entries = append(entries, ErrorLogEntry{Number: number, Description: description})
	}
	return entries
}
