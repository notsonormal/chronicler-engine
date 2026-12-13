"""Scan the Python files in scripts/ for a missing module docstring."""

from __future__ import annotations

import sys
from pathlib import Path


def check_python_file(filepath: Path) -> list[str]:
    try:
        lines = filepath.read_text(encoding="utf-8").splitlines()
    except Exception as e:
        return [f"{filepath}: error: {e}"]

    for number, line in enumerate(lines, start=1):
        first_content = line.strip()
        if not first_content:
            continue
        if first_content.startswith('"""') or first_content.startswith("'''"):
            return []
        return [
            f"{filepath}:{number}: error: Missing module docstring. "
            f'Add """One-line summary.""" as first non-blank line'
        ]
    return [f"{filepath}: error: File is empty"]


def scan_python_files(directories: list[Path]) -> int:
    errors = 0
    for directory in directories:
        if not directory.exists():
            print(f"Skipping non-existent directory: {directory}")
            continue

        for filepath in directory.rglob("*.py"):
            for violation in check_python_file(filepath):
                print(violation)
                errors += 1

    return errors


def main() -> int:
    root = Path(__file__).parent.parent

    directories = [root / "scripts"]

    print(f"Scanning Python files in: {', '.join(str(d) for d in directories)}\n")

    errors = scan_python_files(directories)

    print(f"\n{'=' * 60}")
    print(f"Summary: {errors} error(s)")

    return 1 if errors > 0 else 0


if __name__ == "__main__":
    sys.exit(main())
