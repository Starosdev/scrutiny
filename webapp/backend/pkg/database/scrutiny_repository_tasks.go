package database

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/influxdata/influxdb-client-go/v2/api"
	"github.com/influxdata/influxdb-client-go/v2/domain"
)

// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// Tasks
// //////////////////////////////////////////////////////////////////////////////////////////////////////////////////
func (sr *scrutinyRepository) EnsureTasks(ctx context.Context, orgID string) error {
	weeklyTaskName := "tsk-weekly-aggr"
	// weekly on Sunday at 1:00am
	weeklyTaskScript := sr.DownsampleScript("weekly", weeklyTaskName, "0 1 * * 0")
	if err := sr.ensureDownsampleTask(ctx, orgID, weeklyTaskName, weeklyTaskScript, "weekly"); err != nil {
		return err
	}

	monthlyTaskName := "tsk-monthly-aggr"
	// monthly on first day of the month at 1:30am
	monthlyTaskScript := sr.DownsampleScript("monthly", monthlyTaskName, "30 1 1 * *")
	if err := sr.ensureDownsampleTask(ctx, orgID, monthlyTaskName, monthlyTaskScript, "monthly"); err != nil {
		return err
	}

	yearlyTaskName := "tsk-yearly-aggr"
	// yearly on the first day of the year at 2:00am
	yearlyTaskScript := sr.DownsampleScript("yearly", yearlyTaskName, "0 2 1 1 *")
	if err := sr.ensureDownsampleTask(ctx, orgID, yearlyTaskName, yearlyTaskScript, "yearly"); err != nil {
		return err
	}
	return nil
}

// ensureDownsampleTask converges on exactly one task named taskName in orgID that writes to
// this deployment's destination bucket, running the current flux script.
//
// Task names are not unique in InfluxDB, so this check-then-create races the same way bucket
// creation does (see ensureBucketExists): two processes starting together both find no task and
// both create one, and InfluxDB reports no conflict. Each copy is scheduled and writes to the
// same destination bucket, so duplicates are pruned rather than tolerated, and the keeper is
// chosen by lowest ID so that two processes pruning at once converge on the same task instead
// of deleting each other's.
//
// Only tasks writing to this deployment's destination bucket are touched. The task names are
// fixed strings rather than derived from the configured bucket, so a second Scrutiny deployment
// sharing this organization with a different web.influxdb.bucket owns same-named tasks whose
// flux differs, and those are left alone.
func (sr *scrutinyRepository) ensureDownsampleTask(ctx context.Context, orgID, taskName, taskScript, label string) error {
	found, findErr := sr.findDownsampleTasks(ctx, orgID, taskName, label)
	if findErr != nil {
		return nil
	}

	owned, decidable := sr.ownedDownsampleTasks(found, taskScript, label)
	if decidable && len(owned) == 0 {
		if len(found) > 0 {
			// the start after a web.influxdb.bucket rename, or a second deployment's first
			// start: the tasks already there write somewhere else and are left running, so
			// say it once here rather than on every start
			sr.logger.Warnf("creating a %s downsample task while %d task(s) of that name write to another destination bucket", label, len(found))
		}
		if _, err := sr.influxTaskApi.CreateTaskByFlux(ctx, taskScript, orgID); err != nil {
			return err
		}
		// a concurrent process may have created the same task: look again and prune now, rather
		// than leaving the duplicate scheduled until some later startup
		if found, findErr = sr.findDownsampleTasks(ctx, orgID, taskName, label); findErr != nil {
			return nil
		}
		owned, _ = sr.ownedDownsampleTasks(found, taskScript, label)
	}
	if len(owned) == 0 {
		return nil
	}

	sort.Slice(owned, func(i, j int) bool { return owned[i].Id < owned[j].Id })
	keeper := owned[0]
	if normalizeFlux(taskScript) != normalizeFlux(keeper.Flux) {
		sr.logger.Infoln("updating " + label + " task script")
		keeper.Flux = taskScript
		// The client sends these with the script and InfluxDB lets them win, which would keep the old
		// task's schedule, such as the yearly one of the documented placeholder.
		keeper.Every, keeper.Cron, keeper.Offset = nil, nil, nil
		if _, err := sr.influxTaskApi.UpdateTask(ctx, keeper); err != nil {
			return err
		}
	}

	for _, duplicate := range owned[1:] {
		sr.logger.Warnf("deleting duplicate %s downsample task %s", label, duplicate.Id)
		if err := sr.influxTaskApi.DeleteTaskWithID(ctx, duplicate.Id); err != nil {
			// another process pruning the same duplicate gets here second, and a duplicate that
			// is already gone is the wanted end state
			sr.logger.Warnf("could not delete duplicate %s downsample task %s: %s", label, duplicate.Id, err.Error())
		}
	}
	return nil
}

