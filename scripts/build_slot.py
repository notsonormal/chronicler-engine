"""Machine-wide build slot: one cargo compile at a time across all checkouts.

Overlapping builds overrun the container's memory cap. A run of test binaries that are already
built takes no slot, because it needs a small part of a build's memory (``ENVIRONMENT.md``). So a
nextest step of ``build.py`` and a mutant of a mutation run hold the slot for their build only
(``scripts/nextest_reuse.py``). The coverage step (``cargo llvm-cov nextest``) holds it for its
whole run. The ``flock`` is released by the kernel when the holder dies.

Waiters get the slot in the order in which they asked, across processes and checkouts: each waiter
holds a ticket in the slot's line (``scripts/build_slot_line.py``, which has the race analysis).
So a run of many short holds, such as a mutation run, takes its turn behind a build that already
waits. A waiter that dies leaves a ticket with a free ``flock``, and the line skips it. If the line
itself fails, the waiter warns and waits for the slot without a place in line.

It fails open: a lock error, or ``CHRONICLER_BUILD_SLOT_WAIT`` seconds (default
1800, per step), runs the step anyway. ``CHRONICLER_BUILD_SLOT=0`` disables it.

``python scripts/build_slot.py --status`` reports whether the slot is free without taking it:
exit 0 free, 1 held, 2 error. It also lists the waiters in line. The verdict comes from the flock
alone; the sibling ``.holder`` JSON and the tickets are informational only.
"""

from __future__ import annotations

import argparse
import contextlib
import json
import os
import tempfile
import time
from pathlib import Path
from typing import Callable, Iterator

try:
    import fcntl
except ImportError:  # Windows has no fcntl; the slot is a no-op there.
    fcntl = None

import build_slot_line  # noqa: E402  (scripts/ is on sys.path)
from target_seed import probe_shared_lock  # noqa: E402

HELD_ENV = "CHRONICLER_BUILD_SLOT_HELD"
DISABLE_ENV = "CHRONICLER_BUILD_SLOT"
WAIT_ENV = "CHRONICLER_BUILD_SLOT_WAIT"
LOCK_ENV = "CHRONICLER_BUILD_SLOT_LOCK"

DEFAULT_WAIT_SECS = 1800.0
POLL_SECS = 0.5
STATUS_EVERY_SECS = 30.0

_LIGHT_CARGO_SUBCOMMANDS = {"fmt"}


def is_heavy(cmd: str) -> bool:
    parts = cmd.split()
    if not parts or parts[0] != "cargo":
        return False
    return len(parts) < 2 or parts[1] not in _LIGHT_CARGO_SUBCOMMANDS


def lock_path() -> Path:
    """One lock file per user, shared by every worktree."""
    override = os.environ.get(LOCK_ENV)
    if override:
        return Path(override)
    return Path(tempfile.gettempdir()) / f"chronicler-engine-build-slot-{os.getuid()}.lock"


def _holder_path(lock: Path) -> Path:
    return lock.with_suffix(".holder")


def _line_dir(lock: Path) -> Path:
    return lock.with_suffix(".line")


def _read_holder_info(lock: Path) -> dict | None:
    try:
        info = json.loads(_holder_path(lock).read_text())
    except Exception:
        return None
    return info if isinstance(info, dict) else None


def _describe_holder(lock: Path) -> str:
    try:
        return _describe_process(_read_holder_info(lock), "running")
    except Exception:
        return ""


def _describe_waiters(lock: Path) -> list[str]:
    try:
        found = build_slot_line.waiters(_line_dir(lock))
    except Exception as exc:  # The line is informational; it must not hide the verdict.
        return [f"Waiting in line: unknown ({exc})."]
    lines = []
    for place, info in enumerate(found, start=1):
        try:
            lines.append(f"  {place}. {_describe_process(info, 'waiting')}")
        except Exception:
            lines.append(f"  {place}. (unreadable ticket)")
    if lines:
        lines.insert(0, f"Waiting in line: {len(lines)}.")
    return lines


def _describe_process(info: dict, verb: str) -> str:
    age = int(time.time() - info["since"])
    return f"{info['label']!r} in {info['cwd']} (pid {info['pid']}, {verb} {age}s)"


def _process_info(label: str) -> dict:
    return {"pid": os.getpid(), "cwd": os.getcwd(), "label": label, "since": time.time()}


def _write_holder(lock: Path, label: str) -> None:
    with contextlib.suppress(OSError):
        _holder_path(lock).write_text(json.dumps(_process_info(label)))


def _pid_is_alive(pid: object) -> bool:
    """Informational liveness note for the recorded holder; pid reuse is acceptable here."""
    try:
        pid = int(pid)  # type: ignore[arg-type]
    except (TypeError, ValueError):
        return True
    try:
        os.kill(pid, 0)
    except ProcessLookupError:
        return False
    except OSError:
        return True
    return True


