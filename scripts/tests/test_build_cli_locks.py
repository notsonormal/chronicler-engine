"""Unit tests for the locks that a build.py step holds while each of its commands runs.

A nextest step builds under the build slot and runs its test binaries outside it, and holds the
checkout lock for both. The fake ``subprocess.run`` probes both locks at each command.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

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


def _held(lock: Path) -> bool:
    handle = build.target_seed.probe_shared_lock(lock)
    if handle is None:
        return True
    handle.close()
    return False


class StepLockTests(unittest.TestCase):
    def setUp(self):
        self.ctx = make_ctx(self)
        cargo_target_dir, _ = build._target_paths(self.ctx.args)
        self.checkout_lock = build.checkout_lock.lock_path(cargo_target_dir)
        self.calls: list[tuple[str, bool, bool]] = []
        patcher = mock.patch.object(build, "both_print")
        patcher.start()
        self.addCleanup(patcher.stop)

    def run_step(self, step, build_answer=None, rc=0):
        def run(cmd, **kwargs):
            if not isinstance(cmd, str):  # the target seeding asks rustc for its host triple
                return subprocess.CompletedProcess(cmd, 1, "", "")
            self.calls.append((cmd, _held(build.build_slot.lock_path()), _held(self.checkout_lock)))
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
                    "cargo nextest list --cargo-message-format json --list-type binaries-only"
                    " --message-format json --test http",
                    True,
                    True,
                ),
                (f"cargo nextest run --binaries-metadata {metadata} -E x --fail-fast", False, True),
            ],
        )
        self.assertEqual(metadata.read_text(), BINARIES_METADATA)
        self.assertEqual((result.rc, result.counts.line), (0, "nextest: 4 passed, 0 failed"))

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

    def test_a_compile_step_holds_both_locks_and_a_python_step_neither(self):
        self.run_step(build.Step("Checking compilation...", "cargo check"))
        self.run_step(build.Step("Validating...", "python v.py"))
        self.assertEqual(
            self.calls,
            [("cargo check --message-format json", True, True), ("python v.py", False, False)],
        )


if __name__ == "__main__":
    unittest.main()
