package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Each downsample task also reads the window of the run before it, so a missed run loses nothing as
// long as the source bucket still has that data: 3 weeks, 3 months and 3 years.
func TestInfluxDBRetentionDefaultsCoverMissedTaskRuns(t *testing.T) {
	testConfig, err := Create()
	require.NoError(t, err)

	const day = 24 * 60 * 60
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.daily"), 21*day)
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.weekly"), 91*day)
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.monthly"), (3*366+7)*day)
}
