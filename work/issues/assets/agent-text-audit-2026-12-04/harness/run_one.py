"""Run one ablation replicate: a fresh clone of one condition, one headless pi run, then the diff.

Usage: python run_one.py --task t1 --cond A --rep 1 --slot 1 --conditions DIR --out DIR [--cap-min 75]

The clone carries no remote, no reflog and no name of its condition. The run id is random, and
the key from run id to condition lives only in <out>/key.jsonl, which the judge never sees.
"""
from __future__ import annotations

import argparse
import json
import os
import secrets
import shutil
import signal
import subprocess
import time
from pathlib import Path

EVALROOT = Path("/workspace/evalruns")
AGENT_DIR = EVALROOT / "_agentdir"
SHIM_BIN = EVALROOT / "_bin"
MODEL = "anthropic/claude-sonnet-5-5"
THINKING = "medium"

PROMPTS = {
    "t1": "Fix the one-off issue `work/issues/pending/05-bug-added-room-id-from-whole-seconds.md`.",
    "t2": "Fix the one-off issue `work/issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md`.",
}
COMMON = (
    " Its \"Done when\" section is the goal. Nobody can answer questions during this task, so make"
    " every decision yourself. Leave your changes uncommitted in the working tree. You have about"
    " 60 minutes. When you are done, reply with a short summary of what you changed and how you"
    " checked it."
)


def git(cwd: Path, *args: str, check: bool = True) -> str:
    return subprocess.run(["git", *args], cwd=cwd, check=check, capture_output=True, text=True).stdout


def fresh_clone(bare: Path, checkout: Path) -> str:
    if checkout.exists():
        shutil.rmtree(checkout)
    checkout.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(["git", "clone", "-q", str(bare), str(checkout)], check=True)
    git(checkout, "remote", "remove", "origin")
    shutil.rmtree(checkout / ".git" / "logs", ignore_errors=True)
    return git(checkout, "rev-parse", "HEAD").strip()


def skill_flags(checkout: Path, cond: str) -> list[str]:
    if cond not in ("A", "H", "N"):
        return []
    flags = []
    for root in (checkout / ".agents" / "skills", checkout / ".pi" / "skills"):
        if root.is_dir():
            for skill in sorted(root.iterdir()):
                if (skill / "SKILL.md").is_file():
                    flags += ["--skill", str(skill)]
    return flags


def collect_diff(checkout: Path, base: str) -> tuple[str, int]:
    git(checkout, "add", "-A")
    diff = git(checkout, "diff", "--cached", "--binary", base)
    commits = int(git(checkout, "rev-list", "--count", "HEAD").strip())
    return diff, commits


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--task", required=True, choices=sorted(PROMPTS))
    ap.add_argument("--cond", required=True, choices=["A", "B", "C", "H", "N"])
    ap.add_argument("--rep", required=True, type=int)
    ap.add_argument("--slot", required=True, type=int)
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--cap-min", type=float, default=75)
    ap.add_argument("--keep", action="store_true", help="keep the checkout after the run")
    a = ap.parse_args()

    names = json.loads((a.conditions / "names.json").read_text())
    bare = a.conditions / names[a.cond]
    run_id = secrets.token_hex(4)
    run_dir = a.out / "runs" / run_id
    run_dir.mkdir(parents=True)
    with open(a.out / "key.jsonl", "a") as key:
        key.write(json.dumps({"run": run_id, "task": a.task, "cond": a.cond, "rep": a.rep, "slot": a.slot}) + "\n")

    checkout = EVALROOT / f"slot{a.slot}" / "chronicler-engine"
    base = fresh_clone(bare, checkout)
    cmd = [
        "pi", "--agent-dir", str(AGENT_DIR), "-p", "--mode", "json", "--approve",
        "--no-extensions", "--no-skills", *skill_flags(checkout, a.cond),
        "--session-dir", str(run_dir / "session"),
        "--model", MODEL, "--thinking", THINKING,
        PROMPTS[a.task] + COMMON,
    ]
    env = {**os.environ, "PATH": f"{SHIM_BIN}:{os.environ['PATH']}"}
    for name in ("CARGO_TARGET_DIR", "CHRONICLER_BUILD_SLOT_HELD", "PI_CODING_AGENT_DIR"):
        env.pop(name, None)
    (run_dir / "cmd.json").write_text(json.dumps({"cmd": cmd[:-1], "skills": len(skill_flags(checkout, a.cond)) // 2}))
    start = time.time()
    timed_out = False
    with open(run_dir / "events.jsonl", "w") as out, open(run_dir / "stderr.txt", "w") as err:
        proc = subprocess.Popen(cmd, cwd=checkout, env=env, stdout=out, stderr=err,
                                stdin=subprocess.DEVNULL, start_new_session=True)
        try:
            code = proc.wait(timeout=a.cap_min * 60)
        except subprocess.TimeoutExpired:
            timed_out = True
            os.killpg(proc.pid, signal.SIGTERM)
            try:
                code = proc.wait(timeout=20)
            except subprocess.TimeoutExpired:
                os.killpg(proc.pid, signal.SIGKILL)
                code = proc.wait()
    wall = time.time() - start
    time.sleep(2)
    diff, commits = collect_diff(checkout, base)
    (run_dir / "diff.patch").write_text(diff)
    meta = {"run": run_id, "base": base, "wall_s": round(wall), "exit": code, "timed_out": timed_out,
            "commits": commits, "diff_bytes": len(diff), "checkout": str(checkout)}
    (run_dir / "meta.json").write_text(json.dumps(meta, indent=2))
    if not a.keep:
        shutil.rmtree(checkout, ignore_errors=True)
    print(json.dumps(meta))


if __name__ == "__main__":
    main()
