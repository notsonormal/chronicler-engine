"""Unit tests for scripts/build_slot.py."""

from __future__ import annotations

import contextlib
import io
import json
import os
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))

import build_slot  # noqa: E402
import build_slot_line  # noqa: E402

_HOLDER = """
import sys, time
sys.path.insert(0, {scripts!r})
import build_slot
with build_slot.hold("holder-label", lambda m: None) as got:
    print("ready" if got else "failed", flush=True)
    time.sleep(60)
"""

_WAITER = """
import sys, time
sys.path.insert(0, {scripts!r})
import build_slot
build_slot.POLL_SECS = {poll_secs!r}
with build_slot.hold({label!r}, lambda m: None) as got:
    with open({record!r}, "a") as fh:
        fh.write({label!r} + (" got" if got else " failed") + "\\n")
    time.sleep({hold_secs!r})
"""


class IsHeavyTests(unittest.TestCase):
    def test_cargo_compile_and_test_commands_are_heavy(self):
        for cmd in (
            "cargo check --all-targets --all-features",
            "cargo clippy --all-targets --all-features -- -D warnings",
            "cargo nextest run --no-fail-fast --test architecture",
            "cargo test --lib",
            "cargo llvm-cov nextest",
            "cargo build --release",
        ):
            self.assertTrue(build_slot.is_heavy(cmd), cmd)

    def test_light_steps_are_not_heavy(self):
        for cmd in ("cargo fmt", "python scripts/validate_docs.py", "", "python build.py"):
            self.assertFalse(build_slot.is_heavy(cmd), cmd)


class WaiterSpawning:
    """Needs ``self.lock`` and ``self.tmp``; spawns processes that wait for the slot in line."""

    def _line(self) -> list[dict]:
        return build_slot_line.waiters(build_slot._line_dir(self.lock))

    def _wait_for_line_length(self, length: int) -> None:
        deadline = time.monotonic() + 10
        while len(self._line()) != length:
            self.assertLess(time.monotonic(), deadline, f"the line never reached {length} waiters")
            time.sleep(0.02)

    def _spawn_waiter(
        self, label: str, record: Path, hold_secs: float = 0.2, poll_secs: float = 0.05
    ) -> subprocess.Popen:
        """The waiter is in line when this returns, so waiters spawned one after another ask in order."""
        joined = len(self._line())
        script = _WAITER.format(
            scripts=str(SCRIPTS), label=label, record=str(record), hold_secs=hold_secs, poll_secs=poll_secs
        )
        env = {key: value for key, value in os.environ.items() if key != build_slot.HELD_ENV}
        proc = subprocess.Popen([sys.executable, "-c", script], env=env)
        self.addCleanup(lambda: (proc.kill(), proc.wait()))
        self._wait_for_line_length(joined + 1)
        return proc


