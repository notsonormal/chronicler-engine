"""Chronicler Engine healthcheck dispatcher.

Runs code-quality checks (duplicates detection, and future checks)
and prints LLM-consumable summaries.

The duplicates check prints production clones first, then the test clones.
It fails on a new production clone, or on a broken accept mark. The rule, the
accept mark and the summary are described in
docs/diataxis/reference/coding_standards/guardrails.md, section
"Duplicate-Code Gate (Build-Time)". A jscpd run that cannot finish fails too.

Usage:
    python scripts/healthcheck.py                 # list available checks
    python scripts/healthcheck.py duplicates      # changed files, gate against main
    python scripts/healthcheck.py duplicates --all  # whole-repo listing, same gate
    python scripts/healthcheck.py all            # run all checks

Exit codes:
    0  all checks ran and passed
    1  a check failed (a new production clone, a broken accept mark, npx
       missing, parse error, etc.)

Dependencies:
    Node.js (for `npx`). The first run downloads the jscpd version that
    `JSCPD_VERSION` pins into the npx cache; later runs reuse that copy.
"""

from __future__ import annotations

import argparse
import json
import re
import shutil
import subprocess
import sys
from collections.abc import Callable
from dataclasses import dataclass
from pathlib import Path

WORKSPACE_ROOT = Path(__file__).resolve().parent.parent
DEFAULT_REPORT = WORKSPACE_ROOT / "report" / "jscpd-report.json"
# Pinned, so every machine runs the same jscpd version.
JSCPD_VERSION = "5.4.2"
JSCPD_TIMEOUT_SECONDS = 120


@dataclass
class CheckResult:
    name: str
    ok: bool
    message: str
    output_path: Path | None = None


CHECKS: dict[str, Callable[[argparse.Namespace], CheckResult]] = {}


def register(name: str):
    def deco(fn):
        CHECKS[name] = fn
        return fn

    return deco


def find_jscpd() -> tuple[str, list[str]] | None:
    """The npx command that runs the pinned jscpd, or None when npx is missing."""
    npx = shutil.which("npx")
    if npx:
        return (npx, ["--yes", f"jscpd@{JSCPD_VERSION}"])
    return None


def run_jscpd(report_path: Path, min_lines: int = 3, min_tokens: int = 30) -> tuple[bool, str]:
    """Returns (ok, message); the message names a failure's cause."""
    result = find_jscpd()
    if not result:
        return False, (
            f"jscpd could not run: npx is not on PATH. Install Node.js (it brings npx); "
            f"the first run then downloads jscpd {JSCPD_VERSION}."
        )
    binary, extra_args = result

    report_path.parent.mkdir(parents=True, exist_ok=True)
    cmd = [
        binary,
        *extra_args,
        "--min-lines",
        str(min_lines),
        "--min-tokens",
        str(min_tokens),
        "--format",
        "rust",
        "--ignore",
        "target,report,tmp,docs/external_applications",
        "--output",
        str(report_path.parent),
        "--reporters",
        "json",
        str(WORKSPACE_ROOT),
    ]
    try:
        # npx.CMD on Windows requires shell=True to execute as a script
        use_shell = binary.lower().endswith(".cmd")
        result = subprocess.run(
            cmd,
            cwd=WORKSPACE_ROOT,
            capture_output=True,
            text=True,
            timeout=JSCPD_TIMEOUT_SECONDS,
            shell=use_shell,
        )
    except subprocess.TimeoutExpired:
        return False, (
            f"jscpd timed out after {JSCPD_TIMEOUT_SECONDS}s. A first run may still be "
            f"downloading jscpd {JSCPD_VERSION}: run the step again, or check the network."
        )
    if result.returncode != 0:
        return False, (
            f"jscpd exited with code {result.returncode}: {result.stderr.strip()[:500]}. "
            f"Run `npx --yes jscpd@{JSCPD_VERSION} --version` to check the install."
        )
    return True, result.stdout.strip()


NEW_CLONE_MIN_LINES = 8
TEST_CLONE_LIMIT = 10
LISTING_MIN_LINES = 5
ACCEPT_MARK_START = "jscpd:ignore-start"
ACCEPT_MARK_END = "jscpd:ignore-end"
# The one test file that sits beside production code without a `_tests.rs` name.
_TEST_FILES_OUTSIDE_TEST_DIRS = {"src/adapters/driven/storage/test_support.rs"}


