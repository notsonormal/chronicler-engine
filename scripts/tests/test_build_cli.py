"""Unit tests for build.py CLI parsing, the step registry, and log stamping."""

from __future__ import annotations

import contextlib
import io
import os
import socket
import sys
import tempfile
import unittest
from pathlib import Path
from types import SimpleNamespace
from unittest import mock

try:
    import fcntl
except ImportError:  # Windows has no fcntl; cargo target locking is skipped there.
    fcntl = None

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT))
sys.path.insert(0, str(Path(__file__).resolve().parent))

import build  # noqa: E402
from build_cli_support import gate_args, run_main  # noqa: E402


class RegistryTests(unittest.TestCase):
    def test_expected_subcommands_exist(self):
        expected = {
            "fmt",
            "validate-data",
            "check",
            "clippy",
            "test-structure",
            "docstrings",
            "py-tests",
            "pi-tests",
            "duplicates",
            "http-routes-check",
            "http-routes",
            "validate-docs",
            "validate-work-records",
            "vale",
            "guardrails",
            "integration",
            "test-pattern",
            "run",
            "remove-worktrees",
        }
        self.assertTrue(expected.issubset(build.REGISTRY), set(build.REGISTRY))

    def test_clippy_matches_full_gate(self):
        self.assertEqual(
            build.REGISTRY["clippy"].cmd,
            "cargo clippy --all-targets --all-features -- -D warnings",
        )

    def test_clippy_help_names_the_vale_check(self):
        self.assertIn("Vale", build.REGISTRY["clippy"].help)

    def test_every_spec_has_label_and_cmd(self):
        for spec in build.REGISTRY.values():
            self.assertTrue(spec.label, spec.name)
            self.assertTrue(spec.cmd, spec.name)

    def test_gate_plan_order_is_stable(self):
        labels = [step.label for step in build._plan(gate_args())]
        self.assertEqual(labels[2], build.REGISTRY["fmt"].label)
        self.assertLess(
            labels.index(build.REGISTRY["validate-docs"].label),
            labels.index(build.REGISTRY["guardrails"].label),
            "registry guardrail steps must run after the doc steps",
        )
        self.assertLess(
            labels.index(build.REGISTRY["validate-docs"].label),
            labels.index(build.REGISTRY["vale"].label),
            "vale lints the docs after the generated docs are rewritten and validated",
        )

    def test_test_pattern_spec_takes_pattern(self):
        self.assertTrue(build.REGISTRY["test-pattern"].pattern_arg)
        self.assertFalse(build.REGISTRY["clippy"].pattern_arg)

    def test_run_is_not_a_gate_step(self):
        labels = [step.label for step in build._plan(gate_args())]
        self.assertNotIn(build.REGISTRY["run"].label, labels)


