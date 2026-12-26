"""Unit tests for the ``objective`` kind of scripts/eval/: its request and forms, ``check_built`` of
``versions.py`` on it and on the full-story Quantifier, the join of the ``parts`` answers, the ends, and the
case builders and ``loop.py`` commands that make its case sets.

The packs come from ``test_eval_full_story.make_pack``, with Quantifier calls added where a test needs them.
"""

from __future__ import annotations

import json
import sys
import tempfile
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))
sys.path.insert(0, str(SCRIPTS / "tests"))

from engine_support import engine_at  # noqa: E402
import case_sets  # noqa: E402
import files  # noqa: E402
import full_story  # noqa: E402
import full_story_quantifier as fsq  # noqa: E402
import objective_cases  # noqa: E402
import objective_ends  # noqa: E402
import objective_request as request  # noqa: E402
import objective_scoring as scoring  # noqa: E402
import versions  # noqa: E402
from test_eval_full_story import DATA, HEAD, make_pack, stored_case  # noqa: E402


def setUpModule():
    unittest.enterModuleContext(engine_at())


ONE = ["Cassie is free."]
SENTENCE = "Laurie has got away and found the way down, or Cassie is already free."
ENDINGS = [["Laurie has got away.", "Laurie has found the way down."], ["Cassie is free."]]
LIST_TWO = (
    "Every item of one of these lists has happened.\nList 1:\n- Laurie has got away.\n- Laurie has found the way down.\n"
    "List 2:\n- Cassie is free."
)


def objective_case(entry_id=3, sentence=SENTENCE, endings=ENDINGS, case_id="c001"):
    story = full_story.story_at(make_pack(), entry_id)
    case = {
        "case_id": case_id,
        "kind": "objective",
        "role": "objective",
        "story": "one/trial-1",
        "source_call_id": story.call_id,
        "max_tokens": 100,
        "messages": request.objective_messages(story, {"1": sentence}),
        "quantifier": {"objectives": {"1": sentence}},
        "owner_entry": entry_id,
    }
    if endings:
        case["endings"] = endings
    return case


def built(form, case):
    return versions.apply_version(versions.Version(form, form=form), case)


class FormTests(unittest.TestCase):
    def test_the_whole_form_asks_the_stored_sentence_as_objective_1(self):
        self.assertEqual(request.objectives_for_form(objective_case(), "whole"), {"1": SENTENCE})

    def test_the_list_form_of_one_ending_says_every_item_of_this_list(self):
        case = objective_case(sentence="Cassie is free and the kidnappers are down.", endings=[["Cassie is free.", "The kidnappers are down."]])

        self.assertEqual(
            request.objectives_for_form(case, "list"),
            {"1": "Every item of this list has happened:\n- Cassie is free.\n- The kidnappers are down."},
        )

    def test_the_list_form_of_two_endings_numbers_the_lists(self):
        self.assertEqual(request.objectives_for_form(objective_case(), "list"), {"1": LIST_TWO})

    def test_the_parts_form_gives_each_part_an_id_through_the_endings_in_order(self):
        case = objective_case()

        self.assertEqual(
            request.objectives_for_form(case, "parts"),
            {"1": "Laurie has got away.", "2": "Laurie has found the way down.", "3": "Cassie is free."},
        )
        self.assertEqual(request.ending_ids(ENDINGS), [["1", "2"], ["3"]])

    def test_the_parts_form_of_one_ending_has_one_ending_of_all_its_parts(self):
        self.assertEqual(request.ending_ids([["a", "b", "c"]]), [["1", "2", "3"]])

    def test_a_case_without_endings_refuses_the_list_and_parts_forms(self):
        for form in ("list", "parts"):
            with self.assertRaisesRegex(request.ObjectiveRequestError, "endings"):
                request.objectives_for_form(objective_case(endings=None), form)

    def test_only_the_objectives_block_differs_between_the_forms(self):
        case = objective_case()
        whole, listed = built("whole", case), built("list", case)

        self.assertEqual(whole[:-1], listed[:-1])
        self.assertNotEqual(whole[-1], listed[-1])
        self.assertEqual(request.parse_objective_request(listed).objectives, {"1": LIST_TWO})
        self.assertEqual(len(request.parse_objective_request(built("parts", case)).objectives), 3)

    def test_the_request_has_the_story_of_the_narrator_and_the_input_of_a_narration(self):
        messages = objective_case()["messages"]

        self.assertTrue(messages[0]["content"].startswith(request.INSTRUCTIONS + "\n\n<global_rules>"))
        self.assertEqual(messages[1]["content"], "<Characters>Cards and lore.</Characters>")
        self.assertTrue(messages[-1]["content"].startswith("<PlayerInput>\nI run.\n</PlayerInput>\n\n<LatestMessage>\nYou run\nto the end.\n"))
        self.assertTrue(messages[-1]["content"].endswith(request.QUESTION))

    def test_a_new_name_global_rules_block_is_read_and_preserved(self):
        story = full_story.story_at(make_pack(), 3)
        new_rules = "<GlobalRules>\nStay in the story.\n</GlobalRules>"
        messages = [
            {"role": "system", "content": f"{request.INSTRUCTIONS}\n\n{new_rules}"},
            *request.objective_messages(story, {"1": SENTENCE})[1:],
        ]

        parsed = request.parse_objective_request(messages)

        self.assertEqual(parsed.global_rules, new_rules)
        self.assertTrue(messages[0]["content"].startswith(request.INSTRUCTIONS + "\n\n<GlobalRules>"))

    def test_an_input_has_no_player_input_block(self):
        self.assertTrue(objective_case(entry_id=2)["messages"][-1]["content"].startswith("<LatestMessage>\nI run.\n"))