def is_test_path(path: str) -> bool:
    return (
        path.startswith("tests/")
        or path.startswith("src/test_support/")
        or path.endswith("_tests.rs")
        or path in _TEST_FILES_OUTSIDE_TEST_DIRS
    )


def normalize_report_path(path: str) -> str:
    """Normalize a jscpd file path to a repo-relative, forward-slash path."""
    candidate = Path(path.replace("\\", "/"))
    if candidate.is_absolute():
        try:
            candidate = candidate.relative_to(WORKSPACE_ROOT)
        except ValueError:
            return candidate.as_posix()
    return candidate.as_posix()


@dataclass(frozen=True)
class CloneSide:
    path: str
    start: int
    end: int

    @property
    def is_test(self) -> bool:
        return is_test_path(self.path)

    def overlaps(self, other: CloneSide) -> bool:
        return self.path == other.path and self.start <= other.end and other.start <= self.end

    def __str__(self) -> str:
        return f"{self.path}:{self.start}-{self.end}"


@dataclass(frozen=True)
class Clone:
    """One jscpd clone: two spans of equal tokens, in one file or in two."""

    first: CloneSide
    second: CloneSide
    lines: int
    fragment: str

    @property
    def sides(self) -> tuple[CloneSide, CloneSide]:
        return (self.first, self.second)

    @property
    def is_test(self) -> bool:
        """Test code only when both sides are: one production side makes a production clone."""
        return self.first.is_test and self.second.is_test

    def touches_any(self, paths: frozenset[str]) -> bool:
        return self.first.path in paths or self.second.path in paths


def parse_clones(report: dict) -> list[Clone]:
    def side(entry: dict) -> CloneSide:
        return CloneSide(normalize_report_path(entry["name"]), entry["start"], entry["end"])

    return [
        Clone(side(d["firstFile"]), side(d["secondFile"]), d["lines"], d["fragment"])
        for d in report["duplicates"]
    ]


def largest_without_overlap(clones: list[Clone]) -> list[Clone]:
    """jscpd reports a long duplicate as several overlapping windows; this keeps the largest."""
    kept: list[Clone] = []
    for clone in sorted(clones, key=lambda c: (-c.lines, c.first.path, c.first.start)):
        if any(
            mine.overlaps(theirs)
            for other in kept
            for mine in clone.sides
            for theirs in other.sides
        ):
            continue
        kept.append(clone)
    return kept


@dataclass(frozen=True)
class BranchChanges:
    """What the working tree adds on top of the merge-base with the base ref.

    ``added_lines`` maps each changed file to the line numbers (in the working tree) that the
    diff adds. An untracked file adds every line. A renamed file adds only its edited lines.
    """

    base: str
    merge_base: str
    added_lines: dict[str, frozenset[int]]

    @property
    def files(self) -> frozenset[str]:
        return frozenset(self.added_lines)

    def adds_lines_in(self, side: CloneSide) -> bool:
        added = self.added_lines.get(side.path, frozenset())
        return any(side.start <= line <= side.end for line in added)


@dataclass(frozen=True)
class NoBase:
    reason: str


_HUNK_HEADER = re.compile(r"^@@ -\S+ \+(\d+)(?:,(\d+))? @@")


def parse_added_lines(diff_text: str) -> dict[str, frozenset[int]]:
    """The added line numbers per file of a ``git diff -U0`` text."""
    added: dict[str, set[int]] = {}
    current: str | None = None
    for line in diff_text.splitlines():
        if line.startswith("+++ "):
            target = line[4:]
            current = target[2:] if target.startswith("b/") else None
            if current is not None:
                added.setdefault(current, set())
            continue
        hunk = _HUNK_HEADER.match(line)
        if hunk and current is not None:
            start = int(hunk[1])
            count = 1 if hunk[2] is None else int(hunk[2])
            added[current].update(range(start, start + count))
    return {path: frozenset(lines) for path, lines in added.items()}


def _git_run(*args: str) -> subprocess.CompletedProcess:
    """Run a git command in the workspace root, capturing its output."""
    return subprocess.run(
        ["git", "-c", "core.quotePath=false", *args],
        cwd=WORKSPACE_ROOT,
        capture_output=True,
        text=True,
    )


def is_git_available() -> bool:
    """True when git is on PATH and the workspace is inside a work tree."""
    if shutil.which("git") is None:
        return False
    return _git_run("rev-parse", "--git-dir").returncode == 0


