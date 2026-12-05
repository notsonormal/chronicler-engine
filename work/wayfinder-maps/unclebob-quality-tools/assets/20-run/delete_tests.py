#!/usr/bin/env python3
"""Ticket 29: delete test functions from a checkout.

Usage: delete_tests.py LIST --worktree DIR

LIST holds matrix test names (`<binary> <path>::<name>`), one per line; `#` lines are skipped.
For each one it removes, from its file in DIR (the file named in cover.json), the function with
its attributes, doc comments and line comments right above it, and one blank line beside it.
A file left with no test is deleted, with the `mod` line that registers it (and the
`#[cfg(test)]` and `#[path]` attributes above that line). Otherwise it edits nothing else: the
helpers and imports a deletion leaves unused are cleaned by hand.
"""
from __future__ import annotations

import argparse
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent


def skip_literal(text: str, i: int) -> int:
    """If a string, char literal or comment starts at i, the index past it; else i."""
    n = len(text)
    if text.startswith("//", i):
        j = text.find("\n", i)
        return n if j < 0 else j
    if text.startswith("/*", i):
        depth, j = 0, i
        while j < n:
            if text.startswith("/*", j):
                depth += 1; j += 2; continue
            if text.startswith("*/", j):
                depth -= 1; j += 2
                if depth == 0:
                    return j
                continue
            j += 1
        return n
    prev_ident = i > 0 and (text[i - 1].isalnum() or text[i - 1] == "_")
    m = re.compile(r'b?r(#*)"').match(text, i)
    if m and not prev_ident:
        end = text.find('"' + m.group(1), m.end())
        return n if end < 0 else end + 1 + len(m.group(1))
    if text[i] == '"' or (text.startswith('b"', i) and not prev_ident):
        j = i + (2 if text[i] == "b" else 1)
        while j < n:
            if text[j] == "\\":
                j += 2; continue
            if text[j] == '"':
                return j + 1
            j += 1
        return n
    if text[i] == "'":
        m = re.compile(r"'(?:[^'\\\n]|\\(?:x[0-9a-fA-F]{2}|u\{[0-9a-fA-F]+\}|.))'").match(text, i)
        if m:
            return m.end()
    return i


def matching(text: str, start: int, open_ch: str, close_ch: str) -> int:
    """Index past the bracket closing the one at start."""
    depth, i, n = 0, start, len(text)
    while i < n:
        j = skip_literal(text, i)
        if j != i:
            i = j; continue
        if text[i] == open_ch:
            depth += 1
        elif text[i] == close_ch:
            depth -= 1
            if depth == 0:
                return i + 1
        i += 1
    raise ValueError("unbalanced")


def fn_span(text: str, name: str) -> tuple[int, int]:
    m = re.search(r"^[ \t]*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?fn\s+" + re.escape(name) + r"\b", text, re.M)
    if not m:
        raise KeyError(name)
    paren = text.index("(", m.end())
    i = matching(text, paren, "(", ")")
    while text[i] != "{":
        j = skip_literal(text, i)
        i = j if j != i else i + 1
    end = matching(text, i, "{", "}")
    # Up over attributes and comments right above the function.
    start = m.start()
    lines_before = text[:start].split("\n")[:-1]
    k = len(lines_before)
    while k > 0:
        s = lines_before[k - 1].strip()
        if s.startswith(("#[", "//")) or (s.endswith(")]") and not s.startswith(("}", "{"))) or s.startswith("#!"):
            k -= 1
            continue
        # A multi-line attribute: walk up to its `#[` line.
        if s and k >= 2 and any(lines_before[x].strip().startswith("#[") for x in range(max(0, k - 6), k - 1)) and not s.endswith((";", "}", "{")):
            x = k - 1
            while x > 0 and not lines_before[x].strip().startswith("#["):
                x -= 1
            k = x
            continue
        break
    start = sum(len(line) + 1 for line in lines_before[:k])
    # The rest of the closing line, then one blank line.
    nl = text.find("\n", end)
    end = len(text) if nl < 0 else nl + 1
    if text.startswith("\n", end):
        end += 1
    elif start >= 1 and text[start - 1] == "\n" and start >= 2 and text[start - 2] == "\n":
        start -= 1
    return start, end


TEST_RE = re.compile(r"#\[(?:tokio::)?test\b|proptest!")


def prune_empty(root: Path, rel: str) -> None:
    """Delete a test file with no test left, and the mod line that registers it."""
    p = root / rel
    if TEST_RE.search(p.read_text()):
        return
    stem = Path(rel).stem
    pattern = re.compile(
        r"(?:^[ \t]*#\[cfg\(test\)\][ \t]*\n)?(?:^[ \t]*#\[path\s*=\s*\"[^\"]*\"\][ \t]*\n)?"
        r"^[ \t]*(?:pub(?:\([^)]*\))?\s+)?mod\s+" + re.escape(stem) + r"\s*;[ \t]*\n",
        re.M,
    )
    owners = []
    for q in list(p.parent.glob("*.rs")) + list(p.parent.parent.glob("*.rs")) + list(p.parent.glob("*/mod.rs")):
        if q == p:
            continue
        text = q.read_text()
        for m in pattern.finditer(text):
            path_attr = re.search(r'#\[path\s*=\s*"([^"]*)"\]', m.group(0))
            if path_attr:
                target = (q.parent / path_attr.group(1)).resolve()
            elif q.name in ("mod.rs", "lib.rs", "main.rs"):
                target = (q.parent / (stem + ".rs")).resolve()
            else:
                target = (q.parent / q.stem / (stem + ".rs")).resolve()
            if target == p.resolve():
                owners.append((q, m))
                break
    if len(owners) != 1:
        print(f"  EMPTY but registration not found once: {rel} ({[str(o[0]) for o in owners]})")
        return
    q, m = owners[0]
    text = q.read_text()
    q.write_text(text[: m.start()] + text[m.end():])
    p.unlink()
    print(f"  deleted empty {rel}; removed its mod line from {q.relative_to(root)}")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("list")
    ap.add_argument("--worktree", required=True)
    args = ap.parse_args()
    root = Path(args.worktree)
    cover = json.loads((HERE / "cover.json").read_text())
    files = {r["test"]: r["file"] for r in cover["records"]}
    names = [l.strip() for l in Path(args.list).read_text().splitlines() if l.strip() and not l.startswith("#")]
    by_file: dict[str, list[str]] = {}
    for t in names:
        by_file.setdefault(files[t], []).append(t.split("::")[-1])
    failed = 0
    for f, fns in sorted(by_file.items()):
        p = root / f
        text = p.read_text()
        for fn in fns:
            try:
                s, e = fn_span(text, fn)
            except KeyError:
                print(f"not found: {f}: {fn}")
                failed += 1
                continue
            text = text[:s] + text[e:]
        p.write_text(text)
        print(f"{f}: removed {len(fns)}")
        prune_empty(root, f)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
