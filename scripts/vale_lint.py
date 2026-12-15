"""Vale prose linter wrapper for Chronicler Engine docs.

Thin wrapper around `vale` (https://vale.sh) that:
  - Loads the .vale.ini config
  - Restricts scope to STANDARD docs (mirrors scripts/validate_docs.py) and the root docs
    in ROOT_DOCS
  - Skips TRANSIENT (old-docs/, external_applications/) and EXCLUDED paths
  - Supports single-file, multi-file, --json, and --fix modes
  - Prints the flagged text (Vale's Match) under each error in the text report

Vale itself is responsible for rule evaluation. This wrapper owns:
  - Scope (which files Vale sees)
  - CLI ergonomics (sensible defaults, multiple invocations)
  - Exit code (0 = clean, 1 = violations found, 2 = vale missing/errored)

Prerequisites:
  - `vale` on PATH (the module docstring of build.py has the install command)

Usage:
    python scripts/vale_lint.py                          # all STANDARD docs + ROOT_DOCS
    python scripts/vale_lint.py docs/system/action_pipeline.md
    python scripts/vale_lint.py docs/system/action_pipeline.md docs/system/llm_processing.md
    python scripts/vale_lint.py docs/system/            # whole directory
    python scripts/vale_lint.py --json                   # JSON output
    python scripts/vale_lint.py --json --quiet           # CI-friendly
    python scripts/vale_lint.py --fix docs/system/foo.md # auto-fix (RISKY on spec docs)

Exit codes:
    0 — no violations
    1 — violations found
    2 — vale not installed or vale errored
    3 — invalid arguments

Note: Vale reads config from .vale.ini via --config.
Styles live in styles/Chronicler/.
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
from pathlib import Path

ENGINE_ROOT = Path(__file__).resolve().parent.parent
DOCS_ROOT = ENGINE_ROOT / "docs"
VALE_INI = ENGINE_ROOT / ".vale.ini"

# Transient — historical/forward-looking, no prose rules apply.
# external_applications/ captures third-party prompts and notes, so its text is not ours to rewrite.
TRANSIENT_DIR_NAMES: set[str] = {"old-docs", "external_applications"}

# File names under docs/ that are not Diátaxis docs. validate_docs.py skips the same names.
EXCLUDED_FILE_NAMES: set[str] = {
    "AGENTS.md",
    "README.md",
}

# Folders of generated docs, relative to docs/. Their text comes from a generator, so the
# prose rules do not apply (validate_docs.py GENERATED_DOC_DIRS).
GENERATED_DIRS: tuple[tuple[str, ...], ...] = (("diataxis", "reference", "diagrams"),)

ROOT_DOCS: tuple[Path, ...] = tuple(
    ENGINE_ROOT / name
    for name in (
        "AGENTS.md",
        "CODING_STANDARDS.md",
        "CONTEXT.md",
        "ENVIRONMENT.md",
        "README.md",
        "tests/AGENTS.md",
        "tests/STRATEGY.md",
        "VISION.md",
    )
)



def is_in_scope(md_file: Path) -> bool:
    """In scope means a STANDARD doc, as validate_docs.py classify_file() judges it."""
    try:
        rel = md_file.resolve().relative_to(DOCS_ROOT.resolve())
    except ValueError:
        # Outside docs/ — Vale was invoked on an arbitrary file. Allow it.
        return True

    parts = rel.parts
    if not parts:
        return False

    if any(part in TRANSIENT_DIR_NAMES for part in parts):
        return False

    if parts[-1] in EXCLUDED_FILE_NAMES:
        return False

    if any(parts[: len(d)] == d for d in GENERATED_DIRS):
        return False

    return True


def collect_targets(paths: list[Path]) -> list[Path]:
    files: set[Path] = set()
    for target in paths:
        if target.is_file():
            if target.suffix == ".md" and is_in_scope(target):
                files.add(target.resolve())
            continue
        if target.is_dir():
            for md_file in target.rglob("*.md"):
                if is_in_scope(md_file):
                    files.add(md_file.resolve())
            continue
        print(f"WARNING: path not found: {target}", file=sys.stderr)
    return sorted(files)



def find_vale() -> str | None:
    return shutil.which("vale")


def run_vale(
    files: list[Path],
    auto_fix: bool,
    quiet: bool,
) -> tuple[int, str, str]:
    if not files:
        if quiet:
            return 0, "", ""
        return 0, "No in-scope .md files to lint.\n", ""

    cmd = [
        "vale",
        f"--config={VALE_INI}",
        "--output=JSON",
    ]
    if auto_fix:
        cmd.append("--mode=auto")
    cmd.extend(str(f) for f in files)

    proc = subprocess.run(
        cmd,
        cwd=ENGINE_ROOT,
        capture_output=True,
        text=True,
        check=False,
    )
    return proc.returncode, proc.stdout, proc.stderr


def print_stderr(stderr: str) -> None:
    if stderr.strip():
        print(stderr, file=sys.stderr)


def print_raw_output(stdout: str, stderr: str) -> None:
    print_stderr(stderr)
    sys.stdout.write(stdout)


def _alert_match(alert: dict) -> str:
    match = alert.get("Match")
    if not isinstance(match, str):
        return ""
    return " ".join(match.split())


def render_text_report(stdout: str, files_scanned: int) -> str | None:
    """Render Vale's JSON alerts like its text report, with the flagged text under each error."""
    try:
        data = json.loads(stdout)
    except json.JSONDecodeError:
        return None
    if not isinstance(data, dict):
        return None
    errors = warnings = suggestions = 0
    lines: list[str] = []
    for path, alerts in data.items():
        if not isinstance(alerts, list) or not alerts:
            continue
        lines.append("")
        lines.append(f" {path}")
        for alert in alerts:
            if not isinstance(alert, dict):
                continue
            severity = str(alert.get("Severity") or "error").lower()
            if severity == "error":
                errors += 1
            elif severity == "warning":
                warnings += 1
            elif severity == "suggestion":
                suggestions += 1
            span = alert.get("Span") or [1]
            col = span[0] if isinstance(span, list) and span else 1
            line_no = alert.get("Line", 0)
            message = str(alert.get("Message") or "").strip()
            check = str(alert.get("Check") or "").strip()
            lines.append(f" {line_no}:{col}  {severity}  {message}  {check}")
            flagged = _alert_match(alert)
            if severity == "error" and flagged:
                lines.append(f"    match: {flagged}")

    def plural(count: int, word: str) -> str:
        return f"{count} {word}{'' if count == 1 else 's'}"

    mark = "✖" if errors or warnings or suggestions else "✔"
    lines.append("")
    lines.append(
        f"{mark} {plural(errors, 'error')}, {plural(warnings, 'warning')} and"
        f" {plural(suggestions, 'suggestion')} in {plural(files_scanned, 'file')}."
    )
    return "\n".join(lines) + "\n"