def slot_status(echo: Callable[[str], None] = print) -> int:
    """Report whether the build slot is free without taking it; the process exit code.

    The verdict comes from ``probe_shared_lock`` alone: a returned handle means no exclusive
    holder, ``None`` means a live holder (the kernel drops the lock when the holder dies). The
    ``.holder`` JSON and the tickets of the line never change the verdict; they only inform the
    wording.
    """
    lock = lock_path()
    verdict = _report_verdict(lock, probe_shared_lock(lock), echo)
    for line in _describe_waiters(lock):
        echo(line)
    return verdict


def _report_verdict(lock: Path, handle, echo: Callable[[str], None]) -> int:
    if handle is None:
        holder = _describe_holder(lock)
        info = _read_holder_info(lock)
        if holder and info is not None and not _pid_is_alive(info.get("pid")):
            echo("Build slot: held (flock held by an unrecorded process).")
            echo(f"  recorded holder is stale: {holder}")
        elif holder:
            echo(f"Build slot: held by {holder}.")
        else:
            echo("Build slot: held.")
        return 1
    with contextlib.suppress(Exception):
        handle.close()
    echo("Build slot: free.")
    return 0


def describe_status() -> str:
    """The ``--status`` verdict as one line, for the log of a test run that goes on outside the slot."""
    lines: list[str] = []
    try:
        slot_status(echo=lines.append)
    except Exception as exc:  # The line is evidence only; it must never stop a test run.
        return f"Build slot status error: {exc}"
    return " ".join(line.strip() for line in lines)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Machine-wide build slot (one cargo compile at a time).")
    parser.add_argument("--status", action="store_true", help="Report free/held without taking the slot.")
    args = parser.parse_args(argv)
    if not args.status:
        parser.print_help()
        return 2
    try:
        return slot_status()
    except Exception as exc:  # A crash must not read as "held" (exit 1).
        print(f"Build slot status error: {exc}")
        return 2


def _wait_limit() -> float:
    try:
        return float(os.environ.get(WAIT_ENV, DEFAULT_WAIT_SECS))
    except ValueError:
        return DEFAULT_WAIT_SECS


def _enabled() -> bool:
    if fcntl is None:
        return False
    if os.environ.get(DISABLE_ENV, "").strip().lower() in {"0", "off", "false", "no"}:
        return False
    # A child started inside a held slot must not wait on its own parent.
    return not os.environ.get(HELD_ENV)


def _join_line(lock: Path, label: str, echo: Callable[[str], None]) -> build_slot_line.Ticket | None:
    try:
        return build_slot_line.join(_line_dir(lock), _process_info(label))
    except Exception as exc:
        echo(f"WARNING: the build slot line failed ({exc}); waiting without a place in line.")
        return None


def _live_tickets_ahead(ticket: build_slot_line.Ticket | None) -> int:
    if ticket is None:
        return 0
    try:
        return ticket.live_tickets_ahead()
    except Exception:  # A broken line must not stop the build; the slot's flock still holds.
        return 0


def _acquire(fd: int, lock: Path, ticket: build_slot_line.Ticket | None, echo: Callable[[str], None]) -> bool:
    limit = _wait_limit()
    start = time.monotonic()
    next_status = 0.0
    while True:
        ahead = _live_tickets_ahead(ticket)
        if not ahead:
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                if next_status:
                    echo(f"Build slot acquired after {int(time.monotonic() - start)}s.")
                return True
            except BlockingIOError:
                pass
        waited = time.monotonic() - start
        if waited >= limit:
            echo(f"WARNING: waited {int(waited)}s for the build slot; running without it.")
            return False
        if waited >= next_status:
            holder = _describe_holder(lock)
            suffix = f" Held by {holder}." if holder else ""
            echo(
                f"Waiting for the build slot ({ahead} ahead in line; waited {int(waited)}s).{suffix}"
            )
            next_status = waited + STATUS_EVERY_SECS
        time.sleep(POLL_SECS)


@contextlib.contextmanager
def hold(label: str, echo: Callable[[str], None] = print) -> Iterator[bool]:
    if not _enabled():
        yield False
        return

    lock = lock_path()
    try:
        fd = os.open(lock, os.O_RDWR | os.O_CREAT, 0o666)
    except OSError:
        yield False
        return

    try:
        ticket = _join_line(lock, label, echo)
        try:
            acquired = _acquire(fd, lock, ticket, echo)
        finally:
            if ticket is not None:
                ticket.leave()
        if acquired:
            _write_holder(lock, label)
        os.environ[HELD_ENV] = "1"
        try:
            yield acquired
        finally:
            os.environ.pop(HELD_ENV, None)
            if acquired:
                with contextlib.suppress(OSError):
                    fcntl.flock(fd, fcntl.LOCK_UN)
    finally:
        os.close(fd)


def maybe_hold(cmd: str, label: str, echo: Callable[[str], None] = print):
    if is_heavy(cmd):
        return hold(label, echo)
    return contextlib.nullcontext(False)


if __name__ == "__main__":
    raise SystemExit(main())
