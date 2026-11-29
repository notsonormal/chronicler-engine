"""Install git hooks from scripts/git-hooks/ to .git/hooks/, and link the worktrees folder.

Safe to run repeatedly and invoked as ``python build.py install-hooks``
(which the full gate runs first): an installed hook identical to its source
is left untouched, a missing one is installed, and a differing one is backed
up to ``<name>.bak-<timestamp>`` before being replaced.

The linked worktrees live outside the checkout, in ``<parent>/worktrees/<main checkout>/``,
so ``find`` and the other tree walks of the checkout never enter them. The checkout holds a
symlink ``worktrees`` to that folder, so an agent finds them by listing the project root.
The folder is made before the link, so the link never dangles. Only the main checkout gets the
link: a linked worktree is inside that folder, so its own link would point at its own parent.
"""

import os
import shutil
import subprocess
import sys
import time
from pathlib import Path


def find_repo_root() -> Path:
    """Resolve the worktree root via git so linked worktrees resolve too."""
    out = subprocess.run(
        ["git", "rev-parse", "--show-toplevel"],
        cwd=Path(__file__).resolve().parent,
        capture_output=True,
        text=True,
        check=True,
    )
    return Path(out.stdout.strip())


def find_hooks_dst(repo_root: Path) -> Path:
    """Resolve the shared hooks dir (per-repository, common across worktrees)."""
    out = subprocess.run(
        ["git", "rev-parse", "--git-common-dir"],
        cwd=repo_root,
        capture_output=True,
        text=True,
        check=True,
    )
    git_common = Path(out.stdout.strip())
    if not git_common.is_absolute():
        git_common = (repo_root / git_common).resolve()
    return git_common / "hooks"


def main_checkout(repo_root: Path) -> Path:
    out = subprocess.run(
        ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
        cwd=repo_root,
        capture_output=True,
        text=True,
        check=True,
    )
    return Path(out.stdout.strip()).resolve().parent


def worktrees_home(repo_root: Path) -> Path:
    """The folder of the linked worktrees: beside the main checkout, shared by every worktree."""
    main = main_checkout(repo_root)
    return main.parent / "worktrees" / main.name


def ensure_worktrees_link(repo_root: Path, home: Path) -> str:
    """Make ``<repo_root>/worktrees`` a link to ``home``; never replace anything else in its place."""
    link = repo_root / "worktrees"
    if link.exists() and not link.is_symlink():
        return f"Warning: {link} is not a link, so it was left as it is. Move its content to {home}."
    if link.is_symlink() and Path(os.readlink(link)) != home:
        return f"Warning: {link} points to {os.readlink(link)}, not {home}, so it was left as it is."
    home.mkdir(parents=True, exist_ok=True)
    if link.is_symlink():
        return f"Up to date: {link} -> {home}"
    link.symlink_to(home, target_is_directory=True)
    return f"Linked {link} -> {home}"


def link_worktrees_in_main_checkout(repo_root: Path) -> str | None:
    """Link only the main checkout. A linked worktree is inside the folder, so its own link would
    point at its own parent."""
    if repo_root.resolve() != main_checkout(repo_root):
        return None
    return ensure_worktrees_link(repo_root, worktrees_home(repo_root))


def install_hooks() -> int:
    try:
        repo_root = find_repo_root()
        hooks_dst = find_hooks_dst(repo_root)
    except subprocess.CalledProcessError as e:
        print(f"Error: git could not resolve the repository: {e.stderr.strip()}", file=sys.stderr)
        return 1

    hooks_src = repo_root / "scripts" / "git-hooks"
    if not hooks_src.is_dir():
        print(f"Error: source hooks directory not found: {hooks_src}", file=sys.stderr)
        return 1

    hooks_dst.mkdir(parents=True, exist_ok=True)

    installed = 0
    for hook_file in sorted(hooks_src.iterdir()):
        if not hook_file.is_file():
            continue
        dst = hooks_dst / hook_file.name
        if dst.exists():
            if dst.read_bytes() == hook_file.read_bytes():
                print(f"Up to date: {dst.name}")
                continue
            backup = dst.with_name(f"{dst.name}.bak-{time.strftime('%Y%m%d-%H%M%S')}")
            shutil.copy2(dst, backup)
            print(f"Backed up modified {dst.name} -> {backup.name}")
        shutil.copy2(hook_file, dst)
        if sys.platform != "win32":
            import stat

            dst.chmod(dst.stat().st_mode | stat.S_IXUSR | stat.S_IXGRP | stat.S_IXOTH)
        print(f"Installed {dst.name}")
        installed += 1

    print(f"\n{installed} hook(s) installed to {hooks_dst}")
    message = link_worktrees_in_main_checkout(repo_root)
    if message:
        print(message)
    return 0


if __name__ == "__main__":
    sys.exit(install_hooks())
