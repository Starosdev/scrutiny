package collector

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"github.com/analogj/scrutiny/webapp/backend/pkg/models/common"
)

type AtaSmartSelfTestLogEntry struct {
	Type struct {
		String string `json:"string"`
		Value  int    `json:"value"`
	} `json:"type"`
	Status struct {
		String string `json:"string"`
		Value  int    `json:"value"`
		Passed bool   `json:"passed"`
	} `json:"status"`
	LifetimeHours int `json:"lifetime_hours"`
}

type AtaSmartSelfTestLogTable struct {
	Table              []AtaSmartSelfTestLogEntry `json:"table"`
	Revision           int                        `json:"revision"`
	Sectors            int                        `json:"sectors,omitempty"`
	Count              int                        `json:"count"`
	ErrorCountTotal    int                        `json:"error_count_total"`
	ErrorCountOutdated int                        `json:"error_count_outdated"`
}

type AtaSmartSelfTestLog struct {
	Standard AtaSmartSelfTestLogTable `json:"standard"`
	Extended AtaSmartSelfTestLogTable `json:"extended"`
}

func (l *AtaSmartSelfTestLog) Entries() []AtaSmartSelfTestLogEntry {
	if len(l.Standard.Table) > 0 {
		return l.Standard.Table
	}
	return l.Extended.Table
}

// EmmcHealth holds the health values of an eMMC chip exactly as the chip reports them.
type EmmcHealth struct {
	LifeTimeA  int64 `json:"life_time_a"`
	LifeTimeB  int64 `json:"life_time_b"`
	PreEOLInfo int64 `json:"pre_eol_info"`
}

