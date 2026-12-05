"""Unit tests for scripts/mutation.py: the caller's changes, the mutant selection and the start refusal."""

from __future__ import annotations

import os
import re
import shutil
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


GIT_IDENTITY = {
    "GIT_AUTHOR_NAME": "t",
    "GIT_AUTHOR_EMAIL": "t@t",
    "GIT_COMMITTER_NAME": "t",
    "GIT_COMMITTER_EMAIL": "t@t",
}


class GitRepoTestCase(unittest.TestCase):
    def setUp(self):
        patcher = mock.patch.dict(os.environ, GIT_IDENTITY)
        patcher.start()
        self.addCleanup(patcher.stop)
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
        return subprocess.run(["git", *args], cwd=self.repo, check=True, capture_output=True, text=True).stdout

    def write(self, path: str, text: str) -> None:
        (self.repo / path).parent.mkdir(parents=True, exist_ok=True)
        (self.repo / path).write_text(text)

    def commit(self, message: str) -> None:
        self.git("add", "-A")
        self.git("commit", "--quiet", "-m", message)


class SnapshotCommitTests(GitRepoTestCase):
    def setUp(self):
        super().setUp()
        self.write(".gitignore", "target/\n")
        self.commit("ignore target")

    def head(self) -> str:
        return self.git("rev-parse", "HEAD").strip()

    def files_of(self, commit: str) -> list[str]:
        return self.git("ls-tree", "-r", "--name-only", commit).split()

    def caller_state(self) -> tuple[str, str, str, str]:
        return (
            self.git("status", "--porcelain", "--untracked-files=all"),
            self.head(),
            self.git("diff", "--cached"),
            self.git("for-each-ref"),
        )

    def test_the_snapshot_holds_every_kind_of_change_but_a_deleted_or_ignored_file(self):
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        self.write("src/deep/new/fresh.rs", "fn fresh() {}\n")
        self.write("tests/http.rs", "// edited\n")
        self.write("target/debug/junk", "ignored\n")
        (self.repo / "src/gone.rs").unlink()
        snapshot = mutation.snapshot_commit(self.repo)
        self.assertEqual(snapshot.parent, self.head())
        self.assertEqual(self.git("rev-parse", f"{snapshot.commit}^").strip(), self.head())
        self.assertEqual(
            self.files_of(snapshot.commit),
            [".gitignore", "src/committed.rs", "src/deep/new/fresh.rs", "src/edited.rs", "src/kept.rs", "tests/http.rs"],
        )
        self.assertEqual(self.git("show", f"{snapshot.commit}:src/edited.rs"), "fn edited() -> u32 { 2 }\n")
        self.assertEqual(self.git("show", f"{snapshot.commit}:tests/http.rs"), "// edited\n")

    def test_the_snapshot_holds_an_edit_of_the_same_size_in_the_second_of_the_last_index_write(self):
        # An edit in the same second as the index write has the same stat. `os.utime` cannot set the
        # ctime, so git compares only the size and the whole-second mtime here.
        self.git("config", "core.trustctime", "false")
        self.git("config", "core.checkStat", "minimal")
        committed = self.repo / "src/edited.rs"
        index = self.repo / ".git/index"
        stamp = int(committed.stat().st_mtime) - 100
        os.utime(committed, (stamp, stamp))
        self.git("update-index", "--refresh")  # an index entry that is not racy: its mtime is older than the index
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        os.utime(committed, (stamp, stamp))
        os.utime(index, (stamp, stamp))  # the index was written in the second of the edit
        snapshot = mutation.snapshot_commit(self.repo)
        self.assertEqual(self.git("show", f"{snapshot.commit}:src/edited.rs"), "fn edited() -> u32 { 2 }\n")

    def test_the_caller_keeps_its_head_index_refs_and_files(self):
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        self.write("src/staged.rs", "fn staged() {}\n")
        self.git("add", "src/staged.rs")
        self.write("new/untracked.rs", "fn u() {}\n")
        (self.repo / "src/gone.rs").unlink()
        before = self.caller_state()
        mutation.snapshot_commit(self.repo)
        self.assertEqual(self.caller_state(), before)
        self.assertEqual(self.git("diff", "--cached", "--name-only").split(), ["src/staged.rs"])
        self.assertTrue((self.repo / "new/untracked.rs").is_file())

    def test_the_snapshot_removes_its_temporary_index_even_when_git_fails(self):
        made: list[str] = []
        real_mkdtemp = tempfile.mkdtemp
        real_git = mutation.git

        def record_mkdtemp(**kwargs) -> str:
            made.append(real_mkdtemp(**kwargs))
            return made[-1]

        def git_that_cannot_add(cwd, *args, **kwargs):
            if args[0] == "add":
                raise mutation.MutationError("add failed")
            return real_git(cwd, *args, **kwargs)

        self.write("src/new.rs", "fn n() {}\n")
        with mock.patch.object(mutation.tempfile, "mkdtemp", record_mkdtemp), \
                mock.patch.object(mutation, "git", git_that_cannot_add), \
                self.assertRaises(mutation.MutationError):
            mutation.snapshot_commit(self.repo)
        self.assertEqual(len(made), 1)
        self.assertFalse(Path(made[0]).exists())

    def test_a_clean_tree_gives_head_as_commit_and_parent(self):
        self.assertEqual(mutation.snapshot_commit(self.repo), mutation.Snapshot(self.head(), self.head()))

    def test_a_dirty_tree_snapshots_with_no_git_identity_configured(self):
        self.write("src/new.rs", "fn n() {}\n")
        home = tempfile.TemporaryDirectory()
        self.addCleanup(home.cleanup)
        no_identity = {key: value for key, value in os.environ.items() if key not in GIT_IDENTITY}
        no_identity.update(
            HOME=home.name,
            XDG_CONFIG_HOME=home.name,
            GIT_CONFIG_NOSYSTEM="1",
            GIT_CONFIG_COUNT="1",
            GIT_CONFIG_KEY_0="user.useConfigOnly",
            GIT_CONFIG_VALUE_0="true",
        )
        with mock.patch.dict(os.environ, no_identity, clear=True):
            snapshot = mutation.snapshot_commit(self.repo)
            author = self.git("log", "-1", "--format=%an <%ae> / %cn <%ce>", snapshot.commit).strip()
        self.assertEqual(author, "chronicler-mutants <chronicler-mutants@localhost> / chronicler-mutants <chronicler-mutants@localhost>")

    def test_unmerged_files_are_refused(self):
        self.git("checkout", "--quiet", "-b", "other", "main")
        self.write("src/edited.rs", "fn edited() -> u32 { 3 }\n")
        self.commit("other edit")
        self.git("checkout", "--quiet", "effort")
        self.write("src/edited.rs", "fn edited() -> u32 { 4 }\n")
        self.commit("effort edit")
        subprocess.run(["git", "merge", "other"], cwd=self.repo, capture_output=True, text=True)
        self.assertTrue(self.git("ls-files", "-u").strip())
        with self.assertRaisesRegex(mutation.MutationError, "unmerged files; finish the merge first"):
            mutation.snapshot_commit(self.repo)


