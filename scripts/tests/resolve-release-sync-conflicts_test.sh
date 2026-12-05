#!/bin/bash
# Reproduces the master-into-beta merge that conflicts on every release and
# checks .github/scripts/resolve-release-sync-conflicts.sh.

set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
SCRIPT="$ROOT/.github/scripts/resolve-release-sync-conflicts.sh"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

fail() {
    echo "FAIL: $*" >&2
    exit 1
}

new_repo() {
    local dir="$1"
    mkdir -p "$dir/webapp/backend/pkg/version"
    git -C "$dir" init -q -b master
    git -C "$dir" config user.email test@example.com
    git -C "$dir" config user.name test
    printf '# Changelog\n\n## [1.80.3] (2026-12-05)\n\n* old entry\n' > "$dir/CHANGELOG.md"
    printf 'package version\n\nconst VERSION = "1.80.3"\n' > "$dir/webapp/backend/pkg/version/version.go"
    printf 'one\n' > "$dir/other.go"
    git -C "$dir" add -A
    git -C "$dir" commit -q -m base
    git -C "$dir" branch beta

    # master: a release commit.
    printf '# Changelog\n\n## [1.80.4] (2026-12-05)\n\n* new entry\n\n## [1.80.3] (2026-12-05)\n\n* old entry\n' > "$dir/CHANGELOG.md"
    printf 'package version\n\nconst VERSION = "1.80.4"\n' > "$dir/webapp/backend/pkg/version/version.go"
    git -C "$dir" commit -q -am "chore(release): 1.80.4"

    # beta: its own prerelease version and changelog section.
    git -C "$dir" checkout -q beta
    printf '# Changelog\n\n## [2.0.0-beta.3] (2026-10-17)\n\n* beta entry\n\n## [1.80.3] (2026-12-05)\n\n* old entry\n' > "$dir/CHANGELOG.md"
    printf 'package version\n\nconst VERSION = "2.0.0-beta.3"\n' > "$dir/webapp/backend/pkg/version/version.go"
    git -C "$dir" commit -q -am "beta version"
}

# 1. Only the two release files conflict: resolved and committed.
ok="$WORK/ok"
new_repo "$ok"
if git -C "$ok" merge master --no-edit >/dev/null 2>&1; then
    fail "expected the merge to conflict"
fi
(cd "$ok" && bash "$SCRIPT") >/dev/null || fail "script exited non-zero for the release-only conflict"

[ "$(git -C "$ok" rev-list --parents -n1 HEAD | wc -w)" -eq 3 ] || fail "HEAD is not a merge commit"
[ -z "$(git -C "$ok" status --porcelain)" ] || fail "working tree is not clean"
grep -Fq 'const VERSION = "2.0.0-beta.3"' "$ok/webapp/backend/pkg/version/version.go" || fail "version.go did not keep the beta version"
if grep -qE '^(<<<<<<<|=======|>>>>>>>)' "$ok/CHANGELOG.md"; then
    fail "conflict markers left in CHANGELOG.md"
fi
order=$(grep -n '^## \[' "$ok/CHANGELOG.md" | sed 's/^[0-9]*://' | tr '\n' ' ')
[ "$order" = "## [2.0.0-beta.3] (2026-10-17) ## [1.80.4] (2026-12-05) ## [1.80.3] (2026-12-05) " ] || fail "unexpected CHANGELOG section order: $order"
grep -Fq "beta entry" "$ok/CHANGELOG.md" || fail "beta entry lost"
grep -Fq "new entry" "$ok/CHANGELOG.md" || fail "master entry lost"

# 2. A third file conflicts too: refuse, leave the merge in progress.
bad="$WORK/bad"
new_repo "$bad"
git -C "$bad" checkout -q master
printf 'master\n' > "$bad/other.go"
git -C "$bad" commit -q -am "master touches other.go"
git -C "$bad" checkout -q beta
printf 'beta\n' > "$bad/other.go"
git -C "$bad" commit -q -am "beta touches other.go"
head_before=$(git -C "$bad" rev-parse HEAD)
if git -C "$bad" merge master --no-edit >/dev/null 2>&1; then
    fail "expected the second merge to conflict"
fi
if (cd "$bad" && bash "$SCRIPT") >/dev/null 2>&1; then
    fail "script resolved a merge with an extra conflicting file"
fi
[ -f "$bad/.git/MERGE_HEAD" ] || fail "merge was not left in progress"
[ "$(git -C "$bad" rev-parse HEAD)" = "$head_before" ] || fail "script committed despite the extra conflict"

echo "resolve-release-sync-conflicts: ok"