type SmartInfo struct {
	JSONFormatVersion []int `json:"json_format_version"`
	Smartctl          struct {
		Version      []int    `json:"version"`
		SvnRevision  string   `json:"svn_revision"`
		PlatformInfo string   `json:"platform_info"`
		BuildInfo    string   `json:"build_info"`
		Argv         []string `json:"argv"`
		ExitStatus   int      `json:"exit_status"`
		Messages     []struct {
			String   string `json:"string"`
			Severity string `json:"severity"`
		} `json:"messages"`
	} `json:"smartctl"`
	Device struct {
		Name     string `json:"name"`
		InfoName string `json:"info_name"`
		Type     string `json:"type"`
		Protocol string `json:"protocol"`
	} `json:"device"`
	ModelFamily  string `json:"model_family"`
	ModelName    string `json:"model_name"`
	SerialNumber string `json:"serial_number"`
	Wwn          struct {
		Naa uint64 `json:"naa"`
		Oui uint64 `json:"oui"`
		ID  uint64 `json:"id"`
	} `json:"wwn"`
	FirmwareVersion   string       `json:"firmware_version"`
	ScsiRevision      string       `json:"scsi_revision"`
	UserCapacity      UserCapacity `json:"user_capacity"`
	LogicalBlockSize  int          `json:"logical_block_size"`
	PhysicalBlockSize int          `json:"physical_block_size"`
	RotationRate      int          `json:"rotation_rate"`
	FormFactor        struct {
		AtaValue int    `json:"ata_value"`
		Name     string `json:"name"`
	} `json:"form_factor"`
	InSmartctlDatabase bool `json:"in_smartctl_database"`
	AtaVersion         struct {
		String     string `json:"string"`
		MajorValue int    `json:"major_value"`
		MinorValue int    `json:"minor_value"`
	} `json:"ata_version"`
	SataVersion struct {
		String string `json:"string"`
		Value  int    `json:"value"`
	} `json:"sata_version"`
	InterfaceSpeed struct {
		Max struct {
			SataValue      int    `json:"sata_value"`
			String         string `json:"string"`
			UnitsPerSecond int    `json:"units_per_second"`
			BitsPerUnit    int    `json:"bits_per_unit"`
		} `json:"max"`
		Current struct {
			SataValue      int    `json:"sata_value"`
			String         string `json:"string"`
			UnitsPerSecond int    `json:"units_per_second"`
			BitsPerUnit    int    `json:"bits_per_unit"`
		} `json:"current"`
	} `json:"interface_speed"`
	LocalTime struct {
		TimeT   int64  `json:"time_t"`
		Asctime string `json:"asctime"`
	} `json:"local_time"`
	SmartStatus struct {
		Passed bool `json:"passed"`
	} `json:"smart_status"`
	SmartSupport common.SmartSupport `json:"smart_support"`

	PowerOnTime struct {
		Hours int64 `json:"hours"`
	} `json:"power_on_time"`
	PowerCycleCount int64 `json:"power_cycle_count"`
	Temperature     struct {
		Current int64 `json:"current"`
	} `json:"temperature"`

	// ATA Protocol Specific Fields
	AtaSmartData struct {
		OfflineDataCollection struct {
			Status struct {
				Value  int    `json:"value"`
				String string `json:"string"`
				Passed bool   `json:"passed"`
			} `json:"status"`
			CompletionSeconds int `json:"completion_seconds"`
		} `json:"offline_data_collection"`
		SelfTest struct {
			Status struct {
				Value            int    `json:"value"`
				String           string `json:"string"`
				RemainingPercent int    `json:"remaining_percent"`
			} `json:"status"`
			PollingMinutes struct {
				Short    int `json:"short"`
				Extended int `json:"extended"`
			} `json:"polling_minutes"`
		} `json:"self_test"`
		Capabilities struct {
			Values                        []int `json:"values"`
			ExecOfflineImmediateSupported bool  `json:"exec_offline_immediate_supported"`
			OfflineIsAbortedUponNewCmd    bool  `json:"offline_is_aborted_upon_new_cmd"`
			OfflineSurfaceScanSupported   bool  `json:"offline_surface_scan_supported"`
			SelfTestsSupported            bool  `json:"self_tests_supported"`
			ConveyanceSelfTestSupported   bool  `json:"conveyance_self_test_supported"`
			SelectiveSelfTestSupported    bool  `json:"selective_self_test_supported"`
			AttributeAutosaveEnabled      bool  `json:"attribute_autosave_enabled"`
			ErrorLoggingSupported         bool  `json:"error_logging_supported"`
			GpLoggingSupported            bool  `json:"gp_logging_supported"`
		} `json:"capabilities"`
	} `json:"ata_smart_data"`
	AtaSctCapabilities struct {
		Value                         int  `json:"value"`
		ErrorRecoveryControlSupported bool `json:"error_recovery_control_supported"`
		FeatureControlSupported       bool `json:"feature_control_supported"`
		DataTableSupported            bool `json:"data_table_supported"`
	} `json:"ata_sct_capabilities"`
	AtaSctTemperatureHistory struct {
		Version                int   `json:"version"`
		SamplingPeriodMinutes  int64 `json:"sampling_period_minutes"`
		LoggingIntervalMinutes int64 `json:"logging_interval_minutes"`
		Temperature            struct {
			OpLimitMin int `json:"op_limit_min"`
			OpLimitMax int `json:"op_limit_max"`
			LimitMin   int `json:"limit_min"`
			LimitMax   int `json:"limit_max"`
		} `json:"temperature"`
		Size  int     `json:"size"`
		Index int     `json:"index"`
		Table []int64 `json:"table"`
	} `json:"ata_sct_temperature_history"`
	AtaSmartAttributes struct {
		Revision int                           `json:"revision"`
		Table    []AtaSmartAttributesTableItem `json:"table"`
	} `json:"ata_smart_attributes"`
	AtaSmartErrorLog struct {
		Summary struct {
			Revision    int `json:"revision"`
			Count       int `json:"count"`
			LoggedCount int `json:"logged_count"`
			Table       []struct {
				ErrorNumber         int `json:"error_number"`
				LifetimeHours       int `json:"lifetime_hours"`
				CompletionRegisters struct {
					Error  int    `json:"error"`
					Status int    `json:"status"`
					Count  int    `json:"count"`
					Lba    uint64 `json:"lba"`
					Device int    `json:"device"`
				} `json:"completion_registers"`
				ErrorDescription string `json:"error_description"`
				PreviousCommands []struct {
					Registers struct {
						Command       int    `json:"command"`
						Features      int    `json:"features"`
						Count         int    `json:"count"`
						Lba           uint64 `json:"lba"`
						Device        int    `json:"device"`
						DeviceControl int    `json:"device_control"`
					} `json:"registers"`
					PowerupMilliseconds int    `json:"powerup_milliseconds"`
					CommandName         string `json:"command_name"`
				} `json:"previous_commands"`
			} `json:"table"`
		} `json:"summary"`
	} `json:"ata_smart_error_log"`
	AtaSmartSelfTestLog          AtaSmartSelfTestLog `json:"ata_smart_self_test_log"`
	AtaSmartSelectiveSelfTestLog struct {
		Revision int `json:"revision"`
		Table    []struct {
			LbaMin uint64 `json:"lba_min"`
			LbaMax uint64 `json:"lba_max"`
			Status struct {
				Value  int    `json:"value"`
				String string `json:"string"`
			} `json:"status"`
		} `json:"table"`
		Flags struct {
			Value                int  `json:"value"`
			RemainderScanEnabled bool `json:"remainder_scan_enabled"`
		} `json:"flags"`
		PowerUpScanResumeMinutes int `json:"power_up_scan_resume_minutes"`
	} `json:"ata_smart_selective_self_test_log"`

	// Seagate FARM (Field Accessible Reliability Metrics) log
	SeagateFarmLog *SeagateFarmLog `json:"seagate_farm_log,omitempty"`

	// ATA Device Statistics (GP Log 0x04) - contains SSD endurance info
	AtaDeviceStatistics struct {
		Pages []struct {
			Number   int    `json:"number"`
			Name     string `json:"name"`
			Revision int    `json:"revision"`
			Table    []struct {
				Offset int    `json:"offset"`
				Name   string `json:"name"`
				Size   int    `json:"size"`
				Value  int64  `json:"value"`
				Flags  struct {
					Value                 int  `json:"value"`
					Valid                 bool `json:"valid"`
					Normalized            bool `json:"normalized"`
					SupportsDsn           bool `json:"supports_dsn"`
					MonitoredConditionMet bool `json:"monitored_condition_met"`
				} `json:"flags"`
			} `json:"table"`
		} `json:"pages"`
	} `json:"ata_device_statistics"`

	// NVME Protocol Specific Fields
	NvmePciVendor struct {
		ID          int `json:"id"`
		SubsystemID int `json:"subsystem_id"`
	} `json:"nvme_pci_vendor"`
	NvmeIeeeOuiIdentifier  int   `json:"nvme_ieee_oui_identifier"`
	NvmeTotalCapacity      int64 `json:"nvme_total_capacity"`
	NvmeControllerID       int   `json:"nvme_controller_id"`
	NvmeNumberOfNamespaces int   `json:"nvme_number_of_namespaces"`
	NvmeNamespaces         []struct {
		ID   int `json:"id"`
		Size struct {
			Blocks int   `json:"blocks"`
			Bytes  int64 `json:"bytes"`
		} `json:"size"`
		Capacity struct {
			Blocks int   `json:"blocks"`
			Bytes  int64 `json:"bytes"`
		} `json:"capacity"`
		Utilization struct {
			Blocks int   `json:"blocks"`
			Bytes  int64 `json:"bytes"`
		} `json:"utilization"`
		FormattedLbaSize int `json:"formatted_lba_size"`
	} `json:"nvme_namespaces"`
	NvmeSmartHealthInformationLog NvmeSmartHealthInformationLog `json:"nvme_smart_health_information_log"`

	// EmmcHealth is added by the Scrutiny collector. smartctl does not support eMMC.
	EmmcHealth *EmmcHealth `json:"emmc_health,omitempty"`

	// SCSI Protocol Specific Fields
	Vendor              string              `json:"vendor"`
	Product             string              `json:"product"`
	ScsiVersion         string              `json:"scsi_version"`
	ScsiGrownDefectList int64               `json:"scsi_grown_defect_list"`
	ScsiErrorCounterLog ScsiErrorCounterLog `json:"scsi_error_counter_log"`

	ScsiEnvironmentalReports map[string]ScsiTemperatureData `json:"scsi_environmental_reports"`

	// ScsiEnduranceUsed captures the SAS SSD "Percentage used endurance indicator"
	// from the Solid State Media log page (0x11), reported by smartctl as endurance_used.
	// It is a pointer so we can distinguish "field absent" (non-SSD SAS/SATA-behind-SAS
	// drives that don't support this log page) from a legitimately reported 0%.
	ScsiEnduranceUsed *ScsiEnduranceUsed `json:"endurance_used,omitempty"`

	// ScsiSelfTests captures the SCSI/SAS self-test log. Unlike ATA, smartctl does not
	// emit this as a JSON array; it reports each entry under its own numbered top-level
	// key ("scsi_self_test_0", "scsi_self_test_1", ...), newest first, with no count
	// field. See SmartInfo.UnmarshalJSON, which extracts these keys manually.
	ScsiSelfTests []ScsiSelfTestEntry `json:"-"`

	// ScsiSasPhys captures the per-PHY counters of the SAS Protocol log page. smartctl
	// reports one numbered top-level key per port ("scsi_sas_port_0", "scsi_sas_port_1",
	// ...), each holding one numbered key per PHY ("phy_0", ...), so there is no field to
	// decode into directly. See SmartInfo.UnmarshalJSON, which extracts them manually.
	ScsiSasPhys []ScsiSasPhy `json:"-"`

	// ScsiBackgroundScan captures the SAS Background Medium Scan status ("scsi_background_scan").
	// It describes an in-progress/periodic scan rather than a discrete self-test result, so it
	// is not folded into ScsiSelfTests/SelfTestEntries.
	ScsiBackgroundScan *ScsiBackgroundScan `json:"scsi_background_scan,omitempty"`

	// ScsiStartStopCycleCounter captures the Start-Stop Cycle Counter log page (0x0e), which
	// reports mechanical wear counters alongside the manufacturer's rated limit for each. It
	// is a pointer because drives that do not support the page report no key at all, which a
	// value type cannot tell apart from a drive reporting zero cycles.
	ScsiStartStopCycleCounter *ScsiStartStopCycleCounter `json:"scsi_start_stop_cycle_counter,omitempty"`

	ScsiGeneralStatistics *ScsiGeneralStatistics `json:"scsi_general_statistics_and_performance_log,omitempty"`
}

