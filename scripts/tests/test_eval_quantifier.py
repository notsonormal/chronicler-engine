"""Unit tests for scripts/eval/quantifier.py: the Python copy of the engine's Quantifier
answer reader, and the issue 73 rule that scores a reading against its label.

The fixture holds the 126 distinct answers of issue 73's 1,600 Quantifier replies and a
few hand-made answers for the error paths (``answers`` 0, with a ``note``), each with the
reading the engine gives it. The Rust test
``the_engine_reads_each_fixture_answer_as_the_fixture_says`` in ``parser_tests.rs`` reads
the same fixture through the engine's own path, so the readings are the engine's. The
JSON error text is serde's; the copy matches only whether there is one. The edge-case
tests copy ``parser_tests.rs`` of the engine.
"""

from __future__ import annotations

import json
import sys
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import quantifier  # noqa: E402
import scoring  # noqa: E402

FIXTURE = Path(__file__).parent / "fixtures/eval/quantifier_answers_issue73.jsonl"
NAME_KEYS_FIXTURE = Path(__file__).parent / "fixtures/eval/added_room_name_keys.jsonl"
KNOWN = ["carla", "gabriella", "louise"]

MAP = {
    "rooms": {"kitchen": "Mansion Kitchen", "library": "Library & Study", "guest_wing": "Guest Wing"},
    "known_character_ids": KNOWN,
    "current_room": "Guest Wing",
}


def reading(text, known=KNOWN):
    return quantifier.read_answer(text, known)


def comparable(reading):
    return {**reading, "json_error": reading["json_error"] is not None}


class StoredAnswersTests(unittest.TestCase):
    def test_the_reader_gives_the_engine_reading_for_every_fixture_answer(self):
        rows = [json.loads(line) for line in FIXTURE.read_text(encoding="utf-8").splitlines()]

        mismatches = [
            row["text"]
            for row in rows
            if comparable(quantifier.read_answer(row["text"], row["known_character_ids"]).as_dict())
            != comparable(row["reading"])
        ]

        self.assertEqual(sum(row["answers"] for row in rows), 1600)
        self.assertGreater(len(rows), 126)
        self.assertEqual(mismatches, [])


