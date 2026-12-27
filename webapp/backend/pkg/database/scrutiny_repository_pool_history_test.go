package database

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	influxapi "github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/stretchr/testify/require"
)

func TestPoolHistoryQueryReadsTheBucketsOfItsRange(t *testing.T) {
	repo, _ := createMetricsHistoryRepository(t)

	for key, want := range map[string]struct {
		start   string
		buckets []string
	}{
		DURATION_KEY_DAY:     {INFLUX_DURATION_1_DAY, []string{""}},
		DURATION_KEY_WEEK:    {INFLUX_DURATION_1_WEEK, []string{""}},
		"unknown":            {INFLUX_DURATION_1_WEEK, []string{""}},
		DURATION_KEY_MONTH:   {INFLUX_DURATION_1_MONTH, []string{"", "_weekly"}},
		DURATION_KEY_YEAR:    {INFLUX_DURATION_1_YEAR, []string{"", "_weekly", "_monthly"}},
		DURATION_KEY_FOREVER: {INFLUX_DURATION_10_YEARS, []string{"", "_weekly", "_monthly", "_yearly"}},
	} {
		query := repo.poolHistoryQuery("zfs_pool", "pool_guid", "1", key)
		base := repo.appConfig.GetString(cfgInfluxDBBucket)
		require.Equal(t, len(want.buckets), strings.Count(query, "from(bucket:"), key)
		for _, suffix := range want.buckets {
			require.Contains(t, query, `from(bucket: "`+base+suffix+`")`, key)
		}
		// every bucket is read over the whole range, so a reading not downsampled yet is not skipped
		require.Equal(t, len(want.buckets), strings.Count(query, "range(start: "+want.start+", stop: now())"), key)
		require.Equal(t, len(want.buckets) > 1, strings.Contains(query, "union("), key)
	}
}

// Runs the generated weekly script for a missed run and for two runs in a row. Only the last capacity
// reading of the window may arrive, once, and with the tags the history reader needs.
func TestDownsampleTaskKeepsPoolCapacityOnly(t *testing.T) {
	repo := newSharedWWNIntegrationRepository(t, integrationInfluxHost(t))
	ctx := context.Background()
	first := time.Date(2025, 5, 29, 6, 0, 0, 0, time.UTC)
	last := time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC)
	runs := []time.Time{time.Date(2025, 6, 15, 1, 0, 0, 0, time.UTC), time.Date(2025, 6, 22, 1, 0, 0, 0, time.UTC)}

	for _, tc := range []struct {
		measurement, idTag string
		tags               map[string]string
		capacity           []string
	}{
		{"zfs_pool", "pool_guid", map[string]string{"pool_name": "tank"},
			[]string{"size", "allocated", "free", "capacity_percent", "fragmentation"}},
		{"btrfs_filesystem", "filesystem_uuid", map[string]string{"host_id": "nas", "label": "data"},
			[]string{"device_size", "device_allocated", "device_unallocated", "used", "free_estimated", "statfs_used", "statfs_available"}},
	} {
		for name, runs := range map[string][]time.Time{"missed": runs[1:], "on time": runs} {
			t.Run(tc.measurement+" "+name, func(t *testing.T) {
				id := uuid.NewString()
				tags := map[string]string{tc.idTag: id}
				for k, v := range tc.tags {
					tags[k] = v
				}
				point := func(value int64, at time.Time) error {
					fields := map[string]interface{}{"status": "ONLINE", "scrub_state": "none"}
					for _, field := range tc.capacity {
						fields[field] = value
					}
					if tc.measurement == "zfs_pool" {
						fields["capacity_percent"] = float64(value)
					}
					return repo.influxClient.WriteAPIBlocking("scrutiny", "metrics").WritePoint(ctx, influxdb2.NewPoint(tc.measurement, tags, fields, at))
				}
				require.NoError(t, point(25, first))
				require.NoError(t, point(35, last))

				script := repo.DownsampleScript("weekly", "tsk-pool-capacity", "0 1 * * 0")
				for _, run := range runs {
					_, err := repo.influxQueryApi.QueryRaw(ctx, strings.Replace(script, "option task", "option now = () => "+run.Format(time.RFC3339)+"\noption task", 1), influxapi.DefaultDialect())
					require.NoError(t, err)
				}

				result, err := repo.influxQueryApi.Query(ctx, `from(bucket: "metrics_weekly") |> range(start: 2020-01-01T00:00:00Z) |> filter(fn: (r) => r["`+tc.idTag+`"] == "`+id+`")`)
				require.NoError(t, err)
				fields := []string{}
				for result.Next() {
					record := result.Record()
					require.EqualValues(t, 35, record.Value())
					require.Equal(t, tc.measurement, record.Measurement())
					for k, v := range tags {
						require.Equal(t, v, record.ValueByKey(k))
					}
					fields = append(fields, record.Field())
				}
				require.NoError(t, result.Err())
				require.ElementsMatch(t, tc.capacity, fields)
			})
		}
	}
}

func TestPoolHistoryJoinsAllBucketsInOrder(t *testing.T) {
	repo := newSharedWWNIntegrationRepository(t, integrationInfluxHost(t))
	ctx := context.Background()
	now := time.Now()

	// the 10-day-old reading is only in the main bucket until the next weekly run
	points := []struct {
		bucket string
		days   int
		used   int64
	}{{"metrics", 2, 60}, {"metrics", 10, 50}, {"metrics_weekly", 20, 40}, {"metrics_monthly", 200, 30}, {"metrics_yearly", 800, 20}}
	want := map[string][]int64{
		DURATION_KEY_WEEK:    {60},
		DURATION_KEY_MONTH:   {40, 50, 60},
		DURATION_KEY_YEAR:    {30, 40, 50, 60},
		DURATION_KEY_FOREVER: {20, 30, 40, 50, 60},
	}

	guid := "0x" + strings.ReplaceAll(uuid.NewString(), "-", "")[:16]
	fsUUID := uuid.NewString()
	for _, p := range points {
		at := now.AddDate(0, 0, -p.days)
		name := "tank"
		if p.days > 100 {
			name = "old-name" // a renamed pool is another series and must still sort into place
		}
		require.NoError(t, repo.influxClient.WriteAPIBlocking("scrutiny", p.bucket).WritePoint(ctx,
			influxdb2.NewPoint("zfs_pool", map[string]string{"pool_guid": guid, "pool_name": name},
				map[string]interface{}{"allocated": p.used, "capacity_percent": float64(p.used)}, at),
			influxdb2.NewPoint("btrfs_filesystem", map[string]string{"filesystem_uuid": fsUUID, "host_id": "nas", "label": name},
				map[string]interface{}{"statfs_used": p.used, "statfs_available": 100 - p.used}, at)))
	}

	for key, expected := range want {
		t.Run(key, func(t *testing.T) {
			pools, err := repo.GetZFSPoolMetricsHistory(ctx, guid, key)
			require.NoError(t, err)
			got := []int64{}
			for _, m := range pools {
				require.InDelta(t, m.Allocated, m.CapacityPercent, 0)
				got = append(got, m.Allocated)
			}
			require.Equal(t, expected, got)

			filesystems, err := repo.GetBtrfsMetricsHistory(ctx, fsUUID, key)
			require.NoError(t, err)
			got = []int64{}
			for _, m := range filesystems {
				require.Equal(t, int64(100), m.StatfsUsed+m.StatfsAvailable)
				got = append(got, m.StatfsUsed)
			}
			require.Equal(t, expected, got)
		})
	}
}
