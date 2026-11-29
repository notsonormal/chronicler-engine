"""Unit tests for scripts/live_use.py."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from live_use import LiveUse, is_inside  # noqa: E402


class LiveUseTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()

    def fake_proc(self) -> Path:
        proc = self.root / "proc"
        (proc / "123" / "fd").mkdir(parents=True)
        (proc / "123" / "cwd").symlink_to("/work/dir")
        (proc / "123" / "fd" / "3").symlink_to("/work/dir/file.db")
        (proc / "self").mkdir()
        return proc

    def test_reads_cwds_and_open_files_from_proc(self):
        live = LiveUse.read(self.fake_proc())
        self.assertEqual(live.cwds, [Path("/work/dir")])
        self.assertEqual(live.open_files, {Path("/work/dir/file.db")})

    def test_no_proc_means_unknown(self):
        self.assertIsNone(LiveUse.read(self.root / "no-such-proc"))

    def test_a_cwd_inside_a_folder_is_found_and_a_sibling_with_the_same_prefix_is_not(self):
        live = LiveUse(cwds=[self.root / "x" / "y", self.root / "xy"], open_files=set())
        self.assertEqual(live.cwds_within(self.root / "x"), [self.root / "x" / "y"])
        self.assertTrue(live.holds_a_cwd_within(self.root / "x"))
        self.assertFalse(live.holds_a_cwd_within(self.root / "z"))

    def test_is_inside_includes_the_folder_itself(self):
        self.assertTrue(is_inside(self.root / "x", self.root / "x"))
        self.assertFalse(is_inside(self.root / "xy", self.root / "x"))


if __name__ == "__main__":
    unittest.main()
