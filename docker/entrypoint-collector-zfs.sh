#!/bin/bash

# Cron runs in its own isolated environment (usually using only /etc/environment )
# So when the container starts up, we will do a dump of the runtime environment into a .env file that we
# will then source into the crontab file (/etc/cron.d/scrutiny-zfs)
(set -o posix; export -p) > /env.sh

# run-state files read by healthcheck-collector.sh
touch /tmp/scrutiny-collector-started

log_info() {
    printf 'time="%s" level=info msg="%s" type=zfs\n' "$(date -u +"%Y-%m-%dT%H:%M:%SZ")" "$1"
}

# adding ability to customize the cron schedule.
COLLECTOR_ZFS_CRON_SCHEDULE=${COLLECTOR_ZFS_CRON_SCHEDULE:-"*/15 * * * *"}
COLLECTOR_ZFS_RUN_STARTUP=${COLLECTOR_ZFS_RUN_STARTUP:-"false"}
COLLECTOR_ZFS_RUN_STARTUP_SLEEP=${COLLECTOR_ZFS_RUN_STARTUP_SLEEP:-"1"}

# if the cron schedule has been overridden via env variable (eg docker-compose) we should make sure to strip quotes
[[ "${COLLECTOR_ZFS_CRON_SCHEDULE}" == \"*\" || "${COLLECTOR_ZFS_CRON_SCHEDULE}" == \'*\' ]] && COLLECTOR_ZFS_CRON_SCHEDULE="${COLLECTOR_ZFS_CRON_SCHEDULE:1:-1}"

# replace placeholder with correct value
sed -i 's|{COLLECTOR_ZFS_CRON_SCHEDULE}|'"${COLLECTOR_ZFS_CRON_SCHEDULE}"'|g' /etc/cron.d/scrutiny-zfs

if [[ "${COLLECTOR_ZFS_RUN_STARTUP}" == "true" ]]; then
    sleep ${COLLECTOR_ZFS_RUN_STARTUP_SLEEP}
    log_info "starting scrutiny ZFS collector (run-once mode. subsequent calls will be triggered via cron service)"
    COLLECTOR_CRON_SCHEDULE= COLLECTOR_ZFS_RUN_STARTUP= /opt/scrutiny/bin/scrutiny-collector-zfs run && touch /tmp/scrutiny-collector-last-run
else
    log_info "startup collection is disabled (COLLECTOR_ZFS_RUN_STARTUP is not set to true); the scrutiny ZFS collector will next run on its cron schedule: ${COLLECTOR_ZFS_CRON_SCHEDULE}"
fi


# now that we have the env start cron in the foreground
log_info "starting cron"
exec su -c "cron -f -L 15" root
