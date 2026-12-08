"""Checkout lock: one ``build.py`` cargo step of a checkout at a time, its test run included.

The machine-wide build slot (``scripts/machine_slot.py``) covers only the compile of a step, so a
test run goes on after the slot is free. Two things of the checkout must not change under that
run, and this lock keeps them still:

- The test binaries and the engine binary in the checkout's target dir. nextest starts the binary
  again for each test, and a browser test starts the engine binary. A build of the same checkout
  would relink them in the middle of the run.
- The nextest JUnit report. nextest writes it to one path per checkout and profile, and nextest
  0.9 has no option or variable that moves its store per run.

A step takes this lock before the slot and keeps it until its test run ends, so a holder of the
slot never waits for this lock. The kernel releases the ``flock`` when the holder dies. It never
fails open: a run without it could read another run's report or test a half-relinked binary.
"""

from __future__ import annotations

import contextlib
import os
from pathlib import Path
from typing import Callable, Iterator

try:
    import fcntl
except ImportError:  # Windows has no fcntl; the lock is a no-op there.
    fcntl = None

LOCK_FILE = "checkout.lock"


def lock_path(cargo_target_dir: Path) -> Path:
    """One lock per target dir, and each checkout has its own target dir."""
    return cargo_target_dir / LOCK_FILE


def _holder_label(fd: int) -> str:
    with contextlib.suppress(OSError):
        return os.pread(fd, 512, 0).decode("utf-8", "replace").strip()
    return ""


def _record_holder(fd: int, label: str) -> None:
    with contextlib.suppress(OSError):
        os.ftruncate(fd, 0)
        os.pwrite(fd, f"{label} (pid {os.getpid()})\n".encode(), 0)


@contextlib.contextmanager
def hold(lock: Path, label: str, echo: Callable[[str], None] = print) -> Iterator[None]:
    """The lock file holds the label of its holder, for the line of a step that waits."""
    if fcntl is None:
        yield
        return
    lock.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(lock, os.O_RDWR | os.O_CREAT, 0o666)
    try:
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
        except BlockingIOError:
            holder = _holder_label(fd)
            suffix = f" Held by {holder!r}." if holder else ""
            echo(f"Waiting for the checkout lock (another cargo step of this checkout is running).{suffix}")
            fcntl.flock(fd, fcntl.LOCK_EX)
            echo("Checkout lock acquired.")
        _record_holder(fd, label)
        yield
    finally:
        os.close(fd)