// ScsiGeneralStatistics holds the activity counters from log page 0x19.
// An absent json.Number is empty, distinct from a reported zero.
type ScsiGeneralStatistics struct {
	GeneralAccess struct {
		ReadCommands  json.Number `json:"number_of_read_commands,omitempty"`
		WriteCommands json.Number `json:"number_of_write_commands,omitempty"`
	} `json:"general_access"`
	IdleTime struct {
		Intervals json.Number `json:"idle_time_intervals,omitempty"`
	} `json:"idle_time"`
	TimeInterval struct {
		Exponent json.Number `json:"exponent,omitempty"`
		Integer  json.Number `json:"integer,omitempty"`
	} `json:"time_interval"`
}

// ScsiSelfTestEntry represents one entry of the SCSI/SAS self-test log
// (e.g. the "scsi_self_test_0" key in `smartctl --json -l selftest`).
type ScsiSelfTestEntry struct {
	Code struct {
		String string `json:"string"`
		Value  int    `json:"value"`
	} `json:"code"`
	Result struct {
		String string `json:"string"`
		Value  int    `json:"value"`
	} `json:"result"`
	PowerOnTime struct {
		Hours int `json:"hours"`
	} `json:"power_on_time"`
}

// ScsiBackgroundScan represents the SAS Background Medium Scan status
// ("scsi_background_scan.status" in `smartctl --json -l background`).
type ScsiBackgroundScan struct {
	Status struct {
		String                     string `json:"string"`
		ScanProgress               string `json:"scan_progress"`
		Value                      int    `json:"value"`
		NumberScansPerformed       int    `json:"number_scans_performed"`
		NumberMediumScansPerformed int    `json:"number_medium_scans_performed"`
	} `json:"status"`
}