// trailingCommas lists where InfluxDB adds a comma when it wraps a long line.
var trailingCommas = strings.NewReplacer(",}", "}", ",)", ")", ",]", "]")

// normalizeFlux drops what InfluxDB changes when it reformats a stored script: whitespace outside string
// literals and trailing commas. Without it every start would rewrite an unchanged task.
func normalizeFlux(script string) string {
	parts := strings.Split(script, `"`)
	for i := 0; i < len(parts); i += 2 { // odd parts are inside quotes
		parts[i] = trailingCommas.Replace(strings.Join(strings.Fields(parts[i]), ""))
	}
	return strings.Join(parts, `"`)
}

// ownedDownsampleTasks returns the tasks among found that write to the same destination bucket as
// taskScript, which is what makes them this deployment's to update and to delete.
//
// Tasks are matched on the generated script's own destBucket assignment, so the marker cannot
// drift from what DownsampleScript emits. A task carrying no destBucket assignment at all counts
// as this deployment's: that is the placeholder the "Bring your own InfluxDB" setup in
// docs/TROUBLESHOOTING_INFLUXDB.md has the operator pre-create, and the documented contract is
// that Scrutiny replaces its script on startup. It cannot be a second configured deployment's,
// because every configured deployment writes the assignment. Adopting it matters more than it
// looks: the token that setup mints can only write the tasks it was scoped to by id, so creating
// a replacement instead of updating that task is refused and the service fails to start.
//
// A generated script without that line is a defect in the template rather than a deployment
// state, and the second return value reports that ownership could not be decided: the caller
// then leaves whatever is there alone instead of deleting a task, or creating another, on a
// guess. A lone task is still updated, which is what the code did before pruning existed.
func (sr *scrutinyRepository) ownedDownsampleTasks(found []domain.Task, taskScript, label string) ([]*domain.Task, bool) {
	marker := downsampleDestBucketLine(taskScript)
	if marker == "" {
		sr.logger.Errorf("the generated %s downsample script carries no destBucket assignment", label)
		if len(found) == 1 {
			return []*domain.Task{&found[0]}, false
		}
		return nil, false
	}

	owned := make([]*domain.Task, 0, len(found))
	for i := range found {
		if strings.Contains(found[i].Flux, marker) || downsampleDestBucketLine(found[i].Flux) == "" {
			owned = append(owned, &found[i])
		}
	}
	if len(owned) < len(found) {
		// Debug, not a warning: the steady state is two Scrutiny deployments sharing an
		// organization, which is supported and needs no operator attention, and every pkg/web
		// and pkg/database test binary pair logs it too. The start that creates a task while
		// foreign ones are present says so at warning level, in ensureDownsampleTask.
		sr.logger.Debugf("leaving %d %s task(s) that write to another destination bucket in place", len(found)-len(owned), label)
	}
	return owned, true
}

// downsampleDestBucketLine returns the `destBucket = "..."` assignment from a generated
// downsample script, or an empty string when the script does not carry one.
func downsampleDestBucketLine(taskScript string) string {
	for _, line := range strings.Split(taskScript, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, `destBucket = "`) {
			return trimmed
		}
	}
	return ""
}

// findDownsampleTasks lists the tasks named taskName in orgID. The filter is scoped to the
// organization because task names are unique to neither it nor the task, and an unscoped query
// matches by name across every organization the token can read.
func (sr *scrutinyRepository) findDownsampleTasks(ctx context.Context, orgID, taskName, label string) ([]domain.Task, error) {
	found, err := sr.influxTaskApi.FindTasks(ctx, &api.TaskFilter{Name: taskName, OrgID: orgID})
	if err != nil {
		// a lookup failure leaves the task alone, as it always has, but it is no longer silent
		sr.logger.Warnf("could not look up the %s downsample task: %s", label, err.Error())
		return nil, err
	}
	return found, nil
}

// downsamplePeriods returns how many weeks, months or years back a task starts reading: 3 to cover a
// missed run, which needs the source bucket to keep neededDays of data, or 2 when its configured
// retention is shorter. Reading a window that is partly deleted would overwrite its good points.
func (sr *scrutinyRepository) downsamplePeriods(retentionKey string, neededDays int) int {
	if sr.appConfig.GetBool(cfgInfluxDBRetentionPolicy) {
		// 0 keeps the data forever
		if retention := sr.appConfig.GetInt(retentionKey); retention > 0 && retention < neededDays*24*60*60 {
			return 2
		}
	}
	return 3
}

