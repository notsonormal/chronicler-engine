"""Machine-wide slots: work that must not overlap across checkouts queues for a named slot.

Each slot has its own lock files, holder records, waiting line and settings:

- ``build``: cargo compiles across checkouts. The machine profile (``scripts/machine_profile.py``) sets
  the default places (``minipc``: 1, because overlapping builds overrun the container's memory cap;
  ``wsl``: 3). A run of test binaries that are already built takes no build slot, because it needs a
  small part of a build's memory (``ENVIRONMENT.md``). So a nextest step of ``build.py`` and a mutant
  of a mutation run hold it for their build only (``scripts/nextest_reuse.py``). The coverage step
  (``cargo llvm-cov nextest``) holds it for its whole run.
- ``browser``: a test run that executes the browser test binary. One such run starts an engine
  server and a Chromium for each of 3 tests at once and uses all 3 CPUs, so two at once push the
  container to its memory cap and the tests toward their timeout. A browser run lasts minutes, so it
  has a slot of its own and never blocks the compiles of other checkouts. ``build.py`` decides from
  the tests that a run will execute whether it takes this slot.

Places (capacity N): a slot has N places, and each place is a lock file with its own ``flock``.
Place 1 is the slot's lock path, and place k is ``<stem>-place<k>.lock`` beside it. A waiter at the
head of the slot's line tries the places in turn and takes the first free one. This keeps the two
properties of the single lock file:

- The kernel releases a place's ``flock`` when its holder dies, so a dead holder frees its place.
- Waiters get a place in the order in which they asked. The order comes from the line alone: only
  the waiter at the head tries the places, and it leaves the line once it holds one. The next
  waiter then heads the line and takes the next free place.

Place 1 keeps the lock path of the single build slot, so checkouts on different commits share one
build slot: a checkout whose ``build.py`` predates the places locks that path, and so does this one,
so the two never compile at the same time. Other ways were rejected. A counter in a file
stays taken when its holder dies, until something checks the holder's pid, and a pid can be
reused. POSIX byte-range locks on N bytes of one file are all lost when the process closes any
descriptor of that file, which a status probe in the same process does. SysV semaphores with
``SEM_UNDO`` leave no file to inspect for the status, and the Python standard library has no
binding for them. Each process reads the capacity from its own environment. A process with a lower
capacity never tries the higher places, and as the head of the line it leaves a free higher place
unused, so every waiter behind it waits for a lower place too, until it takes one or gives up. It
breaks nothing, but it holds the whole line back.

The line (``scripts/machine_slot_line.py``, which has the race analysis) puts a run of many short
holds, such as a mutation run, behind a build that already waits. If joining the line fails, the
waiter warns and waits for a place without a ticket, so it has no position in line.

Settings, one set per slot, with the prefix ``CHRONICLER_BUILD_SLOT`` or ``CHRONICLER_BROWSER_SLOT``:

- ``<prefix>=0`` disables the slot.
- ``<prefix>_WAIT`` is the wait limit in seconds (default 1800, per step). After it, the step warns
  and runs without the slot. A lock error also runs the step without the slot (fail open).
- ``<prefix>_CAPACITY`` is the number of places (overrides the per-machine default from
  ``scripts/machine_profile.py``: ``minipc`` has 1 build and 1 browser; ``wsl`` has 3 build and 1
  browser).
- ``<prefix>_LOCK`` is the path of place 1. The tests use it to keep off the real slot.
- ``<prefix>_HELD`` is set while this process holds the slot, so a child does not wait on its parent.

``python scripts/machine_slot.py --status [--slot build|browser]`` reports each slot without taking
it: its held places with their holders, then the waiters in line. Exit 0 when every reported slot
has a free place, 1 when one is full, 2 on error. The verdict comes from the flocks alone. The
``.holder`` JSON beside each place and the tickets do not change it.
"""

from __future__ import annotations

import argparse
import contextlib
import json
import os
import re
import tempfile
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Callable, Iterator

try:
    import fcntl
except ImportError:  # Windows has no fcntl; the slots are a no-op there.
    fcntl = None

import machine_profile  # noqa: E402  (scripts/ is on sys.path)
import machine_slot_line  # noqa: E402
from target_seed import probe_shared_lock  # noqa: E402