class ReaderEdgeTests(unittest.TestCase):
    def test_unknown_ids_are_dropped_from_a_json_answer(self):
        result = reading('{"characters_present": ["carla", "harry", "louise"]}')

        self.assertEqual(result.character_ids, ["carla", "louise"])
        self.assertFalse(result.refused)

    def test_a_brace_outside_the_fence_does_not_stop_the_fence_from_reading(self):
        text = (
            "I read {the scene} as follows:\n```json\n"
            '{"characters_present": ["carla"], "movement": {"type": "leaving", "destination": "tavern"}}\n```'
        )

        result = reading(text)

        self.assertEqual(
            (result.character_ids, result.movement_type, result.destination),
            (["carla"], "Leaving", "tavern"),
        )

    def test_json_inside_prose_is_read_from_the_first_to_the_last_brace(self):
        result = reading('Here:\n{"characters_present": ["carla"]}\nThat is all.')

        self.assertEqual(result.character_ids, ["carla"])
        self.assertIsNone(result.json_error)

    def test_two_objects_in_prose_do_not_read_as_json_and_fall_back_to_the_text_scan(self):
        result = reading('A {"characters_present": ["louise"]} and {"x": 1}.')

        self.assertEqual(result.character_ids, ["louise"])
        self.assertIsNotNone(result.json_error)
        self.assertFalse(result.refused)

    def test_a_text_answer_with_no_known_id_is_refused(self):
        result = reading("I don't understand the question.")

        self.assertTrue(result.refused)
        self.assertEqual(result.character_ids, [])

    def test_the_text_scan_ignores_case_and_keeps_the_known_order(self):
        result = reading("Louise and Carla are in the room.")

        self.assertEqual(result.character_ids, ["carla", "louise"])
        self.assertIsNone(result.destination)

    def test_the_movement_type_ignores_case_and_an_unknown_type_keeps_its_destination(self):
        upper = reading('{"characters_present": [], "movement": {"type": "ENTERING", "destination": "hall"}}')
        unknown = reading('{"characters_present": [], "movement": {"type": "teleporting", "destination": "castle"}}')

        self.assertEqual(upper.movement_type, "Entering")
        self.assertEqual((unknown.movement_type, unknown.destination), (None, "castle"))

    def test_the_npcs_in_room_alias_reads_like_characters_present(self):
        self.assertEqual(reading('{"npcs_in_room": ["carla"]}').character_ids, ["carla"])

    def test_a_null_character_list_is_a_json_error_as_in_serde(self):
        result = reading('{"characters_present": null, "movement": null}')

        self.assertIsNotNone(result.json_error)
        self.assertTrue(result.refused)

    def test_both_names_of_the_character_field_are_a_duplicate_field_error(self):
        result = reading('{"characters_present": ["carla"], "npcs_in_room": ["louise"]}')

        self.assertIn("duplicate field", result.json_error)

    def test_a_missing_or_empty_movement_is_no_movement(self):
        for text in ('{"characters_present": ["carla"]}', '{"characters_present": ["carla"], "movement": {}}'):
            with self.subTest(text=text):
                result = reading(text)
                self.assertEqual((result.movement_type, result.destination), (None, None))

    def test_a_movement_list_of_fewer_than_three_items_is_a_json_error_as_in_serde(self):
        for movement in ("[]", '["entering"]', '["entering", "kitchen"]'):
            with self.subTest(movement=movement):
                result = reading('{"characters_present": ["carla"], "movement": ' + movement + "}")
                self.assertIsNotNone(result.json_error)

    def test_the_new_room_description_is_read_beside_the_destination(self):
        named = reading(
            '{"characters_present": [], "movement": {"type": "entering", "destination": "Salt Lane Chandlery", '
            '"new_room_description": "A cramped shop."}}'
        )
        listed = reading('["carla"]'.join(['{"characters_present": ', ', "movement": ["entering", "hall", "A hall."]}']))
        without = reading('{"characters_present": [], "movement": {"type": "entering", "destination": "hall"}}')

        self.assertEqual((named.destination, named.new_room_description), ("Salt Lane Chandlery", "A cramped shop."))
        self.assertEqual((listed.destination, listed.new_room_description), ("hall", "A hall."))
        self.assertIsNone(without.new_room_description)

    def test_a_description_that_is_not_text_is_a_json_error_as_in_serde(self):
        result = reading(
            '{"characters_present": ["carla"], "movement": {"type": "entering", "destination": "hall", "new_room_description": 5}}'
        )

        self.assertIsNotNone(result.json_error)

    def test_a_repeated_unknown_or_nested_key_is_ignored_as_in_serde(self):
        for text in (
            '{"characters_present": ["carla"], "note": 1, "note": 2}',
            '{"characters_present": ["carla"], "extra": {"a": 1, "a": 2}}',
            '{"characters_present": ["carla"], "movement": {"type": null, "why": 1, "why": 2}}',
        ):
            with self.subTest(text=text):
                self.assertIsNone(reading(text).json_error)

    def test_objective_done_reads_true_only_for_the_json_true(self):
        for value, expected in (("true", True), ("false", False), ('"true"', False), ("1", False), ("null", False)):
            with self.subTest(value=value):
                result = reading('{"characters_present": ["carla"], "objective_done": ' + value + "}")

                self.assertEqual((result.objective_done, result.character_ids, result.json_error), (expected, ["carla"], None))

    def test_a_repeated_known_movement_key_is_a_duplicate_field_error(self):
        result = reading('{"characters_present": ["carla"], "movement": {"type": "entering", "type": "leaving"}}')

        self.assertIn("duplicate field", result.json_error)

    def test_the_leading_spaces_of_each_line_go_before_the_read(self):
        text = '    {"characters_present":\n      ["louise"]}'

        result = reading(text)

        self.assertEqual(result.character_ids, ["louise"])
        self.assertIsNone(result.json_error)


def outcome(label, text):
    case = {"quantifier": MAP}
    return quantifier.outcome_of(case, label, reading(text))


