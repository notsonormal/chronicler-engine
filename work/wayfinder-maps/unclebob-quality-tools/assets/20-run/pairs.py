#!/usr/bin/env python3
"""Ticket 20, phase 2 helper: pair each test outside the smallest set with its most similar dominator.

Usage: pairs.py [--repo REPO]   (reads cover.json beside this script, writes pairs.json)

For every test that is zero-catch or dominated, this lists the dominators in the same file and
picks the one whose body is most like the test's body (difflib ratio over tokens, comments and
string contents kept). The ratio only orders the reading; every delete verdict comes from reading
both bodies.
"""
from __future__ import annotations

import difflib
import json
import re
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent
DEFAULT_REPO = Path("/workspace/worktrees/chronicler-engine/mutants-matrix")
TOKEN = re.compile(r"[A-Za-z_][A-Za-z0-9_]*|\d+|\"(?:[^\"\\]|\\.)*\"|\S")


def body(repo: Path, file: str, line: int) -> str:
    lines = (repo / file).read_text().splitlines()
    i = line - 1
    # include the attributes and doc comments just above the fn
    start = i
    while start > 0 and lines[start - 1].strip().startswith(("#[", "//", "///")):
        start -= 1
    depth, seen, out = 0, False, []
    for ln in lines[start:]:
        out.append(ln)
        depth += ln.count("{") - ln.count("}")
        if "{" in ln:
            seen = True
        if seen and depth <= 0:
            break
    return "\n".join(out)


def main(argv: list[str]) -> int:
    repo = Path(argv[argv.index("--repo") + 1]) if "--repo" in argv else DEFAULT_REPO
    d = json.loads((HERE / "cover.json").read_text())
    recs = {r["test"]: r for r in d["records"]}
    m = json.loads((Path.home() / ".local/state/chronicler-mutants/matrix-20/full/out/matrix.json").read_text())
    caught = [x for x in m["mutants"] if x["outcome"] == "CaughtMutant"]
    sets = {t: set() for t in recs}
    for i, x in enumerate(caught):
        for t in x["failing_tests"]:
            sets[t].add(i)
    bodies = {t: body(repo, r["file"], r["line"]) for t, r in recs.items()}
    toks = {t: TOKEN.findall(b) for t, b in bodies.items()}
    order = {t: (r["time_s"] or 0.0, t) for t, r in recs.items()}
    out = {}
    for t, r in recs.items():
        if r["in_cover"]:
            continue
        s = sets[t]
        same_file = [u for u, q in recs.items() if u != t and q["file"] == r["file"]
                     and s <= sets[u] and (sets[u] != s or order[u] < order[t] or r["class"] == "zero")]
        best, ratio = None, 0.0
        for u in same_file:
            sm = difflib.SequenceMatcher(None, toks[t], toks[u], autojunk=False)
            q = sm.ratio()
            if q > ratio:
                best, ratio = u, q
        out[t] = {"best_same_file_dominator": best, "ratio": round(ratio, 3),
                  "equal_set": best is not None and sets[best] == s,
                  "lines": len(bodies[t].splitlines())}
    (HERE / "pairs.json").write_text(json.dumps(out, indent=1))
    print(f"{len(out)} tests outside the smallest set paired")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
