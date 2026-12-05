"""Unit tests for scripts/evidence.py."""

from __future__ import annotations

import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import evidence  # noqa: E402
from live_use import LiveUse  # noqa: E402

DAY = 86400
NOW = time.time()
NO_LIVE_USE = LiveUse(cwds=[], open_files=set())


class EvidenceTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        base = Path(tmp.name).resolve()
        self.repo = base / "repo"
        self.root = base / "evidence"
        self.repo.mkdir()
        self.git("init", "-q", "-b", "main")
        self.git("config", "user.email", "test@example.com")
        self.git("config", "user.name", "Test")
        self.commit("start", days_ago=100, files={"README.md": "x"})

    def git(self, *args: str, env: dict[str, str] | None = None) -> str:
        return subprocess.run(
            ["git", "-C", str(self.repo), *args],
            check=True,
            capture_output=True,
            text=True,
            env={**os.environ, **(env or {})},
        ).stdout

    def commit(self, message: str, days_ago: float, files: dict[str, str]) -> None:
        for name, text in files.items():
            path = self.repo / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_text(text)
        self.git("add", "-A")
        stamp = f"@{int(NOW - days_ago * DAY)} +0000"
        self.git("commit", "-q", "-m", message, env={"GIT_AUTHOR_DATE": stamp, "GIT_COMMITTER_DATE": stamp})

    def map_text(self, status: str) -> str:
        return f"# Map\n\nLabels: wayfinder:map\nStatus: {status}\n"

    def evidence_of(self, owner: str) -> Path:
        folder = self.root / owner
        (folder / "data").mkdir(parents=True)
        (folder / "data" / "raw.txt").write_text("x")
        return folder

    def clean(self, live: LiveUse = NO_LIVE_USE) -> evidence.EvidenceCleanup:
        return evidence.clean_evidence(self.root, self.repo, 30, NOW, live)

    def test_removes_the_evidence_of_a_map_closed_longer_ago_than_the_limit(self):
        self.commit("open", days_ago=60, files={"work/wayfinder-maps/old/map.md": self.map_text("open")})
        self.commit("close", days_ago=40, files={"work/wayfinder-maps/old/map.md": self.map_text("closed")})
        folder = self.evidence_of("old")

        self.assertEqual(self.clean().removed, [folder])
        self.assertFalse(folder.exists())

    def test_keeps_the_evidence_of_a_map_closed_within_the_limit(self):
        self.commit("open", days_ago=60, files={"work/wayfinder-maps/recent/map.md": self.map_text("open")})
        self.commit("close", days_ago=10, files={"work/wayfinder-maps/recent/map.md": self.map_text("closed")})
        folder = self.evidence_of("recent")

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(folder.exists())

    def test_counts_from_the_last_close_when_a_map_closed_twice(self):
        path = "work/wayfinder-maps/again/map.md"
        self.commit("close", days_ago=60, files={path: self.map_text("closed")})
        self.commit("reopen", days_ago=50, files={path: self.map_text("open")})
        self.commit("close again", days_ago=5, files={path: self.map_text("closed")})
        folder = self.evidence_of("again")

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(folder.exists())

    def test_keeps_the_evidence_of_an_open_map(self):
        self.commit("open", days_ago=60, files={"work/wayfinder-maps/live/map.md": self.map_text("open")})
        folder = self.evidence_of("live")

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(folder.exists())

    def test_a_map_closed_only_in_the_working_tree_closed_now(self):
        self.commit("open", days_ago=60, files={"work/wayfinder-maps/edit/map.md": self.map_text("open")})
        (self.repo / "work/wayfinder-maps/edit/map.md").write_text(self.map_text("closed"))
        folder = self.evidence_of("edit")

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(folder.exists())

    def test_removes_the_evidence_of_an_issue_closed_longer_ago_than_the_limit(self):
        self.commit("file", days_ago=60, files={"work/issues/pending/07-bug-x.md": "# X\n"})
        (self.repo / "work/issues/closed").mkdir()
        self.git("mv", "work/issues/pending/07-bug-x.md", "work/issues/closed/07-bug-x.md")
        self.commit("close", days_ago=40, files={})
        folder = self.evidence_of("issues/07")

        self.assertEqual(self.clean().removed, [folder])

    def test_keeps_the_evidence_of_an_issue_that_is_not_closed(self):
        self.commit("file", days_ago=60, files={"work/issues/ready/12-task-y.md": "# Y\n"})
        folder = self.evidence_of("issues/12")

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(folder.exists())

    def test_keeps_a_folder_with_no_owner_and_lists_it_without_one(self):
        unowned = [self.evidence_of("wiki"), self.evidence_of("issues/99"), self.evidence_of("issues/notes")]

        self.assertEqual(self.clean().removed, [])
        self.assertTrue(all(folder.exists() for folder in unowned))
        owners = {folder.path: folder.owner for folder in evidence.evidence_folders(self.root, self.repo)}
        self.assertEqual(owners, dict.fromkeys(unowned))

    def test_keeps_an_expired_folder_that_a_live_process_uses(self):
        self.commit("close", days_ago=40, files={"work/wayfinder-maps/busy/map.md": self.map_text("closed")})
        folder = self.evidence_of("busy")

        cwd_inside = LiveUse(cwds=[folder / "data"], open_files=set())
        file_open = LiveUse(cwds=[], open_files={folder / "data" / "raw.txt"})

        self.assertEqual(self.clean(cwd_inside).removed, [])
        self.assertEqual(self.clean(file_open).removed, [])
        self.assertTrue(folder.exists())

    def test_only_the_main_checkout_counts_as_main(self):
        linked = self.repo.parent / "linked"
        self.git("worktree", "add", "-q", str(linked), "-b", "side")

        self.assertTrue(evidence.is_main_checkout(self.repo))
        self.assertFalse(evidence.is_main_checkout(linked))


if __name__ == "__main__":
    unittest.main()
