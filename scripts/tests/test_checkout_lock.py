"""Unit tests for scripts/checkout_lock.py."""

from __future__ import annotations

import subprocess
import sys
import tempfile
import threading
import time
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))

import checkout_lock  # noqa: E402

_HOLDER = """
import sys, time
sys.path.insert(0, {scripts!r})
import checkout_lock
from pathlib import Path
with checkout_lock.hold(Path({lock!r}), "Running integration tests...", lambda m: None):
    print("ready", flush=True)
    sys.stdin.readline()
"""


@unittest.skipIf(checkout_lock.fcntl is None, "the lock needs fcntl")
class CheckoutLockTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.lock = checkout_lock.lock_path(Path(tmp.name) / "target")
        self.messages: list[str] = []

    def _spawn_holder(self) -> subprocess.Popen:
        proc = subprocess.Popen(
            [sys.executable, "-c", _HOLDER.format(scripts=str(SCRIPTS), lock=str(self.lock))],
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            text=True,
        )
        self.addCleanup(lambda: (proc.kill(), proc.wait(), proc.stdin.close(), proc.stdout.close()))
        self.assertEqual(proc.stdout.readline().strip(), "ready")
        return proc

    def test_a_free_lock_is_taken_at_once_and_creates_its_folder(self):
        with checkout_lock.hold(self.lock, "x", self.messages.append):
            self.assertTrue(self.lock.exists())
        self.assertEqual(self.messages, [])

    def test_a_second_step_waits_for_the_holder_and_names_it(self):
        proc = self._spawn_holder()
        entered = threading.Event()

        def waiter():
            with checkout_lock.hold(self.lock, "waiter", self.messages.append):
                entered.set()

        thread = threading.Thread(target=waiter)
        thread.start()
        time.sleep(0.3)
        self.assertFalse(entered.is_set())
        proc.stdin.write("done\n")
        proc.stdin.flush()
        thread.join(timeout=10)
        self.assertTrue(entered.is_set())
        self.assertIn("Waiting for the checkout lock", self.messages[0])
        self.assertIn("Running integration tests...", self.messages[0])
        self.assertEqual(self.messages[-1], "Checkout lock acquired.")

    def test_a_killed_holder_frees_the_lock(self):
        proc = self._spawn_holder()
        proc.kill()
        proc.wait()
        with checkout_lock.hold(self.lock, "after-crash", self.messages.append):
            pass
        self.assertEqual(self.messages, [])


if __name__ == "__main__":
    unittest.main()
