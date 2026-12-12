#!/usr/bin/env python3
"""Extract the promotion PR section published in release notes."""

import re
import sys


def changes(body, required=False):
    body = body.replace("\r\n", "\n")
    body = re.sub(r"<!--.*?-->", "", body, flags=re.S)
    sections = []
    current = None
    fence = None
    for line in body.splitlines():
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})", line)
        if marker:
            token = marker.group(1)
            if fence is None:
                fence = token
            elif token[0] == fence[0] and len(token) >= len(fence):
                fence = None
            if current is not None:
                current.append(line)
            continue
        if fence is None and re.fullmatch(r"## Changes Made[ \t]*", line):
            current = []
            sections.append(current)
            continue
        if fence is None and re.match(r"^##\s", line):
            current = None
        if current is not None:
            current.append(line)
    if not sections:
        if required:
            raise ValueError("Add a ## Changes Made section with release-ready details.")
        return ""
    if len(sections) != 1:
        raise ValueError("Use exactly one ## Changes Made section.")
    if current is not None and fence is not None:
        raise ValueError("Close the code fence in ## Changes Made.")
    section = "\n".join(sections[0]).strip()
    content = re.sub(r"(?m)^\s*[-*]\s*", "", section).strip()
    if not content or content.lower() in {"none", "none.", "n/a", "tbd"} or not re.search(r"[A-Za-z0-9]", content):
        if required:
            raise ValueError("Add release-ready details under ## Changes Made.")
        return ""
    return section


if __name__ == "__main__":
    try:
        print(changes(sys.stdin.read(), required="--required" in sys.argv[1:]))
    except ValueError as error:
        print(error, file=sys.stderr)
        sys.exit(1)
