"""Regression tests for `scripts/validate_data.py`.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import validate_data as vd  # noqa: E402


class ScenarioCharacterTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.chars_dir = Path(self._tmp.name)
        for name in ("carla", "bartender"):
            (self.chars_dir / f"{name}.json").write_text("{}", encoding="utf-8")

    def test_reads_the_key_characters(self) -> None:
        scenario = {"id": "s1", "characters": ["carla"]}
        self.assertEqual(vd.scenario_character_ids(scenario), ["carla"])
        self.assertEqual(vd.missing_scenario_characters([scenario], self.chars_dir), [])

    def test_reads_the_older_key_npcs(self) -> None:
        scenario = {"id": "s1", "npcs": ["bartender", "ghost"]}
        self.assertEqual(vd.scenario_character_ids(scenario), ["bartender", "ghost"])
        self.assertEqual(
            vd.missing_scenario_characters([scenario], self.chars_dir),
            [("s1", "ghost", self.chars_dir / "ghost.json")],
        )

    def test_an_unknown_character_id_is_reported(self) -> None:
        scenario = {"id": "s1", "characters": ["carla", "nobody"]}
        self.assertEqual(
            vd.missing_scenario_characters([scenario], self.chars_dir),
            [("s1", "nobody", self.chars_dir / "nobody.json")],
        )

    def test_a_scenario_with_neither_key_names_no_character(self) -> None:
        self.assertEqual(vd.scenario_character_ids({"id": "s1"}), [])
        self.assertEqual(vd.missing_scenario_characters([{"id": "s1"}], self.chars_dir), [])


class ImageLineTests(unittest.TestCase):
    def setUp(self) -> None:
        self._tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self._tmp.cleanup)
        self.base_dir = Path(self._tmp.name)
        (self.base_dir / "data" / "images").mkdir(parents=True)
        (self.base_dir / "data" / "images" / "home.png").write_bytes(b"")

    def test_only_a_line_that_holds_one_image_is_an_image_line(self) -> None:
        text = "Intro\n\n![Home](data/images/home.png)\n\nA ![cat](data/images/cat.png) inline."
        self.assertEqual(vd.image_line_paths(text), ["data/images/home.png"])

    def test_an_image_line_whose_file_exists_passes(self) -> None:
        self.assertEqual(
            vd.check_image_lines(self.base_dir, "![Home](data/images/home.png)", "ctx"), 0
        )

    def test_a_local_image_line_whose_file_is_missing_fails(self) -> None:
        text = "![Gone](data/images/gone.png)\n![Up](assets/gone.png)"
        self.assertEqual(vd.check_image_lines(self.base_dir, text, "ctx"), 2)

    def test_a_remote_image_line_is_not_checked(self) -> None:
        text = "![Remote](https://example.com/a.png)\n![Plain](http://example.com/b.png)"
        self.assertEqual(vd.check_image_lines(self.base_dir, text, "ctx"), 0)


if __name__ == "__main__":
    unittest.main()
