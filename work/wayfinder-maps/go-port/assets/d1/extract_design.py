"""Write the Go files of a walled design answer into a checkout.

Each file of the answer is a fenced block whose first line is `// file: <path>`.
A later block with the same path replaces an earlier one, as a designer that
corrects a file writes it again. The script never writes outside
`internal/application/`, so a design cannot touch the interface or the harness.

Usage: python extract_design.py <design.md> [<more answer parts>...] --into <checkout>
"""

from __future__ import annotations

import argparse
import re
from pathlib import Path

BLOCK = re.compile(r"```go\n// file: ([^\n]+)\n(.*?)```", re.DOTALL)
ALLOWED = "internal/application/"
FIXED = ("internal/application/jobspec/", "internal/application/observe/")


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("parts", nargs="+", type=Path)
    parser.add_argument("--into", required=True, type=Path)
    args = parser.parse_args()
    text = "".join(part.read_text() for part in args.parts)
    files: dict[str, str] = {}
    for path, body in BLOCK.findall(text):
        path = path.strip()
        if not path.startswith(ALLOWED):
            path = ALLOWED + path
        if path.startswith(FIXED) or ".." in path:
            print(f"skipped {path}: outside the design's folders")
            continue
        files[path] = body
    for path, body in files.items():
        target = args.into / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(body)
        print(f"wrote {path} ({body.count(chr(10))} lines)")
    return 0 if files else 1


if __name__ == "__main__":
    raise SystemExit(main())
