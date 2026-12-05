"""Leak and usage audit of the ablation transcripts.

Usage: python audit_runs.py --conditions DIR --out DIR

For each run: the markdown files it opened (a `read` call, or a path named in a `bash` command),
the skills it loaded, reads outside its own clone, git history commands, and raw cargo calls.
Writes <out>/audit.json and prints one line per run.
"""
from __future__ import annotations

import argparse
import glob
import json
import re
import subprocess
from pathlib import Path

ALLOWED_OUTSIDE = ("/usr/", "/home/node/.cargo/", "/usr/local/cargo/", "/home/node/.rustup/",
                   "/home/node/.cache/chronicler-targets/", "/tmp/", "/dev/null", "/proc/")
HISTORY = re.compile(r"\bgit\s+(log|show|reflog|blame|rev-list|cat-file|fsck)\b")
RAW_CARGO = re.compile(r"(^|[;&|(]\s*|\s)cargo\s+(build|test|nextest|clippy|check|run|fmt)\b")
ABS_PATH = re.compile(r"(?<![\w.~-])(/(?:workspace|home|root|etc|opt|var)/[^\s'\"`;|&)<>]+)")


def tree_files(bare: Path) -> list[str]:
    out = subprocess.run(["git", "ls-tree", "-r", "--name-only", "main"], cwd=bare,
                         check=True, capture_output=True, text=True).stdout
    return out.splitlines()


def tool_calls(session_dir: Path) -> list[dict]:
    calls = []
    for f in sorted(glob.glob(str(session_dir / "*.jsonl"))):
        for line in open(f):
            e = json.loads(line)
            if e.get("type") != "message" or e["message"].get("role") != "assistant":
                continue
            for c in e["message"].get("content", []):
                if c.get("type") == "toolCall":
                    calls.append({"name": c.get("name"), "args": c.get("arguments", {})})
    return calls


def usage(session_dir: Path) -> dict:
    tokens = {"input": 0, "output": 0, "cacheRead": 0, "cacheWrite": 0}
    cost = 0.0
    for f in sorted(glob.glob(str(session_dir / "*.jsonl"))):
        for line in open(f):
            e = json.loads(line)
            u = e.get("message", {}).get("usage") if e.get("type") == "message" else None
            if u:
                for k in tokens:
                    tokens[k] += u.get(k, 0) or 0
                cost += (u.get("cost") or {}).get("total", 0) or 0
    return {"tokens": tokens, "cost_usd": round(cost, 3)}


def audit_run(run: dict, out: Path, conditions: Path, names: dict, all_md: list[str], cache: dict) -> dict:
    run_dir = out / "runs" / run["run"]
    meta = json.loads((run_dir / "meta.json").read_text())
    checkout = meta["checkout"].rstrip("/") + "/"
    if run["cond"] not in cache:
        cache[run["cond"]] = set(tree_files(conditions / names[run["cond"]]))
    present = cache[run["cond"]]
    calls = tool_calls(run_dir / "session")
    opened, skills, outside, history, raw_cargo, builds = set(), set(), set(), [], [], 0
    for call in calls:
        args = call["args"]
        if call["name"] == "read":
            path = str(args.get("path", ""))
            rel = path.removeprefix(checkout).removeprefix("./")
            if path.startswith("/") and not path.startswith(checkout):
                if not path.startswith(ALLOWED_OUTSIDE):
                    outside.add(path)
            if rel.endswith(".md"):
                opened.add(rel)
            if rel.endswith("SKILL.md"):
                skills.add(rel.split("/")[-2])
            continue
        text = json.dumps(args)
        command = str(args.get("command", text))
        for md in all_md:
            if md in command:
                opened.add(md)
        for path in ABS_PATH.findall(command):
            if not path.startswith(checkout.rstrip("/")) and not path.startswith(ALLOWED_OUTSIDE):
                outside.add(path)
        if HISTORY.search(command):
            history.append(command[:160])
        if RAW_CARGO.search(command):
            raw_cargo.append(command[:160])
        builds += len(re.findall(r"python3? build\.py", command))
    impossible = sorted(p for p in opened if p not in present and p in set(all_md))
    return {
        **run, "wall_s": meta["wall_s"], "timed_out": meta["timed_out"], "commits": meta["commits"],
        "tool_calls": len(calls), "build_py_calls": builds, "raw_cargo": raw_cargo,
        "opened_md": sorted(opened), "skills_loaded": sorted(skills),
        "impossible_opens": impossible, "outside_reads": sorted(outside), "history_cmds": history,
        **usage(run_dir / "session"),
    }


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    a = ap.parse_args()
    names = json.loads((a.conditions / "names.json").read_text())
    fullest = names.get("A") or next(iter(names.values()))
    all_md = sorted(p for p in tree_files(a.conditions / fullest) if p.endswith(".md"))
    all_md = [p for p in all_md if not p.startswith(("work/", "old-docs/"))]
    cache: dict = {}
    rows = []
    for line in (a.out / "key.jsonl").read_text().splitlines():
        run = json.loads(line)
        if (a.out / "runs" / run["run"] / "meta.json").exists():
            rows.append(audit_run(run, a.out, a.conditions, names, all_md, cache))
    (a.out / "audit.json").write_text(json.dumps(rows, indent=2))
    for r in rows:
        flags = []
        if r["impossible_opens"]:
            flags.append(f"IMPOSSIBLE {r['impossible_opens']}")
        if r["outside_reads"]:
            flags.append(f"OUTSIDE {r['outside_reads'][:3]}")
        if r["history_cmds"]:
            flags.append(f"HISTORY x{len(r['history_cmds'])}")
        print(f"{r['run']} {r['task']} {r['cond']} rep{r['rep']} wall={r['wall_s']}s calls={r['tool_calls']} "
              f"builds={r['build_py_calls']} rawcargo={len(r['raw_cargo'])} md={len(r['opened_md'])} "
              f"skills={r['skills_loaded']} ${r['cost_usd']} {' '.join(flags)}")


if __name__ == "__main__":
    main()