DEFAULT_WAIT_SECS = 1800.0
POLL_SECS = 0.5
STATUS_EVERY_SECS = 30.0

_LIGHT_CARGO_SUBCOMMANDS = {"fmt"}
_DISABLED_VALUES = {"0", "off", "false", "no"}


@dataclass(frozen=True)
class Slot:
    name: str
    env_prefix: str

    @property
    def title(self) -> str:
        return f"{self.name.capitalize()} slot"

    @property
    def disable_env(self) -> str:
        return self.env_prefix

    @property
    def wait_env(self) -> str:
        return f"{self.env_prefix}_WAIT"

    @property
    def capacity_env(self) -> str:
        return f"{self.env_prefix}_CAPACITY"

    @property
    def lock_env(self) -> str:
        return f"{self.env_prefix}_LOCK"

    @property
    def held_env(self) -> str:
        return f"{self.env_prefix}_HELD"

    def lock_path(self) -> Path:
        override = os.environ.get(self.lock_env)
        if override:
            return Path(override)
        return Path(tempfile.gettempdir()) / f"chronicler-engine-{self.name}-slot-{os.getuid()}.lock"

    def capacity(self) -> int:
        default = machine_profile.resolve_profile().slot_capacity(self.name)
        raw = os.environ.get(self.capacity_env, "").strip()
        if not raw:
            return default
        try:
            value = int(raw)
        except ValueError:
            return default
        return value if value >= 1 else default

    def wait_limit(self) -> float:
        try:
            return float(os.environ.get(self.wait_env, DEFAULT_WAIT_SECS))
        except ValueError:
            return DEFAULT_WAIT_SECS

    def place_paths(self, count: int) -> list[Path]:
        first = self.lock_path()
        return [first] + [_place_path(first, place) for place in range(2, count + 1)]

    def line_dir(self) -> Path:
        return self.lock_path().with_suffix(".line")


BUILD = Slot("build", "CHRONICLER_BUILD_SLOT")
BROWSER = Slot("browser", "CHRONICLER_BROWSER_SLOT")
SLOTS = (BUILD, BROWSER)


def _place_path(first: Path, place: int) -> Path:
    return first.with_name(f"{first.stem}-place{place}{first.suffix}")


def _highest_place_on_disk(slot: Slot) -> int:
    """A holder with a higher capacity than this process may hold a place beyond it."""
    first = slot.lock_path()
    pattern = re.compile(rf"^{re.escape(first.stem)}-place(\d+){re.escape(first.suffix)}$")
    highest = 1
    with contextlib.suppress(OSError):
        for entry in first.parent.iterdir():
            match = pattern.match(entry.name)
            if match:
                highest = max(highest, int(match.group(1)))
    return highest


def is_heavy(cmd: str) -> bool:
    parts = cmd.split()
    if not parts or parts[0] != "cargo":
        return False
    return len(parts) < 2 or parts[1] not in _LIGHT_CARGO_SUBCOMMANDS


def _holder_path(place: Path) -> Path:
    return place.with_suffix(".holder")


def _read_holder_info(place: Path) -> dict | None:
    try:
        info = json.loads(_holder_path(place).read_text())
    except Exception:
        return None
    return info if isinstance(info, dict) else None


def _describe_holder(place: Path) -> str:
    try:
        return _describe_process(_read_holder_info(place), "running")
    except Exception:
        return ""


def _describe_process(info: dict, verb: str) -> str:
    age = int(time.time() - info["since"])
    return f"{info['label']!r} in {info['cwd']} (pid {info['pid']}, {verb} {age}s)"


def _process_info(label: str) -> dict:
    return {"pid": os.getpid(), "cwd": os.getcwd(), "label": label, "since": time.time()}


def _write_holder(place: Path, label: str) -> None:
    with contextlib.suppress(OSError):
        _holder_path(place).write_text(json.dumps(_process_info(label)))


def _pid_is_alive(pid: object) -> bool:
    """A reused pid can read as alive: this feeds the wording only, never the verdict."""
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


