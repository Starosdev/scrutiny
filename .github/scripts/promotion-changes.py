#!/usr/bin/env python3
"""Extract the promotion PR section published in release notes."""

import re
import sys

BLOCK_START = re.compile(r"^(?: {4}| {0,3}\t| {0,3}(?:[-*+]\s|[0-9]{1,9}[.)]\s|`{3,}|~{3,}|>|<|#{1,6}\s))")
LIST_START = re.compile(r"^ {0,3}(?:[-*+]|[0-9]{1,9}[.)])[ \t]+")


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


def follows_list(lines):
    index = len(lines) - 1
    while index >= 0 and lines[index].startswith("  "):
        index -= 1
    return index >= 0 and index < len(lines) - 1 and LIST_START.match(lines[index]) is not None


def section(body, title, required=False, after_product=False):
    body = body.replace("\r\n", "\n")
    sections = []
    current = None
    fence = None
    in_comment = False
    inline_fence = 0
    product_seen = False
    for raw in body.splitlines():
        if fence is not None:
            if current is not None:
                current.append(raw)
            closing = re.fullmatch(r" {0,3}(`+|~+)[ \t]*", raw)
            if closing and closing.group(1)[0] == fence[0] and len(closing.group(1)) >= len(fence):
                fence = None
            continue

        # Indented code is literal Markdown, including HTML comment markers.
        if not in_comment and re.match(r"^(?: {4}| {0,3}\t)", raw):
            if current is not None:
                current.append(raw)
            inline_fence = 0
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
        if current and current[-1].strip() and not BLOCK_START.match(current[-1]) and not follows_list(current) and re.fullmatch(r" {0,3}(?:=+|-+)[ \t]*", line):
            while current and current[-1].strip() and not BLOCK_START.match(current[-1]):
                current.pop()
            current = None
            continue
        if re.match(r"^ {0,3}<h[12](?:[ \t>])", line, re.I):
            current = None
            continue
        heading = re.match(r"^ {0,3}(#{1,6})(?:[ \t]+|$)(.*)$", line)
        if heading and len(heading.group(1)) <= 2:
            heading_title = re.sub(r"[ \t]+#+[ \t]*$", "", heading.group(2)).strip()
            if len(heading.group(1)) == 2 and heading_title == "Product changes":
                product_seen = True
            if len(heading.group(1)) == 2 and heading_title == title and (not after_product or product_seen):
                current = []
                sections.append(current)
            else:
                current = None
            continue
        if current is not None:
            current.append(line)
    if not sections:
        if required:
            if after_product:
                raise ValueError("Add ## Product changes followed by a nonempty ## Summary.")
            raise ValueError(f"Add a ## {title} section with release-ready details.")
        return ""
    if len(sections) != 1:
        raise ValueError(f"Use exactly one ## {title} section.")
    if current is not None and fence is not None:
        raise ValueError(f"Close the code fence in ## {title}.")
    lines = sections[0]
    while lines and not lines[0].strip():
        lines.pop(0)
    while lines and not lines[-1].strip():
        lines.pop()
    section = "\n".join(lines)
    content = re.sub(r"(?m)^\s*[-*]\s*", "", section).strip()
    placeholders = {"none", "none.", "n/a", "tbd"} if title == "Changes Made" else set()
    if not content or content.lower() in placeholders or not any(char.isalnum() for char in content):
        if required:
            raise ValueError(f"Add release-ready details under ## {title}.")
        return ""
    return section


def changes(body, required=False):
    return section(body, "Changes Made", required)


if __name__ == "__main__":
    try:
        summary = "--summary" in sys.argv[1:]
        print(section(sys.stdin.read(), "Summary" if summary else "Changes Made", required="--required" in sys.argv[1:], after_product=summary and "--plain" not in sys.argv[1:]))
    except ValueError as error:
        print(error, file=sys.stderr)
        sys.exit(1)
