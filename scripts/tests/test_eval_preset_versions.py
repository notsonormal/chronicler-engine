"""Unit tests for the preset kind of version in scripts/eval/versions.py: a version that names
a prompt preset and replaces everything before the data block of a stored request.

The fixture cases are written by hand in the shape of a stored Quantifier request: the old
rules, whose text names ``<available_character_ids>`` inline, and then the data block with
the Characters and the Rooms, an added Room in two of the cases. The expected prompt is
written out by hand too, so the test does not use the renderer to judge the renderer. A head
cut at the first mention keeps a stale copy of the old rules after the new preset, and the
version must refuse a stored message that holds such a copy after its data block.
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
import quantifier  # noqa: E402
import versions  # noqa: E402

OLD_HEAD = (
    "<role>\n    You are an old quantifier.\n</role>\n\n"
    "<instructions>\n    Rules:\n    - Use the exact Character IDs provided in the <available_character_ids> list.\n"
    "    - OLD RULE ONLY.\n</instructions>\n\n"
    '<output_format>\n    Respond with {"destination": "room_id"}\n</output_format>\n\n'
)
NEW_PRESET = {
    "preset_type": "Quantifier",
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
PINNED_REVISION = "cb364e75"
SHIPPED = "data/prompt_presets/quantifier/default.json"
QUANTIFIER_SETS = (
    "quantifier-issue73",
    "quantifier-jev-second",
    "quantifier-added-room-returns",
    "quantifier-fresh-main",
)


def data_block(rooms):
    return CHARACTERS + f"<available_rooms>\n  {rooms}\n</available_rooms>\n"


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

    def test_a_stored_message_with_stale_rules_after_the_data_block_is_refused(self):
        case = fixture_case(1, ROOMS[0])
        case["messages"][0]["content"] += "\n" + OLD_HEAD

        with self.assertRaisesRegex(versions.VersionRefused, "case c01: its data block is not"):
            versions.apply_version(self.version(), case)

    def test_a_stored_data_block_that_is_not_the_engines_is_refused(self):
        for broken in (
            lambda text: text.replace("</available_rooms>\n", "</available_rooms>"),
            lambda text: text.replace("</available_character_ids>\n\n", "</available_character_ids>\n"),
            lambda text: text.replace("<available_rooms>", "<available_rooms> "),
        ):
            case = fixture_case(1, ROOMS[0])
            case["messages"][0]["content"] = broken(case["messages"][0]["content"])
            with self.subTest(case=case["messages"][0]["content"][-60:]), self.assertRaises(versions.VersionRefused):
                versions.apply_version(self.version(), case)

    def test_an_edit_that_changes_the_data_block_is_refused_after_the_edits(self):
        version = self.version(edits=[{"find": "Mansion Kitchen", "replace": "Kitchen"}])
        case = dict(self.cases[0], messages=[self.cases[0]["messages"][0], dict(self.cases[0]["messages"][1], content="x")])

        with self.assertRaisesRegex(versions.VersionRefused, "its data block changed"):
            versions.apply_version(version, case)

    def test_an_edit_that_adds_a_second_tag_of_a_section_is_refused_after_the_edits(self):
        version = self.version(edits=[{"find": "Name a place in plain words.", "replace": "<role>again</role>"}])

        with self.assertRaisesRegex(versions.VersionRefused, "<role> appears 2 times, not once"):
            versions.apply_version(version, self.cases[0])

    def test_a_preset_that_repeats_a_tag_of_its_own_is_refused(self):
        doubled = dict(NEW_PRESET, output_format="Respond.\n</instructions>")
        self.preset_path.write_text(json.dumps(doubled), encoding="utf-8")

        with self.assertRaisesRegex(versions.VersionRefused, "</instructions> appears 2 times"):
            versions.apply_version(self.version(), self.cases[0])

    def test_a_system_message_without_a_data_block_is_refused(self):
        case = fixture_case(1, ROOMS[0])
        case["messages"][0]["content"] = "<role>x</role> the <available_character_ids> list, inline only"

        with self.assertRaisesRegex(versions.VersionRefused, "case c01: its system message holds no data block"):
            versions.apply_version(self.version(), case)

    def test_a_kind_without_preset_substitution_support_is_refused(self):
        case = dict(self.cases[0], kind="impersonate")

        with self.assertRaisesRegex(
            versions.VersionRefused, "kind impersonate, which does not support preset substitution"
        ):
            versions.apply_version(self.version(), case)

    def test_the_version_names_its_preset_and_the_checksum_of_its_content(self):
        entry = self.version().as_dict()

        self.assertEqual(entry["preset"], str(self.preset_path))
        self.assertEqual(entry["preset_sha256"], versions.load_preset(str(self.preset_path)).sha256)
        self.assertNotIn("edits", entry)
        self.assertEqual(versions.versions_from({"versions": [entry]})[1], self.version())

    def test_a_version_needs_a_preset_or_edits_and_a_preset_must_exist(self):
        with self.assertRaises(versions.VersionRefused):
            versions.versions_from({"versions": [{"name": "empty"}]})
        with self.assertRaisesRegex(versions.VersionRefused, "no such file"):
            versions.versions_from({"versions": [{"name": "gone", "preset": str(self.folder / "gone.json")}]})
        with self.assertRaises(versions.VersionRefused):
            versions.versions_from({"versions": [{"name": "git", "preset": "git:HEAD:no/such/preset.json"}]})

    def test_a_preset_is_read_from_a_git_revision_and_from_a_path_of_the_repo(self):
        from_git = versions.load_preset(f"git:{PINNED_REVISION}:{SHIPPED}")
        from_file = versions.load_preset(SHIPPED)

        self.assertIn("scene quantifier", from_git.content["role"])
        self.assertIn("scene quantifier", from_file.content["role"])

    def test_the_shipped_preset_builds_for_every_case_of_every_stored_quantifier_set(self):
        shipped = versions.versions_from({"versions": [{"name": "shipped", "preset": SHIPPED}]})[1]
        built_count = 0
        for name in QUANTIFIER_SETS:
            cases = case_sets.load_case_set(name).cases
            for case in cases:
                with self.subTest(case_set=name, case=case["case_id"]):
                    stored = case["messages"][0]["content"]
                    system = versions.apply_version(shipped, case)[0]["content"]

                    self.assertEqual(
                        system,
                        shipped.preset.rendered(style=versions.OLD)
                        + "\n\n"
                        + stored[stored.rindex("\n\n<available_character_ids>\n") + 2 :],
                    )
                    built_count += 1
            self.assertGreater(len(cases), 0)
        self.assertEqual(built_count, sum(len(case_sets.load_case_set(name).cases) for name in QUANTIFIER_SETS))

    def test_the_rendered_shipped_preset_is_the_head_of_every_stored_system_message(self):
        rendered = versions.load_preset(SHIPPED).rendered() + "\n\n"
        old_to_new = [
            ("role", "Role"),
            ("instructions", "Instructions"),
            ("writing_style", "WritingStyle"),
            ("output_format", "OutputFormat"),
            ("global_rules", "GlobalRules"),
            ("available_character_ids", "AvailableCharacterIds"),
            ("available_rooms", "AvailableRooms"),
        ]
        cases = case_sets.load_case_set("quantifier-fresh-main").cases

        self.assertGreater(len(cases), 0)
        for case in cases:
            with self.subTest(case=case["case_id"]):
                stored = case["messages"][0]["content"]
                for old, new in old_to_new:
                    stored = stored.replace(f"<{old}>", f"<{new}>").replace(f"</{old}>", f"</{new}>")
                self.assertTrue(stored.startswith(rendered))


    NEW_REQUEST_HEAD = (
        "<Role>\n    You are an old quantifier.\n</Role>\n\n"
        "<Instructions>\n    Rules:\n    - Use the exact Character IDs provided in the <AvailableCharacterIds> list.\n"
        "    - OLD RULE ONLY.\n</Instructions>\n\n"
        '<OutputFormat>\n    Respond with {"destination": "room_id"}\n</OutputFormat>\n\n'
    )
    NEW_REQUEST_DATA = (
        '<AvailableCharacterIds>\n  <Character id="carla" name="Carla"/>\n</AvailableCharacterIds>\n\n'
        "<AvailableRooms>\n  <Room id=\"kitchen\" name=\"Mansion Kitchen\"/>\n</AvailableRooms>\n"
    )

    def test_a_new_name_request_gets_the_preset_rendered_with_new_names(self):
        case = {
            "case_id": "n01",
            "kind": "quantifier",
            "role": "quantifier",
            "story": "fixture",
            "max_tokens": 2048,
            "messages": [
                {"role": "system", "content": self.NEW_REQUEST_HEAD + self.NEW_REQUEST_DATA},
                {"role": "user", "content": "<CurrentRoom>\n  <Name>Mansion Kitchen</Name>\n</CurrentRoom>\n<LatestMessage>He waits.</LatestMessage>" + OLD_TAIL},
            ],
        }

        built = versions.apply_version(self.version(), case)

        self.assertEqual(built[0]["content"], NEW_HEAD.replace("role", "Role").replace("instructions", "Instructions").replace("output_format", "OutputFormat") + self.NEW_REQUEST_DATA)
        self.assertIn("<Role>", built[0]["content"])
        self.assertNotIn("<role>", built[0]["content"])

    def test_a_new_name_narration_request_gets_new_names_and_keeps_its_global_rules(self):
        system = (
            "<Role>\n    Old role.\n</Role>\n\n<Instructions>\n    Old rule.\n</Instructions>\n\n"
            "<GlobalRules>\n    - Bernard died.\n</GlobalRules>"
        )
        user = (
            f"{NARRATION_SCENE_BEFORE.replace('<LastMessage>', '<LatestMessage>').replace('</LastMessage>', '</LatestMessage>')}\n\n"
            "<WritingStyle>\n    Old style.\n</WritingStyle>\n\n<OutputFormat>\n    Old format.\n</OutputFormat>"
        )
        case = narration_fixture()
        case["messages"][0]["content"] = system
        case["messages"][2]["content"] = user
        self.preset_path.write_text(json.dumps(SYSTEM_PRESET), encoding="utf-8")

        built = versions.apply_version(self.version(), case)

        self.assertTrue(built[0]["content"].startswith("<Role>\n    You are the narrator.\n</Role>\n\n"))
        self.assertIn("<Instructions>\n    Keep state.\n    - Stay fair.\n</Instructions>", built[0]["content"])
        self.assertTrue(built[0]["content"].endswith("<GlobalRules>\n    - Bernard died.\n</GlobalRules>"))
        self.assertIn("<WritingStyle>\n    second-person limited perspective.\n    past tense prose.\n</WritingStyle>", built[2]["content"])
        self.assertIn("<OutputFormat>\n    Narrate now.", built[2]["content"])
        self.assertNotIn("<writing_style>", built[2]["content"])


class RendererTests(unittest.TestCase):
    def render(self, **sections):
        return versions.Preset("test", {"preset_type": "Quantifier", **sections}).rendered()

    def test_the_sections_come_in_the_order_of_the_engine(self):
        text = self.render(output_format="o", writing_style="w", instructions="i", role="r")

        self.assertEqual(
            text,
            "<Role>\n    r\n</Role>\n\n<Instructions>\n    i\n</Instructions>\n\n"
            "<WritingStyle>\n    w\n</WritingStyle>\n\n<OutputFormat>\n    o\n</OutputFormat>",
        )

    def test_a_section_that_is_present_but_empty_is_rendered_and_an_absent_one_is_not(self):
        self.assertEqual(self.render(role="", instructions="i"), "<Role>\n\n</Role>\n\n<Instructions>\n    i\n</Instructions>")

    def test_lines_split_as_rust_lines_split(self):
        for text, lines in (
            ("a\n", ["a"]),
            ("a\r\nb\r\n", ["a", "b"]),
            ("a\n\nb", ["a", "", "b"]),
            ("a\n\n", ["a", ""]),
            ("a\r", ["a\r"]),
            ("", []),
            ("\n", [""]),
        ):
            with self.subTest(text=text):
                self.assertEqual(versions.rust_lines(text), lines)

    def test_a_trailing_newline_adds_no_blank_line(self):
        self.assertEqual(self.render(role="r\n"), self.render(role="r"))
        self.assertEqual(self.render(role="r\r\n"), self.render(role="r"))


class PresetRefusalTests(unittest.TestCase):
    def load(self, content):
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "preset.json"
            path.write_text(json.dumps(content), encoding="utf-8")
            return versions.load_preset(str(path))

    def test_a_preset_with_a_template_variable_is_refused(self):
        with self.assertRaisesRegex(versions.VersionRefused, "template variable"):
            self.load(dict(NEW_PRESET, role="You are {{char}}."))

    def test_a_preset_with_no_section_or_a_section_that_is_not_text_is_refused(self):
        with self.assertRaisesRegex(versions.VersionRefused, "holds none of"):
            self.load({"preset_type": "Quantifier"})
        with self.assertRaisesRegex(versions.VersionRefused, "role is not text"):
            self.load(dict(NEW_PRESET, role=3))

    def test_a_preset_of_another_type_is_refused_for_a_quantifier_case(self):
        preset = self.load(dict(NEW_PRESET, preset_type="System"))
        version = versions.Version("x", preset=preset)

        with self.assertRaisesRegex(versions.VersionRefused, "preset_type 'System'.*takes Quantifier"):
            versions.apply_version(version, fixture_case(1, ROOMS[0]))

    def test_only_the_tags_of_the_sections_the_preset_has_are_counted(self):
        preset = self.load({"preset_type": "Quantifier", "instructions": "Do it.", "output_format": "{}"})
        built = versions.apply_version(versions.Version("x", preset=preset), fixture_case(1, ROOMS[0]))

        self.assertNotIn("<role>", built[0]["content"])

    def test_a_run_builds_a_job_for_each_version_of_each_case(self):
        case_set = unittest.mock.Mock(cases=[fixture_case(1, ROOMS[0])])
        with tempfile.TemporaryDirectory() as directory:
            path = Path(directory) / "new.json"
            path.write_text(json.dumps(NEW_PRESET), encoding="utf-8")
            loaded = versions.versions_from({"versions": [{"name": "new", "preset": str(path)}]})

            jobs = replay.build_jobs(case_set, loaded, repeats=1)

        self.assertEqual(len(jobs), 2)


OLD_QUESTION = (
    'Also add "objective_done" to your JSON answer. Set it to true only if what <done_when> says has happened '
    'by the end of <LatestMessage>, and to false otherwise.\n'
)
NEW_QUESTION = (
    'Also add "objectives_done" to your JSON answer. It is a list with one item for each Objective of <Objectives> '
    'whose <DoneWhen> has happened by the end of <LatestMessage>. Something that is planned, promised or still under '
    'way has not happened. Each item gives the id of the Objective and the sentence of <LatestMessage> or '
    '<RecentHistory> that shows it happened, copied word for word: {"id": "1", "quote": "..."}. '
    'When no Objective has happened, the list is empty.\n'
)
SILENT_PRESET = {"preset_type": "Quantifier", "instructions": "Rules.", "output_format": "Respond with JSON."}


def objective_tail(sentence="The dragon is gone."):
    return (
        f"\n<objective>\n  <done_when>{sentence}</done_when>\n</objective>\n\n" + OLD_QUESTION
    )


def objective_case(rooms=ROOMS[0], sentence="The dragon is gone."):
    case = fixture_case(1, rooms)
    case["messages"][0]["content"] += objective_tail(sentence)
    return case


def objective_version(directory, edits):
    preset_path = Path(directory) / "silent.json"
    preset_path.write_text(json.dumps(SILENT_PRESET), encoding="utf-8")
    loaded = versions.versions_from({"versions": [{"name": "new", "preset": str(preset_path), "edits": edits}]})
    return loaded[1]


RENAME_EDITS = [
    {"find": "<available_character_ids>", "replace": "<AvailableCharacterIds>"},
    {"find": "</available_character_ids>", "replace": "</AvailableCharacterIds>"},
    {"find": "<available_rooms>", "replace": "<AvailableRooms>"},
    {"find": "</available_rooms>", "replace": "</AvailableRooms>"},
    {"find": "<objective>", "replace": "<Objective>"},
    {"find": "</objective>", "replace": "</Objective>"},
    {"find": "<Objective>\n  <done_when>", "replace": "<Objective>\n  <DoneWhen>"},
    {"find": "</done_when>", "replace": "</DoneWhen>"},
    {"find": "<done_when> says", "replace": "<DoneWhen> says"},
]
NEW_EDITS = RENAME_EDITS + [
    {
        "find": "<Objective>\n  <DoneWhen>",
        "replace": '<Objectives>\n  <Objective id="1">\n    <DoneWhen>',
    },
    {
        "find": '</DoneWhen>\n</Objective>\n\n' + OLD_QUESTION.replace("<done_when>", "<DoneWhen>"),
        "replace": '</DoneWhen>\n  </Objective>\n</Objectives>\n\n' + NEW_QUESTION,
    },
]


class ObjectiveCheckBuiltTests(unittest.TestCase):
    def test_renamed_tags_with_todays_question_pass(self):
        with tempfile.TemporaryDirectory() as directory:
            built = versions.apply_version(objective_version(directory, RENAME_EDITS), objective_case())

        parsed = quantifier.parse_quantifier_system(built[0]["content"])
        self.assertEqual(parsed.objectives, {"1": "The dragon is gone."})
        self.assertEqual(parsed.rooms, (("kitchen", "Mansion Kitchen"),))
        self.assertEqual(parsed.characters, (("carla", "Carla"),))
        self.assertNotIn("<available_rooms>", built[0]["content"])
        self.assertIn("<DoneWhen>", built[0]["content"])

    def test_a_changed_question_and_a_second_objective_pass(self):
        with tempfile.TemporaryDirectory() as directory:
            version = objective_version(directory, NEW_EDITS)
            built = versions.apply_version(version, objective_case())
            added = versions.Version(
                "early",
                edits=version.edits
                + (versions.TextEdit("  </Objective>\n</Objectives>", '  </Objective>\n  <Objective id="2">\n    <DoneWhen>Cassie is free.</DoneWhen>\n  </Objective>\n</Objectives>'),),
                preset=version.preset,
            )
            built_with_two = versions.apply_version(added, objective_case())

        parsed = quantifier.parse_quantifier_system(built[0]["content"])
        self.assertEqual(parsed.objectives, {"1": "The dragon is gone."})
        self.assertIn("objectives_done", built[0]["content"])
        two = quantifier.parse_quantifier_system(built_with_two[0]["content"])
        self.assertEqual(two.objectives, {"1": "The dragon is gone.", "2": "Cassie is free."})

    def test_check_built_refuses_a_changed_room_a_changed_character_or_a_changed_first_sentence(self):
        cases = [
            ([{"find": '<Room id="kitchen" name="Mansion Kitchen"/>', "replace": '<Room id="kitchen" name="Kitchen"/>'}], "its Rooms changed"),
            ([{"find": 'name="Carla"', "replace": 'name="Carla B"'}], "its Characters changed"),
            ([{"find": "The dragon is gone.", "replace": "The dragon sleeps."}], "the sentence of Objective 1 changed"),
        ]
        with tempfile.TemporaryDirectory() as directory:
            for edits, message in cases:
                with self.subTest(edits=edits), self.assertRaisesRegex(versions.VersionRefused, message):
                    versions.apply_version(objective_version(directory, edits), objective_case())


SYSTEM_PRESET = {
    "preset_type": "System",
    "allowed_modes": ["novel"],
    "role": "You are the narrator.",
    "instructions": "Keep state.\n- Stay fair.",
    "writing_style": "{{narrative_perspective}}-person limited perspective.\n{{narrative_tense}} tense prose.",
    "output_format": "Narrate now.\n\nResponse Length:\n{{response_length}}",
}
NARRATION_GLOBAL_RULES = "<global_rules>\n    - Bernard died.\n</global_rules>"
NARRATION_SCENE_BEFORE = (
    "<LastMessage>\nJulian knocks.\n</LastMessage>\n\n"
    "<GameState>\nCurrent Room: Foyer\n</GameState>\n\n"
    "<CharactersPresent>\n- Carla\n</CharactersPresent>\n"
)


def narration_fixture(perspective="second", tense="past", narrator_mode="novel", tail=""):
    system = "<role>\n    Old role.\n</role>\n\n<instructions>\n    Old rule.\n</instructions>\n\n" + NARRATION_GLOBAL_RULES
    user = (
        f"{NARRATION_SCENE_BEFORE}\n\n"
        "<writing_style>\n    Old style.\n</writing_style>\n\n"
        "<output_format>\n    Old format.\n</output_format>"
        f"{tail}"
    )
    return {
        "case_id": f"n-{perspective}",
        "kind": "narration",
        "role": "narrator",
        "story": "fixture",
        "max_tokens": 6144,
        "messages": [
            {"role": "system", "content": system},
            {"role": "assistant", "content": "The door opened."},
            {"role": "user", "content": user},
        ],
        "item": {
            "narrator_mode": narrator_mode,
            "perspective": perspective,
            "tense": tense,
            "persona": "Julian",
            "input": "Julian knocks.",
            "previous": [{"kind": "narration", "text": "The door opened."}],
        },
    }


class NarrationPresetVersionTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.folder = Path(directory.name)
        self.preset_path = self.folder / "system.json"
        self.preset_path.write_text(json.dumps(SYSTEM_PRESET), encoding="utf-8")

    def version(self, **extra):
        return versions.versions_from({"versions": [{"name": "sys", "preset": str(self.preset_path), **extra}]})[1]

    def test_every_built_narration_prompt_renders_template_vars_and_keeps_data_blocks(self):
        expected_system = (
            "<role>\n    You are the narrator.\n</role>\n\n"
            "<instructions>\n    Keep state.\n    - Stay fair.\n</instructions>\n\n"
            + NARRATION_GLOBAL_RULES
        )
        flexible = (
            "flexible, based on the current scene. During a conversation, keep it concise "
            "(under 150 words) to allow back-and-forth. For scene transitions, travel, or "
            "plot developments, build content (above 150 words), but allow the player to react."
        )
        for perspective in ("second", "third"):
            with self.subTest(perspective=perspective):
                case = narration_fixture(perspective=perspective)
                built = versions.apply_version(self.version(), case)
                expected_user = (
                    f"{NARRATION_SCENE_BEFORE}\n\n"
                    f"<writing_style>\n    {perspective}-person limited perspective.\n    past tense prose.\n</writing_style>\n\n"
                    f"<output_format>\n    Narrate now.\n\n    Response Length:\n    {flexible}\n</output_format>"
                )
                self.assertEqual(built[0]["content"], expected_system)
                self.assertEqual(built[1], case["messages"][1])
                self.assertEqual(built[2]["content"], expected_user)

    def test_stale_rules_after_global_rules_or_output_format_are_refused(self):
        bad_sys = narration_fixture()
        bad_sys["messages"][0]["content"] += "\n\n<instructions>stale</instructions>"
        with self.assertRaises(versions.VersionRefused):
            versions.apply_version(self.version(), bad_sys)

        bad_usr = narration_fixture(tail="\n\n<output_format>stale</output_format>")
        with self.assertRaises(versions.VersionRefused):
            versions.apply_version(self.version(), bad_usr)

    def test_unknown_template_var_wrong_mode_and_wrong_preset_type_are_refused(self):
        self.preset_path.write_text(json.dumps(dict(SYSTEM_PRESET, role="Hello {{unknown}}.")), encoding="utf-8")
        with self.assertRaisesRegex(versions.VersionRefused, "unsupported template variable"):
            versions.load_preset(str(self.preset_path))

        self.preset_path.write_text(json.dumps(SYSTEM_PRESET), encoding="utf-8")
        with self.assertRaisesRegex(versions.VersionRefused, "allows modes"):
            versions.apply_version(self.version(), narration_fixture(narrator_mode="interactive_fiction"))

        q_ver = versions.versions_from({"versions": [{"name": "q", "preset": "data/prompt_presets/quantifier/default.json"}]})[1]
        with self.assertRaisesRegex(versions.VersionRefused, "takes System"):
            versions.apply_version(q_ver, narration_fixture())

    def test_edit_changing_scene_before_post_history_or_adding_duplicate_tag_is_refused(self):
        bad_scene = self.version(edits=[{"find": "Current Room: Foyer", "replace": "Current Room: Hall"}])
        with self.assertRaisesRegex(versions.VersionRefused, "scene layers before post-history changed"):
            versions.apply_version(bad_scene, narration_fixture())

        dup_tag = self.version(edits=[{"find": "Narrate now.", "replace": "<writing_style>x</writing_style>"}])
        with self.assertRaisesRegex(versions.VersionRefused, "<writing_style> appears 2 times"):
            versions.apply_version(dup_tag, narration_fixture())

    def test_edit_changing_player_input_or_guide_after_post_history_is_refused(self):
        case = narration_fixture(
            tail="\n\n<PlayerInput>\nJulian taps the door.\n</PlayerInput>\n\n<Guide>\nKeep it tense.\n</Guide>"
        )
        for find, replace in (
            ("Julian taps the door.", "Julian leaves."),
            ("Keep it tense.", "Keep it light."),
        ):
            with self.subTest(find=find):
                bad_after = self.version(edits=[{"find": find, "replace": replace}])
                with self.assertRaisesRegex(
                    versions.VersionRefused, "<PlayerInput>/<Guide> after post-history changed"
                ):
                    versions.apply_version(bad_after, case)

    def test_renders_user_tense_response_length_and_optional_scene_or_tail_blocks(self):
        lengths = (
            ("short", "Keep your response length under 150 words."),
            ("moderate", "Keep your response length between 150\u2013300 words."),
            ("long", "Keep your response length above 300 words."),
        )
        scene_with_note = (
            f"{NARRATION_SCENE_BEFORE}\n"
            "<AuthorsNote>\nKeep the storm loud.\n</AuthorsNote>"
        )
        tail = "\n\n<PlayerInput>\nJulian taps the door.\n</PlayerInput>\n\n<Guide>\nKeep it tense.\n</Guide>"
        for length_key, length_prompt in lengths:
            with self.subTest(response_length=length_key):
                preset = {
                    **SYSTEM_PRESET,
                    "role": "You narrate for {{user}}.",
                    "response_length": length_key,
                }
                self.preset_path.write_text(json.dumps(preset), encoding="utf-8")
                case = narration_fixture(tense="present")
                case["messages"][0]["content"] = "<role>\n    Old role.\n</role>\n\n<instructions>\n    Old rule.\n</instructions>"
                case["messages"][2]["content"] = (
                    f"{scene_with_note}\n\n"
                    "<writing_style>\n    Old style.\n</writing_style>\n\n"
                    "<output_format>\n    Old format.\n</output_format>"
                    f"{tail}"
                )

                built = versions.apply_version(self.version(), case)

                self.assertEqual(
                    built[0]["content"],
                    "<role>\n    You narrate for Julian.\n</role>\n\n"
                    "<instructions>\n    Keep state.\n    - Stay fair.\n</instructions>",
                )
                self.assertEqual(
                    built[2]["content"],
                    f"{scene_with_note}\n\n"
                    "<writing_style>\n    second-person limited perspective.\n    present tense prose.\n</writing_style>\n\n"
                    f"<output_format>\n    Narrate now.\n\n    Response Length:\n    {length_prompt}\n</output_format>"
                    f"{tail}",
                )

    def test_shipped_system_presets_build_for_all_stored_narration_sets(self):
        novel = versions.versions_from({"versions": [{"name": "novel", "preset": "data/prompt_presets/system/default.json"}]})[1]
        if_ver = versions.versions_from({"versions": [{"name": "if", "preset": "data/prompt_presets/system/if_default.json"}]})[1]
        for set_name, version in (
            ("narration-second-low", novel),
            ("narration-new-second-low", novel),
            ("narration-third-low", novel),
            ("narration-if-low", if_ver),
        ):
            cases = case_sets.load_case_set(set_name).cases
            self.assertEqual(len(cases), 20)
            for case in cases:
                with self.subTest(case_set=set_name, case=case["case_id"]):
                    built = versions.apply_version(version, case)
                    self.assertNotIn("{{", built[0]["content"])
                    self.assertNotIn("{{", built[-1]["content"])
                    self.assertIn(f"{case['item']['perspective']}-person limited perspective", built[-1]["content"])

    def test_story_frame_and_writing_style_render_or_vanish_cleanly(self):
        novel = versions.versions_from({"versions": [{"name": "novel", "preset": "data/prompt_presets/system/default.json"}]})[1]
        base_case = case_sets.load_case_set("narration-second-low").cases[0]

        empty_built = versions.apply_version(novel, base_case)
        self.assertNotIn("<StoryFrame>", empty_built[0]["content"])
        self.assertNotIn("Follow this World's story frame:", empty_built[0]["content"])
        self.assertNotIn("<WorldWritingStyle>", empty_built[-1]["content"])

        rich_case = {
            **base_case,
            "item": {
                **base_case["item"],
                "story_frame": "Escalate intrigue around {{user}}.",
                "writing_style": "Dry, understated prose.",
            },
        }
        rich_built = versions.apply_version(novel, rich_case)
        self.assertIn(
            "Follow this World's story frame:\n    <StoryFrame>\n    Escalate intrigue around Julian.\n    </StoryFrame>",
            rich_built[0]["content"],
        )
        self.assertIn(
            "<WorldWritingStyle>\n    Dry, understated prose.\n    </WorldWritingStyle>",
            rich_built[-1]["content"],
        )


if __name__ == "__main__":
    unittest.main()