def _place_is_held(place: Path) -> bool:
    handle = probe_shared_lock(place)
    if handle is None:
        return True
    with contextlib.suppress(Exception):
        handle.close()
    return False


def _held_places(slot: Slot, capacity: int) -> list[tuple[int, Path]]:
    count = max(capacity, _highest_place_on_disk(slot))
    return [
        (number, place)
        for number, place in enumerate(slot.place_paths(count), start=1)
        if _place_is_held(place)
    ]


def _describe_held_place(place: Path) -> tuple[str, str]:
    """(the holder, a note when the recorded holder is stale)."""
    holder = _describe_holder(place)
    info = _read_holder_info(place)
    if holder and info is not None and not _pid_is_alive(info.get("pid")):
        return "", f"recorded holder is stale: {holder}"
    return holder, ""


def _describe_waiters(slot: Slot) -> list[str]:
    try:
        found = machine_slot_line.waiters(slot.line_dir())
    except Exception as exc:  # The line is informational; it must not hide the verdict.
        return [f"Waiting in line (unknown: {exc})."]
    lines = []
    for position, info in enumerate(found, start=1):
        try:
            lines.append(f"  {position}. {_describe_process(info, 'waiting')}")
        except Exception:
            lines.append(f"  {position}. (unreadable ticket)")
    if lines:
        lines.insert(0, f"Waiting in line ({len(lines)}):")
    return lines


def slot_status(slot: Slot, echo: Callable[[str], None] = print) -> int:
    capacity = slot.capacity()
    held = _held_places(slot, capacity)
    if capacity == 1 and all(number == 1 for number, _ in held):
        _report_single_place(slot, held, echo)
    else:
        _report_places(slot, capacity, held, echo)
    for line in _describe_waiters(slot):
        echo(line)
    return 1 if sum(1 for number, _ in held if number <= capacity) >= capacity else 0


def _report_single_place(slot: Slot, held: list[tuple[int, Path]], echo: Callable[[str], None]) -> None:
    if not held:
        echo(f"{slot.title}: free.")
        return
    holder, stale = _describe_held_place(held[0][1])
    if stale:
        echo(f"{slot.title}: held (flock held by an unrecorded process).")
        echo(f"  {stale}")
    elif holder:
        echo(f"{slot.title}: held by {holder}.")
    else:
        echo(f"{slot.title}: held.")


def _report_places(slot: Slot, capacity: int, held: list[tuple[int, Path]], echo: Callable[[str], None]) -> None:
    echo(f"{slot.title}: {len(held)} of {capacity} places held.")
    for number, place in held:
        holder, stale = _describe_held_place(place)
        beyond = f" (beyond the capacity of {capacity})" if number > capacity else ""
        detail = f"held by {holder}" if holder else f"held ({stale})" if stale else "held"
        echo(f"  place {number}{beyond}: {detail}.")


def describe_status(slot: Slot) -> str:
    lines: list[str] = []
    try:
        slot_status(slot, echo=lines.append)
    except Exception as exc:  # The line is evidence only; it must never stop a test run.
        return f"{slot.title} status error: {exc}"
    return " ".join(line.strip() for line in lines)


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="Machine-wide slots (build: cargo compiles; browser: browser test runs).")
    parser.add_argument("--status", action="store_true", help="Report the slots without taking them.")
    parser.add_argument("--slot", choices=[slot.name for slot in SLOTS], help="Report this slot only.")
    args = parser.parse_args(argv)
    if not args.status:
        parser.print_help()
        return 2
    verdict = 0
    for slot in SLOTS:
        if args.slot and slot.name != args.slot:
            continue
        try:
            verdict = max(verdict, slot_status(slot))
        except Exception as exc:  # A crash must not read as "full" (exit 1).
            print(f"{slot.title} status error: {exc}")
            return 2
    return verdict


def _enabled(slot: Slot) -> bool:
    if fcntl is None:
        return False
    if os.environ.get(slot.disable_env, "").strip().lower() in _DISABLED_VALUES:
        return False
    # A child started inside a held slot must not wait on its own parent.
    return not os.environ.get(slot.held_env)


