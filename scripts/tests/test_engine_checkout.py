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

    def test_the_narrator_pattern_takes_each_narrator_request_that_the_engine_sent(self):
        recorded = Path("/workspace/chronicler-engine-go/internal/application/prompt/testdata/rust")
        if not recorded.is_dir():
            self.skipTest("the Go checkout is not on this machine")
        split = []
        for path in sorted(recorded.glob("*.request.json")):
            text = json.loads(path.read_text(encoding="utf-8"))["messages"][-1]["content"]
            if not isinstance(text, str) or not text.endswith(versions.CLOSING_LINE) or "<Rewrite" in text or "<Draft" in text:
                continue
            with self.subTest(request=path.name):
                before, block, after = versions.split_narration_user(text)
                self.assertEqual(f"{before}\n\n{block}{after}", text)
                split.append(path.name)
        self.assertTrue({"guide.request.json", "event_narration.request.json", "nudge_narration.request.json"} <= set(split), split)

    def test_each_tool_refuses_a_missing_setting_with_one_line(self):
        environment = {key: value for key, value in os.environ.items() if key != engine_checkout.VARIABLE}
        export = self.folder / "export.json"
        export.write_text("{}", encoding="utf-8")
        for command in (
            ["trial.py", "rebuild", str(self.folder), "--export", str(export)],
            ["eval/loop.py", "run", "--cases", "x", "--connection", "c", "--trial", "t"],
        ):
            with self.subTest(command=command[0]):
                run = subprocess.run(
                    [sys.executable, str(SCRIPTS / command[0]), *command[1:]], env=environment, capture_output=True, text=True, check=False
                )
                self.assertEqual(run.returncode, 1)
                self.assertRegex(run.stderr, r"^\S+: set CHRONICLER_ENGINE to the checkout of the engine under test\n$")


if __name__ == "__main__":
    unittest.main()
