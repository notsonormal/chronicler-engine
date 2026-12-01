"""Unit tests for scripts/mutation_worktree.py: the run lock beside the ``mutants`` worktree."""

from __future__ import annotations

import os
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import mutation_worktree  # noqa: E402


class RunLockTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.worktree = Path(tmp.name) / "worktrees" / "mutants"

    def test_the_lock_sits_beside_the_worktree(self):
        self.assertEqual(mutation_worktree.run_lock_path(self.worktree), self.worktree.parent / "mutants.lock")

    def test_a_second_run_lock_is_refused_while_the_first_is_held(self):
        fd = mutation_worktree.take_run_lock(self.worktree)
        self.assertIsNotNone(fd)
        try:
            self.assertIsNone(mutation_worktree.take_run_lock(self.worktree))
            self.assertTrue(mutation_worktree.run_is_live(self.worktree))
        finally:
            os.close(fd)
        self.assertFalse(mutation_worktree.run_is_live(self.worktree))

    def test_the_lock_names_the_run_folder_only_while_it_is_held(self):
        fd = mutation_worktree.take_run_lock(self.worktree)
        mutation_worktree.name_lock_holder(fd, Path("/r/runs/second"))
        mutation_worktree.name_lock_holder(fd, Path("/r/runs/1"))
        self.assertEqual(mutation_worktree.live_run_dir(self.worktree), Path("/r/runs/1"))
        os.close(fd)
        self.assertIsNone(mutation_worktree.live_run_dir(self.worktree))


if __name__ == "__main__":
    unittest.main()
