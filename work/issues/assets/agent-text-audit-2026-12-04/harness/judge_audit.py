"""Leak audit of the judge transcripts: every path a judge touched outside the judging folder.

Usage: python judge_audit.py --sessions DIR --since ISO-TIME

Reads the sub-agent session files in DIR whose name starts at or after ISO-TIME (the session
file names begin with the UTC start time). Prints, per session, the model, the number of tool
calls, and each read or command that names a path outside /workspace/evalruns/judging/, or any git,
cargo or build.py command.
"""
from __future__ import annotations

import argparse
import json
import re
from pathlib import Path

ALLOWED = "/workspace/evalruns/judging/"
# A glob (`*/x`), a shell variable (`$d/x`) or a sed expression (`s/a/b/`) is not an absolute path.
ABS_PATH = re.compile(r"(?<![\w.~*$}\\/-])(/[A-Za-z0-9_~-][^\s'\"`;|&)<>]*)")
# `--git` is the `diff --git` header line that a judge greps in a patch file.
FORBIDDEN_CMD = re.compile(r"(?<!-)\b(git|cargo|build\.py|nextest)\b")
HARMLESS = ("/dev/null", "/tmp/")


def audit(path: Path, allowed: str = ALLOWED) -> dict:
    model, calls, flags = None, 0, []
    for line in path.open():
        e = json.loads(line)
        if e.get("type") == "model_change":
            model = e.get("modelId") or model
        if e.get("type") != "message":
            continue
        msg = e["message"]
        model = msg.get("model") or model
        if msg.get("role") != "assistant":
            continue
        for c in msg.get("content", []):
            if c.get("type") != "toolCall":
                continue
            calls += 1
            args = c.get("arguments", {})
            text = " ".join(str(v) for v in args.values())
            for p in ABS_PATH.findall(text):
                if not p.startswith(allowed) and not p.startswith(HARMLESS) and p not in ("/", allowed.rstrip("/")):
                    flags.append(f"{c.get('name')}: {p}")
            if c.get("name") == "bash" and FORBIDDEN_CMD.search(str(args.get("command", ""))):
                flags.append(f"bash cmd: {str(args.get('command'))[:160]}")
    return {"session": path.name, "model": model, "tool_calls": calls, "flags": sorted(set(flags))}


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--sessions", required=True, type=Path)
    ap.add_argument("--allowed", default=ALLOWED, help="the judging folder")
    ap.add_argument("--since", required=True, help="UTC time as in the session file names, e.g. 2026-12-04T02-40")
    a = ap.parse_args()
    allowed = a.allowed.rstrip("/") + "/"
    rows = [audit(p, allowed) for p in sorted(a.sessions.glob("*.jsonl")) if p.name >= a.since]
    for r in rows:
        print(json.dumps(r))


if __name__ == "__main__":
    main()
