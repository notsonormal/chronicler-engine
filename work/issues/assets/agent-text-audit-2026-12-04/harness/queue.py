"""Run every replicate of the ablation through a pool of slots, in the pre-registered order.

Usage: python queue.py --conditions DIR --out DIR [--slots 3] [--reps 3] [--seed 20261204] [--conds ABC]

The order interleaves the conditions: each block of jobs holds one task and one repetition
under every condition in a seeded random order, so the load of the shared build slot falls evenly.
A job that already has a finished run in <out>/key.jsonl plus meta.json is skipped, so a
restarted queue resumes.
"""
from __future__ import annotations

import argparse
import json
import random
import subprocess
import sys
import threading
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent


def jobs(reps: int, seed: int, conditions: list[str]) -> list[tuple[str, str, int]]:
    rng = random.Random(seed)
    order = []
    for rep in range(1, reps + 1):
        for task in ("t1", "t2"):
            conds = list(conditions)
            rng.shuffle(conds)
            order += [(task, cond, rep) for cond in conds]
    return order


def finished(out: Path) -> set[tuple[str, str, int]]:
    done = set()
    key = out / "key.jsonl"
    if key.exists():
        for line in key.read_text().splitlines():
            r = json.loads(line)
            if (out / "runs" / r["run"] / "meta.json").exists():
                done.add((r["task"], r["cond"], r["rep"]))
    return done


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--slots", type=int, default=3)
    ap.add_argument("--reps", type=int, default=3)
    ap.add_argument("--seed", type=int, default=20261204)
    ap.add_argument("--cap-min", type=float, default=75)
    ap.add_argument("--conds", default="ABC", help="the condition letters to run, e.g. HN")
    a = ap.parse_args()
    conds = list(a.conds)
    a.out.mkdir(parents=True, exist_ok=True)
    pending = [j for j in jobs(a.reps, a.seed, conds) if j not in finished(a.out)]
    (a.out / "order.json").write_text(json.dumps(jobs(a.reps, a.seed, conds)))
    lock = threading.Lock()
    log = open(a.out / "queue.log", "a", buffering=1)

    def worker(slot: int) -> None:
        while True:
            with lock:
                if not pending:
                    return
                task, cond, rep = pending.pop(0)
            log.write(f"{time.strftime('%H:%M:%S')} slot{slot} start {task} rep{rep}\n")
            result = subprocess.run(
                [sys.executable, str(HERE / "run_one.py"), "--task", task, "--cond", cond,
                 "--rep", str(rep), "--slot", str(slot), "--conditions", str(a.conditions),
                 "--out", str(a.out), "--cap-min", str(a.cap_min)],
                capture_output=True, text=True,
            )
            tail = (result.stdout or result.stderr).strip().splitlines()[-1:] or [""]
            log.write(f"{time.strftime('%H:%M:%S')} slot{slot} end {task} rep{rep} exit={result.returncode} {tail[0][:200]}\n")

    threads = [threading.Thread(target=worker, args=(s,)) for s in range(1, a.slots + 1)]
    for t in threads:
        t.start()
        time.sleep(30)
    for t in threads:
        t.join()
    log.write(f"{time.strftime('%H:%M:%S')} queue done\n")


if __name__ == "__main__":
    main()
