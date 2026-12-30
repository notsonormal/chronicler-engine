#!/usr/bin/env python3
"""Records that the merge gate passed on a tree, and reads the record for the push hook.

A tree hash names the content of the checkout, not a commit, so a merge that leaves the
files unchanged keeps the pass.

Passes live in the `gate-passes` cache folder of `scripts/gate_reuse.py`, one file per tree.
"""

import json
import re
import subprocess
import time
from pathlib import Path

import gate_reuse

STEP = "trees"
TREE_RE = re.compile(r"^[0-9a-f]{40}$")


def _git(checkout: str, *args: str) -> str:
    return subprocess.run(
        ["git", "-C", checkout, *args],
        capture_output=True,
        text=True,
        check=True,
    ).stdout.strip()


def _status(checkout: str) -> str:
    # --no-optional-locks stops status from rewriting the index, whose change time is watched.
    return _git(checkout, "--no-optional-locks", "status", "--porcelain")


def tree_of_commit(checkout: str, commit: str) -> str:
    return _git(checkout, "rev-parse", f"{commit}^{{tree}}")


def _watched_paths(checkout: Path, git_dir: Path) -> list:
    listed = subprocess.run(
        ["git", "-C", str(checkout), "ls-files", "-z"],
        capture_output=True,
        text=True,
        check=True,
    ).stdout
    paths = [checkout / rel for rel in listed.split("\0") if rel]
    paths.extend([git_dir / "HEAD", git_dir / "index"])
    return paths


class GateRun:
    """The checkout as it was when the gate started, to decide whether the pass can be stored."""

    def __init__(self, checkout: str):
        self.checkout = Path(checkout).resolve()
        self.started = time.time()
        text = str(self.checkout)
        self.head = _git(text, "rev-parse", "HEAD")
        self.clean = not _status(text)
        git_dir = Path(_git(text, "rev-parse", "--absolute-git-dir"))
        self.paths = _watched_paths(self.checkout, git_dir)

    def starting_note(self) -> str | None:
        if not self.clean:
            return "this run will record nothing: the checkout has changes"
        return None

    def finish(self, seconds: int) -> tuple[str | None, str]:
        text = str(self.checkout)
        if not self.clean:
            return None, "recorded nothing: the checkout had changes"
        if _git(text, "rev-parse", "HEAD") != self.head:
            return None, "recorded nothing: HEAD changed while the gate ran"
        if _status(text):
            return None, "recorded nothing: the checkout has changes"
        if gate_reuse.changed_since(self.started, self.paths):
            return None, "recorded nothing: a file changed while the gate ran"
        tree = tree_of_commit(text, self.head)
        record(tree, text, seconds)
        return tree, f"recorded the passed tree {tree}"


def record(tree: str, checkout: str, seconds: int) -> None:
    if not TREE_RE.match(tree):
        raise ValueError(f"not a tree hash: {tree!r}")
    details = {"tree": tree, "time": time.time(), "checkout": checkout, "seconds": seconds}
    gate_reuse.store_record(gate_reuse.passes_of(STEP), tree, details)


def has_pass(tree: str) -> bool:
    if not TREE_RE.match(tree):
        return False
    try:
        stored = json.loads((gate_reuse.passes_of(STEP) / tree).read_text())
    except (OSError, ValueError):
        return False
    return stored.get("tree") == tree
