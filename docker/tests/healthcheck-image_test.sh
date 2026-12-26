#!/usr/bin/env bash
# Runs a built single-collector image with its default command and exercises its health check.
# Usage: healthcheck-image_test.sh <image>

set -euo pipefail

image="$1"
container="$(docker run -d "$image")"
trap 'docker rm -f "$container" > /dev/null' EXIT

fail() {
    echo "FAIL: $1" >&2
    docker logs "$container" >&2 || true
    exit 1
}

check() {
    docker exec -e COLLECTOR_HEALTHCHECK_MAX_AGE_HOURS="${1:-}" "$container" /healthcheck-collector.sh
}

configured="$(docker inspect --format '{{json .Config.Healthcheck.Test}}' "$container")"
[[ "$configured" == '["CMD","/healthcheck-collector.sh"]' ]] || fail "unexpected HEALTHCHECK: $configured"

for _ in {1..20}; do
    check > /dev/null 2>&1 && break
    sleep 1
done
check || fail "unhealthy while cron runs"
check 1 || fail "unhealthy right after the start with an age limit"

docker exec "$container" touch -d '3 hours ago' /tmp/scrutiny-collector-started
if check 1; then fail "healthy with no collection within the age limit"; fi
docker exec "$container" touch /tmp/scrutiny-collector-last-run
check 1 || fail "unhealthy after a recent collection"

# The cron lines run the collector through flock, so a missing flock would stop every collection.
docker exec "$container" flock --verbose -w 1 /run/scrutiny-collector-test.lock true || fail "flock does not work"

echo "PASS: health check in $image"
