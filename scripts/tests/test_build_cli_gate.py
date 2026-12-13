"""Unit tests for build.py's gate plan and the run of a plan."""

from __future__ import annotations

import os
import re
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT))
sys.path.insert(0, str(Path(__file__).resolve().parent))

import build  # noqa: E402
from build_cli_support import gate_args, make_ctx  # noqa: E402


_REGENERATE_DOC_LABELS = ("Regenerating http_routes.md...",)
_CHECK_DOC_LABELS = ("Checking http_routes.md freshness...",)


def labels(plan):
    return [step.label for step in plan]


class GatePlanTests(unittest.TestCase):
    def setUp(self):
        patcher = mock.patch.object(build, "_changed_files", return_value=None)
        patcher.start()
        self.addCleanup(patcher.stop)

    def plan(self, **overrides):
        return build._plan(gate_args(**overrides))

    def by_label(self, **overrides):
        return {step.label: step for step in self.plan(**overrides)}

    def test_full_gate_has_19_steps_and_starts_with_the_housekeeping(self):
        plan = self.plan()
        self.assertEqual(len(plan), 19)
        self.assertEqual(
            labels(plan)[:3],
            [
                "Linking the worktrees folder...",
                "Removing safe worktrees and pruning stale target dirs...",
                "Formatting...",
            ],
        )

    def test_only_housekeeping_is_report_only(self):
        report_only = [step.label for step in self.plan() if step.report_only]
        self.assertEqual(
            report_only,
            [
                "Linking the worktrees folder...",
                "Removing safe worktrees and pruning stale target dirs...",
            ],
        )
        self.assertFalse(any(s.check for s in self.plan() if s.report_only))

    def test_only_the_test_tiers_let_the_gate_go_on_after_a_failure(self):
        keep_going = [step.label for step in self.plan() if not step.check and not step.report_only]
        self.assertEqual(keep_going, ["Running integration tests...", "Running browser tests..."])

    def test_gate_splits_browser_from_integration(self):
        by_label = self.by_label()
        integration = by_label["Running integration tests..."].cmd
        self.assertIn("--lib", integration)
        for target in ("http", "storage", "bootstrap"):
            self.assertIn(f"--test {target}", integration)
        for excluded in ("browser", "architecture", "guardrails", "llm"):
            self.assertNotIn(f"--test {excluded}", integration)
        browser = by_label["Running browser tests..."].cmd
        self.assertIn("--test browser", browser)
        self.assertNotIn("--lib", browser)

    def test_include_llm_adds_llm_target_and_profile_to_integration(self):
        by_label = self.by_label(include_llm=True)
        integration = by_label["Running integration tests..."].cmd
        self.assertIn("--test llm", integration)
        self.assertIn("--profile llm", integration)
        self.assertIn("--run-ignored all", integration)

    def test_every_cargo_toml_test_binary_belongs_to_a_build_tier(self):
        import tomllib

        cargo = tomllib.loads((REPO_ROOT / "Cargo.toml").read_text(encoding="utf-8"))
        cargo_tests = {entry["name"] for entry in cargo["test"]}
        self.assertEqual(set(build.TIER_TEST_TARGETS), {"guardrails", "integration", "browser", "llm"})
        all_tiered = [target for targets in build.TIER_TEST_TARGETS.values() for target in targets]
        self.assertEqual(len(all_tiered), len(set(all_tiered)), "duplicate tier target")
        self.assertEqual(set(all_tiered), cargo_tests)

        include_llm_cmd = self.by_label(include_llm=True)["Running integration tests..."].cmd
        tier_cmds = {
            "guardrails": build.REGISTRY["guardrails"].cmd,
            "integration": build.REGISTRY["integration"].cmd,
            "browser": build.REGISTRY["browser"].cmd,
            "llm": include_llm_cmd,
        }
        for tier, targets in build.TIER_TEST_TARGETS.items():
            for target in targets:
                self.assertIn(f"--test {target}", tier_cmds[tier], tier)

    def test_no_browser_drops_only_the_browser_tier(self):
        plan = self.plan(no_browser=True)
        self.assertNotIn("Running browser tests...", labels(plan))
        self.assertIn("Running integration tests...", labels(plan))
        self.assertEqual(len(plan), 18)

    def test_no_fmt_prunes_fmt_only(self):
        plan = self.plan(no_fmt=True)
        self.assertNotIn("Formatting...", labels(plan))
        self.assertIn("Linking the worktrees folder...", labels(plan))
        self.assertEqual(len(plan), 18)

    def test_fmt_regenerates_the_generated_doc(self):
        self.assert_doc_steps(self.plan(), present=_REGENERATE_DOC_LABELS, absent=_CHECK_DOC_LABELS)

    def test_no_fmt_checks_the_generated_doc(self):
        self.assert_doc_steps(
            self.plan(no_fmt=True), present=_CHECK_DOC_LABELS, absent=_REGENERATE_DOC_LABELS
        )

    def assert_doc_steps(self, plan, *, present, absent):
        order = labels(plan)
        for label in present:
            self.assertIn(label, order)
            self.assertLess(order.index(label), order.index("Validating markdown docs..."))
        for label in absent:
            self.assertNotIn(label, order)

    def test_coverage_mode_swaps_test_and_report_steps(self):
        by_label = self.by_label(coverage=True)
        self.assertIn("Generating coverage report...", by_label)
        self.assertNotIn("Skipping coverage report (use --coverage to enable)", by_label)
        cov = by_label["Running integration tests with coverage..."].cmd
        self.assertIn("-E 'not binary(browser)'", cov)
        self.assertNotIn("binary(architecture)", cov)  # coverage keeps the full non-browser filter
        self.assertIn("Running browser tests with coverage...", by_label)

    def test_only_the_browser_half_of_coverage_takes_the_browser_slot(self):
        by_label = self.by_label(coverage=True)
        self.assertTrue(by_label["Running browser tests with coverage..."].browser_run_declared)
        self.assertFalse(by_label["Running integration tests with coverage..."].browser_run_declared)

    def test_guardrails_run_before_the_tests(self):
        order = labels(self.plan())
        self.assertLess(
            order.index("Running guardrail tests..."), order.index("Running integration tests...")
        )

    def test_timings_name_the_label_and_set_the_flag(self):
        tiers = [s for s in self.plan(test_timings=True) if s.timings]
        self.assertEqual(
            labels(tiers),
            [
                "Running integration tests and timings...",
                "Running browser tests and timings...",
            ],
        )

    def test_a_whole_tier_names_its_journal_column(self):
        tiers = {s.label: s.tier for s in self.plan() if s.tier}
        self.assertEqual(
            tiers,
            {
                "Running guardrail tests...": "guardrails",
                "Running integration tests...": "integration",
                "Running browser tests...": "browser",
            },
        )

    def test_other_test_sets_name_no_column(self):
        """Coverage and the LLM tests select another set, so the size would mislead."""
        coverage = [s.tier for s in self.plan(coverage=True) if s.timings is False and s.profile]
        self.assertEqual(coverage, ["guardrails", None, None])
        llm = {s.label: s.tier for s in self.plan(include_llm=True) if s.profile}
        self.assertIsNone(llm["Running integration tests..."])
        self.assertEqual(llm["Running browser tests..."], "browser")

    def test_a_nextest_step_names_the_profile_of_its_report(self):
        profiles = {s.label: s.profile for s in self.plan(include_llm=True) if s.profile}
        self.assertEqual(profiles["Running integration tests..."], "llm")
        self.assertEqual(profiles["Running browser tests..."], "default")
        self.assertEqual(profiles["Running guardrail tests..."], "default")
        self.assertEqual({s.profile for s in self.plan() if s.profile}, {"default"})
        self.assertEqual({s.profile for s in self.plan() if "tests" not in s.label}, {""})

    def test_the_fmt_steps_are_read_as_rustfmt_output(self):
        self.assertEqual(
            [s.output for s in self.plan() if s.label == "Formatting..."], [build.OUTPUT_RUSTFMT]
        )
        check = build._plan(build.parse_args(["clippy"]))[0]
        self.assertEqual(check.output, build.OUTPUT_RUSTFMT_CHECK)

    def test_llm_note_follows_the_first_tier_only_without_include_llm(self):
        for overrides, expect_note in (({}, True), ({"include_llm": True}, False), ({"coverage": True}, False)):
            with self.subTest(overrides=overrides):
                notes = [s for s in self.plan(**overrides) if s.after]
                self.assertEqual(len(notes), 1 if expect_note else 0)
                if expect_note:
                    self.assertIn("LLM tests were skipped", notes[0].after)
                    self.assertTrue(notes[0].label.startswith("Running integration"))

    def test_gate_skips_py_and_pi_tests_when_unrelated_or_no_files_changed(self):
        for changed in (set(), {"src/main.rs", "docs/index.md", "scripts_other/foo.py", ".pi_bak/x"}):
            with self.subTest(changed=changed), mock.patch.object(
                build, "_changed_files", return_value=changed
            ):
                for overrides in ({}, {"no_browser": True}, {"coverage": True}):
                    plan = self.plan(**overrides)
                    py_step = next(s for s in plan if "Python tests" in s.label)
                    pi_step = next(s for s in plan if "pi extension tests" in s.label)
                    self.assertEqual(py_step.cmd, "")
                    self.assertIsNone(py_step.action)
                    self.assertIn("no build.py or scripts/ changes", py_step.label)
                    self.assertEqual(pi_step.cmd, "")
                    self.assertIsNone(pi_step.action)
                    self.assertIn("no .pi/ changes", pi_step.label)

    def test_gate_runs_py_tests_when_build_py_or_scripts_changed(self):
        for path in ("build.py", "scripts/check_docs.py", "scripts/", "scripts"):
            with self.subTest(path=path), mock.patch.object(
                build, "_changed_files", return_value={path}
            ):
                by_label = self.by_label()
                self.assertIn("Running Python tests...", by_label)
                self.assertEqual(by_label["Running Python tests..."].cmd, build.REGISTRY["py-tests"].cmd)
                self.assertNotIn("Running pi extension tests...", by_label)

    def test_gate_runs_pi_tests_when_dot_pi_changed(self):
        for path in (".pi/extensions/mrn/index.test.ts", ".pi/", ".pi"):
            with self.subTest(path=path), mock.patch.object(
                build, "_changed_files", return_value={path}
            ):
                by_label = self.by_label()
                self.assertIn("Running pi extension tests...", by_label)
                self.assertEqual(
                    by_label["Running pi extension tests..."].cmd, build.REGISTRY["pi-tests"].cmd
                )
                self.assertNotIn("Running Python tests...", by_label)

    def test_gate_runs_both_tooling_suites_when_changed_files_is_unknown(self):
        with mock.patch.object(build, "_changed_files", return_value=None):
            by_label = self.by_label()
        self.assertIn("Running Python tests...", by_label)
        self.assertIn("Running pi extension tests...", by_label)

    def test_direct_py_tests_and_pi_tests_run_unconditionally(self):
        with mock.patch.object(build, "_changed_files", side_effect=AssertionError("must not check git")):
            (py_step,) = build._plan(build.parse_args(["py-tests"]))
            (pi_step,) = build._plan(build.parse_args(["pi-tests"]))
        self.assertEqual(py_step.cmd, build.REGISTRY["py-tests"].cmd)
        self.assertEqual(pi_step.cmd, build.REGISTRY["pi-tests"].cmd)