@unittest.skipIf(build_slot.fcntl is None, "the slot needs fcntl")
class SlotTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.lock = Path(self.tmp.name) / "slot.lock"
        env = {build_slot.LOCK_ENV: str(self.lock)}
        patcher = mock.patch.dict(os.environ, env)
        patcher.start()
        self.addCleanup(patcher.stop)
        for key in (build_slot.HELD_ENV, build_slot.DISABLE_ENV, build_slot.WAIT_ENV):
            os.environ.pop(key, None)
        self.messages: list[str] = []

    def _spawn_holder(self) -> subprocess.Popen:
        proc = subprocess.Popen(
            [sys.executable, "-c", _HOLDER.format(scripts=str(SCRIPTS))],
            stdout=subprocess.PIPE,
            text=True,
            env=os.environ.copy(),
        )
        self.addCleanup(lambda: (proc.kill(), proc.wait(), proc.stdout.close()))
        self.assertEqual(proc.stdout.readline().strip(), "ready")
        return proc

    def test_three_waiters_get_the_slot_in_the_order_they_asked(self):
        holder = self._spawn_holder()
        record = Path(self.tmp.name) / "order.txt"
        # A later waiter polls faster, so without the line it would win the free slot first.
        waiters = [
            self._spawn_waiter(label, record, poll_secs=poll)
            for label, poll in (("first", 0.4), ("second", 0.1), ("third", 0.02))
        ]
        holder.kill()
        for proc in waiters:
            self.assertEqual(proc.wait(timeout=20), 0)
        self.assertEqual(record.read_text().splitlines(), ["first got", "second got", "third got"])
        self.assertEqual(self._line(), [])

    def test_a_holder_that_asks_again_goes_behind_the_waiter(self):
        record = Path(self.tmp.name) / "order.txt"
        with build_slot.hold("repeat", self.messages.append):
            waiter = self._spawn_waiter("waiter", record, hold_secs=0.5)
        with mock.patch.object(build_slot, "POLL_SECS", 0.05):
            with build_slot.hold("repeat", self.messages.append) as got:
                self.assertTrue(got)
                self.assertEqual(record.read_text().splitlines(), ["waiter got"])
        self.assertEqual(waiter.wait(timeout=10), 0)

    def test_a_killed_waiter_is_skipped(self):
        holder = self._spawn_holder()
        record = Path(self.tmp.name) / "order.txt"
        dead = self._spawn_waiter("dead", record)
        alive = self._spawn_waiter("alive", record)
        dead.send_signal(signal.SIGKILL)
        dead.wait()
        holder.kill()
        self.assertEqual(alive.wait(timeout=10), 0)
        self.assertEqual(record.read_text().splitlines(), ["alive got"])
        tickets = list(build_slot._line_dir(self.lock).glob("ticket-*"))
        self.assertEqual(tickets, [], "the dead waiter's ticket was removed")

    @unittest.skipUnless(Path("/proc/self/stat").exists(), "a stopped process shows in /proc")
    def test_a_stopped_waiter_does_not_block_a_later_waiter(self):
        holder = self._spawn_holder()
        record = Path(self.tmp.name) / "order.txt"
        stopped = self._spawn_waiter("stopped", record)
        stopped.send_signal(signal.SIGSTOP)
        self._wait_until_stopped(stopped.pid)
        later = self._spawn_waiter("later", record)
        holder.kill()
        self.assertEqual(later.wait(timeout=10), 0)
        self.assertEqual(record.read_text().splitlines(), ["later got"])
        self.assertEqual(len(self._line()), 1, "the stopped waiter keeps its place in the line")
        stopped.send_signal(signal.SIGCONT)
        self.assertEqual(stopped.wait(timeout=10), 0)
        self.assertEqual(record.read_text().splitlines(), ["later got", "stopped got"])
        self.assertEqual(self._line(), [])

    def _wait_until_stopped(self, pid: int) -> None:
        deadline = time.monotonic() + 10
        while not build_slot_line._process_is_stopped(pid):
            self.assertLess(time.monotonic(), deadline, "the process never stopped")
            time.sleep(0.02)

    def test_waiter_behind_a_live_waiter_fails_open_after_the_wait_limit_and_leaves_the_line(self):
        self._spawn_holder()
        self._spawn_waiter("ahead", Path(self.tmp.name) / "order.txt")
        os.environ[build_slot.WAIT_ENV] = "0.5"
        with mock.patch.object(build_slot, "POLL_SECS", 0.05):
            with build_slot.hold("behind", self.messages.append) as got:
                self.assertFalse(got)
                self.assertEqual([info["label"] for info in self._line()], ["ahead"])
        joined = "\n".join(self.messages)
        self.assertIn("1 ahead in line", joined)
        self.assertIn("running without it", joined)

    def test_a_taken_numbering_lock_gives_up_at_the_wait_limit_and_the_slot_still_opens(self):
        with self._hold_numbering_lock():
            os.environ[build_slot.WAIT_ENV] = "0.3"
            started = time.monotonic()
            with build_slot.hold("x", self.messages.append) as got:
                self.assertTrue(got)
            self.assertLess(time.monotonic() - started, 5)
        self.assertIn("waiting without a place in line", "\n".join(self.messages))

    def test_a_taken_numbering_lock_skips_the_removal_of_dead_tickets_for_this_poll(self):
        line_dir = build_slot._line_dir(self.lock)
        dead = build_slot_line.join(line_dir, build_slot._process_info("dead"), wait_secs=5)
        os.close(dead._fd)  # the flock goes, as when the waiter dies; the file stays
        waiter = build_slot_line.join(line_dir, build_slot._process_info("waiter"), wait_secs=0.2)
        self.addCleanup(waiter.leave)
        with self._hold_numbering_lock():
            self.assertEqual(waiter.live_tickets_ahead(), 0)
        self.assertTrue(dead.path.exists())
        self.assertEqual(waiter.live_tickets_ahead(), 0)
        self.assertFalse(dead.path.exists())

    @contextlib.contextmanager
    def _hold_numbering_lock(self):
        line_dir = build_slot._line_dir(self.lock)
        line_dir.mkdir(exist_ok=True)
        fd = os.open(line_dir / build_slot_line.NUMBERING_LOCK_FILE, os.O_RDWR | os.O_CREAT, 0o666)
        try:
            build_slot.fcntl.flock(fd, build_slot.fcntl.LOCK_EX)
            yield
        finally:
            os.close(fd)

    def test_a_failed_line_still_takes_the_slot_without_a_place_in_line(self):
        with mock.patch.object(build_slot_line, "join", side_effect=OSError("no line")):
            with build_slot.hold("x", self.messages.append) as got:
                self.assertTrue(got)
        self.assertIn("waiting without a place in line", "\n".join(self.messages))

    def test_uncontended_acquire_and_release(self):
        with build_slot.hold("x", self.messages.append) as got:
            self.assertTrue(got)
            self.assertEqual(os.environ.get(build_slot.HELD_ENV), "1")
        self.assertNotIn(build_slot.HELD_ENV, os.environ)
        self.assertEqual(self.messages, [])
        with build_slot.hold("y", self.messages.append) as got:
            self.assertTrue(got)

    def test_second_holder_waits_and_names_the_first(self):
        proc = self._spawn_holder()
        try:
            os.environ[build_slot.WAIT_ENV] = "1.2"
            with mock.patch.object(build_slot, "POLL_SECS", 0.05):
                with build_slot.hold("waiter", self.messages.append) as got:
                    self.assertFalse(got)  # wait limit passed, ran without the slot
        finally:
            proc.kill()
        joined = "\n".join(self.messages)
        self.assertIn("Waiting for the build slot", joined)
        self.assertIn("holder-label", joined)
        self.assertIn("running without it", joined)

    def test_kill_9_of_the_holder_frees_the_slot(self):
        proc = self._spawn_holder()
        proc.send_signal(signal.SIGKILL)
        proc.wait()
        started = time.monotonic()
        os.environ[build_slot.WAIT_ENV] = "5"
        with build_slot.hold("after-crash", self.messages.append) as got:
            self.assertTrue(got)
        self.assertLess(time.monotonic() - started, 3)
        self.assertFalse([m for m in self.messages if "WARNING" in m])

    def test_waiter_gets_the_slot_when_holder_exits(self):
        proc = self._spawn_holder()
        os.environ[build_slot.WAIT_ENV] = "10"

        def holder_exits_during_the_first_wait(_secs):
            proc.terminate()  # only reached after the waiter found the slot taken
            proc.wait()

        with mock.patch.object(build_slot.time, "sleep", side_effect=holder_exits_during_the_first_wait):
            with build_slot.hold("waiter", self.messages.append) as got:
                self.assertTrue(got)
        self.assertTrue(any("acquired after" in m for m in self.messages))

    def test_disabled_by_environment(self):
        os.environ[build_slot.DISABLE_ENV] = "0"
        with build_slot.hold("x", self.messages.append) as got:
            self.assertFalse(got)
        self.assertFalse(self.lock.exists())

    def test_nested_build_does_not_wait_on_its_parent(self):
        os.environ[build_slot.HELD_ENV] = "1"
        with build_slot.hold("child", self.messages.append) as got:
            self.assertFalse(got)

    def test_unwritable_lock_path_fails_open(self):
        os.environ[build_slot.LOCK_ENV] = str(Path(self.tmp.name) / "missing-dir" / "slot.lock")
        with build_slot.hold("x", self.messages.append) as got:
            self.assertFalse(got)

    def test_maybe_hold_skips_light_commands(self):
        with build_slot.maybe_hold("cargo fmt", "fmt", self.messages.append) as got:
            self.assertFalse(got)
        self.assertFalse(self.lock.exists())
        with build_slot.maybe_hold("cargo check", "check", self.messages.append) as got:
            self.assertTrue(got)


