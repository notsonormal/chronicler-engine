"""Unit tests for scripts/live_use.py."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

from live_use import LiveProcess, LiveUse, is_inside, live_processes  # noqa: E402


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

    def test_live_processes_reads_the_parent_cwd_and_executable(self):
        proc = self.fake_proc()
        (proc / "123" / "stat").write_text("123 (a (odd) name) S 45 123 123 0\n")
        (proc / "123" / "exe").symlink_to("/work/dir/target/debug/server (deleted)")
        (proc / "124").mkdir()
        (proc / "124" / "stat").write_text("124 (sh) S 1 124 124 0\n")
        found = sorted(live_processes(proc), key=lambda process: process.pid)
        self.assertEqual(
            found,
            [
                LiveProcess(123, 45, Path("/work/dir"), Path("/work/dir/target/debug/server")),
                LiveProcess(124, 1, None, None),
            ],
        )

    def test_a_process_lies_within_a_folder_by_its_cwd_or_its_executable(self):
        by_cwd = LiveProcess(1, 0, self.root / "wt" / "src", Path("/usr/bin/sh"))
        by_exe = LiveProcess(2, 0, Path("/"), self.root / "target" / "debug" / "server")
        neither = LiveProcess(3, 0, None, None)
        self.assertTrue(by_cwd.lies_within(self.root / "wt"))
        self.assertTrue(by_exe.lies_within(self.root / "target"))
        self.assertFalse(by_exe.lies_within(self.root / "wt"))
        self.assertFalse(neither.lies_within(self.root))

    def test_is_inside_includes_the_folder_itself(self):
        self.assertTrue(is_inside(self.root / "x", self.root / "x"))
        self.assertFalse(is_inside(self.root / "xy", self.root / "x"))


if __name__ == "__main__":
    unittest.main()
