"""What live processes use: their working directories and the files they hold open.

One reader of ``/proc`` for ``scripts/tmp_cleanup.py`` and ``scripts/remove_worktrees.py``. Both
need to know that a folder is still in use before they delete it. Processes of another user, and
processes that exit mid-read, are skipped.
"""

from __future__ import annotations

import os
from dataclasses import dataclass
from pathlib import Path

PROC = Path("/proc")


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
        for entry in proc.iterdir():
            if not entry.name.isdigit() or int(entry.name) == os.getpid():
                continue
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