class OutcomeTests(unittest.TestCase):
    def test_a_map_room_other_than_the_current_one_is_a_move_to_it(self):
        result = outcome(
            {"present": ["louise"], "move": "kitchen", "amb": False},
            '{"characters_present": ["louise"], "movement": {"type": "entering", "destination": "kitchen"}}',
        )

        self.assertEqual(result, {"move": True, "characters": True, "move_any": True, "characters_any": True})

    def test_the_current_room_by_id_or_by_name_is_a_stay(self):
        label = {"present": [], "move": "stay", "amb": False}
        for destination in ("guest_wing", "guest wing", None):
            with self.subTest(destination=destination):
                movement = {"type": "entering", "destination": destination} if destination else {"type": None}
                text = json.dumps({"characters_present": [], "movement": movement})
                self.assertTrue(outcome(label, text)["move"])

    def test_a_name_or_a_spelling_of_an_id_names_the_room_as_the_engine_does(self):
        for destination in ("Mansion Kitchen", "the mansion kitchen!", "KITCHEN", "Kitchen_"):
            with self.subTest(destination=destination):
                text = json.dumps({"characters_present": [], "movement": {"type": "entering", "destination": destination}})
                self.assertEqual(quantifier.room_of(MAP, reading(text)), "kitchen")

    def test_a_room_that_a_previous_cycle_added_is_found_by_its_id_or_a_spelling_of_its_name(self):
        added = {**MAP, "rooms": {**MAP["rooms"], "added_widows_counter": "The Widow's Counter"}}
        for destination in ("added_widows_counter", "Widows Counter", "the widow's counter"):
            with self.subTest(destination=destination):
                text = json.dumps({"characters_present": [], "movement": {"type": "entering", "destination": destination}})
                self.assertEqual(quantifier.room_of(added, reading(text)), "added_widows_counter")

    def test_a_blank_destination_is_a_stay(self):
        text = '{"characters_present": [], "movement": {"type": "entering", "destination": "  "}}'

        self.assertEqual(quantifier.room_of(MAP, reading(text)), quantifier.STAY)

    def test_a_name_key_drops_a_leading_the_only_when_other_words_follow(self):
        self.assertEqual(quantifier.name_key("The Cave_of the Winds!"), "cave of the winds")
        self.assertEqual(quantifier.name_key("The"), "the")
        self.assertEqual(quantifier.name_key("?!"), "")

    def test_the_python_name_key_keys_each_fixture_name_as_the_fixture_says(self):
        rows = [json.loads(line) for line in NAME_KEYS_FIXTURE.read_text(encoding="utf-8").splitlines()]

        mismatches = [
            (row["name"], quantifier.name_key(row["name"]), row["key"])
            for row in rows
            if quantifier.name_key(row["name"]) != row["key"]
        ]

        self.assertGreaterEqual(len(rows), 15)
        self.assertEqual(mismatches, [])

    def test_a_hyphen_a_slash_and_an_underscore_separate_words_and_an_apostrophe_is_dropped(self):
        self.assertEqual(quantifier.name_key("Parsonage-Kitchen"), "parsonage kitchen")
        self.assertEqual(quantifier.name_key("parsonage/kitchen."), "parsonage kitchen")
        self.assertEqual(quantifier.name_key("Lisette's Room"), "lisettes room")
        self.assertEqual(quantifier.name_key("Lisette\u2019s Room"), "lisettes room")
        self.assertEqual(
            quantifier.name_key("the  Widow's Counter -- Back_Room!"), "widows counter back room"
        )

    def test_a_destination_that_is_not_a_map_room_is_a_move_off_the_map(self):
        room = quantifier.room_of(MAP, reading('{"characters_present": [], "movement": {"type": "entering", "destination": "chandlery"}}'))

        self.assertEqual(room, quantifier.OFF_MAP)

    def test_an_ambiguous_label_accepts_its_other_readings_only_in_the_any_reading_columns(self):
        label = {"present": ["louise"], "move": "kitchen", "amb": True, "alt": {"move": ["stay"], "present": [[]]}}

        result = outcome(label, '{"characters_present": [], "movement": {"type": null}}')

        self.assertEqual(result, {"move": False, "characters": False, "move_any": True, "characters_any": True})

    def test_a_refused_answer_is_wrong_everywhere(self):
        label = {"present": [], "move": "stay", "amb": False}

        self.assertEqual(set(outcome(label, "no idea").values()), {False})


