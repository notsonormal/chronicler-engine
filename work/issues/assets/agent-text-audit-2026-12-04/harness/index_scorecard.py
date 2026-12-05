"""Scorecard of the structure-index test: unblind the runs and apply the pre-registered rule.

Usage: python index_scorecard.py --conditions DIR --out DIR --judging DIR

Reads <out>/key.jsonl, each run's grade.json and session, <out>/packet_key.json and the judge
answers <judging>/answers/<judge>-<task>.json. Writes <out>/scorecard.json and <out>/scorecard.md.
The rule is in PREREGISTRATION.md next to this file.
"""
from __future__ import annotations

import argparse
import glob
import json
import re
import statistics
import subprocess
import sys
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent.parent))
from index_sources import GUESSABLE, MOD_RE, NAME_RE, SEARCH_RE, kind_of_call, texts  # noqa: E402

JUDGES = ("judge-deepseek", "judge-glm", "judge-qwen")
COMPOSITE_MARGIN = 1.0
COST_RATIO = 0.8
TYPE_RE = re.compile(r"\b[A-Z][a-z0-9]+(?:[A-Z][a-z0-9]+)+\b")
BASH_WRITE = re.compile(r">>?\s*\S+\.rs|sed\s+-i|open\([^)]*['\"]w['\"]|\.write_text\(|\.write\(", re.M)
TGT = re.compile(r"(?<![\w/.-])(?:\./)?(src|tests|work|docs|scripts|data|\.agents)(?=/|\s|$|['\"])")


def index_names(conditions: Path) -> set[str]:
    names = json.loads((conditions / "names.json").read_text())
    agents = subprocess.run(["git", "show", "main:AGENTS.md"], cwd=conditions / names["H"],
                            check=True, capture_output=True, text=True).stdout
    block = agents.split("AUTO-STRUCTURE START", 1)[1].split("AUTO-STRUCTURE END", 1)[0]
    files = subprocess.run(["git", "ls-tree", "-r", "--name-only", "main"], cwd=conditions / names["H"],
                           check=True, capture_output=True, text=True).stdout.splitlines()
    real = {f.rsplit("/", 1)[-1] for f in files if f.endswith(".rs")}
    return set(NAME_RE.findall(block)) & real


def learn(seen: dict[str, str], text: str, source: str) -> None:
    names = set(NAME_RE.findall(text))
    for m in MOD_RE.finditer(text):
        segs = (m.group(1) or "").split("::")[1:] + ([m.group(2)] if m.group(2) else [])
        names.update(s + ".rs" for s in segs if s)
    for n in names:
        seen.setdefault(n, source)
    for t in TYPE_RE.findall(text):
        seen.setdefault(re.sub(r"(?<!^)(?=[A-Z])", "_", t).lower() + ".rs", source + " (type name)")


