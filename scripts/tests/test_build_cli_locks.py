"""Unit tests for the locks that a build.py step holds while each of its commands runs.

A nextest step builds under the build slot and runs its test binaries outside it, and holds the
checkout lock for both. A run that executes the browser binary holds the browser slot. The fake
``subprocess.run`` probes the build slot and the checkout lock at each command, and the browser
slot at each command of the browser tests.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
import unittest
from pathlib import Path
from unittest import mock

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT))
sys.path.insert(0, str(Path(__file__).resolve().parent))

import build  # noqa: E402
from build_cli_support import fixture, make_ctx  # noqa: E402
from nextest_support import BINARIES_METADATA, DEFAULT_BUILD_ANSWER  # noqa: E402

_BROWSER_METADATA = (
    '{"rust-build-meta":{},"rust-binaries":{'
    '"chronicler_engine::browser":{"binary-name":"browser"},"chronicler_engine::http":{"binary-name":"http"}}}'
)


def _listing(*selected: str) -> str:
    suites = ",".join(
        f'"{name}":{{"binary-name":"{name}","testcases":{{"t":{{"filter-match":{{"status":"matches"}}}}}}}}'
        for name in selected
    )
    return f'{{"rust-suites":{{{suites}}}}}'


def _held(lock: Path) -> bool:
    handle = build.target_seed.probe_shared_lock(lock)
    if handle is None:
        return True
    handle.close()
    return False


class StepLockTests(unittest.TestCase):
    def setUp(self):
        self.ctx = make_ctx(self)
        env_patch = mock.patch.dict(os.environ, {}, clear=False)
        env_patch.start()
        self.addCleanup(env_patch.stop)
        os.environ.pop(build.COMPILE_NICE_ENV, None)
        self.nice_prefix = "nice -n 10 " if os.name == "posix" and shutil.which("nice") else ""
        cargo_target_dir, _ = build._target_paths()
        self.checkout_lock = build.checkout_lock.lock_path(cargo_target_dir)
        self.calls: list[tuple[str, bool, bool]] = []
        self.browser_calls: list[tuple[str, bool]] = []
        patcher = mock.patch.object(build, "both_print")
        patcher.start()
        self.addCleanup(patcher.stop)

    @staticmethod
    def _cargo_subcommand(cmd: str) -> str:
        tokens = cmd.split(" ")
        if tokens[:2] == ["nice", "-n"]:
            tokens = tokens[3:]
        return (tokens + [""] * 3)[2]

    def run_step(self, step, build_answer=None, rc=0, listing=None):
        def run(cmd, **kwargs):
            if not isinstance(cmd, str) and cmd[:3] == ["cargo", "nextest", "list"]:
                self.browser_calls.append(("list tests", _held(build.machine_slot.BROWSER.lock_path())))
                listing_rc, stdout = listing or (0, _listing())
                return subprocess.CompletedProcess(cmd, listing_rc, stdout, "")
            if not isinstance(cmd, str):  # the target seeding asks rustc for its host triple
                return subprocess.CompletedProcess(cmd, 1, "", "")
            self.browser_calls.append((self._cargo_subcommand(cmd), _held(build.machine_slot.BROWSER.lock_path())))
            self.calls.append((cmd, _held(build.machine_slot.BUILD.lock_path()), _held(self.checkout_lock)))
            if "cargo nextest list" in cmd:
                build_rc, stdout, stderr = build_answer or DEFAULT_BUILD_ANSWER
                return subprocess.CompletedProcess(cmd, build_rc, stdout, stderr)
            return subprocess.CompletedProcess(cmd, rc, "     Summary [ 1.0s] 4 tests run: 4 passed\n", None)

        with mock.patch.object(build.subprocess, "run", side_effect=run):
            return build._run_step(step, self.ctx)

    def test_a_nextest_step_builds_under_the_slot_and_runs_the_tests_outside_it(self):
        step = build.Step("Running tests...", "cargo nextest run -E 'x' --test http --fail-fast", profile="default")
        result = self.run_step(step)
        metadata = build._binaries_metadata_path("default")
        self.assertEqual(
            self.calls,
            [
                (
                    f"{self.nice_prefix}cargo nextest list --cargo-message-format json --list-type binaries-only"
                    " --message-format json --test http",
                    True,
                    True,
                ),
                (f"cargo nextest run --binaries-metadata {metadata} -E x --fail-fast", False, True),
            ],
        )
        self.assertEqual(metadata.read_text(), BINARIES_METADATA)
        self.assertEqual((result.rc, result.counts.line), (0, "nextest: 4 passed, 0 failed"))
        self.assertEqual(self.browser_calls, [("list", False), ("run", False)], "a build with no browser binary lists no tests")

    def browser_build(self) -> tuple[int, str, str]:
        return (0, _BROWSER_METADATA + "\n", "")

    def test_a_run_that_selects_a_browser_test_holds_the_browser_slot_and_not_the_build_slot(self):
        step = build.Step("Running browser tests...", "cargo nextest run --test browser", profile="default")
        self.run_step(step, build_answer=self.browser_build(), listing=(0, _listing("browser")))
        self.assertEqual([(self._cargo_subcommand(cmd), slot) for cmd, slot, _ in self.calls], [("list", True), ("run", False)])
        self.assertEqual(self.browser_calls, [("list", False), ("list tests", False), ("run", True)])

    def test_a_run_whose_filter_leaves_out_the_built_browser_binary_takes_no_browser_slot(self):
        step = build.Step("Running integration tests...", "cargo nextest run -E 'not binary(browser)'", profile="default")
        self.run_step(step, build_answer=self.browser_build(), listing=(0, _listing("http")))
        self.assertEqual(self.browser_calls[-1], ("run", False))

    def test_a_failed_listing_takes_the_browser_slot(self):
        step = build.Step("Running tests...", "cargo nextest run", profile="default")
        self.run_step(step, build_answer=self.browser_build(), listing=(101, ""))
        self.assertEqual(self.browser_calls[-1], ("run", True))

    def test_a_build_that_fails_to_compile_runs_no_test(self):
        step = build.Step("Running tests...", "cargo nextest run", profile="default", check=False)
        result = self.run_step(
            step, build_answer=(101, fixture("cargo_check_errors.json"), fixture("cargo_check_errors.stderr"))
        )
        self.assertEqual(len(self.calls), 1)
        self.assertEqual((result.rc, result.compile_errors), (101, ["error[E0308]: mismatched types  (src/lib.rs:6:5)"]))

    def test_a_green_build_with_no_metadata_fails_instead_of_running_the_tests(self):
        step = build.Step("Running tests...", "cargo nextest run", profile="default", check=False)
        result = self.run_step(step, build_answer=(0, "", ""))
        self.assertEqual(len(self.calls), 1)
        self.assertEqual(result.rc, 1)
        self.assertEqual(result.tail, ["The build printed no binaries metadata."])

    def test_a_metadata_file_of_an_earlier_build_is_removed_before_the_build(self):
        metadata = build._binaries_metadata_path("default")
        metadata.parent.mkdir(parents=True)
        metadata.write_text("stale")
        step = build.Step("Running tests...", "cargo nextest run", profile="default", check=False)
        self.run_step(step, build_answer=(101, "", "error"))
        self.assertFalse(metadata.exists())

    def test_a_coverage_step_holds_the_slot_for_its_whole_run(self):
        step = build.Step("Running tests with coverage...", "cargo llvm-cov nextest --no-report", profile="default")
        self.run_step(step)
        self.assertEqual(self.calls, [("cargo llvm-cov nextest --cargo-message-format json --no-report", True, True)])
        self.assertEqual(self.browser_calls, [("nextest", False)])

    def test_the_browser_half_of_coverage_holds_both_slots_for_its_whole_run(self):
        step = build.Step(
            "Running browser tests with coverage...", "cargo llvm-cov nextest --no-report", profile="default", browser_run_declared=True
        )
        self.run_step(step)
        self.assertEqual(self.calls, [("cargo llvm-cov nextest --cargo-message-format json --no-report", True, True)])
        self.assertEqual(self.browser_calls, [("nextest", True)])

    def test_a_compile_step_holds_both_locks_and_a_python_step_neither(self):
        self.run_step(build.Step("Checking compilation...", "cargo check"))
        self.run_step(build.Step("Validating...", "python v.py"))
        self.assertEqual(
            self.calls,
            [(f"{self.nice_prefix}cargo check --message-format json", True, True), ("python v.py", False, False)],
        )


@unittest.skipIf(build.machine_slot.fcntl is None, "the slot needs fcntl")
class NarrowClippyLocksTests(unittest.TestCase):
    def setUp(self):
        self.ctx = make_ctx(self)
        env_patch = mock.patch.dict(os.environ, {}, clear=False)
        env_patch.start()
        self.addCleanup(env_patch.stop)
        os.environ.pop(build.COMPILE_NICE_ENV, None)
        cargo_target_dir, _ = build._target_paths()
        self.checkout_lock = build.checkout_lock.lock_path(cargo_target_dir)
        self.build_lock = build.machine_slot.BUILD.lock_path()
        self.calls: list[tuple[str, bool, bool]] = []
        self.logs: list[str] = []
        for attr, kwargs in (
            ("both_print", {"side_effect": lambda msg="": self.logs.append(msg)}),
            ("log_status", {"side_effect": lambda msg="": self.logs.append(msg)}),
        ):
            patcher = mock.patch.object(build, attr, **kwargs)
            patcher.start()
            self.addCleanup(patcher.stop)

    def _run_clippy_plan(self, *, clippy_rc=0, clippy_error=None, build_rc=0):
        plan = build._plan(build.parse_args(["clippy"]))

        def fake_run(cmd, **kwargs):
            if not isinstance(cmd, str):  # target_seed host triple lookup
                return subprocess.CompletedProcess(cmd, 1, "", "")
            self.calls.append((cmd, _held(self.build_lock), _held(self.checkout_lock)))
            if "cargo clippy" in cmd:
                if clippy_error is not None:
                    raise clippy_error
                return subprocess.CompletedProcess(cmd, clippy_rc, "", "")
            if "cargo nextest list" in cmd:
                if build_rc != 0:
                    return subprocess.CompletedProcess(cmd, build_rc, "", "compile error")
                return subprocess.CompletedProcess(cmd, *DEFAULT_BUILD_ANSWER)
            if "cargo nextest run" in cmd:
                return subprocess.CompletedProcess(cmd, 0, "     Summary [ 1.0s] 2 tests run: 2 passed\n", None)
            return subprocess.CompletedProcess(cmd, 0, "", "")

        with mock.patch.object(build.subprocess, "run", side_effect=fake_run):
            return build._run_plan(plan, self.ctx)

    def test_clippy_holds_checkout_and_build_slot_across_clippy_and_guardrails_build(self):
        hold_events: list[str] = []
        real_checkout_hold = build.checkout_lock.hold
        real_slot_hold = build.machine_slot.hold

        def spy_checkout(lock, label, echo=print):
            hold_events.append(f"checkout:{label}")
            return real_checkout_hold(lock, label, echo)

        def spy_slot(slot, label, echo=print):
            # machine_slot.hold is re-entered by _cargo_slot while HELD=1, so record only outer locks.
            if not os.environ.get(slot.held_env):
                hold_events.append(f"slot:{slot.name}:{label}")
            return real_slot_hold(slot, label, echo)

        with (
            mock.patch.object(build.checkout_lock, "hold", side_effect=spy_checkout),
            mock.patch.object(build.machine_slot, "hold", side_effect=spy_slot),
        ):
            completed = self._run_clippy_plan()

        self.assertTrue(completed)
        self.assertEqual(hold_events, ["checkout:Running clippy...", "slot:build:Running clippy..."])
        expected_prefixes = [
            "cargo fmt --check",
            "python scripts/check_test_structure.py",
            "nice -n 10 cargo clippy",
            "nice -n 10 cargo nextest list",
            "cargo nextest run --binaries-metadata",
        ]
        expected_locks = [
            (False, False),
            (False, False),
            (True, True),
            (True, True),
            (False, True),
        ]
        self.assertEqual([(b, c) for _, b, c in self.calls], expected_locks)
        for (cmd, _, _), prefix in zip(self.calls, expected_prefixes, strict=True):
            self.assertTrue(cmd.startswith(prefix), cmd)
        self.assertFalse(_held(self.build_lock))
        self.assertFalse(_held(self.checkout_lock))
        self.assertNotIn(build.machine_slot.BUILD.held_env, os.environ)
        self.assertTrue(any("Test run outside the build slot" in line for line in self.logs))
        self.assertTrue(any("Build slot: free." in line for line in self.logs))

    def test_locks_unwind_when_clippy_fails(self):
        completed = self._run_clippy_plan(clippy_rc=101)
        self.assertFalse(completed)
        self.assertEqual(len(self.calls), 3)
        self.assertFalse(_held(self.build_lock))
        self.assertFalse(_held(self.checkout_lock))
        self.assertNotIn(build.machine_slot.BUILD.held_env, os.environ)

    def test_locks_unwind_when_clippy_raises(self):
        with self.assertRaises(RuntimeError):
            self._run_clippy_plan(clippy_error=RuntimeError("boom"))
        self.assertFalse(_held(self.build_lock))
        self.assertFalse(_held(self.checkout_lock))
        self.assertNotIn(build.machine_slot.BUILD.held_env, os.environ)

    def test_locks_unwind_when_guardrails_build_fails(self):
        completed = self._run_clippy_plan(build_rc=101)
        self.assertFalse(completed)
        self.assertEqual(len(self.calls), 4)
        self.assertFalse(_held(self.build_lock))
        self.assertFalse(_held(self.checkout_lock))
        self.assertNotIn(build.machine_slot.BUILD.held_env, os.environ)


if __name__ == "__main__":
    unittest.main()
