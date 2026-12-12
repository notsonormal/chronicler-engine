"""List and expire the evidence that the work records keep on this machine, outside the checkout.

A map keeps its evidence in ``<root>/<map>/``, and a one-off issue in ``<root>/issues/<NN>/``
(``docs/agents/issue-tracker.md``). The root is ``~/.local/share/chronicler-evidence``. The
folder of a closed owner expires a set number of days after the owner closed, so a review after
the close can still read it.

A map is ``work/wayfinder-maps/<map>/map.md`` or, once closed, ``work/_closed/<map>/map.md``. A map
is closed when it is in ``work/_closed/`` or has a ``Status: closed`` line.

The close date comes from git. For a map, it is the last commit that set its ``Status: closed``
line in either folder. A move to ``work/_closed/`` that keeps the line is a rename, not a new
close, so it does not reset the date. A closed map of the old layout has no such line, and its
date is the commit that added it to ``work/_closed/``. For an issue, it is the commit that added
it to ``work/issues/closed/``. An owner that is closed only in the working tree closed now.

The cleanup never removes:

- a folder whose owner is open;
- a folder with no owner: a name that matches no map and no one-off issue. ``list`` shows it, so
  that its files get an owner or are deleted by hand;
- a folder that holds the cwd of a live process, or a file that a live process holds open.

The cleanup runs only from the main checkout. A linked worktree can be on a branch where a map
that is open again on ``main`` is still closed.

Run from anywhere:
    python scripts/evidence.py           # list each folder, its owner, size and status
    python scripts/evidence.py clean     # remove the expired folders
"""

from __future__ import annotations

import argparse
import re
import shutil
import subprocess
import sys
import time
from dataclasses import dataclass
from pathlib import Path
from typing import Callable

from live_use import LiveUse, is_inside
from work_records import CLOSED_MAPS, LIVE_MAPS, STATUS_FOLDERS

ENGINE_ROOT = Path(__file__).resolve().parent.parent
EVIDENCE_ROOT = Path.home() / ".local" / "share" / "chronicler-evidence"
MAX_AGE_DAYS = 30
ISSUES_FOLDER = "issues"
ISSUE_NUMBER = re.compile(r"^\d+$")
CLOSED_STATUS_LINE = re.compile(r"^Status: closed\s*$", re.MULTILINE)
# git -G takes a POSIX regex, so it has no \s.
CLOSED_STATUS_GIT_REGEX = "^Status: closed"
DAY = 86400


@dataclass(frozen=True)
class Owner:
    """The map or one-off issue whose evidence a folder holds."""

    record: Path
    closed_since: float | None

    @property
    def is_open(self) -> bool:
        return self.closed_since is None


@dataclass(frozen=True)
class EvidenceFolder:
    path: Path
    owner: Owner | None

    def is_expired(self, now: float, max_age_days: int) -> bool:
        if self.owner is None or self.owner.closed_since is None:
            return False
        return now - self.owner.closed_since > max_age_days * DAY


@dataclass
class EvidenceCleanup:
    removed: list[Path]
    failed: list[tuple[Path, str]]


def evidence_folders(root: Path, repo: Path) -> list[EvidenceFolder]:
    """Each owner folder under ``root``, with its owner as the work records of ``repo`` show it."""
    if not root.is_dir():
        return []
    folders: list[EvidenceFolder] = []
    for entry in sorted(root.iterdir()):
        if not entry.is_dir() or entry.is_symlink():
            continue
        if entry.name == ISSUES_FOLDER:
            for issue in sorted(entry.iterdir()):
                if issue.is_dir() and not issue.is_symlink():
                    folders.append(EvidenceFolder(issue, _issue_owner(repo, issue.name)))
        else:
            folders.append(EvidenceFolder(entry, _map_owner(repo, entry.name)))
    return folders


def _map_owner(repo: Path, name: str) -> Owner | None:
    live = repo / LIVE_MAPS / name / "map.md"
    closed = repo / CLOSED_MAPS / name / "map.md"
    record = live if live.is_file() else closed
    if not record.is_file():
        return None
    if record == live and not CLOSED_STATUS_LINE.search(record.read_text(encoding="utf-8")):
        return Owner(record, None)
    # -M pairs the two paths of a move, so a move that keeps the line adds no `Status: closed` line.
    committed = _last_commit_time(repo, ["-M", "-G", CLOSED_STATUS_GIT_REGEX, "--", str(live), str(closed)])
    if committed is None and record == closed:
        committed = _last_commit_time(repo, ["--diff-filter=AR", "--", str(closed)])
    return Owner(record, committed or time.time())


