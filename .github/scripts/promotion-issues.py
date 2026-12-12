#!/usr/bin/env python3
"""Check issue dispositions for a develop-to-master promotion."""

import json
import os
import re
import subprocess
import sys

REPO = os.environ.get("GITHUB_REPOSITORY", "Starosdev/scrutiny")
REFERENCE = re.compile(r"(?<![\w/.-])#(\d+)\b")
URL = re.compile(r"https://github\.com/" + re.escape(REPO) + r"/issues/(\d+)\b", re.I)
ENTRY = re.compile(r"^\s*[-*]\s*(resolved|partial|unrelated):\s*#(\d+)(?:\s+[-–—:]\s+(.+))?\s*$", re.I)
CLOSING = re.compile(r"^\s*(?:[-*]\s*)?(?:fix(?:es|ed)?|clos(?:e|es|ed)|resolv(?:e|es|ed))\s*:?\s+#(\d+)\s*$", re.I | re.M)
CLOSING_ANY = re.compile(r"\b(?:fix(?:es|ed)?|clos(?:e|es|ed)|resolv(?:e|es|ed))\s*:?\s+(?:(?:https://github\.com/" + re.escape(REPO) + r"/issues/)|(?:" + re.escape(REPO) + r")?#)(\d+)\b", re.I)


def gh(path, paginate=False):
    command = ["gh", "api"]
    if paginate:
        command += ["--paginate", "--slurp"]
    return json.loads(subprocess.check_output(command + [path], text=True))


def git(*args):
    return subprocess.check_output(["git", *args], text=True).strip()


def linked_issues(number):
    output = subprocess.check_output(["gh", "pr", "view", str(number), "--repo", REPO, "--json", "closingIssuesReferences"], text=True)
    issues = json.loads(output)["closingIssuesReferences"]
    prefix = f"https://github.com/{REPO}/issues/".lower()
    return {int(item["number"]) for item in issues if item.get("url", "").lower().startswith(prefix)}


def references(text):
    return {int(n) for n in REFERENCE.findall(text or "")} | {int(n) for n in URL.findall(text or "")}


def without_code_fences(text):
    return re.sub(r"(?ms)^\s*```[^\n]*\n.*?^\s*```[^\n]*$", "", text)


def dispositions(body):
    body = without_code_fences(body)
    sections = re.split(r"(?m)^## Issue reconciliation\s*$", body)
    if len(sections) != 2:
        raise ValueError("Add exactly one '## Issue reconciliation' section.")
    section = re.split(r"(?m)^## ", sections[1], maxsplit=1)[0]
    lines = [line.strip() for line in section.splitlines() if line.strip()]
    if lines == ["None."]:
        return {}
    result = {}
    for line in lines:
        match = ENTRY.fullmatch(line)
        if not match:
            raise ValueError(f"Invalid issue disposition: {line}")
        kind, number, reason = match.groups()
        number = int(number)
        kind = kind.lower()
        if number in result:
            raise ValueError(f"Issue #{number} has more than one disposition.")
        if kind != "resolved" and not reason:
            raise ValueError(f"Issue #{number} needs a reason for {kind}.")
        result[number] = kind
    if not result:
        raise ValueError("Declare issue dispositions or write None.")
    return result


def source_issues(base, head):
    commits = git("rev-list", f"{base}..{head}").splitlines()
    refs = set()
    seen = set()
    for commit in commits:
        refs |= references(git("show", "-s", "--format=%B", commit))
        pages = gh(f"repos/{REPO}/commits/{commit}/pulls?per_page=100", paginate=True)
        for pull in (item for page in pages for item in page):
            if pull.get("merged_at") and pull.get("base", {}).get("ref") == "develop" and pull.get("merge_commit_sha") == commit and pull["number"] not in seen:
                seen.add(pull["number"])
                refs |= references(pull.get("title", "") + "\n" + (pull.get("body") or ""))
                refs |= linked_issues(pull["number"])
    issues = set()
    for number in sorted(refs):
        item = gh(f"repos/{REPO}/issues/{number}")
        if "pull_request" not in item:
            issues.add(number)
    return issues


def validate(body, issues):
    declared = dispositions(body)
    missing = issues - declared.keys()
    if missing:
        raise ValueError("Missing dispositions: " + ", ".join(f"#{n}" for n in sorted(missing)))
    clean_body = without_code_fences(body)
    closing_lines = "\n".join(line for line in clean_body.splitlines() if not ENTRY.fullmatch(line))
    closers = {int(n) for n in CLOSING.findall(closing_lines)}
    all_closers = {int(n) for n in CLOSING_ANY.findall(clean_body)}
    resolved = {n for n, kind in declared.items() if kind == "resolved"}
    if resolved - closers:
        raise ValueError("Add a separate 'Fixes #N' line for each resolved issue: " + ", ".join(f"#{n}" for n in sorted(resolved - closers)))
    if all_closers - resolved:
        raise ValueError("Closing keywords require resolved dispositions: " + ", ".join(f"#{n}" for n in sorted(all_closers - resolved)))
    return resolved


def main():
    with open(os.environ["GITHUB_EVENT_PATH"], encoding="utf-8") as event_file:
        event = json.load(event_file)
    pull = event["pull_request"]
    body = pull.get("body") or ""
    if sys.argv[1] == "check":
        issues = source_issues(pull["base"]["sha"], pull["head"]["sha"])
        validate(body, issues)
        for number in sorted(set(dispositions(body)) - issues):
            if "pull_request" in gh(f"repos/{REPO}/issues/{number}"):
                raise ValueError(f"#{number} is a pull request, not an issue.")
        print("Referenced issues:", ", ".join(f"#{n}" for n in sorted(issues)) or "none")
    elif sys.argv[1] == "verify":
        resolved = {n for n, kind in dispositions(body).items() if kind == "resolved"}
        open_issues = [n for n in sorted(resolved) if gh(f"repos/{REPO}/issues/{n}")["state"] != "closed"]
        if open_issues:
            raise ValueError("Resolved issues still open: " + ", ".join(f"#{n}" for n in open_issues))
        print("Verified closed issues:", ", ".join(f"#{n}" for n in sorted(resolved)) or "none")
    else:
        raise ValueError("Expected check or verify")


if __name__ == "__main__":
    try:
        main()
    except (ValueError, KeyError, subprocess.CalledProcessError, json.JSONDecodeError) as exc:
        print(f"Issue reconciliation failed: {exc}", file=sys.stderr)
        sys.exit(1)
