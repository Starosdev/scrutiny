package database

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	influxapi "github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/domain"
	"github.com/stretchr/testify/require"
)

// ensureDownsampleTask decides whether a task is this deployment's by looking for the generated
// script's destBucket assignment in the task's stored flux, so the whole ownership gate rests on
// InfluxDB handing back the flux it was given. If a server reformatted the script, no task would
// ever look owned and every startup would create another one. Stubs cannot answer that, so this
// runs against the real InfluxDB the Test Backend job provides.
func TestDownsampleTaskFluxSurvivesRoundTripThroughInfluxDB(t *testing.T) {
	host := integrationInfluxHost(t)
	repo := newSharedWWNIntegrationRepository(t, host)
	ctx := context.Background()

	org, err := repo.influxClient.OrganizationsAPI().FindOrganizationByName(ctx, "scrutiny")
	require.NoError(t, err)

	// a name of its own, so this cannot disturb the tasks EnsureTasks manages
	taskName := "tsk-roundtrip-aggr"
	script := repo.DownsampleScript("weekly", taskName, "0 1 * * 0")
	marker := downsampleDestBucketLine(script)
	require.NotEmpty(t, marker)

	created, err := repo.influxTaskApi.CreateTaskByFlux(ctx, script, *org.Id)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = repo.influxTaskApi.DeleteTaskWithID(context.Background(), created.Id)
	})

	found, err := repo.influxTaskApi.FindTasks(ctx, &influxapi.TaskFilter{Name: taskName, OrgID: *org.Id})
	require.NoError(t, err)
	require.Len(t, found, 1)

	// what the ownership gate needs: the destBucket assignment comes back intact
	require.Contains(t, found[0].Flux, marker, "InfluxDB returned a flux script without the destBucket assignment the task ownership gate matches on")
}

// InfluxDB reformats a script when a task is updated, and an update that names a schedule overrides
// the one in the script. Starting from the documented placeholder, the first start must bring in the
// generated script with its own schedule, and the next start must leave the task alone.
func TestDownsampleTaskUpdateSettlesAfterOneStart(t *testing.T) {
	host := integrationInfluxHost(t)
	repo := newSharedWWNIntegrationRepository(t, host)
	ctx := context.Background()

	org, err := repo.influxClient.OrganizationsAPI().FindOrganizationByName(ctx, "scrutiny")
	require.NoError(t, err)

	for _, tc := range []struct{ aggregation, cron string }{
		{"weekly", "0 1 * * 0"},
		{"monthly", "30 1 1 * *"},
		{"yearly", "0 2 1 1 *"},
	} {
		t.Run(tc.aggregation, func(t *testing.T) {
			taskName := "tsk-settles-" + tc.aggregation
			created, err := repo.influxTaskApi.CreateTaskByFlux(ctx, `option task = {name: "`+taskName+`", every: 1y}
yield now()`, *org.Id)
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = repo.influxTaskApi.DeleteTaskWithID(context.Background(), created.Id)
			})

			script := repo.DownsampleScript(tc.aggregation, taskName, tc.cron)
			start := func() *domain.Task {
				require.NoError(t, repo.ensureDownsampleTask(ctx, *org.Id, taskName, script, tc.aggregation))
				task, err := repo.influxTaskApi.GetTaskByID(ctx, created.Id)
				require.NoError(t, err)
				return task
			}

			first := start()
			require.Nil(t, first.Every, "the placeholder's schedule replaced the generated one")
			require.NotNil(t, first.Cron)
			require.Equal(t, tc.cron, *first.Cron)

			time.Sleep(1100 * time.Millisecond) // UpdatedAt has a resolution of one second
			require.Equal(t, first.UpdatedAt, start().UpdatedAt, "the second start rewrote an unchanged task")

			// the state versions up to 2.0.0 left behind: the generated script on the placeholder's schedule
			yearly := "1y"
			first.Every = &yearly
			_, err = repo.influxTaskApi.UpdateTask(ctx, first)
			require.NoError(t, err)
			repaired := start()
			require.Nil(t, repaired.Every)
			require.NotNil(t, repaired.Cron)
			require.Equal(t, tc.cron, *repaired.Cron)
		})
	}
}