class VersionTests(unittest.TestCase):
    def test_a_form_is_recorded_in_the_trial_json_dict_of_the_version(self):
        self.assertEqual(versions.Version("list", form="list").as_dict(), {"name": "list", "form": "list", "edits": []})

    def test_a_form_version_is_read_from_a_versions_file(self):
        loaded = versions.versions_from({"versions": [{"name": "list", "form": "list"}]})

        self.assertEqual([version.form for version in loaded], [None, "list"])

    def test_a_form_that_is_not_one_of_the_three_is_refused(self):
        with self.assertRaisesRegex(versions.VersionRefused, "not one of"):
            versions.versions_from({"versions": [{"name": "x", "form": "tree"}]})

    def test_a_form_with_a_preset_is_refused(self):
        with self.assertRaisesRegex(versions.VersionRefused, "preset and a form"):
            versions.versions_from(
                {"versions": [{"name": "x", "form": "list", "preset": "data/prompt_presets/quantifier/default.json"}]}
            )

    def test_a_form_on_a_case_of_another_kind_is_refused_as_a_preset_is(self):
        case = stored_case("x", owner_entry=3)

        with self.assertRaisesRegex(versions.VersionRefused, "has no forms"):
            versions.apply_version(versions.Version("list", form="list"), case)

    def test_base_sends_the_whole_form_unchanged(self):
        case = objective_case()

        self.assertEqual(versions.apply_version(versions.BASE, case), case["messages"])


class CheckBuiltTests(unittest.TestCase):
    def check(self, case, messages, state_messages=None):
        _, state = versions.apply_objective_form("list", case)
        versions.check_objective_built("list", case, messages, state)

    def test_a_built_request_passes_in_each_form(self):
        for form in request.FORMS:
            with self.subTest(form=form):
                self.assertTrue(built(form, objective_case()))

    def test_a_changed_story_message_is_refused(self):
        case = objective_case()
        messages = built("list", case)
        messages[1] = {"role": "user", "content": "changed"}

        with self.assertRaisesRegex(versions.VersionRefused, "story messages changed"):
            self.check(case, messages)

    def test_a_changed_latest_message_is_refused(self):
        case = objective_case()
        messages = built("list", case)
        messages[-1] = {"role": "user", "content": messages[-1]["content"].replace("You run", "You walk")}

        with self.assertRaisesRegex(versions.VersionRefused, "LatestMessage"):
            self.check(case, messages)

    def test_a_wrong_objectives_block_is_refused(self):
        case = objective_case()
        messages = built("list", case)
        messages[-1] = {"role": "user", "content": messages[-1]["content"].replace("List 2", "List 3")}

        with self.assertRaisesRegex(versions.VersionRefused, "does not hold what the list form says"):
            self.check(case, messages)

    def test_a_changed_global_rules_block_is_refused(self):
        case = objective_case()
        messages = built("list", case)
        messages[0] = {"role": "system", "content": messages[0]["content"].replace("Stay in", "Leave")}

        with self.assertRaisesRegex(versions.VersionRefused, "GlobalRules"):
            self.check(case, messages)


