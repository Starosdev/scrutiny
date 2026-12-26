package measurements

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/analogj/scrutiny/webapp/backend/pkg/thresholds"
)

func TestAttributeAlertDetails(t *testing.T) {
	// No built-in FARM entry has a metadata threshold, so add one for this test.
	thresholds.FarmMetadata["farm_test_threshold"] = thresholds.AtaDeviceStatisticsMetadata{
		DisplayName: "Test FARM", Threshold: 80,
	}
	defer delete(thresholds.FarmMetadata, "farm_test_threshold")

	tests := []struct {
		name          string
		attrID        string
		attr          SmartAttribute
		wantName      string
		wantValue     int64
		wantThreshold int64
	}{
		{
			name:   "ATA transformed attribute reports the transformed value, not the packed raw bytes",
			attrID: "194",
			attr: &SmartAtaAttribute{
				AttributeId: 194, Value: 60, Threshold: 0, RawValue: 65576, TransformedValue: 40,
			},
			wantName: "Temperature", wantValue: 40, wantThreshold: 0,
		},
		{
			name:   "ATA raw attribute drops the normalized-scale threshold",
			attrID: "10",
			attr: &SmartAtaAttribute{
				AttributeId: 10, Value: 100, Threshold: 97, RawValue: 2,
			},
			wantName: "Spin Retry Count", wantValue: 2, wantThreshold: 0,
		},
		{
			name:   "ATA attribute without metadata falls back to the normalized value, smartctl name and threshold",
			attrID: "999",
			attr: &SmartAtaAttribute{
				AttributeId: 999, Name: "Vendor_Thing", Value: 77, Threshold: 5, RawValue: 123456,
			},
			wantName: "Vendor_Thing", wantValue: 77, wantThreshold: 5,
		},
		{
			name:     "ATA attribute without metadata or name uses the attribute id",
			attrID:   "999",
			attr:     &SmartAtaAttribute{AttributeId: 999, Value: 77},
			wantName: "999", wantValue: 77, wantThreshold: 0,
		},
		{
			name:   "devstat uses the metadata threshold when the drive reports none",
			attrID: "devstat_7_8",
			attr: &SmartAtaDeviceStatAttribute{
				AttributeId: "devstat_7_8", Value: 100,
			},
			wantName: "Percentage Used Endurance Indicator", wantValue: 100, wantThreshold: 100,
		},
		{
			name:   "FARM uses the metadata threshold when the drive reports none",
			attrID: "farm_test_threshold",
			attr: &SmartFarmAttribute{
				AttributeId: "farm_test_threshold", Value: 90,
			},
			wantName: "Test FARM", wantValue: 90, wantThreshold: 80,
		},
		{
			name:   "NVMe no-threshold sentinel -1 becomes 0",
			attrID: "power_on_hours",
			attr: &SmartNvmeAttribute{
				AttributeId: "power_on_hours", Value: 500, Threshold: -1,
			},
			wantName: "Power on Hours", wantValue: 500, wantThreshold: 0,
		},
		{
			name:   "SCSI no-threshold sentinel -1 becomes 0",
			attrID: "scsi_grown_defect_list",
			attr: &SmartScsiAttribute{
				AttributeId: "scsi_grown_defect_list", Value: 12, Threshold: -1,
			},
			wantName: "Grown Defect List", wantValue: 12, wantThreshold: 0,
		},
		{
			name:   "SCSI reports Value and the drive threshold",
			attrID: "scsi_grown_defect_list",
			attr: &SmartScsiAttribute{
				AttributeId: "scsi_grown_defect_list", Value: 12, Threshold: 3,
			},
			wantName: "Grown Defect List", wantValue: 12, wantThreshold: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			details := AttributeAlertDetails(tt.attrID, tt.attr)
			assert.Equal(t, tt.wantValue, details.Value)
			assert.Equal(t, tt.wantThreshold, details.Threshold)
			assert.Equal(t, tt.wantName, details.Name)
		})
	}
}

// For every ATA attribute with metadata, the value in an alert line is the one the status is
// evaluated on. Each field gets a different number so a wrong pick is visible.
func TestAttributeAlertDetails_ATAValueMatchesEvaluatedValue(t *testing.T) {
	for id := range thresholds.AtaMetadata {
		attr := &SmartAtaAttribute{AttributeId: id, Value: 11, RawValue: 22, TransformedValue: 33}
		want, ok := AttributeEvaluatedValue(attr)
		require.True(t, ok)

		got := AttributeAlertDetails("x", attr).Value
		assert.Equal(t, want, got, "attribute %d", id)
	}
}