// ScsiSasPhy represents one PHY of one SAS port, from the SAS Protocol log page
// (e.g. the "scsi_sas_port_0" -> "phy_0" object in `smartctl --json -l sasphy`).
// Port and Phy carry the indexes of the keys the PHY was found under, because the
// counters of each PHY are tracked separately: a cable, backplane or HBA port fault
// shows up on the PHY it affects, and folding them together would hide which.
type ScsiSasPhy struct {
	// The string leads for the same fieldalignment reason as ScsiErrorCounters.
	NegotiatedLogicalLinkRate       string `json:"negotiated_logical_link_rate"`
	Port                            int    `json:"-"`
	Phy                             int    `json:"-"`
	InvalidDwordCount               int64  `json:"invalid_dword_count"`
	RunningDisparityErrorCount      int64  `json:"running_disparity_error_count"`
	LossOfDwordSynchronizationCount int64  `json:"loss_of_dword_synchronization_count"`
	PhyResetProblemCount            int64  `json:"phy_reset_problem_count"`
}

// scsiSasPortKeyPrefix is the prefix smartctl uses for each numbered SAS port key
// (e.g. "scsi_sas_port_0", "scsi_sas_port_1", ...).
const scsiSasPortKeyPrefix = "scsi_sas_port_"

// scsiSasPhyKeyPrefix is the prefix smartctl uses for each numbered PHY key inside a
// port object (e.g. "phy_0", ...).
const scsiSasPhyKeyPrefix = "phy_"

