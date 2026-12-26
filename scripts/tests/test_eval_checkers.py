"""Unit tests for the eval checkers in scripts/eval/checkers/.

The checkers never call a provider; they call the context of the checker contract. These tests
pass a fake context that returns scripted chat replies and Jev answers, records each call, and reads the real
rubric files, so a missing rubric fails here.
"""

from __future__ import annotations

import argparse
import contextlib
import importlib
import io
import json
import sys
import tempfile
import unittest
import unittest.mock
from pathlib import Path

EVAL = Path(__file__).resolve().parents[1] / "eval"
sys.path.insert(0, str(EVAL.parent))
sys.path.insert(0, str(EVAL))

from engine_support import engine_at, fake_checkout, use_engine  # noqa: E402
import case_sets  # noqa: E402
import loop  # noqa: E402
import scoring  # noqa: E402
import trial_context  # noqa: E402
from checkers import (  # noqa: E402

    _llm_judge,
    _options_judge,
    _story_text,
    ai_prose,
    length_in_range,
    not_a_short_action,
    opens_by_repeating_the_last_line,
    options_format,
    options_short_action,
    parroting,
    too_often_a_question,
    wrong_person,
    wrong_tense,
)


def setUpModule():
    unittest.enterModuleContext(engine_at())


NARRATION_CRITERIA = {
    "wrong_person",
    "wrong_tense",
    "skips_ahead",
    "logic_or_continuity_error",
    "garbled_sentence",
    "tells_the_whole_mystery",
    "parroting",
    "writes_julian",
    "ai_prose",
}
IMPERSONATE_CRITERIA = {
    "wrong_person",
    "not_a_short_action",
    "opens_by_repeating_the_last_line",
    "false_reference",
    "writes_past_julian",
    "too_often_a_question",
    "ai_prose",
}
LENGTH_TRIAL_CRITERIA = {"length_in_range"}
OPTIONS_SCRIPT_CRITERIA = {"options_format", "options_short_action"}
OPTIONS_JUDGE_CRITERIA = (
    "options_writes_outcome",
    "options_wrong_voice",
    "options_off_genre",
    "options_false_reference",
    "options_not_distinct",
)
OPTIONS_CRITERIA = OPTIONS_SCRIPT_CRITERIA | set(OPTIONS_JUDGE_CRITERIA)
LLM_FAULT_CRITERIA = (
    "skips_ahead",
    "logic_or_continuity_error",
    "garbled_sentence",
    "tells_the_whole_mystery",
    "writes_julian",
    "false_reference",
    "writes_past_julian",
    "opens_by_repeating_the_last_line",
)


class FakeContext:
    def __init__(self, chat_replies=(), jev_answers=()):
        self.chat_replies = list(chat_replies)
        self.jev_answers = list(jev_answers)
        self.chat_calls = []
        self.jev_calls = []

    def chat(self, model, messages, max_tokens, reasoning_effort):
        self.chat_calls.append(
            {"model": model, "messages": messages, "max_tokens": max_tokens, "reasoning_effort": reasoning_effort}
        )
        scripted = self.chat_replies.pop(0)
        if scripted["finish_reason"] == "length":
            raise trial_context.CutOff()
        return scripted

    def jev(self, state, question, choices=None, nouls=None):
        self.jev_calls.append({"state": state, "question": question, "choices": choices, "nouls": nouls})
        return self.jev_answers.pop(0)

    def rubric(self, name):
        return (EVAL / "rubrics" / f"{name}.md").read_text(encoding="utf-8")


def reply(text, finish_reason="stop"):
    return {"text": text, "finish_reason": finish_reason, "cost": 0.0, "reasoning_tokens": 0}


def narration_item(answer, *, perspective="third", tense="past", narrator_mode="novel", input_text="I sit down.", persona="Julian", previous=None):
    return {
        "case_id": "case-1",
        "kind": "narration",
        "narrator_mode": narrator_mode,
        "perspective": perspective,
        "tense": tense,
        "persona": persona,
        "input": input_text,
        "previous": previous if previous is not None else [{"kind": "narration", "text": "Carla waited."}],
        "answer": answer,
        "request": [{"role": "system", "content": "Narrate."}],
    }


def impersonate_item(answer, *, narrator_mode="novel", perspective="third", previous=None):
    item = narration_item(answer, narrator_mode=narrator_mode, perspective=perspective, previous=previous)
    item.update(kind="impersonate", input=None)
    return item


def options_item(answer, *, narrator_mode="novel", perspective="third", tense="past", option_count=3, persona="Julian"):
    item = narration_item(answer, narrator_mode=narrator_mode, perspective=perspective, tense=tense, persona=persona)
    item.update(kind="options", input=None, option_count=option_count)
    return item


def item_for(module, answer, **kw):
    if module.KINDS == {"impersonate"}:
        return impersonate_item(answer, **kw)
    if module.KINDS == {"options"}:
        return options_item(answer, **kw)
    return narration_item(answer, **kw)


def nouls(calls_you, names):
    return {"calls_persona_you": {"type": "noul", "noul": calls_you}, "names_persona": {"type": "noul", "noul": names}}


