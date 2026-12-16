"""Regression tests for `scripts/validate_work_records.py`.

Each test builds a small repo tree in a temp folder and runs the validator on
it. Run from the repo root via ``python -m unittest discover scripts/tests``
or via ``build.py``.
"""

from __future__ import annotations

import contextlib
import io
import sys
import tempfile
import unittest
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(REPO_ROOT / "scripts"))

import validate_work_records  # noqa: E402
from work_records_support import TempRootTestCase, write  # noqa: E402


OPEN_MAP = "# Map: x\n\nStatus: open\n\n" + "".join(
    f"## {heading}\n\nNone.\n\n"
    for heading in ("Destination", "Notes", "Decisions so far", "Not yet specified", "Out of scope")
)


def ticket(status: str = "open", type_: str = "task", blocked: str = "—") -> str:
    return f"# T\n\nType: {type_}\nStatus: {status}\nBlocked by: {blocked}\n"


class RecordLinkTests(TempRootTestCase):
    def setUp(self) -> None:
        super().setUp()
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket())

    def rules(self) -> list[tuple[str, str]]:
        return [(v.rule, v.detail) for v in validate_work_records.validate(self.root)]

    def test_a_link_that_resolves_passes(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/map.md", OPEN_MAP + "[first](issues/01-first.md#answer)\n")
        self.assertEqual(self.rules(), [])

    def test_a_broken_link_in_a_ticket_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/02-second.md", ticket() + "[gone](03-gone.md)\n")
        self.assertEqual(self.rules(), [("BROKEN_RECORD_LINK", "03-gone.md")])

    def test_a_broken_link_in_a_one_off_issue_fails(self) -> None:
        write(self.root, "work/issues/pending/04-loose.md", "[gone](../ready/09-moved.md)\n")
        self.assertEqual(self.rules(), [("BROKEN_RECORD_LINK", "../ready/09-moved.md")])

    def test_links_in_fenced_code_and_html_comments_are_not_links(self) -> None:
        write(
            self.root,
            "work/wayfinder-maps/alpha/map.md",
            OPEN_MAP + "<!-- [ticket](link) -->\n<!--\n[x](nowhere.md)\n-->\n```\n[y](nowhere.md)\n```\n",
        )
        self.assertEqual(self.rules(), [])

    def test_an_inner_language_fence_line_does_not_close_the_block(self) -> None:
        write(
            self.root,
            "work/wayfinder-maps/alpha/map.md",
            OPEN_MAP + "```\n```rust\n[y](nowhere.md)\n```\n",
        )
        self.assertEqual(self.rules(), [])

    def test_assets_and_closed_maps_are_not_checked(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/assets/notes.md", "[gone](nowhere.md)\n")
        write(self.root, "work/_closed/old/map.md", "[gone](nowhere.md)\n")
        write(self.root, "work/issues/assets/notes.md", "[gone](nowhere.md)\n")
        self.assertEqual(self.rules(), [])

    def test_urls_and_anchors_are_not_checked(self) -> None:
        write(self.root, "work/wiki/index.md", "[web](https://example.com) [here](#top)\n")
        self.assertEqual(self.rules(), [])


class RecordFieldTests(TempRootTestCase):
    def setUp(self) -> None:
        super().setUp()
        write(self.root, "work/wayfinder-maps/alpha/map.md", OPEN_MAP)
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket())

    def details(self) -> list[tuple[str, str]]:
        return [(v.rule, v.detail) for v in validate_work_records.validate(self.root)]

    def test_valid_records_pass(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/02-second.md", ticket("claimed", "grilling (HITL)", "01"))
        write(self.root, "work/wayfinder-maps/alpha/issues/03-third.md", ticket("resolved", "research", "01, 02 (done)"))
        write(self.root, "work/issues/pending/01-loose.md", "# Loose\n")
        write(self.root, "work/issues/closed/02-done.md", "# Done\n")
        self.assertEqual(self.details(), [])

    def test_a_map_status_other_than_open_or_closed_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/map.md", OPEN_MAP.replace("Status: open", "Status: parked"))
        [(rule, detail)] = self.details()
        self.assertEqual(rule, "WORK_RECORD_FIELD")
        self.assertIn("map `Status: parked` must be one of `open`, `closed`", detail)

    def test_a_ticket_status_closed_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket("closed"))
        [(rule, detail)] = self.details()
        self.assertEqual(rule, "WORK_RECORD_FIELD")
        self.assertIn("ticket `Status: closed` must be one of `open`, `claimed`, `resolved`", detail)

    def test_a_free_text_status_line_in_the_body_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket() + "\n## Answer\n\nStatus: all done\n")
        [(rule, detail)] = self.details()
        self.assertIn("`Status: all done`", detail)

    def test_a_ticket_without_a_status_line_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", "# T\n\nType: task\n")
        [(_, detail)] = self.details()
        self.assertIn("`Status: (missing)`", detail)

    def test_a_status_line_in_a_fence_or_comment_is_not_read(self) -> None:
        text = ticket() + "<!-- Status: maybe -->\n```\nStatus: maybe\n```\n"
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", text)
        self.assertEqual(self.details(), [])

    def test_a_one_off_issue_with_a_status_line_fails(self) -> None:
        write(self.root, "work/issues/ready/05-loose.md", "# Loose\n\nStatus: open\n")
        [(rule, detail)] = self.details()
        self.assertEqual(rule, "WORK_RECORD_FIELD")
        self.assertIn("a one-off issue has no `Status:` line", detail)

    def test_a_one_off_issue_number_used_twice_fails(self) -> None:
        write(self.root, "work/issues/pending/05-one.md", "# One\n")
        write(self.root, "work/issues/closed/05-two.md", "# Two\n")
        details = self.details()
        self.assertEqual(len(details), 2)
        self.assertIn("issue number 05 is not unique", details[0][1])

    def test_the_same_number_in_a_ticket_and_an_issue_is_fine(self) -> None:
        write(self.root, "work/issues/pending/01-one.md", "# One\n")
        self.assertEqual(self.details(), [])

    def test_a_bad_file_name_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/02-Second.md", ticket())
        write(self.root, "work/issues/pending/notes.md", "# Notes\n")
        details = self.details()
        self.assertEqual(len(details), 2)
        self.assertTrue(all("must match NN-<slug>.md" in detail for _, detail in details))

    def test_an_open_map_without_a_heading_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/map.md", OPEN_MAP.replace("## Decisions so far", "## Decided"))
        [(_, detail)] = self.details()
        self.assertEqual(detail, "open map has no `Decisions so far` heading; add it")

    def test_a_closed_map_in_the_live_folder_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/map.md", "# Map\n\nStatus: closed\n")
        [(rule, detail)] = self.details()
        self.assertEqual(rule, "WORK_RECORD_FIELD")
        self.assertEqual(detail, "a closed map moves to `work/_closed/`: run `python scripts/close_map.py alpha`")

    def test_an_open_map_in_closed_fails(self) -> None:
        write(self.root, "work/_closed/old/map.md", OPEN_MAP)
        [(rule, detail)] = self.details()
        self.assertEqual(rule, "WORK_RECORD_FIELD")
        self.assertEqual(detail, "a map in `work/_closed/` is closed: set `Status: closed`")

    def test_a_closed_map_in_closed_needs_no_headings_and_may_keep_open_tickets(self) -> None:
        write(self.root, "work/_closed/old/map.md", "# Map\n\nStatus: closed\n")
        write(self.root, "work/_closed/old/issues/01-left.md", ticket())
        self.assertEqual(self.details(), [])

    def test_an_old_layout_map_in_closed_without_a_status_line_passes(self) -> None:
        write(self.root, "work/_closed/old/map.md", "# Map\n\nAll done.\n")
        self.assertEqual(self.details(), [])

    def test_a_ticket_type_must_start_with_a_known_type(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket(type_="chore"))
        [(_, detail)] = self.details()
        self.assertIn("ticket `Type: chore` must start with research, prototype, grilling, task or build", detail)

    def test_a_ticket_type_must_be_a_whole_word(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket(type_="researcher"))
        [(_, detail)] = self.details()
        self.assertIn("ticket `Type: researcher` must start with research, prototype, grilling, task or build", detail)

    def test_a_build_ticket_type_passes(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket(type_="build"))
        self.assertEqual(self.details(), [])

    def test_a_ticket_type_may_carry_a_parenthesised_note(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/01-first.md", ticket(type_="task (AFK, decide and do)"))
        self.assertEqual(self.details(), [])

    def test_the_field_checks_read_the_records_they_are_given(self) -> None:
        bad = write(self.root, "work/wayfinder-maps/alpha/issues/02-second.md", ticket("closed"))
        given = [self.root / "work/wayfinder-maps/alpha/issues/01-first.md"]
        self.assertEqual(validate_work_records.validate(self.root, given), [])
        self.assertEqual(len(validate_work_records.validate(self.root, [*given, bad])), 1)

    def test_a_blocker_that_is_no_ticket_of_the_map_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/02-second.md", ticket(blocked="01, 07"))
        [(_, detail)] = self.details()
        self.assertEqual(detail, "`Blocked by` names `07`, which is no ticket of this map")

    def test_a_blocker_of_another_map_fails(self) -> None:
        write(self.root, "work/wayfinder-maps/beta/map.md", OPEN_MAP)
        write(self.root, "work/wayfinder-maps/beta/issues/01-other.md", ticket())
        write(self.root, "work/wayfinder-maps/beta/issues/02-second.md", ticket(blocked="03"))
        write(self.root, "work/wayfinder-maps/alpha/issues/03-third.md", ticket())
        [(_, detail)] = self.details()
        self.assertIn("names `03`", detail)

    def test_numbers_after_the_leading_list_are_prose(self) -> None:
        write(self.root, "work/wayfinder-maps/alpha/issues/02-second.md", ticket(blocked="01 (the delete test of item 9)"))
        write(self.root, "work/wayfinder-maps/alpha/issues/03-third.md", ticket(blocked="(none — inputs 07 are resolved)"))
        self.assertEqual(self.details(), [])

    def test_closed_maps_and_assets_are_not_checked(self) -> None:
        write(self.root, "work/_closed/old/map.md", "Status: parked\n")
        write(self.root, "work/wayfinder-maps/alpha/assets/notes.md", "Status: parked\n")
        write(self.root, "work/issues/assets/Notes.md", "Status: parked\n")
        self.assertEqual(self.details(), [])


class CitedWorkPathTests(TempRootTestCase):
    def setUp(self) -> None:
        super().setUp()
        write(self.root, "work/issues/pending/01-one.md")

    def rules(self) -> list[tuple[str, str]]:
        return [(v.rule, v.detail) for v in validate_work_records.validate(self.root)]

    def test_a_broken_link_in_a_doc_fails(self) -> None:
        write(self.root, "docs/agents/tracker.md", "[table](../../work/wayfinder-maps/gone/assets/t.md) [ok](tracker.md)\n")
        self.assertEqual(self.rules(), [("BROKEN_DOC_LINK", "../../work/wayfinder-maps/gone/assets/t.md")])

    def test_a_broken_link_in_a_root_doc_or_a_skill_fails(self) -> None:
        write(self.root, "AGENTS.md", "[gone](work/gone.md)\n")
        write(self.root, ".agents/skills/x/SKILL.md", "[gone](gone.md)\n")
        write(self.root, ".agents/skills/x/notes.txt", "[not markdown](gone.md)\n")
        self.assertEqual(self.rules(), [("BROKEN_DOC_LINK", "gone.md"), ("BROKEN_DOC_LINK", "work/gone.md")])

    def test_a_stale_backticked_path_in_a_doc_fails(self) -> None:
        write(self.root, "docs/agents/tracker.md", "See `work/issues/ready/01-one.md`.\n")
        self.assertEqual(self.rules(), [("STALE_WORK_PATH", "work/issues/ready/01-one.md")])

    def test_a_stale_old_docs_path_fails(self) -> None:
        write(self.root, "docs/a.md", "See `old-docs/archived-plans/gone-plan.md`.\n")
        self.assertEqual(self.rules(), [("STALE_WORK_PATH", "old-docs/archived-plans/gone-plan.md")])

    def test_an_existing_old_docs_path_passes(self) -> None:
        write(self.root, "old-docs/archived-plans/kept-plan.md")
        write(self.root, "docs/a.md", "See `old-docs/archived-plans/kept-plan.md`.\n")
        self.assertEqual(self.rules(), [])

    def test_a_root_markdown_file_is_scanned(self) -> None:
        write(self.root, "ENVIRONMENT.md", "See `old-docs/gone.md` and `work/gone/x.md`.\n")
        self.assertEqual(
            self.rules(),
            [("STALE_WORK_PATH", "old-docs/gone.md"), ("STALE_WORK_PATH", "work/gone/x.md")],
        )

    def test_a_stale_path_in_a_skill_file_fails(self) -> None:
        write(self.root, ".agents/skills/x/mise.toml", "# see `work/wayfinder-maps/gone/`\n")
        self.assertEqual(self.rules(), [("STALE_WORK_PATH", "work/wayfinder-maps/gone/")])

    def test_placeholder_and_glob_paths_are_cut_to_their_prefix(self) -> None:
        write(
            self.root,
            "AGENTS.md",
            "`work/issues/<status>/NN-<slug>.md` `work/issues/*/NN-*` `work/issues/pending/` `work/`\n",
        )
        self.assertEqual(self.rules(), [])

    def test_a_placeholder_under_a_missing_folder_fails(self) -> None:
        write(self.root, "AGENTS.md", "`work/wikis/<page>.md`\n")
        self.assertEqual(self.rules(), [("STALE_WORK_PATH", "work/wikis/<page>.md")])

    def test_unbackticked_and_fenced_paths_are_not_checked(self) -> None:
        write(self.root, "docs/a.md", "work/gone/x.md\n```\n`work/gone/y.md`\n```\n")
        self.assertEqual(self.rules(), [])

    def test_a_fence_inside_an_html_comment_does_not_hide_later_lines(self) -> None:
        write(self.root, "docs/a.md", "<!--\n```\n-->\n`work/gone/z.md`\n")
        self.assertEqual(self.rules(), [("STALE_WORK_PATH", "work/gone/z.md")])


class MainTests(unittest.TestCase):
    def test_exit_code_follows_the_violations(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            write(root, "work/wiki/index.md", "[ok](index.md)\n")
            with contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(validate_work_records.main(["--root", str(root)]), 0)
            self.assertIn("Work records OK", output.getvalue())
            write(root, "work/wiki/page.md", "[gone](nowhere.md)\n")
            with contextlib.redirect_stdout(io.StringIO()) as output:
                self.assertEqual(validate_work_records.main(["--root", str(root)]), 1)
            self.assertIn("BROKEN_RECORD_LINK: nowhere.md", output.getvalue())


if __name__ == "__main__":
    unittest.main()