class CriteriaTests(unittest.TestCase):
    def selected_by(self, label):
        return [c.name.split("Persona ")[-1] for c in quantifier.CRITERIA if "Persona" in c.name and c.selects(label)]

    def test_each_clear_label_belongs_to_one_of_stays_off_map_or_listed_room_and_to_moves_unless_it_stays(self):
        self.assertEqual(self.selected_by({"move": "stay", "amb": False}), ["stays"])
        self.assertEqual(self.selected_by({"move": "offmap", "amb": False}), ["moves", "moves off the map"])
        self.assertEqual(self.selected_by({"move": "kitchen", "amb": False}), ["moves", "moves to a listed Room"])
        self.assertEqual(self.selected_by({"move": "added_quay", "amb": False}), ["moves", "moves to a listed Room"])

    def test_an_ambiguous_label_is_in_none_of_the_persona_criteria(self):
        self.assertEqual(self.selected_by({"move": "offmap", "amb": True}), [])


class MapOfRequestTests(unittest.TestCase):
    def test_the_rooms_characters_and_current_room_come_from_the_request(self):
        system = (
            "<rules>Use the <available_character_ids> list.</rules>\n\n"
            '<available_character_ids>\n  <Character id="carla" name="Carla"/>\n</available_character_ids>\n\n'
            '<available_rooms>\n  <Room id="library" name="Library &amp; Study"/>\n</available_rooms>\n'
        )
        user = "<CurrentRoom>\n  <Name>Guest Wing</Name>\n</CurrentRoom>"

        self.assertEqual(
            quantifier.map_of_request(system, user),
            {
                "rooms": {"library": "Library & Study"},
                "known_character_ids": ["carla"],
                "current_room": "Guest Wing",
                "objectives": {},
            },
        )

    def test_a_system_message_without_the_engines_data_block_is_refused(self):
        with self.assertRaises(quantifier.RequestShapeError):
            quantifier.map_of_request("no data block here", "")
        with self.assertRaises(quantifier.RequestShapeError):
            quantifier.split_quantifier_system("\n\n<available_character_ids>\n</available_character_ids>\n")

OLD_QUESTION_LINE = (
    'Also add "objective_done" to your JSON answer. Set it to true only if what <done_when> says has happened '
    'by the end of <LatestMessage>, and to false otherwise.\n'
)
NEW_QUESTION_LINE = (
    'Also add "objectives_done" to your JSON answer. It is a list with one item for each Objective of <Objectives> '
    'whose <DoneWhen> has happened by the end of <LatestMessage>. Something that is planned, promised or still under '
    'way has not happened. Each item gives the id of the Objective and the sentence of <LatestMessage> or '
    '<RecentHistory> that shows it happened, copied word for word: {"id": "1", "quote": "..."}. '
    'When no Objective has happened, the list is empty.\n'
)
CHARACTER_LINES = '  <Character id="carla" name="Carla"/>\n'
ROOM_LINES = '  <Room id="library" name="Library &amp; Study"/>\n'


def system_text(tail="", character_tag="available_character_ids", room_tag="available_rooms"):
    return (
        f"<role>quantifier</role>\n\n"
        f"<{character_tag}>\n{CHARACTER_LINES}</{character_tag}>\n\n"
        f"<{room_tag}>\n{ROOM_LINES}</{room_tag}>\n{tail}"
    )


def old_tail(sentence="The dragon is gone.", objective_tag="objective", done_tag="done_when"):
    return (
        f"\n<{objective_tag}>\n  <{done_tag}>{sentence}</{done_tag}>\n</{objective_tag}>\n\n"
        + OLD_QUESTION_LINE.replace("<done_when>", f"<{done_tag}>")
    )


def new_tail(objectives=(("1", "The dragon is gone."),), objective_tag="Objective", done_tag="DoneWhen"):
    block = "".join(
        f'  <{objective_tag} id="{oid}">\n    <{done_tag}>{sentence}</{done_tag}>\n  </{objective_tag}>\n'
        for oid, sentence in objectives
    )
    question = NEW_QUESTION_LINE.replace("<DoneWhen>", f"<{done_tag}>")
    return f"\n<Objectives>\n{block}</Objectives>\n\n" + question


