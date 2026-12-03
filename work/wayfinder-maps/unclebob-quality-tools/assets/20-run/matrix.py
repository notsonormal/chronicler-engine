#!/usr/bin/env python3
"""Turn a cargo-mutants kill-matrix run into matrix.json.

Usage: matrix.py OUTDIR [--commit SHA]

OUTDIR holds ``mutants.out/`` (cargo-mutants' output) and ``tests.json`` (``cargo nextest list
--message-format json`` of the unmutated tree, written by run.sh before the run). The result,
``OUTDIR/matrix.json``::

    {"commit": ..., "tests": ["<binary-id> <test name>", ...],
     "mutants": [{"name", "file", "line", "function", "outcome", "failing_tests": [...], "note"?}]}

``outcome`` is cargo-mutants' own word: CaughtMutant, MissedMutant, Unviable, Timeout, Failure.
``failing_tests`` is read from the nextest status lines (FAIL, TIMEOUT, SIGABRT, ...) of the mutant's
log. It is empty for every outcome but CaughtMutant. ``note`` appears when something does not add up:
a caught mutant with no parsed failing test, or a failing test that is not in ``tests``.
The tool is safe to run on a live run: it reads only the finished outcomes.
"""
import json
import re
import subprocess
import sys
from pathlib import Path

NOT_A_FAILURE = {"PASS", "SLOW", "SKIP", "RETRY", "START", "LEAK", "DELAY", "CANCEL", "SETUP"}
STATUS_LINE = re.compile(
    r"^\s*(?:TRY \d+ )?(?P<status>[A-Z][A-Z0-9-]+)\s+\[\s*[\d.]+s\]\s+(?:\(\s*\d+/\s*\d+\)\s+)?(?P<binary>\S+)\s+(?P<test>.+?)\s*$"
)
SUMMARY_START = re.compile(r"Nextest run ID")


def test_ids(tests_json: Path) -> list[str]:
    data = json.loads(tests_json.read_text())
    ids = []
    for binary, suite in data["rust-suites"].items():
        for name, case in suite["testcases"].items():
            if not case.get("ignored", False):
                ids.append(f"{binary} {name}")
    return sorted(ids)


def failing_tests(log: Path) -> list[str]:
    """The tests that failed in the last nextest run of the log (the Test phase of the mutant)."""
    text = log.read_text(errors="replace")
    starts = [m.start() for m in SUMMARY_START.finditer(text)]
    if starts:
        text = text[starts[-1]:]
    failed = set()
    for line in text.splitlines():
        m = STATUS_LINE.match(line)
        if m and m["status"] not in NOT_A_FAILURE:
            failed.add(f"{m['binary']} {m['test']}")
    return sorted(failed)


def main(argv: list[str]) -> int:
    out = Path(argv[0])
    mo = out / "mutants.out"
    commit = argv[argv.index("--commit") + 1] if "--commit" in argv else None
    if commit is None:
        commit = (out / "COMMIT").read_text().strip() if (out / "COMMIT").exists() else None
    tests = test_ids(out / "tests.json")
    known = set(tests)
    scenarios = {m["name"]: m for m in json.loads((mo / "mutants.json").read_text())}
    outcomes = json.loads((mo / "outcomes.json").read_text())["outcomes"]
    mutants = []
    seen = set()
    for o in outcomes:
        sc = o["scenario"]
        if sc == "Baseline":
            continue
        mutant = sc["Mutant"]
        name = mutant["name"]
        seen.add(name)
        func = (mutant.get("function") or {}).get("function_name", "")
        record = {
            "name": name,
            "file": mutant["file"],
            "line": mutant["span"]["start"]["line"],
            "function": func,
            "outcome": o["summary"],
            "failing_tests": [],
        }
        if o["summary"] == "CaughtMutant":
            record["failing_tests"] = failing_tests(mo / o["log_path"])
            unknown = [t for t in record["failing_tests"] if t not in known]
            if not record["failing_tests"]:
                record["note"] = "caught, but no failing test parsed from the log"
            elif unknown:
                record["note"] = f"{len(unknown)} failing test(s) not in the test list: {unknown[:3]}"
        mutants.append(record)
    not_done = sorted(set(scenarios) - seen)
    result = {"commit": commit, "tests": tests, "mutants": mutants}
    if not_done:
        result["not_finished"] = not_done
    (out / "matrix.json").write_text(json.dumps(result, indent=1))
    counts = {}
    for m in mutants:
        counts[m["outcome"]] = counts.get(m["outcome"], 0) + 1
    print(f"{len(tests)} tests, {len(mutants)} mutants {counts}, {len(not_done)} not finished")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
