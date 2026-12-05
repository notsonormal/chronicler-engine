#!/usr/bin/env python3
"""Ticket 20, phase 2: the smallest test set that catches every caught mutant of the kill matrix.

Usage: cover.py [MATRIX_JSON] [--junit JUNIT_XML] [--repo REPO] [--out OUTDIR]

Inputs (read-only):
- MATRIX_JSON: ``matrix.json`` of the phase-1 run (default: the ticket-20 full run).
- JUNIT_XML: a nextest JUnit report of one full run of the same 1,825 tests, for per-test times.
- REPO: a checkout at the matrix commit, to find each test's source file, line and tags.

Outputs, in OUTDIR (default: the folder of this script):
- ``cover.json``: every test with its caught count, its class (zero, dominated, forced, cover,
  outside), one dominator, its file, its tags and its time; the cover; the proof of optimality.
- ``summary.txt``: the headline numbers, and counts per test binary, per test file and per mutated
  source file.

Method:
1. Each test's caught set is the set of CaughtMutant entries that list it in ``failing_tests``.
2. Zero-catch tests have an empty set. A test is dominated when its set is a subset of another
   test's set; for equal sets one representative stays (the lowest tier, then the fastest, then
   the name) and the others are dominated by it.
3. The minimum set cover: forced tests (the only catcher of some mutant) are in every cover.
   Then the kernel is reduced to a fixpoint (dominated columns, forced columns, dominated rows:
   a mutant whose catchers are a superset of another uncovered mutant's catchers is dropped) and
   solved exactly by branch-and-bound. The lower bound is a packing of mutants whose catcher sets
   are pairwise disjoint; each needs its own test.
4. A second cover keeps every SCENARIO-tagged test fixed (spec-coverage needs a tag on each declared
   scenario) and finds the fewest other tests that catch what the tagged tests leave.
"""
from __future__ import annotations

import json
import re
import sys
import time
import xml.etree.ElementTree as ET
from collections import Counter, defaultdict
from pathlib import Path

HERE = Path(__file__).resolve().parent
DEFAULT_MATRIX = Path.home() / ".local/state/chronicler-mutants/matrix-20/full/out/matrix.json"
DEFAULT_JUNIT = Path("/workspace/worktrees/chronicler-engine/mutants-matrix/logs/nextest/default/junit.xml")
DEFAULT_REPO = Path("/workspace/worktrees/chronicler-engine/mutants-matrix")

BINARY_ROOT = {
    "chronicler_engine": "src",
    "chronicler_engine::http": "tests/http",
    "chronicler_engine::storage": "tests/storage",
    "chronicler_engine::bootstrap": "tests/bootstrap",
}
TIER_RANK = {"chronicler_engine": 0, "chronicler_engine::storage": 1,
             "chronicler_engine::bootstrap": 2, "chronicler_engine::http": 3}
SCENARIO_RE = re.compile(r"^\s*//\s*\[([^\]]+)\]\s*SCENARIO:\s*(\d+\.\d+)\s*$")


# ---------------------------------------------------------------- source lookup

def locate(repo: Path, test_id: str) -> dict:
    """Find the file and line of a test, its SCENARIO tags, and whether it is a property test."""
    binary, path = test_id.split(" ", 1)
    parts = path.split("::")
    name = parts[-1]
    root = repo / BINARY_ROOT[binary]
    mods = parts[:-1]
    candidates = []
    for k in range(len(mods), -1, -1):
        base = root.joinpath(*mods[:k]) if k else root
        if k:
            candidates += [base.with_suffix(".rs"), base / "mod.rs"]
        else:
            candidates += [root / "mod.rs", root / "lib.rs", root / "main.rs"]
    fn_re = re.compile(rf"^\s*(?:pub\s+)?(?:async\s+)?fn\s+{re.escape(name)}\s*[(<]")
    for f in candidates:
        if not f.is_file():
            continue
        lines = f.read_text().splitlines()
        for i, line in enumerate(lines):
            if fn_re.match(line):
                tags = []
                proptest = False
                for j in range(i - 1, max(-1, i - 12), -1):
                    m = SCENARIO_RE.match(lines[j])
                    if m:
                        tags.append(f"{m[1]} {m[2]}")
                    elif lines[j].strip().startswith(("fn ", "}")):
                        break
                # a property test sits inside a `proptest! {` block that is still open at line i
                depth_open = None
                for j in range(i, -1, -1):
                    if "proptest!" in lines[j]:
                        depth_open = j
                        break
                if depth_open is not None:
                    depth = 0
                    for line2 in lines[depth_open:i]:
                        depth += line2.count("{") - line2.count("}")
                    proptest = depth > 0
                return {"file": str(f.relative_to(repo)), "line": i + 1,
                        "tags": sorted(tags), "proptest": proptest}
    return {"file": None, "line": None, "tags": [], "proptest": False}


