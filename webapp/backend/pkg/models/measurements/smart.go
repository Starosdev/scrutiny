package measurements

import (
	"fmt"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/config"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
	"github.com/sirupsen/logrus"
)

// Custom threshold status reason strings (S1192: deduplicated string literals)
const statusReasonWithinThreshold = "Within custom threshold"
const statusReasonCumulativeCounterUnchanged = "Cumulative counter unchanged since last measurement"
const statusReasonThresholdExceeded = "Custom threshold exceeded"
const statusReasonAcknowledged = "Acknowledged at value %d"
const statusReasonAcknowledgementStale = "Acknowledgement no longer applies: value changed from %d to %d"

// applyOverrideResult applies a parsed override Result to an attribute's status fields.
// thresholdValue is the value compared against custom WarnAbove/FailAbove thresholds.
// It returns ignored=true when the attribute was marked ignored, and forcedFailure=true
// when the override explicitly forced a Scrutiny failure status. A nil result is a no-op.
func applyOverrideResult(result *overrides.Result, thresholdValue int64, status *pkg.AttributeStatus, statusReason *string) (ignored bool, forcedFailure bool) {
	if result == nil {
		return false, false
	}
	switch {
	case result.ShouldIgnore:
		*status = pkg.AttributeStatusPassed
		*statusReason = result.StatusReason
		return true, false
	case result.AcknowledgedValue != nil:
		applyAcknowledgement(*result.AcknowledgedValue, thresholdValue, status, statusReason)
	case result.Status != nil:
		*status = *result.Status
		*statusReason = result.StatusReason
		return false, pkg.AttributeStatusHas(*result.Status, pkg.AttributeStatusFailedScrutiny)
	case result.WarnAbove != nil || result.FailAbove != nil:
		if thresholdStatus := overrides.ApplyThresholds(result, thresholdValue); thresholdStatus != nil {
			*status = *thresholdStatus // Replace status entirely with custom threshold result
			if *thresholdStatus == pkg.AttributeStatusPassed {
				*statusReason = statusReasonWithinThreshold
			} else {
				*statusReason = statusReasonThresholdExceeded
			}
		}
	}
	return false, false
}

// applyAcknowledgement passes an attribute only while its value still equals the value the
// user acknowledged. Any change restores the underlying evaluation, which is the difference
// between this and force_status. A manufacturer SMART failure is never masked, matching
// ApplyDeltaEvaluation: the drive itself reporting failure is not a Scrutiny verdict the
// user can acknowledge away.
func applyAcknowledgement(pinnedValue, currentValue int64, status *pkg.AttributeStatus, statusReason *string) {
	if currentValue != pinnedValue {
		*statusReason = fmt.Sprintf(statusReasonAcknowledgementStale, pinnedValue, currentValue)
		return
	}
	if pkg.AttributeStatusHas(*status, pkg.AttributeStatusFailedSmart) {
		return
	}
	*status = pkg.AttributeStatusPassed
	*statusReason = fmt.Sprintf(statusReasonAcknowledged, pinnedValue)
}

// AttributeThresholdValue returns the value an attribute is evaluated against by
// applyOverrideResult. It is the single source of truth for which field each protocol
// compares, so callers that need to pin or threshold a value never restate the rule.
func AttributeThresholdValue(attribute SmartAttribute) (int64, bool) {
	switch attr := attribute.(type) {
	case *SmartAtaAttribute:
		return attr.RawValue, true
	case *SmartAtaDeviceStatAttribute:
		return attr.Value, true
	case *SmartFarmAttribute:
		return attr.Value, true
	case *SmartNvmeAttribute:
		return attr.Value, true
	case *SmartScsiAttribute:
		return attr.Value, true
	default:
		return 0, false
	}
}

// AttributeEvaluatedValue returns the value an attribute's built-in status is evaluated on.
// For ATA that is the normalized, transformed or raw value chosen by the attribute's
// DisplayType in AtaMetadata (raw when the attribute has no metadata); NVMe, SCSI, FARM and
// device statistics use Value. Unlike AttributeThresholdValue, which is the value overrides
// pin, this follows SmartAtaAttribute.ValidateThreshold, so a change in it can change the status.
func AttributeEvaluatedValue(attribute SmartAttribute) (int64, bool) {
	if attr, ok := attribute.(*SmartAtaAttribute); ok {
		return attr.thresholdValue(thresholds.AtaMetadata[attr.AttributeId].DisplayType), true
	}
	return AttributeThresholdValue(attribute)
}

// ApplyOverrideToAttribute applies an override to one in-memory attribute.
// It is used for ingestion and read-time projection without rewriting history.
func ApplyOverrideToAttribute(attribute SmartAttribute, result *overrides.Result) (ignored bool, forcedFailure bool) {
	switch attr := attribute.(type) {
	case *SmartAtaAttribute:
		return applyOverrideResult(result, attr.RawValue, &attr.Status, &attr.StatusReason)
	case *SmartAtaDeviceStatAttribute:
		return applyOverrideResult(result, attr.Value, &attr.Status, &attr.StatusReason)
	case *SmartFarmAttribute:
		return applyOverrideResult(result, attr.Value, &attr.Status, &attr.StatusReason)
	case *SmartNvmeAttribute:
		return applyOverrideResult(result, attr.Value, &attr.Status, &attr.StatusReason)
	case *SmartScsiAttribute:
		return applyOverrideResult(result, attr.Value, &attr.Status, &attr.StatusReason)
	default:
		return false, false
	}
}

// ApplyOverrides projects current override rules over a stored SMART result.
// It changes only response data; raw InfluxDB history is retained.
func (sm *Smart) ApplyOverrides(overrideList []overrides.AttributeOverride, deviceID string) {
	for attributeID, attribute := range sm.Attributes {
		result := overrides.ApplyWithOverrides(overrideList, sm.DeviceProtocol, attributeID, deviceID, sm.DeviceWWN)
		ApplyOverrideToAttribute(attribute, result)
	}
}

type Smart struct {
	Date           time.Time `json:"date"`
	DeviceWWN      string    `json:"device_wwn"` //(tag)
	DeviceID       string    `json:"device_id"`  // (tag) deterministic UUIDv5
	DeviceProtocol string    `json:"device_protocol"`
	ModelFamily    string    `json:"model_family,omitempty"`
	ModelName      string    `json:"model_name,omitempty"`

	//Metrics (fields)
	Temp             int64 `json:"temp"`
	PowerOnHours     int64 `json:"power_on_hours"`
	PowerCycleCount  int64 `json:"power_cycle_count"`
	LogicalBlockSize int64 `json:"logical_block_size"` //logical block size in bytes (typically 512 or 4096)

	//Attributes (fields)
	Attributes map[string]SmartAttribute `json:"attrs"`

	//status
	Status              pkg.DeviceStatus
	OverallHealthFailed bool `json:"-"` // smartctl's overall smart_status failed. Status also includes attribute failures.
	HasForcedFailure    bool // True when an override with action=force_status, status=failed was applied
}

func (sm *Smart) Flatten() (tags map[string]string, fields map[string]interface{}) {
	tags = map[string]string{
		"device_wwn":      sm.DeviceWWN,
		"device_id":       sm.DeviceID,
		"device_protocol": sm.DeviceProtocol,
	}

	fields = map[string]interface{}{
		"temp":               sm.Temp,
		"power_on_hours":     sm.PowerOnHours,
		"power_cycle_count":  sm.PowerCycleCount,
		"logical_block_size": sm.LogicalBlockSize,

		"smart_status_failed": sm.OverallHealthFailed,
	}

	for _, attr := range sm.Attributes {
		for attrKey, attrVal := range attr.Flatten() {
			fields[attrKey] = attrVal
		}
	}

	return tags, fields
}

// parseInt64Field type-asserts an InfluxDB value to int64, logging a warning on mismatch.
func parseInt64Field(val interface{}, name string, logger logrus.FieldLogger) (int64, bool) {
	if intVal, ok := val.(int64); ok {
		return intVal, true
	}
	logger.Warnf("unable to parse %s information: %v", name, val)
	return 0, false
}

// coerceInt64 converts an int64/int/float64 InfluxDB value to int64, returning fallback otherwise.
func coerceInt64(val interface{}, fallback int64) int64 {
	switch v := val.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case float64:
		return int64(v)
	default:
		return fallback
	}
}

// inflateInfluxAttribute groups an "attr.*" InfluxDB key into its sibling SmartAttribute,
// creating the attribute (by protocol) on first sight. Non-"attr." keys are ignored.
func (sm *Smart) inflateInfluxAttribute(key string, val interface{}) error {
	if !strings.HasPrefix(key, "attr.") {
		return nil
	}
	// this is an attribute, group it with its related "siblings", populating a SmartAttribute object
	attributeId := strings.Split(key, ".")[1]
	if _, ok := sm.Attributes[attributeId]; !ok {
		// init the attribute group
		attr, err := newAttributeForProtocol(sm.DeviceProtocol, attributeId)
		if err != nil {
			return err
		}
		sm.Attributes[attributeId] = attr
	}
	sm.Attributes[attributeId].Inflate(key, val)
	return nil
}

