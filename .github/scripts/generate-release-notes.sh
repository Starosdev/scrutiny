#!/bin/bash
# Generate release notes from PRs represented by commits between two tags.
# Usage: ./generate-release-notes.sh <previous-tag> <new-tag>
#
# This script is deterministic:
# - merged PR commits in the tagged range determine included PRs
# - PRs into master count, and for a prerelease tag also PRs into its branch (v2.0.0-beta.1: beta)
# - PR ## Summary blocks provide normal note content
# - promotion ## Changes Made blocks are included without a bullet limit
# - PRs into master opt in through a ## Product changes section; PRs into a prerelease branch
#   follow the ordinary template, so their plain ## Summary is used
# - linked issues come from PR bodies
# - when every PR opts out, the range's commits are listed so the notes are never empty
# - completeness is validated before notes are emitted

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PREV_TAG="${1:-}"
NEW_TAG="${2:-}"
REPO="${GITHUB_REPOSITORY:-Starosdev/scrutiny}"
MAX_SUMMARY_BULLETS=8
if [ -z "$PREV_TAG" ] || [ -z "$NEW_TAG" ]; then
    echo "Usage: $0 <previous-tag> <new-tag>" >&2
    exit 1
fi

BASE_BRANCHES='["master"]'
if [[ "$NEW_TAG" =~ -([A-Za-z]+)\. ]]; then
    BASE_BRANCHES="[\"master\",\"${BASH_REMATCH[1]}\"]"
fi

echo "Generating release notes for $PREV_TAG..$NEW_TAG" >&2

RELEASE_DATE=$(git log -1 --format=%as "$NEW_TAG" 2>/dev/null || date +%Y-%m-%d)

PRS_JSON=$(mktemp)
OUTPUT_FILE=$(mktemp)
EXPECTED_FILE=$(mktemp)
RANGE_COMMITS_FILE=$(mktemp)
trap 'rm -f "$PRS_JSON" "$OUTPUT_FILE" "$EXPECTED_FILE" "$RANGE_COMMITS_FILE"' EXIT

git rev-list "$PREV_TAG..$NEW_TAG" > "$RANGE_COMMITS_FILE"

while IFS= read -r commit; do
    [ -z "$commit" ] && continue
    gh api --paginate "repos/$REPO/commits/$commit/pulls" \
        | jq --argjson bases "$BASE_BRANCHES" '[.[] | select(.base.ref as $base | $bases | index($base)) | select(.merged_at != null) | {
            number,
            title,
            mergedAt: .merged_at,
            mergeCommitSha: .merge_commit_sha,
            body,
            baseRefName: .base.ref,
            headRefName: .head.ref
        }]' >> "$PRS_JSON"
done < <(git rev-list "$PREV_TAG..$NEW_TAG")