class ParseArgsTests(unittest.TestCase):
    def test_no_subcommand_is_full_gate(self):
        self.assertIsNone(build.parse_args([]).command)

    def test_step_subcommand(self):
        self.assertEqual(build.parse_args(["clippy"]).command, "clippy")

    def test_unknown_subcommand_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                build.parse_args(["bogus"])
        self.assertEqual(ctx.exception.code, 2)

    def test_test_pattern_required(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                build.parse_args(["test-pattern"])
        self.assertEqual(ctx.exception.code, 2)

    def test_test_pattern_value(self):
        args = build.parse_args(["test-pattern", "behaviour::test_x"])
        self.assertEqual(args.pattern, "behaviour::test_x")
        self.assertIsNone(args.test_target)

    def test_test_pattern_accepts_a_test_target(self):
        args = build.parse_args(["test-pattern", "x", "--test-target", "http"])
        self.assertEqual(args.test_target, "http")

    def test_test_pattern_repeat_defaults_to_none(self):
        self.assertIsNone(build.parse_args(["test-pattern", "x"]).repeat)

    def test_test_pattern_repeat_is_parsed(self):
        args = build.parse_args(["test-pattern", "x", "--repeat", "5"])
        self.assertEqual(args.repeat, 5)

    def test_repeat_below_one_is_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()) as stderr:
            with self.assertRaises(SystemExit) as ctx:
                build.parse_args(["test-pattern", "x", "--repeat", "0"])
        self.assertEqual(ctx.exception.code, 2)
        self.assertIn("--repeat", stderr.getvalue())

    def test_py_tests_names_default_to_empty(self):
        self.assertEqual(build.parse_args(["py-tests"]).test_names, [])

    def test_py_tests_collects_the_names(self):
        args = build.parse_args(["py-tests", "scripts.tests.test_a", "scripts.tests.test_b"])
        self.assertEqual(args.test_names, ["scripts.tests.test_a", "scripts.tests.test_b"])

    def test_duplicates_step_forwards_extra_args(self):
        args = build.parse_args(["duplicates", "--all"])
        self.assertTrue(args.duplicates_all)
        extra = build._step_extra_args(build.REGISTRY["duplicates"], args)
        self.assertEqual(
            build._step_command(build.REGISTRY["duplicates"], None, extra),
            "python scripts/healthcheck.py duplicates --all",
        )

    def test_duplicates_step_forwards_ref(self):
        args = build.parse_args(["duplicates", "--ref", "develop"])
        self.assertEqual(args.duplicates_ref, "develop")
        extra = build._step_extra_args(build.REGISTRY["duplicates"], args)
        self.assertEqual(
            build._step_command(build.REGISTRY["duplicates"], None, extra),
            "python scripts/healthcheck.py duplicates --ref develop",
        )

    def test_non_duplicates_step_has_no_extra(self):
        args = build.parse_args(["clippy"])
        self.assertIsNone(build._step_extra_args(build.REGISTRY["clippy"], args))

    def test_gate_flag_after_step_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit):
                build.parse_args(["clippy", "--coverage"])

    def test_every_gate_flag_is_rejected_next_to_a_step_and_named(self):
        for flag in (
            "--coverage", "--include-llm", "--llm-only", "--no-fmt",
            "--no-browser", "--cleanup", "--test-timings",
        ):
            with self.subTest(flag=flag), self.assertRaises(SystemExit) as ctx:
                with mock.patch("sys.stderr", new_callable=io.StringIO) as stderr:
                    build.parse_args([flag, "run"])
            self.assertEqual(ctx.exception.code, 2)
            self.assertIn(f"{flag} only apply to the full gate", stderr.getvalue())

    def test_strict_flag_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                build.parse_args(["clippy", "--strict"])
        self.assertEqual(ctx.exception.code, 2)

    def test_strict_flag_before_step_rejected(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit) as ctx:
                build.parse_args(["--strict", "clippy"])
        self.assertEqual(ctx.exception.code, 2)

    def test_no_browser_is_a_gate_flag(self):
        args = build.parse_args(["--no-browser"])
        self.assertIsNone(args.command)
        self.assertTrue(args.no_browser)

    def test_no_browser_rejected_with_step_in_both_orders(self):
        for argv in (["clippy", "--no-browser"], ["--no-browser", "clippy"]):
            with self.subTest(argv=argv), self.assertRaises(SystemExit) as ctx:
                with mock.patch("sys.stderr", new_callable=io.StringIO):
                    build.parse_args(argv)
            self.assertEqual(ctx.exception.code, 2)

    def test_no_browser_rejected_with_coverage(self):
        """Coverage without the browser tier would under-report dashboard code."""
        with self.assertRaises(SystemExit) as ctx:
            with mock.patch("sys.stderr", new_callable=io.StringIO):
                build.parse_args(["--coverage", "--no-browser"])
        self.assertEqual(ctx.exception.code, 2)


