package notify

import (
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/measurements"
	"github.com/stretchr/testify/require"
)

// Without its own protocol an eMMC chip was treated as ATA, and "critical only" dropped its alerts.
func TestEmmcAttributesPassTheCriticalFilter(t *testing.T) {
	chip := &models.Device{DeviceProtocol: pkg.DeviceProtocolEmmc}
	require.Equal(t, pkg.DeviceProtocolEmmc, deviceProtocol(chip))
	smart := &measurements.Smart{Attributes: map[string]measurements.SmartAttribute{
		"life_time_a": &measurements.SmartNvmeAttribute{AttributeId: "life_time_a", Value: 11, Status: pkg.AttributeStatusFailedScrutiny},
	}}
	require.Equal(t, []string{"life_time_a"}, collectFailingAttributes(chip, smart, pkg.MetricsStatusFilterAttributesCritical, nil))
}
