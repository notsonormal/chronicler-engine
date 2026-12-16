"""Remove linked git worktrees, but only ones that are safe to lose, and prune stale target dirs.

Lists every worktree with ``git worktree list --porcelain`` and inspects each one. A tree is
refused while any of these hold:

- it is the main worktree, or it is locked;
- its directory is missing (run ``git worktree prune`` for those);
- it is younger than ``--min-age-hours`` (default 24). Age counts from the newer mtime of
  the tree's ``HEAD`` and ``gitdir`` admin files, i.e. its creation or last checkout. This
  spares a fresh tree an agent is about to edit by path from another directory. The admin
  directory and ``index`` are not used: ``git status`` touches them, so a tree would never age;
- it is dirty (``git status --porcelain`` is not empty);
- it has commits that are not pushed. With an upstream, that means ``@{u}..HEAD`` is not
  empty. Without one, it means ``HEAD`` has commits that no remote-tracking ref reaches;
- a live process has its cwd inside it. This reads ``/proc/<pid>/cwd``. Without ``/proc``
  every tree is refused. Processes whose cwd can't be read (other users) are skipped.

The default is a dry run that prints a verdict per tree. ``--apply`` removes the safe ones
with ``git worktree remove`` (never ``--force``), re-inspecting each tree right before it
goes. Branches are kept; only the checked-out directory is removed, ignored files included.

Each checkout builds into its own target dir in a shared root outside every checkout
(``scripts/target_dir.py``). A tree removed by ``--apply`` takes its target dir with it.

``--prune-targets`` also weighs the target dir of every tree that survives, reporting it on the
line under that tree's verdict: ``prune`` (dry run), ``pruned``, or ``keep`` with a reason. Those
survivors are the trees that keep a multi-GiB target dir around. It then weighs each folder of the
shared root whose recorded checkout no longer exists, such as the target dir of a worktree that
was removed or moved by hand. A folder with no recorded checkout is kept. A folder whose checkout
exists but is not a worktree of this repo (another clone) is left out. A target dir is kept while
any of these hold:

- it belongs to the main worktree. That checkout is long-lived, so its target dir is the last one
  worth reclaiming;
- it is a symlink. It may point into another tree, so it is refused rather than followed;
- this process or a live process has its cwd inside the tree, or inside the target dir;
- its recorded checkout still exists (it belongs to a live linked worktree), it is not idle, and
  it is among the ``--keep-targets`` (default 8) most recently touched live non-main target dirs
  (including ones kept by the process or current-checkout checks). Idle counts from the newest
  mtime of the entries directly inside the target dir, against ``--min-age-hours``. This is
  approximate on purpose: a build in progress is caught by the process check, so the age only has
  to be roughly right. Any live non-main target dir past the newest ``--keep-targets`` is pruned
  even while under ``--min-age-hours``, unless another rule above keeps it. Orphan target dirs
  whose recorded checkout no longer exists do not count toward ``--keep-targets`` and are pruned
  regardless of ``--min-age-hours``, unless one of the safety rules above keeps them.

Tree-level vetoes do not carry over: a target dir ages on its own, so dirty, unpushed, locked and
too-new trees still get their target pruned.

``--apply`` extends the closing count with the pruned target dirs and the bytes they freed. A
target that cannot be deleted prints ``failed`` and, like the tree-level failures, only warns.

The full gate runs this with ``--apply --prune-targets`` (``python build.py remove-worktrees``
runs it alone). The tree the gate runs in is always refused, and its target is kept as well,
because the build's own cwd is inside it. Exit code 1 means a removal failed; the gate only warns
on it.

Usage: ``python scripts/remove_worktrees.py [--apply] [--min-age-hours N] [--keep-targets N]
[--prune-targets] [PATH ...]``. With paths, only those worktrees are considered, for both removal
and pruning.
"""

from __future__ import annotations

import argparse
import os
import shutil
import subprocess
import sys
import time
from dataclasses import dataclass
from pathlib import Path

import target_dir
from live_use import LiveUse, is_inside

DEFAULT_MIN_AGE_HOURS = 24.0
DEFAULT_KEEP_TARGETS = 8
_AGE_FILES_GIT_STATUS_LEAVES_ALONE = ("HEAD", "gitdir")


@dataclass
class Worktree:
    path: Path
    is_main: bool
    locked: bool
    prunable: bool


def git(cwd: Path, *args: str) -> subprocess.CompletedProcess[str]:
    return subprocess.run(["git", *args], cwd=cwd, capture_output=True, text=True)


def list_worktrees(repo: Path) -> list[Worktree]:
    # git worktree list --porcelain always prints the main worktree first.
    out = git(repo, "worktree", "list", "--porcelain")
    if out.returncode != 0:
        raise RuntimeError(out.stderr.strip() or "git worktree list failed")
    trees: list[Worktree] = []
    for block in out.stdout.strip().split("\n\n"):
        lines = block.splitlines()
        if not lines or not lines[0].startswith("worktree "):
            continue
        keys = {line.split(" ", 1)[0] for line in lines[1:]}
        trees.append(
            Worktree(
                path=Path(lines[0][len("worktree ") :]),
                is_main=not trees,
                locked="locked" in keys,
                prunable="prunable" in keys,
            )
        )
    return trees