def fake_result(step, rc=0):
    return build.StepResult(step.label, rc=rc, report_only=step.report_only)


class RunPlanTests(unittest.TestCase):
    def setUp(self):
        patcher = mock.patch.object(build, "_changed_files", return_value=None)
        patcher.start()
        self.addCleanup(patcher.stop)

    def run_plan(self, plan, failing=None):
        ctx = make_ctx(self)
        printed = []

        def fake_run(step, _ctx):
            rc = (failing or {}).get(step.label, 0)
            result = fake_result(step, rc)
            result.fatal = rc != 0 and step.check
            return result

        with mock.patch.object(build, "_run_step", side_effect=fake_run), mock.patch.object(
            build, "both_print", side_effect=lambda msg="": printed.append(msg)
        ):
            completed = build._run_plan(plan, ctx)
        return completed, ctx.results, printed

    def test_every_step_advances_the_counter_once_with_the_plan_length_as_total(self):
        plan = build._plan(gate_args())
        completed, results, printed = self.run_plan(plan)
        progress = [msg for msg in printed if re.match(r"^\[\d+/\d+\]", msg)]
        self.assertTrue(completed)
        self.assertEqual(len(progress), len(plan))
        self.assertEqual({msg.split("]")[0].split("/")[1] for msg in progress}, {str(len(plan))})
        # The skip note is counted but has no result.
        self.assertEqual(len(results), len(plan) - 1)

    def test_a_fatal_failure_stops_the_run(self):
        plan = build._plan(gate_args())
        completed, results, _ = self.run_plan(plan, failing={"Running clippy...": 101})
        self.assertFalse(completed)
        self.assertEqual(results[-1].label, "Running clippy...")
        self.assertTrue(results[-1].fatal)

    def test_a_failing_test_tier_lets_the_gate_go_on(self):
        plan = build._plan(gate_args())
        completed, results, _ = self.run_plan(
            plan, failing={"Running integration tests...": 100}
        )
        self.assertTrue(completed)
        self.assertEqual(results[-1].label, "Running browser tests...")
        self.assertEqual(build._exit_code(results), 1)

    def test_a_failing_guardrails_step_fails_the_gate_before_the_suite(self):
        plan = build._plan(gate_args())
        completed, results, _ = self.run_plan(plan, failing={"Running guardrail tests...": 100})
        self.assertFalse(completed)
        self.assertNotIn("Running integration tests...", [r.label for r in results])
        self.assertEqual(build._exit_code(results), 100)

    def test_step_notes_print_around_the_step(self):
        plan = [build.Step("Tests", "cargo nextest run", before="BEFORE", after="AFTER", check=False)]
        _, _, printed = self.run_plan(plan)
        self.assertEqual(printed, ["[1/1] Tests", "BEFORE", "AFTER"])

    def test_skipped_tooling_tests_log_why_without_recording_step_results(self):
        with mock.patch.object(build, "_changed_files", return_value={"src/main.rs"}):
            plan = build._plan(gate_args(no_browser=True))
        completed, results, printed = self.run_plan(plan)
        self.assertTrue(completed)
        self.assertEqual(len(results), len(plan) - 3)
        self.assertTrue(
            any("Skipping Python tests (no build.py or scripts/ changes" in line for line in printed)
        )
        self.assertTrue(
            any("Skipping pi extension tests (no .pi/ changes" in line for line in printed)
        )


class ChangedFilesTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.repo = self.root / "repo"
        self.repo.mkdir()
        self._git("init", "-q", "-b", "main")
        for key, value in (("user.name", "t"), ("user.email", "t@t"), ("commit.gpgsign", "false")):
            self._git("config", key, value)
        (self.repo / "build.py").write_text("# build\n", encoding="utf-8")
        (self.repo / "scripts").mkdir()
        (self.repo / "scripts" / "tool.py").write_text("# tool\n", encoding="utf-8")
        (self.repo / "src").mkdir()
        (self.repo / "src" / "main.rs").write_text("fn main() {}\n", encoding="utf-8")
        self._git("add", ".")
        self._git("commit", "-qm", "init")

    def _git(self, *args: str) -> str:
        return subprocess.run(
            ["git", *args], cwd=self.repo, check=True, capture_output=True, text=True
        ).stdout

    def test_clean_main_reports_no_changes(self):
        self.assertEqual(build._changed_files(self.repo), set())

    def test_uncommitted_modification_keeps_leading_status_space(self):
        (self.repo / "build.py").write_text("# modified\n", encoding="utf-8")
        self.assertEqual(build._changed_files(self.repo), {"build.py"})

    def test_untracked_dir_matches_prefix_rule(self):
        (self.repo / ".pi" / "extensions").mkdir(parents=True)
        (self.repo / ".pi" / "extensions" / "a.test.ts").write_text("// test\n", encoding="utf-8")
        changed = build._changed_files(self.repo)
        self.assertTrue(build._any_path_matches(changed, dirs=(".pi",)))
        self.assertFalse(build._any_path_matches(changed, exact=("build.py",), dirs=("scripts",)))

    def test_staged_rename_records_both_old_and_new_paths(self):
        self._git("mv", "scripts/tool.py", "moved.py")
        self.assertEqual(build._changed_files(self.repo), {"moved.py", "scripts/tool.py"})

    def test_porcelain_copy_records_both_paths(self):
        parsed = build._parse_porcelain_z("C  copy.py\0scripts/tool.py\0 M src/main.rs\0")
        self.assertEqual(parsed, {"copy.py", "scripts/tool.py", "src/main.rs"})

    def test_branch_commit_vs_main_is_included_even_with_clean_worktree(self):
        self._git("checkout", "-qb", "feat")
        (self.repo / "scripts" / "tool.py").write_text("# branch edit\n", encoding="utf-8")
        self._git("commit", "-qam", "edit script")
        self.assertEqual(build._changed_files(self.repo), {"scripts/tool.py"})

    def test_branch_rename_out_of_scripts_still_reports_old_path(self):
        self._git("checkout", "-qb", "rename-feat")
        self._git("mv", "scripts/tool.py", "moved.py")
        self._git("commit", "-qm", "move script out")
        self.assertEqual(build._changed_files(self.repo), {"moved.py", "scripts/tool.py"})

    def test_git_failure_or_missing_main_returns_none(self):
        with mock.patch.object(build.subprocess, "run", side_effect=OSError("no git")):
            self.assertIsNone(build._changed_files(self.repo))
        self._git("checkout", "-qb", "orphan")
        self._git("branch", "-D", "main")
        self.assertIsNone(build._changed_files(self.repo))
        not_a_repo = self.repo.parent / "plain"
        not_a_repo.mkdir()
        self.assertIsNone(build._changed_files(not_a_repo))