def session_measures(session_dir: Path, listed: set[str]) -> dict:
    seen: dict[str, str] = {}
    pending: dict[str, str] = {}
    opened: set[str] = set()
    opens = Counter()
    open_list: list[list[str]] = []
    searches = Counter()
    turns = calls = 0
    calls_before_edit = None
    cost = 0.0
    tokens = Counter()
    has_index = False
    for path in sorted(glob.glob(str(session_dir / "*.jsonl"))):
        for line in open(path, errors="replace"):
            e = json.loads(line)
            m = e.get("message") or {}
            role = m.get("role")
            if role == "system":
                secs = m.get("sections") or {}
                blob = "\n".join(v if isinstance(v, str) else json.dumps(v) for v in secs.values()) or texts(m.get("content"))
                if "AUTO-STRUCTURE START" in blob:
                    has_index = True
                    head, rest = blob.split("AUTO-STRUCTURE START", 1)
                    blob = head + rest.split("AUTO-STRUCTURE END", 1)[1]
                learn(seen, blob, "system prompt outside the index")
            elif role == "user":
                learn(seen, texts(m.get("content")), "task")
            elif role == "toolResult":
                learn(seen, texts(m.get("content")), pending.pop(m.get("toolCallId"), "other tool output"))
            elif role == "assistant":
                turns += 1
                u = m.get("usage") or {}
                cost += (u.get("cost") or {}).get("total", 0) or 0
                for k in ("input", "output", "cacheRead", "cacheWrite"):
                    tokens[k] += u.get(k, 0) or 0
                for call in m.get("content") or []:
                    if call.get("type") != "toolCall":
                        continue
                    calls += 1
                    name = call.get("name", "").lower()
                    a = call.get("arguments") or {}
                    arg = a.get("command") if name == "bash" else (a.get("path") or a.get("file_path") or json.dumps(a))
                    arg = arg if isinstance(arg, str) else json.dumps(arg)
                    if calls_before_edit is None and ".rs" in arg and (
                            name in ("edit", "write") or (name == "bash" and BASH_WRITE.search(arg))):
                        calls_before_edit = calls - 1
                    kind = kind_of_call(name, arg)
                    pending[call.get("id")] = {"search": "search result", "doc": "doc or record read",
                                               "code": "source code read", "build": "build or test output"
                                               }.get(kind, "other tool output")
                    if name == "bash":
                        cmd = re.sub(r"/workspace/evalruns/slot\d+/chronicler-engine/", "", arg)
                        for part in re.split(r"[;&|\n]+|\$\(", cmd):
                            mm = SEARCH_RE.search(part)
                            if mm:
                                tool = mm.group(1)
                                by_name = tool in ("find", "fd", "ls", "tree") or "--files" in part
                                target = (TGT.findall(part) or ["other"])[0]
                                searches[("by name" if by_name else "for text") + "|" + target] += 1
                    if name == "write":
                        continue
                    for n in dict.fromkeys(NAME_RE.findall(arg)):
                        if n in GUESSABLE or n in opened:
                            continue
                        opened.add(n)
                        if n not in listed:
                            continue
                        src = seen.get(n)
                        if src is None and n.endswith("_tests.rs") and n[:-9] + ".rs" in opened:
                            src = "guessed from its source file"
                        if src is None and n[:-3] + "_tests.rs" in opened:
                            src = "guessed from its test file"
                        label = src or ("only the index" if has_index else "unseen")
                        opens[label] += 1
                        open_list.append([n, label])
    by_name = sum(v for k, v in searches.items() if k.startswith("by name"))
    for_text = sum(v for k, v in searches.items() if k.startswith("for text"))
    return {"has_index": has_index, "turns": turns, "tool_calls": calls, "calls_before_first_rs_edit": calls_before_edit,
            "cost_usd": round(cost, 4), "tokens": dict(tokens), "searches_by_name": by_name,
            "searches_for_text": for_text, "searches": dict(searches), "first_opens": dict(opens),
            "first_open_list": open_list,
            "index_only_opens": opens.get("only the index", 0), "unseen_opens": opens.get("unseen", 0)}


def judge_totals(judging: Path, out: Path) -> dict[str, dict[str, float]]:
    key = json.loads((out / "packet_key.json").read_text())
    per_run: dict[str, dict[str, float]] = {}
    for judge in JUDGES:
        for f in sorted((judging / "answers").glob(f"{judge}-*.json")):
            for item in json.loads(f.read_text()):
                run = key.get(item["packet"])
                if run is not None:
                    per_run.setdefault(run, {})[judge] = float(item["total"])
    return per_run


