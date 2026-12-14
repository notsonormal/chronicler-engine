"""Unit tests for scripts/check_env.py."""

from __future__ import annotations

import sys
import tempfile
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))

import check_env  # noqa: E402


def _parse(text: str) -> check_env.Parsed:
    return check_env.parse(text, environ={})


class ParseTests(unittest.TestCase):
    def test_reads_keys_in_order_with_value_lengths(self):
        text = "# comment\n\nOPENROUTER_API_KEY=abc\nexport OTHER = 'quoted value'\nEMPTY=\n"
        self.assertEqual(
            _parse(text).lengths, [("OPENROUTER_API_KEY", 3), ("OTHER", 12), ("EMPTY", 0)]
        )

    def test_first_assignment_wins_and_inline_comment_is_dropped(self):
        self.assertEqual(_parse("KEY=first # note\nKEY=second\n").lengths, [("KEY", 5)])

    def test_lengths_follow_the_crate_for_escapes_and_substitution(self):
        text = 'A="a\\"b"\nB=x${A}y\nC=\'$A\'\n'
        self.assertEqual(_parse(text).lengths, [("A", 3), ("B", 5), ("C", 2)])

    def test_substitution_reads_the_environment_first(self):
        parsed = check_env.parse("A=$HOME", environ={"HOME": "/root"})
        self.assertEqual(parsed.lengths, [("A", 5)])

    def test_a_bad_line_stops_the_load(self):
        for bad in ("NOT AN ASSIGNMENT", "KEY=a b", "KEY='open", "my-key=1", 'KEY="\\q"'):
            with self.subTest(bad=bad):
                parsed = _parse(f"FIRST=1\n{bad}\nLATER=2\n")
                self.assertEqual(parsed.lengths, [("FIRST", 1)])
                self.assertEqual(parsed.bad_line, 2)


class ReportTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.main = Path(tmp.name) / "main"
        self.worktree = Path(tmp.name) / "worktree"
        self.main.mkdir()
        self.worktree.mkdir()

    def test_lists_keys_and_never_the_values(self):
        (self.main / ".env").write_text("SECRET=hunter2\nONE=x\n", encoding="utf-8")
        code, lines = check_env.report(self.main, self.main)
        self.assertEqual(code, 0)
        self.assertEqual(lines[1:], ["  SECRET, 7 characters", "  ONE, 1 character"])
        self.assertNotIn("hunter2", "\n".join(lines))

    def test_bad_line_is_named_by_number_only(self):
        (self.main / ".env").write_text("KEY=hunter 2\n", encoding="utf-8")
        _, lines = check_env.report(self.main, self.main)
        self.assertIn("line 1 does not parse", lines[-1])
        self.assertNotIn("hunter", "\n".join(lines))

    def test_worktree_without_env_lists_the_main_checkout_file(self):
        (self.main / ".env").write_text("KEY=abc\n", encoding="utf-8")
        code, lines = check_env.report(self.worktree, self.main)
        self.assertEqual(code, 0)
        self.assertIn("build.py run", lines[1])
        self.assertEqual(lines[-1], "  KEY, 3 characters")

    def test_no_env_anywhere_exits_1(self):
        (self.worktree / ".env").symlink_to(self.main / "gone")
        code, lines = check_env.report(self.worktree, self.main)
        self.assertEqual((code, lines), (1, [f"No .env in {self.worktree}."]))


if __name__ == "__main__":
    unittest.main()
