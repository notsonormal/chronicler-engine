#!/usr/bin/env python3
"""Write the Go files of a walled D2 design answer into a checkout.

Each file of the answer is a fenced block whose first line is `// file: <path>`.
A later block with the same path replaces an earlier one. Files may only be
written under `internal/adapters/storage/`, excluding existing slice-1 packages.
Warns loudly on any ```go fenced block that lacks a `// file:` header so a cut
continuation is never dropped silently.

Usage: python3 extract_design.py <design.md> [<more parts>...] --into <checkout>
"""
from __future__ import annotations

import argparse
import re
import sys
from pathlib import Path

ANY_GO_BLOCK = re.compile(r"```go\n(.*?)```", re.DOTALL)
ALLOWED = "internal/adapters/storage/"
FIXED = (
    "internal/adapters/storage/sqlitedb/",
    "internal/adapters/storage/catalogue/",
    "internal/adapters/storage/stories/",
)


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("parts", nargs="+", type=Path)
    parser.add_argument("--into", required=True, type=Path)
    args = parser.parse_args()
    text = "\n".join(part.read_text(encoding="utf-8") for part in args.parts)

    files: dict[str, str] = {}
    untagged = 0
    for idx, body in enumerate(ANY_GO_BLOCK.findall(text), start=1):
        first_line, _, rest = body.partition("\n")
        m = re.match(r"^//\s*file:\s*(.+)$", first_line.strip())
        if not m:
            untagged += 1
            preview = first_line[:80].replace("\n", " ")
            print(f"WARNING: ```go block #{idx} has no `// file:` line (starts with: {preview!r})", file=sys.stderr)
            continue
        path = m.group(1).strip()
        if not path.startswith(ALLOWED):
            path = ALLOWED + path.lstrip("/")
        if path.startswith(FIXED) or ".." in path:
            print(f"skipped {path}: outside the design's folders")
            continue
        files[path] = rest

    for path, body in sorted(files.items()):
        target = args.into / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(body, encoding="utf-8")
        print(f"wrote {path} ({body.count(chr(10))} lines)")

    if untagged:
        print(f"WARNING: {untagged} ```go block(s) had no `// file:` header — inspect raw answer!", file=sys.stderr)
    return 0 if files else 1


if __name__ == "__main__":
    raise SystemExit(main())
