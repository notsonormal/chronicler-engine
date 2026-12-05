"""Measure how agents found source files, in sessions with and without the generated structure index.

For each session: every .rs file name the agent names in a tool call, the first time.
A name is "seen" when it already appeared in a user message or a tool result, or when it is a
*_tests.rs file whose source file was seen. An unseen name came from the system prompt (the
index) or from memory or a guess. mod.rs, lib.rs, main.rs and build.rs are left out. Also counts
file-locating commands, failed opens and the turns spent before the first source open.
"""

from __future__ import annotations

import glob
import json
import os
import re
import statistics as st
import sys
from collections import defaultdict

PATH_RE = re.compile(r"(?:[\w.-]+/)*(?:src|tests)/[\w/.-]*?[\w-]+\.rs\b")
NAME_RE = re.compile(r"[\w-]+\.rs\b")
LOCATE_RE = re.compile(
    r"(?:^|[|;&(]\s*|\$\(|&&\s*)\s*(?:find\s|fd\s|ls\b|tree\b|rg\s+(?:[^|;&]*\s)?(?:--files|-l\b|--files-with-matches)|grep\s+-\w*l\w*\s)"
)
GUESSABLE = {"mod.rs", "lib.rs", "main.rs", "build.rs"}
MISSING_RE = re.compile(r"No such file|ENOENT|does not exist|not found", re.I)


def norm(p: str) -> str:
    m = re.search(r"(?:^|/)((?:src|tests)/.*)$", p)
    return m.group(1) if m else p


def texts(content) -> str:
    if isinstance(content, str):
        return content
    out = []
    for c in content or []:
        if c.get("type") == "text":
            out.append(c.get("text", ""))
    return "\n".join(out)


def analyse(path: str) -> dict | None:
    seen_paths: set[str] = set()
    seen_names: set[str] = set()
    has_index = None
    model = None
    role = None
    turns = 0
    first_open_turn = None
    opens = []  # (file name, seen, in_index)
    opened: set[str] = set()
    index_calls = 0
    locate = 0
    calls = 0
    pending: dict[str, list[str]] = {}
    failed_reads = 0
    index_names: set[str] = set()
    cost = 0.0
    cache_read_price = []
    cache_write_price = []

    def learn(t: str):
        for p in PATH_RE.findall(t):
            seen_paths.add(norm(p))
        for n in NAME_RE.findall(t):
            seen_names.add(n)

    for line in open(path, errors="replace"):
        try:
            e = json.loads(line)
        except json.JSONDecodeError:
            continue
        if e.get("type") == "model_change" and model is None:
            model = e.get("modelId")
        if e.get("type") == "custom" and "agent-definition" in str(e.get("customType")):
            role = (e.get("data") or {}).get("definition")
        m = e.get("message") or {}
        r = m.get("role")
        if r == "system":
            secs = m.get("sections") or {}
            blob = "\n".join(v if isinstance(v, str) else json.dumps(v) for v in secs.values()) or texts(m.get("content"))
            if has_index is None:
                has_index = "AUTO-STRUCTURE START" in blob
                if has_index:
                    head, rest = blob.split("AUTO-STRUCTURE START", 1)
                    block, tail = rest.split("AUTO-STRUCTURE END", 1)
                    index_names = set(NAME_RE.findall(block))
                    learn(head + tail)
                else:
                    learn(blob)
        elif r in ("user", "toolResult"):
            t = texts(m.get("content"))
            if r == "toolResult":
                ids = pending.pop(m.get("toolCallId"), None)
                if ids and m.get("toolName") == "read" and MISSING_RE.search(t[:300]):
                    failed_reads += 1
            learn(t)
        elif e.get("type") != "message" or r not in ("assistant", None):
            learn(json.dumps(e))
        elif r == "assistant":
            turns += 1
            u = m.get("usage") or {}
            c = u.get("cost") or {}
            cost += c.get("total", 0) or 0
            if u.get("cacheRead"):
                cache_read_price.append(c.get("cacheRead", 0) / u["cacheRead"])
            if u.get("cacheWrite"):
                cache_write_price.append(c.get("cacheWrite", 0) / u["cacheWrite"])
            for call in m.get("content") or []:
                if call.get("type") != "toolCall":
                    continue
                calls += 1
                name = call.get("name", "").lower()
                a = call.get("arguments") or {}
                if name == "write":
                    continue
                if name in ("read", "edit"):
                    s = str(a.get("path") or a.get("file_path") or "")
                elif name == "bash":
                    s = a.get("command") or ""
                    s = s if isinstance(s, str) else json.dumps(s)
                    if LOCATE_RE.search(s):
                        locate += 1
                else:
                    s = json.dumps(a)
                found = [n for n in NAME_RE.findall(s) if n not in GUESSABLE]
                before = sum(1 for o in opens if not o[1] and o[2])
                pending[call.get("id")] = found
                for n in dict.fromkeys(found):
                    if n in opened:
                        continue
                    opened.add(n)
                    stem = n[: -len("_tests.rs")] + ".rs" if n.endswith("_tests.rs") else None
                    seen = n in seen_names or (stem is not None and (stem in seen_names or stem in opened))
                    opens.append((n, seen, n in index_names))
                    if first_open_turn is None:
                        first_open_turn = turns
                if sum(1 for o in opens if not o[1] and o[2]) > before:
                    index_calls += 1
    if has_index is None or turns == 0:
        return None
    return {
        "file": path,
        "index": has_index,
        "model": model,
        "role": role,
        "turns": turns,
        "calls": calls,
        "opens": len(opens),
        "unseen": sum(1 for o in opens if not o[1]),
        "unseen_in_index": sum(1 for o in opens if not o[1] and o[2]),
        "index_calls": index_calls,
        "opens_in_index": sum(1 for o in opens if o[2]),
        "opens_not_in_index": sum(1 for o in opens if not o[2]),
        "unseen_not_in_index": sum(1 for o in opens if not o[1] and not o[2]),
        "locate": locate,
        "failed_reads": failed_reads,
        "first_open_turn": first_open_turn,
        "cost": cost,
        "cr_price": st.median(cache_read_price) if cache_read_price else None,
        "cw_price": st.median(cache_write_price) if cache_write_price else None,
    }


def main() -> None:
    files = []
    for root in sys.argv[1:]:
        files += glob.glob(os.path.join(root, "**", "*.jsonl"), recursive=True)
    rows = [r for r in (analyse(f) for f in sorted(set(files))) if r]
    json.dump(rows, sys.stdout)


if __name__ == "__main__":
    main()