class RunPassthroughTests(unittest.TestCase):
    def test_strip_drops_exactly_one_double_dash(self):
        self.assertEqual(
            build._strip_passthrough(["--", "--port", "9"]), ["--port", "9"]
        )
        self.assertEqual(build._strip_passthrough(["--", "--", "x"]), ["--", "x"])
        self.assertEqual(build._strip_passthrough(["--port", "9"]), ["--port", "9"])
        self.assertEqual(build._strip_passthrough([]), [])

    def test_parse_args_keeps_the_passthrough(self):
        args = build.parse_args(["run", "--", "--world", "x", "--port", "9"])
        self.assertEqual(args.command, "run")
        self.assertEqual(args.server_flags, ["--", "--world", "x", "--port", "9"])

    def test_no_passthrough_is_empty(self):
        self.assertEqual(build.parse_args(["run"]).server_flags, [])

    def test_run_without_separator_rejects_server_flag(self):
        with contextlib.redirect_stderr(io.StringIO()):
            with self.assertRaises(SystemExit):
                build.parse_args(["run", "--world", "x"])


class BindTargetTests(unittest.TestCase):
    def test_defaults_match_server_cli(self):
        self.assertEqual(build._parse_bind_target([]), (3000, "0.0.0.0"))

    def test_space_form(self):
        self.assertEqual(build._parse_bind_target(["--port", "3099"]), (3099, "0.0.0.0"))
        self.assertEqual(
            build._parse_bind_target(["--host", "127.0.0.1"]), (3000, "127.0.0.1")
        )

    def test_equals_form(self):
        self.assertEqual(build._parse_bind_target(["--port=3099"]), (3099, "0.0.0.0"))
        self.assertEqual(
            build._parse_bind_target(["--host=127.0.0.1"]), (3000, "127.0.0.1")
        )

    def test_later_flag_wins(self):
        self.assertEqual(
            build._parse_bind_target(["--port", "1", "--port=2"]), (2, "0.0.0.0")
        )

    def test_skip_flags_disable_the_check(self):
        for flag in ("--list-worlds", "--help", "-h", "--version", "-V"):
            with self.subTest(flag=flag):
                self.assertIsNone(build._parse_bind_target([flag]))

    def test_unusable_values_skip_the_check(self):
        self.assertIsNone(build._parse_bind_target(["--port", "abc"]))
        self.assertIsNone(build._parse_bind_target(["--port"]))
        self.assertIsNone(build._parse_bind_target(["--host"]))

    def test_out_of_range_port_skips_the_check(self):
        # The probe would raise OverflowError rather than report a conflict.
        for value in ("70000", "-1", "65536"):
            with self.subTest(value=value):
                self.assertIsNone(build._parse_bind_target(["--port", value]))


class PortProbeTests(unittest.TestCase):
    @staticmethod
    def _free_port():
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as probe:
            probe.bind(("127.0.0.1", 0))
            return probe.getsockname()[1]

    def test_free_port_reads_as_free(self):
        self.assertFalse(build._port_in_use("127.0.0.1", self._free_port()))

    def test_bound_port_reads_as_in_use(self):
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as held:
            held.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            held.bind(("127.0.0.1", 0))
            held.listen(1)
            self.assertTrue(build._port_in_use("127.0.0.1", held.getsockname()[1]))

    def test_busy_port_stops_with_port_is_in_use(self):
        with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as held:
            held.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            held.bind(("127.0.0.1", 0))
            held.listen(1)
            port = held.getsockname()[1]
            with mock.patch.object(build, "both_print") as printer:
                with self.assertRaises(SystemExit) as ctx:
                    build._require_free_port((port, "127.0.0.1"))
        self.assertEqual(ctx.exception.code, 1)
        messages = " ".join(str(call.args[0]) for call in printer.call_args_list)
        self.assertIn(f"port {port} is in use", messages)

    def test_none_target_is_a_noop(self):
        build._require_free_port(None)


class RunServerTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.targets = Path(tmp.name)
        patcher = mock.patch.dict(
            os.environ,
            {"CHRONICLER_NO_LLD": "1", build.target_dir.ROOT_ENV: str(self.targets)},
        )  # keep ~/.cache untouched
        patcher.start()
        self.addCleanup(patcher.stop)

    @staticmethod
    def _args(flags):
        return SimpleNamespace(command="run", server_flags=flags)

    def _serve(self, args, port_check=None):
        with mock.patch.object(build, "_prelude"), mock.patch.object(
            build, "_require_free_port", side_effect=port_check
        ), mock.patch.object(build, "_run_plan") as plan, mock.patch.object(
            build, "_link_main_env"
        ):
            argv = build.run_server(args, [])
        return argv, plan

    def test_returns_binary_and_stripped_flags(self):
        argv, plan = self._serve(self._args(["--", "--world", "x", "--port", "3099"]))
        binary = build.target_dir.checkout_target_dir(Path.cwd()) / "debug" / "chronicler_engine"
        self.assertEqual(argv, [str(binary), "--world", "x", "--port", "3099"])
        self.assertEqual(binary.parent.parent.parent, self.targets)
        self.assertEqual(plan.call_args.args[0][0].cmd, "cargo build --bin chronicler_engine")

    def test_busy_port_fails_before_building(self):
        with mock.patch.object(build, "_prelude"), mock.patch.object(
            build, "_require_free_port", side_effect=SystemExit(1)
        ), mock.patch.object(build, "_run_plan") as plan:
            with self.assertRaises(SystemExit):
                build.run_server(self._args(["--", "--port", "3099"]), [])
        plan.assert_not_called()


class LinkMainEnvTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.main = Path(tmp.name) / "main"
        self.tree = Path(tmp.name) / "tree"
        self.main.mkdir()
        self.tree.mkdir()

    def _link(self, repo_root):
        with mock.patch.object(
            build.target_seed, "worktree_roots", return_value=[self.main, self.tree]
        ), mock.patch.object(build, "log_status"):
            build._link_main_env(repo_root)

    def test_worktree_without_env_links_the_main_env(self):
        (self.main / ".env").write_text("KEY=main\n")
        self._link(self.tree)
        self.assertEqual((self.tree / ".env").resolve(), (self.main / ".env").resolve())

    def test_worktree_with_own_env_keeps_it(self):
        (self.main / ".env").write_text("KEY=main\n")
        (self.tree / ".env").write_text("KEY=tree\n")
        self._link(self.tree)
        self.assertFalse((self.tree / ".env").is_symlink())
        self.assertEqual((self.tree / ".env").read_text(), "KEY=tree\n")

    def test_main_checkout_without_env_gets_no_link(self):
        self._link(self.main)
        self.assertFalse(os.path.lexists(self.main / ".env"))

    def test_missing_main_env_makes_no_link(self):
        self._link(self.tree)
        self.assertFalse(os.path.lexists(self.tree / ".env"))

    def test_broken_link_is_made_again(self):
        (self.main / ".env").write_text("KEY=main\n")
        (self.tree / ".env").symlink_to(self.main / "gone.env")
        self._link(self.tree)
        self.assertEqual((self.tree / ".env").resolve(), (self.main / ".env").resolve())

    def test_failed_link_does_not_stop_the_run(self):
        (self.main / ".env").write_text("KEY=main\n")
        with mock.patch.object(Path, "symlink_to", side_effect=OSError("no right")):
            self._link(self.tree)
        self.assertFalse(os.path.lexists(self.tree / ".env"))

    def test_run_server_links_from_the_cwd(self):
        with mock.patch.object(build, "_prelude"), mock.patch.object(
            build, "_require_free_port"
        ), mock.patch.object(build, "_run_plan"), mock.patch.object(
            build, "_link_main_env"
        ) as link, mock.patch.dict(os.environ, {"CHRONICLER_NO_LLD": "1"}):
            build.run_server(
                SimpleNamespace(command="run", server_flags=[]), []
            )
        link.assert_called_once_with(Path.cwd())


class ExecPendingTests(unittest.TestCase):
    ARGV = ["/bin/echo", "--port", "3099"]

    def test_execs_when_clean(self):
        with mock.patch.object(build, "_require_free_port"), mock.patch.object(
            build, "os"
        ) as os_mod:
            build._exec_pending(0, self.ARGV)
        os_mod.execv.assert_called_once_with("/bin/echo", self.ARGV)

    def test_rechecks_the_port_before_the_exec(self):
        with mock.patch.object(
            build, "_require_free_port", side_effect=SystemExit(1)
        ), mock.patch.object(build, "os") as os_mod:
            with self.assertRaises(SystemExit):
                build._exec_pending(0, self.ARGV)
        os_mod.execv.assert_not_called()

    def test_does_not_exec_on_failure_or_without_argv(self):
        with mock.patch.object(build, "os") as os_mod:
            build._exec_pending(1, self.ARGV)
            build._exec_pending(0, None)
        os_mod.execv.assert_not_called()


