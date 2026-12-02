"""Unit tests for scripts/mutation.py: the caller's changes, the mutant selection and the start refusal."""

from __future__ import annotations

import os
import re
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import mutation  # noqa: E402
import mutation_runs  # noqa: E402
import mutation_worktree  # noqa: E402
from mutation_config import Mutant, parse_config  # noqa: E402

CONFIG = parse_config(
    """
    [[exclude]]
    file = "**/*_tests.rs"
    reason = "tests"
    [[exclude]]
    file = "src/test_support/**"
    reason = "test helpers"
    [[accepted]]
    file = "src/a.rs"
    function = "keep"
    mutation = "replace keep -> bool with true"
    reason = "equivalent: keep is always true here"
    """
)


class FileSelectionTests(unittest.TestCase):
    def test_production_files_are_rust_files_under_src_that_no_exclusion_names(self):
        paths = ["src/a.rs", "src/a_tests.rs", "src/test_support/x.rs", "tests/http.rs", "src/b.md", "build.py"]
        self.assertEqual(mutation.production_files(paths, CONFIG), ["src/a.rs"])


class GitRepoTestCase(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.repo = Path(tmp.name).resolve()
        self.git("init", "--quiet", "--initial-branch=main")
        self.write("src/kept.rs", "fn kept() {}\n")
        self.write("src/edited.rs", "fn edited() -> u32 { 1 }\n")
        self.write("src/gone.rs", "fn gone() {}\n")
        self.write("tests/http.rs", "")
        self.commit("base")
        self.git("checkout", "--quiet", "-b", "effort")
        self.write("src/committed.rs", "fn committed() -> bool { true }\n")
        self.commit("effort work")

    def git(self, *args: str) -> str:
        env = {**os.environ, "GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@t", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@t"}
        return subprocess.run(["git", *args], cwd=self.repo, env=env, check=True, capture_output=True, text=True).stdout

    def write(self, path: str, text: str) -> None:
        (self.repo / path).parent.mkdir(parents=True, exist_ok=True)
        (self.repo / path).write_text(text)

    def commit(self, message: str) -> None:
        self.git("add", "-A")
        self.git("commit", "--quiet", "-m", message)


class CallerChangesTests(GitRepoTestCase):
    def test_a_tree_with_only_committed_work_copies_nothing(self):
        changes = mutation.read_caller_changes(self.repo, "main")
        self.assertEqual(changes.since_base, ["src/committed.rs"])
        self.assertEqual((changes.uncommitted, changes.untracked, changes.deleted, changes.outside_src), ([], [], [], []))
        self.assertEqual(changes.head, self.git("rev-parse", "HEAD").strip())
        self.assertEqual(changes.merge_base, self.git("rev-parse", "main").strip())

    def test_uncommitted_untracked_and_deleted_files_under_src_are_told_apart(self):
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        self.write("src/new.rs", "fn new() -> u32 { 3 }\n")
        (self.repo / "src/gone.rs").unlink()
        self.write("tests/http.rs", "// edited\n")
        self.write("notes.md", "not a build input\n")
        changes = mutation.read_caller_changes(self.repo, "main")
        self.assertEqual(changes.since_base, ["src/committed.rs", "src/edited.rs", "src/gone.rs", "src/new.rs"])
        self.assertEqual(changes.uncommitted, ["src/edited.rs", "src/new.rs"])
        self.assertEqual(changes.untracked, ["src/new.rs"])
        self.assertEqual(changes.deleted, ["src/gone.rs"])
        self.assertEqual(changes.outside_src, ["tests/http.rs"])

    def test_the_diff_holds_tracked_changes_and_each_untracked_file_as_new(self):
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        self.write("src/new.rs", "fn new() -> u32 { 3 }\n")
        self.write("tests/http.rs", "// edited\n")
        merge_base = self.git("rev-parse", "main").strip()
        diff = mutation.changes_diff(self.repo, merge_base, ["src/new.rs"])
        self.assertIn("+++ b/src/committed.rs", diff)
        self.assertIn("+fn edited() -> u32 { 2 }", diff)
        self.assertIn("+++ b/src/new.rs", diff)
        self.assertNotIn("tests/http.rs", diff)

    def test_another_base_ref_counts_from_its_merge_base(self):
        self.git("tag", "later")
        self.write("src/after.rs", "fn after() {}\n")
        self.commit("after the tag")
        changes = mutation.read_caller_changes(self.repo, "later")
        self.assertEqual(changes.since_base, ["src/after.rs"])


def listed(name: str, function: str | None) -> Mutant:
    """One mutant as ``cargo-mutants --list --json`` prints it."""
    entry = {"name": name, "file": name.split(":")[0]}
    if function is not None:
        entry["function"] = {"function_name": function}
    return Mutant.from_cargo_mutants(entry)


FILE_MUTANTS = [
    "src/assembler.rs:10:9: replace LayerRenderer<'a>::cut_of -> ReservedCut with Default::default()",
    "src/assembler.rs:12:53: replace && with || in LayerRenderer<'a>::cut_of",
    "src/assembler.rs:17:56: replace / with % in LayerRenderer<'a>::cut_of",
    "src/assembler.rs:30:9: replace LayerRenderer<'a>::cut_of_all -> usize with 0",
    "src/assembler.rs:31:12: replace + with - in LayerRenderer<'a>::cut_with_reserve",
    "src/other.rs:17:56: replace / with % in LayerRenderer<'a>::cut_of",
]


class ChangedFunctionTests(unittest.TestCase):
    """A diff that touches line 12 of ``LayerRenderer<'a>::cut_of`` in assembler.rs."""

    def selected(self, touched: list[dict]) -> list[str]:
        args = mutation.changed_function_args(touched)
        patterns = [re.compile(args[i + 1]) for i, arg in enumerate(args) if arg == "--re"]
        files = [args[i + 1] for i, arg in enumerate(args) if arg == "--file"]
        return [
            name
            for name in FILE_MUTANTS
            if name.split(":")[0] in files and any(pattern.search(name) for pattern in patterns)
        ]

    def test_a_changed_line_selects_every_mutant_of_its_function_and_no_other(self):
        touched = [listed(FILE_MUTANTS[1], "LayerRenderer<'a>::cut_of")]
        self.assertEqual(self.selected(touched), FILE_MUTANTS[:3])

    def test_a_mutant_outside_any_function_is_kept_by_its_name(self):
        touched = [listed("src/assembler.rs:31:12: replace + with - in LayerRenderer<'a>::cut_with_reserve", None)]
        self.assertEqual(self.selected(touched), [FILE_MUTANTS[4]])


class FunctionArgsTests(unittest.TestCase):
    def test_a_named_function_selects_its_mutants_in_every_file_and_no_other(self):
        args = mutation.function_args(["LayerRenderer<'a>::cut_of"])
        patterns = [re.compile(args[i + 1]) for i, arg in enumerate(args) if arg == "--re"]
        names = FILE_MUTANTS
        selected = [name for name in names if any(pattern.search(name) for pattern in patterns)]
        self.assertEqual(selected, names[:3] + names[5:])


def run_record(**changes) -> mutation_runs.RunRecord:
    fields = dict(
        run_id="20261129-120000-all", form=mutation_runs.FORM_ALL, commit="a" * 40, caller="/c",
        worktree="/w", target="/t", started="2026-11-29T12:00:00+0000",
    )
    return mutation_runs.RunRecord(**{**fields, **changes})


class RunRecordFieldTests(unittest.TestCase):
    def test_a_full_run_selects_by_its_filter_and_leaves_the_changed_functions_empty(self):
        record = run_record(function_filter=["Keep::it"])
        with mock.patch.object(mutation, "list_mutants", return_value=[]) as lister:
            selection = mutation.select_mutants(CONFIG, Path("/w"), record, None)
        self.assertEqual(selection.args, mutation.function_args(["Keep::it"]))
        self.assertEqual(lister.call_count, 1)
        self.assertEqual(record.functions, [])

    def test_a_changed_run_records_the_touched_functions_and_no_filter(self):
        record = run_record(form=mutation_runs.FORM_CHANGED)
        touched = [listed("src/a.rs:3:5: replace keep -> bool with true", "keep")]
        with mock.patch.object(mutation, "list_mutants", return_value=touched):
            mutation.select_mutants(CONFIG, Path("/w"), record, Path("/diff"))
        self.assertEqual((record.functions, record.function_filter), (["src/a.rs: keep"], []))

    def test_the_list_names_the_filter_of_a_full_run_not_changed_functions(self):
        lines: list[str] = []
        mutation._print_list(lines.append, run_record(function_filter=["Keep::it", "drop"]), [])
        self.assertIn("Function filter: Keep::it, drop", lines)
        self.assertFalse(any("Changed functions" in line for line in lines))

    def test_the_list_counts_the_changed_functions_of_a_changed_run(self):
        lines: list[str] = []
        mutation._print_list(lines.append, run_record(functions=["src/a.rs: keep"]), [])
        self.assertIn("Changed functions: 1", lines)
        self.assertFalse(any("Function filter" in line for line in lines))


class CommandTests(unittest.TestCase):
    def test_a_test_run_is_in_place_serial_and_slot_safe(self):
        cmd = mutation.cargo_mutants_command(CONFIG, ["--file", "src/a.rs", "--re", "^x$"], Path("/r"))
        joined = " ".join(cmd)
        for part in (
            "--no-config --exclude **/*_tests.rs",
            "--file src/a.rs --re ^x$",
            "--in-place --test-tool nextest --no-shuffle",
            "--cargo-arg --lib --cargo-arg --test=storage",
            "--timeout 1800",
            "--output /r -- --fail-fast",
        ):
            self.assertIn(part, joined)
        self.assertNotIn("--jobs", cmd)

    def test_a_list_writes_nothing(self):
        cmd = mutation.cargo_mutants_command(CONFIG, [], None)
        self.assertEqual(cmd[-2:], ["--list", "--json"])
        self.assertNotIn("--in-place", cmd)
        self.assertNotIn("--output", cmd)


class ListMutantsTests(unittest.TestCase):
    def listing(self, stdout: str) -> list[Mutant]:
        done = subprocess.CompletedProcess([], 0, stdout=stdout, stderr=" INFO No mutants to filter\n")
        with mock.patch.object(mutation.subprocess, "run", return_value=done):
            return mutation.list_mutants(Path("/w"), ["cargo-mutants"])

    def test_a_selection_that_matches_nothing_lists_no_mutant(self):
        self.assertEqual(self.listing(""), [])

    def test_a_listing_gives_each_mutant_with_its_function(self):
        name = "src/a.rs:3:5: replace keep -> bool with true"
        mutants = self.listing(f'[{{"name": "{name}", "file": "src/a.rs", "function": {{"function_name": "keep"}}}}]')
        self.assertEqual([(m.name, m.function, m.line) for m in mutants], [(name, "keep", 3)])


class StartRefusalTests(GitRepoTestCase):
    """Two callers with different results folders share the one ``mutants`` worktree."""

    def test_a_second_start_with_another_results_root_is_refused(self):
        worktree = mutation.worktree_path(self.repo)
        first_run = mutation_worktree.take_run_lock(worktree)
        self.addCleanup(os.close, first_run)
        mutation_worktree.name_lock_holder(first_run, self.repo.parent / "root-a" / "runs" / "first")
        root_b = self.repo.parent / "root-b"
        echoed = []
        args = mutation.parse_args(["start", "--all"])
        with mock.patch.dict(os.environ, {"CHRONICLER_MUTANTS_ROOT": str(root_b)}):
            rc = mutation.start(args, self.repo, {}, echo=echoed.append)
        self.assertEqual(rc, 1)
        self.assertIn("A mutation run is live", echoed[0])
        self.assertFalse(root_b.exists())
        self.assertEqual(mutation_worktree.live_run_dir(worktree), self.repo.parent / "root-a" / "runs" / "first")


class ParseArgsTests(unittest.TestCase):
    def test_the_changed_form_is_the_default(self):
        args = mutation.parse_args(["start"])
        self.assertEqual((args.all, args.base, args.commit), (False, "HEAD", "HEAD"))

    def test_base_needs_the_changed_form_and_commit_needs_all(self):
        for argv in (["start", "--all", "--base", "x"], ["start", "--commit", "abc"]):
            with self.subTest(argv=argv), self.assertRaises(SystemExit), mock.patch("sys.stderr"):
                mutation.parse_args(argv)

    def test_function_needs_all(self):
        with self.assertRaises(SystemExit), mock.patch("sys.stderr"):
            mutation.parse_args(["start", "--function", "f"])
        self.assertEqual(mutation.parse_args(["start", "--all", "--function", "f"]).function, ["f"])


if __name__ == "__main__":
    unittest.main()