def print_summary(total_files: int, json_out: str | None) -> None:
    if not json_out:
        return
    try:
        data = json.loads(json_out)
    except json.JSONDecodeError:
        return
    total_alerts = 0
    for alerts in data.values():
        if isinstance(alerts, list):
            total_alerts += len(alerts)
    print(
        f"\n{total_alerts} alert(s) across {len(data)} file(s); {total_files} file(s) scanned.",
        file=sys.stderr,
    )


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Vale prose linter wrapper for Chronicler Engine docs.",
        formatter_class=argparse.RawDescriptionHelpFormatter,
        epilog=__doc__,
    )
    parser.add_argument(
        "paths",
        nargs="*",
        type=Path,
        help=(
            "Specific .md files or dirs to lint. "
            "If omitted, lints all in-scope STANDARD docs (mirror of "
            "validate_docs.py) and the root docs in ROOT_DOCS."
        ),
    )
    parser.add_argument(
        "--json",
        dest="json_output",
        action="store_true",
        help="Output Vale results as JSON (CI-friendly).",
    )
    parser.add_argument(
        "--quiet",
        action="store_true",
        help="Minimal output: the compact report without headers.",
    )
    parser.add_argument(
        "--fix",
        action="store_true",
        help=(
            "Run Vale in auto-fix mode (--mode=auto). RISKY on spec docs — "
            "phrasing carries contract weight. Use only after manual review."
        ),
    )
    args = parser.parse_args()

    vale_bin = find_vale()
    if not vale_bin:
        print(
            "ERROR: vale not found on PATH.\n"
            "Install: see the module docstring of build.py\n"
            "Docs:   https://vale.sh/docs",
            file=sys.stderr,
        )
        return 2

    if not VALE_INI.exists():
        print(f"ERROR: Vale config missing: {VALE_INI}", file=sys.stderr)
        return 2

    if args.paths:
        targets = collect_targets(args.paths)
        if not targets and not any(p.exists() for p in args.paths):
            print(
                f"ERROR: no .md files found in: {[str(p) for p in args.paths]}",
                file=sys.stderr,
            )
            return 3
    else:
        targets = collect_targets([DOCS_ROOT, *ROOT_DOCS])

    if not args.quiet:
        print(f"Vale: {vale_bin}", file=sys.stderr)
        print(f"Config: {VALE_INI.relative_to(ENGINE_ROOT)}", file=sys.stderr)
        print(f"Files: {len(targets)} in scope", file=sys.stderr)
        print("-" * 60, file=sys.stderr)

    rc, stdout, stderr = run_vale(
        files=targets,
        auto_fix=args.fix,
        quiet=args.quiet,
    )

    if args.json_output:
        print_raw_output(stdout, stderr)
        print_summary(len(targets), stdout)
    else:
        print_stderr(stderr)
        report = render_text_report(stdout, len(targets))
        sys.stdout.write(report if report is not None else stdout)

    # Vale rc: 0 = clean, 1 = violations, 2+ = error
    if rc >= 2:
        return 2
    return 1 if rc == 1 else 0


if __name__ == "__main__":
    sys.exit(main())
