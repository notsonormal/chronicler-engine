"""Unit tests for scripts/machine_slot.py and its line, scripts/machine_slot_line.py."""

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

import machine_profile  # noqa: E402
import machine_slot  # noqa: E402
import machine_slot_line  # noqa: E402

_HOLDER = """
import sys, time
sys.path.insert(0, {scripts!r})
import machine_slot
with machine_slot.hold(machine_slot.{slot}, {label!r}, lambda m: None) as got:
    print("ready" if got else "failed", flush=True)
    time.sleep(60)
"""

_WAITER = """
import sys, time
sys.path.insert(0, {scripts!r})
import machine_slot
machine_slot.POLL_SECS = {poll_secs!r}
with machine_slot.hold(machine_slot.{slot}, {label!r}, lambda m: None) as got:
    with open({record!r}, "a") as fh:
        fh.write({label!r} + (" got" if got else " failed") + "\\n")
    time.sleep({hold_secs!r})
"""


def isolate_slots(testcase: unittest.TestCase, tmp: Path, machine: str = "minipc") -> Path:
    """Points every slot at a lock in ``tmp``, pins the machine profile, and clears slot settings; returns the build slot's lock."""
    env = {slot.lock_env: str(tmp / f"{slot.name}-slot.lock") for slot in machine_slot.SLOTS}
    env[machine_profile.MACHINE_ENV] = machine
    patcher = mock.patch.dict(os.environ, env)
    patcher.start()
    testcase.addCleanup(patcher.stop)
    for slot in machine_slot.SLOTS:
        for key in (slot.held_env, slot.disable_env, slot.wait_env, slot.capacity_env):
            os.environ.pop(key, None)
    return machine_slot.BUILD.lock_path()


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
            self.assertTrue(machine_slot.is_heavy(cmd), cmd)

    def test_light_steps_are_not_heavy(self):
        for cmd in ("cargo fmt", "python scripts/validate_docs.py", "", "python build.py"):
            self.assertFalse(machine_slot.is_heavy(cmd), cmd)


