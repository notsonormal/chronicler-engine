"""What live processes use: their working directories, the files they hold open, and their executables.

One reader of ``/proc``. ``LiveUse`` tells whether a folder is still in use, before something
deletes it. ``live_processes()`` gives each process with its parent, its working directory and its
executable, to find the processes that lie in a folder. Processes of another user, and processes
that exit mid-read, are skipped.
"""

from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path

PROC = Path("/proc")


def _process_entries(proc: Path):
    """The ``/proc/<pid>`` folder of every process but this one; none when ``proc`` is missing."""
    if not proc.is_dir():
        return
    for entry in proc.iterdir():
        if entry.name.isdigit() and int(entry.name) != os.getpid():
            yield entry


def is_inside(child: Path, parent: Path) -> bool:
    try:
        child.resolve().relative_to(parent.resolve())
    except ValueError:
        return False
    return True


@dataclass(frozen=True)
class LiveUse:
    cwds: list[Path]
    open_files: set[Path]

    @classmethod
    def read(cls, proc: Path | None = None) -> LiveUse | None:
        """``None`` when processes can't be inspected at all."""
        proc = proc or PROC
        if not proc.is_dir():
            return None
        cwds: list[Path] = []
        open_files: set[Path] = set()
        for entry in _process_entries(proc):
            try:
                cwds.append(Path(os.readlink(entry / "cwd")))
                for fd in (entry / "fd").iterdir():
                    open_files.add(Path(os.readlink(fd)))
            except OSError:
                continue  # exited, or owned by another user
        return cls(cwds=cwds, open_files=open_files)

    def cwds_within(self, folder: Path) -> list[Path]:
        return [cwd for cwd in self.cwds if is_inside(cwd, folder)]

    def holds_a_cwd_within(self, folder: Path) -> bool:
        return bool(self.cwds_within(folder))


@dataclass(frozen=True)
class LiveProcess:
    pid: int
    ppid: int
    cwd: Path | None
    exe: Path | None

    def lies_within(self, folder: Path) -> bool:
        return any(path is not None and is_inside(path, folder) for path in (self.cwd, self.exe))


def _link(path: Path) -> Path | None:
    try:
        # The kernel marks the binary of a rebuilt executable " (deleted)".
        return Path(os.readlink(path).removesuffix(" (deleted)"))
    except OSError:
        return None


def _parent_pid(stat: str) -> int:
    # The command name in field 2 may hold spaces and parentheses; the fields after its last ")" do not.
    return int(stat.rsplit(")", 1)[1].split()[1])


def live_processes(proc: Path | None = None) -> list[LiveProcess]:
    """Every process but this one."""
    proc = proc or PROC
    found = []
    for entry in _process_entries(proc):
        try:
            ppid = _parent_pid((entry / "stat").read_text())
        except (OSError, IndexError, ValueError):
            continue
        found.append(LiveProcess(int(entry.name), ppid, _link(entry / "cwd"), _link(entry / "exe")))
    return found
