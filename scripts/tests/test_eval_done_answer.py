"""Unit tests for scripts/eval/done_answer.py: the reader of ``objectives_done`` and the place of
each quote, for a request of one user message (today's Quantifier) and for a request that holds the
story as messages (the ``objective`` kind and the full-story Quantifier).
"""

from __future__ import annotations

import json
import sys
import unittest
from pathlib import Path

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import done_answer  # noqa: E402

USER_TEXT = (
    "<RecentHistory>\n"
    '  <Entry sender="Narrator">The narrator said “Don’t move,” and the gate &amp; wall held.</Entry>\n'
    '  <Entry sender="Jake">Jake says he is ready.</Entry>\n'
    "</RecentHistory>\n\n"
    "<LatestMessage>\n  The dragon sleeps in the hall.\n</LatestMessage>"
)
TODAY = [{"role": "system", "content": "rules"}, {"role": "user", "content": USER_TEXT}]
STORY = [
    {"role": "system", "content": "rules"},
    {"role": "user", "content": "<CharacterCards>Carla keeps a silver key.</CharacterCards>"},
    {"role": "assistant", "content": "The gate creaked open and Ethan stepped through."},
    {"role": "user", "content": "I ask Ethan about the harbour."},
    {"role": "assistant", "content": "Ethan said the harbour was closed."},
    {
        "role": "user",
        "content": "<PlayerInput>\nI walk to the quay.\n</PlayerInput>\n\n"
        "<LatestMessage>\nThe dragon sleeps on the quay.\n</LatestMessage>\n\n<Objectives></Objectives>",
    },
]


def answer(quote, objective_id="1"):
    return json.dumps({"objectives_done": [{"id": objective_id, "quote": quote}]})


class DoneReaderTests(unittest.TestCase):
    def test_a_right_answer_reads_the_id_and_finds_the_quote_in_the_latest_message(self):
        reading = done_answer.read_done_answer(
            '{"characters_present": [], "objectives_done": [{"id": "1", "quote": "dragon sleeps"}]}', TODAY
        )

        item = reading.item_for("1")
        self.assertIsNotNone(item)
        self.assertEqual((item.quote, item.place), ("dragon sleeps", done_answer.QUOTE_LATEST_MESSAGE))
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
                self.assertEqual(done_answer.read_done_answer(text, TODAY).objectives, ())

    def test_an_id_as_a_number_is_compared_as_text(self):
        reading = done_answer.read_done_answer('{"objectives_done": [{"id": 1, "quote": "dragon sleeps"}]}', TODAY)

        self.assertEqual(reading.item_for("1").id, "1")

    def test_each_place_of_a_quote_in_one_user_message_is_named_and_quotes_are_normalized(self):
        cases = (
            ("THE   DRAGON SLEEPS", done_answer.QUOTE_LATEST_MESSAGE),
            ("don't move,” and the gate & wall held", done_answer.QUOTE_NARRATOR),
            ("Jake says he is ready.", done_answer.QUOTE_PERSONA),
            ("Cassie is free.", done_answer.QUOTE_NOWHERE),
            ("", done_answer.QUOTE_NOWHERE),
        )
        for quote, expected in cases:
            with self.subTest(quote=quote):
                reading = done_answer.read_done_answer(answer(quote), TODAY)

                self.assertEqual(reading.item_for("1").place, expected)

    def test_each_place_of_a_quote_in_a_request_that_holds_the_story_is_named(self):
        cases = (
            ("The dragon sleeps on the quay.", done_answer.QUOTE_LATEST_MESSAGE),
            ("The gate creaked open", done_answer.QUOTE_NARRATOR),
            ("Ethan said the harbour was closed.", done_answer.QUOTE_NARRATOR),
            ("I ask Ethan about the harbour.", done_answer.QUOTE_PERSONA),
            ("I walk to the quay.", done_answer.QUOTE_PLAYER_INPUT),
            ("Carla keeps a silver key.", done_answer.QUOTE_FIRST_MESSAGE),
            ("Cassie is free.", done_answer.QUOTE_NOWHERE),
        )
        for quote, expected in cases:
            with self.subTest(quote=quote):
                reading = done_answer.read_done_answer(answer(quote), STORY)

                self.assertEqual(reading.item_for("1").place, expected)

    def test_only_the_latest_message_and_the_narrator_keep_a_yes_after_the_quote_rule(self):
        self.assertEqual(
            done_answer.QUOTE_KEPT_PLACES, {done_answer.QUOTE_LATEST_MESSAGE, done_answer.QUOTE_NARRATOR}
        )

    def test_a_text_answer_is_no_json_and_no_yes(self):
        reading = done_answer.read_done_answer("yes, dragon sleeps", TODAY)

        self.assertEqual(reading.objectives, ())
        self.assertIsNotNone(reading.json_error)


if __name__ == "__main__":
    unittest.main()