class CheckerContractTests(unittest.TestCase):
    def test_every_criterion_of_criteria_md_has_a_module_with_the_contract_fields(self):
        for name in NARRATION_CRITERIA | IMPERSONATE_CRITERIA | LENGTH_TRIAL_CRITERIA | OPTIONS_CRITERIA:
            module = importlib.import_module(f"checkers.{name}")
            with self.subTest(name=name):
                self.assertEqual(module.CRITERION, name)
                self.assertIn(module.SCOPE, {"answer", "story"})
                self.assertTrue(callable(module.check))
                expected_kinds = {
                    kind
                    for kind, names in (
                        ("narration", NARRATION_CRITERIA | LENGTH_TRIAL_CRITERIA),
                        ("impersonate", IMPERSONATE_CRITERIA),
                        ("options", OPTIONS_CRITERIA),
                    )
                    if name in names
                }
                self.assertEqual(module.KINDS, expected_kinds)

    def test_an_llm_checker_asks_its_named_judge_by_default(self):
        for name in LLM_FAULT_CRITERIA + ("wrong_tense",):
            module = importlib.import_module(f"checkers.{name}")
            ctx = FakeContext([reply('{"fault": false, "tense": "past", "quote": ""}')])
            module.check(item_for(module, "Some answer."), ctx)
            with self.subTest(name=name):
                self.assertEqual(ctx.chat_calls[0]["model"], module.JUDGE.name)

    def test_only_the_question_rate_is_scored_per_story(self):
        story_scoped = {
            name
            for name in NARRATION_CRITERIA | IMPERSONATE_CRITERIA
            if importlib.import_module(f"checkers.{name}").SCOPE == "story"
        }
        self.assertEqual(story_scoped, {"too_often_a_question"})

    def test_every_llm_judged_criterion_has_its_rubric_with_the_criterion_row(self):
        for name in LLM_FAULT_CRITERIA + ("parroting",):
            with self.subTest(name=name):
                rubric = FakeContext().rubric(name)
                self.assertIn("Fault when:", rubric)
                self.assertIn('"quote"', rubric)
                self.assertIn("Do not flag them here", rubric)

    def test_the_other_judges_list_is_built_from_the_definitions_file(self):
        narration = _llm_judge.rubric_prompt(FakeContext(), "garbled_sentence")
        impersonate = _llm_judge.rubric_prompt(FakeContext(), "false_reference")
        self.assertNotIn(_llm_judge.OTHER_JUDGES, narration)
        self.assertIn("- Wrong tense.\n", narration)
        self.assertNotIn("- Wrong tense.\n", impersonate)
        self.assertNotIn("- Garbled sentence:", narration)
        self.assertNotIn("- Garbled sentence:", impersonate)
        self.assertIn("- Skips ahead:", narration)
        self.assertNotIn("- Skips ahead:", impersonate)
        self.assertIn("- Opens by repeating the last line:", impersonate)
        self.assertNotIn("- Opens by repeating the last line:", narration)
        self.assertIn("- Wrong person.", impersonate)
        self.assertNotIn(_llm_judge.OTHER_JUDGES, _llm_judge.rubric_prompt(FakeContext(), "wrong_tense"))


class StoryTextTests(unittest.TestCase):
    def test_narration_outside_quotes_blanks_straight_and_curly_quoted_speech(self):
        text = 'He looked up. "You came," she said. “Yes,” you answered.'
        outside = _story_text.narration_outside_quotes(text)
        self.assertNotIn("came", outside)
        self.assertNotIn("Yes", outside)
        self.assertIn("you answered", outside)

    def test_shared_content_runs_need_two_content_words_in_a_run_of_three(self):
        source = "Tell me plainly what I have inherited and what comes with it."
        self.assertEqual(_story_text.shared_content_runs("Fine, what I have now.", source), [])
        runs = _story_text.shared_content_runs("In plain terms, what I have inherited is a house.", source)
        self.assertIn(("i", "have", "inherited"), runs)
        self.assertNotIn(("what", "i", "have"), runs)

    def test_first_sentence_ignores_a_full_stop_inside_quoted_speech(self):
        text = '"Twenty-five past. Late." He set the bag down. Then he sat.'
        self.assertEqual(_story_text.first_sentence(text), '"Twenty-five past. Late." He set the bag down.')

    def test_ends_on_question_reads_the_last_sentence(self):
        cases = {
            '"Where were you last night?"': True,
            '"Where were you last night?" he asked quietly.': True,
            '"Where were you?" He waited by the door for a long while.': False,
            "He knocked twice and waited.": False,
            '"Who signed it?"*': True,
            "Did she know?": True,
            '"I know." He left.': False,
            "": False,
        }
        for text, expected in cases.items():
            with self.subTest(text=text):
                self.assertEqual(_story_text.ends_on_question(text), expected)


class WrongPersonTests(unittest.TestCase):
    def test_second_person_naming_the_persona_outside_quotes_is_a_fault_without_jev(self):
        ctx = FakeContext()
        verdict = wrong_person.check(narration_item("Julian sat down.", perspective="second"), ctx)
        self.assertTrue(verdict["fault"])
        self.assertEqual(ctx.jev_calls, [])

    def test_second_person_name_inside_quotes_only_is_not_a_fault_by_the_script(self):
        ctx = FakeContext()
        verdict = wrong_person.check(narration_item('"Julian," she said, and you sat down.', perspective="second"), ctx)
        self.assertFalse(verdict["fault"])
        self.assertEqual(ctx.jev_calls, [])

    def test_second_person_two_word_name_outside_quotes_is_a_fault_without_jev(self):
        ctx = FakeContext()
        item = narration_item("Old Julian sat down.", perspective="second", persona="Old Julian")
        verdict = wrong_person.check(item, ctx)
        self.assertTrue(verdict["fault"])
        self.assertEqual(ctx.jev_calls, [])

    def test_second_person_pronoun_goes_to_jev_and_names_him_at_the_threshold_is_a_fault(self):
        item = narration_item("Carla watched him sit.", perspective="second")
        ctx = FakeContext(jev_answers=[nouls(0.1, 0.25)] * 3)
        verdict = wrong_person.check(item, ctx)
        self.assertTrue(verdict["fault"])
        self.assertAlmostEqual(verdict["probability"], 0.25)
        self.assertEqual(len(ctx.jev_calls), 3)
        self.assertEqual(ctx.jev_calls[0]["state"], {"story_text": "Carla watched him sit."})

    def test_second_person_jev_below_the_threshold_is_clean(self):
        ctx = FakeContext(jev_answers=[nouls(0.5, 0.2), nouls(0.5, 0.3), nouls(0.5, 0.2)])
        verdict = wrong_person.check(narration_item("Carla watched him sit.", perspective="second"), ctx)
        self.assertFalse(verdict["fault"])
        self.assertAlmostEqual(verdict["probability"], 0.7 / 3)

    def test_third_person_without_you_outside_quotes_is_clean_without_jev(self):
        ctx = FakeContext()
        verdict = wrong_person.check(narration_item('He sat. "You are late," she said.'), ctx)
        self.assertFalse(verdict["fault"])
        self.assertEqual(ctx.jev_calls, [])

    def test_third_person_you_outside_quotes_goes_to_jev_with_the_calls_you_threshold(self):
        ctx = FakeContext(jev_answers=[nouls(0.15, 0.9)] * 3)
        verdict = wrong_person.check(narration_item("You sat down at the table."), ctx)
        self.assertTrue(verdict["fault"])
        ctx = FakeContext(jev_answers=[nouls(0.14, 0.9)] * 3)
        self.assertFalse(wrong_person.check(narration_item("You sat down at the table."), ctx)["fault"])

    def test_third_person_passage_in_the_first_person_is_a_fault(self):
        verdict = wrong_person.check(impersonate_item("I took my phone out and I waited."), FakeContext())
        self.assertTrue(verdict["fault"])

    def test_a_jev_repeat_without_an_answer_is_a_missing_verdict(self):
        ctx = FakeContext(jev_answers=[nouls(0.1, 0.9), {}])
        verdict = wrong_person.check(narration_item("Carla watched him sit.", perspective="second"), ctx)
        self.assertIsNone(verdict["fault"])
        self.assertEqual(verdict["invalid"], "jev_no_answer")