def junit_times(path: Path) -> dict[str, float]:
    times = {}
    if not path.is_file():
        return times
    for suite in ET.parse(path).getroot():
        for case in suite.iter("testcase"):
            times[f"{suite.get('name')} {case.get('name')}"] = float(case.get("time", 0))
    return times


# ---------------------------------------------------------------- set cover

def popcount(x: int) -> int:
    return x.bit_count()


def solve_exact(cols: dict[str, int], universe: int, order_key) -> tuple[list[str], dict]:
    """Minimum number of columns whose union covers ``universe``. Returns (cover, proof stats)."""
    stats = {"nodes": 0, "forced": [], "kernel_tests": 0, "kernel_mutants": 0,
             "root_lower_bound": 0}
    chosen: list[str] = []
    cols = {t: s & universe for t, s in cols.items() if s & universe}
    rows = universe

    def catchers(r_bit, cset):
        return [t for t, s in cset.items() if s & r_bit]

    # reduce to a fixpoint
    while True:
        changed = False
        # forced columns
        for b in bits(rows):
            cs = catchers(b, cols)
            if len(cs) == 1:
                t = cs[0]
                chosen.append(t)
                stats["forced"].append(t)
                rows &= ~cols[t]
                changed = True
                break
        if changed:
            cols = {t: s & rows for t, s in cols.items() if t not in chosen and s & rows}
            continue
        # dominated columns
        items = sorted(cols.items(), key=lambda kv: (-popcount(kv[1]), order_key(kv[0])))
        keep = {}
        for t, s in items:
            if any(s & ~k == 0 for k in keep.values()):
                changed = True
                continue
            keep[t] = s
        cols = keep
        # dominated rows: if catchers(a) ⊆ catchers(b), covering a covers b; drop b
        rowcat = {b: frozenset(catchers(b, cols)) for b in bits(rows)}
        by_size = sorted(rowcat.items(), key=lambda kv: len(kv[1]))
        kept_rows = []
        for b, cs in by_size:
            if any(k <= cs for _, k in kept_rows):
                rows &= ~b
                changed = True
                continue
            kept_rows.append((b, cs))
        cols = {t: s & rows for t, s in cols.items() if s & rows}
        if not changed:
            break
    stats["kernel_tests"] = len(cols)
    stats["kernel_mutants"] = popcount(rows)

    row_list = list(bits(rows))
    rowcat = {b: [t for t, s in cols.items() if s & b] for b in row_list}

    def lower_bound(uncov: int) -> int:
        """Greedy packing of uncovered mutants with pairwise disjoint catcher sets."""
        used: set[str] = set()
        n = 0
        for b in sorted((b for b in row_list if b & uncov), key=lambda b: len(rowcat[b])):
            cs = rowcat[b]
            if not used.intersection(cs):
                used.update(cs)
                n += 1
        return n

    # greedy upper bound
    def greedy(uncov: int) -> list[str]:
        sol = []
        while uncov:
            t = max(cols, key=lambda t: (popcount(cols[t] & uncov), -order_key(t)[0]))
            sol.append(t)
            uncov &= ~cols[t]
        return sol

    best = greedy(rows)
    stats["greedy_kernel"] = len(best)
    stats["root_lower_bound"] = lower_bound(rows)
    deadline = time.time() + 600

    def bb(uncov: int, sol: list[str]):
        nonlocal best
        stats["nodes"] += 1
        if not uncov:
            if len(sol) < len(best):
                best = list(sol)
            return
        if time.time() > deadline:
            raise TimeoutError
        if len(sol) + lower_bound(uncov) >= len(best):
            return
        # branch on the uncovered mutant with the fewest catchers
        b = min((b for b in row_list if b & uncov), key=lambda b: len(rowcat[b]))
        for t in sorted(rowcat[b], key=lambda t: -popcount(cols[t] & uncov)):
            sol.append(t)
            bb(uncov & ~cols[t], sol)
            sol.pop()

    try:
        bb(rows, [])
        stats["exact"] = True
    except TimeoutError:
        stats["exact"] = False
    stats["kernel_optimum"] = len(best)
    return chosen + best, stats