// parseScsiSasPhys collects every PHY of every SAS port from the raw smartctl object,
// sorted by port then PHY so the slice order does not depend on map iteration order.
func parseScsiSasPhys(raw map[string]json.RawMessage) []ScsiSasPhy {
	var phys []ScsiSasPhy
	for key, value := range raw {
		if !strings.HasPrefix(key, scsiSasPortKeyPrefix) {
			continue
		}
		portSuffix := strings.TrimPrefix(key, scsiSasPortKeyPrefix)
		port, err := strconv.Atoi(portSuffix)
		// Require the digits to round-trip, so "scsi_sas_port_0" and "scsi_sas_port_00" cannot
		// both claim port 0 and leave which one wins up to map iteration order.
		if err != nil || port < 0 || strconv.Itoa(port) != portSuffix {
			continue
		}
		var rawPhys map[string]json.RawMessage
		if err := json.Unmarshal(value, &rawPhys); err != nil {
			continue
		}
		for phyKey, phyValue := range rawPhys {
			if !strings.HasPrefix(phyKey, scsiSasPhyKeyPrefix) {
				continue
			}
			phySuffix := strings.TrimPrefix(phyKey, scsiSasPhyKeyPrefix)
			phyIndex, err := strconv.Atoi(phySuffix)
			if err != nil || phyIndex < 0 || strconv.Itoa(phyIndex) != phySuffix {
				continue
			}
			var phy ScsiSasPhy
			if err := json.Unmarshal(phyValue, &phy); err != nil {
				continue
			}
			phy.Port = port
			phy.Phy = phyIndex
			phys = append(phys, phy)
		}
	}
	sort.Slice(phys, func(i, j int) bool {
		if phys[i].Port != phys[j].Port {
			return phys[i].Port < phys[j].Port
		}
		return phys[i].Phy < phys[j].Phy
	})
	return phys
}

// ScsiStartStopCycleCounter represents the SCSI Start-Stop Cycle Counter log page (0x0e).
// Each accumulated counter comes with the count the manufacturer rates the drive for over
// its lifetime, so the pair is a wear percentage rather than a bare number.
type ScsiStartStopCycleCounter struct {
	// Every field is a pointer because smartctl emits each parameter of the page only when
	// the drive reports it: a drive can report start/stop cycles and omit load/unload
	// entirely, and a value type would turn that absence into a permanent zero.
	SpecifiedCycleCountOverDeviceLifetime      *int64 `json:"specified_cycle_count_over_device_lifetime"`
	AccumulatedStartStopCycles                 *int64 `json:"accumulated_start_stop_cycles"`
	SpecifiedLoadUnloadCountOverDeviceLifetime *int64 `json:"specified_load_unload_count_over_device_lifetime"`
	AccumulatedLoadUnloadCycles                *int64 `json:"accumulated_load_unload_cycles"`
}