// newAttributeForProtocol constructs an empty SmartAttribute of the concrete type matching
// the device protocol (and, for ATA, the attribute ID prefix).
func newAttributeForProtocol(protocol, attributeId string) (SmartAttribute, error) {
	switch protocol {
	case pkg.DeviceProtocolAta:
		// Device statistics use string-based IDs like "devstat_7_8"
		switch {
		case strings.HasPrefix(attributeId, "devstat_"):
			return &SmartAtaDeviceStatAttribute{}, nil
		case strings.HasPrefix(attributeId, "farm_"):
			return &SmartFarmAttribute{}, nil
		default:
			return &SmartAtaAttribute{}, nil
		}
	case pkg.DeviceProtocolNvme, pkg.DeviceProtocolEmmc:
		return &SmartNvmeAttribute{}, nil
	case pkg.DeviceProtocolScsi:
		return &SmartScsiAttribute{}, nil
	default:
		return nil, fmt.Errorf("unknown device protocol: %s", protocol)
	}
}

func NewSmartFromInfluxDB(attrs map[string]interface{}, logger logrus.FieldLogger) (*Smart, error) {
	//go though the massive map returned from influxdb. If a key is associated with the Smart struct, assign it. If it starts with "attr.*" group it by attributeId, and pass to attribute inflate.

	date, ok := attrs["_time"].(time.Time)
	if !ok {
		return nil, fmt.Errorf("smart record has no _time")
	}
	// Tags are missing on points written without them; a missing tag must not abort a history query.
	deviceWWN, _ := attrs["device_wwn"].(string)
	deviceProtocol, _ := attrs["device_protocol"].(string)

	sm := Smart{
		Date:           date,
		DeviceWWN:      deviceWWN,
		DeviceProtocol: deviceProtocol,

		Attributes: map[string]SmartAttribute{},
	}
	if deviceProtocol == "" {
		logger.Warnf("SMART record for device (%s) at %s has no device_protocol tag; skipping its attributes", deviceWWN, date)
	}

	for key, val := range attrs {
		// A history row pivoted from several series carries null columns for fields or attributes the
		// point did not have (for example another protocol's attributes). Null means absent.
		if val == nil {
			continue
		}
		switch key {
		case "temp":
			if intVal, ok := parseInt64Field(val, "temp", logger); ok {
				sm.Temp = intVal
			}
		case "power_on_hours":
			if intVal, ok := parseInt64Field(val, "power_on_hours", logger); ok {
				sm.PowerOnHours = intVal
			}
		case "power_cycle_count":
			if intVal, ok := parseInt64Field(val, "power_cycle_count", logger); ok {
				sm.PowerCycleCount = intVal
			}
		case "logical_block_size":
			sm.LogicalBlockSize = coerceInt64(val, sm.LogicalBlockSize)
		case "smart_status_failed":
			sm.OverallHealthFailed, _ = val.(bool)
		default:
			// this key is unknown; group "attr.*" keys into their SmartAttribute siblings. Without a
			// protocol the attribute type is unknown, so the attributes are skipped.
			if deviceProtocol == "" {
				continue
			}
			if err := sm.inflateInfluxAttribute(key, val); err != nil {
				return nil, err
			}
		}

	}

	logger.Debugf("Found Smart Device (%s) Attributes (%v)", sm.DeviceWWN, len(sm.Attributes))

	return &sm, nil
}

// Parse Collector SMART data results and create Smart object (and associated SmartAtaAttribute entries)
// This version uses config-based overrides only (for backwards compatibility)
func (sm *Smart) FromCollectorSmartInfo(cfg config.Interface, wwn string, info collector.SmartInfo) error {
	// Parse overrides from config and delegate to the full version
	configOverrides := overrides.ParseOverrides(cfg)
	return sm.FromCollectorSmartInfoWithOverrides(cfg, wwn, info, configOverrides)
}

// FromCollectorSmartInfoWithOverrides parses Collector SMART data with pre-merged overrides.
// Use this when you have database overrides merged with config overrides.
func (sm *Smart) FromCollectorSmartInfoWithOverrides(cfg config.Interface, wwn string, info collector.SmartInfo, mergedOverrides []overrides.AttributeOverride) error {
	sm.DeviceWWN = wwn
	sm.Date = time.Unix(info.LocalTime.TimeT, 0)
	sm.ModelFamily = info.ModelFamily
	sm.ModelName = info.ModelName

	//smart metrics
	sm.Temp = CorrectedTemperature(&info)
	sm.PowerCycleCount = info.PowerCycleCount
	sm.PowerOnHours = info.PowerOnTime.Hours
	// Store logical block size from smartctl (default to 512 if not provided)
	if info.LogicalBlockSize > 0 {
		sm.LogicalBlockSize = int64(info.LogicalBlockSize)
	} else {
		// Default to 512 bytes if not specified (standard for most HDDs)
		sm.LogicalBlockSize = int64(512)
	}
	sm.OverallHealthFailed = !info.SmartStatus.Passed
	if sm.OverallHealthFailed {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedSmart)
	}

	sm.DeviceProtocol = info.Device.Protocol
	// process ATA/NVME/SCSI protocol data
	sm.Attributes = map[string]SmartAttribute{}
	if sm.DeviceProtocol == pkg.DeviceProtocolAta {
		sm.processAtaSmartInfoWithOverrides(cfg, info.ModelFamily, info.ModelName, isAtaSsdSmartInfo(&info), info.AtaSmartAttributes.Table, mergedOverrides)
		// Also process ATA Device Statistics (GP Log 0x04) for enterprise SSD metrics
		if len(info.AtaDeviceStatistics.Pages) > 0 {
			sm.processAtaDeviceStatisticsWithOverrides(cfg, info, mergedOverrides)
		}
		// Process Seagate FARM data if present and supported
		if info.SeagateFarmLog != nil && info.SeagateFarmLog.Supported {
			sm.processFarmDataWithOverrides(cfg, info.SeagateFarmLog, mergedOverrides)
		}
	} else if sm.DeviceProtocol == pkg.DeviceProtocolNvme {
		sm.processNvmeSmartInfoWithOverrides(cfg, info.NvmeSmartHealthInformationLog, mergedOverrides)
	} else if sm.DeviceProtocol == pkg.DeviceProtocolScsi {
		sm.processScsiSmartInfoWithOverrides(&info, mergedOverrides)
	} else if sm.DeviceProtocol == pkg.DeviceProtocolEmmc {
		sm.processEmmcHealthWithOverrides(info.EmmcHealth, mergedOverrides)
	}

	return nil
}

// generate SmartAtaAttribute entries from Scrutiny Collector Smart data.
func (sm *Smart) ProcessAtaSmartInfo(cfg config.Interface, modelFamily string, modelName string, isAtaSsd bool, tableItems []collector.AtaSmartAttributesTableItem) {
	profile := consumerDriveProfileForDevice(cfg, modelFamily, modelName)
	for _, collectorAttr := range tableItems {
		attrModel := SmartAtaAttribute{
			AttributeId: collectorAttr.ID,
			Name:        collectorAttr.Name,
			Value:       collectorAttr.Value,
			Worst:       collectorAttr.Worst,
			Threshold:   collectorAttr.Thresh,
			RawValue:    collectorAttr.Raw.Value,
			RawString:   collectorAttr.Raw.String,
			WhenFailed:  collectorAttr.WhenFailed,
		}

		//now that we've parsed the data from the smartctl response, lets match it against our metadata rules and add additional Scrutiny specific data.
		if smartMetadata, ok := thresholds.AtaMetadata[collectorAttr.ID]; ok {
			if smartMetadata.Transform != nil {
				attrModel.TransformedValue = smartMetadata.Transform(attrModel.Value, attrModel.RawValue, attrModel.RawString)
			}
		}
		attrModel.PopulateAttributeStatus(profile, isAtaSsd)

		attrIdStr := strconv.Itoa(collectorAttr.ID)
		var ignored bool

		// Apply user-configured overrides
		if cfg != nil {
			result := overrides.Apply(cfg, pkg.DeviceProtocolAta, attrIdStr, sm.DeviceWWN)
			ignored, _ = applyOverrideResult(result, attrModel.RawValue, &attrModel.Status, &attrModel.StatusReason)
		}

		sm.Attributes[attrIdStr] = &attrModel

		transient := IsTransientAtaAttribute(cfg, collectorAttr.ID)

		// Only propagate failure if not transient AND not ignored
		if !transient && !ignored {
			sm.setFailedSmartFromAttribute(attrModel.Status)
		}

		if pkg.AttributeStatusHas(attrModel.Status, pkg.AttributeStatusFailedScrutiny) && !transient && !ignored {
			sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
		}
	}
}

