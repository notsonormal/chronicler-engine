"""The ``mutants`` worktree of the mutation runs, and the lock that lets one run use it at a time.

The worktree is one fixed linked worktree beside the other linked worktrees. cargo-mutants
mutates the source in place there, never in a checkout someone edits. While a run is live the
worktree carries a git lock, so worktree removal refuses it. Before a run and after it, the tree
is reset to a clean tree at the run's commit (``git stash`` is never used), and every process whose
working directory or executable lies in the worktree or its target dir is killed: a mutant can
break a test server's shutdown and leave game servers behind.

The run lock is a file beside the worktree, so every caller of the worktree takes the same lock,
whatever its results folder. The lock file names the run folder of the run that holds it.
"""

from __future__ import annotations

import contextlib
import fcntl
import os
import signal
import subprocess
import time
from pathlib import Path

import install_git_hooks
import live_use
import target_dir

WORKTREE_NAME = "mutants"
LEFTOVER_GRACE_SECS = 10
# The shared compile cache daemon may have started from the worktree; other builds still use it.
_SPARED_EXECUTABLES = {"sccache"}


class MutationError(RuntimeError):
    pass


def git(cwd: Path, *args: str, ok_codes: tuple[int, ...] = (0,)) -> str:
    proc = subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True)
    if proc.returncode not in ok_codes:
        raise MutationError(f"git {' '.join(args)}: {proc.stderr.strip() or proc.returncode}")
    return proc.stdout


def checkout_root(path: Path) -> Path:
    return Path(git(path, "rev-parse", "--show-toplevel").strip())


def worktree_path(caller: Path) -> Path:
    return install_git_hooks.worktrees_home(caller) / WORKTREE_NAME


def run_lock_path(worktree: Path) -> Path:
    return worktree.parent / f"{worktree.name}.lock"


def take_run_lock(worktree: Path) -> int | None:
    """The fd holding the run lock, or ``None`` while a run is live. The runner inherits the fd."""
    path = run_lock_path(worktree)
    path.parent.mkdir(parents=True, exist_ok=True)
    fd = os.open(path, os.O_RDWR | os.O_CREAT, 0o644)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except BlockingIOError:
        os.close(fd)
        return None
    return fd


def name_lock_holder(lock_fd: int, run_dir: Path) -> None:
    os.ftruncate(lock_fd, 0)
    os.pwrite(lock_fd, str(run_dir).encode(), 0)


def live_run_dir(worktree: Path) -> Path | None:
    """The run folder of the live run, or ``None`` when no run holds the lock."""
    if not run_is_live(worktree):
        return None
    holder = run_lock_path(worktree).read_text().strip()
    return Path(holder) if holder else None


def run_is_live(worktree: Path) -> bool:
    fd = take_run_lock(worktree)
    if fd is None:
        return True
    os.close(fd)
    return False


def _registered_worktrees(repo: Path) -> dict[Path, bool]:
    """Path → locked, for every worktree git knows."""
    trees: dict[Path, bool] = {}
    for block in git(repo, "worktree", "list", "--porcelain").strip().split("\n\n"):
        lines = block.splitlines()
        if lines and lines[0].startswith("worktree "):
            keys = {line.split(" ", 1)[0] for line in lines[1:]}
            trees[Path(lines[0][len("worktree ") :])] = "locked" in keys
    return trees


def _own_lineage() -> set[int]:
    """This process and its ancestors: a caller whose shell sits in the worktree is not killed."""
    parents = {p.pid: p.ppid for p in live_use.live_processes()}
    lineage, pid = {os.getpid()}, os.getppid()
    while pid > 1 and pid not in lineage:
        lineage.add(pid)
        pid = parents.get(pid, 0)
    return lineage


def leftover_processes(folders: list[Path]) -> list[live_use.LiveProcess]:
    spared = _own_lineage()
    return [
        process
        for process in live_use.live_processes()
        if process.pid not in spared
        and not (process.exe is not None and process.exe.name in _SPARED_EXECUTABLES)
        and any(process.lies_within(folder) for folder in folders if folder.exists())
    ]


def kill_leftovers(folders: list[Path], echo=print) -> list[int]:
    found = leftover_processes(folders)
    for process in found:
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.kill(process.pid, signal.SIGTERM)
    deadline = time.monotonic() + LEFTOVER_GRACE_SECS
    alive = [p.pid for p in found]
    while alive and time.monotonic() < deadline:
        time.sleep(0.5)
        alive = [pid for pid in alive if Path(f"/proc/{pid}").exists()]
    for pid in alive:
        with contextlib.suppress(ProcessLookupError, PermissionError):
            os.kill(pid, signal.SIGKILL)
    if found:
        echo(f"Killed {len(found)} leftover process(es): " + ", ".join(str(p.pid) for p in found))
    return [p.pid for p in found]


def _kill_worktree_leftovers(worktree: Path, echo) -> None:
    kill_leftovers([worktree, target_dir.checkout_target_dir(worktree)], echo)


def reset_worktree(worktree: Path, commit: str) -> None:
    git(worktree, "checkout", "--quiet", "--detach", "--force", commit)
    git(worktree, "reset", "--quiet", "--hard", commit)
    git(worktree, "clean", "-ffdxq")


def prepare_worktree(caller: Path, worktree: Path, commit: str, lock_reason: str, echo=print) -> None:
    """A clean, locked worktree at ``commit``: created on first use, reset on every other."""
    main = install_git_hooks.main_checkout(caller)
    if worktree.resolve() == main:
        raise MutationError(f"{worktree} is the main checkout")
    _kill_worktree_leftovers(worktree, echo)
    git(caller, "worktree", "prune")
    trees = _registered_worktrees(caller)
    if worktree not in trees:
        if worktree.exists():
            raise MutationError(f"{worktree} exists but is not a worktree of this repo; move it away")
        worktree.parent.mkdir(parents=True, exist_ok=True)
        git(caller, "worktree", "add", "--quiet", "--detach", str(worktree), commit)
        echo(f"Created the worktree {worktree}")
    elif trees[worktree]:
        git(caller, "worktree", "unlock", str(worktree))
    if checkout_root(worktree) != worktree:
        raise MutationError(f"{worktree} is not the top of a worktree")
    reset_worktree(worktree, commit)
    git(caller, "worktree", "lock", "--reason", lock_reason, str(worktree))


def release_worktree(worktree: Path, commit: str, echo=print) -> None:
    _kill_worktree_leftovers(worktree, echo)
    reset_worktree(worktree, commit)
    if _registered_worktrees(worktree).get(worktree):
        git(worktree, "worktree", "unlock", str(worktree))
