package measurements

import (
	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/analogj/scrutiny/webapp/backend/pkg/overrides"
	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
)

const (
	emmcLifeTimeNearEnd  = 10 // 90-100% of the estimated life is used
	emmcLifeTimeExceeded = 11
	emmcPreEOLWarning    = 2
	emmcPreEOLUrgent     = 3
)

// processEmmcHealthWithOverrides builds the attributes of an eMMC chip. A value of 0 (not
// defined) or above the highest one in the standard (reserved) says nothing, so it is left out.
func (sm *Smart) processEmmcHealthWithOverrides(health *collector.EmmcHealth, mergedOverrides []overrides.AttributeOverride) {
	if health == nil {
		return
	}
	for _, reading := range []struct {
		id         string
		value, max int64
	}{
		{thresholds.EmmcLifeTimeA, health.LifeTimeA, emmcLifeTimeExceeded},
		{thresholds.EmmcLifeTimeB, health.LifeTimeB, emmcLifeTimeExceeded},
		{thresholds.EmmcPreEOLInfo, health.PreEOLInfo, emmcPreEOLUrgent},
	} {
		if reading.value < 1 || reading.value > reading.max {
			continue
		}
		attr := newEmmcAttribute(reading.id, reading.value)
		result := overrides.ApplyWithOverrides(mergedOverrides, pkg.DeviceProtocolEmmc, reading.id, sm.DeviceID, sm.DeviceWWN)
		ignored, forcedFailure := applyOverrideResult(result, attr.Value, &attr.Status, &attr.StatusReason)
		if forcedFailure {
			sm.HasForcedFailure = true
		}
		sm.Attributes[reading.id] = attr
		if !ignored {
			sm.setDeviceStatusFromNvmeAttribute(attr.Status)
		}
	}
}

// newEmmcAttribute evaluates one eMMC health value. eMMC attributes have the same shape as
// NVMe ones, so they share the type.
func newEmmcAttribute(id string, value int64) *SmartNvmeAttribute {
	attr := &SmartNvmeAttribute{AttributeId: id, Value: value}
	if id == thresholds.EmmcPreEOLInfo {
		attr.Threshold = emmcPreEOLWarning
		switch value {
		case emmcPreEOLWarning:
			attr.Status = pkg.AttributeStatusWarningScrutiny
			attr.StatusReason = "The chip has used 80% of its reserved blocks"
		case emmcPreEOLUrgent:
			// The chip itself reports this, so it is a manufacturer failure too.
			attr.Status = pkg.AttributeStatusFailedSmart | pkg.AttributeStatusFailedScrutiny
			attr.StatusReason = "The chip has used 90% of its reserved blocks"
		}
		return attr
	}
	attr.Threshold = emmcLifeTimeNearEnd
	switch value {
	case emmcLifeTimeNearEnd:
		attr.Status = pkg.AttributeStatusWarningScrutiny
		attr.StatusReason = "The chip has used 90-100% of its estimated life"
	case emmcLifeTimeExceeded:
		attr.Status = pkg.AttributeStatusFailedScrutiny
		attr.StatusReason = "The chip is past its estimated life"
	}
	return attr
}