class MainRunTests(unittest.TestCase):
    def _run_main(self, run_server):
        with mock.patch.object(build, "run_server", side_effect=run_server):
            return run_main(command="run")

    def test_returns_the_argv_to_exec(self):
        _, _, code, exec_argv = self._run_main(lambda args, results: ["/bin/echo", "--port", "9"])
        self.assertEqual(code, 0)
        self.assertEqual(exec_argv, ["/bin/echo", "--port", "9"])

    def test_a_failed_build_returns_no_argv(self):
        def failed_build(args, results):
            results.append(build.StepResult("Building dev server...", rc=101, fatal=True))
            return ["/bin/echo"]

        _, _, code, exec_argv = self._run_main(failed_build)
        self.assertEqual(code, 101)
        self.assertIsNone(exec_argv)


class StepCommandTests(unittest.TestCase):
    EXPECTED_COMMANDS = {
        "worktrees-link": "python scripts/worktrees.py",
        "remove-worktrees": "python scripts/remove_worktrees.py --apply --prune-targets",
        "fmt": "cargo fmt",
        "validate-data": "python scripts/validate_data.py",
        "check": "cargo check --all-targets --all-features",
        "clippy": "cargo clippy --all-targets --all-features -- -D warnings",
        "test-structure": "python scripts/check_test_structure.py",
        "spec-coverage": "python scripts/validate_feature_spec.py",
        "docstrings": "python scripts/check_python_docstrings.py",
        "py-tests": "python -m unittest discover scripts/tests -v",
        "pi-tests": "node --test '.pi/extensions/**/*.test.ts'",
        "duplicates": "python scripts/healthcheck.py duplicates",
        "http-routes-check": "python scripts/extract_http_routes.py --check",
        "http-routes": "python scripts/extract_http_routes.py",
        "validate-docs": "python scripts/validate_docs.py",
        "validate-work-records": "python scripts/validate_work_records.py",
        "vale": "python scripts/vale_lint.py --quiet",
        "guardrails": "cargo nextest run --test architecture --test guardrails",
        "integration": "cargo nextest run --lib --test http --test storage --test bootstrap",
        "browser": "cargo nextest run --test browser",
        "test-pattern": "cargo nextest run",
        "run": "cargo build --bin chronicler_engine",
    }

    def test_every_spec_command_pinned(self):
        actual = {name: spec.cmd for name, spec in build.REGISTRY.items()}
        self.assertEqual(actual, self.EXPECTED_COMMANDS)

    def test_plain_spec_returns_cmd_verbatim(self):
        self.assertEqual(
            build._step_command(build.REGISTRY["clippy"]),
            "cargo clippy --all-targets --all-features -- -D warnings",
        )

    def test_pattern_is_shell_quoted(self):
        cmd = build._step_command(build.REGISTRY["test-pattern"], "my test")
        self.assertEqual(cmd, "cargo nextest run 'my test'")

    def test_test_target_selects_one_binary(self):
        cmd = build._step_command(build.REGISTRY["test-pattern"], "x", None, "http")
        self.assertEqual(cmd, "cargo nextest run --test http x")

    def test_test_target_lib_selects_the_lib_unit_binary(self):
        cmd = build._step_command(build.REGISTRY["test-pattern"], "", None, "lib")
        self.assertEqual(cmd, "cargo nextest run --lib ''")

    def test_no_test_target_keeps_every_binary(self):
        cmd = build._step_command(build.REGISTRY["test-pattern"], "", None, None)
        self.assertEqual(cmd, "cargo nextest run ''")

    def test_test_target_is_ignored_by_a_non_test_step(self):
        command = build._step_command(build.REGISTRY["clippy"], None, None, "http")
        self.assertEqual(command, build.REGISTRY["clippy"].cmd)