def bits(x: int):
    while x:
        low = x & -x
        yield low
        x ^= low


# ---------------------------------------------------------------- main

def main(argv: list[str]) -> int:
    args = [a for a in argv if not a.startswith("--")]
    def opt(flag, default):
        return Path(argv[argv.index(flag) + 1]) if flag in argv else default
    matrix_path = Path(args[0]) if args and args[0] not in [opt("--junit", None), opt("--repo", None), opt("--out", None)] else DEFAULT_MATRIX
    junit = opt("--junit", DEFAULT_JUNIT)
    repo = opt("--repo", DEFAULT_REPO)
    out = opt("--out", HERE)

    m = json.loads(matrix_path.read_text())
    tests = m["tests"]
    caught = [x for x in m["mutants"] if x["outcome"] == "CaughtMutant"]
    sets = {t: 0 for t in tests}
    for i, x in enumerate(caught):
        for t in x["failing_tests"]:
            sets[t] |= 1 << i
    universe = (1 << len(caught)) - 1
    times = junit_times(junit)
    info = {t: locate(repo, t) for t in tests}
    binary = {t: t.split(" ", 1)[0] for t in tests}

    def order_key(t):
        return (TIER_RANK[binary[t]], times.get(t, 0.0), t)

    # zero-catch and dominance
    zero = [t for t in tests if sets[t] == 0]
    nonzero = sorted((t for t in tests if sets[t]), key=lambda t: (-popcount(sets[t]), order_key(t)))
    dominator = {}
    maximal = []  # tests not dominated, in descending size order
    for t in nonzero:
        s = sets[t]
        dom = next((u for u in maximal if s & ~sets[u] == 0), None)
        if dom is not None:
            dominator[t] = dom
        else:
            maximal.append(t)

    # the closest dominator: same file first, then same binary, then the smallest superset
    by_file = defaultdict(list)
    for t in tests:
        by_file[info[t]["file"]].append(t)
    closest = {}
    for t in dominator:
        s = sets[t]
        # a strict superset, or an equal set that comes first in the tie order (no cycles, so
        # deleting every dominated test still keeps each mutant caught)
        doms = [u for u in nonzero if u != t and s & ~sets[u] == 0
                and (sets[u] != s or order_key(u) < order_key(t))]
        closest[t] = min(doms, key=lambda u: (info[u]["file"] != info[t]["file"],
                                              binary[u] != binary[t], TIER_RANK[binary[u]],
                                              popcount(sets[u]), order_key(u)))
    # is a test's set caught by the other tests of its own file, or of its own binary?
    def caught_by_others(t, pool):
        return sets[t] & ~_union(sets, [u for u in pool if u != t]) == 0
    file_redundant = {t for t in tests if sets[t] and caught_by_others(t, by_file[info[t]["file"]])}
    by_binary = defaultdict(list)
    for t in tests:
        by_binary[binary[t]].append(t)
    binary_redundant = set()
    for b, pool in by_binary.items():
        cnt = Counter()
        for t in pool:
            for x in bits(sets[t]):
                cnt[x] += 1
        binary_redundant |= {t for t in pool if sets[t] and all(cnt[x] > 1 for x in bits(sets[t]))}

    # sole catchers
    sole = Counter()
    for x in caught:
        if len(x["failing_tests"]) == 1:
            sole[x["failing_tests"][0]] += 1

    cover, stats = solve_exact({t: sets[t] for t in maximal}, universe, order_key)
    assert sum(1 for _ in bits(universe & ~_union(sets, cover))) == 0

    # second cover: every SCENARIO-tagged test is fixed
    tagged = [t for t in tests if info[t]["tags"]]
    left = universe & ~_union(sets, tagged)
    cover2, stats2 = solve_exact({t: sets[t] for t in tests if t not in tagged}, left, order_key)
    assert left & ~_union(sets, cover2) == 0

    cover_set, cover2_set = set(cover), set(cover2)
    forced = set(stats["forced"])
    records = []
    for t in tests:
        cls = ("zero" if sets[t] == 0 else "dominated" if t in dominator
               else "forced" if t in forced else "cover" if t in cover_set else "outside")
        records.append({
            "test": t, "binary": binary[t], "caught": popcount(sets[t]), "sole": sole[t],
            "class": cls, "in_cover": t in cover_set, "in_cover_with_tags": t in cover2_set or t in tagged,
            "dominator": dominator.get(t), "closest_dominator": closest.get(t),
            "closest_dominator_same_file": t in closest and info[closest[t]]["file"] == info[t]["file"],
            "caught_by_rest_of_file": t in file_redundant, "caught_by_rest_of_binary": t in binary_redundant,
            "time_s": times.get(t), **info[t],
        })
    (out / "cover.json").write_text(json.dumps({
        "commit": m["commit"], "caught_mutants": len(caught), "tests": len(tests),
        "cover": sorted(cover), "proof": stats,
        "tagged_fixed": len(tagged), "cover_with_tags_extra": sorted(cover2), "proof_with_tags": stats2,
        "records": records,
    }, indent=1))

    # summary
    lines = []
    total_time = sum(times.values())
    out_tests = [t for t in tests if t not in cover_set]
    lines.append(f"commit {m['commit'][:8]}: {len(tests)} tests, {len(caught)} caught mutants")
    lines.append(f"zero-catch tests: {len(zero)}")
    lines.append(f"dominated tests (subset of one other test): {len(dominator)}")
    lines.append(f"undominated tests with a catch: {len(maximal)}")
    lines.append(f"forced tests (only catcher of some mutant): {len(forced)}")
    lines.append(f"kernel after reduction: {stats['kernel_tests']} tests x {stats['kernel_mutants']} mutants;"
                 f" root lower bound {stats['root_lower_bound']}, greedy {stats['greedy_kernel']},"
                 f" optimum {stats['kernel_optimum']}, nodes {stats['nodes']}, exact {stats['exact']}")
    lines.append(f"SMALLEST SET: {len(cover)} tests (exact={stats['exact']}); outside: {len(out_tests)}")
    lines.append(f"with all {len(tagged)} SCENARIO-tagged tests fixed: {len(cover2)} more tests"
                 f" (exact={stats2['exact']}); kernel {stats2['kernel_tests']}x{stats2['kernel_mutants']}")
    if times:
        lines.append(f"summed test time {total_time:.1f}s; outside the smallest set {sum(times.get(t, 0) for t in out_tests):.1f}s;"
                     f" zero-catch {sum(times.get(t, 0) for t in zero):.1f}s; dominated {sum(times.get(t, 0) for t in dominator):.1f}s")
    lines.append("")
    lines.append("per binary: tests / zero / dominated / in smallest set / outside")
    for b in sorted(BINARY_ROOT):
        bt = [r for r in records if r["binary"] == b]
        lines.append(f"  {b:32} {len(bt):5} {sum(r['class']=='zero' for r in bt):5} "
                     f"{sum(r['class']=='dominated' for r in bt):5} {sum(r['in_cover'] for r in bt):5} "
                     f"{sum(not r['in_cover'] for r in bt):5}")
    lines.append("")
    lines.append("per test file: tests / zero / dominated / in smallest set / outside")
    per_file = defaultdict(list)
    for r in records:
        per_file[r["file"]].append(r)
    for f in sorted(per_file, key=lambda f: str(f)):
        bt = per_file[f]
        lines.append(f"  {str(f):70} {len(bt):4} {sum(r['class']=='zero' for r in bt):4} "
                     f"{sum(r['class']=='dominated' for r in bt):4} {sum(r['in_cover'] for r in bt):4} "
                     f"{sum(not r['in_cover'] for r in bt):4}")
    lines.append("")
    lines.append("per mutated source file: caught mutants / caught by one test only / distinct catching tests"
                 " / tests of the smallest set among them / median catchers per mutant")
    per_src = defaultdict(list)
    for x in caught:
        per_src[x["file"]].append(x["failing_tests"])
    for f in sorted(per_src):
        lists = per_src[f]
        catchers = set().union(*map(set, lists))
        sizes = sorted(len(fl) for fl in lists)
        lines.append(f"  {f:70} {len(lists):4} {sum(s == 1 for s in sizes):4} {len(catchers):4} "
                     f"{len(catchers & cover_set):4} {sizes[len(sizes) // 2]:5}")
    (out / "summary.txt").write_text("\n".join(lines) + "\n")
    print("\n".join(lines[:12]))
    return 0


def _union(sets, ts):
    u = 0
    for t in ts:
        u |= sets[t]
    return u


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