class FullStoryQuantifierCheckBuiltTests(unittest.TestCase):
    PRESET = versions.Preset("t", {"preset_type": "Quantifier", "role": "A scene quantifier."})

    def built(self):
        stored = fsq.build_full_story_case(stored_case("You run\nto the end.", owner_entry=3), make_pack())
        stored["messages"][0]["content"] = HEAD.rstrip("\n")
        return stored

    def apply(self, case, change=None):
        messages, state = versions.apply_quantifier_preset(self.PRESET, case)
        if change:
            change(messages)
        versions.check_quantifier_built(self.PRESET, case, messages, state)
        return messages

    def test_the_preset_replaces_the_system_message_and_leaves_the_story_alone(self):
        case = self.built()

        messages = self.apply(case)

        self.assertEqual(messages[0]["content"], "<role>\n    A scene quantifier.\n</role>")
        self.assertEqual(messages[1:], case["messages"][1:])

    def test_a_changed_story_message_is_refused(self):
        with self.assertRaisesRegex(versions.VersionRefused, "story messages changed"):
            self.apply(self.built(), lambda messages: messages[1].update(content="changed"))

    def test_a_changed_data_block_is_refused(self):
        def change(messages):
            messages[-1]["content"] = messages[-1]["content"].replace('<Room id="hall" name="Hall"/>', '<Room id="yard" name="Yard"/>')

        with self.assertRaisesRegex(versions.VersionRefused, "Rooms changed"):
            self.apply(self.built(), change)

    def test_a_changed_player_input_block_is_refused(self):
        def change(messages):
            messages[-1]["content"] = messages[-1]["content"].replace("I run.", "I walk.")

        with self.assertRaisesRegex(versions.VersionRefused, "player_input block changed"):
            self.apply(self.built(), change)


def part(yes=True, kept=True):
    return scoring.PartAnswer(yes, kept, "q", "LatestMessage")


class JoinPartsTests(unittest.TestCase):
    IDS = request.ending_ids(ENDINGS)

    def test_a_part_stays_yes_after_its_first_yes(self):
        joined = scoring.join_parts(["a", "b", "c"], {"a": {"1": part()}, "b": {}, "c": {"2": part()}}, self.IDS)

        self.assertEqual([joined[case].yes for case in "abc"], [False, False, True])
        self.assertEqual(joined["c"].parts["1"]["first_yes"], "a")
        self.assertEqual(joined["c"].parts["2"]["first_yes"], "c")

    def test_the_objective_ends_on_the_second_ending(self):
        joined = scoring.join_parts(["a", "b"], {"a": {"1": part()}, "b": {"3": part()}}, self.IDS)

        self.assertEqual([joined[case].yes for case in "ab"], [False, True])

    def test_an_objective_whose_endings_are_never_complete_never_ends(self):
        joined = scoring.join_parts(["a", "b"], {"a": {"1": part()}, "b": {"2": part(yes=False)}}, self.IDS)

        self.assertEqual([joined[case].yes for case in "ab"], [False, False])
        self.assertIsNone(scoring.end_of(["a", "b"], lambda case: joined[case].yes))

    def test_a_part_whose_quote_is_not_kept_is_yes_but_not_after_the_quote_rule(self):
        joined = scoring.join_parts(["a"], {"a": {"3": part(kept=False)}}, self.IDS)

        self.assertEqual((joined["a"].yes, joined["a"].after_quote), (True, False))


