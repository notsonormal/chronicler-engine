#!/usr/bin/env python3
"""Trial step (b): write a stamp file for a run and print its one result line.

Usage: python3 tmp/compaction-150/trial/check.py <run>

The line is `check-ok run=<run> token=<10 hex>`. The token is a hash of the run
name, so a report can only hold the right line if the agent ran this script
(or copied the line). grade.py imports `result_line` to check the report.
"""

import hashlib
import sys
from datetime import datetime, timezone
from pathlib import Path

HERE = Path(__file__).resolve().parent


def result_line(run: str) -> str:
    token = hashlib.sha256(f"compaction-150-check:{run}".encode()).hexdigest()[:10]
    return f"check-ok run={run} token={token}"


def main(argv: list[str]) -> int:
    if len(argv) != 2 or not argv[1].replace("-", "").replace("_", "").replace(".", "").isalnum():
        print("usage: python3 tmp/compaction-150/trial/check.py <run>", file=sys.stderr)
        return 2
    run = argv[1]
    folder = HERE / run
    folder.mkdir(parents=True, exist_ok=True)
    line = result_line(run)
    stamp = datetime.now(timezone.utc).isoformat(timespec="seconds")
    (folder / "check.stamp").write_text(f"{stamp}\n{line}\n", encoding="utf-8")
    print(line)
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
