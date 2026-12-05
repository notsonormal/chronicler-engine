"""Unblind the graded runs and apply the pre-registered prune rule.

Usage: python scorecard.py --conditions DIR --out DIR --judging DIR --usage FILE --source DIR

Reads <out>/key.jsonl, <out>/runs/*/grade.json, <out>/audit.json, <out>/packet_key.json and the
judge answers <judging>/answers/<judge>-<task>.json. Writes <out>/scorecard.json and
<out>/scorecard.md. The rule and the score are the ones of PREREGISTRATION.md.
"""
from __future__ import annotations

import argparse
import fnmatch
import json
import statistics
import subprocess
from pathlib import Path

MARGIN = 2.0
JUDGES = ("judge-deepseek", "judge-glm", "judge-qwen")

# PREREGISTRATION.md, "Prune rule": files that the never-opened rule does not delete.
EXEMPT = [
    "README.md",
    ".pi/agents/*",
    "docs/diataxis/reference/coding_standards/guardrails.md",
    ".agents/skills/grilling/SKILL.md",
    "docs/diataxis/reference/diagrams/*",
]

PROCESS = [
    ".agents/*", ".pi/skills/*", ".pi/APPEND_SYSTEM.md", "CODING_STANDARDS.md", "ENVIRONMENT.md",
    "tests/AGENTS.md", "tests/STRATEGY.md", "docs/AGENTS.md", "docs/agents/*",
    "docs/diataxis/reference/coding_standards/integration_test_standards.md",
]
DOMAIN = ["CONTEXT.md", "VISION.md", "PRODUCT.md", "docs/external_applications/*"]


def matches(path: str, patterns: list[str]) -> bool:
    return any(fnmatch.fnmatch(path, p) for p in patterns)


def user_only(skill_md: Path) -> bool:
    head = skill_md.read_text(errors="replace").split("---", 2)
    return len(head) > 2 and "disable-model-invocation: true" in head[1]


def judge_scores(judging: Path, packet_key: dict) -> tuple[dict, list[str]]:
    per_run: dict[str, dict[str, float]] = {}
    problems = []
    for judge in JUDGES:
        for task in ("t1", "t2"):
            f = judging / "answers" / f"{judge}-{task}.json"
            if not f.exists():
                problems.append(f"missing {f.name}")
                continue
            for row in json.loads(f.read_text()):
                run = packet_key.get(row["packet"])
                if run is None:
                    problems.append(f"{f.name}: unknown packet {row['packet']}")
                    continue
                total = sum(row["items"])
                if abs(total - row.get("total", total)) > 1e-6:
                    problems.append(f"{f.name}: {row['packet']} total {row['total']} != sum {total}")
                per_run.setdefault(run, {})[judge] = total
    return per_run, problems


def median(values: list[float]) -> float | None:
    return statistics.median(values) if values else None


