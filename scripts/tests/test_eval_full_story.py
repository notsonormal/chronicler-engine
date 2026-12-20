"""Unit tests for scripts/eval/full_story.py and full_story_quantifier.py: the story the narrator saw at a Message,
and the Quantifier request rebuilt with it.

The pack is a ``SimpleNamespace`` with the fields of ``trial.load_pack``'s pack that the story part reads: ``calls``
(``id``, ``kind``, ``error_message``, ``parsed_response``, ``messages`` of ``role`` and ``text``) and ``story``.
"""

from __future__ import annotations

import sys
import types
import unittest
from pathlib import Path
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS / "eval"))

import full_story  # noqa: E402
import full_story_quantifier as fsq  # noqa: E402
import quantifier  # noqa: E402

RULES = "<global_rules>\nStay in the story.\n</global_rules>"
CARDS = "<Characters>Cards and lore.</Characters>"


def narrator_call(call_id, kind, response, history, last=None):
    """A narrator call: system message, first user message, ``history`` and a last user message (``<LastMessage>`` when ``last``)."""
    final = "Continue." if last is None else f"<LastMessage>\n{last}\n</LastMessage>"
    messages = [{"role": "system", "text": f"You are the narrator.\n\n{RULES}"}, {"role": "user", "text": CARDS}]
    messages += [{"role": role, "text": text} for role, text in history]
    messages.append({"role": "user", "text": final})
    return {"id": call_id, "kind": kind, "error_message": None, "parsed_response": response, "messages": messages}


def entry(entry_id, kind, text):
    return {"id": entry_id, "message_type": kind, "text": text}


def make_pack():
    story = [
        entry(1, "Narration", "The  hall is long."),
        entry(2, "Input", "I run."),
        entry(3, "Narration", "You run\nto the end."),
        entry(4, "Narration", "A bell rings."),
        entry(5, "Input", "I wait."),
        entry(6, "Narration", "Nothing happens."),
        entry(7, "Narration", "Nothing happens at all."),
    ]
    history = [("assistant", "The hall is long."), ("user", "I run.")]
    calls = [
        narrator_call(1, "narration", "The hall is long.", []),
        narrator_call(2, "narration", "You run to the end.", history[:1], last="I run."),
        narrator_call(3, "event-narration", "A bell rings.", [*history, ("assistant", "<LastMessage>\nYou run to the end.\n</LastMessage>")]),
        narrator_call(4, "narration", "Nothing happens.", history, last="I wait."),
        narrator_call(5, "narration", "Nothing happens at all.", history, last="I wait."),
        narrator_call(6, "narration", "A draught moves.", history, last="I wait again."),
    ]
    return types.SimpleNamespace(folder=Path("/packs/one/trial-1"), calls=calls, story=story)


