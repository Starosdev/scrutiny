package database

import (
	"context"
	"testing"
	"time"

	"github.com/analogj/scrutiny/webapp/backend/pkg"
	"github.com/analogj/scrutiny/webapp/backend/pkg/models/collector"
	"github.com/stretchr/testify/require"
)

// An eMMC chip has no temperature sensor. Its stored 0 must not reach the dashboard or charts.
func TestEmmcHasNoTemperature(t *testing.T) {
	summaries, owners := summaryRecordFixture()
	summaries["dev-1"].Device.DeviceProtocol = pkg.DeviceProtocolEmmc
	summaryRecordRepository().applySummaryRecord(summaries, owners, map[string]interface{}{
		"device_id": "dev-1", "device_wwn": "wwn-1", "temp": int64(0), "power_on_hours": int64(0), "_time": time.Now(),
	})
	require.NotNil(t, summaries["dev-1"].SmartResults)
	require.Nil(t, summaries["dev-1"].SmartResults.Temp)

	writeAPI := &countingWriteAPI{}
	repo := scrutinyRepository{influxWriteApi: writeAPI}
	info := collector.SmartInfo{}
	info.Device.Protocol = pkg.DeviceProtocolEmmc
	require.NoError(t, repo.SaveSmartTemperature(context.Background(), "wwn-1", "dev-1", &info, false, true))
	require.Zero(t, writeAPI.points)
}

// A client that reads only the summary must see how worn an eMMC chip is.
func TestEmmcHealthInSummary(t *testing.T) {
	query := summaryFluxQuery("metrics")
	for _, field := range []string{"attr.life_time_a.value", "attr.life_time_b.value", "attr.pre_eol_info.value"} {
		require.Contains(t, query, `r["_field"] == "`+field+`"`)
	}

	summaries, owners := summaryRecordFixture()
	summaryRecordRepository().applySummaryRecord(summaries, owners, map[string]interface{}{
		"device_id": "dev-1", "device_wwn": "wwn-1", "_time": time.Now(),
		"attr.life_time_a.value": int64(3), "attr.pre_eol_info.value": int64(1),
	})
	require.Equal(t, &collector.EmmcHealth{LifeTimeA: 3, PreEOLInfo: 1}, summaries["dev-1"].SmartResults.EmmcHealth)

	require.Nil(t, extractEmmcHealth(map[string]interface{}{"attr.percentage_used.value": int64(5)}))
}
