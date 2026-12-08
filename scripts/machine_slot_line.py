"""The line of a machine slot: waiters get a place of the slot in the order in which they asked.

Each slot of ``scripts/machine_slot.py`` has its own line directory. A waiter joins the line with a
ticket, a file ``ticket-<number>.json`` in the line directory. The waiter holds an exclusive
``flock`` on its ticket until it leaves the line, so a ticket whose flock is free belongs to a dead
waiter and counts as gone. A waiter may try the slot's places only when no live ticket has a
smaller number. It leaves the line as soon as it holds a place or gives up. A waiter whose process
is stopped (Ctrl-Z, ``SIGSTOP``) still holds its flock, but it cannot take a place, so a ticket of a
stopped waiter does not count as ahead. A dead waiter is skipped, and slot code older than the line
(before 25bc9928) does not join it at all. That checkout can still take a free place first.

Race analysis:

- Numbers: a waiter takes ``numbering.lock`` in the line directory, reads the highest ticket
  number, and publishes the next one. So two waiters never share a number, and a later waiter
  always gets a higher number than every live waiter.
- The numbering lock: a waiter polls it without blocking until its own wait limit. So a stopped
  process that holds the lock cannot keep a waiter from failing open. If ``join`` runs out of time,
  the waiter waits without a ticket. If the removal of dead tickets runs out of time, the
  waiter skips the removal and the next poll finds the same tickets again.
- No unlocked ticket is ever visible: the waiter writes and locks a ``pending-*`` file, then renames
  it to its ticket name. A ``pending-*`` file seen under ``numbering.lock`` belongs to a waiter that
  died before the rename, and it is removed.
- Dead tickets: a waiter that sees a free flock takes ``numbering.lock``, checks the flock again, and
  only then removes the ticket. A number is published only under that lock too, so the removal
  never hits a live ticket that took the same number.
- Stopped waiters: a waiter skips a live ticket ahead of it whose process state in
  ``/proc/<pid>/stat`` is ``T`` or ``t``, and it never deletes that ticket, because the waiter is
  still live. Without ``/proc`` nothing is skipped. When the stopped waiter resumes, it counts only
  the tickets with a smaller number than its own. The waiters that skipped it may be polling the
  slot's places too, so it races them for a free place, and the order between them is lost. The
  capacity is unaffected, because each place's own flock admits one holder.
- The holder: it leaves the line when it takes a place, so the next waiter is first and tries the
  places until one is free. A later waiter cannot try before it. With N places, the next waiter
  takes a free place at once, so up to N waiters leave the line in their order.
- A caller whose slot code predates the line (before 25bc9928) can still take a free place first.
  That only costs order, never the capacity, which the places' flocks keep.
"""

from __future__ import annotations

import contextlib
import json
import os
import re
import time
import uuid
from pathlib import Path
from typing import Iterator

try:
    import fcntl
except ImportError:  # Windows has no fcntl; the slots, and so their lines, are a no-op there.
    fcntl = None

NUMBERING_LOCK_FILE = "numbering.lock"
_NUMBERING_POLL_SECS = 0.01
_STOPPED_STATES = {"T", "t"}
_TICKET_NAME = re.compile(r"^ticket-(\d+)\.json$")
_PENDING_PREFIX = "pending-"


def _ticket_number(name: str) -> int | None:
    match = _TICKET_NAME.match(name)
    return int(match.group(1)) if match else None


def _tickets_in_order(line_dir: Path) -> list[tuple[int, Path]]:
    found = []
    for entry in line_dir.iterdir():
        number = _ticket_number(entry.name)
        if number is not None:
            found.append((number, entry))
    return sorted(found)


def _waiter_is_alive(ticket: Path) -> bool | None:
    """True while the waiter holds the ticket's flock; None when the ticket is already gone."""
    try:
        fd = os.open(ticket, os.O_RDONLY)
    except FileNotFoundError:
        return None
    try:
        fcntl.flock(fd, fcntl.LOCK_SH | fcntl.LOCK_NB)
    except BlockingIOError:
        return True
    finally:
        os.close(fd)
    return False


def _process_is_stopped(pid: object) -> bool:
    """False without ``/proc`` (not Linux) and for a process that is gone."""
    try:
        stat = Path(f"/proc/{int(pid)}/stat").read_text()  # type: ignore[arg-type]
    except (OSError, TypeError, ValueError):
        return False
    # The command name sits in parentheses and may hold spaces or parentheses, so cut at the last one.
    state = stat.rpartition(")")[2].split()
    return bool(state) and state[0] in _STOPPED_STATES