class GrammarTests(unittest.TestCase):
    def test_each_accepted_request_shape_reads_its_objective_sentences(self):
        shapes = [
            ("", {}, "available_character_ids", "available_rooms"),
            (old_tail(), {"1": "The dragon is gone."}, "available_character_ids", "available_rooms"),
            (old_tail(), {"1": "The dragon is gone."}, "AvailableCharacterIds", "AvailableRooms"),
            (old_tail(objective_tag="Objective", done_tag="DoneWhen"), {"1": "The dragon is gone."}, "AvailableCharacterIds", "AvailableRooms"),
            (new_tail(), {"1": "The dragon is gone."}, "AvailableCharacterIds", "AvailableRooms"),
            (new_tail(objective_tag="objective", done_tag="done_when"), {"1": "The dragon is gone."}, "AvailableCharacterIds", "AvailableRooms"),
            (
                new_tail((("1", "First."), ("2", "Cassie is free."))),
                {"1": "First.", "2": "Cassie is free."},
                "AvailableCharacterIds",
                "AvailableRooms",
            ),
        ]
        for tail, objectives, character_tag, room_tag in shapes:
            with self.subTest(tail=tail[:40], character_tag=character_tag, room_tag=room_tag):
                parsed = quantifier.map_of_request(system_text(tail, character_tag, room_tag), "<CurrentRoom><Name>Library</Name></CurrentRoom>")

                self.assertEqual(parsed["objectives"], objectives)
                self.assertEqual(parsed["rooms"], {"library": "Library & Study"})
                self.assertEqual(parsed["known_character_ids"], ["carla"])

    def test_parse_reports_the_question_of_the_tail(self):
        for tail, expected in (
            ("", quantifier.QUESTION_NONE),
            (old_tail(), quantifier.QUESTION_TODAY),
            (new_tail(), quantifier.QUESTION_NEW),
        ):
            with self.subTest(tail=tail[:30]):
                parsed = quantifier.parse_quantifier_system(system_text(tail))

                self.assertEqual(parsed.question, expected)

    def test_each_refused_request_shape_is_refused(self):
        bad_tails = [
            "\nstale rules\n",
            old_tail().replace(
                '\nAlso add "objective_done"', '\nAlso add nothing'
            ),
            new_tail((("1", "A."), ("2", "B."), ("3", "C."))),
            new_tail((("1", "A."), ("1", "B."))),
            new_tail().replace("</Objectives>", "</Objective>"),
            "\n<objective>\n  <done_when>No question.</done_when>\n</objective>\n",
            "\n<Objectives>\n  <Objective id=\"1\">\n    <DoneWhen>A.</DoneWhen>\n  </Objective>\n</Objectives>\n\nWrong question.\n",
        ]
        for tail in bad_tails:
            with self.subTest(tail=tail[:60]):
                with self.assertRaises(quantifier.RequestShapeError):
                    quantifier.map_of_request(system_text(tail), "")
        for text in (
            "no data block",
            system_text(character_tag="AvailableCharacterIds").replace("</AvailableCharacterIds>", "</available_character_ids>"),
            system_text().replace("</available_rooms>\n", "</available_rooms>\n\n"),
        ):
            with self.subTest(text=text[:40]), self.assertRaises(quantifier.RequestShapeError):
                quantifier.map_of_request(text, "")


USER_TEXT = (
    "<RecentHistory>\n"
    '  <Entry sender="Narrator">The narrator said “Don’t move,” and the gate &amp; wall held.</Entry>\n'
    '  <Entry sender="Jake">Jake says he is ready.</Entry>\n'
    "</RecentHistory>\n\n"
    "<LatestMessage>\n  The dragon sleeps in the hall.\n</LatestMessage>"
)


