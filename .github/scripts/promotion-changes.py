#!/usr/bin/env python3
"""Extract the promotion PR section published in release notes."""

import re
import sys


def strip_comments(line, in_comment, inline_fence):
    visible = ""
    while line:
        if in_comment:
            end = line.find("-->")
            if end < 0:
                return visible, True, inline_fence
            line = line[end + 3:]
            in_comment = False
        else:
            if line.startswith("`"):
                ticks = len(line) - len(line.lstrip("`"))
                if inline_fence == 0:
                    inline_fence = ticks
                elif ticks == inline_fence:
                    inline_fence = 0
                visible += line[:ticks]
                line = line[ticks:]
            elif inline_fence == 0 and line.startswith("<!--"):
                line = line[4:]
                in_comment = True
            else:
                visible += line[0]
                line = line[1:]
    return visible, in_comment, inline_fence


def changes(body, required=False):
    body = body.replace("\r\n", "\n")
    sections = []
    current = None
    fence = None
    in_comment = False
    inline_fence = 0
    for raw in body.splitlines():
        if fence is not None:
            if current is not None:
                current.append(raw)
            closing = re.fullmatch(r" {0,3}(`+|~+)[ \t]*", raw)
            if closing and closing.group(1)[0] == fence[0] and len(closing.group(1)) >= len(fence):
                fence = None
            continue

        if not in_comment and (not raw.strip() or re.match(r"^ {0,3}(?:#{1,6}(?:[ \t]+|$)|`{3,}|~{3,})", raw)):
            inline_fence = 0
        line, in_comment, inline_fence = strip_comments(raw, in_comment, inline_fence)
        marker = re.match(r"^ {0,3}(`{3,}|~{3,})(.*)$", line)
        if marker and not (marker.group(1)[0] == "`" and "`" in marker.group(2)):
            fence = marker.group(1)
            inline_fence = 0
            if current is not None:
                current.append(line)
            continue

        # A setext heading's text precedes its underline. Remove the text from
        # the section before stopping, since it belongs to the next heading.
        if current and current[-1].strip() and not re.match(r"^ {0,3}[-*+]\s", current[-1]) and re.fullmatch(r" {0,3}(?:=+|-+)[ \t]*", line):
            current.pop()
            current = None
            continue
        if re.match(r"^ {0,3}<h[12](?:[ \t>])", line, re.I):
            current = None
            continue
        heading = re.match(r"^ {0,3}(#{1,6})(?:[ \t]+|$)(.*)$", line)
        if heading and len(heading.group(1)) <= 2:
            title = re.sub(r"[ \t]+#+[ \t]*$", "", heading.group(2)).strip()
            if len(heading.group(1)) == 2 and title == "Changes Made":
                current = []
                sections.append(current)
            else:
                current = None
            continue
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
