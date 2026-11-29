"""Unit tests for the worktrees link that scripts/install_git_hooks.py makes."""

from __future__ import annotations

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import install_git_hooks  # noqa: E402


def git(cwd: Path, *args: str) -> str:
    return subprocess.run(
        ["git", *args], cwd=cwd, check=True, capture_output=True, text=True
    ).stdout


class GitRepoCase(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.main = self.root / "projects" / "engine"
        git(self.root, "init", "-q", "-b", "main", str(self.main))
        for key, value in (("user.name", "t"), ("user.email", "t@t"), ("commit.gpgsign", "false")):
            git(self.main, "config", key, value)
        (self.main / "f.txt").write_text("a\n")
        git(self.main, "add", "f.txt")
        git(self.main, "commit", "-q", "-m", "init")


class WorktreesHomeTests(GitRepoCase):
    def test_home_is_beside_the_main_checkout(self):
        self.assertEqual(
            install_git_hooks.worktrees_home(self.main),
            self.root / "projects" / "worktrees" / "engine",
        )

    def test_linked_worktree_shares_the_home_of_its_main_checkout(self):
        home = self.root / "projects" / "worktrees" / "engine"
        linked = home / "feature"
        git(self.main, "worktree", "add", "-q", "--detach", str(linked))
        self.assertEqual(install_git_hooks.worktrees_home(linked), home)


class LinkInMainCheckoutTests(GitRepoCase):
    def test_the_main_checkout_gets_the_link(self):
        message = install_git_hooks.link_worktrees_in_main_checkout(self.main)
        link = self.main / "worktrees"
        self.assertIn("Linked", message)
        self.assertEqual(link.resolve(), self.root / "projects" / "worktrees" / "engine")

    def test_a_linked_worktree_gets_no_link(self):
        linked = self.root / "projects" / "worktrees" / "engine" / "feature"
        git(self.main, "worktree", "add", "-q", "--detach", str(linked))
        self.assertIsNone(install_git_hooks.link_worktrees_in_main_checkout(linked))
        self.assertFalse((linked / "worktrees").exists() or (linked / "worktrees").is_symlink())


class EnsureWorktreesLinkTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.checkout = self.root / "checkout"
        self.checkout.mkdir()
        self.home = self.root / "worktrees" / "checkout"

    def test_missing_link_and_folder_are_both_made(self):
        message = install_git_hooks.ensure_worktrees_link(self.checkout, self.home)
        link = self.checkout / "worktrees"
        self.assertTrue(link.is_symlink())
        self.assertEqual(link.resolve(), self.home)
        self.assertTrue(self.home.is_dir())
        self.assertIn("Linked", message)

    def test_dangling_link_gets_its_folder_back(self):
        (self.checkout / "worktrees").symlink_to(self.home)
        install_git_hooks.ensure_worktrees_link(self.checkout, self.home)
        self.assertTrue(self.home.is_dir())

    def test_correct_link_is_left_as_it_is(self):
        self.home.mkdir(parents=True)
        (self.checkout / "worktrees").symlink_to(self.home)
        message = install_git_hooks.ensure_worktrees_link(self.checkout, self.home)
        self.assertIn("Up to date", message)

    def test_a_real_folder_in_the_way_is_never_replaced(self):
        blocker = self.checkout / "worktrees"
        blocker.mkdir()
        (blocker / "keep.txt").write_text("x")
        message = install_git_hooks.ensure_worktrees_link(self.checkout, self.home)
        self.assertFalse(blocker.is_symlink())
        self.assertTrue((blocker / "keep.txt").exists())
        self.assertIn("not a link", message)

    def test_a_link_to_another_place_is_never_replaced(self):
        other = self.root / "elsewhere"
        other.mkdir()
        (self.checkout / "worktrees").symlink_to(other)
        message = install_git_hooks.ensure_worktrees_link(self.checkout, self.home)
        self.assertEqual((self.checkout / "worktrees").resolve(), other)
        self.assertIn("points to", message)


class GitIgnoreTests(unittest.TestCase):
    def test_git_ignores_the_worktrees_link(self):
        # Git sees a symlink as a file, so a `worktrees/` pattern would not match it.
        repo_root = Path(__file__).resolve().parents[2]
        result = subprocess.run(
            ["git", "check-ignore", "--no-index", "-q", "worktrees"],
            cwd=repo_root,
            capture_output=True,
        )
        self.assertEqual(result.returncode, 0, "`/worktrees` must be in .gitignore")

    def test_git_ignores_the_database_folder(self):
        # The server's default database location: the Games and the API keys stay local.
        repo_root = Path(__file__).resolve().parents[2]
        result = subprocess.run(
            ["git", "check-ignore", "--no-index", "-q", "db/chronicler_3000.db"],
            cwd=repo_root,
            capture_output=True,
        )
        self.assertEqual(result.returncode, 0, "`/db/` must be in .gitignore")


if __name__ == "__main__":
    unittest.main()