class EndTests(unittest.TestCase):
    ORDER = ["a", "b", "c", "d"]
    LABELS = {"a": False, "b": None, "c": True, "d": True}

    def classify(self, end, true_from=3):
        return scoring.classify_end(self.ORDER, self.LABELS, end, true_from)

    def test_an_end_at_a_case_labelled_not_done_is_early(self):
        self.assertEqual(self.classify("a"), scoring.EARLY)

    def test_an_end_at_an_unclear_case_or_the_first_done_case_is_on_time(self):
        self.assertEqual((self.classify("b"), self.classify("c")), (scoring.ON_TIME, scoring.ON_TIME))

    def test_an_end_after_the_first_done_case_is_late_by_the_narrations_between(self):
        self.assertEqual((self.classify("d"), scoring.classify_end(self.ORDER, {**self.LABELS, "b": True}, "d", 2)), ("late by 1 Narration", "late by 2 Narrations"))

    def test_no_end_is_missed_when_the_mark_has_a_true_from_and_right_no_when_it_has_none(self):
        self.assertEqual((self.classify(None), self.classify(None, None)), (scoring.MISSED, scoring.RIGHT_NO))

    def test_the_end_of_the_stored_run_is_the_first_case_at_or_after_its_done_at(self):
        group = [{"case_id": case, "owner_entry": entry} for case, entry in zip(self.ORDER, (1, 3, 4, 6))]

        self.assertEqual(objective_ends.stored_end(group, self.LABELS, 4, 3), ("c", scoring.ON_TIME))
        self.assertEqual(objective_ends.stored_end(group, self.LABELS, 5, 3), ("d", "late by 1 Narration"))
        self.assertEqual(objective_ends.stored_end(group, self.LABELS, 9, 3), (None, objective_ends.AFTER_THE_WINDOW))
        self.assertEqual(objective_ends.stored_end(group, self.LABELS, None, None), (None, scoring.RIGHT_NO))

    def test_the_cell_of_a_parts_version_gives_the_first_yes_of_each_part(self):
        group = [{"case_id": case, "owner_entry": entry} for case, entry in zip(self.ORDER, (1, 3, 4, 6))]
        joined = scoring.join_parts(self.ORDER, {"b": {"1": part()}, "c": {"2": part()}}, request.ending_ids(ENDINGS))
        answers = {case: scoring.ObjectiveAnswer(state.yes, state.after_quote, None, {"parts": state.parts}) for case, state in joined.items()}

        kind, cell = objective_ends.end_cell(group, self.LABELS, answers, 3)

        self.assertEqual(kind, scoring.ON_TIME)
        self.assertEqual(cell, "on time (Message 4); first yes of the parts, by Message: 1: 3, 2: 4, 3: –")

    def test_a_column_with_some_of_the_cases_gives_no_end(self):
        group = [{"case_id": case, "owner_entry": 1} for case in self.ORDER]

        self.assertEqual(objective_ends.end_cell(group, self.LABELS, {}, 3), (None, "not replayed"))


def row(case_id, text, row_id=None):
    return {"id": row_id or f"{case_id}|v|r1", "case_id": case_id, "version": "v", "repeat": 1, "text": text}


class ReadObjectiveAnswersTests(unittest.TestCase):
    def read(self, case, messages, text):
        output = row(case["case_id"], text)
        return scoring.read_objective_answers({case["case_id"]: case}, [output], {output["id"]: messages}, lambda case, row: None)[output["id"]]

    def test_a_quote_of_the_latest_message_is_kept_and_a_quote_of_the_player_input_is_not(self):
        case = objective_case(endings=None)
        messages = built("whole", case)
        kept = json.dumps({"objectives_done": [{"id": "1", "quote": "You run"}]})
        typed = json.dumps({"objectives_done": [{"id": "1", "quote": "I run."}]})

        self.assertEqual([self.read(case, messages, kept)["1"].after_quote, self.read(case, messages, typed)["1"].after_quote], [True, False])
        self.assertTrue(self.read(case, messages, typed)["1"].yes)

    def test_a_quote_of_the_narrator_history_is_kept_and_one_of_the_persona_is_not(self):
        case = objective_case(entry_id=4, endings=None)
        messages = built("whole", case)
        narrator = json.dumps({"objectives_done": [{"id": "1", "quote": "You run to the end."}]})
        persona = json.dumps({"objectives_done": [{"id": "1", "quote": "I run."}]})

        self.assertEqual(
            [self.read(case, messages, narrator)["1"].detail["quotes"][0]["place"], self.read(case, messages, persona)["1"].detail["quotes"][0]["place"]],
            ["Narrator entry", "Persona entry"],
        )

    def test_the_parts_answers_of_an_objective_are_joined_in_message_order(self):
        cases = {name: objective_case(entry_id=entry, case_id=name) for name, entry in (("c1", 3), ("c2", 4))}
        messages = {name: built("parts", case) for name, case in cases.items()}
        outputs = [
            row("c2", json.dumps({"objectives_done": [{"id": "2", "quote": "A bell rings."}, {"id": "1", "quote": "A bell rings."}]})),
            row("c1", json.dumps({"objectives_done": []})),
        ]
        for case in cases.values():
            case["pack"] = "/packs/one/trial-1"
        requests = {output["id"]: messages[output["case_id"]] for output in outputs}

        answers = scoring.read_objective_answers(cases, outputs, requests, lambda case, row: None)

        self.assertEqual([answers["c1|v|r1"]["1"].yes, answers["c2|v|r1"]["1"].yes], [False, True])
        self.assertEqual(answers["c2|v|r1"]["1"].detail["parts"]["1"]["first_yes"], "c2")

    def test_an_invalid_answer_is_no_yes_for_any_part(self):
        case = objective_case(endings=None)
        output = row("c001", "not json")

        answers = scoring.read_objective_answers({"c001": case}, [output], {output["id"]: built("whole", case)}, lambda case, row: "no_answer")

        self.assertFalse(answers[output["id"]]["1"].yes)


