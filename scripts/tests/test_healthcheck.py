"""Unit tests for the healthcheck.py duplicates check: the summary and the gate.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py py-tests``.
"""

from __future__ import annotations

import contextlib
import io
import json
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import healthcheck  # noqa: E402
from healthcheck import BranchChanges, Clone, CloneSide, NoBase  # noqa: E402


def _clone(
    first: str, second: str, lines: int = 6, start: int = 1, second_start: int | None = None
) -> Clone:
    """One clone of ``lines`` lines; its second side starts at ``second_start`` or ``start``."""
    other = start if second_start is None else second_start
    return Clone(
        CloneSide(first, start, start + lines - 1),
        CloneSide(second, other, other + lines - 1),
        lines,
        f"fn duplicated_{first}_{start}() {{}}",
    )


def _changes(added: dict[str, range | list[int]]) -> BranchChanges:
    return BranchChanges(
        "main", "0123456789abcdef", {path: frozenset(lines) for path, lines in added.items()}
    )


_NO_BASE = NoBase("no base in this test")


def _no_text(_path: str) -> str | None:
    return None


def _review(clones, changes, **kwargs):
    kwargs.setdefault("read_text", _no_text)
    return healthcheck.review_duplicates(clones, changes, **kwargs)


class IsTestPathTests(unittest.TestCase):
    """Test code is `tests/`, `src/test_support/`, `*_tests.rs` and the storage test support."""

    def test_test_paths(self):
        for path in (
            "tests/browser/main.rs",
            "src/test_support/fixtures.rs",
            "src/domain/model/tail_tests.rs",
            "src/adapters/driven/storage/test_support.rs",
        ):
            self.assertTrue(healthcheck.is_test_path(path), path)

    def test_production_paths(self):
        for path in ("src/domain/model/tail.rs", "src/adapters/driven/storage/games.rs"):
            self.assertFalse(healthcheck.is_test_path(path), path)

    def test_one_production_side_makes_a_production_clone(self):
        self.assertFalse(_clone("src/a.rs", "tests/a.rs").is_test)
        self.assertTrue(_clone("tests/a.rs", "src/a_tests.rs").is_test)


class SummaryOrderTests(unittest.TestCase):
    def test_sections_come_in_order(self):
        clones = [
            _clone("tests/a.rs", "tests/b.rs", lines=30),
            _clone("src/a.rs", "src/b.rs", lines=6),
            _clone("src/new.rs", "src/old.rs", lines=9),
        ]
        text = healthcheck.render_review(
            _review(clones, _changes({"src/new.rs": range(1, 3), "tests/a.rs": [1]}))
        )
        new_at = text.index("## New production clones")
        production_at = text.index("## Production clones")
        test_at = text.index("## Test clones")
        self.assertLess(new_at, production_at)
        self.assertLess(production_at, test_at)
        self.assertIn("src/new.rs:1-9", text[production_at:test_at])
        self.assertIn("tests/a.rs:1-30", text[test_at:])

    def test_same_file_production_clones_are_listed(self):
        review = _review(
            [_clone("src/a.rs", "src/a.rs", lines=6, start=1, second_start=40)],
            _changes({"src/a.rs": [100]}),
        )
        self.assertEqual(len(review.production_clones), 1)
        self.assertIn("src/a.rs:1-6  <->  src/a.rs:40-45", healthcheck.render_review(review))

    def test_production_clones_are_largest_first(self):
        review = _review(
            [_clone("src/a.rs", "src/b.rs", lines=6), _clone("src/c.rs", "src/d.rs", lines=12)],
            _NO_BASE,
        )
        self.assertEqual([c.lines for c in review.production_clones], [12, 6])

    def test_overlapping_windows_of_one_duplicate_show_once(self):
        review = _review(
            [
                _clone("src/a.rs", "src/b.rs", lines=10, start=1),
                _clone("src/a.rs", "src/b.rs", lines=6, start=3),
            ],
            _NO_BASE,
        )
        self.assertEqual([c.lines for c in review.production_clones], [10])

    def test_clones_under_min_lines_are_not_listed(self):
        review = _review([_clone("src/a.rs", "src/b.rs", lines=4)], _NO_BASE)
        self.assertEqual(review.production_clones, [])


