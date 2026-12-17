"""Tests for the drift-check skill's `prepare_window.py`, run against a throwaway fixture repository.

The lists of deleted tests and scenarios are what the test-police reviewers start from. A test that
moved must say where it went, and work built and removed inside the window must be marked so.

Run via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
SCRIPT = REPO_ROOT / ".agents" / "skills" / "drift-check" / "prepare_window.py"


def _git(repo: Path, *args: str) -> str:
    return subprocess.run(["git", *args], cwd=repo, capture_output=True, text=True, check=True).stdout


class PrepareWindowTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.repo = Path(self.tmp.name) / "fixture"
        self.repo.mkdir()
        _git(self.repo, "init", "-q")
        _git(self.repo, "config", "user.email", "test@example.com")
        _git(self.repo, "config", "user.name", "Test")

    def write(self, path: str, text: str) -> None:
        file = self.repo / path
        file.parent.mkdir(parents=True, exist_ok=True)
        file.write_text(text)

    def remove(self, path: str) -> None:
        (self.repo / path).unlink()

    def commit(self, message: str) -> str:
        _git(self.repo, "add", "-A")
        _git(self.repo, "commit", "-qm", message)
        return _git(self.repo, "rev-parse", "--short", "HEAD").strip()

    def prepare(self, base: str, head: str) -> Path:
        out = Path(self.tmp.name) / "inputs"
        subprocess.run(
            [sys.executable, str(SCRIPT), base, head, "--out", str(out)],
            cwd=self.repo,
            capture_output=True,
            text=True,
            check=True,
        )
        return out

    def test_every_input_file_is_written(self):
        self.write("src/lib.rs", "fn before() {}\n")
        base = self.commit("base")
        self.write("src/lib.rs", "fn after() {}\n")
        head = self.commit("change")

        written = sorted(path.name for path in self.prepare(base, head).iterdir())

        self.assertEqual(
            written,
            [
                "closed-issues.txt",
                "commits.txt",
                "deleted-scenarios.txt",
                "deleted-tests.txt",
                "deleted-tickets.txt",
                "facts.md",
                "p-application-and-rest.patch",
                "p-data.patch",
                "p-domain.patch",
                "p-http.patch",
                "p-storage.patch",
                "p-tooling.patch",
                "resolved-tickets.txt",
                "t-browser-guardrails.patch",
                "t-integration.patch",
                "t-unit.patch",
            ],
        )

    def test_a_deleted_test_is_listed_and_a_moved_test_says_where_it_went(self):
        self.write("tests/http/games.rs", "#[test]\nfn deleting_a_game_removes_its_rows() {}\n#[test]\nfn moved_test() {}\n")
        base = self.commit("base")
        self.write("tests/http/games.rs", "")
        self.write("tests/http/other.rs", "#[test]\nfn moved_test() {}\n")
        deleting = self.commit("delete one test, move the other")

        lines = (self.prepare(base, deleting) / "deleted-tests.txt").read_text().splitlines()

        self.assertEqual(
            lines,
            [
                f"{deleting} tests/http/games.rs deleting_a_game_removes_its_rows (in base)",
                f"{deleting} tests/http/games.rs moved_test (in base; name also at head in tests/http/other.rs)",
            ],
        )

    def test_a_scenario_added_and_removed_in_the_window_is_marked_so(self):
        self.write("docs/specs/settings.md", "#### Scenario 40.4: The Saved line shows\n")
        base = self.commit("base")
        self.write("docs/specs/settings.md", "#### Scenario 40.4: The Saved line shows\n#### Scenario 40.6: The Saved line clears\n")
        self.commit("add 40.6")
        self.write("docs/specs/settings.md", "#### Scenario 40.4: The Saved line shows\n")
        pruning = self.commit("prune 40.6")

        lines = (self.prepare(base, pruning) / "deleted-scenarios.txt").read_text().splitlines()

        self.assertEqual(lines, [f"{pruning} docs/specs/settings.md 40.6 (added and removed in the window)"])

    def test_each_production_file_lands_in_one_patch_and_test_code_in_none(self):
        production = ("src/domain/game.rs", "src/application/job.rs", "src/utils/cli.rs", "src/adapters/mod.rs", "assets/app.js")
        for path in production:
            self.write(path, "fn before() {}\n")
        self.write("src/domain/game_tests.rs", "fn before() {}\n")
        base = self.commit("base")
        for path in production:
            self.write(path, "fn after() {}\n")
        self.write("src/domain/game_tests.rs", "fn after() {}\n")
        head = self.commit("change")

        out = self.prepare(base, head)
        patched = {
            patch.name: [line.split(" b/")[1] for line in patch.read_text().splitlines() if line.startswith("diff --git")]
            for patch in out.glob("p-*.patch")
        }

        self.assertEqual(patched["p-domain.patch"], ["src/domain/game.rs"])
        self.assertEqual(patched["p-http.patch"], ["assets/app.js"])
        self.assertEqual(
            sorted(patched["p-application-and-rest.patch"]),
            ["src/adapters/mod.rs", "src/application/job.rs", "src/utils/cli.rs"],
        )
        self.assertIn("src/domain/game_tests.rs", (out / "t-unit.patch").read_text())

    def test_only_tickets_ended_in_the_window_are_listed_even_when_their_map_closes(self):
        self.write("work/wayfinder-maps/memory/issues/01-a.md", "Type: task\nStatus: resolved\n")
        self.write("work/wayfinder-maps/memory/issues/02-b.md", "Type: grilling\nStatus: open\n")
        self.write("work/wayfinder-maps/memory/issues/03-c.md", "Type: task\nStatus: open\n")
        base = self.commit("base")
        for name in ("01-a.md", "02-b.md", "03-c.md"):
            self.remove(f"work/wayfinder-maps/memory/issues/{name}")
        self.write("work/_closed/memory/issues/01-a.md", "Type: task\nStatus: resolved\n")
        self.write("work/_closed/memory/issues/02-b.md", "Type: grilling\nStatus: resolved\n")
        self.write("work/_closed/memory/issues/03-c.md", "Type: task\nStatus: wontfix\n")
        head = self.commit("end 02 and 03, and close the map")

        lines = (self.prepare(base, head) / "resolved-tickets.txt").read_text().splitlines()

        self.assertEqual(
            lines,
            ["grilling resolved work/_closed/memory/issues/02-b.md", "task wontfix work/_closed/memory/issues/03-c.md"],
        )

    def test_a_ticket_deleted_in_the_window_is_listed_with_its_title(self):
        self.write("work/wayfinder-maps/retro/issues/07-a.md", "# 07: Sub-agents wait in a long queue\nStatus: open\n")
        base = self.commit("base")
        self.remove("work/wayfinder-maps/retro/issues/07-a.md")
        deleting = self.commit("resolve 07 by deleting it")

        lines = (self.prepare(base, deleting) / "deleted-tickets.txt").read_text().splitlines()

        self.assertEqual(lines, [f"{deleting} work/wayfinder-maps/retro/issues/07-a.md # 07: Sub-agents wait in a long queue"])


if __name__ == "__main__":
    unittest.main()