// InfluxDB skips the runs that were due while it was stopped, so the next run has to pick up the
// data of a missed one. Each case writes two readings in one window that the missed run would have
// read, the first one at the start of that window, then executes the generated script as InfluxDB would
// at the scheduled times. Reading the window twice must not change its points.
func TestDownsampleTaskCoversAMissedRun(t *testing.T) {
	host := integrationInfluxHost(t)
	repo := newSharedWWNIntegrationRepository(t, host)
	ctx := context.Background()

	for _, tc := range []struct {
		aggregation, source, dest string
		// the collector stores whole degrees and the tasks store means; InfluxDB hides rows whose
		// type differs from the field's type in an older shard
		firstTemp, lastTemp       interface{}
		first, last, missed, next time.Time
	}{
		{"weekly", "metrics", "metrics_weekly", int64(25), int64(35),
			time.Date(2025, 5, 29, 6, 0, 0, 0, time.UTC), time.Date(2025, 6, 2, 0, 0, 0, 0, time.UTC), time.Date(2025, 6, 15, 1, 0, 0, 0, time.UTC), time.Date(2025, 6, 22, 1, 0, 0, 0, time.UTC)},
		{"monthly", "metrics_weekly", "metrics_monthly", float64(25), float64(35),
			time.Date(2025, 4, 1, 6, 0, 0, 0, time.UTC), time.Date(2025, 4, 10, 0, 0, 0, 0, time.UTC), time.Date(2025, 6, 1, 1, 30, 0, 0, time.UTC), time.Date(2025, 7, 1, 1, 30, 0, 0, time.UTC)},
		{"yearly", "metrics_monthly", "metrics_yearly", float64(25), float64(35),
			time.Date(2022, 1, 1, 6, 0, 0, 0, time.UTC), time.Date(2022, 5, 1, 0, 0, 0, 0, time.UTC), time.Date(2024, 1, 1, 2, 0, 0, 0, time.UTC), time.Date(2025, 1, 1, 2, 0, 0, 0, time.UTC)},
	} {
		for name, runs := range map[string][]time.Time{"missed": {tc.next}, "on time": {tc.missed, tc.next}} {
			t.Run(tc.aggregation+" "+name, func(t *testing.T) {
				deviceID := uuid.NewString()
				tags := map[string]string{"device_id": deviceID, "device_wwn": deviceID}
				writeAPI := repo.influxClient.WriteAPIBlocking("scrutiny", tc.source)
				require.NoError(t, writeAPI.WritePoint(ctx,
					influxdb2.NewPoint("smart", tags, map[string]interface{}{"power_on_hours": int64(41)}, tc.first),
					influxdb2.NewPoint("temp", tags, map[string]interface{}{"temp": tc.firstTemp}, tc.first),
					influxdb2.NewPoint("smart", tags, map[string]interface{}{"power_on_hours": int64(42)}, tc.last),
					influxdb2.NewPoint("temp", tags, map[string]interface{}{"temp": tc.lastTemp}, tc.last)))

				script := repo.DownsampleScript(tc.aggregation, "tsk-missed-run", "0 1 * * 0")
				for _, run := range runs {
					_, err := repo.influxQueryApi.QueryRaw(ctx, strings.Replace(script, "option task", "option now = () => "+run.Format(time.RFC3339)+"\noption task", 1), influxapi.DefaultDialect())
					require.NoError(t, err)
				}

				result, err := repo.influxQueryApi.Query(ctx, `from(bucket: "`+tc.dest+`") |> range(start: 2020-01-01T00:00:00Z) |> filter(fn: (r) => r["device_id"] == "`+deviceID+`")`)
				require.NoError(t, err)
				values := map[string][]interface{}{}
				for result.Next() {
					values[result.Record().Measurement()] = append(values[result.Record().Measurement()], result.Record().Value())
				}
				require.NoError(t, result.Err())
				require.Equal(t, map[string][]interface{}{"smart": {int64(42)}, "temp": {float64(30)}}, values)
			})
		}
	}
}