func (sr *scrutinyRepository) DownsampleScript(aggregationType string, name string, cron string) string {
	var sourceBucket string // the source of the data
	var destBucket string   // the destination for the aggregated data
	var rangeStart string
	var rangeEnd string
	var aggWindow string
	// InfluxDB never replays a run that was due while it was stopped: at startup it marks every task
	// as completed "now". So each task also reads the window of the run before it, which covers one
	// missed run.
	//
	// Every range starts at a window boundary, so reading a window twice rewrites the same points. A
	// partial window would replace a good mean with one from less data. The monthly and yearly ranges
	// also end at a boundary, because InfluxDB gives the last point of a partial month or year another
	// time and the second run would add a copy of it.
	switch aggregationType {
	case "weekly":
		sourceBucket = sr.appConfig.GetString(cfgInfluxDBBucket)
		destBucket = fmt.Sprintf("%s_weekly", sr.appConfig.GetString(cfgInfluxDBBucket))
		rangeStart = fmt.Sprintf("date.truncate(t: -%dw, unit: 1w)", sr.downsamplePeriods("web.influxdb.retention.daily", 25))
		rangeEnd = "-1w"
		aggWindow = "1w"
	case "monthly":
		sourceBucket = fmt.Sprintf("%s_weekly", sr.appConfig.GetString(cfgInfluxDBBucket))
		destBucket = fmt.Sprintf("%s_monthly", sr.appConfig.GetString(cfgInfluxDBBucket))
		rangeStart = fmt.Sprintf("date.truncate(t: -%dmo, unit: 1mo)", sr.downsamplePeriods("web.influxdb.retention.weekly", 93))
		rangeEnd = "date.truncate(t: -1mo, unit: 1mo)"
		aggWindow = "1mo"
	case "yearly":
		sourceBucket = fmt.Sprintf("%s_monthly", sr.appConfig.GetString(cfgInfluxDBBucket))
		destBucket = fmt.Sprintf("%s_yearly", sr.appConfig.GetString(cfgInfluxDBBucket))
		rangeStart = fmt.Sprintf("date.truncate(t: -%dy, unit: 1y)", sr.downsamplePeriods("web.influxdb.retention.monthly", 1097))
		rangeEnd = "date.truncate(t: -1y, unit: 1y)"
		aggWindow = "1y"
	}

	// Aggregates group by device_id as well as device_wwn, so devices that share a WWN are
	// aggregated separately (#851). Grouping by WWN alone merged them: the smart "last" selector
	// kept the device_id of whichever row came last, and the temperature mean dropped device_id.
	// ensureDownsampleTask replaces existing task scripts when this text changes.
	//
	// ZFS pools and Btrfs filesystems keep only their capacity fields. A short state, such as a degraded
	// pool, would mostly be lost between two points and look as if it never happened.
	//
	// TODO: using "last" function for aggregation. This should eventually be replaced with a more accurate represenation
	/*
	  import "types"
	  smart_data = from(bucket: sourceBucket)
	  |> range(start: rangeStart, stop: rangeEnd)
	  |> filter(fn: (r) => r["_measurement"] == "smart" )
	  |> group(columns: ["device_id", "device_wwn", "_field"])

	  non_numeric_smart_data = smart_data
	    |> filter(fn: (r) => types.isType(v: r._value, type: "string") or types.isType(v: r._value, type: "bool"))
	    |> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)

	  numeric_smart_data = smart_data
	    |> filter(fn: (r) => types.isType(v: r._value, type: "int") or types.isType(v: r._value, type: "float"))
	    |> aggregateWindow(every: aggWindow, fn: mean, createEmpty: false)

	  union(tables: [non_numeric_smart_data, numeric_smart_data])
	  |> to(bucket: destBucket, org: destOrg)

	*/

	return fmt.Sprintf(`
import "date"

option task = { 
  name: "%s",
  cron: "%s",
}

sourceBucket = "%s"
rangeStart = %s
rangeEnd = %s
aggWindow = %s
destBucket = "%s"
destOrg = "%s"

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "smart" )
|> group(columns: ["device_id", "device_wwn", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "temp")
|> group(columns: ["device_id", "device_wwn"])
|> toInt()
|> aggregateWindow(fn: mean, every: aggWindow, createEmpty: false)
|> set(key: "_measurement", value: "temp")
|> set(key: "_field", value: "temp")
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "zfs_pool")
|> filter(fn: (r) => r["_field"] =~ /^(size|allocated|free|capacity_percent|fragmentation)$/)
|> group(columns: ["pool_guid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)

from(bucket: sourceBucket)
|> range(start: rangeStart, stop: rangeEnd)
|> filter(fn: (r) => r["_measurement"] == "btrfs_filesystem")
|> filter(fn: (r) => r["_field"] =~ /^(device_size|device_allocated|device_unallocated|used|free_estimated|statfs_used|statfs_available)$/)
|> group(columns: ["filesystem_uuid", "_field"])
|> aggregateWindow(every: aggWindow, fn: last, createEmpty: false)
|> to(bucket: destBucket, org: destOrg)
		`,
		name,
		cron,
		sourceBucket,
		rangeStart,
		rangeEnd,
		aggWindow,
		destBucket,
		sr.appConfig.GetString(cfgInfluxDBOrg),
	)
}