class PyTestsSelectionTests(unittest.TestCase):
    @staticmethod
    def command(argv):
        (step,) = build._plan(build.parse_args(argv))
        return step.cmd

    def test_no_name_discovers_every_test(self):
        self.assertEqual(
            self.command(["py-tests"]), "python -m unittest discover scripts/tests -v"
        )

    def test_names_replace_discovery(self):
        self.assertEqual(
            self.command(["py-tests", "scripts.tests.test_machine_slot", "scripts.tests.test_evidence"]),
            "python -m unittest -v scripts.tests.test_machine_slot scripts.tests.test_evidence",
        )

    def test_a_name_is_shell_quoted(self):
        self.assertEqual(
            self.command(["py-tests", "a b"]), "python -m unittest -v 'a b'"
        )

    def test_help_says_it_runs_unittest_and_how_to_name_a_test(self):
        help_text = build.REGISTRY["py-tests"].help
        self.assertIn("unittest", help_text)
        self.assertIn("scripts.tests.test_machine_slot", help_text)


class FailModeTests(unittest.TestCase):
    @staticmethod
    def step_plan(argv):
        return build._plan(build.parse_args(argv))

    def test_step_run_stops_at_the_first_failure(self):
        (step,) = self.step_plan(["test-pattern", "x", "--test-target", "browser"])
        self.assertEqual(step.cmd, "cargo nextest run --test browser x --fail-fast")

    def test_browser_step_stops_at_the_first_failure(self):
        (step,) = self.step_plan(["browser"])
        self.assertEqual(step.cmd, "cargo nextest run --test browser --fail-fast")

    def test_explicit_no_fail_fast_wins_in_a_step(self):
        (step,) = self.step_plan(["browser", "--no-fail-fast"])
        self.assertEqual(step.cmd, "cargo nextest run --test browser --no-fail-fast")

    def test_gate_reports_every_failure(self):
        by_label = {step.label: step for step in build._plan(gate_args())}
        for label in (
            "Running browser tests...",
            "Running integration tests...",
            "Running guardrail tests...",
        ):
            with self.subTest(label=label):
                self.assertTrue(by_label[label].cmd.endswith("--no-fail-fast"), label)

    def test_explicit_fail_fast_wins_in_the_gate(self):
        by_label = {
            step.label: step for step in build._plan(gate_args(fail_fast=True))
        }
        self.assertTrue(by_label["Running browser tests..."].cmd.endswith("--fail-fast"))

    def test_flag_is_accepted_before_and_after_a_step(self):
        self.assertIs(build.parse_args(["--fail-fast", "browser"]).fail_fast, True)
        self.assertIs(build.parse_args(["browser", "--fail-fast"]).fail_fast, True)
        self.assertIs(build.parse_args(["browser", "--no-fail-fast"]).fail_fast, False)

    def test_last_flag_wins(self):
        args = build.parse_args(["browser", "--fail-fast", "--no-fail-fast"])
        self.assertIs(args.fail_fast, False)

    def test_no_flag_leaves_the_mode_default(self):
        self.assertIsNone(build.parse_args([]).fail_fast)
        self.assertIsNone(build.parse_args(["browser"]).fail_fast)

    def test_fail_fast_is_not_gate_only(self):
        args = build.parse_args(["clippy", "--fail-fast"])
        self.assertEqual(args.command, "clippy")
        self.assertIs(args.fail_fast, True)

    def test_a_non_nextest_command_keeps_its_text(self):
        args = build.parse_args(["validate-docs"])
        self.assertEqual(
            build._with_fail_flag("python scripts/validate_docs.py", args),
            "python scripts/validate_docs.py",
        )

    def test_coverage_refuses_fail_fast(self):
        """The coverage report needs every test, so `--coverage` refuses the flag."""
        with self.assertRaises(SystemExit) as ctx:
            with mock.patch("sys.stderr", new_callable=io.StringIO) as stderr:
                build.parse_args(["--coverage", "--fail-fast"])
        self.assertEqual(ctx.exception.code, 2)
        self.assertIn("--coverage", stderr.getvalue())

    def test_llm_only_keeps_the_gate_fail_mode(self):
        args = build.parse_args(["--llm-only"])
        with mock.patch.object(build, "_prelude"), mock.patch.object(
            build, "_run_plan"
        ) as plan:
            build.run_llm_only(args, [])
        building, llm, done = plan.call_args.args[0]
        self.assertEqual(building.cmd, "cargo build")
        self.assertEqual(
            llm.cmd,
            "cargo nextest run --profile llm --run-ignored all --no-fail-fast --test llm",
        )
        self.assertEqual(done.cmd, "")