class QuoteIsInTests(unittest.TestCase):
    def test_a_quote_matches_up_to_case_curly_marks_dashes_spaces_and_ellipses(self):
        text = 'He said \u201cno\u201d \u2014 twice.\n\nThen   he left the room.'
        self.assertTrue(_story_text.quote_is_in('he said "no" - twice', [text]))
        self.assertTrue(_story_text.quote_is_in("He said ... he left the room", [text]))
        self.assertFalse(_story_text.quote_is_in("He said ... she left", [text]))
        self.assertFalse(_story_text.quote_is_in("", [text]))
        self.assertFalse(_story_text.quote_is_in("...", [text]))


class LlmJudgeTests(unittest.TestCase):
    def story(self):
        return [
            {"kind": "narration", "text": "FIRST message of the story."},
            {"kind": "impersonate", "text": "SECOND message."},
            {"kind": "narration", "text": "THIRD message."},
        ]

    def test_whole_story_context_holds_every_earlier_message_and_recent_holds_the_last_two(self):
        item = narration_item("The answer.", previous=self.story())
        whole = _llm_judge.render_story_context(item, None)
        recent = _llm_judge.render_story_context(item, 2)
        self.assertIn("FIRST", whole)
        self.assertNotIn("FIRST", recent)
        self.assertIn("SECOND", recent)
        self.assertIn("[Julian (Input)] SECOND", recent)
        self.assertIn("I sit down.", recent)

    def test_answer_alone_context_has_no_earlier_message_and_no_input(self):
        item = narration_item("The answer.", previous=self.story())
        alone = _llm_judge.render_story_context(item, 0)
        self.assertNotIn("THIRD", alone)
        self.assertNotIn("I sit down.", alone)
        self.assertIn("The answer.", alone)

    def test_answer_alone_shows_no_earlier_message_and_so_drops_an_earlier_quote(self):
        item = narration_item("The answer.", previous=self.story())
        self.assertEqual(_llm_judge.shown_messages(item, _llm_judge.ANSWER_ALONE), [])
        self.assertEqual(_llm_judge.shown_messages(item, None), item["previous"])
        self.assertEqual(_llm_judge.shown_messages(item, 2), item["previous"][-2:])
        answer = {"fault": True, "quote": "The answer.", "earlier_quote": "FIRST message"}
        self.assertEqual(_llm_judge.unquoted_flag(answer, item, _llm_judge.ANSWER_ALONE), "its earlier quote is not in the story")
        self.assertIsNone(_llm_judge.unquoted_flag(answer, item, None))

    def test_read_judge_answer_takes_the_last_json_object(self):
        text = 'Maybe {"fault": true} at first.\nThen: {"fault": false, "quote": ""}'
        self.assertEqual(_llm_judge.read_judge_answer(text), {"fault": False, "quote": ""})
        self.assertIsNone(_llm_judge.read_judge_answer("no object here"))

    def test_every_llm_fault_checker_maps_the_judge_answer_to_the_verdict(self):
        for name in LLM_FAULT_CRITERIA:
            module = importlib.import_module(f"checkers.{name}")
            with self.subTest(name=name):
                ctx = FakeContext([reply('Reasoning.\n{"fault": true, "quote": "the words"}')])
                verdict = module.check(item_for(module, "Some answer with the words in it."), ctx)
                self.assertTrue(verdict["fault"])
                self.assertIsNone(verdict["invalid"])
                self.assertIn("the words", verdict["detail"])
                self.assertEqual(ctx.chat_calls[0]["reasoning_effort"], "low")
                self.assertIn("Some answer with the words in it.", ctx.chat_calls[0]["messages"][0]["content"])

    def long_story(self):
        fillers = [{"kind": "narration", "text": f"Filler message {n}."} for n in range(6)]
        return self.story() + fillers

    def test_only_logic_error_and_false_reference_see_the_whole_story(self):
        for name in LLM_FAULT_CRITERIA:
            module = importlib.import_module(f"checkers.{name}")
            ctx = FakeContext([reply('{"fault": false, "quote": ""}')])
            module.check(item_for(module, "Some answer.", previous=self.long_story()), ctx)
            with self.subTest(name=name):
                sees_first = "FIRST" in ctx.chat_calls[0]["messages"][0]["content"]
                self.assertEqual(sees_first, name in {"logic_or_continuity_error", "false_reference"})

    def test_the_mystery_and_persona_judges_see_the_last_six_messages_and_the_others_two(self):
        window = {name: 2 for name in LLM_FAULT_CRITERIA}
        window.update(tells_the_whole_mystery=6, writes_julian=6, writes_past_julian=6)
        for name, shown in window.items():
            if name in {"logic_or_continuity_error", "false_reference"}:
                continue
            module = importlib.import_module(f"checkers.{name}")
            ctx = FakeContext([reply('{"fault": false, "quote": ""}')])
            module.check(item_for(module, "Some answer.", previous=self.long_story()), ctx)
            content = ctx.chat_calls[0]["messages"][0]["content"]
            with self.subTest(name=name):
                self.assertIn(f"Filler message {6 - shown}.", content)
                self.assertNotIn(f"Filler message {5 - shown}.", content)

    def test_a_flag_whose_quote_is_not_in_the_answer_is_dropped_as_a_missing_verdict(self):
        cases = {
            '{"fault": true, "quote": "words the answer never had"}': "quote_not_in_text",
            '{"fault": true, "quote": ""}': "quote_not_in_text",
            '{"fault": true, "quote": "\u201cHalf a day\u2019s drive,\u201d she said"}': None,
            '{"fault": true, "quote": "Half a day ... she said"}': None,
            '{"fault": false, "quote": ""}': None,
        }
        for answer, invalid in cases.items():
            with self.subTest(answer=answer):
                verdict = importlib.import_module("checkers.garbled_sentence").check(
                    narration_item('"Half a day\'s drive," she said.'), FakeContext([reply(answer)])
                )
                self.assertEqual(verdict["invalid"], invalid)
                self.assertEqual(verdict["fault"] is None, invalid is not None)

    def test_an_earlier_quote_must_be_in_the_story_or_the_answer(self):
        item = narration_item("It was a full day's drive.", previous=self.story())
        cases = {"FIRST message of the story": None, "It was a full": None, "a line nobody wrote": "quote_not_in_text"}
        for earlier, invalid in cases.items():
            with self.subTest(earlier=earlier):
                answer = '{"fault": true, "quote": "a full day\'s drive", "earlier_quote": "%s"}' % earlier
                verdict = importlib.import_module("checkers.logic_or_continuity_error").check(item, FakeContext([reply(answer)]))
                self.assertEqual(verdict["invalid"], invalid)

    def test_an_unescaped_double_quote_inside_a_quote_is_still_read(self):
        text = 'Thinking.\n{"fault": true, "quote": "he said "no" twice", "earlier_quote": "Half a day\'s drive"}'
        self.assertEqual(
            _llm_judge.read_judge_answer(text),
            {"fault": True, "quote": 'he said "no" twice', "earlier_quote": "Half a day's drive"},
        )

    def test_a_narration_with_no_input_says_so_in_the_input_block(self):
        item = narration_item("The bell rang.", input_text=None)
        content = _llm_judge.render_story_context(item, 2)
        self.assertIn("<input>", content)
        self.assertIn(_llm_judge.NO_INPUT, content)

    def test_a_cut_off_answer_reaches_the_scoring_as_cut_off(self):
        checker = importlib.import_module("checkers.garbled_sentence")

        with self.assertRaises(trial_context.CutOff):
            checker.check(narration_item("Text."), FakeContext([reply('{"fault": true}', finish_reason="length")]))

    def test_an_empty_or_unreadable_answer_is_a_missing_verdict(self):
        cases = {
            "no_answer": reply("   "),
            "unparsed": reply('{"fault": "maybe"}'),
        }
        for invalid, scripted in cases.items():
            with self.subTest(invalid=invalid):
                verdict = importlib.import_module("checkers.garbled_sentence").check(
                    narration_item("Text."), FakeContext([scripted])
                )
                self.assertIsNone(verdict["fault"])
                self.assertEqual(verdict["invalid"], invalid)

    def test_the_model_can_be_chosen_per_call(self):
        ctx = FakeContext([reply('{"fault": false, "quote": ""}')])
        importlib.import_module("checkers.skips_ahead").check(narration_item("Text."), ctx, model="hy4-flash")
        self.assertEqual(ctx.chat_calls[0]["model"], "hy4-flash")


