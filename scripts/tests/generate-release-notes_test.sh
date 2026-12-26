#!/bin/bash

set -euo pipefail

ROOT=$(cd "$(dirname "$0")/../.." && pwd)
MOCK_BIN=$(mktemp -d)
trap 'rm -rf "$MOCK_BIN"' EXIT

cat > "$MOCK_BIN/git" <<'EOF'
#!/bin/bash
case "$1" in
    log)
        if [[ "$*" == *"--no-merges"* ]]; then
            echo "chore(release): 9.9.9"
            if [ -z "${MOCK_RANGE_EMPTY:-}" ]; then
                echo "fix(ci): repair the release workflow (#47)"
                echo "test(release): add a case (#48)"
                echo "tweak without a pr number"
            fi
        elif [[ "$*" == *"--format=%as"* ]]; then
            echo "2026-09-05"
        else
            echo "2026-09-05T00:00:00Z"
        fi
        ;;
    rev-list)
        if [ -n "${MOCK_OPERATIONAL_ONLY:-}" ]; then
            echo "operational-commit"
            echo "operational-merge"
        else
            echo "released-commit"
            echo "wrapped-commit"
            echo "wrapped-merge"
            echo "released-merge"
            echo "stale-commit"
            echo "operational-commit"
            echo "operational-merge"
            echo "none-prose-commit"
            echo "none-prose-merge"
            echo "develop-only-commit"
            echo "beta-merge"
        fi
        ;;
esac
EOF

cat > "$MOCK_BIN/gh" <<'EOF'
#!/bin/bash
case "${!#}" in
    */wrapped-commit/pulls)
        if [ -n "${MOCK_DUPLICATE_SUMMARY:-}" ]; then
            cat <<'JSON'