class RepeatTests(unittest.TestCase):
    def test_repeat_adds_stress_count_and_keeps_fail_fast(self):
        (step,) = build._plan(
            build.parse_args(["test-pattern", "x", "--test-target", "http", "--repeat", "5"])
        )
        self.assertEqual(
            step.cmd,
            "cargo nextest run --test http x --stress-count 5 --fail-fast",
        )

    def test_without_repeat_has_no_stress_count(self):
        (step,) = build._plan(build.parse_args(["test-pattern", "x"]))
        self.assertNotIn("--stress-count", step.cmd)


class NarrowClippyStepTests(unittest.TestCase):
    def test_clippy_runs_fmt_check_vale_and_test_structure_before_clippy_and_guardrails(self):
        steps = build._plan(build.parse_args(["clippy"]))
        self.assertEqual(
            [step.cmd for step in steps[:4]],
            [
                "cargo fmt --check -- -l",
                "python scripts/vale_lint.py --quiet",
                "python scripts/check_test_structure.py",
                "cargo clippy --all-targets --all-features -- -D warnings",
            ],
        )
        self.assertTrue(steps[3].carry_locks)
        self.assertEqual(steps[4].label, "Running guardrail tests...")
        self.assertIn("--test architecture --test guardrails", steps[4].cmd)

    def test_the_full_gate_runs_vale_once(self):
        labels = [step.label for step in build._plan(gate_args())]
        self.assertEqual(labels.count(build.REGISTRY["vale"].label), 1)

    def test_the_documented_clippy_line_names_the_vale_check(self):
        agents = (REPO_ROOT / "AGENTS.md").read_text(encoding="utf-8")
        line = next(line for line in agents.splitlines() if line.startswith("- `clippy`:"))
        self.assertIn("Vale", line)

    def test_a_clippy_run_requires_nextest_for_its_guardrails_step(self):
        with mock.patch.object(build, "_prelude") as prelude, mock.patch.object(build, "_run_plan"):
            build.run_step(build.parse_args(["clippy"]), [])
        self.assertTrue(prelude.call_args.kwargs["nextest"])

    def test_a_step_without_a_nextest_command_does_not_require_nextest(self):
        with mock.patch.object(build, "_prelude") as prelude, mock.patch.object(build, "_run_plan"):
            build.run_step(build.parse_args(["check"]), [])
        self.assertFalse(prelude.call_args.kwargs["nextest"])

    def test_other_steps_do_not_run_the_fmt_check(self):
        self.assertEqual(len(build._plan(build.parse_args(["check"]))), 1)

    def test_the_full_gate_has_no_fmt_check(self):
        labels = [step.label for step in build._plan(gate_args())]
        self.assertNotIn("Checking formatting...", labels)
        self.assertIn("Formatting...", labels)


class CargoEnvTests(unittest.TestCase):
    def setUp(self):
        patcher = mock.patch.dict(os.environ, {"CHRONICLER_NO_LLD": "1"})  # keep ~/.cache untouched
        patcher.start()
        self.addCleanup(patcher.stop)

    def test_cargo_builds_into_the_checkout_target_dir_outside_the_checkout(self):
        with tempfile.TemporaryDirectory() as targets, mock.patch.dict(
            os.environ, {build.target_dir.ROOT_ENV: targets}
        ):
            env = build._cargo_env_for()
            folder = Path(env["CARGO_TARGET_DIR"])
            self.assertEqual(folder, build.target_dir.checkout_target_dir(Path.cwd()))
            self.assertEqual(build.target_dir.recorded_checkout(folder), Path.cwd().resolve())
            self.assertEqual(folder.parent, Path(targets))
        self.assertNotIn(Path.cwd(), folder.parents)
        self.assertEqual(env["NEXTEST_STATUS_LEVEL"], "leak")

    def test_nextest_writes_its_report_where_build_py_reads_it(self):
        import tomllib

        config = tomllib.loads((REPO_ROOT / ".config" / "nextest.toml").read_text())
        self.assertEqual(Path(config["store"]["dir"]), build._NEXTEST_DIR)
        # nextest resolves store.dir from the workspace root rather than CARGO_TARGET_DIR.
        self.assertNotIn("target", build._NEXTEST_DIR.parts)