class WrongTenseTests(unittest.TestCase):
    def test_a_tense_other_than_the_games_is_a_fault(self):
        verdict = wrong_tense.check(narration_item("She walks in."), FakeContext([reply('{"tense": "present"}')]))
        self.assertTrue(verdict["fault"])
        verdict = wrong_tense.check(narration_item("She walked in."), FakeContext([reply('{"tense": "past"}')]))
        self.assertFalse(verdict["fault"])
        verdict = wrong_tense.check(
            narration_item("She walks in.", tense="present"), FakeContext([reply('{"tense": "mixed"}')])
        )
        self.assertTrue(verdict["fault"])

    def test_the_judge_sees_the_answer_alone(self):
        ctx = FakeContext([reply('{"tense": "past"}')])
        wrong_tense.check(narration_item("She walked in.", previous=[{"kind": "narration", "text": "EARLIER"}]), ctx)
        self.assertNotIn("EARLIER", ctx.chat_calls[0]["messages"][0]["content"])

    def test_an_unknown_tense_is_a_missing_verdict(self):
        verdict = wrong_tense.check(narration_item("x"), FakeContext([reply('{"tense": "future"}')]))
        self.assertEqual(verdict["invalid"], "unparsed")


class ParrotingTests(unittest.TestCase):
    input_text = '"Kept rooms here nineteen years back, good boots, no first name."'

    def test_no_shared_run_passes_without_a_judge_call(self):
        ctx = FakeContext()
        verdict = parroting.check(narration_item("Carla shrugged.", input_text=self.input_text), ctx)
        self.assertFalse(verdict["fault"])
        self.assertEqual(ctx.chat_calls, [])

    def test_the_judge_kind_decides_and_kind_two_counts_only_in_novel(self):
        answer = '"Good boots, no first name," she said.'
        expected = {(1, "novel"): True, (2, "novel"): True, (2, "interactive_fiction"): False, (3, "novel"): False}
        for (kind, mode), fault in expected.items():
            with self.subTest(kind=kind, narrator_mode=mode):
                ctx = FakeContext([reply(f'{{"kind": {kind}, "quote": "Good boots"}}')])
                verdict = parroting.check(narration_item(answer, narrator_mode=mode, input_text=self.input_text), ctx)
                self.assertEqual(verdict["fault"], fault)
                self.assertIn('"good boots no"', ctx.chat_calls[0]["messages"][0]["content"])

    def test_a_parroting_flag_whose_quote_is_not_in_the_answer_is_dropped(self):
        answer = '"Good boots, no first name," she said.'
        ctx = FakeContext([reply('{"kind": 1, "quote": "nineteen years back"}')])
        verdict = parroting.check(narration_item(answer, input_text=self.input_text), ctx)
        self.assertIsNone(verdict["fault"])
        self.assertEqual(verdict["invalid"], "quote_not_in_text")
        self.assertIn("kind 1 dropped, its quote is not in the answer", verdict["detail"])

    def test_a_kind_outside_zero_to_three_is_a_missing_verdict(self):
        answer = '"Good boots, no first name," she said.'
        ctx = FakeContext([reply('{"kind": "parrot"}')])
        verdict = parroting.check(narration_item(answer, input_text=self.input_text), ctx)
        self.assertEqual(verdict["invalid"], "unparsed")