class TestCloneLimitTests(unittest.TestCase):
    def test_at_most_ten_test_clones_largest_first(self):
        clones = [_clone(f"tests/t{i}.rs", f"tests/u{i}.rs", lines=5 + i) for i in range(14)]
        review = _review(clones, _NO_BASE)
        self.assertEqual(review.test_clones_in_scope, 14)
        self.assertEqual(len(review.test_clones), healthcheck.TEST_CLONE_LIMIT)
        self.assertEqual(review.test_clones[0].lines, 18)
        self.assertIn("## Test clones (10 of 14)", healthcheck.render_review(review))

    def test_only_changed_test_files_show(self):
        review = _review(
            [_clone("tests/changed.rs", "tests/x.rs"), _clone("tests/old.rs", "tests/y.rs")],
            _changes({"tests/changed.rs": [50]}),
        )
        self.assertEqual([c.first.path for c in review.test_clones], ["tests/changed.rs"])

    def test_production_clones_are_not_capped(self):
        clones = [_clone(f"src/p{i}.rs", f"src/q{i}.rs") for i in range(14)]
        self.assertEqual(len(_review(clones, _NO_BASE).production_clones), 14)


class NewCloneRuleTests(unittest.TestCase):
    def gate(self, clone: Clone, added: dict) -> list[Clone]:
        return _review([clone], _changes(added)).verdict.new_production_clones

    def test_added_line_inside_a_production_span_is_new(self):
        clone = _clone("src/a.rs", "src/b.rs", lines=8)
        self.assertEqual(len(self.gate(clone, {"src/a.rs": [8]})), 1)

    def test_added_lines_outside_the_span_are_not_new(self):
        clone = _clone("src/a.rs", "src/b.rs", lines=8)
        self.assertEqual(self.gate(clone, {"src/a.rs": [9, 10]}), [])

    def test_seven_lines_is_under_the_floor(self):
        clone = _clone("src/a.rs", "src/b.rs", lines=7)
        self.assertEqual(self.gate(clone, {"src/a.rs": range(1, 8)}), [])

    def test_added_lines_only_on_the_test_side_are_not_new(self):
        clone = _clone("src/a.rs", "tests/a.rs", lines=12)
        self.assertEqual(self.gate(clone, {"tests/a.rs": range(1, 13)}), [])

    def test_new_production_side_of_a_mixed_clone_is_new(self):
        clone = _clone("tests/a.rs", "src/a.rs", lines=12)
        self.assertEqual(len(self.gate(clone, {"src/a.rs": [5]})), 1)

    def test_new_clone_fails_the_gate_even_with_the_whole_repo_listing(self):
        review = _review(
            [_clone("src/a.rs", "src/b.rs", lines=8)],
            _changes({"src/a.rs": [1]}),
            all_files=True,
        )
        self.assertIsNone(review.scope_files)
        self.assertTrue(review.verdict.failed)

    def test_no_base_skips_the_gate_and_lists_the_whole_repo(self):
        review = _review(
            [_clone("src/a.rs", "src/b.rs", lines=20)], NoBase("git is unavailable")
        )
        self.assertFalse(review.verdict.failed)
        self.assertIsNone(review.scope_files)
        text = healthcheck.render_review(review)
        self.assertIn("- Gate: SKIPPED (git is unavailable", text)
        self.assertIn("- Scope: whole repository", text)


class AcceptMarkTests(unittest.TestCase):
    def test_mark_with_reason_and_end_is_fine(self):
        text = (
            "// jscpd:ignore-start the two scorers diverge soon\n"
            "fn a() {}\n"
            "// jscpd:ignore-end\n"
        )
        self.assertEqual(healthcheck.accept_mark_problems("src/a.rs", text), [])

    def test_mark_without_reason_is_a_problem(self):
        text = "// jscpd:ignore-start\nfn a() {}\n// jscpd:ignore-end\n"
        self.assertEqual(
            healthcheck.accept_mark_problems("src/a.rs", text),
            ["src/a.rs:1: jscpd:ignore-start gives no reason"],
        )

    def test_mark_without_end_is_a_problem(self):
        text = "fn a() {}\n// jscpd:ignore-start kept apart on purpose\nfn b() {}\n"
        self.assertEqual(
            healthcheck.accept_mark_problems("src/a.rs", text),
            ["src/a.rs:2: jscpd:ignore-start has no jscpd:ignore-end"],
        )

    def test_end_without_start_is_a_problem(self):
        self.assertEqual(
            healthcheck.accept_mark_problems("src/a.rs", "// jscpd:ignore-end\n"),
            ["src/a.rs:1: jscpd:ignore-end has no jscpd:ignore-start"],
        )

    def test_broken_mark_in_a_changed_file_fails_the_gate(self):
        review = _review(
            [],
            _changes({"src/a.rs": [1]}),
            read_text=lambda path: "// jscpd:ignore-start\n// jscpd:ignore-end\n",
        )
        self.assertEqual(
            review.verdict.mark_problems, ["src/a.rs:1: jscpd:ignore-start gives no reason"]
        )
        self.assertIn("- Gate: FAIL (1 broken accept mark(s))", healthcheck.render_review(review))