[{"number":45,"title":"duplicate summary","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"wrapped-merge","body":"## Product changes\n## Summary\nFirst\n## Summary\nSecond","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
            exit 0
        fi
        cat <<'JSON'
[{"number":45,"title":"fix: wrapped prose summary","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"wrapped-merge","body":"## Product changes\n\n## Summary\n\nTen commits: two features, one documentation change and six\nfixes. Two of them are the reason to promote now.\n\nA second paragraph that also\nwraps across lines.\n\n- A real bullet\n\n# Internal review\nSummary review-only detail\n\n## Changes Made\n- First detail\n```html\n<!-- literal -->\n``` trailing text\n## Still code\n```\n    <!-- literal indented\n1. Ordered detail\n2. Second detail\n---\n- Last detail\n# Testing\nReview-only detail","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
        ;;
    */released-commit/pulls)
        cat <<'JSON'
[{"number":42,"title":"feat: release change","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"released-merge","body":"## Product changes\n\n## Summary\n\n- Visible change\n\nCloses #41\n\n## Changes Made\n\n- Feature detail\n- Dependency update\n- Change 3\n- Change 4\n- Change 5\n- Change 6\n- Change 7\n- Change 8\n- Change 9\n- Change 10\n\n## Test plan\n\n- test","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
        ;;
    */stale-commit/pulls)
        cat <<'JSON'
[{"number":99,"title":"feat: stale association","merged_at":"2026-08-01T00:00:00Z","merge_commit_sha":"stale-merge","body":"## Product changes\n\n## Summary\n\n- Stale change","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
        ;;
    */operational-commit/pulls)
        cat <<'JSON'
[{"number":44,"title":"fix(release): workflow repair","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"operational-merge","body":"## Product changes\n\n## Summary\n\nNone.\n\n## Changes Made\n\n- Maintenance detail\n\n## Test plan\n\n- test","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
        ;;
    */none-prose-commit/pulls)
        cat <<'JSON'
[{"number":46,"title":"Promote develop to master: dependency updates","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"none-prose-merge","body":"## Product changes\n\n## Summary\n\nNone. Dependency updates and CI configuration only.\n\n## Reason\n\nx","base":{"ref":"master"},"head":{"ref":"develop"}}]
JSON
        ;;
    */beta-merge/pulls)
        cat <<'JSON'
[{"number":50,"title":"fix: beta change","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"beta-merge","body":"## Summary\n\nFixed in the beta.\n\n## Changes Made\n\n- Beta detail","base":{"ref":"beta"},"head":{"ref":"fix/beta"}}]
JSON
        ;;
    */develop-only-commit/pulls)
        cat <<'JSON'
[{"number":43,"title":"feat: develop-only change","merged_at":"2026-09-05T00:00:00Z","merge_commit_sha":"develop-only-commit","body":"## Product changes\n\n## Summary\n\n- Develop-only change","base":{"ref":"develop"},"head":{"ref":"feature/develop"}},{"number":44,"title":"chore: release administration","merged_at":"2026-09-05T00:00:00Z","body":"## Summary\n\n- Internal change","base":{"ref":"master"},"head":{"ref":"chore/release"}}]
JSON
        ;;
esac
EOF

chmod +x "$MOCK_BIN/git" "$MOCK_BIN/gh"

NOTES=$(PATH="$MOCK_BIN:$PATH" "$ROOT/.github/scripts/generate-release-notes.sh" v1.0.0 v1.0.1)

# `! cmd` is exempt from `set -e`, so a negated grep can never fail this script.
# refute fails explicitly when the pattern is found in the notes.
refute() {
    if grep "$@" <<< "$NOTES"; then
        echo "FAIL: unexpected match for: $*" >&2
        exit 1
    fi
}

grep -Fq "[#42](https://github.com/Starosdev/scrutiny/pull/42)" <<< "$NOTES"
grep -Fq "Visible change" <<< "$NOTES"
refute -Fq "#43"
refute -Fq "Develop-only change"
grep -Fq "Maintenance detail" <<< "$NOTES"
grep -Fq "Dependency update" <<< "$NOTES"
grep -Fq "Change 10" <<< "$NOTES"
refute -Fq "Review-only detail"
refute -Fq "Summary review-only detail"
# The backticks are literal Markdown fence characters in the expected output.
# shellcheck disable=SC2016
printf '%s' "$NOTES" | python3 -c 'import sys; s=sys.stdin.read(); marker="**[Promotion #45](https://github.com/Starosdev/scrutiny/pull/45)**\n\n"; expected="- First detail\n```html\n<!-- literal -->\n``` trailing text\n## Still code\n```\n    <!-- literal indented\n1. Ordered detail\n2. Second detail\n---\n- Last detail"; assert s.split(marker, 1)[1].strip() == expected'
refute -Fq "#99"
# A Summary that starts with `None.` and then explains is still "no product
# change". It published a bogus highlight in v1.80.3.
refute -Fq "#46"
refute -Fq "Dependency updates and CI configuration only"
refute -Fq "Stale change"
# A stable release leaves out PRs merged into a prerelease branch.
refute -Fq "#50"

# Wrapped prose must join into one item per paragraph. Emitting one bullet per
# physical line split sentences mid-way in the published v1.72.0 notes.
grep -Fq "Ten commits: two features, one documentation change and six fixes. Two of them are the reason to promote now." <<< "$NOTES"
grep -Fq "A second paragraph that also wraps across lines." <<< "$NOTES"
# the fragment must not survive as its own item
refute -qE '^[[:space:]]*-[[:space:]]+fixes\. Two of them'
# bullets alongside prose are still collected
grep -Fq "A real bullet" <<< "$NOTES"

# A release whose every PR opted out with "None." must still say what shipped.
# v1.80.4 and v1.80.5 published only a "See commit history" link.
refute -Fq "No user-facing changes"
NOTES=$(MOCK_OPERATIONAL_ONLY=1 PATH="$MOCK_BIN:$PATH" "$ROOT/.github/scripts/generate-release-notes.sh" v1.0.0 v1.0.1)
grep -Fq "No user-facing changes. This release contains maintenance only:" <<< "$NOTES"
grep -Fq -- "- **Repair the release workflow** ([#47](https://github.com/Starosdev/scrutiny/pull/47))" <<< "$NOTES"
# a type prefix is stripped from every commit subject, not only feat and fix
grep -Fq -- "- **Add a case** ([#48](https://github.com/Starosdev/scrutiny/pull/48))" <<< "$NOTES"
# a direct commit has no PR number and gets no link
grep -Fq -- "- **Tweak without a pr number**" <<< "$NOTES"
grep -Fq "Maintenance detail" <<< "$NOTES"
refute -Fq "9.9.9"
refute -Fq "commit history"

# A range with nothing but the release commit says so rather than printing an empty list.
NOTES=$(MOCK_OPERATIONAL_ONLY=1 MOCK_RANGE_EMPTY=1 PATH="$MOCK_BIN:$PATH" "$ROOT/.github/scripts/generate-release-notes.sh" v1.0.0 v1.0.1)
grep -Fq "No user-facing changes. This release contains no code changes." <<< "$NOTES"
refute -Fq "maintenance only"

# An invalid summary must fail generation rather than silently suppressing a PR.
if MOCK_DUPLICATE_SUMMARY=1 PATH="$MOCK_BIN:$PATH" "$ROOT/.github/scripts/generate-release-notes.sh" v1.0.0 v1.0.1 > "$MOCK_BIN/invalid-output" 2> "$MOCK_BIN/invalid-error"; then
    echo "FAIL: duplicate summary did not fail generation" >&2
    exit 1
fi
grep -Fq "Use exactly one ## Summary section." "$MOCK_BIN/invalid-error"

# A prerelease includes PRs into its own branch. They use the ordinary template, with no Product changes heading.
NOTES=$(PATH="$MOCK_BIN:$PATH" "$ROOT/.github/scripts/generate-release-notes.sh" v1.0.0 v1.1.0-beta.1)
grep -Fq -- "- **Beta change** ([#50](https://github.com/Starosdev/scrutiny/pull/50))" <<< "$NOTES"
grep -Fq "Fixed in the beta." <<< "$NOTES"
grep -Fq "Visible change" <<< "$NOTES"
refute -Fq "#43"

# The release workflow takes the previous tag from semantic-release, which skips prerelease tags for a stable release.
mkdir -p "$MOCK_BIN/release/node_modules/semantic-release"
cp "$ROOT/.github/scripts/run-semantic-release.mjs" "$MOCK_BIN/release/"
echo '{"type":"module","main":"index.js"}' > "$MOCK_BIN/release/node_modules/semantic-release/package.json"
cat > "$MOCK_BIN/release/node_modules/semantic-release/index.js" <<'EOF'
export default async () => ({ lastRelease: { gitTag: "v1.0.0" }, nextRelease: { version: "1.0.1", notes: "* change" } });
EOF
GITHUB_OUTPUT="$MOCK_BIN/release/output" node "$MOCK_BIN/release/run-semantic-release.mjs"
grep -Fxq "last_release_tag=v1.0.0" "$MOCK_BIN/release/output"
grep -Fq "steps.semantic.outputs.last_release_tag" "$ROOT/.github/workflows/release.yaml"