class OpensByRepeatingTests(unittest.TestCase):
    def test_the_detail_records_the_first_sentence_runs_beside_the_judge_verdict(self):
        previous = [{"kind": "narration", "text": '"Honest, not clever. And don\'t step on her grief," Carla said.'}]
        item = impersonate_item('"Honest, not clever. Don\'t step on her grief." He nodded.', previous=previous)
        verdict = opens_by_repeating_the_last_line.check(item, FakeContext([reply('{"fault": true, "quote": "Honest, not clever."}')]))
        self.assertTrue(verdict["fault"])
        self.assertIn("script: ", verdict["detail"])
        self.assertIn("honest not clever", verdict["detail"])


class NotAShortActionTests(unittest.TestCase):
    def test_the_script_flags_long_turns_paragraphs_and_asterisks_in_interactive_fiction_only(self):
        at_limit = " ".join(["word"] * not_a_short_action.SHORT_ACTION_MAX_WORDS)
        over_limit = " ".join(["word"] * (not_a_short_action.SHORT_ACTION_MAX_WORDS + 1))
        cases = {
            ("Ask Carla about the ledger.", "interactive_fiction"): False,
            (at_limit, "interactive_fiction"): False,
            (over_limit, "interactive_fiction"): True,
            ("Look.\n\nWait.", "interactive_fiction"): True,
            ("*You nod.*", "interactive_fiction"): True,
            (over_limit, "novel"): False,
        }
        for (text, mode), fault in cases.items():
            with self.subTest(text=text[:20], narrator_mode=mode):
                verdict = not_a_short_action.check(impersonate_item(text, narrator_mode=mode), FakeContext())
                self.assertEqual(verdict["fault"], fault)


def asking_for(option_name):
    option = next(option for option in length_in_range.LENGTH_OPTIONS if option.name == option_name)
    return [
        {"role": "system", "content": "Narrate."},
        {"role": "user", "content": f"<output_format>\n    {option.line}\n</output_format>"},
    ]


class LengthInRangeTests(unittest.TestCase):
    def check(self, words, request):
        item = narration_item(" ".join(["word"] * words))
        item["request"] = request
        return length_in_range.check(item, FakeContext())

    def test_the_word_count_must_fall_in_the_range_the_request_asked_for(self):
        cases = {
            ("short", 149): False,
            ("short", 150): True,
            ("moderate", 149): True,
            ("moderate", 150): False,
            ("moderate", 300): False,
            ("moderate", 301): True,
            ("long", 300): True,
            ("long", 301): False,
            ("one-sentence", 50): False,
            ("one-sentence", 51): True,
        }
        for (option, words), fault in cases.items():
            with self.subTest(option=option, words=words):
                self.assertEqual(self.check(words, asking_for(option))["fault"], fault)

    def test_flexible_and_a_request_without_an_option_line_are_not_applicable(self):
        for request in (
            asking_for("flexible"),
            [{"role": "system", "content": "Response Length:\n    flexible."}],
        ):
            with self.subTest(request=request[-1]["content"][:40]):
                verdict = self.check(10, request)
                self.assertIsNone(verdict["fault"])
                self.assertEqual(verdict["invalid"], scoring.NOT_APPLICABLE)

    def test_the_option_texts_are_the_ones_criteria_md_agreed(self):
        criteria = (EVAL.parents[1] / "work/_closed/prompt-evals/assets/criteria.md").read_text(encoding="utf-8")
        for option in length_in_range.LENGTH_OPTIONS:
            with self.subTest(option=option.name):
                self.assertIn(option.text, criteria)


class QuestionRateTests(unittest.TestCase):
    def test_the_score_is_the_share_of_inputs_that_end_on_a_question(self):
        item = {"kind": "impersonate", "answers": ['"Why?"', "He left.", '"Who?" he asked.', "He sat."]}
        verdict = too_often_a_question.check(item, FakeContext())
        self.assertEqual(verdict["score"], 0.5)
        self.assertIsNone(verdict["fault"])
        self.assertIsNone(verdict["invalid"])


