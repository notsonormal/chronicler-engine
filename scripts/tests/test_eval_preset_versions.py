"""Unit tests for the preset kind of version in scripts/eval/versions.py: a version that names
a prompt preset and replaces everything before the data block of a stored request.

The fixture cases are written by hand in the shape of a stored Quantifier request: the old
rules, whose text names ``<available_character_ids>`` inline, and then the data block with
the Characters and the Rooms, an added Room in two of the cases. The expected prompt is
written out by hand too, so the test does not use the renderer to judge the renderer. The
negative control is the cut of prompt-evals ticket 15's first measurement: the head ended at
the first mention of ``<available_character_ids>``, inside the rules, and so a stale copy of
the old rules followed the new preset. The version must refuse a prompt built that way.
"""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
import unittest.mock
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import case_sets  # noqa: E402
import replay  # noqa: E402
import versions  # noqa: E402

OLD_HEAD = (
    "<role>\n    You are an old quantifier.\n</role>\n\n"
    "<instructions>\n    Rules:\n    - Use the exact Character IDs provided in the <available_character_ids> list.\n"
    "    - OLD RULE ONLY.\n</instructions>\n\n"
    '<output_format>\n    Respond with {"destination": "room_id"}\n</output_format>\n\n'
)
NEW_PRESET = {
    "role": "You are the new quantifier.",
    "instructions": "Rules:\n- Use the exact Character IDs provided in the <available_character_ids> list.\n\n- Name a place in plain words.",
    "output_format": 'Respond with {"destination": "room_id or place name"}',
}
NEW_HEAD = (
    "<role>\n    You are the new quantifier.\n</role>\n\n"
    "<instructions>\n    Rules:\n    - Use the exact Character IDs provided in the <available_character_ids> list.\n\n"
    "    - Name a place in plain words.\n</instructions>\n\n"
    '<output_format>\n    Respond with {"destination": "room_id or place name"}\n</output_format>\n\n'
)
OLD_TAIL = "\n\nBase your decision ONLY on <LatestMessage>.\n"
NEW_TAIL = "\n\nBase your decision on <LatestMessage>.\n"
CHARACTERS = '<available_character_ids>\n  <Character id="carla" name="Carla"/>\n</available_character_ids>\n\n'
ROOMS = [
    '<Room id="kitchen" name="Mansion Kitchen"/>',
    '<Room id="kitchen" name="Mansion Kitchen"/>\n  <Room id="the_quay" name="The Quay"/>',
    '<Room id="kitchen" name="Mansion Kitchen"/>\n  <Room id="the_quay" name="The Quay"/>\n  <Room id="loft" name="Chandler&apos;s Loft"/>',
    '<Room id="guest_wing" name="Guest Wing"/>',
]
SOURCE = case_sets.CaseSetSource(
    description="fixture", source="/x", source_commit="abc1234", source_commit_basis="test", made_by=None
)
SHIPPED = "data/prompt_presets/quantifier/default.json"
QUANTIFIER_SETS = ("quantifier-issue73", "quantifier-jev-second", "quantifier-added-room-returns")


def data_block(rooms):
    return CHARACTERS + f"<available_rooms>\n  {rooms}\n</available_rooms>"


def fixture_case(number, rooms):
    user = f"<CurrentRoom>\n  <Name>Mansion Kitchen</Name>\n</CurrentRoom>\n<LatestMessage>He waits {number}.</LatestMessage>{OLD_TAIL}"
    return {
        "case_id": f"c{number:02d}",
        "kind": "quantifier",
        "role": "quantifier",
        "story": "fixture",
        "max_tokens": 2048,
        "messages": [
            {"role": "system", "content": OLD_HEAD + data_block(rooms)},
            {"role": "user", "content": user},
        ],
    }


def stale_split_system(kind, text, case_id):
    """The cut of ticket 15's first measurement: the head ends at the FIRST mention."""
    first_mention = text.index("<available_character_ids>")
    return text[:first_mention], text[first_mention:]


class PresetVersionTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.folder = Path(directory.name)
        self.preset_path = self.folder / "new.json"
        self.preset_path.write_text(json.dumps(NEW_PRESET), encoding="utf-8")
        self.cases = [fixture_case(number, rooms) for number, rooms in enumerate(ROOMS, 1)]

    def version(self, **extra):
        loaded = versions.versions_from({"versions": [{"name": "new", "preset": str(self.preset_path), **extra}]})
        return loaded[1]

    def test_every_built_prompt_is_the_rendered_preset_and_the_stored_data_block(self):
        version = self.version()

        for case, rooms in zip(self.cases, ROOMS):
            with self.subTest(case=case["case_id"]):
                built = versions.apply_version(version, case)

                self.assertEqual(built[0]["content"], NEW_HEAD + data_block(rooms))
                self.assertEqual(built[0]["content"].count("<output_format>"), 1)
                self.assertEqual(built[0]["content"].count("</instructions>"), 1)
                self.assertNotIn("OLD RULE ONLY", built[0]["content"])
                self.assertEqual(built[1], case["messages"][1])

    def test_the_stored_request_is_left_as_it_was(self):
        before = json.dumps(self.cases[0])

        versions.apply_version(self.version(), self.cases[0])

        self.assertEqual(json.dumps(self.cases[0]), before)

    def test_its_edits_apply_after_the_preset(self):
        version = self.version(edits=[{"find": OLD_TAIL, "replace": NEW_TAIL}])

        built = versions.apply_version(version, self.cases[0])

        self.assertTrue(built[0]["content"].startswith(NEW_HEAD))
        self.assertTrue(built[1]["content"].endswith("</LatestMessage>" + NEW_TAIL))

    def test_a_prompt_cut_at_the_first_mention_of_the_tag_is_refused_as_a_stale_copy_of_the_rules(self):
        with unittest.mock.patch.object(versions, "split_system", stale_split_system):
            with self.assertRaises(versions.EditRefused) as caught:
                versions.apply_version(self.version(), self.cases[0])

        message = str(caught.exception)
        self.assertIn("case c01", message)
        self.assertIn("its head is not the rendered preset", message)
        self.assertIn("</instructions> appears 2 times, not once", message)

    def test_a_cut_inside_the_rules_cannot_pass_through_a_run(self):
        case_set_cases = [fixture_case(1, ROOMS[0])]
        with unittest.mock.patch.object(versions, "split_system", stale_split_system):
            with self.assertRaises(versions.EditRefused):
                replay.build_jobs(
                    unittest.mock.Mock(cases=case_set_cases), [versions.BASE, self.version()], repeats=1
                )

    def test_a_preset_that_repeats_a_tag_of_its_own_is_refused(self):
        doubled = dict(NEW_PRESET, output_format="Respond.\n</instructions>")
        self.preset_path.write_text(json.dumps(doubled), encoding="utf-8")

        with self.assertRaisesRegex(versions.EditRefused, "</instructions> appears 2 times"):
            versions.apply_version(self.version(), self.cases[0])

    def test_a_system_message_without_a_data_block_is_refused(self):
        case = fixture_case(1, ROOMS[0])
        case["messages"][0]["content"] = "<role>x</role> the <available_character_ids> list, inline only"

        with self.assertRaisesRegex(versions.EditRefused, "case c01: its system message holds no data block"):
            versions.apply_version(self.version(), case)

    def test_a_kind_that_has_no_data_block_is_refused(self):
        case = dict(self.cases[0], kind="narration")

        with self.assertRaisesRegex(versions.EditRefused, "kind narration, which has no data block"):
            versions.apply_version(self.version(), case)

    def test_the_version_names_its_preset_and_the_checksum_of_its_content(self):
        entry = self.version().as_dict()

        self.assertEqual(entry["preset"], str(self.preset_path))
        self.assertEqual(entry["preset_sha256"], versions.load_preset(str(self.preset_path)).sha256)
        self.assertNotIn("edits", entry)
        self.assertEqual(versions.versions_from({"versions": [entry]})[1], self.version())

    def test_a_version_needs_a_preset_or_edits_and_a_preset_must_exist(self):
        with self.assertRaises(versions.EditRefused):
            versions.versions_from({"versions": [{"name": "empty"}]})
        with self.assertRaisesRegex(versions.EditRefused, "no such file"):
            versions.versions_from({"versions": [{"name": "gone", "preset": str(self.folder / "gone.json")}]})
        with self.assertRaises(versions.EditRefused):
            versions.versions_from({"versions": [{"name": "git", "preset": "git:HEAD:no/such/preset.json"}]})

    def test_a_preset_is_read_from_a_git_revision_and_from_a_path_of_the_repo(self):
        from_git = versions.load_preset(f"git:HEAD:{SHIPPED}")
        from_file = versions.load_preset(SHIPPED)

        self.assertEqual(from_git.content["role"], from_file.content["role"])
        self.assertIn("scene quantifier", from_file.content["role"])

    def test_the_shipped_preset_builds_for_every_case_of_every_stored_quantifier_set(self):
        shipped = versions.versions_from({"versions": [{"name": "shipped", "preset": SHIPPED}]})[1]
        rendered = shipped.preset.rendered()
        built_count = 0
        for name in QUANTIFIER_SETS:
            for case in case_sets.load_case_set(name).cases:
                with self.subTest(case_set=name, case=case["case_id"]):
                    system = versions.apply_version(shipped, case)[0]["content"]
                    data_start = case["messages"][0]["content"].rindex("\n\n<available_character_ids>\n") + 2

                    self.assertEqual(system, rendered + case["messages"][0]["content"][data_start:])
                    built_count += 1
        self.assertEqual(built_count, 80 + 84 + 12)


if __name__ == "__main__":
    unittest.main()
