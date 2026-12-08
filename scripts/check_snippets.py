#!/usr/bin/env python3
"""Enforce the docs embed rule: Go code blocks are embedded, never hand-copied.

Every ```go fence in docs/**/*.md must contain exactly one pymdownx.snippets
include line (``--8<--``). The included regions live in examples/, so every
block shown in the docs is re-read from code that compiles on each build and
cannot drift. Hand-copied Go blocks (zero includes) and fences splicing
multiple regions (two or more includes) both violate the rule.

```console and ```text fences are ignored; only ```go blocks are checked.

Usage: python3 scripts/check_snippets.py
Exits 0 when docs/ is clean, 1 with one line per violation (file:line)
otherwise. Runnable from any directory; stdlib only.
"""

import re
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
DOCS_DIR = REPO_ROOT / "docs"
SNIPPET_MARKER = "--8<--"

# Matches any fence line; group(2) is the info string after the backticks.
FENCE_RE = re.compile(r"^\s*(`{3,})(.*)$")


def go_fences(lines):
    """Yield (start_line, include_count) for every ```go fence in *lines*.

    start_line is 1-based and points at the fence's opening line. An unclosed
    fence ends at the last line.
    """
    in_fence = False
    start = 0
    includes = 0
    for number, line in enumerate(lines, 1):
        if in_fence and SNIPPET_MARKER in line:
            includes += 1
        fence = FENCE_RE.match(line)
        if not fence:
            continue
        if in_fence:
            yield start, includes
            in_fence = False
        elif fence.group(2).strip() == "go":
            in_fence = True
            start = number
            includes = 0
    if in_fence:  # unclosed fence: judge the content we have
        yield start, includes


def main():
    violations = 0
    fences = 0
    for path in sorted(DOCS_DIR.rglob("*.md")):
        lines = path.read_text(encoding="utf-8").splitlines()
        for start, includes in go_fences(lines):
            fences += 1
            if includes != 1:
                rel = path.relative_to(REPO_ROOT)
                print(
                    f"{rel}:{start}: go fence has {includes} --8<-- line(s); "
                    "embed source with exactly one --8<-- include"
                )
                violations += 1
    if violations:
        print(
            f"FAIL: {violations} of {fences} go fence(s) in docs/ break the embed rule",
            file=sys.stderr,
        )
        return 1
    print(f"OK: {fences} go fence(s) in docs/ all embed source via --8<--")
    return 0


if __name__ == "__main__":
    sys.exit(main())