def resolve_base_ref(ref: str | None) -> str | None:
    """Return the first resolvable base ref, or None when none resolves.

    With no explicit ``ref`` the default candidates are ``main`` then
    ``origin/main``.
    """
    candidates = (ref,) if ref else ("main", "origin/main")
    for candidate in candidates:
        result = _git_run("rev-parse", "--verify", "--quiet", f"{candidate}^{{commit}}")
        if result.returncode == 0:
            return candidate
    return None


def read_workspace_text(path: str) -> str | None:
    try:
        return (WORKSPACE_ROOT / path).read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError):
        return None


def list_branch_changes(base: str) -> BranchChanges | None:
    """The ``.rs`` lines the working tree adds since the merge-base of ``base`` and HEAD.

    The merge-base, not ``base`` itself, so commits that land on ``base`` later do not show as
    changes of this branch. None when the two have no common ancestor.
    """
    merge_base = _git_run("merge-base", base, "HEAD")
    if merge_base.returncode != 0:
        return None
    commit = merge_base.stdout.strip()
    diff = _git_run(
        "diff", "-M", "-U0", "--no-color", "--no-ext-diff", commit, "--", "*.rs"
    ).stdout
    added = parse_added_lines(diff)
    untracked = _git_run(
        "ls-files", "--others", "--exclude-standard", "--", "*.rs"
    ).stdout.splitlines()
    for name in filter(None, (n.strip() for n in untracked)):
        text = read_workspace_text(name) or ""
        added[name] = frozenset(range(1, len(text.splitlines()) + 1))
    return BranchChanges(base, commit, added)


def read_branch_changes(ref: str | None) -> BranchChanges | NoBase:
    if not is_git_available():
        return NoBase("git is unavailable")
    base = resolve_base_ref(ref)
    if base is None:
        return NoBase(
            f"{ref} does not resolve" if ref else "neither main nor origin/main resolves"
        )
    changes = list_branch_changes(base)
    if changes is None:
        return NoBase(f"{base} and HEAD have no common ancestor")
    return changes


def accept_mark_problems(path: str, text: str) -> list[str]:
    problems: list[str] = []
    open_line: int | None = None
    for number, line in enumerate(text.splitlines(), 1):
        if ACCEPT_MARK_START in line:
            if open_line is not None:
                problems.append(f"{path}:{open_line}: {ACCEPT_MARK_START} has no {ACCEPT_MARK_END}")
            reason = line.split(ACCEPT_MARK_START, 1)[1].strip(" \t:-—*/")
            if not reason:
                problems.append(f"{path}:{number}: {ACCEPT_MARK_START} gives no reason")
            open_line = number
        elif ACCEPT_MARK_END in line:
            if open_line is None:
                problems.append(f"{path}:{number}: {ACCEPT_MARK_END} has no {ACCEPT_MARK_START}")
            open_line = None
    if open_line is not None:
        problems.append(f"{path}:{open_line}: {ACCEPT_MARK_START} has no {ACCEPT_MARK_END}")
    return problems


def _render_clone(clone: Clone, max_snippet: int) -> list[str]:
    snippet = clone.fragment.strip()
    if len(snippet) > max_snippet:
        snippet = snippet[:max_snippet] + "  ... [truncated]"
    return [
        f"### {clone.lines}L  {clone.first}  <->  {clone.second}",
        "",
        "```rust",
        snippet,
        "```",
        "",
    ]


@dataclass(frozen=True)
class GateSkipped:
    reason: str
    failed = False

    def header_lines(self) -> list[str]:
        return [f"- Gate: SKIPPED ({self.reason}, so no line counts as new)"]

    def detail_lines(self, max_snippet: int) -> list[str]:
        return []

    def failure_message(self) -> str:
        return ""