class RunStepTests(unittest.TestCase):
    def run_step(self, step, rc):
        ctx = make_ctx(self)
        printed = []
        with mock.patch.object(
            build, "_run_command", return_value=build._Run(rc, "", [], 0.0, None)
        ), mock.patch.object(
            build, "both_print", side_effect=lambda msg="": printed.append(msg)
        ):
            return build._run_step(step, ctx), printed

    def test_a_checked_failure_is_fatal_and_says_so(self):
        result, printed = self.run_step(build.Step("Lint", "python lint.py"), 3)
        self.assertTrue(result.fatal)
        self.assertTrue(result.failed)
        self.assertIn("FAILED with code 3", printed)

    def test_an_unchecked_failure_is_recorded_without_stopping(self):
        result, _ = self.run_step(build.Step("Tests", "python t.py", check=False), 1)
        self.assertFalse(result.fatal)
        self.assertTrue(result.failed)

    def test_a_report_only_failure_warns_and_keeps_the_run_green(self):
        step = build.Step("Checking for duplicate code...", "python d.py", check=False, report_only=True)
        result, printed = self.run_step(step, 1)
        self.assertFalse(result.fatal)
        self.assertFalse(result.failed)
        self.assertTrue(any(msg.startswith("    Warning: Checking for duplicate code did not") for msg in printed))
        self.assertEqual(build._exit_code([result]), 0)
