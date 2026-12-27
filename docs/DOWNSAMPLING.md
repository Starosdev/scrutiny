# Downsampling

Scrutiny collects alot of data, that can cause the database to grow unbounded. 

- Smart data
- Smart test data
- Temperature data
- Disk metrics (capacity/usage)
- etc

This data must be accurate in the short term, and is useful for doing trend analysis in the long term.
However, for trend analysis we only need aggregate data, individual data points are not as useful.

Scrutiny will automatically downsample data on a schedule to ensure that the database size stays reasonable, while still
ensuring historical data is present for comparisons.


| Bucket Name | Retention Period | Downsampling Range | Downsampling Aggregation Window | Downsampling Cron | Comments |
| --- | --- | --- | --- | --- | --- |
| `metrics` | 28 days | `-3w -1w`, from the start of a week | `1w` | main bucket, weekly on Sunday at 1:00am |
| `metrics_weekly` | 14 weeks | `-3mo -1mo`, whole months | `1mo` | monthly on first day of the month at 1:30am
| `metrics_monthly` | 37 months | `-3y -1y`, whole years | `1y` | yearly on the first day of the year at 2:00am
| `metrics_yearly` | forever | - | - | - | |


The tasks process these measurements:

| Measurement | Fields | Aggregation |
| --- | --- | --- |
| `smart` | all | last value |
| `temp` | temperature | mean |
| `zfs_pool` | `size`, `allocated`, `free`, `capacity_percent`, `fragmentation` | last value |
| `btrfs_filesystem` | `device_size`, `device_allocated`, `device_unallocated`, `used`, `free_estimated`, `statfs_used`, `statfs_available` | last value |

Status, scrub and error fields of ZFS pools and Btrfs filesystems stay in the main bucket only. A pool that was degraded for a day would mostly be missing from weekly points, which would look as if it never happened. In the `metrics_history` of the details endpoints, downsampled points therefore have an empty `status` and `0` for error counts, which means "not recorded".

The history charts of ZFS pools and Btrfs filesystems read all buckets when the period is a month or longer. Versions before this change did not downsample pools and filesystems, so their long-term history starts with the readings that are still in the main bucket at the first weekly run after the update.

### Missed runs

InfluxDB does not replay a task run that was due while it was stopped. To cover that, each task also reads the window of the run before it. The weekly task reads data that is 7 to 24 days old, the monthly task reads weekly points 1 to 3 months old, and the yearly task reads monthly points 1 to 3 years old. If one run is missed, for example because the container was stopped on Sunday at 01:00, the next run picks up its data. In the normal case the task reads the same whole week, month or year again and writes the same points, so nothing is duplicated or changed.

Two missed runs in a row still lose the older window.

This needs a source bucket that keeps the data for the whole range, which the default retention periods do. On start, Scrutiny applies `web.influxdb.retention.*` to the existing buckets (when `web.influxdb.retention_policy` is `true`), so installs on the defaults pick up new periods without any action. If you set these values yourself, they are kept. When one is too short, that task does not read the older window, so points are never recalculated from partly deleted data, but a missed run is then not covered. The minimums are:

- `retention.daily`: 25 days (2160000)
- `retention.weekly`: 93 days (8035200)
- `retention.monthly`: 1097 days (94780800)

After 5 months, here's how may data points should exist in each bucket for one disk

| Bucket Name | Datapoints | Comments |
| --- | --- | --- |
| `metrics` | 28 | daily datapoints; the days beyond 17 cover a missed weekly run |
| `metrics_weekly` | 14 | weekly datapoints; the weeks beyond 9 cover a missed monthly run |
| `metrics_monthly` | 3 | 3 aggregated monthly data points | 
| `metrics_yearly` | 0 | |

After 5 years, here's how may data points should exist in each bucket for one disk

| Bucket Name | Datapoints | Comments |
| --- | --- | --- |
| `metrics` | - | - |
| `metrics_weekly` | - | 
| `metrics_monthly` | - |
| `metrics_yearly` | - |

## Workload Insights and Downsampled Data

The Workload Insights page (`/api/summary/workload`) computes daily read/write rates by querying cumulative SMART counters (e.g., Total LBAs Written, Data Units Written) across multiple buckets. It uses the same multi-bucket union query pattern as temperature history, selecting the first and last data points in the requested time range.

All SMART fields use `fn: last` in downsampling tasks, which means cumulative counters are preserved correctly -- the last value before each aggregation window is retained.

**Zero-filled entry filtering:** Downsampled buckets can contain entries where cumulative counter fields are null or zero (e.g., from before a device started reporting a particular attribute). The workload query filters these out to prevent using a zero-valued "first" point, which would make the delta equal to the device's entire lifetime of writes and grossly inflate daily rate calculations.