class CallerChangesTests(GitRepoTestCase):
    def snapshot(self) -> str:
        return mutation.snapshot_commit(self.repo).commit

    def test_a_tree_with_only_committed_work_counts_its_committed_files(self):
        head = self.git("rev-parse", "HEAD").strip()
        changes = mutation.read_caller_changes(self.repo, "main", head)
        self.assertEqual(changes.since_base, ["src/committed.rs"])
        self.assertEqual(changes.merge_base, self.git("rev-parse", "main").strip())

    def test_an_untracked_or_deleted_src_file_of_the_snapshot_counts_with_no_special_case(self):
        self.write("src/new.rs", "fn new() -> u32 { 3 }\n")
        (self.repo / "src/gone.rs").unlink()
        self.write("tests/http.rs", "// edited\n")
        self.write("notes.md", "outside src\n")
        changes = mutation.read_caller_changes(self.repo, "main", self.snapshot())
        self.assertEqual(changes.since_base, ["src/committed.rs", "src/gone.rs", "src/new.rs"])

    def test_the_diff_holds_an_untracked_src_file_as_new_and_nothing_outside_src(self):
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        self.write("src/deep/new/fresh.rs", "fn fresh() {}\n")
        self.write("tests/http.rs", "// edited\n")
        diff = mutation.read_caller_changes(self.repo, "main", self.snapshot()).diff
        self.assertIn("+++ b/src/committed.rs", diff)
        self.assertIn("+fn edited() -> u32 { 2 }", diff)
        self.assertIn("new file mode", diff)
        self.assertIn("+++ b/src/deep/new/fresh.rs", diff)
        self.assertNotIn("tests/http.rs", diff)

    def test_another_base_ref_counts_from_its_merge_base(self):
        self.git("tag", "later")
        self.write("src/after.rs", "fn after() {}\n")
        self.commit("after the tag")
        head = self.git("rev-parse", "HEAD").strip()
        changes = mutation.read_caller_changes(self.repo, "later", head)
        self.assertEqual(changes.since_base, ["src/after.rs"])


