"""The story the narrator saw at a Message of a stored run: the one part that builds it.

``story_at(pack, entry_id)`` returns the ``FullStory`` of a story entry of a ``scripts/trial.py``
pack. The ``objective`` kind (``objective_request.py``) and the full-story Quantifier
(``full_story_quantifier.py``) both build their requests from it, so the story reaches them as
the narrator read it and is never copied twice.

The story is read from one call of the pack:

- A Narration or an event Narration: the call that wrote it. A call matches an entry when
  its answer and the entry's text are the same once the white space is joined. A Narration
  comes from a ``narration`` call and an event Narration from an ``event-narration`` call.
  The Input is the ``<LatestMessage>`` block of the call's last user message, and an event
  Narration has none.
- An Input, typed or impersonated: the ``narration`` call of the Narration that answers it,
  which is the one whose ``<LatestMessage>`` holds the Input's text.

Each renamed tag is read under either its old or its new name: ``<LastMessage>`` or
``<LatestMessage>``, and ``<global_rules>`` or ``<GlobalRules>``.

The ``FullStory`` holds the ``<GlobalRules>`` block of the call's system message, the first user
message (Character cards, lore, story memory), the history messages as stored, the player's
Input and the text of the entry. The history is the messages between the first and the last user
message; a ``<LatestMessage>`` wrapper on its last message (the Narration that fired a Trigger,
for an event Narration) is removed. The Input is the player's action for a Narration, and none
for an event Narration or an Input.

A call that failed gives no story. When no call or more than one call matches, ``story_at``
stops and names the pack and the Message, because a call picked by guessing would give a story
the narrator did not read.

A case set made on another machine names its packs under ``/home/node/``;
``local_pack_folder`` reads such a path under the home folder of this machine.
"""

from __future__ import annotations

import re
from dataclasses import dataclass
from pathlib import Path

from errors import EvalError

HOME_OF_ANOTHER_MACHINE = "/home/node/"
WRITING_KINDS = ("narration", "event-narration")
INPUT_TYPE = "Input"
GLOBAL_RULES_MARKER = re.compile(r"\n\n<(?:global_rules|GlobalRules)>\n")
GLOBAL_RULES_BLOCK = re.compile(
    r"<(?P<tag>global_rules|GlobalRules)>\n(?:(?!</?(?P=tag)>)[\s\S])*\n</(?P=tag)>"
)
LAST_MESSAGE_BLOCK = re.compile(
    r"<(?P<tag>LastMessage|LatestMessage)>\n(?P<text>[\s\S]*?)\n</(?P=tag)>"
)
LAST_MESSAGE_WRAPPER = re.compile(
    r"<(?P<tag>LastMessage|LatestMessage)>\n(?P<text>[\s\S]*)\n</(?P=tag)>"
)


class StoryError(EvalError):
    pass


@dataclass(frozen=True)
class FullStory:
    entry_id: int
    call_id: int
    global_rules: str
    messages: tuple
    player_input: str | None
    latest: str


def joined_white_space(text):
    return re.sub(r"\s+", " ", text or "").strip()


def local_pack_folder(path):
    text = str(path)
    if text.startswith(HOME_OF_ANOTHER_MACHINE):
        return Path.home() / text[len(HOME_OF_ANOTHER_MACHINE) :]
    return Path(text).expanduser()


def pack_folder_of_case(case, set_sources):
    """The pack of a case: the ``pack`` it names, else the source of its set that ends with its ``story``."""
    if case.get("pack"):
        return local_pack_folder(case["pack"])
    story = case.get("story")
    sources = [source.strip() for source in set_sources.split(",")]
    matching = [source for source in sources if story and source.rstrip("/").endswith("/" + story)]
    if len(matching) != 1:
        raise StoryError(f"case {case['case_id']}: {len(matching)} sources of its set end with its story {story!r}")
    return local_pack_folder(matching[0])


def last_message_of(call):
    """The text of ``<LatestMessage>`` (or ``<LastMessage>``) in the last user message of a narrator call, or None."""
    final = call["messages"][-1]["text"] if call["messages"] else ""
    found = LAST_MESSAGE_BLOCK.search(final)
    return found.group("text") if found else None


def global_rules_of(system_text):
    markers = list(GLOBAL_RULES_MARKER.finditer(system_text))
    at = markers[-1].start() if markers else -1
    block = system_text[at + 2 :] if at >= 0 else ""
    if not GLOBAL_RULES_BLOCK.fullmatch(block):
        raise StoryError("its system message does not end with a <GlobalRules> block")
    return block


def writing_calls_of(pack, entry):
    usable = [call for call in pack.calls if not call["error_message"]]
    text = joined_white_space(entry["text"])
    if entry["message_type"] == INPUT_TYPE:
        return [
            call
            for call in usable
            if call["kind"] == "narration"
            and last_message_of(call) is not None
            and joined_white_space(last_message_of(call)) == text
        ]
    return [
        call for call in usable if call["kind"] in WRITING_KINDS and joined_white_space(call["parsed_response"]) == text
    ]


def story_at(pack, entry_id):
    where = f"pack {pack.folder}, Message {entry_id}"
    entry = next((candidate for candidate in pack.story if candidate["id"] == entry_id), None)
    if entry is None:
        raise StoryError(f"{where}: the pack has no such story entry")
    calls = writing_calls_of(pack, entry)
    if len(calls) != 1:
        raise StoryError(f"{where}: {len(calls)} calls of the narrator match the entry, not one")
    [call] = calls
    system = next((message["text"] for message in call["messages"] if message["role"] == "system"), "")
    story_messages = [message for message in call["messages"] if message["role"] != "system"]
    if len(story_messages) < 2 or story_messages[0]["role"] != "user" or story_messages[-1]["role"] != "user":
        raise StoryError(f"{where}: call {call['id']} is not a system message, a user message, the history and a last user message")
    try:
        global_rules = global_rules_of(system)
    except StoryError as error:
        raise StoryError(f"{where}: call {call['id']}: {error}") from error
    history = [{"role": message["role"], "content": message["text"]} for message in story_messages[:-1]]
    wrapper = LAST_MESSAGE_WRAPPER.fullmatch(history[-1]["content"]) if len(history) > 1 else None
    if wrapper:
        history[-1] = {"role": history[-1]["role"], "content": wrapper.group("text")}
    player_input = None
    if entry["message_type"] != INPUT_TYPE and call["kind"] == "narration":
        player_input = last_message_of(call)
        if player_input is None:
            raise StoryError(f"{where}: call {call['id']} holds no <LatestMessage> with the player's Input")
    return FullStory(entry_id, call["id"], global_rules, tuple(history), player_input, entry["text"])