def _issue_owner(repo: Path, number: str) -> Owner | None:
    if not ISSUE_NUMBER.match(number):
        return None
    issues = repo / "work" / "issues"
    for status in STATUS_FOLDERS:
        matches = sorted((issues / status).glob(f"{int(number):02d}-*.md"))
        if not matches:
            continue
        record = matches[0]
        if status != "closed":
            return Owner(record, None)
        committed = _last_commit_time(repo, ["--diff-filter=AR", "--", str(record)])
        return Owner(record, committed or time.time())
    return None


def _last_commit_time(repo: Path, log_args: list[str]) -> float | None:
    result = subprocess.run(
        ["git", "-C", str(repo), "log", "-1", "--format=%ct", *log_args],
        capture_output=True,
        text=True,
        check=False,
    )
    stamp = result.stdout.strip()
    return float(stamp) if result.returncode == 0 and stamp else None


def clean_evidence(root: Path, repo: Path, max_age_days: int, now: float, live: LiveUse) -> EvidenceCleanup:
    result = EvidenceCleanup(removed=[], failed=[])
    for folder in evidence_folders(root, repo):
        if not folder.is_expired(now, max_age_days) or _is_in_live_use(folder.path, live):
            continue
        try:
            shutil.rmtree(folder.path)
        except OSError as e:
            result.failed.append((folder.path, str(e)))
            continue
        result.removed.append(folder.path)
    return result


def _is_in_live_use(folder: Path, live: LiveUse) -> bool:
    folder = folder.resolve()
    return live.holds_a_cwd_within(folder) or any(is_inside(path, folder) for path in live.open_files)


def is_main_checkout(repo: Path) -> bool:
    """A linked worktree has its own git dir under the common one."""

    def rev_parse(flag: str) -> Path | None:
        result = subprocess.run(
            ["git", "-C", str(repo), "rev-parse", "--path-format=absolute", flag],
            capture_output=True,
            text=True,
            check=False,
        )
        return Path(result.stdout.strip()).resolve() if result.returncode == 0 else None

    git_dir = rev_parse("--git-dir")
    return git_dir is not None and git_dir == rev_parse("--git-common-dir")


def _size_and_files(folder: Path) -> tuple[int, int]:
    size = files = 0
    for path in folder.rglob("*"):
        if path.is_file() and not path.is_symlink():
            size += path.stat().st_size
            files += 1
    return size, files


def _status_text(folder: EvidenceFolder, now: float, max_age_days: int) -> str:
    if folder.owner is None:
        return "no owner: give it one or delete it"
    if folder.owner.closed_since is None:
        return "open"
    days = int((now - folder.owner.closed_since) // DAY)
    left = max_age_days - days
    return f"closed {days} days ago, " + ("expired" if left < 0 else f"expires in {left + 1} days")


def print_listing(root: Path, repo: Path, now: float, max_age_days: int) -> None:
    folders = evidence_folders(root, repo)
    if not folders:
        print(f"No evidence under {root}")
        return
    for folder in folders:
        size, files = _size_and_files(folder.path)
        name = folder.path.relative_to(root)
        status = _status_text(folder, now, max_age_days)
        print(f"{str(name):40} {size / 1048576:8.1f} MB {files:7} files  {status}")


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description="List or expire the evidence of the work records.")
    parser.add_argument("command", nargs="?", choices=["list", "clean"], default="list")
    parser.add_argument("--root", type=Path, default=EVIDENCE_ROOT, help=f"default {EVIDENCE_ROOT}")
    parser.add_argument("--max-age-days", type=int, default=MAX_AGE_DAYS)
    args = parser.parse_args(argv)
    now = time.time()
    if args.command == "list":
        print_listing(args.root, ENGINE_ROOT, now, args.max_age_days)
        return 0
    return 0 if clean_expired_evidence(print, args.root, args.max_age_days) else 1


def clean_expired_evidence(
    report: Callable[[str], None], root: Path = EVIDENCE_ROOT, max_age_days: int = MAX_AGE_DAYS
) -> bool:
    """Remove the expired folders and report each step. ``False`` when a removal failed."""
    if not is_main_checkout(ENGINE_ROOT):
        report("Skipped the evidence cleanup: it runs only from the main checkout")
        return True
    live = LiveUse.read()
    if live is None:
        report("Skipped the evidence cleanup: cannot inspect processes (no /proc)")
        return True
    result = clean_evidence(root, ENGINE_ROOT, max_age_days, time.time(), live)
    for path in result.removed:
        report(f"Removed the evidence of an owner closed > {max_age_days} days: {path}")
    for path, reason in result.failed:
        report(f"Warning: Could not remove {path}: {reason}")
    return not result.failed


if __name__ == "__main__":
    sys.exit(main())
