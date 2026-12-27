package collector

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func hours(value int) *int { return &value }

func TestSmartInfoErrorLog(t *testing.T) {
	for name, test := range map[string]struct {
		want    *ErrorLog
		payload string
	}{
		"ATA extended log, as --xall reports it": {
			payload: `{"device":{"protocol":"ATA"},"ata_smart_error_log":{"extended":{"revision":1,"sectors":5,"count":342,"logged_count":20,"table":[
				{"error_number":342,"log_index":1,"lifetime_hours":41457,"completion_registers":{"error":64,"status":81,"count":0,"lba":12307581992},"error_description":"Error: WP at LBA = 0x2dd96cc28 = 12307581992"},
				{"error_number":341,"log_index":0},
				{"error_number":340,"log_index":3,"lifetime_hours":41440,"completion_registers":{"error":64,"status":81}}]}}}`,
			want: &ErrorLog{Source: ErrorLogSourceAtaExtended, Count: 342, Entries: []ErrorLogEntry{
				{Number: 342, LifetimeHours: hours(41457), Description: "Error: WP at LBA = 0x2dd96cc28 = 12307581992"},
				{Number: 340, LifetimeHours: hours(41440), Description: "Error register 0x40, status register 0x51"},
			}},
		},
		"ATA summary log, as --all reports it": {
			payload: `{"device":{"protocol":"ATA"},"ata_smart_error_log":{"summary":{"revision":1,"count":56,"logged_count":5,"table":[
				{"error_number":56,"lifetime_hours":61957,"completion_registers":{"error":16,"status":81,"lba":16087784},"error_description":"Error: IDNF at LBA = 0x06f57ae8 = 116751080"}]}}}`,
			want: &ErrorLog{Source: ErrorLogSourceAtaSummary, Count: 56, Entries: []ErrorLogEntry{
				{Number: 56, LifetimeHours: hours(61957), Description: "Error: IDNF at LBA = 0x06f57ae8 = 116751080"},
			}},
		},
		"ATA log without errors": {
			payload: `{"device":{"protocol":"ATA"},"ata_smart_error_log":{"extended":{"revision":1,"sectors":5,"count":0}}}`,
			want:    &ErrorLog{Source: ErrorLogSourceAtaExtended},
		},
		"ATA log smartctl could not read": {
			payload: `{"device":{"protocol":"ATA"},"ata_smart_error_log":{"extended":{"revision":1,"sectors":5}}}`,
		},
		"ATA drive without a log": {payload: `{"device":{"protocol":"ATA"}}`},
		"NVMe with entries and an unused slot": {
			payload: `{"device":{"protocol":"NVMe"},"nvme_smart_health_information_log":{"num_err_log_entries":844},"nvme_error_information_log":{"size":64,"read":16,"unread":48,"table":[
				{"error_count":844,"status_field":{"value":8194,"string":"Invalid Field in Command"},"lba":{"value":0}},
				null,
				{"error_count":843,"status_field":{"value":641,"string":"Unrecovered Read Error"},"lba":{"value":1234}},
				{"error_count":842}]}}`,
			want: &ErrorLog{Source: ErrorLogSourceNvme, Count: 844, Entries: []ErrorLogEntry{
				{Number: 844, Description: "Invalid Field in Command"},
				{Number: 843, Description: "Unrecovered Read Error at LBA = 1234"},
				{Number: 842, Description: "No status reported"},
			}},
		},
		"NVMe that counts errors but holds none": {
			payload: `{"device":{"protocol":"NVMe"},"nvme_smart_health_information_log":{"num_err_log_entries":299},"nvme_error_information_log":{"size":64,"read":16,"unread":0}}`,
			want:    &ErrorLog{Source: ErrorLogSourceNvme, Count: 299},
		},
		// Taking the missing count as 0 would show the next upload as a rise of the whole count.
		"NVMe without a health log": {
			payload: `{"device":{"protocol":"NVMe"},"nvme_error_information_log":{"size":64,"read":16,"unread":0}}`,
		},
		"SCSI": {payload: `{"device":{"protocol":"SCSI"},"scsi_error_counter_log":{"read":{"total_uncorrected_errors":3}}}`},
	} {
		t.Run(name, func(t *testing.T) {
			var info SmartInfo
			require.NoError(t, json.Unmarshal([]byte(test.payload), &info))
			require.Equal(t, test.want, info.ErrorLog())
		})
	}
}