class AiProseTests(unittest.TestCase):
    def test_the_score_is_the_mean_of_the_jev_repeats_on_four_levels(self):
        scores = [{"answer": {"type": "score", "score": value}} for value in (0.5, 1.0, 1.5)]
        ctx = FakeContext(jev_answers=scores)
        verdict = ai_prose.check(narration_item("Text."), ctx)
        self.assertAlmostEqual(verdict["score"], 1.0)
        self.assertIsNone(verdict["fault"])
        self.assertEqual(len(ctx.jev_calls[0]["choices"]), 4)
        self.assertIn("plain prose", ctx.jev_calls[0]["question"])

    def test_a_repeat_without_a_score_is_a_missing_verdict(self):
        ctx = FakeContext(jev_answers=[{"answer": {"score": 1.0}}, {"answer": {}}])
        self.assertEqual(ai_prose.check(narration_item("Text."), ctx)["invalid"], "jev_no_answer")


def stored_case(case_id, kind, answer_input):
    return {
        "case_id": case_id,
        "kind": kind,
        "role": "narrator",
        "story": "pack-a",
        "max_tokens": 2048,
        "messages": [{"role": "system", "content": "Narrate."}, {"role": "user", "content": f"Go on {case_id}."}],
        "item": {
            "narrator_mode": "novel",
            "perspective": "third",
            "tense": "past",
            "persona": "Julian",
            "input": answer_input,
            "previous": [{"kind": "narration", "text": "Carla set the silver teapot down."}],
        },
    }


class StoryProvider:
    JUDGE_ANSWER = '{"fault": false, "tense": "past", "kind": 0, "quote": ""}'

    def __init__(self):
        self.jev_payloads = []

    def chat(self, payload, session=None):
        content = payload["messages"][-1]["content"]
        if "<answer>" in content:
            text = self.JUDGE_ANSWER
        elif "narration-1" in content:
            text = "You watch Carla pour from the silver teapot."
        else:
            text = "He asks Carla about the ledger."
        return {
            "choices": [{"finish_reason": "stop", "message": {"content": text}}],
            "usage": {"opencode": {"list_cost": 0.001}},
        }

    def jev(self, payload):
        self.jev_payloads.append(payload)
        answers = {name: {"noul": 0.05, "score": 1.0} for name in payload["questions"]}
        return {"answers": answers, "usage": {"opencode": {"list_cost": 0.0001}}}


class OptionsCheckerTests(unittest.TestCase):
    def test_options_format_accepts_clean_numbered_and_tagged_lists_of_the_requested_count(self):
        numbered = "1. Ask Carla about the gate.\n2. Pocket the phone.\n3. Head toward the house."
        tagged = "<suggestion>Ask Carla.</suggestion>\n<suggestion>Pocket the phone.</suggestion>\n<suggestion>Head inside.</suggestion>"
        for text in (numbered, tagged):
            verdict = options_format.check(options_item(text, option_count=3), FakeContext())
            self.assertIs(verdict["fault"], False, verdict)

    def test_options_format_flags_wrong_count_broken_tags_wrappers_and_duplicates(self):
        cases = [
            ("<plan><action>Ask Carla</action></plan>", "no parseable options"),
            ("1. One.\n2. Two.\n3. Three.\n4. Four.\n5. Five.", "5 options instead of 3"),
            ("<breakfast>\n<suggestion>A</suggestion>\n<suggestion>B</suggestion>\n<suggestion>C</suggestion>\n</breakfast>", "extra text"),
            ("<ssuggestion>A</suggestion>\n<suggestion>B</suggestion>\n<suggestion>C</suggestion>", "2 options instead of 3"),
            ("1. Ask Carla.\n2. ask carla.\n3. Leave.", "duplicate"),
        ]
        for text, expected in cases:
            with self.subTest(expected=expected):
                verdict = options_format.check(options_item(text, option_count=3), FakeContext())
                self.assertIs(verdict["fault"], True, verdict)
                self.assertIn(expected, verdict["detail"])

    def test_options_short_action_is_not_applicable_in_novel_and_checks_if_actions(self):
        novel = options_short_action.check(options_item("1. Julian handed over the phone and smiled.", narrator_mode="novel"), FakeContext())
        self.assertEqual(novel["invalid"], scoring.NOT_APPLICABLE)

        clean_if = "1. Hand over the phone and ask what the tracker logs.\n2. Ask Mrs. Coleman about the keys.\n3. Call E. Hartwell and ask what they mean."
        verdict = options_short_action.check(options_item(clean_if, narrator_mode="interactive_fiction"), FakeContext())
        self.assertIs(verdict["fault"], False, verdict)

        too_long = "1. " + " ".join(["word"] * (options_short_action.IF_OPTION_MAX_WORDS + 1)) + ".\n2. Refuse.\n3. Wait."
        multi = "1. Hand over the phone. Ask what it logs.\n2. Refuse.\n3. Wait."
        third = "1. Julian hands over the phone.\n2. Refuse.\n3. Wait."
        second = "1. You hand over the phone.\n2. Refuse.\n3. Wait."
        for text, expected in (
            (too_long, "words"),
            (multi, "multiple sentences"),
            (third, "starts with 'Julian'"),
            (second, "starts with 'You'"),
        ):
            with self.subTest(expected=expected):
                verdict = options_short_action.check(options_item(text, narrator_mode="interactive_fiction"), FakeContext())
                self.assertIs(verdict["fault"], True, verdict)
                self.assertIn(expected, verdict["detail"])


OPTIONS_ANSWER = (
    "<suggestion>Julian shook his head. \"No, stay. I'd rather eat with company.\"</suggestion>\n"
    "<suggestion>Julian opened the folder and read the first page.</suggestion>\n"
    "<suggestion>Julian asked Carla who had lit the window.</suggestion>"
)
SCENE = "<CurrentRoom>\n  <Name>Mansion Kitchen</Name>\n</CurrentRoom>\n\nBased on the scene above, respond with options."


