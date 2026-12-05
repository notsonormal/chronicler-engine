"""Count how often past pi sessions opened each agent-facing text file of this repo.

An "open" is a `read` tool call on the path, or a `bash` / `codemode` command whose text names
the path (cat, sed, rg on the file, ...). A skill "load" is a read of its SKILL.md or a user
message with a `<skill name=...>` block. Output: JSON {path: {sessions, opens, first, last}}.
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from collections import defaultdict
from pathlib import Path

REPO = Path(sys.argv[1])
OUT = Path(sys.argv[2])
SESSION_ROOT = Path.home() / ".pi/agent/sessions"

tracked = subprocess.run(
    ["git", "ls-files"], cwd=REPO, capture_output=True, text=True, check=True
).stdout.split()
TEXT = [
    p
    for p in tracked
    if p.endswith(".md")
    and not p.startswith(("work/", "old-docs/", "data/", "assets/"))
    and "/node_modules/" not in p
]
# Match a path by its repo-relative suffix, so absolute paths of any checkout count.
by_suffix = sorted(TEXT, key=len, reverse=True)
path_re = re.compile("|".join(re.escape(p) for p in by_suffix))
skill_re = re.compile(r'<skill name="([^"]+)"')

stats = defaultdict(lambda: {"sessions": set(), "opens": 0, "first": None, "last": None})
skill_loads = defaultdict(set)
n_sessions = 0
dirs = [d for d in SESSION_ROOT.iterdir() if "chronicler-engine" in d.name]
for d in dirs:
    for f in d.glob("*.jsonl"):
        n_sessions += 1
        sid = f.name
        try:
            lines = f.read_text(errors="replace").splitlines()
        except OSError:
            continue
        for line in lines:
            if '"toolCall"' not in line and "<skill name=" not in line:
                continue
            try:
                rec = json.loads(line)
            except json.JSONDecodeError:
                continue
            msg = rec.get("message") or {}
            ts = rec.get("timestamp", "")[:10]
            content = msg.get("content")
            if not isinstance(content, list):
                continue
            for item in content:
                if not isinstance(item, dict):
                    continue
                if msg.get("role") == "user" and item.get("type") == "text":
                    for name in skill_re.findall(item.get("text", "")):
                        skill_loads[name].add(sid)
                    continue
                if item.get("type") != "toolCall":
                    continue
                args = item.get("arguments") or {}
                hay = json.dumps(args)
                for m in set(path_re.findall(hay)):
                    s = stats[m]
                    s["sessions"].add(sid)
                    s["opens"] += 1
                    s["first"] = min(filter(None, [s["first"], ts])) if s["first"] else ts
                    s["last"] = max(filter(None, [s["last"], ts])) if s["last"] else ts

result = {
    "n_sessions": n_sessions,
    "files": {
        p: {
            "bytes": os.path.getsize(REPO / p),
            "sessions": len(stats[p]["sessions"]) if p in stats else 0,
            "opens": stats[p]["opens"] if p in stats else 0,
            "last": stats[p]["last"] if p in stats else None,
        }
        for p in TEXT
    },
    "skill_user_loads": {k: len(v) for k, v in skill_loads.items()},
}
OUT.write_text(json.dumps(result, indent=1))
print(f"sessions={n_sessions} files={len(TEXT)}")
