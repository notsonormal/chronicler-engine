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


def passes_folder() -> Path:
    return gate_reuse.passes_of(STEP)


def checkout_state(checkout: str) -> tuple[str, bool]:
    return _git(checkout, "rev-parse", "HEAD"), bool(_git(checkout, "status", "--porcelain"))


def tree_of_commit(checkout: str, commit: str) -> str:
    return _git(checkout, "rev-parse", f"{commit}^{{tree}}")


def record(tree: str, checkout: str, seconds: int) -> None:
    if not TREE_RE.match(tree):
        raise ValueError(f"not a tree hash: {tree!r}")
    details = {"tree": tree, "time": time.time(), "checkout": checkout, "seconds": seconds}
    gate_reuse.store_record(passes_folder(), tree, details)


def record_after_gate(checkout: str, head_before: str, dirty_before: bool, seconds: int) -> tuple[str | None, str]:
    """Store the passed tree when the run started and ended on the same clean commit."""
    if dirty_before:
        return None, "recorded nothing: the checkout had changes"
    head_after = _git(checkout, "rev-parse", "HEAD")
    if head_after != head_before:
        return None, "recorded nothing: HEAD changed while the gate ran"
    if _git(checkout, "status", "--porcelain"):
        return None, "recorded nothing: the checkout has changes"
    tree = tree_of_commit(checkout, head_after)
    record(tree, checkout, seconds)
    return tree, f"recorded the passed tree {tree}"


def has_pass(tree: str) -> bool:
    if not TREE_RE.match(tree):
        return False
    try:
        stored = json.loads((passes_folder() / tree).read_text())
    except (OSError, ValueError):
        return False
    return stored.get("tree") == tree
