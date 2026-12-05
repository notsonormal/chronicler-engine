"""Build ablation conditions as one-commit bare repos that differ only in agent-facing text.

Usage: python make_conditions.py <source-tree-dir> <out-dir> [--set text|index]

The text set builds A, B and C: the process and domain text sets. The index set builds H and N
from a tree that still has the generated structure index: H keeps it, N drops the Structure
section of the root AGENTS.md. Both index conditions get the issue texts of index/, which name
no file, line or code symbol.

<source-tree-dir> is a checkout; its tracked and untracked-but-not-ignored files are copied.
Each condition gets <out-dir>/<random>.git (named in names.json) with one commit on `main`, the same author, date and
message, so nothing but the tree tells the conditions apart.
"""
from __future__ import annotations

import fnmatch
import json
import secrets
import os
import shutil
import subprocess
import sys
from pathlib import Path

HERE = Path(__file__).resolve().parent

# Text that only guides the process of coding: skills, role files, the appended system
# prompt, and the docs that the root instructions send an agent to before it codes.
PROCESS = [
    ".agents/*",
    ".pi/skills/*",
    ".pi/agents/*",
    ".pi/APPEND_SYSTEM.md",
    "skills-lock.json",
    "CODING_STANDARDS.md",
    "ENVIRONMENT.md",
    "tests/AGENTS.md",
    "tests/STRATEGY.md",
    "docs/AGENTS.md",
    "docs/agents/*",
    "docs/diataxis/reference/coding_standards/integration_test_standards.md",
]

# Stripped text that the gate still needs as a file: a DOC anchor target, a link target of a
# work record, or a skill script that a gate test imports. They stay in every condition. The harness loads skills only in condition A, so a
# kept skill file is never in the prompt of B or C.
GATE_COUPLED = [
    "docs/diataxis/reference/coding_standards/guardrails.md",
    ".agents/skills/grilling/SKILL.md",
    ".agents/skills/chronicler-comment-fixer/scripts/comment_finder.py",
]

# Text about the domain and the product. Condition B keeps it, condition C does not.
DOMAIN = [
    "CONTEXT.md",
    "VISION.md",
    "PRODUCT.md",
    "docs/external_applications/*",
]

STRIP = {"A": [], "B": PROCESS, "C": PROCESS + DOMAIN}
ROOT_AGENTS = {"A": None, "B": HERE / "AGENTS.B.md", "C": HERE / "AGENTS.C.md"}

INDEX_ISSUES = {
    "work/issues/pending/05-bug-added-room-id-from-whole-seconds.md": HERE / "index" / "issue05.md",
    "work/issues/pending/06-bug-overflow-guard-asks-for-a-one-token-answer.md": HERE / "index" / "issue06.md",
}


def put_index_issues(work: Path) -> None:
    for rel, text in INDEX_ISSUES.items():
        assert (work / rel).is_file(), rel
        shutil.copy2(text, work / rel)


def drop_structure_section(work: Path) -> None:
    put_index_issues(work)
    agents = work / "AGENTS.md"
    text = agents.read_text()
    start = text.index("## Structure\n")
    end = text.index("<!-- AUTO-STRUCTURE END -->\n") + len("<!-- AUTO-STRUCTURE END -->\n")
    rest = text[end:].lstrip("\n")
    agents.write_text(text[:start] + rest)


SETS = {
    "text": {c: {"strip": STRIP[c], "root": ROOT_AGENTS[c], "edit": None} for c in "ABC"},
    "index": {
        "H": {"strip": [], "root": None, "edit": put_index_issues},
        "N": {"strip": [], "root": None, "edit": drop_structure_section},
    },
}

# The same in every condition: harness config, not text under test. The project settings
# name packages that a headless run with --no-extensions never loads.
NEUTRAL_SETTINGS = {".pi/settings.json": "{}\n"}

