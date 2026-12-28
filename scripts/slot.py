#!/usr/bin/env python3
"""Shared `flock`-based machine slot used by `browser_slot.py` and `gate_slot.py`.

Settings for prefix `P`:
- `P=0`: disable the slot.
- `P_LOCK`: lock file path (default `<tempdir>/<lock_stem>-<uid>.lock`).
- `P_WAIT`: wait limit in seconds (default 1800).
- `P_HELD`: set while holding the slot so child processes do not wait on their parent.

Warns and continues without the slot on timeout or lock error.
"""

import argparse
import contextlib
import fcntl
import json
import os
import signal
import subprocess
import sys
import tempfile
import time
from pathlib import Path

DEFAULT_WAIT_SECS = 1800.0
STATUS_EVERY_SECS = 30.0


class _Tick(Exception):
    """The status timer fired while the lock call was blocked."""


class Slot:
    def __init__(self, prefix: str, name: str, lock_stem: str, default_label: str):
        self.prefix = prefix
        self.name = name
        self.lock_stem = lock_stem
        self.default_label = default_label

    def lock_path(self) -> Path:
        override = os.environ.get(f"{self.prefix}_LOCK")
        if override:
            return Path(override)
        return Path(tempfile.gettempdir()) / f"{self.lock_stem}-{os.getuid()}.lock"

    @staticmethod
    def _holder_file(lock: Path) -> Path:
        return lock.with_suffix(".holder")

    def _holder(self, lock: Path) -> str:
        try:
            info = json.loads(self._holder_file(lock).read_text())
            age = int(time.time() - info["since"])
            return f"{info['label']!r} in {info['cwd']} (pid {info['pid']}, running {age}s)"
        except Exception:
            return "a process that left no record"

    def _wait_limit(self) -> float:
        try:
            return float(os.environ.get(f"{self.prefix}_WAIT", DEFAULT_WAIT_SECS))
        except ValueError:
            return DEFAULT_WAIT_SECS

    def _acquire(self, fd: int, lock: Path, echo) -> bool:
        start = time.monotonic()
        limit = self._wait_limit()
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return True
        except BlockingIOError:
            pass
        except OSError as error:
            echo(f"WARNING: could not lock the {self.name} ({error}); running without it.")
            return False

        def tick(*_):
            raise _Tick

        previous = signal.signal(signal.SIGALRM, tick)
        try:
            while True:
                waited = time.monotonic() - start
                if waited >= limit:
                    echo(f"WARNING: waited {int(waited)}s for the {self.name}; running without it.")
                    return False
                echo(f"Waiting for the {self.name} (waited {int(waited)}s). Held by {self._holder(lock)}.")
                signal.setitimer(signal.ITIMER_REAL, min(STATUS_EVERY_SECS, limit - waited))
                try:
                    fcntl.flock(fd, fcntl.LOCK_EX)
                    echo(f"The {self.name} acquired after {int(time.monotonic() - start)}s.")
                    return True
                except _Tick:
                    continue
                except OSError as error:
                    echo(f"WARNING: could not lock the {self.name} ({error}); running without it.")
                    return False
                finally:
                    signal.setitimer(signal.ITIMER_REAL, 0)
        finally:
            signal.signal(signal.SIGALRM, previous)

    @contextlib.contextmanager
    def hold(self, label: str, echo=lambda text: print(text, flush=True)):
        if os.environ.get(self.prefix) == "0" or os.environ.get(f"{self.prefix}_HELD"):
            yield False
            return
        lock = self.lock_path()
        try:
            fd = os.open(lock, os.O_RDWR | os.O_CREAT, 0o666)
        except OSError as error:
            echo(f"WARNING: could not open the {self.name} ({error}); running without it.")
            yield False
            return
        try:
            held = self._acquire(fd, lock, echo)
            if held:
                record = {"pid": os.getpid(), "cwd": os.getcwd(), "label": label, "since": time.time()}
                with contextlib.suppress(OSError):
                    self._holder_file(lock).write_text(json.dumps(record))
            os.environ[f"{self.prefix}_HELD"] = "1"
            try:
                yield held
            finally:
                os.environ.pop(f"{self.prefix}_HELD", None)
                if held:
                    with contextlib.suppress(OSError):
                        self._holder_file(lock).unlink()
                    with contextlib.suppress(OSError):
                        fcntl.flock(fd, fcntl.LOCK_UN)
        finally:
            os.close(fd)

    def main(self, description: str, script: str) -> int:
        parser = argparse.ArgumentParser(description=description)
        parser.add_argument("--label", default=self.default_label, help="what the holder record says")
        parser.add_argument("command", nargs=argparse.REMAINDER, help="after --")
        args = parser.parse_args()
        command = args.command[1:] if args.command[:1] == ["--"] else args.command
        if not command:
            parser.error(f"no command: python3 scripts/{script} -- <command>")
        with self.hold(args.label):
            child = subprocess.Popen(command)
            # Forward signals so the slot remains locked until the child exits.
            for number in (signal.SIGINT, signal.SIGTERM, signal.SIGHUP):
                signal.signal(number, lambda received, _frame: child.send_signal(received))
            code = child.wait()
        return code if code >= 0 else 128 - code


if __name__ == "__main__":
    sys.exit("slot.py is a library: run browser_slot.py or gate_slot.py")
