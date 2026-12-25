#!/bin/bash

# Cron runs in its own isolated environment (usually using only /etc/environment )
# So when the container starts up, we will do a dump of the runtime environment into a .env file that we
# will then source into the crontab file (/etc/cron.d/scrutiny-performance)
(set -o posix; export -p) > /env.sh

# run-state files read by healthcheck-collector.sh
touch /tmp/scrutiny-collector-started

log_info() {
    printf 'time="%s" level=info msg="%s" type=performance\n' "$(date -u +"%Y-%m-%dT%H:%M:%SZ")" "$1"
}

# adding ability to customize the cron schedule.
COLLECTOR_PERF_CRON_SCHEDULE=${COLLECTOR_PERF_CRON_SCHEDULE:-"0 2 * * 0"}
COLLECTOR_PERF_RUN_STARTUP=${COLLECTOR_PERF_RUN_STARTUP:-"false"}
COLLECTOR_PERF_RUN_STARTUP_SLEEP=${COLLECTOR_PERF_RUN_STARTUP_SLEEP:-"1"}

# if the cron schedule has been overridden via env variable (eg docker-compose) we should make sure to strip quotes
[[ "${COLLECTOR_PERF_CRON_SCHEDULE}" == \"*\" || "${COLLECTOR_PERF_CRON_SCHEDULE}" == \'*\' ]] && COLLECTOR_PERF_CRON_SCHEDULE="${COLLECTOR_PERF_CRON_SCHEDULE:1:-1}"

# replace placeholder with correct value
sed -i 's|{COLLECTOR_PERF_CRON_SCHEDULE}|'"${COLLECTOR_PERF_CRON_SCHEDULE}"'|g' /etc/cron.d/scrutiny-performance

if [[ "${COLLECTOR_PERF_RUN_STARTUP}" == "true" ]]; then
    sleep ${COLLECTOR_PERF_RUN_STARTUP_SLEEP}
    log_info "starting scrutiny performance collector (run-once mode. subsequent calls will be triggered via cron service)"
    COLLECTOR_CRON_SCHEDULE= COLLECTOR_PERF_RUN_STARTUP= /opt/scrutiny/bin/scrutiny-collector-performance run && touch /tmp/scrutiny-collector-last-run
else
    log_info "startup collection is disabled (COLLECTOR_PERF_RUN_STARTUP is not set to true); the scrutiny performance collector will next run on its cron schedule: ${COLLECTOR_PERF_CRON_SCHEDULE}"
fi


# now that we have the env start cron in the foreground
log_info "starting cron"
exec su -c "cron -f -L 15" root
