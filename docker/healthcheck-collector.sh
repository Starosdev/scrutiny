#!/bin/sh
# HEALTHCHECK for the single-collector images. Healthy means:
#   1. the cron daemon is running, or a collection is (the startup collection runs before cron starts,
#      and a benchmark can take longer than the start period), and
#   2. when COLLECTOR_HEALTHCHECK_MAX_AGE_HOURS is set, the last successful collection (or, before the
#      first one, the container start) is newer than that many hours.
#
# The age check is off by default because the schedule is user-defined. Set the limit to about twice the
# interval of the collector's cron schedule, for example 48 for a daily schedule.
#
# The cron job and the run-on-startup path touch LAST_RUN after a collection exits 0.
LAST_RUN=/tmp/scrutiny-collector-last-run
STARTED=/tmp/scrutiny-collector-started

running=false
for comm in /proc/[0-9]*/comm; do
    # The kernel cuts process names to 15 characters, so scrutiny-collector-* reads scrutiny-collec.
    case "$(cat "$comm" 2>/dev/null)" in
        cron | scrutiny-collec)
            running=true
            break
            ;;
    esac
done
if [ "$running" != "true" ]; then
    echo "neither cron nor a collection is running"
    exit 1
fi

max_age_hours="${COLLECTOR_HEALTHCHECK_MAX_AGE_HOURS:-}"
if [ -z "$max_age_hours" ]; then
    exit 0
fi
case "$max_age_hours" in
    *[!0-9]*)
        echo "COLLECTOR_HEALTHCHECK_MAX_AGE_HOURS must be a whole number"
        exit 1
        ;;
esac

reference="$LAST_RUN"
[ -f "$reference" ] || reference="$STARTED"
if [ ! -f "$reference" ]; then
    echo "no run-state file found"
    exit 1
fi
if [ -z "$(find "$reference" -mmin "-$((max_age_hours * 60))" 2>/dev/null)" ]; then
    echo "last successful collection is older than ${max_age_hours}h"
    exit 1
fi
exit 0
