#!/usr/bin/env python3
"""Ticket 29: compare a real mutation run of a batch with the offline proof.

Usage: compare_run.py RUN_DIR DELETED_LIST

RUN_DIR is a run folder of `python build.py mutants start` (it holds mutants.out/). DELETED_LIST
is the cumulative list of offline_proof.py at the commit the run tested. The offline proof says a
mutant stays caught when the matrix (matrix.json.gz) caught it and one of its failing tests is not
deleted. For each mutant of the run, the script compares: a mutant the proof says stays caught but
the run missed is a disagreement. Survivors of the full matrix run (missed.txt of matrix-20) are
known and ignored. It prints the counts and every disagreement, and exits 1 on any.
"""
from __future__ import annotations

import collections
import gzip
import json
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
KNOWN = Path.home() / ".local/state/chronicler-mutants/matrix-20/full/out/mutants.out/missed.txt"


def lines(p: Path) -> set[str]:
    return {l.strip() for l in p.read_text().splitlines() if l.strip()} if p.exists() else set()


def main() -> int:
    run = Path(sys.argv[1]) / "mutants.out"
    deleted = {l.strip() for l in Path(sys.argv[2]).read_text().splitlines() if l.strip() and not l.startswith("#")}
    matrix = {m["name"]: m for m in json.load(gzip.open(HERE / "matrix.json.gz"))["mutants"]}
    known = lines(KNOWN)

    outcome = {}
    for label, f in (("caught", "caught.txt"), ("missed", "missed.txt"), ("timeout", "timeout.txt"), ("unviable", "unviable.txt")):
        for name in lines(run / f):
            outcome[name] = label

    counts = collections.Counter(outcome.values())
    print(f"run {run.parent.name}: " + ", ".join(f"{k} {v}" for k, v in sorted(counts.items())) + f" ({len(outcome)} tested)")

    expect_caught = {
        n for n, m in matrix.items()
        if m["outcome"] == "CaughtMutant" and set(m["failing_tests"]) - deleted
    }
    in_run = set(outcome)
    stays = expect_caught & in_run
    disagree = sorted(n for n in stays if outcome[n] != "caught")
    known_missed = sorted(n for n in in_run if outcome[n] == "missed" and n in known)
    other_missed = sorted(n for n in in_run if outcome[n] == "missed" and n not in known and n not in expect_caught)
    not_in_matrix = sorted(n for n in in_run if n not in matrix)

    print(f"mutants of the run the offline proof says stay caught: {len(stays)}")
    print(f"  caught in the run: {len(stays) - len(disagree)}")
    print(f"  not caught in the run (disagreements): {len(disagree)}")
    for n in disagree:
        print(f"    {outcome[n]}: {n}")
    print(f"known survivors of the matrix run, missed again: {len(known_missed)}")
    print(f"other missed (not caught in the matrix either, not a known survivor): {len(other_missed)}")
    for n in other_missed:
        print(f"    {n} (matrix: {matrix.get(n, {}).get('outcome', 'absent')})")
    print(f"mutants of the run absent from the matrix: {len(not_in_matrix)}")
    for n in not_in_matrix[:20]:
        print(f"    {n}")
    return 1 if disagree else 0


if __name__ == "__main__":
    sys.exit(main())