def unpushed_reason(path: Path) -> str | None:
    upstream = git(path, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
    if upstream.returncode == 0:
        count = git(path, "rev-list", "--count", "@{u}..HEAD")
        where = f"upstream {upstream.stdout.strip()}"
    else:
        count = git(path, "rev-list", "--count", "HEAD", "--not", "--remotes")
        where = "any remote"
    if count.returncode != 0:
        return f"cannot count unpushed commits: {count.stderr.strip()}"
    n = int(count.stdout.strip() or "0")
    return f"{n} commit(s) not on {where}" if n else None


def age_hours(path: Path) -> float | None:
    """Hours since the tree was created or last checked out."""
    git_dir = git(path, "rev-parse", "--absolute-git-dir")
    if git_dir.returncode != 0:
        return None
    admin = Path(git_dir.stdout.strip())
    try:
        newest = max(
            (admin / name).stat().st_mtime for name in _AGE_FILES_GIT_STATUS_LEAVES_ALONE
        )
    except OSError:
        return None
    return (time.time() - newest) / 3600


def refusal(
    tree: Worktree, live: LiveUse | None, min_age_hours: float = DEFAULT_MIN_AGE_HOURS
) -> str | None:
    if tree.is_main:
        return "main worktree"
    if tree.locked:
        return "locked"
    if tree.prunable or not tree.path.is_dir():
        return "directory missing; run `git worktree prune`"
    age = age_hours(tree.path)
    if age is None:
        return "cannot read worktree age"
    if age < min_age_hours:
        return f"too new ({age:.1f}h old, minimum {min_age_hours:g}h)"
    status = git(tree.path, "status", "--porcelain")
    if status.returncode != 0:
        return f"cannot read status: {status.stderr.strip()}"
    if status.stdout.strip():
        return "dirty working tree"
    reason = unpushed_reason(tree.path)
    if reason:
        return reason
    if live is None:
        return "cannot inspect processes (no /proc)"
    holders = live.cwds_within(tree.path)
    if holders:
        return f"live process cwd inside tree ({holders[0]})"
    return None


def target_idle_hours(target: Path) -> float | None:
    try:
        stamps = [entry.stat(follow_symlinks=False).st_mtime for entry in target.iterdir()]
        # A directory's mtime records its last gained or lost entry.
        newest = max(stamps) if stamps else target.stat().st_mtime
    except OSError:
        return None
    return (time.time() - newest) / 3600


def dir_size(target: Path) -> int:
    """Cargo hard-links uplifted artifacts, so count each inode once."""
    total = 0
    seen: set[tuple[int, int]] = set()
    for root, _dirs, names in os.walk(target):
        for name in names:
            try:
                stat = (Path(root) / name).lstat()
            except OSError:
                continue  # vanished mid-walk
            if (stat.st_dev, stat.st_ino) in seen:
                continue
            seen.add((stat.st_dev, stat.st_ino))
            total += stat.st_size
    return total


def size_text(size: int) -> str:
    for unit, factor in (("GiB", 1024**3), ("MiB", 1024**2), ("KiB", 1024)):
        if size >= factor:
            return f"{size / factor:.1f} {unit}"
    return f"{size} bytes"


def delete_target(target: Path) -> int | None:
    size = dir_size(target)
    try:
        shutil.rmtree(target)
    except OSError as exc:
        print(f"failed  {target}: cannot delete ({exc})")
        return None
    return size


def newest_targets(targets: list[Path], limit: int) -> set[Path]:
    if limit <= 0:
        return set()
    timed: list[tuple[float, str, Path]] = []
    for target in targets:
        if not target.is_dir() or target.is_symlink():
            continue
        idle = target_idle_hours(target)
        if idle is not None:
            timed.append((idle, str(target), target))
    timed.sort()
    return {target for _, _, target in timed[:limit]}


def prune_target(
    target: Path,
    checkout: Path,
    keep_reason: str | None,
    live: LiveUse | None,
    min_age_hours: float,
    apply: bool,
    keep_if_fresh: bool,
    prune_reason: str | None = None,
) -> tuple[bool, int]:
    if not target.is_dir():
        return False, 0
    idle = target_idle_hours(target)
    holders = (
        []
        if live is None
        else sorted({*live.cwds_within(checkout), *live.cwds_within(target)})
    )
    if keep_reason:
        reason = keep_reason
    elif target.is_symlink():
        reason = "is a symlink"
    elif is_inside(Path.cwd(), checkout):
        reason = "current checkout"
    elif live is None:
        reason = "cannot inspect processes (no /proc)"
    elif holders:
        reason = f"live process cwd inside tree ({holders[0]})"
    elif idle is None:
        reason = "cannot read target dir"
    elif prune_reason is None and idle < min_age_hours and keep_if_fresh:
        reason = f"idle {idle:.1f}h (minimum {min_age_hours:g}h)"
    else:
        reason = None
    if reason:
        print(f"keep    {target}: {reason}")
        return False, 0
    why = prune_reason or (
        f"idle {idle:.0f}h" if idle >= min_age_hours else f"idle {idle:.1f}h, over keep limit"
    )
    if not apply:
        print(f"prune   {target} (dry run; {size_text(dir_size(target))}, {why})")
        return False, 0
    size = delete_target(target)
    if size is None:
        return False, 0
    print(f"pruned  {target} (freed {size_text(size)}, {why})")
    return True, size


def remove_target_of_removed_tree(tree: Path) -> int:
    target = target_dir.checkout_target_dir(tree)
    if not target.is_dir() or target.is_symlink():
        return 0
    size = delete_target(target)
    if size is None:
        return 0
    print(f"removed {target} (target dir of the removed tree, freed {size_text(size)})")
    return size


def orphan_targets(trees: list[Worktree]) -> list[tuple[Path, Path | None]]:
    known = {target_dir.checkout_target_dir(tree.path) for tree in trees}
    orphans = []
    for folder in target_dir.all_target_dirs():
        if folder in known:
            continue
        checkout = target_dir.recorded_checkout(folder)
        if checkout is None or not checkout.exists():
            orphans.append((folder, checkout))
    return orphans


def main(argv: list[str] | None = None) -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("--apply", action="store_true", help="remove safe trees (default: dry run)")
    parser.add_argument(
        "--min-age-hours",
        type=float,
        default=DEFAULT_MIN_AGE_HOURS,
        help=(
            "refuse trees created or checked out more recently, and keep target dirs"
            " touched more recently (default: %(default)g)"
        ),
    )
    parser.add_argument(
        "--keep-targets",
        type=int,
        default=DEFAULT_KEEP_TARGETS,
        help=(
            "keep at most this many most recently touched live non-main target dirs under"
            " --min-age-hours (default: %(default)d)"
        ),
    )
    parser.add_argument(
        "--prune-targets",
        action="store_true",
        help="also prune the surviving trees' stale target dirs (default: report them only)",
    )
    parser.add_argument("paths", nargs="*", type=Path, help="only consider these worktrees")
    args = parser.parse_args(argv)
    if args.keep_targets < 0:
        parser.error("--keep-targets must be >= 0")

    repo = Path.cwd()
    trees = list_worktrees(repo)
    every_tree = list(trees)
    if args.paths:
        wanted = {p.resolve() for p in args.paths}
        trees = [t for t in trees if t.path.resolve() in wanted]
        missing = wanted - {t.path.resolve() for t in trees}
        for path in sorted(missing):
            print(f"skip    {path}: not a worktree of this repo")

    surviving: list[tuple[Worktree, str]] = []
    paths_removed_or_removable: set[Path] = set()
    removed = failed = pruned = freed = 0
    live = LiveUse.read()
    for tree in trees:
        reason = refusal(tree, live, args.min_age_hours)
        if reason:
            verdict = f"refuse  {tree.path}: {reason}"
            if args.prune_targets:
                surviving.append((tree, verdict))
            else:
                print(verdict)
        elif not args.apply:
            print(f"safe    {tree.path} (dry run; pass --apply to remove)")
            paths_removed_or_removable.add(tree.path.resolve())
        else:
            result = git(repo, "worktree", "remove", str(tree.path))
            if result.returncode != 0:
                verdict = f"failed  {tree.path}: {result.stderr.strip()}"
                if args.prune_targets:
                    surviving.append((tree, verdict))
                else:
                    print(verdict)
                failed += 1
            else:
                print(f"removed {tree.path}")
                removed += 1
                paths_removed_or_removable.add(tree.path.resolve())
                freed += remove_target_of_removed_tree(tree.path)

    if args.prune_targets:
        all_orphans = orphan_targets(every_tree)
        non_main_targets = [
            target_dir.checkout_target_dir(tree.path)
            for tree in every_tree
            if not tree.is_main and tree.path.resolve() not in paths_removed_or_removable
        ]
        targets_within_keep_count = newest_targets(non_main_targets, args.keep_targets)

        for tree, verdict in surviving:
            print(verdict)
            target = target_dir.checkout_target_dir(tree.path)
            done, size = prune_target(
                target,
                tree.path,
                "main worktree" if tree.is_main else None,
                live,
                args.min_age_hours,
                args.apply,
                keep_if_fresh=target in targets_within_keep_count,
            )
            pruned += done
            freed += size
        if not args.paths:
            for folder, checkout in all_orphans:
                done, size = prune_target(
                    folder,
                    checkout or folder,
                    None if checkout is not None else "no checkout recorded",
                    live,
                    args.min_age_hours,
                    args.apply,
                    keep_if_fresh=False,
                    prune_reason="checkout missing" if checkout is not None else None,
                )
                pruned += done
                freed += size
    if args.apply:
        summary = f"{removed} worktree(s) removed"
        if args.prune_targets:
            summary += f", {pruned} target dir(s) pruned (freed {size_text(freed)})"
        print(summary)
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