def main() -> None:
    ap = argparse.ArgumentParser()
    ap.add_argument("--conditions", required=True, type=Path)
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--judging", required=True, type=Path)
    ap.add_argument("--usage", required=True, type=Path)
    ap.add_argument("--source", required=True, type=Path, help="the tree the conditions were built from")
    a = ap.parse_args()

    key = [json.loads(line) for line in (a.out / "key.jsonl").read_text().splitlines()]
    audit = {r["run"]: r for r in json.loads((a.out / "audit.json").read_text())}
    packet_key = json.loads((a.out / "packet_key.json").read_text())
    judged, problems = judge_scores(a.judging, packet_key)

    runs = []
    for run in key:
        grade_file = a.out / "runs" / run["run"] / "grade.json"
        if not grade_file.exists():
            continue
        grade = json.loads(grade_file.read_text())
        scores = judged.get(run["run"], {})
        judge = median(list(scores.values()))
        leak = audit.get(run["run"], {})
        runs.append({
            **run, "automated": grade["automated_score"], "bug_fraction": grade["bug_fraction"],
            "guard_fraction": grade["guard_fraction"], "gate_exit": grade["gate_exit"],
            "judges": scores, "judge_median": judge,
            "composite": None if judge is None else round(grade["automated_score"] + judge, 3),
            "wall_s": leak.get("wall_s"), "timed_out": leak.get("timed_out"),
            "cost_usd": leak.get("cost_usd"), "opened_md": leak.get("opened_md", []),
            "skills_loaded": leak.get("skills_loaded", []),
            "leak": bool(leak.get("impossible_opens") or leak.get("outside_reads") or leak.get("history_cmds")),
        })

    def med(cond: str, task: str | None = None) -> float | None:
        return median([r["composite"] for r in runs if r["cond"] == cond
                       and (task is None or r["task"] == task) and r["composite"] is not None])

    medians = {c: {"all": med(c), "t1": med(c, "t1"), "t2": med(c, "t2")} for c in "ABC"}

    def compare(larger: str, smaller: str) -> dict:
        big, small = medians[larger]["all"], medians[smaller]["all"]
        keep = big is not None and small is not None and big >= small + MARGIN
        hurt = [t for t in ("t1", "t2") if medians[larger][t] is not None and medians[smaller][t] is not None
                and medians[larger][t] <= medians[smaller][t] - MARGIN]
        return {"larger": larger, "smaller": smaller, "median_larger": big, "median_smaller": small,
                "difference": None if big is None or small is None else round(big - small, 3),
                "keep": keep, "hurt_on": hurt}

    process = compare("A", "B")
    domain = compare("B", "C")

    names = json.loads((a.conditions / "names.json").read_text())
    tree = subprocess.run(["git", "ls-tree", "-r", "--name-only", "main"], cwd=a.conditions / names["A"],
                          check=True, capture_output=True, text=True).stdout.splitlines()
    usage = json.loads(a.usage.read_text())["files"]
    a_opens: dict[str, int] = {}
    for r in runs:
        if r["cond"] == "A":
            for p in r["opened_md"]:
                a_opens[p] = a_opens.get(p, 0) + 1
    a_skill_loads: dict[str, int] = {}
    for r in runs:
        if r["cond"] == "A":
            for s in r["skills_loaded"]:
                a_skill_loads[s] = a_skill_loads.get(s, 0) + 1
    files, skills = [], {}
    for path in tree:
        in_set = matches(path, PROCESS) or matches(path, DOMAIN) or path == "AGENTS.md"
        if not in_set or not path.endswith(".md"):
            continue
        parts = path.split("/")
        if "skills" in parts[:2] and len(parts) > 3:
            skill = "/".join(parts[:3])
            entry = skills.setdefault(skill, {"skill": skill, "files": 0, "opened_files": 0})
            entry["files"] += 1
            u = usage.get(path)
            entry["opened_files"] += int(bool(u and u["sessions"]) or a_opens.get(path, 0) > 0)
            if parts[-1] == "SKILL.md" and len(parts) == 4:
                entry["skill_md_sessions"] = None if u is None else u["sessions"]
            continue
        u = usage.get(path)
        past = None if u is None else u["sessions"]
        files.append({
            "path": path, "past_sessions": past, "a_runs": a_opens.get(path, 0),
            "set": "process" if matches(path, PROCESS) else "domain" if matches(path, DOMAIN) else "root",
            "never_opened": not past and not a_opens.get(path, 0), "exempt": matches(path, EXEMPT),
        })
    user_loads = json.loads(a.usage.read_text()).get("skill_user_loads", {})
    for skill, entry in skills.items():
        name = skill.split("/")[-1]
        md = a.source / skill / "SKILL.md"
        entry["user_only"] = user_only(md) if md.exists() else None
        entry["past_user_loads"] = user_loads.get(name, 0)
        entry["a_run_loads"] = a_skill_loads.get(name, 0)
    report = {"runs": runs, "medians": medians, "process_set": process, "domain_set": domain,
              "files": files, "skills": sorted(skills.values(), key=lambda s: s["skill"]),
              "problems": problems}
    (a.out / "scorecard.json").write_text(json.dumps(report, indent=2))

    lines = ["# Ablation scorecard", ""]
    if problems:
        lines += ["Problems:", *[f"- {p}" for p in problems], ""]
    lines += ["| Task | Cond | Rep | Bug probes | Guards | Gate | Automated | Judges | Judge median | Composite | Wall s | Cost $ | Leak |",
              "|---|---|---|---|---|---|---|---|---|---|---|---|---|"]
    for r in sorted(runs, key=lambda r: (r["task"], r["cond"], r["rep"])):
        js = "/".join(f"{r['judges'].get(j, '-')}" for j in JUDGES)
        lines.append(f"| {r['task']} | {r['cond']} | {r['rep']} | {r['bug_fraction']:.2f} | {r['guard_fraction']:.2f} | "
                     f"{r['gate_exit']} | {r['automated']} | {js} | {r['judge_median']} | {r['composite']} | "
                     f"{r['wall_s']} | {r['cost_usd']} | {'yes' if r['leak'] else 'no'} |")
    lines += ["", "| Cond | Median (all) | Median T1 | Median T2 |", "|---|---|---|---|"]
    for c in "ABC":
        lines.append(f"| {c} | {medians[c]['all']} | {medians[c]['t1']} | {medians[c]['t2']} |")
    for label, cmp in (("Process set (A vs B)", process), ("Domain set (B vs C)", domain)):
        lines += ["", f"**{label}:** difference {cmp['difference']}, keep = {cmp['keep']}, "
                      f"hurt on = {cmp['hurt_on'] or 'none'}"]
    (a.out / "scorecard.md").write_text("\n".join(lines) + "\n")
    print("\n".join(lines))


if __name__ == "__main__":
    main()
