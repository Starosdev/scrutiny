package reports

import (
	"strings"
	"testing"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/stretchr/testify/require"
)

func TestEmmcReportsPlaceholders(t *testing.T) {
	chip := DeviceReport{Name: "mmcblk0", Protocol: pkg.DeviceProtocolEmmc}
	require.Equal(t, "--", chip.powerOnHoursText())
	require.Equal(t, "--", chip.tempText(chip.TempMin))

	temp := int64(0)
	disk := DeviceReport{Protocol: pkg.DeviceProtocolAta, PowerOnHours: 5, TempCurrent: &temp}
	require.Equal(t, "5", disk.powerOnHoursText())
	require.Equal(t, "0", disk.tempText(disk.TempMin))

	var html strings.Builder
	report := ReportData{Devices: []DeviceReport{chip}}
	writeDeviceHTMLTable(&html, &report)
	require.NotContains(t, html.String(), "%!")
}