GIT_ENV = {
    "GIT_AUTHOR_NAME": "dev",
    "GIT_AUTHOR_EMAIL": "dev@example.invalid",
    "GIT_COMMITTER_NAME": "dev",
    "GIT_COMMITTER_EMAIL": "dev@example.invalid",
    "GIT_AUTHOR_DATE": "2026-12-01T12:00:00Z",
    "GIT_COMMITTER_DATE": "2026-12-01T12:00:00Z",
}


def source_files(source: Path) -> list[str]:
    out = subprocess.run(
        ["git", "ls-files", "-co", "--exclude-standard", "-z"],
        cwd=source, check=True, capture_output=True,
    ).stdout.decode()
    return sorted(p for p in out.split("\0") if p and (source / p).is_file())


def stripped(path: str, patterns: list[str]) -> bool:
    if path in GATE_COUPLED:
        return False
    return any(fnmatch.fnmatch(path, pattern) for pattern in patterns)


def build(source: Path, out: Path, condition: str, name: str, spec: dict) -> dict:
    work = out / f"{name}.work"
    bare = out / name
    for folder in (work, bare):
        if folder.exists():
            shutil.rmtree(folder)
    work.mkdir(parents=True)
    kept, removed = [], []
    for rel in source_files(source):
        if stripped(rel, spec["strip"]):
            removed.append(rel)
            continue
        target = work / rel
        target.parent.mkdir(parents=True, exist_ok=True)
        shutil.copy2(source / rel, target)
        kept.append(rel)
    if spec["root"] is not None:
        shutil.copy2(spec["root"], work / "AGENTS.md")
    if spec["edit"] is not None:
        spec["edit"](work)
    for rel, text in NEUTRAL_SETTINGS.items():
        (work / rel).parent.mkdir(parents=True, exist_ok=True)
        (work / rel).write_text(text)
    env = {**os.environ, **GIT_ENV}
    run = lambda *args: subprocess.run(args, cwd=work, check=True, env=env, capture_output=True)
    run("git", "init", "-q", "-b", "main")
    run("git", "add", "-A", "-f")
    run("git", "commit", "-q", "-m", "snapshot")
    subprocess.run(["git", "clone", "-q", "--bare", str(work), str(bare)], check=True)
    shutil.rmtree(work)
    tree_count = len(subprocess.run(
        ["git", "ls-tree", "-r", "--name-only", "main"], cwd=bare, check=True, capture_output=True,
        text=True).stdout.splitlines())
    assert tree_count == len(kept) + (0 if spec["root"] is None or "AGENTS.md" in kept else 1), (
        condition, tree_count, len(kept))
    sha = subprocess.run(
        ["git", "rev-parse", "main"], cwd=bare, check=True, capture_output=True, text=True
    ).stdout.strip()
    text_bytes = sum((source / r).stat().st_size for r in removed)
    return {"condition": condition, "commit": sha, "files": len(kept), "removed": removed,
            "removed_bytes": text_bytes}


def main() -> None:
    args = [a for a in sys.argv[1:] if not a.startswith("--set")]
    chosen = next((a.split("=", 1)[1] for a in sys.argv[1:] if a.startswith("--set=")), "text")
    specs = SETS[chosen]
    source, out = Path(args[0]).resolve(), Path(args[1]).resolve()
    out.mkdir(parents=True, exist_ok=True)
    for old in out.glob("*.git"):
        shutil.rmtree(old)
    names = {c: f"{secrets.token_hex(4)}.git" for c in specs}
    report = [build(source, out, c, names[c], specs[c]) for c in specs]
    (out / "conditions.json").write_text(json.dumps(report, indent=2))
    (out / "names.json").write_text(json.dumps(names))
    for r in report:
        print(r["condition"], r["commit"][:10], "files", r["files"], "removed", len(r["removed"]),
              f"({r['removed_bytes']:,} bytes)")


if __name__ == "__main__":
    main()
