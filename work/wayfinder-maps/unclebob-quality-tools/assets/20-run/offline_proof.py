#!/usr/bin/env python3
"""Ticket 29: the offline proof of a batch of test deletions.

Usage: offline_proof.py DELETED_LIST [--worktree DIR]

DELETED_LIST holds the tests deleted so far (cumulative), one matrix test name per line
(`<binary> <path>::<name>`, as in matrix.json.gz and spec_first.tsv). Blank lines and lines that
start with `#` are skipped.

The check reads matrix.json.gz beside this script. src/ and tests/ must equal its commit (2c629fe0)
except for the deleted tests, so a batch that edits a test or follows a src/ change needs a real
mutation run instead. For each caught mutant, at least one of its failing tests must remain. It
prints every mutant that would become uncaught, and exits 1 when there is one.

With --worktree, it also checks that each deleted test function is gone from its file in DIR,
and that each test still in the matrix is still there (a test deleted by mistake).
"""
from __future__ import annotations

import argparse
import gzip
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("deleted")
    ap.add_argument("--worktree")
    args = ap.parse_args()

    matrix = json.load(gzip.open(HERE / "matrix.json.gz"))
    cover = json.loads((HERE / "cover.json").read_text())
    files = {r["test"]: r["file"] for r in cover["records"]}

    deleted = {
        line.strip()
        for line in Path(args.deleted).read_text().splitlines()
        if line.strip() and not line.startswith("#")
    }
    unknown = sorted(deleted - set(files))
    if unknown:
        print(f"{len(unknown)} deleted names are not tests of the matrix:")
        print("\n".join(f"  {t}" for t in unknown))
        return 1

    caught = [m for m in matrix["mutants"] if m["outcome"] == "CaughtMutant"]
    uncaught = [m for m in caught if not set(m["failing_tests"]) - deleted]

    print(f"matrix {matrix['commit'][:8]}: {len(files)} tests, {len(caught)} caught mutants")
    print(f"deleted (cumulative): {len(deleted)}, tests left: {len(files) - len(deleted)}")
    print(f"mutants that would become uncaught: {len(uncaught)}")
    for m in uncaught:
        print(f"  {m['name']}")

    bad = 0
    if args.worktree:
        root = Path(args.worktree)
        texts: dict[str, str] = {}
        for t, f in files.items():
            if f not in texts:
                p = root / f
                texts[f] = p.read_text() if p.exists() else ""
            name = t.split("::")[-1]
            present = re.search(r"\bfn\s+" + re.escape(name) + r"\b", texts[f]) is not None
            if t in deleted and present:
                print(f"  still in {f}: {name}")
                bad += 1
            elif t not in deleted and not present:
                print(f"  missing but not in the list, {f}: {name}")
                bad += 1
        print(f"worktree check: {bad} mismatches")
    return 1 if uncaught or bad else 0


if __name__ == "__main__":
    sys.exit(main())