@dataclass(frozen=True)
class GateJudged:
    base: str
    merge_base: str
    new_production_clones: list[Clone]
    mark_problems: list[str]

    @property
    def failed(self) -> bool:
        return bool(self.new_production_clones or self.mark_problems)

    def _failures(self) -> str:
        parts = []
        if self.new_production_clones:
            parts.append(
                f"{len(self.new_production_clones)} new production clone(s) "
                f"of {NEW_CLONE_MIN_LINES}+ lines"
            )
        if self.mark_problems:
            parts.append(f"{len(self.mark_problems)} broken accept mark(s)")
        return ", ".join(parts)

    def header_lines(self) -> list[str]:
        if self.failed:
            gate = f"- Gate: FAIL ({self._failures()})"
        else:
            gate = f"- Gate: PASS (no new production clone of {NEW_CLONE_MIN_LINES}+ lines)"
        return [f"- Base: {self.base} (merge-base {self.merge_base[:10]})", gate]

    def detail_lines(self, max_snippet: int) -> list[str]:
        out: list[str] = []
        if self.new_production_clones:
            out += [f"## New production clones of {NEW_CLONE_MIN_LINES}+ lines (fail the gate)", ""]
            for clone in self.new_production_clones:
                out += _render_clone(clone, max_snippet)
            out += [
                "Remove the duplicate, or mark an intended one as accepted:",
                f"`// {ACCEPT_MARK_START} <reason>` on the line before it,",
                f"`// {ACCEPT_MARK_END}` on the line after it.",
                "",
            ]
        if self.mark_problems:
            out += ["## Broken accept marks (fail the gate)", ""]
            out += [f"- {problem}" for problem in self.mark_problems]
            out.append("")
        return out

    def failure_message(self) -> str:
        return f"{self._failures()} against {self.base}; see the summary above"


@dataclass(frozen=True)
class DuplicateReview:
    scope_files: frozenset[str] | None
    verdict: GateJudged | GateSkipped
    min_lines: int
    production_clones: list[Clone]
    test_clones: list[Clone]
    test_clones_in_scope: int


def is_new_production_clone(clone: Clone, changes: BranchChanges) -> bool:
    return clone.lines >= NEW_CLONE_MIN_LINES and any(
        not side.is_test and changes.adds_lines_in(side) for side in clone.sides
    )


def _judge(
    clones: list[Clone], changes: BranchChanges, read_text: Callable[[str], str | None]
) -> GateJudged:
    new_clones = largest_without_overlap([c for c in clones if is_new_production_clone(c, changes)])
    problems: list[str] = []
    for path in sorted(changes.files):
        text = read_text(path)
        if text is not None:
            problems.extend(accept_mark_problems(path, text))
    return GateJudged(changes.base, changes.merge_base, new_clones, problems)


def review_duplicates(
    clones: list[Clone],
    base: BranchChanges | NoBase,
    *,
    all_files: bool = False,
    min_lines: int = LISTING_MIN_LINES,
    read_text: Callable[[str], str | None] = read_workspace_text,
) -> DuplicateReview:
    """The listing covers the changed files, or the whole repository with ``all_files`` or when
    there is no base. The gate judges only the branch's changes, whatever the listing covers.
    """
    if isinstance(base, NoBase):
        verdict: GateJudged | GateSkipped = GateSkipped(base.reason)
        scope_files = None
    else:
        verdict = _judge(clones, base, read_text)
        scope_files = None if all_files else base.files
    in_scope = [
        c
        for c in clones
        if c.lines >= min_lines and (scope_files is None or c.touches_any(scope_files))
    ]
    tests = largest_without_overlap([c for c in in_scope if c.is_test])
    return DuplicateReview(
        scope_files=scope_files,
        verdict=verdict,
        min_lines=min_lines,
        production_clones=largest_without_overlap([c for c in in_scope if not c.is_test]),
        test_clones=tests[:TEST_CLONE_LIMIT],
        test_clones_in_scope=len(tests),
    )


def render_review(review: DuplicateReview, *, max_snippet: int = 200) -> str:
    out = ["# Duplicate Summary", ""]
    if review.scope_files is None:
        out.append("- Scope: whole repository")
    else:
        out.append(f"- Scope: changed files only ({len(review.scope_files)} in scope)")
    out += review.verdict.header_lines()
    out.append(
        f"- Production clones in scope: {len(review.production_clones)} "
        f"(min-lines={review.min_lines}, same-file and cross-file)"
    )
    out.append(
        f"- Test clones in scope: {review.test_clones_in_scope} "
        f"(showing at most {TEST_CLONE_LIMIT})"
    )
    out.append("")
    out += review.verdict.detail_lines(max_snippet)

    out += ["## Production clones", ""]
    if not review.production_clones:
        out += ["None.", ""]
    for clone in review.production_clones:
        out += _render_clone(clone, max_snippet)

    shown = len(review.test_clones)
    out += [f"## Test clones ({shown} of {review.test_clones_in_scope})", ""]
    if not review.test_clones:
        out += ["None.", ""]
    for clone in review.test_clones:
        out += _render_clone(clone, max_snippet)
    return "\n".join(out)