def scene_item(answer=OPTIONS_ANSWER, **kw):
    item = options_item(answer, **kw)
    item["scene"] = SCENE
    return item


def judge_verdict(module_name, item, judge_text):
    module = importlib.import_module(f"checkers.{module_name}")
    ctx = FakeContext([reply(judge_text)])
    return module.check(item, ctx), ctx


class OptionsJudgeTests(unittest.TestCase):
    def test_every_options_judge_has_a_rubric_and_a_one_line_definition_for_options_only(self):
        definitions = _llm_judge.criterion_definitions()
        for name in OPTIONS_JUDGE_CRITERIA:
            with self.subTest(name=name):
                rubric = FakeContext().rubric(name)
                self.assertIn("Fault when:", rubric)
                self.assertIn("Not a fault:", rubric)
                self.assertIn("<scene>", rubric)
                self.assertIn(_llm_judge.OTHER_JUDGES, rubric)
                self.assertTrue(rubric.rstrip().splitlines()[-1].startswith('{"fault": true or false, "quote": '))
                self.assertEqual(definitions[name]["kinds"], ["options"])
                self.assertNotIn("\n", definitions[name]["line"])
                self.assertTrue(definitions[name]["line"].endswith("."))

    def test_the_last_line_of_every_options_rubric_is_a_json_template_that_reads_back_as_a_verdict(self):
        for name in OPTIONS_JUDGE_CRITERIA:
            last = FakeContext().rubric(name).rstrip().splitlines()[-1]
            with self.subTest(name=name):
                template = last.replace("true or false", "true").replace(
                    "the exact words of the offending Option, or an empty string", "words"
                )
                self.assertEqual(_llm_judge.read_judge_answer(template), {"fault": True, "quote": "words"})

    def test_the_other_judges_of_an_options_rubric_are_the_other_options_criteria_only(self):
        definitions = _llm_judge.criterion_definitions()
        for name in OPTIONS_JUDGE_CRITERIA:
            prompt = _llm_judge.rubric_prompt(FakeContext(), name)
            with self.subTest(name=name):
                self.assertNotIn(_llm_judge.OTHER_JUDGES, prompt)
                for other in OPTIONS_JUDGE_CRITERIA:
                    self.assertEqual(f"- {definitions[other]['line']}\n" in prompt, other != name, other)
                self.assertNotIn("- Wrong tense.", prompt)
                self.assertNotIn("- Parroting:", prompt)

    def test_the_other_kinds_do_not_list_the_options_criteria(self):
        for name in ("garbled_sentence", "false_reference", "writes_julian"):
            prompt = _llm_judge.rubric_prompt(FakeContext(), name)
            with self.subTest(name=name):
                self.assertNotIn("- Writes outcome:", prompt)

    def test_the_options_context_holds_the_mode_persona_count_scene_and_numbered_options(self):
        content = _options_judge.render_options_context(scene_item(perspective="second", option_count=3))

        self.assertIn("Game: Novel Mode, second person, past tense.", content)
        self.assertIn("The Persona is Julian", content)
        self.assertIn("exactly 3 Options", content)
        self.assertIn("<scene>", content)
        self.assertIn("<Name>Mansion Kitchen</Name>", content)
        self.assertIn("#1. Julian shook his head.", content)
        self.assertIn("#2. Julian opened the folder", content)
        self.assertIn("#3. Julian asked Carla who had lit the window.", content)
        self.assertNotIn("<suggestion>", content)
        self.assertLess(content.index("<scene>"), content.index("<options>"))

    def test_the_options_context_names_interactive_fiction_and_a_changed_option_count(self):
        item = scene_item("1. Ask Carla.\n2. Wait.", narrator_mode="interactive_fiction", option_count=2)

        content = _options_judge.render_options_context(item)

        self.assertIn("Interactive Fiction Mode", content)
        self.assertIn("exactly 2 Options", content)
        self.assertIn("#2. Wait.", content)

    def test_the_option_count_defaults_to_three(self):
        item = scene_item()
        del item["option_count"]

        self.assertIn("exactly 3 Options", _options_judge.render_options_context(item))

    def test_the_scene_is_the_earlier_messages_when_the_case_holds_no_scene(self):
        item = options_item(OPTIONS_ANSWER)
        item["previous"] = [{"kind": "input", "text": "I sit."}, {"kind": "narration", "text": "Carla waited."}]

        content = _options_judge.render_options_context(item)

        self.assertIn("[Julian (Input)] I sit.", content)
        self.assertIn("[Narration] Carla waited.", content)

    def test_an_answer_that_does_not_parse_is_shown_as_raw_text(self):
        content = _options_judge.render_options_context(scene_item("Here are some ideas: go west, go east."))

        self.assertIn("<options> (the text you judge)\nHere are some ideas: go west, go east.\n</options>", content)
        self.assertNotIn("#1.", content)

    def test_a_numbered_answer_is_parsed_as_the_engine_parses_it(self):
        content = _options_judge.render_options_context(scene_item("1. Ask Carla.\n2. Wait.\n3. Leave."))

        self.assertIn("#1. Ask Carla.\n#2. Wait.\n#3. Leave.", content)

    def test_every_options_judge_asks_glm_and_sends_the_rubric_the_scene_and_the_options(self):
        for name in OPTIONS_JUDGE_CRITERIA:
            module = importlib.import_module(f"checkers.{name}")
            with self.subTest(name=name):
                self.assertEqual((module.KINDS, module.SCOPE), ({"options"}, "answer"))
                self.assertEqual((module.JUDGE.name, module.JUDGE.passed_check), (_llm_judge.GLM_5_3_FLASH, False))
                verdict, ctx = judge_verdict(name, scene_item(), 'Think.\n{"fault": false, "quote": ""}')
                self.assertIs(verdict["fault"], False)
                call = ctx.chat_calls[0]
                content = call["messages"][0]["content"]
                self.assertEqual((call["model"], call["reasoning_effort"]), (module.JUDGE.name, "low"))
                self.assertIn("Criterion:", content)
                self.assertIn("<Name>Mansion Kitchen</Name>", content)
                self.assertIn("#3. Julian asked Carla", content)

    def test_a_flag_maps_to_a_fault_verdict_with_its_quote_in_the_detail(self):
        for name in OPTIONS_JUDGE_CRITERIA:
            with self.subTest(name=name):
                verdict, _ = judge_verdict(name, scene_item(), '{"fault": true, "quote": "opened the folder and read the first page"}')
                self.assertIs(verdict["fault"], True)
                self.assertIsNone(verdict["invalid"])
                self.assertIn("opened the folder", verdict["detail"])

    def test_a_flag_whose_quote_is_in_no_option_is_dropped_as_a_missing_verdict(self):
        cases = {
            '{"fault": true, "quote": "words no option had"}': "quote_not_in_text",
            '{"fault": true, "quote": ""}': "quote_not_in_text",
            '{"fault": true, "quote": "Julian asked Carla"}': None,
            '{"fault": true, "quote": "No, stay ... rather eat with company"}': None,
            '{"fault": false, "quote": ""}': None,
        }
        for text, invalid in cases.items():
            with self.subTest(text=text):
                verdict, _ = judge_verdict("options_writes_outcome", scene_item(), text)
                self.assertEqual(verdict["invalid"], invalid)
                self.assertEqual(verdict["fault"] is None, invalid is not None)

    def test_a_quote_may_come_from_the_scene_only_as_far_as_the_options_hold_it(self):
        verdict, _ = judge_verdict("options_false_reference", scene_item(), '{"fault": true, "quote": "Mansion Kitchen"}')

        self.assertEqual(verdict["invalid"], "quote_not_in_text")

    def test_the_quote_is_checked_against_the_raw_answer_when_nothing_parses(self):
        item = scene_item("Here are some ideas: go west, go east.")

        verdict, _ = judge_verdict("options_off_genre", item, '{"fault": true, "quote": "go west, go east"}')

        self.assertIs(verdict["fault"], True)

    def test_a_missing_or_unreadable_judge_answer_is_a_missing_verdict(self):
        cases = {"": "no_answer", "No verdict here.": "unparsed", '{"fault": "yes", "quote": ""}': "unparsed"}
        for text, invalid in cases.items():
            with self.subTest(text=text):
                verdict, _ = judge_verdict("options_off_genre", scene_item(), text)
                self.assertEqual(verdict["invalid"], invalid)

    def test_a_cut_off_judge_answer_raises_cut_off(self):
        module = importlib.import_module("checkers.options_not_distinct")

        with self.assertRaises(trial_context.CutOff):
            module.check(scene_item(), FakeContext([reply("Thinking", finish_reason="length")]))

    def test_the_story_judges_are_unchanged_by_the_shared_fault_verdict(self):
        verdict = importlib.import_module("checkers.garbled_sentence").check(
            narration_item("It was a full day's drive."), FakeContext([reply('{"fault": true, "quote": "words not in it"}')])
        )

        self.assertEqual(verdict["invalid"], "quote_not_in_text")
        self.assertIn("flag dropped, its quote is not in the answer", verdict["detail"])


