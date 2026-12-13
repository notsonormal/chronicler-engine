"""Regression tests for `scripts/close_map.py`.

Each test builds a small repo tree in a temp folder. Run from the repo root
via ``python -m unittest discover scripts/tests`` or via ``build.py``.
"""

from __future__ import annotations

import contextlib
import io
import sys
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import close_map  # noqa: E402
import validate_work_records  # noqa: E402
from test_validate_work_records import OPEN_MAP  # noqa: E402
from work_records_support import TempRootTestCase, write  # noqa: E402

LIVE = "work/wayfinder-maps"
CLOSED = "work/_closed"


class CloseMapTests(TempRootTestCase):
    def setUp(self) -> None:
        super().setUp()
        write(
            self.root,
            f"{LIVE}/alpha/map.md",
            OPEN_MAP
            + "[beta](../beta/map.md) [old](../../_closed/old/map.md) [issue](../../issues/pending/01-one.md)"
            + " [own](issues/01-first.md) and `work/wayfinder-maps/alpha/` stays\n",
        )
        write(self.root, f"{LIVE}/alpha/issues/01-first.md", "[beta](../../beta/map.md)\n")
        write(self.root, f"{LIVE}/beta/map.md", OPEN_MAP + "[alpha](../alpha/map.md) and `work/wayfinder-maps/alpha/map.md`\n")
        write(self.root, f"{LIVE}/beta/assets/notes.md", "Read work/wayfinder-maps/alpha/issues/01-first.md.\n")
        write(self.root, f"{CLOSED}/old/map.md", "[alpha](../../wayfinder-maps/alpha/map.md) `work/wayfinder-maps/alpha/`\n")
        write(self.root, "work/issues/pending/01-one.md", "[alpha](../../wayfinder-maps/alpha/issues/01-first.md)\n")
        write(self.root, "docs/agents/tracker.md", "[alpha](../../work/wayfinder-maps/alpha/map.md) `work/wayfinder-maps/alpha-two/`\n")
        write(self.root, ".agents/skills/x/mise.toml", "# see work/wayfinder-maps/alpha/\n")
        write(self.root, f"{LIVE}/alpha-two/map.md", OPEN_MAP)

    def read(self, rel: str) -> str:
        return (self.root / rel).read_text(encoding="utf-8")

    def test_the_map_closes_and_moves(self) -> None:
        self.assertEqual(close_map.close_maps(self.root, ["alpha"]), [self.root / CLOSED / "alpha"])
        self.assertFalse((self.root / LIVE / "alpha").exists())
        self.assertIn("\nStatus: closed\n", self.read(f"{CLOSED}/alpha/map.md"))
        self.assertTrue((self.root / CLOSED / "alpha/issues/01-first.md").exists())

    def test_live_links_and_paths_follow_the_map(self) -> None:
        close_map.close_maps(self.root, ["alpha"])
        self.assertEqual(
            self.read(f"{LIVE}/beta/map.md"),
            OPEN_MAP + "[alpha](../../_closed/alpha/map.md) and `work/_closed/alpha/map.md`\n",
        )
        self.assertEqual(self.read(f"{LIVE}/beta/assets/notes.md"), "Read work/_closed/alpha/issues/01-first.md.\n")
        self.assertEqual(self.read("work/issues/pending/01-one.md"), "[alpha](../../_closed/alpha/issues/01-first.md)\n")
        self.assertEqual(
            self.read("docs/agents/tracker.md"),
            "[alpha](../../work/_closed/alpha/map.md) `work/wayfinder-maps/alpha-two/`\n",
        )
        self.assertEqual(self.read(".agents/skills/x/mise.toml"), "# see work/_closed/alpha/\n")
        self.assertEqual(validate_work_records.validate(self.root), [])

    def test_the_moved_map_links_out_from_its_new_folder_and_keeps_its_other_text(self) -> None:
        """A link that still resolves from the new folder, such as the one to `old`, stays byte for byte."""
        write(self.root, f"{CLOSED}/old/map.md", "Status: closed\n")
        close_map.close_maps(self.root, ["alpha"])
        self.assertTrue(
            self.read(f"{CLOSED}/alpha/map.md").endswith(
                "[beta](../../wayfinder-maps/beta/map.md) [old](../../_closed/old/map.md) [issue](../../issues/pending/01-one.md)"
                " [own](issues/01-first.md) and `work/wayfinder-maps/alpha/` stays\n"
            )
        )
        self.assertEqual(self.read(f"{CLOSED}/alpha/issues/01-first.md"), "[beta](../../../wayfinder-maps/beta/map.md)\n")

    def test_maps_that_close_together_link_to_each_other_in_closed(self) -> None:
        close_map.close_maps(self.root, ["alpha", "beta"])
        self.assertIn("[beta](../beta/map.md)", self.read(f"{CLOSED}/alpha/map.md"))
        self.assertEqual(self.read(f"{CLOSED}/alpha/issues/01-first.md"), "[beta](../../beta/map.md)\n")
        self.assertIn("[alpha](../alpha/map.md)", self.read(f"{CLOSED}/beta/map.md"))

    def test_other_closed_maps_keep_their_text(self) -> None:
        history = self.read(f"{CLOSED}/old/map.md")
        close_map.close_maps(self.root, ["alpha"])
        self.assertEqual(self.read(f"{CLOSED}/old/map.md"), history)

    def test_a_map_that_is_not_live_fails_and_nothing_changes(self) -> None:
        before = self.read(f"{LIVE}/alpha/map.md")
        with self.assertRaises(close_map.MapNotClosable):
            close_map.close_maps(self.root, ["alpha", "gone"])
        self.assertEqual(self.read(f"{LIVE}/alpha/map.md"), before)

    def test_a_map_whose_closed_folder_exists_fails(self) -> None:
        write(self.root, f"{CLOSED}/alpha/map.md", "Status: closed\n")
        with self.assertRaises(close_map.MapNotClosable):
            close_map.close_maps(self.root, ["alpha"])
        self.assertTrue((self.root / LIVE / "alpha/map.md").exists())

    def test_a_map_without_a_status_line_fails_and_nothing_changes(self) -> None:
        write(self.root, f"{LIVE}/beta/map.md", "# Map\n")
        before = self.read(f"{LIVE}/alpha/map.md")
        with self.assertRaises(close_map.MapNotClosable):
            close_map.close_maps(self.root, ["alpha", "beta"])
        self.assertEqual(self.read(f"{LIVE}/alpha/map.md"), before)

    def test_main_reports_a_map_that_is_not_live(self) -> None:
        with contextlib.redirect_stderr(io.StringIO()) as err:
            self.assertEqual(close_map.main(["gone", "--root", str(self.root)]), 1)
        self.assertIn("map gone:", err.getvalue())


class ClosedStatusTests(unittest.TestCase):
    def test_the_first_status_line_outside_fences_and_comments_becomes_closed(self) -> None:
        text = "# Map\n<!-- Status: x -->\n```\nStatus: y\n```\nStatus: open (owner)\n\nStatus: open\n"
        self.assertEqual(
            close_map.with_closed_status(text),
            "# Map\n<!-- Status: x -->\n```\nStatus: y\n```\nStatus: closed\n\nStatus: open\n",
        )


if __name__ == "__main__":
    unittest.main()
