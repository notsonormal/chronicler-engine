"""Remove the stale scratch files and empty folders of ``tmp/``, and nothing that is still in use.

The full gate runs this at its end. It removes:

- a file whose mtime is older than the age limit;
- a folder that is empty after the run, when the run emptied it or its own mtime is older than
  the age limit. A fresh empty folder stays, because an agent may have just made it.

It never touches:

- a folder that holds a ``.git`` entry: a git worktree or a clone, with all its content. Move a
  finished worktree with ``git worktree move``, or remove it with ``scripts/remove_worktrees.py``;
- a folder that holds the cwd of a live process, with all its content, and the folders above it;
- a file that a live process holds open;
- a SQLite database file (``*.db``, with its ``-wal``, ``-shm`` and ``-journal`` files), whatever
  its age: a database holds Games, and its owner moves it by hand.

It reads the live processes from ``/proc``. Without ``/proc`` it removes nothing.
"""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from live_use import LiveUse

# A database holds Games, API keys and presets, so only its owner moves it, by hand.
SQLITE_SUFFIXES = (".db", ".db-wal", ".db-shm", ".db-journal")


@dataclass
class TmpCleanup:
    removed: list[Path]
    failed: list[tuple[Path, str]]


def clean_tmp(tmp_dir: Path, max_age_days: int, now: float, live: LiveUse) -> TmpCleanup:
    result = TmpCleanup(removed=[], failed=[])
    if not tmp_dir.is_dir():
        return result
    tmp_dir = tmp_dir.resolve()
    max_age_sec = max_age_days * 86400
    emptied: set[Path] = set()

    def remove(path: Path, parent: Path) -> None:
        try:
            if path.is_dir() and not path.is_symlink():
                path.rmdir()
            else:
                path.unlink()
        except OSError as e:
            result.failed.append((path, str(e)))
            return
        result.removed.append(path)
        emptied.add(parent)

    def is_stale(path: Path) -> bool:
        try:
            return (now - path.lstat().st_mtime) > max_age_sec
        except OSError:
            return False

    def is_empty(folder: Path) -> bool:
        try:
            return not any(folder.iterdir())
        except OSError:
            return False  # sweep reported it

    def sweep(folder: Path) -> None:
        try:
            entries = list(folder.iterdir())
        except OSError as e:
            result.failed.append((folder, str(e)))
            return
        for entry in entries:
            if entry.is_dir() and not entry.is_symlink():
                if (entry / ".git").exists() or live.holds_a_cwd_within(entry):
                    continue
                sweep(entry)
                if is_empty(entry) and (entry in emptied or is_stale(entry)):
                    remove(entry, folder)
            elif entry.name.endswith(SQLITE_SUFFIXES):
                continue
            elif entry not in live.open_files and is_stale(entry):
                remove(entry, folder)

    sweep(tmp_dir)
    return result