@unittest.skipIf(build_slot.fcntl is None, "the slot needs fcntl")
class StatusTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.lock = Path(self.tmp.name) / "slot.lock"
        patcher = mock.patch.dict(os.environ, {build_slot.LOCK_ENV: str(self.lock)})
        patcher.start()
        self.addCleanup(patcher.stop)
        self.out: list[str] = []

    def _hold_exclusively(self):
        fd = os.open(self.lock, os.O_RDWR | os.O_CREAT, 0o666)
        self.addCleanup(os.close, fd)
        build_slot.fcntl.flock(fd, build_slot.fcntl.LOCK_EX | build_slot.fcntl.LOCK_NB)

    def _write_holder(self, pid: int, label: str = "holder-label") -> None:
        build_slot._holder_path(self.lock).write_text(
            json.dumps({"pid": pid, "cwd": "/tmp/checkout", "label": label, "since": time.time()})
        )

    def _dead_pid(self) -> int:
        proc = subprocess.Popen([sys.executable, "-c", "pass"])
        proc.wait()
        return proc.pid

    def test_free_slot_reports_free_without_creating_the_lock(self):
        self.assertEqual(build_slot.slot_status(self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])
        self.assertFalse(self.lock.exists())

    def test_held_flock_names_the_live_holder(self):
        self._hold_exclusively()
        self._write_holder(os.getpid(), "live-holder")
        self.assertEqual(build_slot.slot_status(self.out.append), 1)
        joined = "\n".join(self.out)
        self.assertIn("Build slot: held by", joined)
        self.assertIn("live-holder", joined)
        self.assertIn(f"pid {os.getpid()}", joined)

    def test_free_with_leftover_holder_of_a_dead_pid_gives_one_verdict(self):
        self._write_holder(self._dead_pid(), "ghost")
        self.assertEqual(build_slot.slot_status(self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])

    def test_dead_recorded_pid_never_flips_a_held_verdict(self):
        self._hold_exclusively()
        self._write_holder(self._dead_pid(), "ghost")
        self.assertEqual(build_slot.slot_status(self.out.append), 1)
        self.assertIn("flock held by an unrecorded process", "\n".join(self.out))

    def test_status_lists_the_waiters_in_line_order(self):
        self._hold_exclusively()
        self._write_holder(os.getpid(), "live-holder")
        line_dir = build_slot._line_dir(self.lock)
        for label in ("first-waiter", "second-waiter"):
            ticket = build_slot_line.join(line_dir, build_slot._process_info(label), wait_secs=5)
            self.addCleanup(ticket.leave)
        self.assertEqual(build_slot.slot_status(self.out.append), 1)
        self.assertEqual(self.out[1], "Waiting in line: 2.")
        self.assertIn("1. 'first-waiter'", self.out[2])
        self.assertIn("2. 'second-waiter'", self.out[3])

    def test_status_leaves_out_a_dead_waiter(self):
        self._hold_exclusively()
        dead = self._spawn_waiter("gone", Path(self.tmp.name) / "order.txt")
        dead.send_signal(signal.SIGKILL)
        dead.wait()
        self.assertEqual(len(list(build_slot._line_dir(self.lock).glob("ticket-*"))), 1)
        self.assertEqual(build_slot.slot_status(self.out.append), 1)
        self.assertEqual(self.out, ["Build slot: held."])

    def test_missing_holder_still_reports_held(self):
        self._hold_exclusively()
        self.assertEqual(build_slot.slot_status(self.out.append), 1)
        self.assertEqual(self.out, ["Build slot: held."])

    def test_unreadable_holder_is_ignored(self):
        build_slot._holder_path(self.lock).write_text("{not json")
        self.assertEqual(build_slot.slot_status(self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])

    def test_unexpected_status_failure_exits_two(self):
        stream = io.StringIO()
        with mock.patch.object(build_slot, "probe_shared_lock", side_effect=RuntimeError("boom")):
            with contextlib.redirect_stdout(stream):
                code = build_slot.main(["--status"])
        self.assertEqual(code, 2)
        self.assertIn("Build slot status error", stream.getvalue())

    def test_missing_status_flag_exits_two(self):
        stream = io.StringIO()
        with contextlib.redirect_stdout(stream):
            self.assertEqual(build_slot.main([]), 2)

    def test_cli_status_exit_codes(self):
        script = str(SCRIPTS / "build_slot.py")
        free = subprocess.run(
            [sys.executable, script, "--status"],
            capture_output=True,
            text=True,
            env=os.environ.copy(),
        )
        self.assertEqual(free.returncode, 0)
        self.assertIn("Build slot: free.", free.stdout)

        self._hold_exclusively()
        held = subprocess.run(
            [sys.executable, script, "--status"],
            capture_output=True,
            text=True,
            env=os.environ.copy(),
        )
        self.assertEqual(held.returncode, 1)
        self.assertIn("Build slot: held", held.stdout)


if __name__ == "__main__":
    unittest.main()