class LldLinkerEnvTests(unittest.TestCase):
    HOST = "x86_64-unknown-linux-gnu"
    VAR = "CARGO_TARGET_X86_64_UNKNOWN_LINUX_GNU_LINKER"

    def setUp(self):
        import tempfile

        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.cache = Path(tmp.name)
        patcher = mock.patch.dict(os.environ, {}, clear=False)
        patcher.start()
        self.addCleanup(patcher.stop)
        os.environ.pop("CHRONICLER_NO_LLD", None)
        os.environ.pop(self.VAR, None)

    def test_installs_the_wrapper_and_names_the_per_triple_variable(self):
        env = build._lld_linker_env(self.HOST, self.cache)
        path = Path(env[self.VAR])
        self.assertEqual(path, self.cache / "chronicler-engine" / "lld-linker.sh")
        self.assertTrue(os.access(path, os.X_OK))
        self.assertEqual(path.read_bytes(), (REPO_ROOT / "scripts" / "lld-linker.sh").read_bytes())

    def test_the_path_does_not_depend_on_the_checkout(self):
        first = build._lld_linker_env(self.HOST, self.cache)
        other = self.cache / "other-checkout"
        (other / "scripts").mkdir(parents=True)
        (other / "scripts" / "lld-linker.sh").write_text("#!/bin/sh\nexec cc \"$@\"\n")
        with mock.patch.object(build, "__file__", str(other / "build.py")):
            second = build._lld_linker_env(self.HOST, self.cache)
        self.assertEqual(first, second)
        self.assertIn("exec cc", Path(second[self.VAR]).read_text())

    def test_an_existing_linker_setting_wins(self):
        os.environ[self.VAR] = "/opt/my-linker"
        self.assertEqual(build._lld_linker_env(self.HOST, self.cache), {})

    def test_opt_out(self):
        os.environ["CHRONICLER_NO_LLD"] = "1"
        self.assertEqual(build._lld_linker_env(self.HOST, self.cache), {})

    def test_other_platforms_get_nothing(self):
        with mock.patch.object(build.sys, "platform", "win32"):
            self.assertEqual(build._lld_linker_env(self.HOST, self.cache), {})


class IsTargetLockedTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.target = Path(tmp.name)
        profile = self.target / "debug"
        profile.mkdir()
        self.lock = profile / ".cargo-lock"
        self.lock.write_text("")

    def test_unheld_lock_reads_as_free(self):
        self.assertFalse(build.is_target_locked(self.target))

    def test_a_missing_profile_dir_reads_as_free(self):
        self.assertFalse(build.is_target_locked(self.target / "nope"))

    @unittest.skipIf(fcntl is None, "the target lock probe is an flock")
    def test_a_shared_seed_holder_is_not_a_cargo_build(self):
        with open(self.lock, "rb") as seed:
            fcntl.flock(seed, fcntl.LOCK_SH | fcntl.LOCK_NB)
            self.assertFalse(build.is_target_locked(self.target))

    @unittest.skipIf(fcntl is None, "the target lock probe is an flock")
    def test_an_exclusive_cargo_holder_reads_as_locked(self):
        with open(self.lock, "rb") as cargo:
            fcntl.flock(cargo, fcntl.LOCK_EX | fcntl.LOCK_NB)
            self.assertTrue(build.is_target_locked(self.target))


if __name__ == "__main__":
    unittest.main()