def median(values):
    values = [v for v in values if v is not None]
    return statistics.median(values) if values else None


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--judging", required=True, type=Path)
    a = ap.parse_args()
    listed = index_names(a.conditions)
    judged = judge_totals(a.judging, a.out) if (a.out / "packet_key.json").exists() else {}
    runs = []
    for line in (a.out / "key.jsonl").read_text().splitlines():
        run = json.loads(line)
        rd = a.out / "runs" / run["run"]
        if not (rd / "meta.json").exists():
            continue
        meta = json.loads((rd / "meta.json").read_text())
        grade = json.loads((rd / "grade.json").read_text()) if (rd / "grade.json").exists() else {}
        scores = judged.get(run["run"], {})
        jm = median(list(scores.values()))
        auto = grade.get("automated_score")
        m = session_measures(rd / "session", listed)
        assert m["has_index"] == (run["cond"] == "H"), (run, m["has_index"])
        runs.append({**run, "wall_s": meta["wall_s"], "timed_out": meta["timed_out"], "commits": meta["commits"],
                     "automated": auto, "judges": scores, "judge_median": jm,
                     "composite": None if auto is None or jm is None else round(auto + jm, 3), **m})

    def med(field, cond, task):
        return median([r[field] for r in runs if r["cond"] == cond and r["task"] == task])

    fields = ("composite", "automated", "judge_median", "cost_usd", "turns", "tool_calls",
              "calls_before_first_rs_edit", "searches_by_name", "searches_for_text", "wall_s",
              "index_only_opens", "unseen_opens")
    medians = {t: {c: {f: med(f, c, t) for f in fields} for c in "HN"} for t in ("t1", "t2")}
    better = [t for t in medians if None not in (medians[t]["H"]["composite"], medians[t]["N"]["composite"])
              and medians[t]["H"]["composite"] >= medians[t]["N"]["composite"] + COMPOSITE_MARGIN]
    costs_known = all(medians[t][c]["cost_usd"] is not None for t in medians for c in "HN")
    cheaper = costs_known and all(medians[t]["H"]["cost_usd"] <= COST_RATIO * medians[t]["N"]["cost_usd"] for t in medians)
    hurt = [t for t in medians if None not in (medians[t]["H"]["composite"], medians[t]["N"]["composite"])
            and medians[t]["N"]["composite"] >= medians[t]["H"]["composite"] + COMPOSITE_MARGIN]
    dearer = costs_known and all(medians[t]["N"]["cost_usd"] <= COST_RATIO * medians[t]["H"]["cost_usd"] for t in medians)
    verdict = {"rule1_better_on": better, "rule2_cheaper_on_both": cheaper,
               "earns_its_place": bool(better) or cheaper, "hurt_on": hurt, "cost_hurt_on_both": dearer}
    report = {"runs": runs, "medians": medians, "verdict": verdict}
    (a.out / "scorecard.json").write_text(json.dumps(report, indent=2))

    lines = ["# Structure-index test: scorecard", "",
             "| Task | Cond | Rep | Automated | Judges | Composite | Cost $ | Turns | Calls | Calls before edit | By name | For text | Index-only opens | Wall s |",
             "|---|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for r in sorted(runs, key=lambda r: (r["task"], r["cond"], r["rep"])):
        js = "/".join(str(r["judges"].get(j, "-")) for j in JUDGES)
        lines.append(f"| {r['task']} | {r['cond']} | {r['rep']} | {r['automated']} | {js} | {r['composite']} | "
                     f"{r['cost_usd']} | {r['turns']} | {r['tool_calls']} | {r['calls_before_first_rs_edit']} | "
                     f"{r['searches_by_name']} | {r['searches_for_text']} | {r['index_only_opens']} | {r['wall_s']} |")
    lines += ["", "## Medians", "", "| Task | Cond | " + " | ".join(fields) + " |",
              "|---|---|" + "---|" * len(fields)]
    for t in medians:
        for c in "HN":
            lines.append(f"| {t} | {c} | " + " | ".join(str(medians[t][c][f]) for f in fields) + " |")
    lines += ["", "## Verdict", "", "```json", json.dumps(verdict, indent=2), "```"]
    (a.out / "scorecard.md").write_text("\n".join(lines) + "\n")
    print("\n".join(lines[-12:]))


if __name__ == "__main__":
    main()
