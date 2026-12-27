package measurements

import "github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"

// AlertDetails describes one SMART attribute in a report or notification.
type AlertDetails struct {
	Name         string
	StatusReason string
	Value        int64
	Threshold    int64
}

// AttributeAlertDetails returns the display name, the value the attribute is evaluated on, the
// manufacturer threshold and the status reason for one SMART attribute. It follows the detail page: ATA attributes use the
// metadata display name and the value the status is evaluated on (normalized, transformed or raw), and show the threshold
// only for normalized values or attributes without metadata. Device-statistics and FARM attributes
// prefer the metadata threshold over the drive-reported one.
//
// The threshold is 0 when there is nothing to show. NVMe and SCSI attributes store -1 for "no
// threshold"; it is mapped to 0 here so every formatter (text, HTML, PDF) sees the same thing.
//
// ATA value rule: when the attribute has metadata, the value is the one the status is evaluated on.
// That choice belongs to AttributeEvaluatedValue. The rule kept here is only for an ATA
// attribute with no metadata: it reports the normalized Value, as the detail page does, whereas the
// helper would fall through to RawValue. ATA attributes 174, 204, 227 and 228 have metadata without a
// display type, so they report RawValue; that is deliberate, because an override pins the raw
// value and the status reason refers to it.
func AttributeAlertDetails(attrID string, attribute SmartAttribute) AlertDetails {
	var name, reason string
	var value, threshold int64
	switch attr := attribute.(type) {
	case *SmartAtaAttribute:
		name, value, threshold, reason = attr.Name, int64(attr.Value), attr.Threshold, attr.StatusReason
		if metadata, ok := thresholds.AtaMetadata[attr.AttributeId]; ok {
			name = metadata.DisplayName
			value, _ = AttributeEvaluatedValue(attr)
			if metadata.DisplayType != thresholds.AtaSmartAttributeDisplayTypeNormalized {
				threshold = 0
			}
		}
	case *SmartAtaDeviceStatAttribute:
		name, value, threshold, reason = attr.AttributeId, attr.Value, attr.Threshold, attr.StatusReason
		if metadata, ok := thresholds.AtaDeviceStatsMetadata[attr.AttributeId]; ok {
			name = metadata.DisplayName
			if metadata.Threshold != 0 {
				threshold = metadata.Threshold
			}
		}
	case *SmartFarmAttribute:
		name, value, threshold, reason = attr.AttributeId, attr.Value, attr.Threshold, attr.StatusReason
		if metadata, ok := thresholds.FarmMetadata[attr.AttributeId]; ok {
			name = metadata.DisplayName
			if metadata.Threshold != 0 {
				threshold = metadata.Threshold
			}
		}
	case *SmartNvmeAttribute:
		name, value, threshold, reason = attr.AttributeId, attr.Value, attr.Threshold, attr.StatusReason
		if metadata, ok := thresholds.NmveMetadata[attr.AttributeId]; ok {
			name = metadata.DisplayName
		} else if metadata, ok := thresholds.EmmcMetadata[attr.AttributeId]; ok {
			name = metadata.DisplayName
		}
	case *SmartScsiAttribute:
		name, value, threshold, reason = attr.AttributeId, attr.Value, attr.Threshold, attr.StatusReason
		if metadata, ok := thresholds.ScsiMetadataFor(attr.AttributeId); ok {
			name = metadata.DisplayName
		}
	}
	if threshold < 0 {
		threshold = 0
	}
	if name == "" {
		name = attrID
	}
	return AlertDetails{Name: name, Value: value, Threshold: threshold, StatusReason: reason}
}
