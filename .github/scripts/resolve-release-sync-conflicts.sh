#!/bin/bash
# Finish a conflicted `git merge origin/master` on beta when the only conflicts
# are the two files every master release commit edits.
#
# semantic-release writes the version into webapp/backend/pkg/version/version.go
# and a new section into CHANGELOG.md on master. beta keeps its own prerelease
# version and its own changelog sections, so each master release conflicts on
# exactly those two files. The resolution is the same every time:
#
# - version.go keeps the beta version.
# - CHANGELOG.md keeps the beta sections first, then the master entries.
#
# Any other conflict, or any other kind of conflict in these files, exits 1 and
# leaves the merge in progress so the caller can abort it and open a PR.
set -euo pipefail

VERSION_FILE="webapp/backend/pkg/version/version.go"
CHANGELOG_FILE="CHANGELOG.md"

status=$(git status --porcelain)
conflicted=$(printf '%s\n' "$status" | grep -E '^(DD|AU|UD|UA|DU|AA|UU) ' || true)
if [ -z "$conflicted" ]; then
    echo "No merge conflicts to resolve." >&2
    exit 1
fi

while IFS= read -r line; do
    code="${line:0:2}"
    path="${line:3}"
    if [ "$code" != "UU" ] || { [ "$path" != "$VERSION_FILE" ] && [ "$path" != "$CHANGELOG_FILE" ]; }; then
        echo "Not auto-resolvable: $line" >&2
        exit 1
    fi
done <<< "$conflicted"

if grep -q "^UU $VERSION_FILE\$" <<< "$conflicted"; then
    git checkout --ours -- "$VERSION_FILE"
    git add "$VERSION_FILE"
fi

if grep -q "^UU $CHANGELOG_FILE\$" <<< "$conflicted"; then
    python3 -I - "$CHANGELOG_FILE" <<'PY'
import re
import sys

path = sys.argv[1]
text = open(path).read()
pattern = re.compile(r"<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n", re.S)
# Beta side first, a blank line, then the master side.
text, count = pattern.subn(lambda m: m.group(1).rstrip("\n") + "\n\n" + m.group(2), text)
if count == 0 or re.search(r"^(<<<<<<<|=======|>>>>>>>)", text, re.M):
    sys.exit("CHANGELOG.md still has conflict markers after resolution")
open(path, "w").write(text)
PY
    git add "$CHANGELOG_FILE"
fi

git commit --no-edit
echo "Resolved release-commit conflicts in $VERSION_FILE and $CHANGELOG_FILE."