class WaiterSpawning:
    """Needs ``self.slot``, ``self.lock`` and ``self.tmp``; spawns processes that hold the slot or wait for it in line."""

    def _line(self) -> list[dict]:
        return machine_slot_line.waiters(self.slot.line_dir())

    def _wait_for_line_length(self, length: int) -> None:
        deadline = time.monotonic() + 10
        while len(self._line()) != length:
            self.assertLess(time.monotonic(), deadline, f"the line never reached {length} waiters")
            time.sleep(0.02)

    def _spawn_holder(self, label: str = "holder-label", slot: machine_slot.Slot | None = None) -> subprocess.Popen:
        """The holder holds a place when this returns."""
        script = _HOLDER.format(scripts=str(SCRIPTS), slot=(slot or self.slot).name.upper(), label=label)
        proc = subprocess.Popen(
            [sys.executable, "-c", script],
            stdout=subprocess.PIPE,
            text=True,
            env=os.environ.copy(),
        )
        self.addCleanup(lambda: (proc.kill(), proc.wait(), proc.stdout.close()))
        self.assertEqual(proc.stdout.readline().strip(), "ready")
        return proc

    def _spawn_waiter(
        self, label: str, record: Path, hold_secs: float = 0.2, poll_secs: float = 0.05
    ) -> subprocess.Popen:
        """The waiter is in line when this returns, so waiters spawned one after another ask in order."""
        joined = len(self._line())
        script = _WAITER.format(
            scripts=str(SCRIPTS),
            slot=self.slot.name.upper(),
            label=label,
            record=str(record),
            hold_secs=hold_secs,
            poll_secs=poll_secs,
        )
        env = {key: value for key, value in os.environ.items() if key != self.slot.held_env}
        proc = subprocess.Popen([sys.executable, "-c", script], env=env)
        self.addCleanup(lambda: (proc.kill(), proc.wait()))
        self._wait_for_line_length(joined + 1)
        return proc


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class SlotTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.slot = machine_slot.BUILD
        self.lock = isolate_slots(self, Path(self.tmp.name))
        self.messages: list[str] = []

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
        with machine_slot.hold(self.slot, "repeat", self.messages.append):
            waiter = self._spawn_waiter("waiter", record, hold_secs=0.5)
        with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
            with machine_slot.hold(self.slot, "repeat", self.messages.append) as got:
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
        tickets = list(self.slot.line_dir().glob("ticket-*"))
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
        while not machine_slot_line._process_is_stopped(pid):
            self.assertLess(time.monotonic(), deadline, "the process never stopped")
            time.sleep(0.02)

    def test_waiter_behind_a_live_waiter_fails_open_after_the_wait_limit_and_leaves_the_line(self):
        self._spawn_holder()
        self._spawn_waiter("ahead", Path(self.tmp.name) / "order.txt")
        os.environ[self.slot.wait_env] = "0.5"
        with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
            with machine_slot.hold(self.slot, "behind", self.messages.append) as got:
                self.assertFalse(got)
                self.assertEqual([info["label"] for info in self._line()], ["ahead"])
        joined = "\n".join(self.messages)
        self.assertIn("1 ahead in line", joined)
        self.assertIn("running without it", joined)

    def test_a_taken_numbering_lock_gives_up_at_the_wait_limit_and_the_slot_still_opens(self):
        with self._hold_numbering_lock():
            os.environ[self.slot.wait_env] = "0.3"
            started = time.monotonic()
            with machine_slot.hold(self.slot, "x", self.messages.append) as got:
                self.assertTrue(got)
            self.assertLess(time.monotonic() - started, 5)
        self.assertIn("waiting without a ticket", "\n".join(self.messages))

    def test_a_taken_numbering_lock_skips_the_removal_of_dead_tickets_for_this_poll(self):
        line_dir = self.slot.line_dir()
        dead = machine_slot_line.join(line_dir, machine_slot._process_info("dead"), wait_secs=5)
        os.close(dead._fd)  # the flock goes, as when the waiter dies; the file stays
        waiter = machine_slot_line.join(line_dir, machine_slot._process_info("waiter"), wait_secs=0.2)
        self.addCleanup(waiter.leave)
        with self._hold_numbering_lock():
            self.assertEqual(waiter.live_tickets_ahead(), 0)
        self.assertTrue(dead.path.exists())
        self.assertEqual(waiter.live_tickets_ahead(), 0)
        self.assertFalse(dead.path.exists())

    @contextlib.contextmanager
    def _hold_numbering_lock(self):
        line_dir = self.slot.line_dir()
        line_dir.mkdir(exist_ok=True)
        fd = os.open(line_dir / machine_slot_line.NUMBERING_LOCK_FILE, os.O_RDWR | os.O_CREAT, 0o666)
        try:
            machine_slot.fcntl.flock(fd, machine_slot.fcntl.LOCK_EX)
            yield
        finally:
            os.close(fd)

    def test_a_failed_line_still_takes_the_slot_without_a_ticket(self):
        with mock.patch.object(machine_slot_line, "join", side_effect=OSError("no line")):
            with machine_slot.hold(self.slot, "x", self.messages.append) as got:
                self.assertTrue(got)
        self.assertIn("waiting without a ticket", "\n".join(self.messages))

    def test_uncontended_acquire_and_release(self):
        with machine_slot.hold(self.slot, "x", self.messages.append) as got:
            self.assertTrue(got)
            self.assertEqual(os.environ.get(self.slot.held_env), "1")
        self.assertNotIn(self.slot.held_env, os.environ)
        self.assertEqual(self.messages, [])
        with machine_slot.hold(self.slot, "y", self.messages.append) as got:
            self.assertTrue(got)

    def test_second_holder_waits_and_names_the_first(self):
        proc = self._spawn_holder()
        try:
            os.environ[self.slot.wait_env] = "1.2"
            with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
                with machine_slot.hold(self.slot, "waiter", self.messages.append) as got:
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
        os.environ[self.slot.wait_env] = "5"
        with machine_slot.hold(self.slot, "after-crash", self.messages.append) as got:
            self.assertTrue(got)
        self.assertLess(time.monotonic() - started, 3)
        self.assertFalse([m for m in self.messages if "WARNING" in m])

    def test_waiter_gets_the_slot_when_holder_exits(self):
        proc = self._spawn_holder()
        os.environ[self.slot.wait_env] = "10"

        def holder_exits_during_the_first_wait(_secs):
            proc.terminate()  # only reached after the waiter found the slot taken
            proc.wait()

        with mock.patch.object(machine_slot.time, "sleep", side_effect=holder_exits_during_the_first_wait):
            with machine_slot.hold(self.slot, "waiter", self.messages.append) as got:
                self.assertTrue(got)
        self.assertTrue(any("acquired after" in m for m in self.messages))

    def test_disabled_by_environment(self):
        os.environ[self.slot.disable_env] = "0"
        with machine_slot.hold(self.slot, "x", self.messages.append) as got:
            self.assertFalse(got)
        self.assertFalse(self.lock.exists())

    def test_nested_build_does_not_wait_on_its_parent(self):
        os.environ[self.slot.held_env] = "1"
        with machine_slot.hold(self.slot, "child", self.messages.append) as got:
            self.assertFalse(got)

    def test_unwritable_lock_path_fails_open(self):
        os.environ[self.slot.lock_env] = str(Path(self.tmp.name) / "missing-dir" / "slot.lock")
        with machine_slot.hold(self.slot, "x", self.messages.append) as got:
            self.assertFalse(got)

    def test_a_place_that_cannot_be_opened_warns_and_runs_the_step_without_the_slot(self):
        with mock.patch.object(machine_slot.os, "open", side_effect=OSError("no place file")):
            with machine_slot.hold(self.slot, "x", self.messages.append) as got:
                self.assertFalse(got)
        self.assertIn("could not open the places of the build slot", "\n".join(self.messages))

    def test_a_lock_error_warns_and_runs_the_step_without_the_slot(self):
        def refuse(_fd, _operation):
            raise OSError("flock is unavailable here")

        fake_fcntl = mock.Mock(
            flock=refuse,
            LOCK_EX=machine_slot.fcntl.LOCK_EX,
            LOCK_NB=machine_slot.fcntl.LOCK_NB,
            LOCK_UN=machine_slot.fcntl.LOCK_UN,
        )
        with mock.patch.object(machine_slot, "fcntl", fake_fcntl):
            with machine_slot.hold(self.slot, "x", self.messages.append) as got:
                self.assertFalse(got)
        self.assertIn("could not lock a place of the build slot", "\n".join(self.messages))

    def test_maybe_hold_skips_light_commands(self):
        with machine_slot.maybe_hold_build("cargo fmt", "fmt", self.messages.append) as got:
            self.assertFalse(got)
        self.assertFalse(self.lock.exists())
        with machine_slot.maybe_hold_build("cargo check", "check", self.messages.append) as got:
            self.assertTrue(got)


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class StatusTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.slot = machine_slot.BUILD
        self.lock = isolate_slots(self, Path(self.tmp.name))
        self.out: list[str] = []

    def _hold_exclusively(self):
        fd = os.open(self.lock, os.O_RDWR | os.O_CREAT, 0o666)
        self.addCleanup(os.close, fd)
        machine_slot.fcntl.flock(fd, machine_slot.fcntl.LOCK_EX | machine_slot.fcntl.LOCK_NB)

    def _write_holder(self, pid: int, label: str = "holder-label") -> None:
        machine_slot._holder_path(self.lock).write_text(
            json.dumps({"pid": pid, "cwd": "/tmp/checkout", "label": label, "since": time.time()})
        )

    def _dead_pid(self) -> int:
        proc = subprocess.Popen([sys.executable, "-c", "pass"])
        proc.wait()
        return proc.pid

    def test_free_slot_reports_free_without_creating_the_lock(self):
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])
        self.assertFalse(self.lock.exists())

    def test_held_flock_names_the_live_holder(self):
        self._hold_exclusively()
        self._write_holder(os.getpid(), "live-holder")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        joined = "\n".join(self.out)
        self.assertIn("Build slot: held by", joined)
        self.assertIn("live-holder", joined)
        self.assertIn(f"pid {os.getpid()}", joined)

    def test_free_with_leftover_holder_of_a_dead_pid_gives_one_verdict(self):
        self._write_holder(self._dead_pid(), "ghost")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])

    def test_dead_recorded_pid_never_flips_a_held_verdict(self):
        self._hold_exclusively()
        self._write_holder(self._dead_pid(), "ghost")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        self.assertIn("flock held by an unrecorded process", "\n".join(self.out))

    def test_status_lists_the_waiters_in_line_order(self):
        self._hold_exclusively()
        self._write_holder(os.getpid(), "live-holder")
        line_dir = self.slot.line_dir()
        for label in ("first-waiter", "second-waiter"):
            ticket = machine_slot_line.join(line_dir, machine_slot._process_info(label), wait_secs=5)
            self.addCleanup(ticket.leave)
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        self.assertEqual(self.out[1], "Waiting in line (2):")
        self.assertIn("1. 'first-waiter'", self.out[2])
        self.assertIn("2. 'second-waiter'", self.out[3])

    def test_status_leaves_out_a_dead_waiter(self):
        self._hold_exclusively()
        dead = self._spawn_waiter("gone", Path(self.tmp.name) / "order.txt")
        dead.send_signal(signal.SIGKILL)
        dead.wait()
        self.assertEqual(len(list(self.slot.line_dir().glob("ticket-*"))), 1)
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        self.assertEqual(self.out, ["Build slot: held."])

    def test_missing_holder_still_reports_held(self):
        self._hold_exclusively()
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        self.assertEqual(self.out, ["Build slot: held."])

    def test_unreadable_holder_is_ignored(self):
        machine_slot._holder_path(self.lock).write_text("{not json")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 0)
        self.assertEqual(self.out, ["Build slot: free."])

    def test_unexpected_status_failure_exits_two(self):
        stream = io.StringIO()
        with mock.patch.object(machine_slot, "probe_shared_lock", side_effect=RuntimeError("boom")):
            with contextlib.redirect_stdout(stream):
                code = machine_slot.main(["--status"])
        self.assertEqual(code, 2)
        self.assertIn("Build slot status error", stream.getvalue())

    def test_missing_status_flag_exits_two(self):
        stream = io.StringIO()
        with contextlib.redirect_stdout(stream):
            self.assertEqual(machine_slot.main([]), 2)

    def test_cli_status_exit_codes(self):
        script = str(SCRIPTS / "machine_slot.py")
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


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class NamedSlotTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.slot = machine_slot.BROWSER
        self.lock = isolate_slots(self, Path(self.tmp.name))
        self.messages: list[str] = []

    def test_default_lock_paths_keep_the_build_slot_path_and_give_the_browser_slot_its_own(self):
        for slot in machine_slot.SLOTS:
            os.environ.pop(slot.lock_env)
        tmp = Path(tempfile.gettempdir())
        self.assertEqual(machine_slot.BUILD.lock_path(), tmp / f"chronicler-engine-build-slot-{os.getuid()}.lock")
        self.assertEqual(machine_slot.BROWSER.lock_path(), tmp / f"chronicler-engine-browser-slot-{os.getuid()}.lock")

    def test_the_build_slot_settings_keep_their_names(self):
        build = machine_slot.BUILD
        self.assertEqual(
            (build.disable_env, build.wait_env, build.lock_env, build.held_env),
            ("CHRONICLER_BUILD_SLOT", "CHRONICLER_BUILD_SLOT_WAIT", "CHRONICLER_BUILD_SLOT_LOCK", "CHRONICLER_BUILD_SLOT_HELD"),
        )

    def test_disabling_the_build_slot_leaves_the_browser_slot_on(self):
        os.environ[machine_slot.BUILD.disable_env] = "0"
        with machine_slot.hold(machine_slot.BUILD, "compile", self.messages.append) as build_held:
            self.assertFalse(build_held)
        with machine_slot.hold(machine_slot.BROWSER, "browser run", self.messages.append) as browser_held:
            self.assertTrue(browser_held)

    def test_a_holder_of_the_build_slot_still_takes_the_browser_slot(self):
        with machine_slot.hold(machine_slot.BUILD, "coverage", self.messages.append) as build_held:
            self.assertNotIn(machine_slot.BROWSER.held_env, os.environ)
            with machine_slot.hold(machine_slot.BROWSER, "coverage", self.messages.append) as browser_held:
                self.assertEqual((build_held, browser_held), (True, True))
        self.assertEqual(self.messages, [])

    def test_a_build_slot_held_by_another_process_does_not_block_the_browser_slot(self):
        self._spawn_holder("compile in another checkout", machine_slot.BUILD)
        os.environ[machine_slot.BROWSER.wait_env] = "5"
        started = time.monotonic()
        with machine_slot.hold(machine_slot.BROWSER, "browser run", self.messages.append) as got:
            self.assertTrue(got)
        self.assertLess(time.monotonic() - started, 3)
        self.assertEqual(self.messages, [])

    def test_a_browser_run_waits_naming_the_holder_and_fails_open_after_its_own_wait_limit(self):
        self._spawn_holder("first browser run")
        os.environ[machine_slot.BROWSER.wait_env] = "1"
        os.environ[machine_slot.BUILD.wait_env] = "0"
        with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
            with machine_slot.hold(machine_slot.BROWSER, "second browser run", self.messages.append) as got:
                self.assertFalse(got)
        self.assertTrue(self.messages[0].startswith("Waiting for the browser slot (0 ahead in line; waited 0s). Held by 'first browser run'"))
        self.assertEqual(self.messages[-1], "WARNING: waited 1s for the browser slot; running without it.")


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class CapacityTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.slot = machine_slot.BROWSER
        self.lock = isolate_slots(self, Path(self.tmp.name))
        os.environ[self.slot.capacity_env] = "2"
        self.messages: list[str] = []

    def test_the_capacity_defaults_to_one_and_ignores_a_bad_value(self):
        for value, expected in ((None, 1), ("3", 3), ("0", 1), ("-2", 1), ("many", 1)):
            if value is None:
                os.environ.pop(self.slot.capacity_env)
            else:
                os.environ[self.slot.capacity_env] = value
            self.assertEqual(self.slot.capacity(), expected, value)

    def test_two_runs_hold_a_slot_of_capacity_two_at_once(self):
        self._spawn_holder("first")
        os.environ[self.slot.wait_env] = "5"
        with machine_slot.hold(self.slot, "second", self.messages.append) as got:
            self.assertTrue(got)
            self.assertEqual(json.loads(machine_slot._holder_path(self.slot.place_paths(2)[1]).read_text())["label"], "second")
        self.assertEqual(self.messages, [])

    def test_a_third_run_waits_and_names_both_holders(self):
        self._spawn_holder("first")
        self._spawn_holder("second")
        os.environ[self.slot.wait_env] = "0.5"
        with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
            with machine_slot.hold(self.slot, "third", self.messages.append) as got:
                self.assertFalse(got)
        self.assertRegex(self.messages[0], r"Held by 'first' .*; 'second' ")

    def test_a_killed_holder_frees_its_place(self):
        first = self._spawn_holder("first")
        self._spawn_holder("second")
        first.send_signal(signal.SIGKILL)
        first.wait()
        os.environ[self.slot.wait_env] = "5"
        started = time.monotonic()
        with machine_slot.hold(self.slot, "third", self.messages.append) as got:
            self.assertTrue(got)
        self.assertLess(time.monotonic() - started, 3)

    def test_one_freed_place_goes_to_the_waiters_in_the_order_they_asked(self):
        first_holder = self._spawn_holder("holder one")
        self._spawn_holder("holder two")
        record = Path(self.tmp.name) / "order.txt"
        waiters = [
            self._spawn_waiter(label, record, hold_secs=0.3, poll_secs=poll)
            for label, poll in (("first", 0.4), ("second", 0.1), ("third", 0.02))
        ]
        first_holder.kill()
        for proc in waiters:
            self.assertEqual(proc.wait(timeout=20), 0)
        self.assertEqual(record.read_text().splitlines(), ["first got", "second got", "third got"])

    def test_two_freed_places_go_to_the_two_waiters_that_asked_first(self):
        holders = [self._spawn_holder("holder one"), self._spawn_holder("holder two")]
        record = Path(self.tmp.name) / "order.txt"
        waiters = [
            self._spawn_waiter(label, record, hold_secs=0.5, poll_secs=poll)
            for label, poll in (("first", 0.2), ("second", 0.1), ("third", 0.02))
        ]
        for holder in holders:
            holder.kill()
        for proc in waiters:
            self.assertEqual(proc.wait(timeout=20), 0)
        lines = record.read_text().splitlines()
        self.assertEqual((sorted(lines[:2]), lines[2]), (["first got", "second got"], "third got"))


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class PlacesStatusTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        isolate_slots(self, Path(self.tmp.name))
        self.slot = machine_slot.BROWSER
        self.out: list[str] = []

    def _hold_place(self, place: Path, label: str) -> None:
        fd = os.open(place, os.O_RDWR | os.O_CREAT, 0o666)
        self.addCleanup(os.close, fd)
        machine_slot.fcntl.flock(fd, machine_slot.fcntl.LOCK_EX | machine_slot.fcntl.LOCK_NB)
        machine_slot._holder_path(place).write_text(
            json.dumps({"pid": os.getpid(), "cwd": "/tmp/checkout", "label": label, "since": time.time()})
        )

    def test_a_slot_of_capacity_two_lists_its_held_places_and_is_full_only_when_both_are_held(self):
        os.environ[self.slot.capacity_env] = "2"
        first, second = self.slot.place_paths(2)
        self._hold_place(first, "first run")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 0)
        self.assertEqual(self.out[0], "Browser slot: 1 of 2 places held.")
        self.assertIn("place 1: held by 'first run'", self.out[1])
        self._hold_place(second, "second run")
        self.out.clear()
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 1)
        self.assertEqual(self.out[0], "Browser slot: 2 of 2 places held.")
        self.assertIn("place 2: held by 'second run'", self.out[2])

    def test_a_place_beyond_the_reader_capacity_is_reported_and_leaves_the_slot_free(self):
        self._hold_place(self.slot.place_paths(2)[1], "run with capacity two")
        self.assertEqual(machine_slot.slot_status(self.slot, self.out.append), 0)
        self.assertEqual(self.out[0], "Browser slot: 1 of 1 places held.")
        self.assertIn("place 2 (beyond the capacity of 1): held by 'run with capacity two'", self.out[1])

    def test_the_cli_reports_both_slots_and_exits_one_when_one_is_full(self):
        stream = io.StringIO()
        with contextlib.redirect_stdout(stream):
            self.assertEqual(machine_slot.main(["--status"]), 0)
        self.assertEqual(stream.getvalue().splitlines(), ["Build slot: free.", "Browser slot: free."])
        self._hold_place(self.slot.lock_path(), "browser run")
        stream = io.StringIO()
        with contextlib.redirect_stdout(stream):
            self.assertEqual(machine_slot.main(["--status"]), 1)
            self.assertEqual(machine_slot.main(["--status", "--slot", "build"]), 0)
        lines = stream.getvalue().splitlines()
        self.assertEqual(lines[0], "Build slot: free.")
        self.assertIn("Browser slot: held by 'browser run'", lines[1])
        self.assertEqual(lines[2:], ["Build slot: free."])


