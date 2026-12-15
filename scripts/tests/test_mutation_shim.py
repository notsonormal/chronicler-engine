"""Unit tests for the cargo shim of a mutation run (``mutation.cargo_shim``).

A fake cargo records each call and whether the build slot was held while it ran, and answers a
``nextest list`` with a binaries metadata line.
"""

from __future__ import annotations

import json
import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

sys.path.insert(0, str(Path(__file__).resolve().parent))

import machine_profile  # noqa: E402
import machine_slot  # noqa: E402
import mutation  # noqa: E402
from nextest_support import BINARIES_METADATA  # noqa: E402

_FAKE_CARGO = """#!{python}
import fcntl, json, os, sys
lock = os.environ["{lock_env}"]
with open(lock, "rb") as handle:
    try:
        fcntl.flock(handle, fcntl.LOCK_SH | fcntl.LOCK_NB)
        held = False
    except BlockingIOError:
        held = True
with open(os.environ["FAKE_CARGO_CALLS"], "a") as calls:
    calls.write(json.dumps({{"args": sys.argv[1:], "slot_held": held}}) + "\\n")
if sys.argv[1:3] == ["nextest", "list"] and not os.environ.get("FAKE_CARGO_NO_METADATA"):
    print({metadata!r})
sys.exit(int(os.environ.get("FAKE_CARGO_RC", "0")))
"""

BUILD = ["nextest", "run", "--no-run", "--verbose", "--package=chronicler_engine@0.1.0", "--lib", "--test=http"]
TEST = ["nextest", "run", "--verbose", "--package=chronicler_engine@0.1.0", "--lib", "--test=http", "--fail-fast"]


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class CargoShimTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.dir = Path(tmp.name)
        lock = self.dir / "slot.lock"
        lock.touch()
        fake = self.dir / "cargo"
        fake.write_text(_FAKE_CARGO.format(python=sys.executable, lock_env=machine_slot.BUILD.lock_env, metadata=BINARIES_METADATA))
        fake.chmod(0o755)
        self.metadata = self.dir / mutation.BINARIES_METADATA_FILE
        self.cargo_log = self.dir / mutation.CARGO_LOG_FILE
        env = {
            machine_slot.BUILD.lock_env: str(lock),
            machine_profile.MACHINE_ENV: machine_profile.DEFAULT_MACHINE,
            mutation.REAL_CARGO_ENV: str(fake),
            mutation.CARGO_LOG_ENV: str(self.cargo_log),
            mutation.BINARIES_METADATA_ENV: str(self.metadata),
            "FAKE_CARGO_CALLS": str(self.dir / "calls.jsonl"),
        }
        patcher = mock.patch.dict(os.environ, env)
        patcher.start()
        self.addCleanup(patcher.stop)
        for key in (machine_slot.BUILD.held_env, machine_slot.BUILD.disable_env, "FAKE_CARGO_RC", "FAKE_CARGO_NO_METADATA"):
            os.environ.pop(key, None)
        signals = mock.patch.object(mutation, "on_stop_signals")
        signals.start()
        self.addCleanup(signals.stop)

    def calls(self) -> list[dict]:
        path = self.dir / "calls.jsonl"
        return [json.loads(line) for line in path.read_text().splitlines()] if path.exists() else []

    def test_a_mutant_builds_under_the_slot_and_runs_its_tests_outside_it(self):
        self.assertEqual(mutation.cargo_shim(BUILD), 0)
        self.assertEqual(mutation.cargo_shim(TEST), 0)
        self.assertEqual(
            self.calls(),
            [
                {
                    "args": [
                        "nextest", "list", "--list-type", "binaries-only", "--message-format", "json",
                        "--package=chronicler_engine@0.1.0", "--lib", "--test=http",
                    ],
                    "slot_held": True,
                },
                {
                    "args": ["nextest", "run", "--binaries-metadata", str(self.metadata), "--verbose", "--fail-fast"],
                    "slot_held": False,
                },
            ],
        )
        self.assertEqual(self.metadata.read_text().strip(), BINARIES_METADATA)
        log = self.cargo_log.read_text()
        self.assertIn("test run starts outside the slot; Build slot: free.", log)
        self.assertIn("slot=outside", log)

    def test_a_failed_build_leaves_no_metadata_file_of_an_earlier_mutant(self):
        self.metadata.write_text(BINARIES_METADATA)
        os.environ["FAKE_CARGO_RC"] = "101"
        os.environ["FAKE_CARGO_NO_METADATA"] = "1"
        self.assertEqual(mutation.cargo_shim(BUILD), 101)
        self.assertFalse(self.metadata.exists())

    def test_a_test_run_with_no_metadata_runs_whole_under_the_slot_instead_of_failing(self):
        os.environ["FAKE_CARGO_RC"] = "0"
        self.assertEqual(mutation.cargo_shim(TEST), 0)
        self.assertEqual(self.calls(), [{"args": TEST, "slot_held": True}])
        self.assertIn("WARN: no binaries metadata", self.cargo_log.read_text())

    def test_a_failing_test_run_with_no_metadata_keeps_its_exit_code(self):
        os.environ["FAKE_CARGO_RC"] = "100"
        self.assertEqual(mutation.cargo_shim(TEST), 100)

    def test_a_green_build_with_no_metadata_counts_as_failed(self):
        os.environ["FAKE_CARGO_NO_METADATA"] = "1"
        self.assertEqual(mutation.cargo_shim(BUILD), 1)
        self.assertIn("ERROR: the build printed no binaries metadata", self.cargo_log.read_text())

    def test_another_cargo_call_runs_as_it_is_under_the_slot(self):
        self.assertEqual(mutation.cargo_shim(["build", "--tests"]), 0)
        self.assertEqual(self.calls(), [{"args": ["build", "--tests"], "slot_held": True}])


if __name__ == "__main__":
    unittest.main()
