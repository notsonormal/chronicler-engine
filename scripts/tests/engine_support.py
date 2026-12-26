"""Points the tools at a checkout of the engine, for one test or one module."""

import os
import unittest.mock
from pathlib import Path

import engine_checkout

REPO_ROOT = Path(__file__).resolve().parents[2]


def engine_at(path=REPO_ROOT):
    return unittest.mock.patch.dict(os.environ, {engine_checkout.VARIABLE: str(path)})


def use_engine(test, path=REPO_ROOT):
    patch = engine_at(path)
    patch.start()
    test.addCleanup(patch.stop)


def fake_checkout(folder, marker="Cargo.toml"):
    folder = Path(folder)
    (folder / "data" / "prompt_presets").mkdir(parents=True, exist_ok=True)
    (folder / marker).touch()
    return folder
