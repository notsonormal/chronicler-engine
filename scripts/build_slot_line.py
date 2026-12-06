"""The line of the build slot: waiters get the slot in the order in which they asked.

A waiter joins the line with a ticket, a file ``ticket-<number>.json`` in the line directory. The
waiter holds an exclusive ``flock`` on its ticket until it leaves the line, so a ticket whose flock
is free belongs to a dead waiter and counts as gone. A waiter may try the slot's lock only when no
live ticket has a smaller number. It leaves the line as soon as it holds the slot or gives up.

Race analysis:

- Numbers: a waiter takes ``issue.lock`` in the line directory, reads the highest ticket number,
  and publishes the next one. So two waiters never share a number, and a later waiter always gets
  a higher number than every live waiter.
- No unlocked ticket is ever visible: the waiter writes and locks a ``pending-*`` file, then renames
  it to its ticket name. A ``pending-*`` file seen under ``issue.lock`` belongs to a waiter that
  died before the rename, and it is removed.
- Dead tickets: a waiter that sees a free flock takes ``issue.lock``, checks the flock again, and
  only then removes the ticket. A number is published only under that lock too, so the removal
  never hits a live ticket that took the same number.
- The holder: it leaves the line when it takes the slot, so the next waiter is first and tries the
  slot's lock until the holder releases it. A later waiter cannot try before it.
- A caller that does not use the line (an older checkout) can still take a free slot first. That
  only costs order, never the one-holder rule, which the slot's own flock keeps.
"""

from __future__ import annotations

import contextlib
import json
import os
import re
import uuid
from pathlib import Path
from typing import Iterator

try:
    import fcntl
except ImportError:  # Windows has no fcntl; the slot, and so its line, is a no-op there.
    fcntl = None

ISSUE_LOCK_FILE = "issue.lock"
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


@contextlib.contextmanager
def _issue_lock(line_dir: Path) -> Iterator[None]:
    fd = os.open(line_dir / ISSUE_LOCK_FILE, os.O_RDWR | os.O_CREAT, 0o666)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        yield
    finally:
        os.close(fd)


def _remove_dead(line_dir: Path, suspects: list[Path]) -> None:
    with _issue_lock(line_dir):
        for ticket in suspects:
            if _waiter_is_alive(ticket) is False:
                with contextlib.suppress(FileNotFoundError):
                    ticket.unlink()


class Ticket:
    """A waiter's place in the line; the open fd keeps the flock that marks the waiter alive."""

    def __init__(self, line_dir: Path, number: int, path: Path, fd: int):
        self.line_dir = line_dir
        self.number = number
        self.path = path
        self._fd = fd

    def live_tickets_ahead(self) -> int:
        """The count of live waiters that asked first; dead tickets seen on the way are removed."""
        ahead = 0
        dead: list[Path] = []
        for number, path in _tickets_in_order(self.line_dir):
            if number >= self.number:
                break
            alive = _waiter_is_alive(path)
            if alive:
                ahead += 1
            elif alive is False:
                dead.append(path)
        if dead:
            _remove_dead(self.line_dir, dead)
        return ahead

    def leave(self) -> None:
        # Unlink before close. After close, another waiter may remove the ticket as dead and a new
        # waiter may take the same number; a late unlink would then remove that live ticket.
        with contextlib.suppress(OSError):
            self.path.unlink()
        with contextlib.suppress(OSError):
            os.close(self._fd)


def join(line_dir: Path, info: dict) -> Ticket:
    """Take the next number; ``info`` (label, pid, cwd, since) is what ``waiters`` reports."""
    line_dir.mkdir(exist_ok=True)
    with _issue_lock(line_dir):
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
    return Ticket(line_dir, number, path, fd)


def waiters(line_dir: Path) -> list[dict]:
    """The live waiters in line order, read without joining or changing the line."""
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