def listed(name: str, function: str | None) -> Mutant:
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
        with mock.patch.object(mutation, "list_mutants", return_value=[]) as lister:
            selection = mutation.select_mutants(CONFIG, Path("/w"), [], ["Keep::it"], None)
        self.assertEqual(selection.args, mutation.function_args(["Keep::it"]))
        self.assertEqual(lister.call_count, 1)
        self.assertEqual(selection.touched_functions, [])

    def test_a_changed_run_selects_the_touched_functions_and_no_filter(self):
        touched = [listed("src/a.rs:3:5: replace keep -> bool with true", "keep")]
        with mock.patch.object(mutation, "list_mutants", return_value=touched):
            selection = mutation.select_mutants(CONFIG, Path("/w"), [], [], Path("/diff"))
        self.assertEqual(selection.touched_functions, ["src/a.rs: keep"])
        self.assertEqual(selection.args, mutation.changed_function_args(touched))

    def test_the_list_names_the_filter_of_a_full_run_not_changed_functions(self):
        lines: list[str] = []
        mutation._print_list(lines.append, "commit aaaaaaaa", ["Keep::it", "drop"], [], [])
        self.assertIn("Function filter: Keep::it, drop", lines)
        self.assertFalse(any("Changed functions" in line for line in lines))

    def test_the_list_starts_with_the_commit_label(self):
        lines: list[str] = []
        record = run_record(snapshot_parent="c" * 40)
        mutation._print_list(lines.append, record.commit_label(8), [], [], [])
        self.assertEqual(lines[0], "commit aaaaaaaa (snapshot of the working tree on cccccccc)")

    def test_the_list_counts_the_changed_functions_of_a_changed_run(self):
        lines: list[str] = []
        mutation._print_list(lines.append, "commit aaaaaaaa", [], ["src/a.rs: keep"], [])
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


