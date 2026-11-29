"""The cargo target dir of a checkout: one folder per checkout, under one root outside every checkout.

The build output does not live in the checkout, so ``find`` and the other tree walks of the
checkout never enter it, and ``cargo clean`` never meets the databases in ``db/``. Each checkout
gets its own folder: two checkouts that shared one would block each other on the cargo lock and
rebuild each other's files. ``.cargo/config.toml`` is tracked and every worktree reads it, so it
cannot name a folder per checkout; ``build.py`` sets ``CARGO_TARGET_DIR`` instead.

The folder name is the checkout's folder name and a short hash of its absolute path, so two
checkouts with the same name do not collide. Each folder records the path of its checkout in
``.chronicler-checkout``, so ``scripts/remove_worktrees.py`` finds the folder of a checkout that is
gone.

``CHRONICLER_TARGET_ROOT`` sets the root. The default is ``$XDG_CACHE_HOME/chronicler-targets``,
or ``~/.cache/chronicler-targets``.
"""

from __future__ import annotations

import hashlib
import os
from pathlib import Path

ROOT_ENV = "CHRONICLER_TARGET_ROOT"
CHECKOUT_FILE = ".chronicler-checkout"


def target_root() -> Path:
    override = os.environ.get(ROOT_ENV)
    if override:
        return Path(override)
    cache = os.environ.get("XDG_CACHE_HOME") or str(Path.home() / ".cache")
    return Path(cache) / "chronicler-targets"


def checkout_target_dir(checkout: Path, root: Path | None = None) -> Path:
    """Where the target dir of ``checkout`` is or would be. It creates nothing."""
    checkout = checkout.resolve()
    digest = hashlib.sha256(str(checkout).encode()).hexdigest()[:8]
    return (root or target_root()) / f"{checkout.name}-{digest}"


def prepare_target_dir(checkout: Path, root: Path | None = None) -> Path:
    """The target dir of ``checkout``, made and recorded: the one way to create one.

    ``checkout_target_dir`` only looks a folder up and creates nothing, so no folder of the root
    exists without its ``.chronicler-checkout`` record.
    """
    folder = checkout_target_dir(checkout, root)
    marker = folder / CHECKOUT_FILE
    text = f"{checkout.resolve()}\n"
    try:
        if not (marker.is_file() and marker.read_text() == text):
            folder.mkdir(parents=True, exist_ok=True)
            marker.write_text(text)
    except OSError:
        pass  # the record only helps the prune; a build never fails on it
    return folder


def coverage_report_path(checkout: Path) -> Path:
    """Where ``build.py --coverage`` writes the llvm-cov JSON report of ``checkout``."""
    return checkout_target_dir(checkout) / "llvm-cov" / "coverage.json"


def recorded_checkout(folder: Path) -> Path | None:
    try:
        text = (folder / CHECKOUT_FILE).read_text().strip()
    except OSError:
        return None
    return Path(text) if text else None


def all_target_dirs(root: Path | None = None) -> list[Path]:
    root = root or target_root()
    if not root.is_dir():
        return []
    return sorted(p for p in root.iterdir() if p.is_dir() and not p.is_symlink())
