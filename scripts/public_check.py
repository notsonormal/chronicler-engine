#!/usr/bin/env python3
"""Scan tracked files and fail if they contain private paths, internal terms, disallowed email addresses, forbidden files or symlinks, or secrets.

    scripts/public_check.py

scripts/gate.py runs this check on tracked files.

Exit codes: 0 passed, 1 findings reported, 2 invalid arguments, missing gitleaks, or command failure.
"""

import os
import re
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parent))
from lib import ROOT, die, setup_env  # noqa: E402

# Story assets can use words like "ticket" in fiction, so WORD_PATTERN skips these paths.
PRODUCT_TEXT = ["data", "docs/specs", "CONTEXT.md", "VISION.md", "PRODUCT.md", "assets"]

PATTERN_FILES = ["scripts/public_check.py"]

# These files state the rule that forbids the words of WORD_PATTERN, so they may match it.
WORD_ALLOW = [
    "AGENTS.md",
]

EMAIL_ALLOW = re.compile(r"@(example\.(com|org|net)|users\.noreply\.github\.com)$")

PATH_PATTERN = (
    r"(/workspace|/home/|/Users/|(^|[^A-Za-z0-9_.-])work/|\.pi/|\.agents/"
    r"|\.\./chronicler-engine|chronicler-engine-old|(^|[^A-Za-z0-9_])[A-Za-z0-9_/]+\.rs([^A-Za-z0-9_]|$))"
)
WORD_PATTERN = r"([Tt]icket|[Ii]ssue #?[0-9]+|[Ww]ayfinder|language-port|go-port|agent-extensions|(^|[^A-Za-z0-9])pi-[a-z])"
EMAIL_PATTERN = r"[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}"
NAME_RE = re.compile(r"(^|/)(\.env(\..*)?|tmp/.*|\.pi/.*|\.agents/.*|\.claude/.*|\.gemini/.*|\.codex/.*)$")

PATH_RE = re.compile(PATH_PATTERN)
SKILL_PATH_RE = re.compile(r"(^|[^A-Za-z0-9_~./\\-])\.agents/skills/")


def _has_forbidden_path(text: str) -> bool:
    return bool(PATH_RE.search(SKILL_PATH_RE.sub(r"\1@skills/", text)))


def _git_grep(pattern: str, excludes: list[str]) -> list[str]:
    cmd = ["git", "grep", "-n", "-I", "-E", "-e", pattern, "--", ".", *excludes]
    proc = subprocess.run(cmd, cwd=ROOT, capture_output=True, text=True, errors="replace", check=False)
    if proc.returncode not in (0, 1):
        die(f"git grep failed ({proc.returncode}): {proc.stderr.strip()}")
    return sorted(proc.stdout.splitlines())


def _scan_files(report) -> None:
    own_excludes = [f":(exclude){p}" for p in PATTERN_FILES]
    word_excludes = [f":(exclude){p}" for p in (*PRODUCT_TEXT, *PATTERN_FILES, *WORD_ALLOW)]

    report(
        "tracked",
        [f"path: {line}" for line in _git_grep(PATH_PATTERN, own_excludes) if _has_forbidden_path(line)],
    )
    report("tracked", [f"word: {line}" for line in _git_grep(WORD_PATTERN, word_excludes)])
    email_lines = [
        f"email: {line}"
        for line in _git_grep(EMAIL_PATTERN, [])
        if not EMAIL_ALLOW.search(line)
    ]
    report("tracked", email_lines)


def _forbidden_names(paths: list[str]) -> list[str]:
    out: list[str] = []
    for path in paths:
        if not path:
            continue
        masked = "@skills/" + path[len(".agents/skills/"):] if path.startswith(".agents/skills/") else path
        if NAME_RE.search(masked):
            out.append(f"name: {path}")
    return out


def _tracked_symlinks() -> list[str]:
    # A symlink can lead to a private folder, and git grep does not read where it points.
    proc = subprocess.run(["git", "ls-files", "-s"], cwd=ROOT, capture_output=True, text=True, check=True)
    out: list[str] = []
    for line in proc.stdout.splitlines():
        if line.startswith("120000 ") and "\t" in line:
            out.append(f"symlink: {line.split(chr(9), 1)[1]}")
    return out


def _scan_tracked_secrets() -> list[str]:
    proc = subprocess.run(["git", "ls-files", "-z"], cwd=ROOT, capture_output=True, check=True)
    tracked = [p for p in proc.stdout.decode("utf-8", errors="surrogateescape").split("\0") if p]
    with tempfile.TemporaryDirectory() as snapshot:
        snap_root = Path(snapshot)
        for rel in tracked:
            src = ROOT / rel
            dst = snap_root / rel
            dst.parent.mkdir(parents=True, exist_ok=True)
            if src.is_symlink():
                os.symlink(os.readlink(src), dst)
            elif src.is_file():
                shutil.copy2(src, dst)
        leak_proc = subprocess.run(
            ["gitleaks", "dir", str(snap_root), "--no-banner", "--no-color", "--redact", "--exit-code", "1"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            errors="replace",
            check=False,
        )
        if leak_proc.returncode != 0:
            combined = (leak_proc.stdout or "") + (leak_proc.stderr or "")
            return [f"gitleaks: {line}" for line in combined.splitlines() if line]
    return []


def main() -> int:
    setup_env()
    try:
        os.chdir(ROOT)
    except OSError as error:
        die(f"cannot enter the repo: {error}")

    if len(sys.argv) != 1:
        die("usage: scripts/public_check.py")

    findings = 0

    def report(kind: str, lines: list[str]) -> None:
        nonlocal findings
        for line in lines:
            if line:
                print(f"FINDING [{kind}] {line}")
                findings += 1

    print("== tracked files", flush=True)
    tracked_proc = subprocess.run(["git", "ls-files"], cwd=ROOT, capture_output=True, text=True, check=True)
    report("tracked", _forbidden_names(tracked_proc.stdout.splitlines()))
    report("tracked", _tracked_symlinks())
    _scan_files(report)

    print("== secrets in tracked files", flush=True)
    if not shutil.which("gitleaks"):
        die("gitleaks is missing: run 'mise install'")
    report("secret", _scan_tracked_secrets())

    if findings > 0:
        print(f"public_check: {findings} findings")
        return 1
    print("public_check: no finding")
    return 0


if __name__ == "__main__":
    try:
        raise SystemExit(main())
    except subprocess.CalledProcessError as error:
        detail = (error.stderr or "").strip() if isinstance(error.stderr, str) else ""
        die(f"command failed ({error.returncode}): {error.cmd}: {detail}" if detail else f"command failed ({error.returncode}): {error.cmd}")
