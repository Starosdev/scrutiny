package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// Each downsample task also reads the window of the run before it, so a missed run loses nothing as
// long as the source bucket still has that data. The minimums are the
// ones DownsampleScript checks.
func TestInfluxDBRetentionDefaultsCoverMissedTaskRuns(t *testing.T) {
	testConfig, err := Create()
	require.NoError(t, err)

	const day = 24 * 60 * 60
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.daily"), 25*day)
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.weekly"), 93*day)
	require.GreaterOrEqual(t, testConfig.GetInt("web.influxdb.retention.monthly"), 1097*day)
}