// scsiSelfTestKeyPrefix is the prefix smartctl uses for each numbered SCSI
// self-test log entry key (e.g. "scsi_self_test_0", "scsi_self_test_1", ...).
const scsiSelfTestKeyPrefix = "scsi_self_test_"

// UnmarshalJSON decodes the standard SmartInfo fields, then makes a second pass over the
// raw object to collect the SCSI structures smartctl reports as individually numbered
// top-level keys rather than as arrays: the self-test log entries and the per-port SAS
// PHY counters.
func (s *SmartInfo) UnmarshalJSON(data []byte) error {
	type smartInfoAlias SmartInfo
	var alias smartInfoAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*s = SmartInfo(alias)

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		// The primary decode above already succeeded, so this should not
		// realistically fail; if it does, just skip SCSI self-test parsing.
		return nil
	}

	type indexedEntry struct {
		entry ScsiSelfTestEntry
		index int
	}
	var indexed []indexedEntry
	for key, value := range raw {
		if !strings.HasPrefix(key, scsiSelfTestKeyPrefix) {
			continue
		}
		indexStr := strings.TrimPrefix(key, scsiSelfTestKeyPrefix)
		index, err := strconv.Atoi(indexStr)
		if err != nil {
			continue
		}
		var entry ScsiSelfTestEntry
		if err := json.Unmarshal(value, &entry); err != nil {
			continue
		}
		indexed = append(indexed, indexedEntry{index: index, entry: entry})
	}
	sort.Slice(indexed, func(i, j int) bool { return indexed[i].index < indexed[j].index })
	for _, item := range indexed {
		s.ScsiSelfTests = append(s.ScsiSelfTests, item.entry)
	}

	s.ScsiSasPhys = parseScsiSasPhys(raw)

	return nil
}

// SelfTestEntries normalizes the self-test log into a single shape regardless of
// protocol: ATA entries are returned as-is (preferring the standard log, falling
// back to extended); SCSI entries are converted from ScsiSelfTests, using the
// result code (0 == passed) and power-on hours as the lifetime hour equivalent.
func (s *SmartInfo) SelfTestEntries() []AtaSmartSelfTestLogEntry {
	if entries := s.AtaSmartSelfTestLog.Entries(); len(entries) > 0 {
		return entries
	}
	if len(s.ScsiSelfTests) == 0 {
		return nil
	}
	entries := make([]AtaSmartSelfTestLogEntry, 0, len(s.ScsiSelfTests))
	for _, scsiEntry := range s.ScsiSelfTests {
		var entry AtaSmartSelfTestLogEntry
		entry.Type.Value = scsiEntry.Code.Value
		entry.Type.String = scsiEntry.Code.String
		entry.Status.Value = scsiEntry.Result.Value
		entry.Status.String = scsiEntry.Result.String
		entry.Status.Passed = scsiEntry.Result.Value == 0
		entry.LifetimeHours = scsiEntry.PowerOnTime.Hours
		entries = append(entries, entry)
	}
	return entries
}

type ScsiEnduranceUsed struct {
	CurrentPercent int64 `json:"current_percent"`
}

type ScsiTemperatureData struct {
	ParameterCode       int   `json:"parameter_code"`
	Current             int64 `json:"current"`
	LifetimeMaximum     int64 `json:"lifetime_maximum"`
	LifetimeMinimum     int64 `json:"lifetime_minimum"`
	MaximumSincePowerOn int64 `json:"maximum_since_power_on"`
	MinimumSincePowerOn int64 `json:"minimum_since_power_on"`
}

// Capacity finds the total capacity of the device in bytes, or 0 if unknown.
func (s *SmartInfo) Capacity() int64 {
	switch {
	case s.NvmeTotalCapacity > 0:
		return s.NvmeTotalCapacity
	case s.UserCapacity.Bytes > 0:
		return s.UserCapacity.Bytes
	}
	return 0
}