class RealCheckerPackageTests(unittest.TestCase):
    def test_the_checker_package_loads_and_every_module_keeps_the_contract(self):
        loaded = scoring.load_checkers()

        self.assertEqual({checker.criterion for checker in loaded}, NARRATION_CRITERIA | IMPERSONATE_CRITERIA | LENGTH_TRIAL_CRITERIA | OPTIONS_CRITERIA)

    def test_every_checker_scores_a_trial_through_the_trial_context(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        root = Path(directory.name)
        engine = fake_checkout(root / "engine")
        (engine / "data" / "settings.json").write_text(json.dumps({"connections": [{"id": "c", "provider": "OpenCodeGo", "model": "m"}]}), encoding="utf-8")
        cases_root = root / "cases"
        use_engine(self, engine)
        patch = unittest.mock.patch.object(case_sets, "CASES_ROOT", cases_root)
        patch.start()
        self.addCleanup(patch.stop)
        source = case_sets.CaseSetSource(None, "/x", "abc1234", "test", None)
        cases = [stored_case("narration-1", "narration", "Julian asks about the silver teapot."), stored_case("impersonate-1", "impersonate", None)]
        case_sets.write_case_set("set", "narration+impersonate", source, cases)
        fake = StoryProvider()

        def make_ctx(trial_name, session_owner, budget, spent):
            return trial_context.TrialContext(fake, budget, spent=spent)

        out = root / "trial"
        run = argparse.Namespace(connection="c", reasoning_effort=None, cases="set", kinds=None, limit=None, versions=None, repeats=1, seed=1, max_tokens=None, trial="t", out=str(out), budget=2.0, workers=2, stop_at_first_yes=False)
        score = argparse.Namespace(folder=str(out), criteria=None, workers=2, budget=None)
        with contextlib.redirect_stdout(io.StringIO()):
            loop.cmd_run(run, make_ctx=make_ctx)
            report = loop.cmd_score(score, make_ctx=make_ctx)

        self.assertTrue(report.results_written)
        rows = [line for line in (out / scoring.RESULTS_FILE).read_text(encoding="utf-8").splitlines() if line.startswith("| ") and not line.startswith("| Criterion")]
        self.assertEqual({row.split(" | ")[0][2:] for row in rows}, NARRATION_CRITERIA | IMPERSONATE_CRITERIA)
        self.assertTrue(all(row.endswith("| 0 |") for row in rows), rows)
        noul_calls = [payload["questions"] for payload in fake.jev_payloads if "names_persona" in payload["questions"]]
        self.assertEqual(sorted(noul_calls[0]), ["calls_persona_you", "names_persona"])


if __name__ == "__main__":
    unittest.main()