@unittest.skipIf(machine_slot.fcntl is None, "the slot needs fcntl")
class MachineProfileSlotTests(WaiterSpawning, unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.slot = machine_slot.BUILD
        isolate_slots(self, Path(self.tmp.name), machine="wsl")
        self.messages: list[str] = []

    def test_wsl_profile_sets_build_capacity_to_three_and_browser_to_one(self):
        self.assertEqual(machine_slot.BUILD.capacity(), 3)
        self.assertEqual(machine_slot.BROWSER.capacity(), 1)

        build_out: list[str] = []
        browser_out: list[str] = []
        self.assertEqual(machine_slot.slot_status(machine_slot.BUILD, build_out.append), 0)
        self.assertEqual(machine_slot.slot_status(machine_slot.BROWSER, browser_out.append), 0)
        self.assertEqual(build_out, ["Build slot: 0 of 3 places held."])
        self.assertEqual(browser_out, ["Browser slot: free."])

    def test_capacity_env_overrides_wsl_profile_and_invalid_falls_back_to_profile(self):
        os.environ[machine_slot.BUILD.capacity_env] = "1"
        self.assertEqual(machine_slot.BUILD.capacity(), 1)
        out: list[str] = []
        self.assertEqual(machine_slot.slot_status(machine_slot.BUILD, out.append), 0)
        self.assertEqual(out, ["Build slot: free."])

        for bad in ("", "0", "-2", "many"):
            os.environ[machine_slot.BUILD.capacity_env] = bad
            self.assertEqual(machine_slot.BUILD.capacity(), 3, repr(bad))

    def test_wsl_build_slot_allows_three_holders_and_blocks_the_fourth(self):
        self._spawn_holder("first")
        self._spawn_holder("second")
        self._spawn_holder("third")

        out: list[str] = []
        self.assertEqual(machine_slot.slot_status(self.slot, out.append), 1)
        self.assertEqual(out[0], "Build slot: 3 of 3 places held.")

        os.environ[self.slot.wait_env] = "0.5"
        with mock.patch.object(machine_slot, "POLL_SECS", 0.05):
            with machine_slot.hold(self.slot, "fourth", self.messages.append) as got:
                self.assertFalse(got)
        self.assertRegex(self.messages[0], r"Held by 'first' .*; 'second' .*; 'third' ")
        self.assertEqual(self.messages[-1], "WARNING: waited 0s for the build slot; running without it.")


if __name__ == "__main__":
    unittest.main()
