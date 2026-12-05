"""Count the bash search commands of sessions with the structure index, by kind and target folder.

A search by name (find, fd, ls, tree, rg --files) looks for a file. A search for text (rg, grep,
git grep) looks inside files. The target is the first repo folder the search names, the named
files when it names files only, or the whole repo when it names neither.
"""

import glob
import json
import re
from collections import Counter

from index_sources import SEARCH_RE

TGT = re.compile(r"(?<![\w/.-])(?:\./)?(src|tests|work|\.scratch|docs|scripts|old-docs|data|\.agents)(?=/|\s|$|['\"])")
FILE = re.compile(r"(?<![\w/])[\w.-]+\.(?:md|rs|py|toml|json|txt|log|out|html|js|css)\b")


def main() -> None:
    c = Counter()
    n = 0
    for f in glob.glob("/home/node/.pi/agent/sessions/**/*.jsonl", recursive=True):
        has_index = None
        for line in open(f, errors="replace"):
            if has_index is None and '"role":"system"' in line:
                has_index = "AUTO-STRUCTURE START" in line
                if not has_index:
                    break
                n += 1
            if not has_index or '"toolCall"' not in line:
                continue
            m = json.loads(line).get("message") or {}
            for call in m.get("content") or []:
                if call.get("type") != "toolCall" or call.get("name") != "bash":
                    continue
                cmd = (call.get("arguments") or {}).get("command")
                if not isinstance(cmd, str):
                    continue
                cmd = re.sub(r"/workspace/[\w/.-]*?chronicler-engine[\w.-]*/", "", cmd)
                for part in re.split(r"[;&|\n]+|\$\(", cmd):
                    mm = SEARCH_RE.search(part)
                    if not mm:
                        continue
                    tool = mm.group(1)
                    kind = "by name" if tool in ("find", "fd", "ls", "tree") or "--files" in part else "for text"
                    t = TGT.findall(part)
                    if t:
                        tgt = t[0]
                    elif FILE.search(part.split(tool, 1)[-1]):
                        tgt = "named files"
                    else:
                        tgt = "whole repo"
                    c[f"{kind}|{tgt}"] += 1
    print(json.dumps({"sessions": n, "c": c}))


if __name__ == "__main__":
    main()