// Firmware returns the device's firmware/revision string.
// smartctl only populates "firmware_version" for ATA/SAT and NVMe devices.
// For plain SCSI/SAS devices, the equivalent value is reported under
// "scsi_revision" instead (smartctl deliberately does not alias it to
// "firmware_version" - see smartmontools scsiprint.cpp), so fall back to it
// here when "firmware_version" is not present.
func (s *SmartInfo) Firmware() string {
	if s.FirmwareVersion != "" {
		return s.FirmwareVersion
	}
	return s.ScsiRevision
}

type UserCapacity struct {
	Blocks int64 `json:"blocks"`
	Bytes  int64 `json:"bytes"`
}

// Primary Attribute Structs
type AtaSmartAttributesTableItem struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Value      int64  `json:"value"`
	Worst      int64  `json:"worst"`
	Thresh     int64  `json:"thresh"`
	WhenFailed string `json:"when_failed"`
	Flags      struct {
		Value         int    `json:"value"`
		String        string `json:"string"`
		Prefailure    bool   `json:"prefailure"`
		UpdatedOnline bool   `json:"updated_online"`
		Performance   bool   `json:"performance"`
		ErrorRate     bool   `json:"error_rate"`
		EventCount    bool   `json:"event_count"`
		AutoKeep      bool   `json:"auto_keep"`
	} `json:"flags"`
	Raw struct {
		Value  int64  `json:"value"`
		String string `json:"string"`
	} `json:"raw"`
}

type NvmeSmartHealthInformationLog struct {
	CriticalWarning         int64 `json:"critical_warning"`
	Temperature             int64 `json:"temperature"`
	AvailableSpare          int64 `json:"available_spare"`
	AvailableSpareThreshold int64 `json:"available_spare_threshold"`
	PercentageUsed          int64 `json:"percentage_used"`
	DataUnitsRead           int64 `json:"data_units_read"`
	DataUnitsWritten        int64 `json:"data_units_written"`
	HostReads               int64 `json:"host_reads"`
	HostWrites              int64 `json:"host_writes"`
	ControllerBusyTime      int64 `json:"controller_busy_time"`
	PowerCycles             int64 `json:"power_cycles"`
	PowerOnHours            int64 `json:"power_on_hours"`
	UnsafeShutdowns         int64 `json:"unsafe_shutdowns"`
	MediaErrors             int64 `json:"media_errors"`
	NumErrLogEntries        int64 `json:"num_err_log_entries"`
	WarningTempTime         int64 `json:"warning_temp_time"`
	CriticalCompTime        int64 `json:"critical_comp_time"`
}

// ScsiErrorCounters holds one group of the SCSI Error Counter log pages
// (read: 0x02, write: 0x03, verify: 0x05). All three pages report the same
// seven counters, so they share one type.
type ScsiErrorCounters struct {
	// The string is declared first because govet's fieldalignment analyzer, which this repo
	// runs with enable-all, reports the struct's leading pointer bytes: every pointer-bearing
	// field belongs ahead of the plain integers.
	GigabytesProcessed               string `json:"gigabytes_processed"`
	ErrorsCorrectedByEccfast         int64  `json:"errors_corrected_by_eccfast"`
	ErrorsCorrectedByEccdelayed      int64  `json:"errors_corrected_by_eccdelayed"`
	ErrorsCorrectedByRereadsRewrites int64  `json:"errors_corrected_by_rereads_rewrites"`
	TotalErrorsCorrected             int64  `json:"total_errors_corrected"`
	CorrectionAlgorithmInvocations   int64  `json:"correction_algorithm_invocations"`
	TotalUncorrectedErrors           int64  `json:"total_uncorrected_errors"`
}

type ScsiErrorCounterLog struct {
	// Verify is the Verify Error Counter log page (0x05). It is a pointer because
	// a drive that does not support the page reports no "verify" key at all, which
	// a value type cannot tell apart from a drive reporting all-zero counters. Being
	// the only pointer here it is also declared first, for the same fieldalignment
	// reason as ScsiErrorCounters: the analyzer reports the leading pointer bytes.
	Verify *ScsiErrorCounters `json:"verify"`

	Read  ScsiErrorCounters `json:"read"`
	Write ScsiErrorCounters `json:"write"`
}
