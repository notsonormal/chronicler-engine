#!/usr/bin/env python3
"""Ticket 29: the deletion batches of the spec-first test rule, under the owner's option 2.

Usage: batches.py

Reads spec_first.tsv, verdicts.tsv, cover.json and matrix.json.gz beside this script, and
deleted.txt (the tests deleted so far, cumulative) when it exists. Writes batches.tsv (test, batch
number, batch name) and prints the batch table that assets/29-batches.md holds, with the offline proof of each deleted
batch: the mutants that no remaining test catches once it and every batch before it are deleted.

Option 2 (owner, 2026-12-04): every non-spec candidate whose verdict is delete or read goes;
keep-exception and keep-format stay. Batch 1 is the delete verdicts of asset 20 that the rule still
deletes. The other batches go by production file: a unit test's batch is the module beside its
`_tests.rs` file. A test under tests/ has its own test file as its batch, because every storage
and HTTP test catches the migration mutants of plumbing.rs; the table names the production file
whose mutants it catches most, plumbing.rs and db.rs aside, for a storage test file only (an HTTP
test catches mutants all over).
"""
from __future__ import annotations

import collections
import gzip
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
INFRA = {"src/adapters/driven/storage/utils/plumbing.rs", "src/adapters/driven/storage/db.rs"}


def main() -> None:
    rows = [l.split("\t") for l in (HERE / "spec_first.tsv").read_text().splitlines()[1:]]
    groups = {l.split("\t")[0]: l.split("\t")[3] for l in (HERE / "verdicts.tsv").read_text().splitlines()[1:]}
    matrix = json.load(gzip.open(HERE / "matrix.json.gz"))
    files_of: dict[str, collections.Counter] = collections.defaultdict(collections.Counter)
    for m in matrix["mutants"]:
        if m["outcome"] == "CaughtMutant":
            for t in m["failing_tests"]:
                files_of[t][m["file"]] += 1
    deleted_path = HERE / "deleted.txt"
    deleted = set()
    if deleted_path.exists():
        deleted = {l.strip() for l in deleted_path.read_text().splitlines() if l.strip() and not l.startswith("#")}

    goes = [r for r in rows if r[3] in ("delete", "read")]
    batch_of: dict[str, str] = {}
    for r in goes:
        t, f, prod = r[0], r[1], r[2]
        if groups.get(t) == "delete":
            batch_of[t] = "asset 20 delete verdicts"
            continue
        if f.startswith("tests/"):
            batch_of[t] = f
        else:
            batch_of[t] = prod

    def main_prod(test_file: str) -> str:
        c = collections.Counter()
        for t, b in batch_of.items():
            if b == test_file:
                c.update({k: v for k, v in files_of[t].items() if k not in INFRA})
        return c.most_common(1)[0][0] if c else "-"

    def order(name: str) -> tuple:
        if name == "asset 20 delete verdicts":
            return (0, name)
        layer = ["src/domain/", "src/application/", "src/adapters/driven/", "src/adapters/driving/", "src/", "tests/storage/", "tests/"]
        return (1 + next(i for i, p in enumerate(layer) if name.startswith(p)), name)

    names = sorted(set(batch_of.values()), key=order)
    number = {n: i + 1 for i, n in enumerate(names)}
    with open(HERE / "batches.tsv", "w") as out:
        out.write("test\tbatch\tname\n")
        for t in sorted(batch_of, key=lambda t: (number[batch_of[t]], t)):
            out.write(f"{t}\t{number[batch_of[t]]}\t{batch_of[t]}\n")

    caught = [set(m["failing_tests"]) for m in matrix["mutants"] if m["outcome"] == "CaughtMutant"]
    so_far: set[str] = set()
    print("| Batch | Production file | Test files | Tests | Status | Offline proof (cumulative) |")
    print("|---|---|---|---|---|---|")
    for n in names:
        ts = [t for t, b in batch_of.items() if b == n]
        tfiles = sorted({r[1] for r in goes if r[0] in ts})
        done = sum(t in deleted for t in ts)
        status = "deleted" if done == len(ts) else (f"{done} of {len(ts)} deleted" if done else "to do")
        proof = ""
        if done == len(ts):
            so_far |= set(ts)
            lost = sum(1 for c in caught if not c - so_far)
            proof = f"{len(so_far)} deleted, {lost} uncaught"
        prod = n if n.startswith("src/") else (main_prod(n) if n.startswith("tests/storage/") else "mixed")
        tf = ", ".join(f"`{x}`" for x in tfiles) if len(tfiles) <= 3 else f"{len(tfiles)} files"
        name = n if not n.startswith(("src/", "tests/")) else f"`{n}`"
        print(f"| {number[n]} {name} | `{prod}` | {tf} | {len(ts)} | {status} | {proof} |".replace("`-`", "-").replace("`mixed`", "mixed"))
    print()
    print(f"Total: {len(batch_of)} tests in {len(names)} batches; deleted {len(deleted & set(batch_of))}.")


if __name__ == "__main__":
    main()