// IsTransientAtaAttribute reports whether the given ATA attribute ID is configured as transient
// (failures.transient.ata), meaning its failure status should not propagate to the device.
func IsTransientAtaAttribute(cfg config.Interface, attrID int) bool {
	if cfg == nil {
		return false
	}
	for _, id := range cfg.GetIntSlice("failures.transient.ata") {
		if attrID == id {
			return true
		}
	}
	return false
}

func isAtaSsdSmartInfo(info *collector.SmartInfo) bool {
	return info != nil && info.Device.Protocol == pkg.DeviceProtocolAta && info.RotationRate == 0
}

// isDevstatIgnored checks if an attribute ID is in the devstat ignore list
func isDevstatIgnored(cfg config.Interface, attrId string) bool {
	if cfg == nil {
		return false
	}
	for _, ignoredId := range cfg.GetStringSlice("failures.ignored.devstat") {
		if attrId == ignoredId {
			return true
		}
	}
	return false
}

// ProcessAtaDeviceStatistics extracts device statistics from GP Log 0x04
// This includes important SSD metrics like "Percentage Used Endurance Indicator" on Page 7
func (sm *Smart) ProcessAtaDeviceStatistics(cfg config.Interface, deviceStatistics collector.SmartInfo) {
	for _, page := range deviceStatistics.AtaDeviceStatistics.Pages {
		for _, stat := range page.Table {
			// Skip invalid entries
			if !stat.Flags.Valid {
				continue
			}

			// Create a unique attribute ID based on page number and offset
			// Format: "devstat_<page>_<offset>" e.g., "devstat_7_8" for Percentage Used
			attrId := fmt.Sprintf("devstat_%d_%d", page.Number, stat.Offset)

			attrModel := SmartAtaDeviceStatAttribute{
				AttributeId: attrId,
				Value:       stat.Value,
			}

			attrModel.PopulateAttributeStatus()

			var ignored bool

			// Apply user-configured overrides
			if cfg != nil {
				result := overrides.Apply(cfg, pkg.DeviceProtocolAta, attrId, sm.DeviceWWN)
				ignored, _ = applyOverrideResult(result, attrModel.Value, &attrModel.Status, &attrModel.StatusReason)
			}

			sm.Attributes[attrId] = &attrModel

			// Propagate failure status to device (matching ProcessAtaSmartInfo behavior)
			// Skip attributes marked as invalid (corrupted data), ignored by config, or ignored by override
			if pkg.AttributeStatusHas(attrModel.Status, pkg.AttributeStatusFailedScrutiny) && !isDevstatIgnored(cfg, attrId) && !ignored {
				sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
			}
		}
	}
}

// generate SmartNvmeAttribute entries from Scrutiny Collector Smart data.
func (sm *Smart) ProcessNvmeSmartInfo(cfg config.Interface, nvmeSmartHealthInformationLog collector.NvmeSmartHealthInformationLog) {
	sm.Attributes = buildNvmeAttributes(&nvmeSmartHealthInformationLog)

	// Apply overrides and find analyzed attribute status
	for attrId, val := range sm.Attributes {
		nvmeAttr := val.(*SmartNvmeAttribute)
		ignored := applyNvmeOverrides(cfg, sm.DeviceWWN, attrId, nvmeAttr)
		if !ignored {
			sm.setDeviceStatusFromNvmeAttribute(nvmeAttr.GetStatus())
		}
	}
}

// setFailedSmartFromAttribute marks the device as failing manufacturer SMART when an
// attribute (not ignored by the caller) carries AttributeStatusFailedSmart.
func (sm *Smart) setFailedSmartFromAttribute(status pkg.AttributeStatus) {
	if pkg.AttributeStatusHas(status, pkg.AttributeStatusFailedSmart) {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedSmart)
	}
}

// setDeviceStatusFromNvmeAttribute folds an NVMe attribute status into the device status,
// keeping manufacturer (SMART) and Scrutiny failures separate.
func (sm *Smart) setDeviceStatusFromNvmeAttribute(status pkg.AttributeStatus) {
	sm.setFailedSmartFromAttribute(status)
	if pkg.AttributeStatusHas(status, pkg.AttributeStatusFailedScrutiny) {
		sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
	}
}

func buildNvmeAttributes(log *collector.NvmeSmartHealthInformationLog) map[string]SmartAttribute {
	return map[string]SmartAttribute{
		"critical_warning":     (&SmartNvmeAttribute{AttributeId: "critical_warning", Value: log.CriticalWarning, Threshold: 0}).PopulateAttributeStatus(),
		"temperature":          (&SmartNvmeAttribute{AttributeId: "temperature", Value: log.Temperature, Threshold: -1}).PopulateAttributeStatus(),
		"available_spare":      (&SmartNvmeAttribute{AttributeId: "available_spare", Value: log.AvailableSpare, Threshold: log.AvailableSpareThreshold}).PopulateAttributeStatus(),
		"percentage_used":      (&SmartNvmeAttribute{AttributeId: "percentage_used", Value: log.PercentageUsed, Threshold: 100}).PopulateAttributeStatus(),
		"data_units_read":      (&SmartNvmeAttribute{AttributeId: "data_units_read", Value: log.DataUnitsRead, Threshold: -1}).PopulateAttributeStatus(),
		"data_units_written":   (&SmartNvmeAttribute{AttributeId: "data_units_written", Value: log.DataUnitsWritten, Threshold: -1}).PopulateAttributeStatus(),
		"host_reads":           (&SmartNvmeAttribute{AttributeId: "host_reads", Value: log.HostReads, Threshold: -1}).PopulateAttributeStatus(),
		"host_writes":          (&SmartNvmeAttribute{AttributeId: "host_writes", Value: log.HostWrites, Threshold: -1}).PopulateAttributeStatus(),
		"controller_busy_time": (&SmartNvmeAttribute{AttributeId: "controller_busy_time", Value: log.ControllerBusyTime, Threshold: -1}).PopulateAttributeStatus(),
		"power_cycles":         (&SmartNvmeAttribute{AttributeId: "power_cycles", Value: log.PowerCycles, Threshold: -1}).PopulateAttributeStatus(),
		"power_on_hours":       (&SmartNvmeAttribute{AttributeId: "power_on_hours", Value: log.PowerOnHours, Threshold: -1}).PopulateAttributeStatus(),
		"unsafe_shutdowns":     (&SmartNvmeAttribute{AttributeId: "unsafe_shutdowns", Value: log.UnsafeShutdowns, Threshold: -1}).PopulateAttributeStatus(),
		"media_errors":         (&SmartNvmeAttribute{AttributeId: "media_errors", Value: log.MediaErrors, Threshold: 0}).PopulateAttributeStatus(),
		"num_err_log_entries":  (&SmartNvmeAttribute{AttributeId: "num_err_log_entries", Value: log.NumErrLogEntries, Threshold: -1}).PopulateAttributeStatus(),
		"warning_temp_time":    (&SmartNvmeAttribute{AttributeId: "warning_temp_time", Value: log.WarningTempTime, Threshold: -1}).PopulateAttributeStatus(),
		"critical_comp_time":   (&SmartNvmeAttribute{AttributeId: "critical_comp_time", Value: log.CriticalCompTime, Threshold: -1}).PopulateAttributeStatus(),
	}
}

func applyNvmeOverrides(cfg config.Interface, deviceWWN string, attrId string, nvmeAttr *SmartNvmeAttribute) bool {
	if cfg == nil {
		return false
	}
	result := overrides.Apply(cfg, pkg.DeviceProtocolNvme, attrId, deviceWWN)
	if result == nil {
		return false
	}
	if result.ShouldIgnore {
		nvmeAttr.Status = pkg.AttributeStatusPassed
		nvmeAttr.StatusReason = result.StatusReason
		return true
	}
	if result.Status != nil {
		nvmeAttr.Status = *result.Status
		nvmeAttr.StatusReason = result.StatusReason
		return false
	}
	if result.WarnAbove == nil && result.FailAbove == nil {
		return false
	}
	thresholdStatus := overrides.ApplyThresholds(result, nvmeAttr.Value)
	if thresholdStatus == nil {
		return false
	}
	nvmeAttr.Status = *thresholdStatus
	if *thresholdStatus == pkg.AttributeStatusPassed {
		nvmeAttr.StatusReason = statusReasonWithinThreshold
	} else {
		nvmeAttr.StatusReason = statusReasonThresholdExceeded
	}
	return false
}

// parseGigabytesProcessed converts a smartctl SCSI error-counter-log "gigabytes_processed"
// string (a decimal number of GB, e.g. "243.990") into a byte count. Returns false if the
// string is empty or cannot be parsed (some drives/vendors omit this field).
func parseGigabytesProcessed(gigabytesProcessed string) (int64, bool) {
	trimmed := strings.TrimSpace(gigabytesProcessed)
	if trimmed == "" {
		return 0, false
	}
	gb, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, false
	}
	return int64(gb * 1e9), true
}