class StartListTests(GitRepoTestCase):
    """``--list`` must work while a run is live, and must leave the run's lock, worktree and folders alone."""

    MUTANT = "src/edited.rs:1:25: replace edited -> u32 with 0"

    def setUp(self):
        super().setUp()
        self.write("src/edited.rs", "fn edited() -> u32 { 2 }\n")
        scratch = tempfile.TemporaryDirectory()
        self.addCleanup(scratch.cleanup)
        self.root = Path(scratch.name) / "root"
        env = mock.patch.dict(os.environ, {"CHRONICLER_MUTANTS_ROOT": str(self.root)})
        env.start()
        self.addCleanup(env.stop)
        self.addCleanup(shutil.rmtree, mutation.worktree_path(self.repo).parent, ignore_errors=True)
        self.run_worktree = mutation.worktree_path(self.repo)
        self.listed_in: list[tuple[Path, str]] = []

    def hold_run_lock(self) -> None:
        fd = mutation_worktree.take_run_lock(self.run_worktree)
        self.addCleanup(os.close, fd)
        mutation_worktree.name_lock_holder(fd, self.root / "runs" / "live")

    def list_while(self, argv: list[str]) -> tuple[int, list[str]]:
        def fake_list(worktree: Path, _cmd: list[str]) -> list[Mutant]:
            head = subprocess.run(["git", "rev-parse", "HEAD"], cwd=worktree, capture_output=True, text=True).stdout.strip()
            self.listed_in.append((worktree, head))
            return [listed(self.MUTANT, "edited")]

        echoed: list[str] = []
        with mock.patch.object(mutation, "list_mutants", fake_list):
            rc = mutation.start(mutation.parse_args(argv), self.repo, {}, echo=echoed.append)
        return rc, echoed

    def test_a_list_succeeds_while_a_run_holds_the_run_lock(self):
        self.hold_run_lock()
        rc, echoed = self.list_while(["start", "--list"])
        self.assertEqual(rc, 0)
        self.assertIn(f"  {self.MUTANT}", echoed)
        self.assertEqual(echoed[-1], "1 mutants")

    def test_a_list_leaves_the_run_lock_and_the_run_worktree_untouched(self):
        self.hold_run_lock()
        rc, _echoed = self.list_while(["start", "--list"])
        self.assertEqual(rc, 0)
        self.assertEqual(mutation_worktree.live_run_dir(self.run_worktree), self.root / "runs" / "live")
        self.assertFalse(self.run_worktree.exists())
        self.assertNotIn(self.run_worktree, [worktree for worktree, _head in self.listed_in])

    def test_a_list_leaves_no_run_folder(self):
        self.list_while(["start", "--list"])
        self.assertFalse(self.root.exists())

    def test_a_list_reads_the_snapshot_commit_in_the_listing_worktree(self):
        self.list_while(["start", "--list"])
        listing = mutation_worktree.listing_worktree_path(self.repo)
        self.assertEqual({worktree for worktree, _head in self.listed_in}, {listing})
        snapshot_tree = self.git("show", f"{self.listed_in[0][1]}:src/edited.rs")
        self.assertEqual(snapshot_tree, "fn edited() -> u32 { 2 }\n")
        self.assertNotEqual(listing, self.run_worktree)

    def test_a_list_releases_its_lock_and_its_worktree_lock_when_it_ends(self):
        self.list_while(["start", "--list"])
        listing = mutation_worktree.listing_worktree_path(self.repo)
        self.assertFalse(mutation_worktree.run_is_live(listing))
        self.assertNotIn("locked", self.git("worktree", "list", "--porcelain").split(str(listing))[1])

    def test_a_second_list_at_the_same_moment_is_refused_and_lists_nothing(self):
        fd = mutation_worktree.take_run_lock(mutation_worktree.listing_worktree_path(self.repo))
        self.addCleanup(os.close, fd)
        rc, echoed = self.list_while(["start", "--list"])
        self.assertEqual(rc, 1)
        self.assertIn("Another `mutants start --list` is running", echoed[0])
        self.assertEqual(self.listed_in, [])

    def test_a_start_without_list_is_still_refused_while_a_run_is_live(self):
        self.hold_run_lock()
        rc, echoed = self.list_while(["start"])
        self.assertEqual((rc, self.listed_in), (1, []))
        self.assertIn("A mutation run is live", echoed[0])


class StartCommitTests(GitRepoTestCase):
    def commit_tested(self, argv: list[str]) -> str:
        args = mutation.parse_args(argv)
        taken = []
        self.addCleanup(shutil.rmtree, mutation.worktree_path(self.repo).parent, ignore_errors=True)

        def stop_at_prepare(_caller, _worktree, commit, *_rest):
            taken.append(commit)
            raise mutation.MutationError("stop here")

        with mock.patch.dict(os.environ, {"CHRONICLER_MUTANTS_ROOT": str(self.repo.parent / "root")}), \
                mock.patch.object(mutation, "prepare_worktree", stop_at_prepare), \
                self.assertRaises(mutation.MutationError):
            mutation.start(args, self.repo, {}, echo=lambda _m: None)
        return taken[0]

    def test_a_full_run_defaults_to_a_snapshot_of_the_working_tree(self):
        self.write("tests/http.rs", "// edited\n")
        commit = self.commit_tested(["start", "--all"])
        self.assertNotEqual(commit, self.git("rev-parse", "HEAD").strip())
        self.assertEqual(self.git("show", f"{commit}:tests/http.rs"), "// edited\n")

    def test_an_explicit_commit_pins_that_commit(self):
        self.write("tests/http.rs", "// edited\n")
        self.assertEqual(self.commit_tested(["start", "--all", "--commit", "main"]), self.git("rev-parse", "main").strip())

    def test_a_changed_run_tests_a_snapshot_that_holds_an_untracked_src_file(self):
        self.write("src/deep/new/fresh.rs", "fn fresh() {}\n")
        commit = self.commit_tested(["start"])
        self.assertIn("src/deep/new/fresh.rs", self.git("ls-tree", "-r", "--name-only", commit))


class ParseArgsTests(unittest.TestCase):
    def test_the_changed_form_is_the_default(self):
        args = mutation.parse_args(["start"])
        self.assertEqual((args.all, args.base, args.commit), (False, "HEAD", None))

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
