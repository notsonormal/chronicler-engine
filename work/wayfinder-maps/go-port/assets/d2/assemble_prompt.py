#!/usr/bin/env python3
"""Assemble the complete walled blind-designer prompt for D2 (storage shape).

Combines designer-prompt.md, spec.md, and all files of internal/application/storespec/.
"""
from __future__ import annotations

import argparse
from pathlib import Path


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument(
        "--go-checkout",
        type=Path,
        default=Path("/workspace/worktrees/chronicler-engine-go/03-d2-interface"),
    )
    args = parser.parse_args()

    d2_dir = Path(__file__).resolve().parent
    storespec_dir = args.go_checkout / "internal/application/storespec"
    go_files = sorted(storespec_dir.glob("*.go"))
    if not go_files:
        raise SystemExit(f"no .go files found in {storespec_dir}")

    parts: list[str] = [
        (d2_dir / "designer-prompt.md").read_text(encoding="utf-8").rstrip(),
        "\n\n# Part 1: Storage specification\n\n",
        (d2_dir / "spec.md").read_text(encoding="utf-8").rstrip(),
        "\n\n---\n\n# Part 2: Fixed Go contract package (`internal/application/storespec`)\n\n",
    ]
    for path in go_files:
        rel = f"internal/application/storespec/{path.name}"
        parts.append(f"## `{rel}`\n\n```go\n")
        parts.append(path.read_text(encoding="utf-8").rstrip())
        parts.append("\n```\n\n")

    out = d2_dir / "prompt-full.md"
    content = "".join(parts)
    out.write_text(content, encoding="utf-8")
    words = len(content.split())
    print(f"wrote {out} ({len(content.encode('utf-8'))} bytes, {words} words, {len(go_files)} Go files)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