// scsiAttributeNoThreshold is the Threshold value that means "record this attribute but
// never evaluate it", understood by SmartScsiAttribute.PopulateAttributeStatus.
const scsiAttributeNoThreshold int64 = -1

// scsiErrorCounterFields lists the counters every SCSI Error Counter log page reports,
// with the threshold each is evaluated against, or scsiAttributeNoThreshold for the ones
// Scrutiny records without judging. The attribute ID is the page prefix plus the suffix,
// e.g. "read_total_uncorrected_errors".
var scsiErrorCounterFields = []struct {
	value     func(*collector.ScsiErrorCounters) int64
	suffix    string
	threshold int64
}{
	{suffix: "errors_corrected_by_eccfast", threshold: scsiAttributeNoThreshold, value: func(c *collector.ScsiErrorCounters) int64 { return c.ErrorsCorrectedByEccfast }},
	{suffix: "errors_corrected_by_eccdelayed", threshold: scsiAttributeNoThreshold, value: func(c *collector.ScsiErrorCounters) int64 { return c.ErrorsCorrectedByEccdelayed }},
	{suffix: "errors_corrected_by_rereads_rewrites", threshold: 0, value: func(c *collector.ScsiErrorCounters) int64 { return c.ErrorsCorrectedByRereadsRewrites }},
	{suffix: "total_errors_corrected", threshold: scsiAttributeNoThreshold, value: func(c *collector.ScsiErrorCounters) int64 { return c.TotalErrorsCorrected }},
	{suffix: "correction_algorithm_invocations", threshold: scsiAttributeNoThreshold, value: func(c *collector.ScsiErrorCounters) int64 { return c.CorrectionAlgorithmInvocations }},
	{suffix: "total_uncorrected_errors", threshold: 0, value: func(c *collector.ScsiErrorCounters) int64 { return c.TotalUncorrectedErrors }},
}