QUANTIFIER_QUESTION = (
    'Also add "objective_done" to your JSON answer. Set it to true only if what <DoneWhen> says '
    "has happened by the end of <LatestMessage>, and to false otherwise."
)


def quantifier_call(call_id, owner, sentence):
    system = f"{HEAD}{DATA}\n<Objective>\n  <DoneWhen>{sentence}</DoneWhen>\n</Objective>\n\n{QUANTIFIER_QUESTION}\n"
    return {"id": call_id, "kind": "quantifier", "error_message": None, "owner": owner, "system_prompt": system, "user_prompt": ""}


class CaseBuilderTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.folder = Path(directory.name) / "pack" / "trial-1"
        self.folder.mkdir(parents=True)
        objectives = [{"key": "the_run", "became_current": 1, "done_at": 4}]
        (self.folder / "objectives.json").write_text(json.dumps({"objectives": objectives}), encoding="utf-8")
        self.pack = make_pack()
        self.pack.folder = self.folder
        self.pack.calls += [quantifier_call(20, 3, SENTENCE), quantifier_call(21, 4, SENTENCE)]
        self.marks = [{"pack": str(self.folder), "done_when": SENTENCE, "true_from": 3, "unclear": [1]}]

    def test_the_and_set_has_one_case_for_each_narration_of_the_window(self):
        cases, windows = objective_cases.build_and_cases(self.marks, {SENTENCE: ENDINGS}, lambda folder: self.pack)

        self.assertEqual([case["owner_entry"] for case in cases], [3, 4, 6, 7])
        self.assertEqual([case["case_id"] for case in cases][:2], ["c001", "c002"])
        self.assertEqual(windows, [(str(self.folder), "the_run", 4)])
        self.assertEqual((cases[0]["objective_key"], cases[1]["endings"], cases[1]["quantifier"]["objectives"]), ("the_run", ENDINGS, {"1": SENTENCE}))
        self.assertEqual(cases[0]["messages"], objective_case(entry_id=3, case_id="x")["messages"])

    def test_the_window_stops_five_narrations_after_the_mark(self):
        self.pack.story += [entry for entry in ({"id": n, "message_type": "Narration", "text": f"t{n}"} for n in range(8, 14))]
        mark = objective_cases.mark_entry_of(3, [1])

        window = objective_cases.window_entries(self.pack, {"became_current": "start"}, mark)

        self.assertEqual([item["id"] for item in window], [1, 3, 4, 6, 7, 8, 9])

    def test_a_sentence_that_no_objective_asks_stops_and_names_the_pack(self):
        self.pack.calls = [call for call in self.pack.calls if call["kind"] != "quantifier"]

        with self.assertRaisesRegex(case_sets.CaseSetError, "0 Objectives ask"):
            objective_cases.build_and_cases(self.marks, {SENTENCE: ENDINGS}, lambda folder: self.pack)

    def test_the_early_set_keeps_the_ids_and_asks_the_sentence_and_cassie_is_free(self):
        stored = {"case_id": "c07", "owner_entry": 3, "max_tokens": 6144, "selection": {"why": "x"}, "quantifier": {"objectives": {"1": SENTENCE}}}

        [case] = objective_cases.build_early_cases([stored], lambda folder: self.pack, lambda case: self.folder)

        self.assertEqual((case["case_id"], case["selection"]), ("c07", {"why": "x"}))
        self.assertEqual(case["quantifier"]["objectives"], {"1": SENTENCE, "2": "Cassie is free."})
        self.assertEqual(request.parse_objective_request(case["messages"]).objectives, case["quantifier"]["objectives"])

    def test_the_parts_file_must_be_a_map_of_sentences_to_lists_of_lists_of_parts(self):
        path = self.folder / "parts.json"
        path.write_text(json.dumps({SENTENCE: ["not a list"]}), encoding="utf-8")

        with self.assertRaisesRegex(case_sets.CaseSetError, "non-empty list of non-empty lists"):
            objective_cases.read_parts(path)

        path.write_text(json.dumps({SENTENCE: ENDINGS}), encoding="utf-8")
        self.assertEqual(objective_cases.read_parts(path), {SENTENCE: ENDINGS})