class StoryAtTests(unittest.TestCase):
    def test_a_narration_gets_the_input_of_the_call_that_wrote_it(self):
        story = full_story.story_at(make_pack(), 3)

        self.assertEqual(
            (story.call_id, story.player_input, story.latest, story.global_rules),
            (2, "I run.", "You run\nto the end.", RULES),
        )
        self.assertEqual(
            list(story.messages),
            [{"role": "user", "content": CARDS}, {"role": "assistant", "content": "The hall is long."}],
        )

    def test_an_event_narration_has_no_input_and_loses_the_last_message_wrapper(self):
        story = full_story.story_at(make_pack(), 4)

        self.assertEqual((story.call_id, story.player_input), (3, None))
        self.assertEqual(story.messages[-1], {"role": "assistant", "content": "You run to the end."})

    def test_an_input_gets_the_story_of_the_narration_that_answers_it(self):
        story = full_story.story_at(make_pack(), 2)

        self.assertEqual((story.call_id, story.player_input, story.latest), (2, None, "I run."))

    def test_an_impersonated_input_is_matched_by_its_text_as_a_typed_one_is(self):
        pack = make_pack()
        pack.story.append(entry(8, "Input", "I wait again."))

        story = full_story.story_at(pack, 8)

        self.assertEqual((story.call_id, story.latest), (6, "I wait again."))

    def test_an_entry_with_no_matching_call_stops_and_names_the_pack_and_the_message(self):
        pack = make_pack()
        pack.calls = [call for call in pack.calls if call["id"] != 2]

        with self.assertRaisesRegex(full_story.StoryError, r"/packs/one/trial-1, Message 3: 0 calls"):
            full_story.story_at(pack, 3)

    def test_an_entry_with_two_matching_calls_stops(self):
        pack = make_pack()
        pack.calls.append(narrator_call(7, "narration", "Nothing happens.", [], last="I wait."))

        with self.assertRaisesRegex(full_story.StoryError, r"Message 6: 2 calls"):
            full_story.story_at(pack, 6)

    def test_a_narration_whose_call_holds_no_input_stops_and_does_not_guess_one(self):
        with self.assertRaisesRegex(full_story.StoryError, "no <LatestMessage>"):
            full_story.story_at(make_pack(), 1)

    def test_a_failed_call_gives_no_story(self):
        pack = make_pack()
        pack.calls[1]["error_message"] = "timeout"

        with self.assertRaisesRegex(full_story.StoryError, "0 calls"):
            full_story.story_at(pack, 3)

    def test_a_system_message_with_no_global_rules_block_stops(self):
        pack = make_pack()
        pack.calls[1]["messages"][0]["text"] = "You are the narrator."

        with self.assertRaisesRegex(full_story.StoryError, "GlobalRules"):
            full_story.story_at(pack, 3)


class NewNameStoryTests(unittest.TestCase):
    NEW_RULES = "<GlobalRules>\nStay in the story.\n</GlobalRules>"

    def new_pack(self):
        pack = make_pack()
        for call in pack.calls:
            call["messages"][0]["text"] = f"You are the narrator.\n\n{self.NEW_RULES}"
        for call in pack.calls:
            for message in call["messages"]:
                message["text"] = message["text"].replace("<LastMessage>", "<LatestMessage>").replace("</LastMessage>", "</LatestMessage>")
        return pack

    def test_a_new_name_story_reads_the_global_rules_latest_message_and_wrapper(self):
        story = full_story.story_at(self.new_pack(), 3)

        self.assertEqual((story.call_id, story.player_input, story.latest, story.global_rules), (2, "I run.", "You run\nto the end.", self.NEW_RULES))
        event = full_story.story_at(self.new_pack(), 4)
        self.assertEqual((event.call_id, event.player_input), (3, None))
        self.assertEqual(event.messages[-1], {"role": "assistant", "content": "You run to the end."})


class PackPathTests(unittest.TestCase):
    def test_a_path_under_the_home_of_another_machine_is_read_under_this_home(self):
        with mock.patch.object(Path, "home", return_value=Path("/home/me")):
            folder = full_story.local_pack_folder("/home/node/.local/share/evidence/packs/third-a/trial-1")

        self.assertEqual(folder, Path("/home/me/.local/share/evidence/packs/third-a/trial-1"))

    def test_a_case_without_a_pack_takes_the_source_that_ends_with_its_story(self):
        sources = "/home/node/e/packs/if-a/trial-1, /home/node/e/packs/third-a/trial-1"
        case = {"case_id": "c1", "story": "packs/third-a/trial-1"}

        with mock.patch.object(Path, "home", return_value=Path("/home/me")):
            folder = full_story.pack_folder_of_case(case, sources)

        self.assertEqual(folder, Path("/home/me/e/packs/third-a/trial-1"))

    def test_a_story_that_no_source_ends_with_stops(self):
        with self.assertRaisesRegex(full_story.StoryError, "0 sources"):
            full_story.pack_folder_of_case({"case_id": "c1", "story": "packs/x/trial-1"}, "/home/node/e/packs/if-a/trial-1")


DATA = '<available_character_ids>\n  <Character id="carla" name="Carla"/>\n</available_character_ids>\n\n<available_rooms>\n  <Room id="hall" name="Hall"/>\n</available_rooms>\n'
HEAD = "<role>\n    You are a scene quantifier.\n</role>\n\n"
ROOM = "<CurrentRoom>\n  <Name>Hall</Name>\n</CurrentRoom>"
PREVIOUS = '<PreviousCharactersPresent>\n  <Character id="carla" name="Carla">x</Character>\n</PreviousCharactersPresent>'