// addScsiErrorCounterAttributes adds the attributes for one SCSI Error Counter log page
// to attrs. The cumulative byte-processed attribute (the SAS analog to ATA LBAs written/read
// and NVMe data units) is only added when the drive reports a parseable
// "gigabytes_processed" value; some drives and vendors omit the field.
func addScsiErrorCounterAttributes(attrs map[string]SmartAttribute, prefix string, counters *collector.ScsiErrorCounters) {
	for _, field := range scsiErrorCounterFields {
		attributeID := prefix + "_" + field.suffix
		attrs[attributeID] = (&SmartScsiAttribute{AttributeId: attributeID, Value: field.value(counters), Threshold: field.threshold}).PopulateAttributeStatus()
	}
	if bytesProcessed, ok := parseGigabytesProcessed(counters.GigabytesProcessed); ok {
		attributeID := prefix + "_gigabytes_processed"
		attrs[attributeID] = (&SmartScsiAttribute{AttributeId: attributeID, Value: bytesProcessed, Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
	}
}

// scsiSasPhyFields lists the per-PHY error counters of the SAS Protocol log page. All
// four are cumulative transport-error counters: a nonzero value can be years of history
// (a cable reseated long ago), so they are evaluated by trend rather than by absolute
// value, the same way ATA attribute 199 (UltraDMA CRC Error Count) is. The threshold of 0
// is what makes a rising counter visible; ApplyDeltaEvaluation suppresses it again as soon
// as the counter stops moving.
var scsiSasPhyFields = []struct {
	value  func(*collector.ScsiSasPhy) int64
	suffix string
}{
	{suffix: "invalid_dword_count", value: func(p *collector.ScsiSasPhy) int64 { return p.InvalidDwordCount }},
	{suffix: "running_disparity_error_count", value: func(p *collector.ScsiSasPhy) int64 { return p.RunningDisparityErrorCount }},
	{suffix: "loss_of_dword_synchronization_count", value: func(p *collector.ScsiSasPhy) int64 { return p.LossOfDwordSynchronizationCount }},
	{suffix: "phy_reset_problem_count", value: func(p *collector.ScsiSasPhy) int64 { return p.PhyResetProblemCount }},
}

// scsiSasPhyLinkRatePattern matches the link speed inside smartctl's
// negotiated_logical_link_rate string, e.g. "phy enabled; 12 Gbps". The string also
// carries non-numeric states ("phy enabled; unknown", "phy disabled"), which yield no
// attribute rather than a misleading zero.
var scsiSasPhyLinkRatePattern = regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*Gbps`)

// scsiSasPhyAttributePrefix returns the attribute ID prefix for one PHY, e.g.
// "sas_port_0_phy_1". Attribute IDs are per PHY because that is what makes a single bad
// cable, backplane slot or HBA port identifiable; combining ports would average the fault
// away. The thresholds package matches these IDs with its own pattern to generate their
// display metadata (ScsiMetadataFor); it cannot call this, because it is imported here.
func scsiSasPhyAttributePrefix(port int, phy int) string {
	return fmt.Sprintf("sas_port_%d_phy_%d", port, phy)
}

// ParseScsiSasPhyLinkRateMbps converts smartctl's negotiated_logical_link_rate string into
// megabits per second, reporting false when the string carries no speed.
func ParseScsiSasPhyLinkRateMbps(negotiatedLogicalLinkRate string) (int64, bool) {
	match := scsiSasPhyLinkRatePattern.FindStringSubmatch(negotiatedLogicalLinkRate)
	if match == nil {
		return 0, false
	}
	gbps, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}
	return int64(math.Round(gbps * 1000)), true
}

// addScsiSasPhyAttributes adds the per-PHY SAS counters of one PHY to attrs.
func addScsiSasPhyAttributes(attrs map[string]SmartAttribute, phy *collector.ScsiSasPhy) {
	prefix := scsiSasPhyAttributePrefix(phy.Port, phy.Phy)
	for _, field := range scsiSasPhyFields {
		attributeID := prefix + "_" + field.suffix
		attrs[attributeID] = (&SmartScsiAttribute{AttributeId: attributeID, Value: field.value(phy), Threshold: 0}).PopulateAttributeStatus()
	}
	if linkRateMbps, ok := ParseScsiSasPhyLinkRateMbps(phy.NegotiatedLogicalLinkRate); ok {
		attributeID := prefix + "_negotiated_link_rate_mbps"
		attrs[attributeID] = (&SmartScsiAttribute{AttributeId: attributeID, Value: linkRateMbps, Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
	}
}

// scsiEnvironmentalTemperatureFields lists the per-sensor lifetime temperature extremes of
// the Environmental Reports log page. The attribute ID is the sensor key smartctl reported
// plus the suffix, e.g. "temperature_1_lifetime_maximum", so a drive with several sensors
// keeps them apart.
var scsiEnvironmentalTemperatureFields = []struct {
	value  func(*collector.ScsiTemperatureData) int64
	suffix string
}{
	{suffix: "lifetime_maximum", value: func(t *collector.ScsiTemperatureData) int64 { return t.LifetimeMaximum }},
	{suffix: "lifetime_minimum", value: func(t *collector.ScsiTemperatureData) int64 { return t.LifetimeMinimum }},
	{suffix: "maximum_since_power_on", value: func(t *collector.ScsiTemperatureData) int64 { return t.MaximumSincePowerOn }},
	{suffix: "minimum_since_power_on", value: func(t *collector.ScsiTemperatureData) int64 { return t.MinimumSincePowerOn }},
}

// scsiEnvironmentalSensorKeyPattern matches the sensor keys of the Environmental Reports log
// page that this code understands, e.g. "temperature_1". The page can also report humidity
// sensors, which are left alone.
var scsiEnvironmentalSensorKeyPattern = regexp.MustCompile(`^temperature_[0-9]+$`)

// addScsiEnvironmentalAttributes adds the lifetime and since-power-on temperature extremes
// of every temperature sensor the drive reported. The drive tracks these itself, so they
// survive Scrutiny downtime and reach further back than its own temperature history.
func addScsiEnvironmentalAttributes(attrs map[string]SmartAttribute, environmentalReports map[string]collector.ScsiTemperatureData) {
	for sensorKey, temperature := range environmentalReports {
		if !scsiEnvironmentalSensorKeyPattern.MatchString(sensorKey) {
			continue
		}
		for _, field := range scsiEnvironmentalTemperatureFields {
			attributeID := sensorKey + "_" + field.suffix
			attrs[attributeID] = (&SmartScsiAttribute{AttributeId: attributeID, Value: field.value(&temperature), Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
		}
	}
}

// scsiBackgroundScanProgressPattern matches smartctl's background scan progress string,
// e.g. "0.00%".
var scsiBackgroundScanProgressPattern = regexp.MustCompile(`^\s*([0-9]+(?:\.[0-9]+)?)\s*%`)

// addScsiBackgroundScanAttributes adds the Background Medium Scan counters. The drive runs
// this scan on its own schedule, independently of Scrutiny's self-tests, so the scan counts
// are how a user sees whether the drive is still checking its own media. None of them are a
// verdict on health: the errors a scan finds surface in the verify error counters.
func addScsiBackgroundScanAttributes(attrs map[string]SmartAttribute, backgroundScan *collector.ScsiBackgroundScan) {
	status := backgroundScan.Status
	for _, counter := range []struct {
		attributeID string
		value       int64
	}{
		{"background_scans_performed", int64(status.NumberScansPerformed)},
		{"background_medium_scans_performed", int64(status.NumberMediumScansPerformed)},
		{"background_scan_status", int64(status.Value)},
	} {
		attrs[counter.attributeID] = (&SmartScsiAttribute{AttributeId: counter.attributeID, Value: counter.value, Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
	}

	// The drive's own wording for the current state ("waiting until BMS interval timer
	// expires") cannot be an attribute value, which is an int64, so it rides in the status
	// reason of the status attribute. That field is persisted, is carried through
	// downsampling by fn: last, and reaches the API response; the web UI surfaces it as the
	// tooltip on the attribute's status rather than as a column of its own. A user override
	// on this attribute replaces the reason with the override's own, which is the cost of
	// borrowing the field instead of adding one.
	if status.String != "" {
		if statusAttribute, ok := attrs["background_scan_status"].(*SmartScsiAttribute); ok {
			statusAttribute.StatusReason = status.String
		}
	}

	// Progress is only meaningful while a scan is running, and is reported as a percentage
	// string. Rounded to whole percent: the attribute is an int64, and sub-percent progress
	// of a scan that takes hours is noise.
	if match := scsiBackgroundScanProgressPattern.FindStringSubmatch(status.ScanProgress); match != nil {
		if progress, err := strconv.ParseFloat(match[1], 64); err == nil {
			attrs["background_scan_progress_percent"] = (&SmartScsiAttribute{AttributeId: "background_scan_progress_percent", Value: int64(math.Round(progress)), Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
		}
	}
}

// addScsiStartStopCycleAttributes adds the mechanical wear counters of the Start-Stop Cycle
// Counter log page. The threshold of each counter is the manufacturer's rated lifetime count
// for it, which is what makes "44 of 50000 start/stop cycles" readable in the UI and fails
// the attribute once the drive is used past what it was rated for. A drive that reports a
// counter without its rated limit gets no threshold rather than a zero one.
func addScsiStartStopCycleAttributes(attrs map[string]SmartAttribute, startStopCycleCounter *collector.ScsiStartStopCycleCounter) {
	for _, counter := range []struct {
		accumulated *int64
		specified   *int64
		attributeID string
	}{
		{startStopCycleCounter.AccumulatedStartStopCycles, startStopCycleCounter.SpecifiedCycleCountOverDeviceLifetime, "start_stop_cycles"},
		{startStopCycleCounter.AccumulatedLoadUnloadCycles, startStopCycleCounter.SpecifiedLoadUnloadCountOverDeviceLifetime, "load_unload_cycles"},
	} {
		// A drive can support the page and still not report this particular counter.
		if counter.accumulated == nil {
			continue
		}
		threshold := scsiAttributeNoThreshold
		if counter.specified != nil && *counter.specified > 0 {
			threshold = *counter.specified
		}
		attrs[counter.attributeID] = (&SmartScsiAttribute{AttributeId: counter.attributeID, Value: *counter.accumulated, Threshold: threshold}).PopulateAttributeStatus()
	}
}

func addScsiGeneralStatistics(attrs map[string]SmartAttribute, stats *collector.ScsiGeneralStatistics) {
	add := func(id string, value int64) {
		attrs[id] = (&SmartScsiAttribute{AttributeId: id, Value: value, Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus()
	}
	if reads, err := stats.GeneralAccess.ReadCommands.Int64(); err == nil && reads >= 0 {
		add("number_of_read_commands", reads)
	}
	if writes, err := stats.GeneralAccess.WriteCommands.Int64(); err == nil && writes >= 0 {
		add("number_of_write_commands", writes)
	}

	// SPC time interval descriptor: each interval lasts integer * 10^(-exponent)
	// seconds. A 64-bit count times a 32-bit integer fits in 29 decimal digits.
	// Bound the exponent before computing the divisor and truncate only once.
	count, err := strconv.ParseUint(stats.IdleTime.Intervals.String(), 10, 64)
	if err != nil {
		return
	}
	integer, err := strconv.ParseUint(stats.TimeInterval.Integer.String(), 10, 32)
	if err != nil || integer == 0 {
		return
	}
	exponent, err := stats.TimeInterval.Exponent.Int64()
	if err != nil || exponent < 0 || exponent > 29 {
		return
	}
	seconds := new(big.Int).SetUint64(count)
	seconds.Mul(seconds, new(big.Int).SetUint64(integer))
	seconds.Quo(seconds, new(big.Int).Exp(big.NewInt(10), big.NewInt(exponent), nil))
	if seconds.IsInt64() {
		add("idle_time_seconds", seconds.Int64())
	}
}

// buildScsiAttributes builds every SCSI attribute from collector data. It is the single
// source of truth for the SCSI attribute set, shared by ProcessScsiSmartInfo (legacy
// InfluxDB migration path) and processScsiSmartInfoWithOverrides (ingestion path), which
// differ only in how overrides are applied afterwards.
func buildScsiAttributes(temperature int64, defectGrownList int64, scsiErrorCounterLog *collector.ScsiErrorCounterLog, enduranceUsed *collector.ScsiEnduranceUsed, sasPhys []collector.ScsiSasPhy, environmentalReports map[string]collector.ScsiTemperatureData, backgroundScan *collector.ScsiBackgroundScan, startStopCycleCounter *collector.ScsiStartStopCycleCounter, stats *collector.ScsiGeneralStatistics) map[string]SmartAttribute {
	attrs := map[string]SmartAttribute{
		"temperature":            (&SmartScsiAttribute{AttributeId: "temperature", Value: temperature, Threshold: scsiAttributeNoThreshold}).PopulateAttributeStatus(),
		"scsi_grown_defect_list": (&SmartScsiAttribute{AttributeId: "scsi_grown_defect_list", Value: defectGrownList, Threshold: 0}).PopulateAttributeStatus(),
	}

	addScsiErrorCounterAttributes(attrs, "read", &scsiErrorCounterLog.Read)
	addScsiErrorCounterAttributes(attrs, "write", &scsiErrorCounterLog.Write)

	// Only drives that support the Verify Error Counter log page (0x05) report it, so its
	// attributes are absent rather than zero on drives that do not. Its counters carry the
	// same thresholds as read and write, but their metadata asks for delta evaluation: they
	// are cumulative and often already nonzero on a healthy drive, so ApplyDeltaEvaluation
	// clears the warning again as soon as a counter stops moving.
	if scsiErrorCounterLog.Verify != nil {
		addScsiErrorCounterAttributes(attrs, "verify", scsiErrorCounterLog.Verify)
	}

	// One attribute set per PHY of per port. A drive reports a PHY whether or not anything
	// is attached to it, and an unattached PHY has all-zero counters, so no filtering is
	// needed here: its counters are real and simply never move.
	for i := range sasPhys {
		addScsiSasPhyAttributes(attrs, &sasPhys[i])
	}

	addScsiEnvironmentalAttributes(attrs, environmentalReports)

	// Optional log pages are absent on drives that do not support them.
	if backgroundScan != nil {
		addScsiBackgroundScanAttributes(attrs, backgroundScan)
	}
	if startStopCycleCounter != nil {
		addScsiStartStopCycleAttributes(attrs, startStopCycleCounter)
	}
	if stats != nil {
		addScsiGeneralStatistics(attrs, stats)
	}

	// SAS SSD endurance indicator (Solid State Media log page 0x11). Reuses the "percentage_used"
	// attribute ID shared with NVMe so downstream endurance/workload consumers require no
	// protocol-specific branching. Only populated when the drive reports it (SAS SSDs only);
	// enduranceUsed is nil for SAS/SATA HDDs and SSDs that don't support this log page.
	if enduranceUsed != nil {
		attrs["percentage_used"] = (&SmartScsiAttribute{AttributeId: "percentage_used", Value: enduranceUsed.CurrentPercent, Threshold: 100}).PopulateAttributeStatus()
	}

	return attrs
}

// ProcessScsiSmartInfo generates SmartScsiAttribute entries from Scrutiny Collector Smart
// data. It is the InfluxDB migration path, which reconstructs attributes from pre-InfluxDB
// records: those carry the grown defect count and the read/write error counters only, so
// every later SCSI log page is absent by definition.
func (sm *Smart) ProcessScsiSmartInfo(cfg config.Interface, defectGrownList int64, scsiErrorCounterLog *collector.ScsiErrorCounterLog) {
	sm.Attributes = buildScsiAttributes(sm.Temp, defectGrownList, scsiErrorCounterLog, nil, nil, nil, nil, nil, nil)

	// Apply overrides and find analyzed attribute status
	for attrId, val := range sm.Attributes {
		var ignored bool

		// Get the value based on attribute type
		if scsiAttr, ok := val.(*SmartScsiAttribute); ok && cfg != nil {
			// Apply user-configured overrides
			result := overrides.Apply(cfg, pkg.DeviceProtocolScsi, attrId, sm.DeviceWWN)
			ignored, _ = applyOverrideResult(result, scsiAttr.Value, &scsiAttr.Status, &scsiAttr.StatusReason)
		}

		if pkg.AttributeStatusHas(val.GetStatus(), pkg.AttributeStatusFailedScrutiny) && !ignored {
			sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
		}
	}
}

// processAtaSmartInfoWithOverrides generates SmartAtaAttribute entries using pre-merged overrides.
func (sm *Smart) processAtaSmartInfoWithOverrides(cfg config.Interface, modelFamily string, modelName string, isAtaSsd bool, tableItems []collector.AtaSmartAttributesTableItem, mergedOverrides []overrides.AttributeOverride) {
	profile := consumerDriveProfileForDevice(cfg, modelFamily, modelName)
	for _, collectorAttr := range tableItems {
		attrModel := SmartAtaAttribute{
			AttributeId: collectorAttr.ID,
			Name:        collectorAttr.Name,
			Value:       collectorAttr.Value,
			Worst:       collectorAttr.Worst,
			Threshold:   collectorAttr.Thresh,
			RawValue:    collectorAttr.Raw.Value,
			RawString:   collectorAttr.Raw.String,
			WhenFailed:  collectorAttr.WhenFailed,
		}

		// Apply metadata transforms
		if smartMetadata, ok := thresholds.AtaMetadata[collectorAttr.ID]; ok {
			if smartMetadata.Transform != nil {
				attrModel.TransformedValue = smartMetadata.Transform(attrModel.Value, attrModel.RawValue, attrModel.RawString)
			}
		}
		attrModel.PopulateAttributeStatus(profile, isAtaSsd)

		attrIdStr := strconv.Itoa(collectorAttr.ID)

		// Apply merged overrides (config + database)
		result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolAta, attrIdStr, sm.DeviceID, sm.DeviceWWN)
		ignored, forcedFailure := applyOverrideResult(result, attrModel.RawValue, &attrModel.Status, &attrModel.StatusReason)
		if forcedFailure {
			sm.HasForcedFailure = true
		}

		sm.Attributes[attrIdStr] = &attrModel

		transient := IsTransientAtaAttribute(cfg, collectorAttr.ID)

		// Only propagate failure if not transient AND not ignored
		if !transient && !ignored {
			sm.setFailedSmartFromAttribute(attrModel.Status)
		}

		if pkg.AttributeStatusHas(attrModel.Status, pkg.AttributeStatusFailedScrutiny) && !transient && !ignored {
			sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
		}
	}
}

func consumerDriveProfilesEnabled(cfg config.Interface) bool {
	if cfg == nil {
		return true
	}
	key := config.DB_USER_SETTINGS_SUBKEY + ".metrics.consumer_drive_profiles_enabled"
	if !cfg.IsSet(key) {
		return true
	}
	return cfg.GetBool(key)
}

// consumerDriveProfileForDevice resolves the applied consumer drive profile for
// an ATA device, honoring the global toggle and the per-family denylist.
func consumerDriveProfileForDevice(cfg config.Interface, modelFamily string, modelName string) *thresholds.ConsumerDriveProfile {
	if !consumerDriveProfilesEnabled(cfg) {
		return nil
	}
	var denied map[string]struct{}
	if cfg != nil {
		denied = thresholds.ParseConsumerDriveProfileDenylist(
			cfg.GetString(config.DB_USER_SETTINGS_SUBKEY + ".metrics.consumer_drive_profiles_denylist"))
	}
	match := thresholds.MatchConsumerDriveProfile(pkg.DeviceProtocolAta, modelFamily, modelName, denied)
	if match == nil || !match.Applied {
		return nil
	}
	return match.Profile
}

// processAtaDeviceStatisticsWithOverrides extracts device statistics using pre-merged overrides.
func (sm *Smart) processAtaDeviceStatisticsWithOverrides(cfg config.Interface, deviceStatistics collector.SmartInfo, mergedOverrides []overrides.AttributeOverride) {
	for _, page := range deviceStatistics.AtaDeviceStatistics.Pages {
		for _, stat := range page.Table {
			if !stat.Flags.Valid {
				continue
			}

			attrId := fmt.Sprintf("devstat_%d_%d", page.Number, stat.Offset)

			attrModel := SmartAtaDeviceStatAttribute{
				AttributeId: attrId,
				Value:       stat.Value,
			}

			attrModel.PopulateAttributeStatus()

			// Apply merged overrides (config + database)
			result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolAta, attrId, sm.DeviceID, sm.DeviceWWN)
			ignored, forcedFailure := applyOverrideResult(result, attrModel.Value, &attrModel.Status, &attrModel.StatusReason)
			if forcedFailure {
				sm.HasForcedFailure = true
			}

			sm.Attributes[attrId] = &attrModel

			if pkg.AttributeStatusHas(attrModel.Status, pkg.AttributeStatusFailedScrutiny) && !isDevstatIgnored(cfg, attrId) && !ignored {
				sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
			}
		}
	}
}

// buildFarmAttributeValues flattens the populated pages of a Seagate FARM log into a
// map of attribute ID -> value. Absent pages contribute no entries.
func buildFarmAttributeValues(farmLog *collector.SeagateFarmLog) map[string]int64 {
	farmAttrs := map[string]int64{}

	if farmLog.DriveInfo != nil {
		farmAttrs["farm_poh"] = farmLog.DriveInfo.Poh
		farmAttrs["farm_spoh"] = farmLog.DriveInfo.Spoh
		farmAttrs["farm_head_flight_hours"] = farmLog.DriveInfo.HeadFlightHours
		farmAttrs["farm_head_load_events"] = farmLog.DriveInfo.HeadLoadEvents
		farmAttrs["farm_power_cycle_count"] = farmLog.DriveInfo.PowerCycleCount
	}

	if farmLog.Workload != nil {
		farmAttrs["farm_total_read_commands"] = farmLog.Workload.TotalReadCommands
		farmAttrs["farm_total_write_commands"] = farmLog.Workload.TotalWriteCommands
		farmAttrs["farm_logical_sectors_written"] = farmLog.Workload.LogicalSectorsWritten
		farmAttrs["farm_logical_sectors_read"] = farmLog.Workload.LogicalSectorsRead
	}

	if farmLog.Errors != nil {
		farmAttrs["farm_unrecoverable_read_errors"] = farmLog.Errors.NumberOfUnrecoverableReadErrors
		farmAttrs["farm_unrecoverable_write_errors"] = farmLog.Errors.NumberOfUnrecoverableWriteErrors
		farmAttrs["farm_reallocated_sectors"] = farmLog.Errors.NumberOfReallocatedSectors
		farmAttrs["farm_reallocation_candidates"] = farmLog.Errors.NumberOfReallocatedCandidateSectors
		farmAttrs["farm_crc_errors"] = farmLog.Errors.TotalCrcErrors
		farmAttrs["farm_command_timeouts"] = farmLog.Errors.CommandTimeOutCountTotal
	}

	if farmLog.Environ != nil {
		farmAttrs["farm_current_temperature"] = farmLog.Environ.CurentTemp
		farmAttrs["farm_highest_temperature"] = farmLog.Environ.HighestTemp
		farmAttrs["farm_lowest_temperature"] = farmLog.Environ.LowestTemp
	}

	return farmAttrs
}

// processFarmDataWithOverrides extracts Seagate FARM attributes using pre-merged overrides.
func (sm *Smart) processFarmDataWithOverrides(cfg config.Interface, farmLog *collector.SeagateFarmLog, mergedOverrides []overrides.AttributeOverride) {
	farmAttrs := buildFarmAttributeValues(farmLog)

	for attrId, value := range farmAttrs {
		attrModel := SmartFarmAttribute{
			AttributeId: attrId,
			Value:       value,
		}

		attrModel.PopulateAttributeStatus()

		// Apply merged overrides (config + database)
		result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolAta, attrId, sm.DeviceID, sm.DeviceWWN)
		ignored, forcedFailure := applyOverrideResult(result, attrModel.Value, &attrModel.Status, &attrModel.StatusReason)
		if forcedFailure {
			sm.HasForcedFailure = true
		}

		sm.Attributes[attrId] = &attrModel

		if pkg.AttributeStatusHas(attrModel.Status, pkg.AttributeStatusFailedScrutiny) && !ignored {
			sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
		}
	}
}

// processNvmeSmartInfoWithOverrides generates SmartNvmeAttribute entries using pre-merged overrides.
func (sm *Smart) processNvmeSmartInfoWithOverrides(cfg config.Interface, nvmeSmartHealthInformationLog collector.NvmeSmartHealthInformationLog, mergedOverrides []overrides.AttributeOverride) {
	sm.Attributes = map[string]SmartAttribute{
		"critical_warning":     (&SmartNvmeAttribute{AttributeId: "critical_warning", Value: nvmeSmartHealthInformationLog.CriticalWarning, Threshold: 0}).PopulateAttributeStatus(),
		"temperature":          (&SmartNvmeAttribute{AttributeId: "temperature", Value: nvmeSmartHealthInformationLog.Temperature, Threshold: -1}).PopulateAttributeStatus(),
		"available_spare":      (&SmartNvmeAttribute{AttributeId: "available_spare", Value: nvmeSmartHealthInformationLog.AvailableSpare, Threshold: nvmeSmartHealthInformationLog.AvailableSpareThreshold}).PopulateAttributeStatus(),
		"percentage_used":      (&SmartNvmeAttribute{AttributeId: "percentage_used", Value: nvmeSmartHealthInformationLog.PercentageUsed, Threshold: 100}).PopulateAttributeStatus(),
		"data_units_read":      (&SmartNvmeAttribute{AttributeId: "data_units_read", Value: nvmeSmartHealthInformationLog.DataUnitsRead, Threshold: -1}).PopulateAttributeStatus(),
		"data_units_written":   (&SmartNvmeAttribute{AttributeId: "data_units_written", Value: nvmeSmartHealthInformationLog.DataUnitsWritten, Threshold: -1}).PopulateAttributeStatus(),
		"host_reads":           (&SmartNvmeAttribute{AttributeId: "host_reads", Value: nvmeSmartHealthInformationLog.HostReads, Threshold: -1}).PopulateAttributeStatus(),
		"host_writes":          (&SmartNvmeAttribute{AttributeId: "host_writes", Value: nvmeSmartHealthInformationLog.HostWrites, Threshold: -1}).PopulateAttributeStatus(),
		"controller_busy_time": (&SmartNvmeAttribute{AttributeId: "controller_busy_time", Value: nvmeSmartHealthInformationLog.ControllerBusyTime, Threshold: -1}).PopulateAttributeStatus(),
		"power_cycles":         (&SmartNvmeAttribute{AttributeId: "power_cycles", Value: nvmeSmartHealthInformationLog.PowerCycles, Threshold: -1}).PopulateAttributeStatus(),
		"power_on_hours":       (&SmartNvmeAttribute{AttributeId: "power_on_hours", Value: nvmeSmartHealthInformationLog.PowerOnHours, Threshold: -1}).PopulateAttributeStatus(),
		"unsafe_shutdowns":     (&SmartNvmeAttribute{AttributeId: "unsafe_shutdowns", Value: nvmeSmartHealthInformationLog.UnsafeShutdowns, Threshold: -1}).PopulateAttributeStatus(),
		"media_errors":         (&SmartNvmeAttribute{AttributeId: "media_errors", Value: nvmeSmartHealthInformationLog.MediaErrors, Threshold: 0}).PopulateAttributeStatus(),
		"num_err_log_entries":  (&SmartNvmeAttribute{AttributeId: "num_err_log_entries", Value: nvmeSmartHealthInformationLog.NumErrLogEntries, Threshold: -1}).PopulateAttributeStatus(),
		"warning_temp_time":    (&SmartNvmeAttribute{AttributeId: "warning_temp_time", Value: nvmeSmartHealthInformationLog.WarningTempTime, Threshold: -1}).PopulateAttributeStatus(),
		"critical_comp_time":   (&SmartNvmeAttribute{AttributeId: "critical_comp_time", Value: nvmeSmartHealthInformationLog.CriticalCompTime, Threshold: -1}).PopulateAttributeStatus(),
	}

	// Apply overrides and find analyzed attribute status
	for attrId, val := range sm.Attributes {
		nvmeAttr := val.(*SmartNvmeAttribute)

		// Apply merged overrides (config + database)
		result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolNvme, attrId, sm.DeviceID, sm.DeviceWWN)
		ignored, forcedFailure := applyOverrideResult(result, nvmeAttr.Value, &nvmeAttr.Status, &nvmeAttr.StatusReason)
		if forcedFailure {
			sm.HasForcedFailure = true
		}

		if !ignored {
			sm.setDeviceStatusFromNvmeAttribute(nvmeAttr.GetStatus())
		}
	}
}

// ApplyDeltaEvaluation suppresses warnings/failures for cumulative counter attributes
// (like UltraDMA CRC Error Count, or the SAS PHY error counters) when the value hasn't
// increased since the previous measurement. This prevents false positives from historical
// errors that are no longer actively occurring.
// previousValues maps attribute ID strings to their previous evaluated values.
// Only applies to attributes with UseDeltaEvaluation=true in their protocol's metadata.
func (sm *Smart) ApplyDeltaEvaluation(previousValues map[string]int64, mergedOverrides []overrides.AttributeOverride) {
	if len(previousValues) == 0 {
		return
	}

	deltaApplied := false
	for _, attr := range sm.Attributes {
		if sm.suppressDeltaIfUnchanged(attr, previousValues, mergedOverrides) {
			deltaApplied = true
		}
	}

	// If we suppressed any attribute statuses, recalculate device status
	if deltaApplied {
		sm.recalculateDeviceStatus()
	}
}

// suppressDeltaIfUnchanged downgrades a warning/failing cumulative-counter attribute to
// passed when its value is unchanged from the previous measurement. It returns true when a
// suppression was applied. Manufacturer SMART failures and non-delta attributes are left alone.
func (sm *Smart) suppressDeltaIfUnchanged(attr SmartAttribute, previousValues map[string]int64, mergedOverrides []overrides.AttributeOverride) bool {
	attributeID, useDelta := deltaEvaluatedAttributeID(attr)
	if !useDelta {
		return false
	}

	// A user rule on this attribute decides its status, not a trend heuristic: suppressing a
	// fail_above, force_status or acknowledgement result here would silently undo what the
	// user asked for. An override row that sets none of those does nothing, so it must not
	// disable suppression either.
	if overrides.ApplyWithOverrides(mergedOverrides, sm.DeviceProtocol, attributeID, sm.DeviceID, sm.DeviceWWN).IsLoadBearing() {
		return false
	}

	currentValue, ok := AttributeThresholdValue(attr)
	if !ok {
		return false
	}

	status := attr.GetStatus()

	// Only suppress Scrutiny-evaluated warnings/failures, never manufacturer SMART failures
	if pkg.AttributeStatusHas(status, pkg.AttributeStatusFailedSmart) {
		return false
	}

	// Only act on attributes that are currently warning or failing
	if status == pkg.AttributeStatusPassed {
		return false
	}

	// A counter with no previous value carries no trend, but it is not suppressed: the
	// previous submission can be missing the counter because the drive failed to report the
	// log page for one collection, and on a marginal SAS link that is exactly when the page
	// read times out. Suppressing it would let a counter climb unseen across alternating
	// collections. The cost is that a counter arriving already nonzero fails once and clears
	// on the next collection, the same as a newly added drive's first submission.
	prevValue, hasPrevious := previousValues[attributeID]
	if !hasPrevious || currentValue != prevValue {
		return false
	}

	// The value hasn't changed, suppress the warning
	return setAttributeStatus(attr, pkg.AttributeStatusPassed, statusReasonCumulativeCounterUnchanged)
}

// deltaEvaluatedAttributeID returns the key an attribute is tracked under in the previous
// values map, and whether its protocol metadata asks for delta evaluation. ATA attributes
// are keyed by their numeric ID rendered as a string; SCSI attributes by their ID directly.
func deltaEvaluatedAttributeID(attr SmartAttribute) (string, bool) {
	switch typed := attr.(type) {
	case *SmartAtaAttribute:
		metadata, ok := thresholds.AtaMetadata[typed.AttributeId]
		return strconv.Itoa(typed.AttributeId), ok && metadata.UseDeltaEvaluation
	case *SmartScsiAttribute:
		metadata, ok := thresholds.ScsiMetadataFor(typed.AttributeId)
		return typed.AttributeId, ok && metadata.UseDeltaEvaluation
	default:
		return "", false
	}
}

// setAttributeStatus writes a status and reason onto any attribute type, reporting false for
// a type it does not know, so a caller never treats an unwritten attribute as changed.
func setAttributeStatus(attr SmartAttribute, status pkg.AttributeStatus, reason string) bool {
	switch typed := attr.(type) {
	case *SmartAtaAttribute:
		typed.Status, typed.StatusReason = status, reason
	case *SmartAtaDeviceStatAttribute:
		typed.Status, typed.StatusReason = status, reason
	case *SmartFarmAttribute:
		typed.Status, typed.StatusReason = status, reason
	case *SmartNvmeAttribute:
		typed.Status, typed.StatusReason = status, reason
	case *SmartScsiAttribute:
		typed.Status, typed.StatusReason = status, reason
	default:
		return false
	}
	return true
}

// recalculateDeviceStatus re-aggregates device status from individual attribute statuses.
// Preserves manufacturer SMART failure status, only recalculates Scrutiny status.
func (sm *Smart) recalculateDeviceStatus() {
	// Preserve manufacturer SMART failure if set
	newStatus := pkg.DeviceStatusPassed
	if pkg.DeviceStatusHas(sm.Status, pkg.DeviceStatusFailedSmart) {
		newStatus = pkg.DeviceStatusSet(newStatus, pkg.DeviceStatusFailedSmart)
	}

	for _, attr := range sm.Attributes {
		if pkg.AttributeStatusHas(attr.GetStatus(), pkg.AttributeStatusFailedScrutiny) {
			newStatus = pkg.DeviceStatusSet(newStatus, pkg.DeviceStatusFailedScrutiny)
			break
		}
	}

	sm.Status = newStatus
}

// rolloverCrossCheckMarginHours is the slack allowed when comparing Power-On Hours against
// other hour-counters (FARM, Head Flying Hours). Differences smaller than this are treated as
// normal unit/rounding noise rather than a rollover, to avoid false positives across vendors.
const rolloverCrossCheckMarginHours = 100

// parseHoursFromRaw extracts an hours value from a SMART raw value/string. It mirrors the
// parsing used by the attribute 9 (Power-On Hours) Transform: smartctl "h+m+s" form
// (e.g. "1730h+05m+02.453s"), the parenthetical "(NNNN hours)" form, and falls back to the
// numeric raw value (masking the lower 32 bits when extra data is packed in the upper bytes).
func parseHoursFromRaw(rawValue int64, rawString string) int64 {
	if hours, ok := parseHoursFromHmsString(rawString); ok {
		return hours
	}
	if hours, ok := parseHoursFromParenString(rawString); ok {
		return hours
	}

	// Packed 48-bit raw value with extra data in the upper bytes; hours are the lower 32 bits.
	if rawValue > 0xFFFFFFFF {
		return rawValue & 0xFFFFFFFF
	}

	return rawValue
}

// parseHoursFromHmsString parses the smartctl "h+m+s" form (e.g. "1730h+05m+02.453s").
func parseHoursFromHmsString(rawString string) (int64, bool) {
	hIdx := strings.Index(rawString, "h+")
	if hIdx <= 0 {
		return 0, false
	}
	hours, err := strconv.ParseInt(rawString[:hIdx], 10, 64)
	if err != nil {
		return 0, false
	}
	return hours, true
}

// parseHoursFromParenString parses the smartctl parenthetical form (e.g. "103800 (1730 hours)").
func parseHoursFromParenString(rawString string) (int64, bool) {
	if !strings.Contains(rawString, "hours)") {
		return 0, false
	}
	parenStart := strings.Index(rawString, "(")
	if parenStart < 0 {
		return 0, false
	}
	inner := rawString[parenStart+1:]
	spaceIdx := strings.Index(inner, " ")
	if spaceIdx <= 0 {
		return 0, false
	}
	hours, err := strconv.ParseInt(inner[:spaceIdx], 10, 64)
	if err != nil {
		return 0, false
	}
	return hours, true
}

// DetectPowerOnHoursRollover flags attribute 9 (Power-On Hours) with a Scrutiny warning when
// the value appears to have rolled over. Older ATA drives store Power-On Hours in a 16-bit
// counter that wraps to 0 after 65535 hours (~7.5 years), silently corrupting the value.
//
// Two signals are used:
//  1. History: Power-On Hours is monotonic in normal operation, so a decrease since the previous
//     submission indicates a wrap/reset (catches the wrap moment). previousSmart may be nil.
//  2. Cross-attribute: hour-counters that should never exceed true Power-On Hours (Seagate FARM
//     power-on/spindle/head-flight hours, and ATA Head Flying Hours). If any exceeds the current
//     Power-On Hours by more than rolloverCrossCheckMarginHours, the counter has wrapped (persists
//     after the wrap moment).
//
// The detection only raises a warning (data artifact, not a failure) and never changes device
// status; recalculateDeviceStatus only reacts to FailedScrutiny.
func (sm *Smart) DetectPowerOnHoursRollover(previousSmart *Smart) {
	if sm.DeviceProtocol != pkg.DeviceProtocolAta {
		return
	}

	poh, ok := sm.Attributes["9"].(*SmartAtaAttribute)
	if !ok {
		return
	}
	currentPoH := poh.TransformedValue
	if currentPoH <= 0 {
		return
	}

	reason := sm.rolloverReasonFromHistory(currentPoH, previousSmart)
	if reason == "" {
		reason = sm.rolloverReasonFromCrossCheck(currentPoH)
	}
	if reason == "" {
		return
	}

	poh.Status = pkg.AttributeStatusSet(poh.Status, pkg.AttributeStatusWarningScrutiny)
	if poh.StatusReason != "" {
		poh.StatusReason += "; " + reason
	} else {
		poh.StatusReason = reason
	}
}

// rolloverReasonFromHistory returns a rollover reason when Power-On Hours decreased since the
// previous submission (a monotonic violation), or "" otherwise.
func (sm *Smart) rolloverReasonFromHistory(currentPoH int64, previousSmart *Smart) string {
	if previousSmart == nil {
		return ""
	}
	prevPoH, ok := previousSmart.Attributes["9"].(*SmartAtaAttribute)
	if !ok || prevPoH.TransformedValue <= 0 || currentPoH >= prevPoH.TransformedValue {
		return ""
	}
	return fmt.Sprintf("Power-On Hours decreased from %dh to %dh (possible 16-bit counter rollover)", prevPoH.TransformedValue, currentPoH)
}

// rolloverReasonFromCrossCheck returns a rollover reason when an hours-counter that should never
// exceed true Power-On Hours (FARM power-on/spindle/head-flight hours, or ATA Head Flying Hours)
// exceeds the current Power-On Hours by more than the margin, or "" otherwise.
func (sm *Smart) rolloverReasonFromCrossCheck(currentPoH int64) string {
	bestSource := ""
	var bestHours int64
	consider := func(source string, hours int64) {
		if hours > bestHours {
			bestHours = hours
			bestSource = source
		}
	}

	farmSources := []struct{ id, source string }{
		{"farm_poh", "FARM Power-On Hours"},
		{"farm_spoh", "FARM Spindle Power-On Hours"},
		{"farm_head_flight_hours", "FARM Head Flight Hours"},
	}
	for _, c := range farmSources {
		if farmAttr, ok := sm.Attributes[c.id].(*SmartFarmAttribute); ok {
			consider(c.source, farmAttr.Value)
		}
	}
	if headFlying, ok := sm.Attributes["240"].(*SmartAtaAttribute); ok {
		consider("Head Flying Hours", parseHoursFromRaw(headFlying.RawValue, headFlying.RawString))
	}

	if bestHours > currentPoH+rolloverCrossCheckMarginHours {
		return fmt.Sprintf("Power-On Hours (%dh) is below %s (%dh); possible 16-bit counter rollover", currentPoH, bestSource, bestHours)
	}
	return ""
}

// processScsiSmartInfoWithOverrides generates SmartScsiAttribute entries using pre-merged overrides.
func (sm *Smart) processScsiSmartInfoWithOverrides(info *collector.SmartInfo, mergedOverrides []overrides.AttributeOverride) {
	sm.Attributes = buildScsiAttributes(sm.Temp, info.ScsiGrownDefectList, &info.ScsiErrorCounterLog, info.ScsiEnduranceUsed, info.ScsiSasPhys, info.ScsiEnvironmentalReports, info.ScsiBackgroundScan, info.ScsiStartStopCycleCounter, info.ScsiGeneralStatistics)

	// Apply overrides and find analyzed attribute status
	for attrId, val := range sm.Attributes {
		var ignored bool

		if scsiAttr, ok := val.(*SmartScsiAttribute); ok {
			// Apply merged overrides (config + database)
			result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolScsi, attrId, sm.DeviceID, sm.DeviceWWN)
			var forcedFailure bool
			ignored, forcedFailure = applyOverrideResult(result, scsiAttr.Value, &scsiAttr.Status, &scsiAttr.StatusReason)
			if forcedFailure {
				sm.HasForcedFailure = true
			}
		}

		if pkg.AttributeStatusHas(val.GetStatus(), pkg.AttributeStatusFailedScrutiny) && !ignored {
			sm.Status = pkg.DeviceStatusSet(sm.Status, pkg.DeviceStatusFailedScrutiny)
		}
	}
}
