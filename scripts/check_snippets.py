#!/usr/bin/env python3
"""Enforce the docs embed rule: Go code is embedded via VitePress snippet
directives, never hand-copied into a fence.

Every fence opening with `go` (with or without a label) in docs/**/*.md is a
violation: all Go shown in the docs must come from examples/ through a
VitePress-native bare-line directive

    <<< RELPATH#region

where RELPATH is relative to the containing markdown file and REGION is a
`// #region NAME` / `// #endregion NAME` pair in the target Go file. The
VitePress build silently renders the WHOLE file when a region name does not
match, so this checker verifies every directive's target file exists and
carries both region markers, failing with file:line before the build can
hide a mistake.

```console and ```text fences are ignored; only `go` fences are checked.

Usage: python3 scripts/check_snippets.py
Exits 0 when docs/ is clean, 1 with one line per violation (file:line)
otherwise. Runnable from any directory; stdlib only.
"""

import re
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent
DOCS_DIR = REPO_ROOT / "docs"

# Matches any fence line; group(2) is the info string after the backticks.
FENCE_RE = re.compile(r"^\s*(`{3,})(.*)$")

# A bare-line VitePress snippet directive: `<<< path#region`, optionally
# followed by VitePress meta `{lines lang attrs}` or `[title]`.
DIRECTIVE_RE = re.compile(
    r"^<<<\s+(?P<path>[^\s#]+)(?:#(?P<region>[\w*-]+))?"
    r"(?:\s*\{[^}]*\})?(?:\s*\[[^\]]*\])?\s*$"
)

# Go comment-form region markers, as emitted in examples/**/*.go.
REGION_START_RE = re.compile(r"^//\s+#region\s+(?P<name>[\w*-]+)\s*$")
REGION_END_RE = re.compile(r"^//\s+#endregion\s+(?P<name>[\w*-]+)\s*$")


def go_fence_starts(lines):
    """Yield the 1-based line numbers of every fence opening whose info
    string starts with `go` (with or without a label, e.g. `go [name]`).

    An unclosed fence still counts; judging closes on the next fence line.
    """
    in_fence = False
    for number, line in enumerate(lines, 1):
        fence = FENCE_RE.match(line)
        if not fence:
            continue
        if in_fence:
            in_fence = False
            continue
        info = fence.group(2).strip()
        # Split on whitespace and on the separators shiki/MDInfo accepts
        # after the language (brackets, braces, parens, comma, angle), so
        # exotic info forms like "go,vue" or "go>file" still count as go.
        first_word = re.split(r"[\s\[{(,>]", info, maxsplit=1)[0]
        if first_word == "go":
            yield number
            in_fence = True


def regions_of(lines):
    """Return (starts, ends): sets of region names opened/closed in *lines*."""
    starts, ends = set(), set()
    for line in lines:
        m = REGION_START_RE.match(line)
        if m:
            starts.add(m.group("name"))
            continue
        m = REGION_END_RE.match(line)
        if m:
            ends.add(m.group("name"))
    return starts, ends


def main():
    violations = 0
    directives = 0
    files_walked = 0
    for path in sorted(DOCS_DIR.rglob("*.md")):
        if ".vitepress" in path.parts:
            continue
        files_walked += 1
        lines = path.read_text(encoding="utf-8").splitlines()
        rel = path.relative_to(REPO_ROOT)

        for start in go_fence_starts(lines):
            print(f"{rel}:{start}: hand-written go fence; embed the source "
                  "with a <<< RELPATH#region directive instead")
            violations += 1

        for number, line in enumerate(lines, 1):
            if not line.startswith("<<<"):
                continue
            m = DIRECTIVE_RE.match(line)
            if not m:
                print(f"{rel}:{number}: unparseable snippet directive: {line!r}")
                violations += 1
                continue
            directives += 1
            target = (path.parent / m.group("path")).resolve()
            region = m.group("region")
            if region is None:
                print(f"{rel}:{number}: snippet directive has no #region; "
                      "name the region to embed")
                violations += 1
                continue
            if not target.is_file():
                print(f"{rel}:{number}: snippet target not found: {target}")
                violations += 1
                continue
            starts, ends = regions_of(target.read_text(encoding="utf-8").splitlines())
            if region not in starts:
                print(f"{rel}:{number}: {target} has no "
                      f"'// #region {region}' marker")
                violations += 1
            elif region not in ends:
                print(f"{rel}:{number}: {target} has no "
                      f"'// #endregion {region}' marker")
                violations += 1

    if violations:
        print(
            f"FAIL: {violations} violation(s) across {files_walked} file(s); "
            f"{directives} snippet directive(s) checked",
            file=sys.stderr,
        )
        return 1
    print(
        f"OK: {directives} snippet directive(s) across {files_walked} file(s) "
        "all resolve to marked regions in examples/; no hand-written go fences"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