def stored_case(latest, **extra):
    user = (
        f"{ROOM}\n\n{PREVIOUS}\n\n<RecentHistory>\n  <Entry sender=\"Narrator\">Older.</Entry>\n</RecentHistory>\n\n"
        f"<LatestMessage>\n  {latest}\n</LatestMessage>\n\n"
        "Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.\n"
    )
    messages = [{"role": "system", "content": HEAD + DATA}, {"role": "user", "content": user}]
    return {"case_id": "c1", "kind": "quantifier", "messages": messages, "quantifier": {}, "max_tokens": 6144, **extra}


class FullStoryQuantifierTests(unittest.TestCase):
    def test_a_case_of_a_narration_is_rebuilt_with_the_story_and_the_input(self):
        built = fsq.build_full_story_case(stored_case("You run\nto the end.", owner_entry=3), make_pack())

        self.assertEqual(built["messages"][0], {"role": "system", "content": HEAD.rstrip("\n")})
        self.assertEqual(
            built["messages"][1:-1],
            [{"role": "user", "content": CARDS}, {"role": "assistant", "content": "The hall is long."}],
        )
        self.assertEqual(
            built["messages"][-1]["content"],
            DATA + "\n" + ROOM + "\n\n" + PREVIOUS + "\n\n<PlayerInput>\nI run.\n</PlayerInput>\n\n"
            "<LatestMessage>\n  You run\nto the end.\n</LatestMessage>\n\n" + fsq.CLOSING_LINE + "\n",
        )
        self.assertEqual(built["full_story"], {"entry": 3, "narrator_call": 2, "pack": "/packs/one/trial-1"})

    def test_a_case_of_an_input_has_no_player_input_block(self):
        built = fsq.build_full_story_case(stored_case("I run.", owner_entry=2), make_pack())

        self.assertNotIn("<PlayerInput>\n", built["messages"][-1]["content"])
        self.assertEqual(fsq.parse_full_story_user(built["messages"][-1]["content"]).player_input, None)

    def test_the_final_user_message_is_read_back_into_its_blocks(self):
        built = fsq.build_full_story_case(stored_case("You run\nto the end.", owner_entry=3), make_pack())

        parsed = fsq.parse_full_story_user(built["messages"][-1]["content"])

        self.assertEqual((parsed.data, parsed.room, parsed.previous, parsed.player_input), (DATA + "\n", ROOM, PREVIOUS, "I run."))

    def test_a_case_with_a_source_call_finds_its_entry_by_the_text_of_the_latest_message(self):
        pack = make_pack()
        pack.calls.append({"id": 90, "user_prompt": "<LatestMessage>\n  A bell\n  rings.\n</LatestMessage>"})
        pack.calls[-1].update({"kind": "quantifier", "error_message": None, "parsed_response": "", "messages": []})

        self.assertEqual(fsq.entry_of_case({"case_id": "c1", "source_call_id": 90}, pack), 4)

    def test_a_stored_request_that_is_not_the_shape_is_refused(self):
        case = stored_case("You run\nto the end.", owner_entry=3)
        case["messages"][-1]["content"] = "<LatestMessage>\n  x\n</LatestMessage>\n"

        with self.assertRaisesRegex(fsq.FullStoryShapeError, "today's Quantifier shape"):
            fsq.build_full_story_case(case, make_pack())

    def test_the_parser_of_the_quantifier_request_reads_the_data_block_at_the_start_of_the_user_message(self):
        built = fsq.build_full_story_case(stored_case("You run\nto the end.", owner_entry=3), make_pack())

        parsed = quantifier.parse_quantifier_request(built["messages"][0]["content"], built["messages"][-1]["content"])

        self.assertTrue(parsed.in_user_message)
        self.assertEqual(parsed.objectives, {})


if __name__ == "__main__":
    unittest.main()