def _waiter_is_stopped(ticket: Path) -> bool:
    try:
        info = json.loads(ticket.read_text())
    except (OSError, ValueError):
        return False
    return isinstance(info, dict) and _process_is_stopped(info.get("pid"))


class NumberingLockTimeout(OSError):
    pass


@contextlib.contextmanager
def _numbering_lock(line_dir: Path, deadline: float) -> Iterator[None]:
    """A stopped process can hold this lock for good; only a polling wait can fail open."""
    fd = os.open(line_dir / NUMBERING_LOCK_FILE, os.O_RDWR | os.O_CREAT, 0o666)
    try:
        while True:
            try:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
                break
            except BlockingIOError:
                if time.monotonic() >= deadline:
                    raise NumberingLockTimeout("the numbering lock of the line stayed taken") from None
                time.sleep(_NUMBERING_POLL_SECS)
        yield
    finally:
        os.close(fd)


def _remove_dead(line_dir: Path, suspects: list[Path], deadline: float) -> None:
    try:
        with _numbering_lock(line_dir, deadline):
            for ticket in suspects:
                if _waiter_is_alive(ticket) is False:
                    with contextlib.suppress(FileNotFoundError):
                        ticket.unlink()
    except NumberingLockTimeout:
        return  # The next poll meets the same dead tickets again.


class Ticket:
    """The open fd keeps the flock that marks the waiter alive."""

    def __init__(self, line_dir: Path, number: int, path: Path, fd: int, deadline: float):
        self.line_dir = line_dir
        self.number = number
        self.path = path
        self._fd = fd
        self._deadline = deadline

    def live_tickets_ahead(self) -> int:
        """A stopped waiter does not count as ahead: it cannot take a place while stopped."""
        ahead = 0
        dead: list[Path] = []
        for number, path in _tickets_in_order(self.line_dir):
            if number >= self.number:
                break
            alive = _waiter_is_alive(path)
            if alive:
                if not _waiter_is_stopped(path):
                    ahead += 1
            elif alive is False:
                dead.append(path)
        if dead:
            _remove_dead(self.line_dir, dead, self._deadline)
        return ahead

    def leave(self) -> None:
        # Once the fd is closed, another waiter may remove the ticket as dead and take its number;
        # a late unlink would then remove that live ticket.
        with contextlib.suppress(OSError):
            self.path.unlink()
        with contextlib.suppress(OSError):
            os.close(self._fd)


def join(line_dir: Path, info: dict, wait_secs: float) -> Ticket:
    """``info`` (label, cwd, since) is what ``waiters`` reports; the ticket adds the pid of this process.

    Raises ``NumberingLockTimeout`` when the numbering lock stays taken for ``wait_secs``, which is
    also the time the ticket allows itself later to remove dead tickets.
    """
    deadline = time.monotonic() + wait_secs
    info = {**info, "pid": os.getpid()}
    line_dir.mkdir(exist_ok=True)
    with _numbering_lock(line_dir, deadline):
        for leftover in line_dir.glob(f"{_PENDING_PREFIX}*"):
            with contextlib.suppress(FileNotFoundError):
                leftover.unlink()
        tickets = _tickets_in_order(line_dir)
        number = tickets[-1][0] + 1 if tickets else 0
        pending = line_dir / f"{_PENDING_PREFIX}{os.getpid()}-{uuid.uuid4().hex}"
        fd = os.open(pending, os.O_RDWR | os.O_CREAT | os.O_EXCL, 0o666)
        try:
            fcntl.flock(fd, fcntl.LOCK_EX)
            os.write(fd, json.dumps(info).encode())
            path = line_dir / f"ticket-{number:012d}.json"
            os.rename(pending, path)
        except BaseException:
            os.close(fd)
            with contextlib.suppress(OSError):
                pending.unlink()
            raise
    return Ticket(line_dir, number, path, fd, deadline)


def waiters(line_dir: Path) -> list[dict]:
    """The live waiters in line order; reads only, so dead tickets stay."""
    if fcntl is None or not line_dir.is_dir():
        return []
    found = []
    for _number, path in _tickets_in_order(line_dir):
        if not _waiter_is_alive(path):
            continue
        try:
            info = json.loads(path.read_text())
        except (OSError, ValueError):
            info = {}
        found.append(info if isinstance(info, dict) else {})
    return found
