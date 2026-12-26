package database

import (
	"fmt"
	"strconv"
	"strings"
)

// poolHistoryQuery returns the Flux query for the history of one ZFS pool or Btrfs filesystem. The
// caller must validate id.
//
// A range longer than a week reads the main bucket and every downsampled bucket over the whole range.
// Their data overlaps, which is harmless: a downsampled point is the last reading of its window. Giving
// each bucket its own part of the range, as the temperature history does, would leave a gap for
// readings that are older than a week and not downsampled yet.
func (sr *scrutinyRepository) poolHistoryQuery(measurement, idTag, id, durationKey string) string {
	var query strings.Builder
	names := []string{}
	for _, key := range sr.lookupNestedDurationKeys(durationKey) {
		names = append(names, key+"Data")
		fmt.Fprintf(&query, `
%sData = from(bucket: %s)
|> range(start: %s, stop: %s)
|> filter(fn: (r) => r["_measurement"] == %s)
|> filter(fn: (r) => r["%s"] == %s)
|> aggregateWindow(every: 1h, fn: last, createEmpty: false)
`, key, strconv.Quote(sr.lookupBucketName(key)), sr.lookupDuration(durationKey)[0], INFLUX_NOW,
			strconv.Quote(measurement), idTag, strconv.Quote(id))
	}

	source := names[0]
	if len(names) > 1 {
		source = fmt.Sprintf("union(tables: [%s])", strings.Join(names, ", "))
	}
	// group() merges the series of a renamed pool, so that sort orders all rows
	fmt.Fprintf(&query, `
%s
|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
|> group()
|> sort(columns: ["_time"], desc: false)
`, source)
	return query.String()
}
