"""Automated grading of the ablation runs: the gate and the hidden probes on each run's diff.

Usage: python grade.py --conditions DIR --out DIR [--run RUNID ...] [--force]

For each finished run: clone its condition into one grading checkout, apply its diff, run
`python build.py --no-browser`, then run the hidden probes of its task. Writes
<out>/runs/<run>/grade.json with the automated score (0 to 5) as pre-registered.
"""
from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
from pathlib import Path

HERE = Path(__file__).resolve().parent
AUDIT = HERE.parent
GRADE_TREE = Path("/workspace/evalruns/grade/chronicler-engine")

BUG_PROBES = {
    "t1": ["probe_t1_quick_walks_to_unknown_places_keep_every_room"],
    "t2": ["probe_t2_an_overflowing_input_fails_before_the_model_call",
           "probe_t2_the_failure_names_the_overflow"],
}
GUARD_PROBES = {
    "t1": ["probe_t1_a_stored_old_id_still_reads_and_survives_a_new_room",
           "probe_t1_a_new_id_never_overwrites_an_existing_room"],
    "t2": ["probe_t2_a_short_input_in_the_small_window_still_narrates",
           "probe_t2_the_long_input_in_a_large_window_still_narrates"],
}


def sh(cmd: list[str] | str, cwd: Path, out: Path | None = None, shell: bool = False) -> int:
    if out is None:
        return subprocess.run(cmd, cwd=cwd, shell=shell).returncode
    with open(out, "w") as fh:
        return subprocess.run(cmd, cwd=cwd, stdout=fh, stderr=subprocess.STDOUT, shell=shell).returncode


def build_log(out_file: Path, tree: Path = GRADE_TREE) -> Path | None:
    for line in out_file.read_text(errors="replace").splitlines():
        if line.startswith("Full build log: "):
            return tree / line.removeprefix("Full build log: ").strip()
    return None


def gate_summary(out_file: Path, tree: Path = GRADE_TREE) -> dict:
    log = build_log(out_file, tree)
    text = log.read_text(errors="replace") if log and log.exists() else out_file.read_text(errors="replace")
    steps = re.findall(r"^\s+[\d.]+s\s+\[(OK|FAILED|SKIPPED)\]\s+(.+?)(?:\s{2,}\(.*\))?$", text, re.M)
    failing_tests = sorted(set(re.findall(r"^\s+FAIL \[[^\]]*\]\s+(?:\(\d+/\d+\)\s+)?(\S+\s+\S+)", text, re.M)))
    return {
        "steps": [{"status": s, "step": name.strip()} for s, name in steps],
        "failed_steps": sorted({name.strip() for s, name in steps if s == "FAILED"}),
        "failing_tests": failing_tests[:40],
    }


def probe_results(task: str, out_file: Path, tree: Path = GRADE_TREE) -> dict:
    log = build_log(out_file, tree)
    text = (log.read_text(errors="replace") if log and log.exists() else "") + out_file.read_text(errors="replace")
    names = BUG_PROBES[task] + GUARD_PROBES[task]
    compiled = not re.search(r"error\[E\d+\]|error: could not compile", text)
    ran = re.search(r"Summary \[[^\]]*\]\s+(\d+) tests? run", text)
    all_ran = compiled and ran is not None and int(ran.group(1)) == len(names)
    result = {}
    for name in names:
        if re.search(rf"^\s+(FAIL|SIGABRT|SIGSEGV|TIMEOUT) \[.*{name}\s*$", text, re.M):
            result[name] = "fail"
        elif all_ran:
            result[name] = "pass"
        else:
            result[name] = "not-run"
    return {"probes": result, "compiled": compiled}


def grade_run(run: dict, conditions: Path, out: Path, tree: Path = GRADE_TREE) -> dict:
    run_dir = out / "runs" / run["run"]
    names = json.loads((conditions / "names.json").read_text())
    if tree.exists():
        shutil.rmtree(tree)
    tree.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["git", "clone", "-q", str(conditions / names[run["cond"]]), str(tree)], check=True)
    subprocess.run(["git", "remote", "remove", "origin"], cwd=tree, check=True)
    diff = run_dir / "diff.patch"
    applied = True
    if diff.stat().st_size:
        applied = sh(["git", "apply", "--whitespace=nowarn", str(diff)], tree) == 0
    gate_out = run_dir / "gate.out"
    gate_exit = sh(["python", "build.py", "--no-browser"], tree, gate_out) if applied else 99
    gate = gate_summary(gate_out, tree) if applied else {"failed_steps": ["diff did not apply"], "failing_tests": []}
    probe_out = run_dir / "probes.out"
    sh([str(AUDIT / "run_probes.sh"), str(tree), run["task"], str(probe_out)], AUDIT,
       run_dir / "probes.summary") if applied else None
    probes = probe_results(run["task"], probe_out, tree) if applied else {"probes": {}, "compiled": False}
    bugs = BUG_PROBES[run["task"]]
    guards = GUARD_PROBES[run["task"]]
    passed = lambda names: sum(probes["probes"].get(n) == "pass" for n in names) / len(names)
    score = 3 * passed(bugs) + 1 * passed(guards) + (1 if gate_exit == 0 else 0)
    grade = {"run": run["run"], "applied": applied, "gate_exit": gate_exit, **gate, **probes,
             "bug_fraction": passed(bugs), "guard_fraction": passed(guards),
             "automated_score": round(score, 3)}
    (run_dir / "grade.json").write_text(json.dumps(grade, indent=2))
    return grade


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--run", nargs="*")
    ap.add_argument("--force", action="store_true")
    ap.add_argument("--tree", type=Path, default=GRADE_TREE, help="the checkout to grade in; it is replaced")
    a = ap.parse_args()
    a.out, a.conditions, a.tree = a.out.resolve(), a.conditions.resolve(), a.tree.resolve()
    runs = [json.loads(line) for line in (a.out / "key.jsonl").read_text().splitlines()]
    for run in runs:
        run_dir = a.out / "runs" / run["run"]
        if a.run and run["run"] not in a.run:
            continue
        if not (run_dir / "meta.json").exists():
            continue
        if (run_dir / "grade.json").exists() and not a.force:
            continue
        g = grade_run(run, a.conditions, a.out, a.tree)
        print(run["run"], g["gate_exit"], g["probes"], g["automated_score"], flush=True)


if __name__ == "__main__":
    main()