def _join_line(slot: Slot, label: str, echo: Callable[[str], None]) -> machine_slot_line.Ticket | None:
    try:
        return machine_slot_line.join(slot.line_dir(), _process_info(label), slot.wait_limit())
    except Exception as exc:
        echo(f"WARNING: the {slot.name} slot line failed ({exc}); waiting without a ticket.")
        return None


def _live_tickets_ahead(ticket: machine_slot_line.Ticket | None) -> int:
    if ticket is None:
        return 0
    try:
        return ticket.live_tickets_ahead()
    except Exception:  # A broken line must not stop the step; the places' flocks still hold.
        return 0


class _PlacesUnavailable(Exception):
    """The places cannot be opened or locked, so the step runs without the slot (fail open)."""


def _take_free_place(fds: list[int]) -> int | None:
    for index, fd in enumerate(fds):
        try:
            fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return index
        except BlockingIOError:
            continue
        except OSError as exc:
            raise _PlacesUnavailable(str(exc)) from exc
    return None


def _describe_holders(slot: Slot, places: list[Path]) -> str:
    holders = []
    for place in places:
        if _place_is_held(place):
            holder = _describe_holder(place)
            if holder:
                holders.append(holder)
    return "; ".join(holders)


def _acquire(
    slot: Slot,
    fds: list[int],
    places: list[Path],
    ticket: machine_slot_line.Ticket | None,
    echo: Callable[[str], None],
) -> int | None:
    """The index of the place taken, or None after the wait limit."""
    limit = slot.wait_limit()
    start = time.monotonic()
    next_status = 0.0
    while True:
        ahead = _live_tickets_ahead(ticket)
        if not ahead:
            index = _take_free_place(fds)
            if index is not None:
                if next_status:
                    place_note = f" (place {index + 1} of {len(fds)})" if len(fds) > 1 else ""
                    echo(f"{slot.title} acquired after {int(time.monotonic() - start)}s{place_note}.")
                return index
        waited = time.monotonic() - start
        if waited >= limit:
            echo(f"WARNING: waited {int(waited)}s for the {slot.name} slot; running without it.")
            return None
        if waited >= next_status:
            holders = _describe_holders(slot, places)
            suffix = f" Held by {holders}." if holders else ""
            echo(
                f"Waiting for the {slot.name} slot ({ahead} ahead in line; waited {int(waited)}s).{suffix}"
            )
            next_status = waited + STATUS_EVERY_SECS
        time.sleep(POLL_SECS)


def _open_places(places: list[Path]) -> list[int]:
    fds: list[int] = []
    try:
        for place in places:
            fds.append(os.open(place, os.O_RDWR | os.O_CREAT, 0o666))
    except OSError as exc:
        for fd in fds:
            os.close(fd)
        raise _PlacesUnavailable(str(exc)) from exc
    return fds


@contextlib.contextmanager
def hold(slot: Slot, label: str, echo: Callable[[str], None] = print) -> Iterator[bool]:
    """Yields whether this process holds a place; False when it runs without the slot."""
    if not _enabled(slot):
        yield False
        return

    places = slot.place_paths(slot.capacity())
    try:
        fds = _open_places(places)
    except _PlacesUnavailable as exc:
        echo(f"WARNING: could not open the places of the {slot.name} slot ({exc}); running without it.")
        yield False
        return

    try:
        ticket = _join_line(slot, label, echo)
        try:
            index = _acquire(slot, fds, places, ticket, echo)
        except _PlacesUnavailable as exc:
            echo(f"WARNING: could not lock a place of the {slot.name} slot ({exc}); running without it.")
            index = None
        finally:
            if ticket is not None:
                ticket.leave()
        if index is not None:
            _write_holder(places[index], label)
        os.environ[slot.held_env] = "1"
        try:
            yield index is not None
        finally:
            os.environ.pop(slot.held_env, None)
            if index is not None:
                with contextlib.suppress(OSError):
                    fcntl.flock(fds[index], fcntl.LOCK_UN)
    finally:
        for fd in fds:
            os.close(fd)


def maybe_hold_build(cmd: str, label: str, echo: Callable[[str], None] = print):
    if is_heavy(cmd):
        return hold(BUILD, label, echo)
    return contextlib.nullcontext(False)


if __name__ == "__main__":
    raise SystemExit(main())