@register("duplicates")
def check_duplicates(args: argparse.Namespace) -> CheckResult:
    report_path = Path(args.report) if args.report else DEFAULT_REPORT

    if not args.skip_run:
        ok, msg = run_jscpd(report_path, min_lines=args.jscpd_min_lines)
        if not ok:
            return CheckResult("duplicates", False, msg)
        if args.verbose:
            print(msg, file=sys.stderr)

    if not report_path.exists():
        return CheckResult(
            "duplicates",
            False,
            f"Report not found at {report_path}. Run without --skip-run.",
        )

    try:
        report = json.loads(report_path.read_text(encoding="utf-8"))
    except json.JSONDecodeError as e:
        return CheckResult(
            "duplicates",
            False,
            f"Failed to parse jscpd JSON report: {e}",
        )
    review = review_duplicates(
        parse_clones(report),
        read_branch_changes(args.ref),
        all_files=args.all,
        min_lines=args.min_lines,
    )
    text = render_review(review, max_snippet=args.max_snippet)

    out_path = None
    if args.out:
        out_path = Path(args.out)
        out_path.write_text(text, encoding="utf-8")
        print(f"Wrote {len(text)} bytes to {out_path}", file=sys.stderr)
    else:
        print(text)

    if review.verdict.failed:
        return CheckResult(
            "duplicates",
            False,
            review.verdict.failure_message(),
            output_path=out_path,
        )
    return CheckResult(
        "duplicates",
        True,
        f"{len(report.get('duplicates', []))} raw clones analyzed",
        output_path=out_path,
    )


def build_parser() -> argparse.ArgumentParser:
    p = argparse.ArgumentParser(description=__doc__)
    sub = p.add_subparsers(dest="check", metavar="CHECK")

    dup = sub.add_parser(
        "duplicates",
        help="Run duplicate-code detection via jscpd and gate on new production clones",
    )
    dup.add_argument("--report", type=str, default=None, help="Reuse existing jscpd JSON report")
    dup.add_argument(
        "--skip-run",
        action="store_true",
        help="Skip running jscpd, use existing report",
    )
    dup.add_argument(
        "--min-lines",
        type=int,
        default=LISTING_MIN_LINES,
        help="Min clone lines of the listing",
    )
    dup.add_argument("--jscpd-min-lines", type=int, default=3, help="Min lines passed to jscpd")
    dup.add_argument("--max-snippet", type=int, default=200)
    dup.add_argument(
        "--all",
        action="store_true",
        help="List the whole repo instead of only changed files (the gate is unchanged)",
    )
    dup.add_argument(
        "--ref",
        type=str,
        default=None,
        help="Base ref the changes are measured against (default: main, then origin/main)",
    )
    dup.add_argument(
        "--out",
        type=str,
        default=None,
        help="Write summary to file instead of stdout",
    )
    dup.add_argument("--verbose", action="store_true")

    all_p = sub.add_parser("all", help="Run all available checks")
    all_p.add_argument("--verbose", action="store_true")
    return p


def main() -> int:
    parser = build_parser()
    args = parser.parse_args()

    if args.check is None:
        print("Available checks:")
        for name in CHECKS:
            print(f"  {name}")
        print("\nUsage: python scripts/healthcheck.py <check> [options]")
        return 0

    if args.check == "all":
        results: list[CheckResult] = []
        for name, fn in CHECKS.items():
            print(f"== Running: {name} ==", file=sys.stderr)
            sub_args = argparse.Namespace(verbose=args.verbose)
            if name == "duplicates":
                for k, v in vars(build_parser().parse_args(["duplicates"])).items():
                    setattr(sub_args, k, v)
            results.append(fn(sub_args))
        print("\n== Summary ==", file=sys.stderr)
        for r in results:
            status = "OK" if r.ok else "FAIL"
            print(f"  [{status}] {r.name}: {r.message}", file=sys.stderr)
        return 0 if all(r.ok for r in results) else 1

    fn = CHECKS.get(args.check)
    if not fn:
        print(f"Unknown check: {args.check}", file=sys.stderr)
        print(f"Available: {', '.join(CHECKS.keys())}", file=sys.stderr)
        return 1

    result = fn(args)
    if not result.ok:
        print(f"[FAIL] {result.name}: {result.message}", file=sys.stderr)
        return 1
    if args.verbose:
        print(f"[OK] {result.name}: {result.message}", file=sys.stderr)
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