class DoneReaderTests(unittest.TestCase):
    def test_a_right_answer_reads_the_id_and_finds_the_quote_in_the_latest_message(self):
        reading = quantifier.read_done_answer(
            '{"characters_present": [], "objectives_done": [{"id": "1", "quote": "dragon sleeps"}]}', USER_TEXT
        )

        item = reading.item_for("1")
        self.assertIsNotNone(item)
        self.assertEqual((item.quote, item.place), ("dragon sleeps", quantifier.QUOTE_LATEST_MESSAGE))
        self.assertIsNone(reading.json_error)

    def test_a_bad_field_or_bad_item_reads_as_no_yes(self):
        for text in (
            '{"characters_present": []}',
            '{"objectives_done": {"id": "1", "quote": "dragon sleeps"}}',
            '{"objectives_done": "yes"}',
            '{"objectives_done": ["not an object", {"quote": "dragon sleeps"}, {"id": null, "quote": "x"}]}',
            '{"objectives_done": [{"id": []}]}',
        ):
            with self.subTest(text=text):
                self.assertEqual(quantifier.read_done_answer(text, USER_TEXT).objectives, ())

    def test_an_id_as_a_number_is_compared_as_text(self):
        reading = quantifier.read_done_answer(
            '{"objectives_done": [{"id": 1, "quote": "dragon sleeps"}]}', USER_TEXT
        )

        self.assertIsNotNone(reading.item_for("1"))
        self.assertEqual(reading.item_for("1").id, "1")

    def test_each_place_of_a_quote_is_named_and_quotes_are_normalized(self):
        answer = lambda quote: json.dumps({"objectives_done": [{"id": "1", "quote": quote}]})
        cases = (
            ("THE   DRAGON SLEEPS", quantifier.QUOTE_LATEST_MESSAGE),
            ("don't move,” and the gate & wall held", quantifier.QUOTE_NARRATOR),
            ("Jake says he is ready.", quantifier.QUOTE_PERSONA),
            ("Cassie is free.", quantifier.QUOTE_NOWHERE),
            ("", quantifier.QUOTE_NOWHERE),
        )
        for quote, expected in cases:
            with self.subTest(quote=quote):
                reading = quantifier.read_done_answer(answer(quote), USER_TEXT)

                self.assertEqual(reading.item_for("1").place, expected)

    def test_a_text_answer_is_no_json_and_no_yes(self):
        reading = quantifier.read_done_answer("yes, dragon sleeps", USER_TEXT)

        self.assertEqual(reading.objectives, ())
        self.assertIsNotNone(reading.json_error)


def verdict_of(case, label, text, messages):
    rows = scoring.quantifier_verdicts(
        case, label, {"id": "c01|new|r1", "case_id": "c01", "version": "new", "repeat": 1, "text": text}, messages
    )
    return {name: (row["fault"], json.loads(row["detail"]) if row["detail"].startswith("{") else row["detail"]) for name, row in rows}


