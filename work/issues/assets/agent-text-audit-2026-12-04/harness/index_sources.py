"""Where agents got the names of the source files they opened, and which folders they searched.

For each session with the generated structure index in its system prompt: every .rs file name
the agent names in a tool call, the first time, labelled by the first place the name appeared:
the task and injected context, a search result, a doc or record read, source code read, build
output, other tool output, the system prompt outside the index, only the index, or nowhere.
A name counts as appearing when the file name itself appears, or, with --modules, also when a
Rust module path (crate::a::b, mod b;) names it. Also counts search commands by target folder.
"""

from __future__ import annotations

import glob
import json
import os
import re
import sys
from collections import Counter

NAME_RE = re.compile(r"[\w-]+\.rs\b")
MOD_RE = re.compile(r"(?:crate|super|self)((?:::\w+)+)|\bmod\s+(\w+)\s*[;{]")
GUESSABLE = {"mod.rs", "lib.rs", "main.rs", "build.rs"}
SEARCH_RE = re.compile(r"(?:^|[|;&(\n]\s*|\$\(|&&\s*)\s*(rg|grep|find|fd|ls|tree|git\s+grep)\b")
BUILD_RE = re.compile(r"build\.py|cargo\s")
TARGET_RE = re.compile(r"(?<![\w/])(?:\./)?(src|tests|work|\.scratch|docs|scripts|old-docs|data|\.agents)(?=/|\s|$|['\"])")


def texts(content) -> str:
    if isinstance(content, str):
        return content
    return "\n".join(c.get("text", "") for c in content or [] if c.get("type") == "text")


def kind_of_call(name: str, arg: str) -> str:
    if name == "read":
        return "code" if arg.endswith(".rs") else "doc"
    if name in ("grep", "find", "ls"):
        return "search"
    if name != "bash":
        return "other"
    if BUILD_RE.search(arg):
        return "build"
    if SEARCH_RE.search(arg):
        return "search"
    if re.search(r"\b(cat|sed|head|tail|less)\b[^|;&]*\.rs\b", arg):
        return "code"
    if re.search(r"\b(cat|sed|head|tail|less)\b", arg):
        return "doc"
    return "other"


def search_targets(name: str, arg: str, a: dict) -> list[str]:
    if name in ("grep", "find", "ls"):
        p = str(a.get("path") or ".")
        m = TARGET_RE.search(p.replace("/workspace/chronicler-engine/", ""))
        return [m.group(1) if m else "whole repo"]
    out = []
    for part in re.split(r"[;&|\n]+", arg):
        if not SEARCH_RE.search(part):
            continue
        part = re.sub(r"/workspace/[\w/.-]*?chronicler-engine[\w.-]*/", "", part)
        t = TARGET_RE.findall(part)
        out += t if t else ["whole repo"]
    return out


def analyse(path: str, modules: bool):
    first_src: dict[str, str] = {}
    has_index = None
    index_names: set[str] = set()
    pending: dict[str, str] = {}
    opens = Counter()
    searches = Counter()
    opened: set[str] = set()

    def learn(t: str, src: str):
        names = set(NAME_RE.findall(t))
        if modules:
            for m in MOD_RE.finditer(t):
                segs = (m.group(1) or "").split("::")[1:] + ([m.group(2)] if m.group(2) else [])
                names.update(s + ".rs" for s in segs if s)
        for n in names:
            first_src.setdefault(n, src)

    for line in open(path, errors="replace"):
        try:
            e = json.loads(line)
        except json.JSONDecodeError:
            continue
        m = e.get("message") or {}
        r = m.get("role")
        if r == "system":
            secs = m.get("sections") or {}
            blob = "\n".join(v if isinstance(v, str) else json.dumps(v) for v in secs.values()) or texts(m.get("content"))
            if has_index is None:
                has_index = "AUTO-STRUCTURE START" in blob
                if not has_index:
                    return None
                head, rest = blob.split("AUTO-STRUCTURE START", 1)
                block, tail = rest.split("AUTO-STRUCTURE END", 1)
                index_names = set(NAME_RE.findall(block))
                learn(head + tail, "system prompt outside the index")
        elif r == "user":
            learn(texts(m.get("content")), "task and injected context")
        elif r == "toolResult":
            learn(texts(m.get("content")), pending.pop(m.get("toolCallId"), "other tool output"))
        elif e.get("type") != "message" or r not in ("assistant", None):
            learn(json.dumps(e), "task and injected context")
        elif r == "assistant":
            for call in m.get("content") or []:
                if call.get("type") != "toolCall":
                    continue
                name = call.get("name", "").lower()
                a = call.get("arguments") or {}
                arg = a.get("command") if name == "bash" else (a.get("path") or a.get("file_path") or json.dumps(a))
                arg = arg if isinstance(arg, str) else json.dumps(arg)
                k = kind_of_call(name, arg)
                pending[call.get("id")] = {
                    "search": "search result",
                    "doc": "doc or record read",
                    "code": "source code read",
                    "build": "build or test output",
                }.get(k, "other tool output")
                if k == "search":
                    for t in search_targets(name, arg, a):
                        searches[t] += 1
                if name == "write":
                    continue
                for n in dict.fromkeys(NAME_RE.findall(arg)):
                    if n in GUESSABLE or n in opened:
                        continue
                    opened.add(n)
                    if n not in index_names:
                        continue
                    src = first_src.get(n)
                    if src is None and n.endswith("_tests.rs"):
                        src = "guessed from its source file" if n[:-9] + ".rs" in opened else None
                    opens[src or "only the index (or a guess)"] += 1
    if not has_index:
        return None
    return opens, searches


def main() -> None:
    modules = "--modules" in sys.argv
    roots = [a for a in sys.argv[1:] if not a.startswith("--")]
    files = sorted({f for root in roots for f in glob.glob(os.path.join(root, "**", "*.jsonl"), recursive=True)})
    opens, searches, n = Counter(), Counter(), 0
    for f in files:
        res = analyse(f, modules)
        if res:
            n += 1
            opens.update(res[0])
            searches.update(res[1])
    print(json.dumps({"sessions": n, "opens": opens, "searches": searches}))


if __name__ == "__main__":
    main()
