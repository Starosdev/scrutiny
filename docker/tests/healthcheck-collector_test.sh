#!/usr/bin/env bash
# Verifies the health check of the single-collector images: the script's own decisions, and that every
# image installs it and writes the run-state files it reads.

set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "${work:?}"' EXIT

fail() {
    echo "FAIL: $1" >&2
    exit 1
}

# Point the script at a fake /proc and /tmp. The /tmp rule runs first because $work is under /tmp on Linux.
sed -e "s|/tmp/|${work}/|g" -e "s|/proc/|${work}/proc/|g" "$root/docker/healthcheck-collector.sh" > "$work/check.sh"
last_run="$work/scrutiny-collector-last-run"
started="$work/scrutiny-collector-started"
mkdir -p "$work/proc/1" "$work/proc/7"
echo su > "$work/proc/1/comm"

# expect <healthy|unhealthy> <description> <process name> <max age hours>
expect() {
    local actual=healthy
    echo "$3" > "$work/proc/7/comm"
    COLLECTOR_HEALTHCHECK_MAX_AGE_HOURS="$4" sh "$work/check.sh" > /dev/null || actual=unhealthy
    [[ "$actual" == "$1" ]] || fail "$2: expected $1, got $actual"
}

expect healthy "cron running" cron ""
expect healthy "startup collection running before cron" scrutiny-collec ""
expect unhealthy "neither cron nor a collection running" bash ""
expect unhealthy "age limit is not a number" cron 2h
expect unhealthy "age limit with no run-state file" cron 1
touch "$started"
expect healthy "recent start, no collection yet" cron 1
touch -t 202001010000 "$started"
expect unhealthy "old start, no collection yet" cron 1
expect healthy "old start without an age limit" cron ""
touch "$last_run"
expect healthy "recent collection" cron 1
touch -t 202001010000 "$last_run"
touch "$started"
expect unhealthy "old collection" cron 1

for suffix in "" -zfs -btrfs -mdadm -performance; do
    dockerfile="$root/docker/Dockerfile.collector$suffix"
    entrypoint="$root/docker/entrypoint-collector$suffix.sh"
    grep -q '^COPY /docker/healthcheck-collector.sh /healthcheck-collector.sh$' "$dockerfile" || fail "$dockerfile does not install the check"
    grep -q '^HEALTHCHECK ' "$dockerfile" || fail "$dockerfile has no HEALTHCHECK"
    grep -q '^touch /tmp/scrutiny-collector-started$' "$entrypoint" || fail "$entrypoint does not record the start"
    for file in "$entrypoint" "$root/rootfs/etc/cron.d/scrutiny$suffix"; do
        grep -q '/opt/scrutiny/bin/scrutiny-collector-[a-z]* run.* && touch /tmp/scrutiny-collector-last-run$' "$file" \
            || fail "$file does not record a successful collection"
    done
done

echo "PASS: collector health check"