MERGED_JSON=$(jq -s --rawfile range_commits "$RANGE_COMMITS_FILE" '
    flatten
    | unique_by(.number)
    | map(select(
        .mergeCommitSha as $merge_commit
        | $merge_commit != null
        | ($range_commits | split("\n") | index($merge_commit)) != null
    ))
    | sort_by(.mergedAt, .number)
' "$PRS_JSON")

get_summary_block() {
    local body="$1" base="$2"
    local args=(--summary)
    [ -z "$body" ] && return
    [ "$base" = "master" ] || args+=(--plain)

    printf '%s' "$body" | python3 "$SCRIPT_DIR/promotion-changes.py" "${args[@]}"
}

has_product_changes() {
    local summary="$1"

    [ -n "$summary" ] || return 1

    # A Summary is "no product change" when any line is exactly `None.`, or when
    # its first non-blank line starts with `None.` followed by an explanation.
    # The second form published a no-change promotion as a highlight in v1.80.3.
    local lines first
    lines=$(printf '%s\n' "$summary" | tr -d '\r' | sed '/^[[:space:]]*$/d')
    if printf '%s\n' "$lines" | grep -qx 'None\.'; then
        return 1
    fi
    first=$(printf '%s\n' "$lines" | awk 'NR==1{print; exit}')
    if [[ "$first" =~ ^[[:space:]]*None\.([[:space:]]|$) ]]; then
        return 1
    fi
    return 0
}

clean_text() {
    sed 's/\*\*//g; s/`//g; s/^[[:space:]]*//; s/[[:space:]]*$//'
}

extract_summary_items() {
    local summary_block="$1"
    [ -z "$summary_block" ] && return

    local prose_lines bullet_lines
    # Join wrapped prose into one item per paragraph. A summary written as
    # hard-wrapped paragraphs used to emit one bullet per physical line, which
    # split sentences mid-way in the published notes. Blank lines separate
    # paragraphs; bullets are collected separately below and are unaffected.
    prose_lines=$(
        echo "$summary_block" \
            | grep -v '^[[:space:]]*[-*] ' \
            | grep -v '^#' \
            | grep -vE '^(Closes|Fixes|Resolves) #[0-9]+$' \
            | awk '
                /^[[:space:]]*$/ {
                    if (para != "") { print para; para = "" }
                    next
                }
                {
                    line = $0
                    gsub(/^[[:space:]]+|[[:space:]]+$/, "", line)
                    if (line == "") next
                    para = (para == "") ? line : para " " line
                }
                END { if (para != "") print para }
            ' \
            | clean_text || true
    )
    bullet_lines=$(
        echo "$summary_block" \
            | sed -n 's/^[[:space:]]*[-*] //p' \
            | clean_text || true
    )

    if [ -n "$prose_lines" ]; then
        printf '%s\n' "$prose_lines"
        if [ -n "$bullet_lines" ]; then
            printf '%s\n' "$bullet_lines" | head -n "$MAX_SUMMARY_BULLETS"
        fi
    elif [ -n "$bullet_lines" ]; then
        printf '%s\n' "$bullet_lines" | head -n "$MAX_SUMMARY_BULLETS"
    fi
}

extract_closes() {
    local body="$1"
    [ -z "$body" ] && return

    echo "$body" \
        | grep -oE '(Closes|Fixes|Resolves) #[0-9]+' \
        | awk '!seen[$0]++' \
        | while IFS= read -r ref; do
            local keyword issue_num
            keyword=$(echo "$ref" | grep -oE '^(Closes|Fixes|Resolves)')
            issue_num=$(echo "$ref" | grep -oE '[0-9]+$')
            echo "$keyword [#$issue_num](https://github.com/$REPO/issues/$issue_num)"
        done || true
}

clean_title() {
    local title="$1"
    title=$(echo "$title" | sed -E 's/^(feat|fix|refactor|docs|ci|build|perf|chore|test|style)(\(.+\))?!?:[[:space:]]*//')
    title=$(echo "$title" | sed -E 's/[[:space:]]*\((#[0-9]+|SCR-[0-9]+)\)[[:space:]]*$//')
    echo "$(echo "${title:0:1}" | tr '[:lower:]' '[:upper:]')${title:1}"
}

append_expected_items() {
    local pr_num="$1"
    local items="$2"
    [ -z "$items" ] && return

    while IFS= read -r item; do
        [ -n "$item" ] && printf '%s\t%s\n' "$pr_num" "$item" >> "$EXPECTED_FILE"
    done <<< "$items"
}

format_entry() {
    local pr_num="$1"
    local pr_title="$2"
    local pr_body="$3"
    local summary="$4"
    local link="https://github.com/$REPO/pull/$pr_num"

    local title closes closes_inline summary_items
    title=$(clean_title "$pr_title")
    closes=$(extract_closes "$pr_body")
    summary_items=$(extract_summary_items "$summary")

    append_expected_items "$pr_num" "$summary_items"

    ENTRY="- **$title** ([#$pr_num]($link))"
    if [ -n "$closes" ]; then
        closes_inline=$(echo "$closes" | awk 'NR>1{printf ", "} {printf "%s", $0} END{print ""}')
        ENTRY="$ENTRY - $closes_inline"
    fi
    ENTRY="$ENTRY"$'\n'

    if [ -n "$summary_items" ]; then
        while IFS= read -r item; do
            [ -n "$item" ] && ENTRY="$ENTRY""  - $item"$'\n'
        done <<< "$summary_items"
    fi
}

declare -a FEATURES=()
declare -a FIXES=()
declare -a REFACTORS=()
declare -a DOCS=()
declare -a DEPS=()
declare -a CICD=()
declare -a HIGHLIGHTS=()
declare -a OTHER=()
declare -a PROMOTION_CHANGES=()
HAS_ENTRIES=0

PR_COUNT=$(echo "$MERGED_JSON" | jq 'length')

for ((i = 0; i < PR_COUNT; i++)); do
    pr_num=$(echo "$MERGED_JSON" | jq -r ".[$i].number")
    pr_title=$(echo "$MERGED_JSON" | jq -r ".[$i].title")
    pr_body=$(echo "$MERGED_JSON" | jq -r ".[$i].body // \"\"")
    pr_head=$(echo "$MERGED_JSON" | jq -r ".[$i].headRefName // \"\"")
    pr_base=$(echo "$MERGED_JSON" | jq -r ".[$i].baseRefName")

    [ -z "$pr_num" ] && continue

    if [ "$pr_head" = "develop" ]; then
        changes=$(printf '%s' "$pr_body" | python3 "$SCRIPT_DIR/promotion-changes.py")
        if [ -n "$changes" ]; then
            PROMOTION_CHANGES+=("**[Promotion #$pr_num](https://github.com/$REPO/pull/$pr_num)**"$'\n\n'"$changes")
            append_expected_items "$pr_num" "$changes"
        fi
    fi

    summary=$(get_summary_block "$pr_body" "$pr_base")
    if ! has_product_changes "$summary"; then
        continue
    fi

    format_entry "$pr_num" "$pr_title" "$pr_body" "$summary"

    if [ "$pr_head" = "develop" ]; then
        HIGHLIGHTS+=("$ENTRY")
    elif [[ "$pr_title" =~ ^feat(\(.+\))?:|^feat!(\(.+\))?: ]]; then
        FEATURES+=("$ENTRY")
    elif [[ "$pr_title" =~ ^fix(\(.+\))?:|^fix!(\(.+\))?: ]]; then
        FIXES+=("$ENTRY")
    elif [[ "$pr_title" =~ ^refactor(\(.+\))?: ]]; then
        REFACTORS+=("$ENTRY")
    elif [[ "$pr_title" =~ ^docs(\(.+\))?: ]]; then
        DOCS+=("$ENTRY")
    elif [[ "$pr_title" =~ ^ci(\(.+\))?:|^chore\((ci|docker)\): ]]; then
        CICD+=("$ENTRY")
    elif [[ "$pr_title" =~ ^chore\(deps\):|[Dd]ependen|[Uu]pdate.*go\.(mod|sum) ]]; then
        DEPS+=("$ENTRY")
    else
        OTHER+=("$ENTRY")
    fi
done

print_section() {
    local heading="$1"
    shift
    local entries=("$@")

    [ ${#entries[@]} -eq 0 ] && return

    {
        echo "### $heading"
        echo ""
        for entry in "${entries[@]}"; do
            echo "$entry"
        done
        echo ""
    } >> "$OUTPUT_FILE"
}

{
    echo "## [$NEW_TAG](https://github.com/$REPO/compare/$PREV_TAG...$NEW_TAG) ($RELEASE_DATE)"
    echo ""
} > "$OUTPUT_FILE"

if [ ${#FEATURES[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Features" "${FEATURES[@]}"
fi
if [ ${#FIXES[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Bug Fixes" "${FIXES[@]}"
fi
if [ ${#HIGHLIGHTS[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Release Highlights" "${HIGHLIGHTS[@]}"
fi
if [ ${#REFACTORS[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Refactoring" "${REFACTORS[@]}"
fi
if [ ${#DOCS[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Documentation" "${DOCS[@]}"
fi
if [ ${#DEPS[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Dependencies" "${DEPS[@]}"
fi
if [ ${#CICD[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "CI/CD" "${CICD[@]}"
fi
if [ ${#OTHER[@]} -gt 0 ]; then
    HAS_ENTRIES=1
    print_section "Other Changes" "${OTHER[@]}"
fi

# Every PR in the range opted out with "None.", so no entry above says what
# shipped. List the range's commits instead, so a reader never has to follow a
# link to learn what changed. Release commits and merge commits carry no change.
list_range_changes() {
    local subject pr_num
    git log --no-merges --format='%s' "$PREV_TAG..$NEW_TAG" \
        | grep -Ev '^chore\(release\):' \
        | while IFS= read -r subject; do
            [ -z "$subject" ] && continue
            pr_num=$(echo "$subject" | sed -nE 's/.*\(#([0-9]+)\)[[:space:]]*$/\1/p')
            if [ -n "$pr_num" ]; then
                echo "- **$(clean_title "$subject")** ([#$pr_num](https://github.com/$REPO/pull/$pr_num))"
            else
                echo "- **$(clean_title "$subject")**"
            fi
        done || true
}

if [ "$HAS_ENTRIES" -eq 0 ]; then
    RANGE_CHANGES=$(list_range_changes)
    {
        echo "### Changes"
        echo ""
        if [ -n "$RANGE_CHANGES" ]; then
            echo "No user-facing changes. This release contains maintenance only:"
            echo ""
            echo "$RANGE_CHANGES"
        else
            echo "No user-facing changes. This release contains no code changes."
        fi
        echo ""
    } >> "$OUTPUT_FILE"
fi

print_section "Included Changes" "${PROMOTION_CHANGES[@]}"

validate_output() {
    local missing=0
    while IFS=$'\t' read -r pr_num item; do
        [ -z "$item" ] && continue
        if ! grep -Fq -- "$item" "$OUTPUT_FILE"; then
            echo "Missing release note item from PR #$pr_num: $item" >&2
            missing=1
        fi
    done < "$EXPECTED_FILE"

    if [ "$missing" -ne 0 ]; then
        echo "Release note validation failed; refusing to emit incomplete raw notes." >&2
        exit 1
    fi
}

validate_output
cat "$OUTPUT_FILE"
