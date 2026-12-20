"""The Quantifier request with the full story: the case set built from another Quantifier set.

Decision 30 of ticket 21 gives every call that reads the story the story the narrator saw. A
full-story Quantifier request is:

- a system message: the stored preset, everything before the data block;
- the narrator's first user message and history messages (``full_story.py``);
- a final user message: the stored data block (and its question, if any), a blank line, the
  stored ``<CurrentRoom>`` and ``<PreviousCharactersPresent>``, ``<PlayerInput>`` (only when
  ``<LatestMessage>`` holds a Narration), the stored ``<LatestMessage>`` and ``CLOSING_LINE``.
  ``<RecentHistory>`` goes: the history messages hold it.

``build_full_story_case`` rebuilds one stored case. A case of ``quantifier-pk-girl-done-early``
names its ``pack`` and ``owner_entry``. A case of ``quantifier-fresh-main`` names only its
``story`` and ``source_call_id``: its pack is the source of its set that ends with the story, and its
entry is the one whose text is the ``<LatestMessage>`` of the stored call. The new case keeps its id
and everything else of the stored one, and its ``quantifier`` map comes from the new request.
``parse_full_story_user`` reads the final user message back for ``check_built``.
"""

from __future__ import annotations

import re
from typing import NamedTuple

from errors import EvalError
from full_story import INPUT_TYPE, StoryError, joined_white_space, pack_folder_of_case, story_at
from objective_request import player_input_block
from quantifier import map_of_request, parse_quantifier_system

CLOSING_LINE = "Base your decision on what happens in <LatestMessage>, not on what the player attempted in <PlayerInput>."
USER_TAIL = re.compile(
    r"(?P<room><CurrentRoom>[\s\S]*?</CurrentRoom>)\n\n"
    r"(?:(?P<previous><PreviousCharactersPresent>[\s\S]*?</PreviousCharactersPresent>)\n\n)?"
    r"(?:<PlayerInput>\n(?P<player_input>[\s\S]*?)\n</PlayerInput>\n\n)?"
    r"(?P<latest><LatestMessage>[\s\S]*?</LatestMessage>)\n\n"
    + re.escape(CLOSING_LINE)
    + r"\n"
)
STORED_TAIL = re.compile(
    r"(?P<room><CurrentRoom>[\s\S]*?</CurrentRoom>)\n\n"
    r"(?:(?P<previous><PreviousCharactersPresent>[\s\S]*?</PreviousCharactersPresent>)\n\n)?"
    r"<RecentHistory>[\s\S]*?</RecentHistory>\n\n"
    r"(?P<latest><LatestMessage>[\s\S]*?</LatestMessage>)\n\n"
    r"Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>\.\n"
)
LATEST_TEXT = re.compile(r"<LatestMessage>\s*([\s\S]*?)\s*</LatestMessage>")


class FullStoryShapeError(EvalError):
    pass


class FullStoryUser(NamedTuple):
    data: str
    room: str
    previous: str | None
    player_input: str | None
    latest: str


def full_story_user_message(data, room, previous, player_input, latest):
    given_previous = "" if previous is None else f"{previous}\n\n"
    return f"{data}\n{room}\n\n{given_previous}{player_input_block(player_input)}{latest}\n\n{CLOSING_LINE}\n"


def parse_full_story_user(user_text):
    found = user_text.find("\n<CurrentRoom>\n")
    if found < 0 or not user_text[:found].endswith("\n"):
        raise FullStoryShapeError("its last user message is not a data block, a blank line and <CurrentRoom>")
    data, tail = user_text[:found], user_text[found + 1 :]
    matched = USER_TAIL.fullmatch(tail)
    if not matched:
        raise FullStoryShapeError(
            "its last user message does not go <CurrentRoom>, <PreviousCharactersPresent>, <PlayerInput> "
            f"(optional), <LatestMessage> and the line {CLOSING_LINE!r}"
        )
    return FullStoryUser(data + "\n", matched.group("room"), matched.group("previous"), matched.group("player_input"), matched.group("latest"))


def entry_of_case(case, pack):
    """The story entry a stored Quantifier case reads in ``<LatestMessage>``."""
    if type(case.get("owner_entry")) is int:
        return case["owner_entry"]
    call = next((candidate for candidate in pack.calls if candidate["id"] == case["source_call_id"]), None)
    if call is None:
        raise StoryError(f"case {case['case_id']}: pack {pack.folder} has no call {case['source_call_id']}")
    latest = LATEST_TEXT.search(call["user_prompt"])
    if not latest:
        raise StoryError(f"case {case['case_id']}: call {call['id']} has no <LatestMessage>")
    text = joined_white_space(latest.group(1))
    entries = [entry for entry in pack.story if joined_white_space(entry["text"]) == text]
    if len(entries) != 1:
        raise StoryError(f"case {case['case_id']}: pack {pack.folder}: {len(entries)} entries have the text of <LatestMessage>, not one")
    return entries[0]["id"]


def build_full_story_case(case, pack):
    """The stored Quantifier ``case`` with its request rebuilt from the story the narrator saw."""
    system, user = case["messages"][0], case["messages"][-1]
    if system["role"] != "system" or user["role"] != "user" or len(case["messages"]) != 2:
        raise FullStoryShapeError(f"case {case['case_id']}: its request is not one system message and one user message")
    stored = parse_quantifier_system(system["content"])
    tail = STORED_TAIL.fullmatch(user["content"])
    if not tail:
        raise FullStoryShapeError(f"case {case['case_id']}: its last user message is not today's Quantifier shape")
    entry_id = entry_of_case(case, pack)
    story = story_at(pack, entry_id)
    entry = next(candidate for candidate in pack.story if candidate["id"] == entry_id)
    player_input = None if entry["message_type"] == INPUT_TYPE else story.player_input
    if not stored.data.endswith("\n") or stored.data.endswith("\n\n"):
        raise FullStoryShapeError(f"case {case['case_id']}: its data block does not end with one new line")
    messages = [
        {"role": "system", "content": stored.head[:-2]},
        *[dict(message) for message in story.messages],
        {
            "role": "user",
            "content": full_story_user_message(
                stored.data, tail.group("room"), tail.group("previous"), player_input, tail.group("latest")
            ),
        },
    ]
    built = {key: value for key, value in case.items() if key not in ("messages", "quantifier")}
    built["messages"] = messages
    built["quantifier"] = map_of_request(messages[0]["content"], messages[-1]["content"])
    built["full_story"] = {"entry": entry_id, "narrator_call": story.call_id, "pack": str(pack.folder)}
    return built


def build_full_story_cases(cases, set_sources, load_pack):
    packs, built = {}, []
    for case in cases:
        folder = pack_folder_of_case(case, set_sources)
        if folder not in packs:
            packs[folder] = load_pack(folder)
        built.append(build_full_story_case(case, packs[folder]))
    return built
