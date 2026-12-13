"""The layout of the linked worktrees, and the ``worktrees`` link of the main checkout.

The linked worktrees live outside the checkout, in ``<parent>/worktrees/<main checkout>/``,
so ``find`` and the other tree walks of the checkout never enter them. The checkout holds a
symlink ``worktrees`` to that folder, so an agent finds them by listing the project root.
The folder is made before the link, so the link never dangles. Only the main checkout gets the
link: a linked worktree is inside that folder, so its own link would point at its own parent.

Safe to run repeatedly and invoked as ``python build.py worktrees-link``, which the full gate runs first.
"""

import os
import subprocess
from pathlib import Path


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


if __name__ == "__main__":
    message = link_worktrees_in_main_checkout(Path(__file__).resolve().parents[1])
    if message:
        print(message)