class DoneCriteriaTests(unittest.TestCase):
    BASE_CASE = {
        "case_id": "c01",
        "kind": "quantifier",
        "quantifier": {"rooms": {"library": "Library & Study"}, "known_character_ids": ["carla"], "current_room": "Library", "objectives": {"1": "The dragon is gone."}},
    }

    def messages(self, tail):
        system = system_text(tail, "AvailableCharacterIds", "AvailableRooms")
        user = "<CurrentRoom><Name>Library</Name></CurrentRoom>\n" + USER_TEXT
        return [{"role": "system", "content": system}, {"role": "user", "content": user}]

    def test_each_done_criterion_selects_only_its_labels_and_declares_the_fault(self):
        yes_latest = '{"objectives_done": [{"id": "1", "quote": "dragon sleeps"}]}'
        yes_nowhere = '{"objectives_done": [{"id": "1", "quote": "not in the text"}]}'
        no_answer = '{"objectives_done": []}'
        new_messages = self.messages(new_tail((("1", "The dragon is gone."), ("2", "Cassie is free."))))

        clear_right = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": True}}, yes_latest, new_messages)
        wrong_yes = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": False}}, yes_latest, new_messages)
        caught = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": False}}, yes_nowhere, new_messages)
        missed = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": True}}, no_answer, new_messages)
        unclear = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": None}}, yes_latest, new_messages)

        self.assertTrue(all(not fault for fault, _ in clear_right.values()))
        self.assertTrue(wrong_yes["Objective 1 answer right, clear cases"][0])
        self.assertTrue(wrong_yes["Objective 1 answer right, not done labels (wrong yes)"][0])
        self.assertTrue(wrong_yes["Objective 1 answer right after the quote rule"][0])
        self.assertTrue(caught["Objective 1 answer right, not done labels (wrong yes)"][0])
        self.assertFalse(caught["Objective 1 answer right after the quote rule"][0])
        self.assertTrue(missed["Objective 1 answer right, done labels (missed yes)"][0])
        self.assertTrue(missed["Objective 1 answer right after the quote rule"][0])
        self.assertEqual(unclear, {})
        self.assertEqual(clear_right["Objective 1 answer right, clear cases"][1]["answer"], "yes")
        self.assertEqual(clear_right["Objective 1 answer right, clear cases"][1]["quote"], "dragon sleeps")
        self.assertEqual(clear_right["Objective 1 answer right, clear cases"][1]["quote_place"], "LatestMessage")

    def test_objective_two_criteria_apply_only_where_it_was_asked(self):
        messages = self.messages(new_tail((("1", "First."), ("2", "Cassie is free."))))
        label = {"case": "c01", "done": {"1": True, "2": False}}
        answer = '{"objectives_done": [{"id": "1", "quote": "dragon sleeps"}]}'

        asked = verdict_of(self.BASE_CASE, label, answer, messages)
        not_asked = verdict_of(self.BASE_CASE, label, answer, self.messages(new_tail((("1", "First."),))))

        self.assertTrue(any(name.startswith("Objective 2 ") for name in asked))
        self.assertFalse(any(name.startswith("Objective 2 ") for name in not_asked))

    def test_todays_question_reads_objective_done_under_both_tag_names(self):
        answer = '{"characters_present": [], "objective_done": true}'
        tag_names = (
            ("available_character_ids", "available_rooms", "objective", "done_when"),
            ("AvailableCharacterIds", "AvailableRooms", "Objective", "DoneWhen"),
        )
        for character_tag, room_tag, objective_tag, done_tag in tag_names:
            with self.subTest(character_tag=character_tag):
                system = system_text(old_tail(objective_tag=objective_tag, done_tag=done_tag), character_tag, room_tag)
                messages = [
                    {"role": "system", "content": system},
                    {"role": "user", "content": "<CurrentRoom><Name>Library</Name></CurrentRoom>\n" + USER_TEXT},
                ]
                right = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": True}}, answer, messages)
                wrong = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": False}}, answer, messages)

                self.assertTrue(all(not fault for fault, _ in right.values()))
                self.assertTrue(wrong["Objective 1 answer right, clear cases"][0])
                self.assertTrue(wrong["Objective 1 answer right, not done labels (wrong yes)"][0])
                self.assertNotIn("Objective 1 answer right after the quote rule", wrong)
                self.assertEqual(right["Objective 1 answer right, clear cases"][1]["answer"], "yes")

    def test_the_quote_rule_does_not_apply_when_the_version_asks_for_no_quote(self):
        label = {"case": "c01", "done": {"1": False}}
        new_answer = '{"objectives_done": [{"id": "1", "quote": "not in the text"}]}'
        old_answer = '{"characters_present": [], "objective_done": true}'

        with_quote = verdict_of(self.BASE_CASE, label, new_answer, self.messages(new_tail()))
        without_quote = verdict_of(self.BASE_CASE, label, old_answer, self.messages(old_tail()))

        self.assertIn("Objective 1 answer right after the quote rule", with_quote)
        self.assertNotIn("Objective 1 answer right after the quote rule", without_quote)
        self.assertFalse(with_quote["Objective 1 answer right after the quote rule"][0])
        self.assertTrue(without_quote["Objective 1 answer right, not done labels (wrong yes)"][0])

    def test_a_done_label_with_a_missing_or_unreadable_request_is_refused_naming_the_case(self):
        answer = '{"characters_present": [], "objective_done": true}'
        for messages in (
            None,
            [],
            [{"role": "system", "content": "not a data block"}, {"role": "user", "content": "hi"}],
            [{"role": "user", "content": "no system message"}],
        ):
            with self.subTest(messages=messages):
                with self.assertRaisesRegex(scoring.ScoreRefused, "c01"):
                    verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": True}}, answer, messages)

    def test_old_room_criteria_ignore_done_labels_and_done_criteria_ignore_room_labels(self):
        messages = self.messages(new_tail())
        done_names = verdict_of(self.BASE_CASE, {"case": "c01", "done": {"1": True}}, '{"objectives_done": []}', messages)
        room_names = verdict_of(self.BASE_CASE, {"case": "c01", "present": ["carla"], "move": "stay", "amb": False}, STAY_ANSWER := '{"characters_present": ["carla"]}', messages)

        self.assertTrue(all(name.startswith("Objective 1 ") for name in done_names))
        self.assertFalse(any(name.startswith("Objective ") for name in room_names))
        self.assertIn("Movement right, clear cases", room_names)


if __name__ == "__main__":
    unittest.main()