class ParseAddedLinesTests(unittest.TestCase):
    def test_hunks_deletions_and_removed_files(self):
        diff = "\n".join(
            [
                "diff --git a/src/a.rs b/src/a.rs",
                "--- a/src/a.rs",
                "+++ b/src/a.rs",
                "@@ -3 +3 @@",
                "@@ -10,0 +11,3 @@ fn x() {",
                "@@ -20,2 +23,0 @@",
                "diff --git a/src/gone.rs b/src/gone.rs",
                "--- a/src/gone.rs",
                "+++ /dev/null",
                "@@ -1,4 +0,0 @@",
            ]
        )
        self.assertEqual(
            healthcheck.parse_added_lines(diff), {"src/a.rs": frozenset({3, 11, 12, 13})}
        )


class BranchChangesInGitTests(unittest.TestCase):
    """The changes come from the merge-base with main, the working tree and untracked files."""

    def git(self, root: Path, *args: str) -> None:
        subprocess.run(
            ["git", "-c", "user.name=t", "-c", "user.email=t@t", *args],
            cwd=root,
            check=True,
            capture_output=True,
        )

    def test_branch_changes_against_main(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            self.git(root, "init", "-q", "-b", "main")
            (root / "src").mkdir()
            (root / "src/a.rs").write_text("".join(f"line {i}\n" for i in range(1, 21)))
            (root / "src/moved.rs").write_text("".join(f"keep {i}\n" for i in range(1, 21)))
            self.git(root, "add", ".")
            self.git(root, "commit", "-q", "-m", "base")
            self.git(root, "checkout", "-q", "-b", "work")
            self.git(root, "mv", "src/moved.rs", "src/renamed.rs")
            self.git(root, "commit", "-q", "-m", "rename")
            self.git(root, "checkout", "-q", "main")
            (root / "src/later.rs").write_text("on main after the branch\n")
            self.git(root, "add", ".")
            self.git(root, "commit", "-q", "-m", "main moves on")
            self.git(root, "checkout", "-q", "work")
            lines = (root / "src/a.rs").read_text().splitlines(keepends=True)
            lines.insert(5, "inserted\n")
            (root / "src/a.rs").write_text("".join(lines))
            (root / "src/new.rs").write_text("one\ntwo\nthree\n")
            (root / "notes.txt").write_text("not rust\n")

            with mock.patch.object(healthcheck, "WORKSPACE_ROOT", root):
                changes = healthcheck.read_branch_changes(None)

        self.assertIsInstance(changes, BranchChanges)
        self.assertEqual(changes.base, "main")
        self.assertEqual(changes.added_lines["src/a.rs"], frozenset({6}))
        self.assertEqual(changes.added_lines["src/new.rs"], frozenset({1, 2, 3}))
        self.assertEqual(changes.added_lines.get("src/renamed.rs", frozenset()), frozenset())
        self.assertNotIn("src/later.rs", changes.files)
        self.assertNotIn("notes.txt", changes.files)


class ReadBranchChangesFallbackTests(unittest.TestCase):
    def test_git_unavailable(self):
        with mock.patch.object(healthcheck, "is_git_available", return_value=False):
            self.assertEqual(healthcheck.read_branch_changes(None), NoBase("git is unavailable"))

    def test_no_default_base(self):
        with mock.patch.object(
            healthcheck, "is_git_available", return_value=True
        ), mock.patch.object(healthcheck, "resolve_base_ref", return_value=None):
            base = healthcheck.read_branch_changes(None)
        self.assertEqual(base, NoBase("neither main nor origin/main resolves"))

    def test_unresolvable_explicit_ref_names_only_that_ref(self):
        with mock.patch.object(
            healthcheck, "is_git_available", return_value=True
        ), mock.patch.object(healthcheck, "resolve_base_ref", return_value=None):
            base = healthcheck.read_branch_changes("develop")
        self.assertEqual(base, NoBase("develop does not resolve"))

    def test_explicit_ref_is_passed_through(self):
        changes = _changes({"src/a.rs": [1]})
        with mock.patch.object(
            healthcheck, "is_git_available", return_value=True
        ), mock.patch.object(
            healthcheck, "resolve_base_ref", return_value="develop"
        ) as base, mock.patch.object(
            healthcheck, "list_branch_changes", return_value=changes
        ) as lister:
            self.assertEqual(healthcheck.read_branch_changes("develop"), changes)
        base.assert_called_once_with("develop")
        lister.assert_called_once_with("develop")


class CheckDuplicatesTests(unittest.TestCase):
    def run_check(self, base: BranchChanges | NoBase, *extra: str):
        report = {
            "duplicates": [
                {
                    "firstFile": {
                        "name": str(healthcheck.WORKSPACE_ROOT / "src/a.rs"),
                        "start": 1,
                        "end": 8,
                    },
                    "secondFile": {"name": "src/b.rs", "start": 1, "end": 8},
                    "lines": 8,
                    "fragment": "fn duplicated() {}",
                }
            ]
        }
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "report.json"
            path.write_text(json.dumps(report), encoding="utf-8")
            args = healthcheck.build_parser().parse_args(
                ["duplicates", "--skip-run", "--report", str(path), *extra]
            )
            stdout = io.StringIO()
            with mock.patch.object(
                healthcheck, "read_branch_changes", return_value=base
            ), contextlib.redirect_stdout(stdout):
                result = healthcheck.check_duplicates(args)
        return result, stdout.getvalue()

    def test_new_production_clone_fails_the_check(self):
        result, text = self.run_check(_changes({"src/a.rs": [4]}))
        self.assertFalse(result.ok)
        self.assertIn("1 new production clone(s) of 8+ lines against main", result.message)
        self.assertIn("src/a.rs:1-8  <->  src/b.rs:1-8", text)

    def test_untouched_clone_passes(self):
        result, text = self.run_check(_changes({"src/a.rs": [40]}))
        self.assertTrue(result.ok)
        self.assertIn("- Gate: PASS", text)
        self.assertIn("- Scope: changed files only (1 in scope)", text)

    def test_all_flag_widens_the_listing_only(self):
        result, text = self.run_check(_changes({"src/other.rs": [1]}), "--all")
        self.assertTrue(result.ok)
        self.assertIn("- Scope: whole repository", text)
        self.assertIn("src/a.rs:1-8", text)

    def test_no_base_passes_with_the_gate_skipped(self):
        result, text = self.run_check(NoBase("git is unavailable"))
        self.assertTrue(result.ok)
        self.assertIn("- Gate: SKIPPED (git is unavailable", text)


class JscpdFailureTests(unittest.TestCase):
    def run_check(self) -> healthcheck.CheckResult:
        args = healthcheck.build_parser().parse_args(["duplicates"])
        with mock.patch.object(healthcheck, "read_branch_changes") as changes:
            result = healthcheck.check_duplicates(args)
        changes.assert_not_called()
        return result

    def test_missing_npx(self):
        with mock.patch.object(healthcheck.shutil, "which", return_value=None):
            result = self.run_check()
        self.assertFalse(result.ok)
        self.assertIn("npx is not on PATH", result.message)
        self.assertIn("Install Node.js", result.message)

    def test_timeout(self):
        with mock.patch.object(
            healthcheck.shutil, "which", return_value="/usr/bin/npx"
        ), mock.patch.object(
            healthcheck.subprocess, "run", side_effect=subprocess.TimeoutExpired("npx", 120)
        ):
            result = self.run_check()
        self.assertFalse(result.ok)
        self.assertIn("timed out after 120s", result.message)
        self.assertIn("run the step again", result.message)

    def test_jscpd_error(self):
        failed = subprocess.CompletedProcess([], 2, stdout="", stderr="bad option")
        with mock.patch.object(
            healthcheck.shutil, "which", return_value="/usr/bin/npx"
        ), mock.patch.object(healthcheck.subprocess, "run", return_value=failed):
            result = self.run_check()
        self.assertFalse(result.ok)
        self.assertIn("exited with code 2: bad option", result.message)
        self.assertIn("--version", result.message)


class JscpdScopeTests(unittest.TestCase):
    def test_the_scan_skips_the_worktrees_link(self):
        # jscpd follows symlinks, so a worktree under `worktrees/` would show as clones of the checkout.
        done = subprocess.CompletedProcess([], 0, stdout="", stderr="")
        with mock.patch.object(
            healthcheck.shutil, "which", return_value="/usr/bin/npx"
        ), mock.patch.object(healthcheck.subprocess, "run", return_value=done) as run:
            healthcheck.run_jscpd(Path(tempfile.gettempdir()) / "jscpd-report.json")
        cmd = run.call_args.args[0]
        ignored = cmd[cmd.index("--ignore") + 1].split(",")
        self.assertIn("worktrees", ignored)


class ParserTests(unittest.TestCase):
    def test_defaults(self):
        args = healthcheck.build_parser().parse_args(["duplicates"])
        self.assertFalse(args.all)
        self.assertIsNone(args.ref)

    def test_all_and_ref_flags(self):
        args = healthcheck.build_parser().parse_args(["duplicates", "--all", "--ref", "develop"])
        self.assertTrue(args.all)
        self.assertEqual(args.ref, "develop")


if __name__ == "__main__":
    unittest.main()