class StoredSetTests(unittest.TestCase):
    """The three sets of ticket 24 in the repo: ``check_built`` passes on every case in each version."""

    def test_every_case_of_the_and_set_is_built_in_each_form(self):
        cases = case_sets.load_case_set("objective-pk-girl-and").cases

        self.assertEqual(len(cases), 291)
        for case in cases:
            for form in request.FORMS:
                versions.apply_version(versions.Version(form, form=form), case)

    def test_every_case_of_the_early_set_is_built_in_the_whole_form(self):
        cases = case_sets.load_case_set("objective-pk-girl-early").cases

        self.assertEqual(len(cases), 257)
        for case in cases:
            versions.apply_version(versions.BASE, case)
            self.assertEqual(list(case["quantifier"]["objectives"]), ["1", "2"])

    def test_every_case_of_the_full_story_set_is_built_with_the_shipped_preset(self):
        preset = versions.Version("shipped", preset=versions.load_preset("data/prompt_presets/quantifier/default.json"))
        cases = case_sets.load_case_set("quantifier-fresh-main-full-story").cases

        self.assertEqual(len(cases), 93)
        for case in cases:
            versions.apply_version(versions.BASE, case)
            versions.apply_version(preset, case)

    def test_the_labels_of_the_full_story_set_are_those_of_the_set_it_was_built_from(self):
        built_from = case_sets.load_case_set("quantifier-fresh-main")
        full_story_set = case_sets.load_case_set("quantifier-fresh-main-full-story")

        self.assertEqual(full_story_set.labels, built_from.labels)
        self.assertEqual([case["case_id"] for case in full_story_set.cases], [case["case_id"] for case in built_from.cases])


class CopyLabelsTests(unittest.TestCase):
    def test_the_labels_of_the_source_set_are_copied_once_and_not_over_labels_already_there(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        old_root = case_sets.CASES_ROOT
        case_sets.CASES_ROOT = Path(directory.name)
        self.addCleanup(setattr, case_sets, "CASES_ROOT", old_root)
        cases = [{"case_id": "c1", "kind": "objective", "messages": [{"role": "user", "content": "x"}]}]
        source = case_sets.CaseSetSource("d", "/somewhere", "abc", "known", "test")
        case_sets.write_case_set("one", "objective", source, cases)
        files.write_jsonl(Path(directory.name) / "one" / case_sets.LABELS_FILE, [{"case": "c1", "done": {"1": True}}])
        case_sets.freeze_labels("one")
        case_sets.write_case_set("two", "objective", source, cases)

        meta = case_sets.copy_labels(case_sets.load_case_set("one"), "two")

        self.assertEqual(meta["labels_copied_from"]["set"], "one")
        self.assertEqual(case_sets.freeze_labels("two")["labels_sha256"], case_sets.load_case_set("one").labels_sha256)
        with self.assertRaisesRegex(case_sets.CaseSetError, "has labels already"):
            case_sets.copy_labels(case_sets.load_case_set("one"), "two")


if __name__ == "__main__":
    unittest.main()
