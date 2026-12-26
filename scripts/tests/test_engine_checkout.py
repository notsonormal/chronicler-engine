"""Unit tests for scripts/engine_checkout.py, and for the tools that read the engine through it."""

from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
import unittest
import unittest.mock
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))

import engine_checkout  # noqa: E402
import versions  # noqa: E402
from engine_support import REPO_ROOT, fake_checkout, use_engine  # noqa: E402

PRESET = "data/prompt_presets/quantifier/default.json"


class EngineCheckoutTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.folder = Path(directory.name)

    def test_a_missing_or_wrong_path_is_refused_and_no_other_checkout_is_used(self):
        self.assertRaises(engine_checkout.EngineCheckoutError, self.root_with, None)
        self.assertRaises(engine_checkout.EngineCheckoutError, self.root_with, "")
        self.assertRaises(engine_checkout.EngineCheckoutError, self.root_with, str(self.folder / "gone"))
        self.assertRaises(engine_checkout.EngineCheckoutError, self.root_with, str(self.folder))

    def root_with(self, value):
        with unittest.mock.patch.dict(os.environ):
            os.environ.pop(engine_checkout.VARIABLE, None)
            if value is not None:
                os.environ[engine_checkout.VARIABLE] = value
            return engine_checkout.root()

    def test_the_kind_comes_from_the_module_file_and_a_database_of_the_other_engine_is_refused(self):
        use_engine(self, fake_checkout(self.folder, "go.mod"))

        self.assertEqual(engine_checkout.kind(), "go")
        engine_checkout.require_kind("go")
        with self.assertRaisesRegex(engine_checkout.EngineCheckoutError, "belongs to the rust engine"):
            engine_checkout.require_kind("rust")

    def test_a_preset_and_its_git_source_come_from_the_named_checkout(self):
        engine = fake_checkout(self.folder, "go.mod")
        content = json.loads((REPO_ROOT / PRESET).read_text(encoding="utf-8"))
        path = engine / PRESET
        path.parent.mkdir(parents=True)
        path.write_text(json.dumps({**content, "role": "committed here only"}), encoding="utf-8")
        for command in (["init", "-q"], ["add", "-A"], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "x"]):
            subprocess.run(["git", *command], cwd=engine, check=True)
        path.write_text(json.dumps({**content, "role": "edited here only"}), encoding="utf-8")
        use_engine(self, engine)

        self.assertEqual(versions.load_preset(PRESET).content["role"], "edited here only")
        self.assertEqual(versions.load_preset(f"git:HEAD:{PRESET}").content["role"], "committed here only")
        self.assertEqual(len(engine_checkout.commit()), 40)

    def test_a_git_source_that_the_checkout_does_not_know_names_the_checkout(self):
        engine = fake_checkout(self.folder, "go.mod")
        subprocess.run(["git", "init", "-q"], cwd=engine, check=True)
        use_engine(self, engine)

        with self.assertRaises(versions.VersionRefused) as refused:
            versions.load_preset(f"git:deadbeef1234:{PRESET}")
        self.assertIn(str(engine.resolve()), str(refused.exception))


if __name__ == "__main__":
    unittest.main()
