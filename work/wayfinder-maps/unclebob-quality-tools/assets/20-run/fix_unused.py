#!/usr/bin/env python3
"""Ticket 29: remove the imports and test helpers that test deletions left unused.

Usage: fix_unused.py BUILD_LOG --worktree DIR

Reads the clippy errors of a `python build.py clippy` log:
- `unused import(s): ...`: removes those names from the `use` statement at the reported place;
- `function `x` is never used` and `method `x` is never used`: removes the function, with its
  attributes and comments, but only in a `_tests.rs` file, a file under tests/, or behind
  `#[cfg(test)]`;
- `constant`/`static` never used in a test file: removes the item line.
It prints every other error, for a person to fix. Run `python build.py fmt` after it.
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from delete_tests import fn_span, matching, skip_literal  # noqa: E402

ERR_RE = re.compile(r"^error: (.*)\n\s*--> ([^:]+):(\d+):(\d+)", re.M)


def parse_tree(s: str, i: int = 0) -> tuple[list, int]:
    """A use tree as a list of (path, children-or-None); children is a list of the same."""
    items, cur = [], ""
    while i < len(s):
        c = s[i]
        if c == "{":
            kids, i = parse_tree(s, i + 1)
            items.append((cur.strip(), kids)); cur = ""
            continue
        if c == "}":
            if cur.strip():
                items.append((cur.strip(), None))
            return items, i + 1
        if c == ",":
            if cur.strip():
                items.append((cur.strip(), None))
            cur = ""; i += 1
            continue
        cur += c; i += 1
    if cur.strip():
        items.append((cur.strip(), None))
    return items, i


def leaf_name(path: str) -> str:
    m = re.search(r"\bas\s+(\w+)$", path)
    if m:
        return m.group(1)
    return path.rstrip(":").split("::")[-1].strip()


def prune(items: list, names: set[str], prefix: str = "") -> list:
    out = []
    for path, kids in items:
        if kids is None:
            full = (prefix + path).replace(" ", "")
            if leaf_name(path) in names or full in names or path in names:
                continue
            out.append((path, None))
        else:
            k = prune(kids, names, prefix + path)
            if k:
                out.append((path, k))
    return out


def render(items: list) -> str:
    parts = []
    for path, kids in items:
        if kids is None:
            parts.append(path)
        elif len(kids) == 1:
            parts.append(path + render(kids))
        else:
            parts.append(path + "{" + ", ".join(render([k]) for k in kids) + "}")
    return ", ".join(parts)


def fix_use(text: str, line: int, names: set[str]) -> str:
    offs = [0]
    for ln in text.split("\n"):
        offs.append(offs[-1] + len(ln) + 1)
    pos = offs[line - 1]
    start = text.rfind("use ", 0, pos + 200)
    # The `use` that holds the reported line: the last `use` at or before the line.
    for m in re.finditer(r"^[ \t]*(?:pub(?:\([^)]*\))?\s+)?use\s+", text, re.M):
        if m.start() <= pos:
            start = m.start()
    head = re.match(r"[ \t]*(?:pub(?:\([^)]*\))?\s+)?use\s+", text[start:])
    end = text.index(";", start)
    tree_src = text[start + head.end(): end]
    items, _ = parse_tree(tree_src)
    kept = prune(items, names)
    stmt_end = end + 1
    if text.startswith("\n", stmt_end):
        stmt_end += 1
    if not kept:
        return text[:start] + text[stmt_end:]
    return text[:start] + head.group(0) + render(kept) + ";\n" + text[stmt_end:]


def is_test_place(rel: str, text: str, line: int) -> bool:
    if rel.endswith("_tests.rs") or rel.startswith("tests/"):
        return True
    before = text.split("\n")[max(0, line - 4): line - 1]
    return any("#[cfg(test)]" in b for b in before)


def remove_item_line(text: str, line: int) -> str:
    lines = text.split("\n")
    i = line - 1
    j = i
    while not lines[j].rstrip().endswith(";"):
        j += 1
    k = i
    while k > 0 and lines[k - 1].strip().startswith(("#[", "//")):
        k -= 1
    del lines[k: j + 1]
    return "\n".join(lines)


def remove_type(text: str, name: str) -> str:
    """Remove a struct or enum and its impl blocks."""
    for pat in (r"^[ \t]*(?:pub(?:\([^)]*\))?\s+)?(?:struct|enum)\s+" + name + r"\b",
                r"^[ \t]*impl(?:<[^>]*>)?\s+(?:[\w:<>]+\s+for\s+)?" + name + r"\b"):
        while True:
            m = re.search(pat, text, re.M)
            if not m:
                break
            i = m.end()
            while text[i] not in "{;":
                i += 1
            end = matching(text, i, "{", "}") if text[i] == "{" else i + 1
            lines_before = text[:m.start()].split("\n")[:-1]
            k = len(lines_before)
            while k > 0 and lines_before[k - 1].strip().startswith(("#[", "//")):
                k -= 1
            start = sum(len(x) + 1 for x in lines_before[:k])
            nl = text.find("\n", end)
            end = len(text) if nl < 0 else nl + 1
            if text.startswith("\n", end):
                end += 1
            text = text[:start] + text[end:]
    return text


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("log")
    ap.add_argument("--worktree", required=True)
    args = ap.parse_args()
    root = Path(args.worktree)
    log = Path(args.log).read_text()
    errors = sorted(set((m.group(2), int(m.group(3)), m.group(1)) for m in ERR_RE.finditer(log)),
                    key=lambda e: (e[0], -e[1]))
    left = 0
    for rel, line, msg in errors:
        p = root / rel
        text = p.read_text()
        m = re.match(r"unused imports?: (.*)", msg)
        if m:
            names = set(re.findall(r"`([^`]+)`", m.group(1)))
            p.write_text(fix_use(text, line, names))
            continue
        m = re.match(r"(?:functions?|methods?|associated functions?|associated items?) (.*) (?:is|are) never used", msg)
        if m and is_test_place(rel, text, line):
            for name in re.findall(r"`(\w+)`", m.group(1)):
                s, e = fn_span(text, name)
                text = text[:s] + text[e:]
            p.write_text(text)
            continue
        m = re.match(r"(?:constant|static) `(\w+)` is never used", msg)
        if m and is_test_place(rel, text, line):
            p.write_text(remove_item_line(text, line))
            continue
        m = re.match(r"(?:struct|enum) `(\w+)` is never (?:constructed|used)", msg)
        if m and is_test_place(rel, text, line):
            p.write_text(remove_type(text, m.group(1)))
            continue
        print(f"by hand: {rel}:{line}: {msg}")
        left += 1
    print(f"{len(errors)} errors read, {left} left for a person")
    return 0


if __name__ == "__main__":
    sys.exit(main())
