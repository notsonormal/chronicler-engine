"""Unit tests for scripts/target_dir.py."""

from __future__ import annotations

import os
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import target_dir  # noqa: E402


class TargetDirTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name).resolve()
        self.root = self.base / "targets"

    def test_the_target_dir_is_outside_the_checkout_under_the_root(self):
        checkout = self.base / "work" / "engine"
        found = target_dir.checkout_target_dir(checkout, self.root)
        self.assertEqual(found.parent, self.root)
        self.assertNotIn(checkout, found.parents)
        self.assertTrue(found.name.startswith("engine-"))

    def test_two_checkouts_with_one_name_get_two_folders(self):
        first = target_dir.checkout_target_dir(self.base / "a" / "engine", self.root)
        second = target_dir.checkout_target_dir(self.base / "b" / "engine", self.root)
        self.assertNotEqual(first, second)

    def test_the_root_comes_from_the_environment_first(self):
        with mock.patch.dict(os.environ, {target_dir.ROOT_ENV: str(self.root)}):
            self.assertEqual(target_dir.target_root(), self.root)

    def test_the_default_root_is_in_the_user_cache(self):
        env = {"XDG_CACHE_HOME": str(self.base / "cache")}
        with mock.patch.dict(os.environ, env, clear=True):
            self.assertEqual(target_dir.target_root(), self.base / "cache" / "chronicler-targets")

    def test_a_prepared_target_dir_exists_and_records_its_checkout(self):
        checkout = self.base / "engine"
        folder = target_dir.prepare_target_dir(checkout, self.root)
        self.assertEqual(folder, target_dir.checkout_target_dir(checkout, self.root))
        self.assertTrue(folder.is_dir())
        self.assertEqual(target_dir.recorded_checkout(folder), checkout)

    def test_the_lookup_creates_nothing(self):
        target_dir.checkout_target_dir(self.base / "engine", self.root)
        self.assertFalse(self.root.exists())

    def test_the_coverage_report_is_in_the_target_dir_of_the_checkout(self):
        checkout = self.base / "engine"
        with mock.patch.dict(os.environ, {target_dir.ROOT_ENV: str(self.root)}):
            report = target_dir.coverage_report_path(checkout)
        self.assertEqual(
            report, target_dir.checkout_target_dir(checkout, self.root) / "llvm-cov" / "coverage.json"
        )

    def test_an_unrecorded_folder_has_no_checkout(self):
        folder = self.root / "stray"
        folder.mkdir(parents=True)
        self.assertIsNone(target_dir.recorded_checkout(folder))

    def test_all_target_dirs_lists_the_folders_of_the_root(self):
        first = target_dir.checkout_target_dir(self.base / "a", self.root)
        second = target_dir.checkout_target_dir(self.base / "b", self.root)
        first.mkdir(parents=True)
        second.mkdir(parents=True)
        (self.root / "note.txt").write_text("x")
        self.assertEqual(target_dir.all_target_dirs(self.root), sorted([first, second]))

    def test_a_missing_root_lists_nothing(self):
        self.assertEqual(target_dir.all_target_dirs(self.base / "absent"), [])


if __name__ == "__main__":
    unittest.main()
