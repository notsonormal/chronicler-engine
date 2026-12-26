"""The checkout of the engine that a trial or a replay tests.

``CHRONICLER_ENGINE`` names it. Every read of the engine's ``data/`` and every ``git`` call about
the engine goes through this module. There is no default: a tool that picked one by itself could
test the presets of the wrong engine without a word.
"""

from __future__ import annotations

import os
import subprocess
from pathlib import Path

VARIABLE = "CHRONICLER_ENGINE"
KIND_FILES = {"go": "go.mod", "rust": "Cargo.toml"}


class EngineCheckoutError(Exception):
    """``CHRONICLER_ENGINE`` is missing, or names no checkout of the engine."""


def root() -> Path:
    value = os.environ.get(VARIABLE)
    if not value:
        raise EngineCheckoutError(f"set {VARIABLE} to the checkout of the engine under test")
    path = Path(value).expanduser().resolve()
    if not (path / "data" / "prompt_presets").is_dir() or not any((path / name).is_file() for name in KIND_FILES.values()):
        raise EngineCheckoutError(f"{VARIABLE}={value} is not a checkout of the engine")
    return path


def data(*parts: str) -> Path:
    return root().joinpath("data", *parts)


def kind() -> str:
    path = root()
    return next(name for name, marker in KIND_FILES.items() if (path / marker).is_file())


def require_kind(found: str) -> None:
    """Refuses a Game database of one engine beside the checkout of the other."""
    if kind() != found:
        raise EngineCheckoutError(f"the database belongs to the {found} engine, and {VARIABLE}={root()} is the {kind()} one")


def git(*args: str) -> subprocess.CompletedProcess:
    return subprocess.run(["git", *args], cwd=root(), capture_output=True, text=True, check=False)


def commit() -> str | None:
    shown = git("rev-parse", "HEAD")
    return shown.stdout.strip() if shown.returncode == 0 else None
