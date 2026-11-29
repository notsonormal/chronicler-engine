"""Unit tests for scripts/tmp_cleanup.py."""

from __future__ import annotations

import os
import sys
import tempfile
import time
import unittest
from pathlib import Path
from unittest import mock

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import tmp_cleanup  # noqa: E402
from live_use import LiveUse  # noqa: E402

DAY = 86400
NOW = time.time()


def write(path: Path, age_days: float) -> Path:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("x")
    age(path, age_days)
    return path


def age(path: Path, age_days: float) -> None:
    stamp = NOW - age_days * DAY
    os.utime(path, (stamp, stamp))


class CleanTmpTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.tmp = Path(tmp.name).resolve()

    def clean_result(self, cwds=(), open_files=()) -> tmp_cleanup.TmpCleanup:
        live = LiveUse(cwds=[Path(p) for p in cwds], open_files={Path(p) for p in open_files})
        return tmp_cleanup.clean_tmp(self.tmp, max_age_days=30, now=NOW, live=live)

    def clean(self, cwds=(), open_files=()) -> list[Path]:
        return self.clean_result(cwds, open_files).removed

    def test_stale_file_goes_and_fresh_file_stays(self):
        stale = write(self.tmp / "old.txt", 31)
        fresh = write(self.tmp / "new.txt", 1)
        self.clean()
        self.assertFalse(stale.exists())
        self.assertTrue(fresh.exists())

    def test_folder_emptied_by_the_run_goes_with_its_empty_parents(self):
        write(self.tmp / "a" / "b" / "old.txt", 31)
        removed = self.clean()
        self.assertFalse((self.tmp / "a").exists())
        self.assertIn(self.tmp / "a", removed)

    def test_stale_empty_folder_goes(self):
        empty = self.tmp / "left-over"
        empty.mkdir()
        age(empty, 31)
        self.clean()
        self.assertFalse(empty.exists())

    def test_fresh_empty_folder_stays(self):
        # An agent may have just made it and be about to write into it.
        empty = self.tmp / "just-made"
        empty.mkdir()
        self.clean()
        self.assertTrue(empty.exists())

    def test_folder_with_a_fresh_file_stays(self):
        write(self.tmp / "mixed" / "old.txt", 31)
        fresh = write(self.tmp / "mixed" / "new.txt", 1)
        self.clean()
        self.assertTrue(fresh.exists())

    def test_the_tmp_folder_itself_stays(self):
        write(self.tmp / "old.txt", 31)
        age(self.tmp, 31)
        self.clean()
        self.assertTrue(self.tmp.is_dir())

    def test_a_git_worktree_is_never_touched(self):
        tree = self.tmp / "wt"
        write(tree / ".git", 31)
        source = write(tree / "src" / "main.rs", 31)
        self.clean()
        self.assertTrue(source.exists())
        self.assertTrue((tree / ".git").exists())

    def test_a_clone_with_a_git_folder_is_never_touched(self):
        clone = self.tmp / "clone"
        write(clone / ".git" / "HEAD", 31)
        source = write(clone / "README", 31)
        self.clean()
        self.assertTrue(source.exists())

    def test_a_folder_holding_a_live_process_cwd_is_never_touched(self):
        held = write(self.tmp / "run" / "out" / "old.txt", 31)
        self.clean(cwds=[self.tmp / "run" / "out"])
        self.assertTrue(held.exists())

    def test_a_folder_above_a_live_process_cwd_keeps_its_path(self):
        cwd = self.tmp / "run" / "inner"
        cwd.mkdir(parents=True)
        age(cwd, 31)
        self.clean(cwds=[cwd])
        self.assertTrue(cwd.is_dir())

    def test_a_file_a_live_process_holds_open_stays(self):
        held = write(self.tmp / "server.db", 31)
        self.clean(open_files=[held])
        self.assertTrue(held.exists())

    def test_a_stale_folder_keeps_the_file_a_live_process_holds_open(self):
        held = write(self.tmp / "run" / "server.log", 31)
        other = write(self.tmp / "run" / "old.txt", 31)
        age(held.parent, 31)
        self.clean(open_files=[held])
        self.assertTrue(held.exists())
        self.assertFalse(other.exists())
        self.assertTrue(held.parent.is_dir())

    def test_a_folder_that_cannot_be_listed_is_reported_and_the_run_goes_on(self):
        locked = self.tmp / "locked"
        write(locked / "old.txt", 31)
        stale = write(self.tmp / "old.txt", 31)
        real_iterdir = Path.iterdir

        def iterdir(path):
            if path == locked:
                raise PermissionError(13, "Permission denied")
            return real_iterdir(path)

        with mock.patch.object(Path, "iterdir", iterdir):
            result = self.clean_result()
        self.assertEqual([p for p, _ in result.failed], [locked])
        self.assertIn("Permission denied", result.failed[0][1])
        self.assertTrue((locked / "old.txt").exists())
        self.assertFalse(stale.exists())

    def test_a_sqlite_database_is_never_removed_whatever_its_age(self):
        names = ("games.db", "games.db-wal", "games.db-shm", "games.db-journal")
        kept = [write(self.tmp / "run" / name, 400) for name in names]
        gone = write(self.tmp / "run" / "notes.txt", 400)
        age(self.tmp / "run", 400)
        self.clean()
        self.assertTrue(all(path.exists() for path in kept))
        self.assertFalse(gone.exists())

    def test_missing_tmp_folder_is_no_error(self):
        live = LiveUse(cwds=[], open_files=set())
        result = tmp_cleanup.clean_tmp(self.tmp / "absent", max_age_days=30, now=NOW, live=live)
        self.assertEqual((result.removed, result.failed), ([], []))


if __name__ == "__main__":
    unittest.main()
