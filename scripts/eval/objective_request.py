"""The request of the ``objective`` kind: the Objective call of decision 29 of ticket 21.

The Objective question goes in its own call, which reads the same story as the narrator
(``full_story.py``). The request is:

- a system message: ``INSTRUCTIONS``, a blank line, then the ``<GlobalRules>`` block of the
  narrator's system message (also read under its old name ``<global_rules>``);
- the narrator's first user message and history messages, as stored;
- a final user message: ``<PlayerInput>`` and a blank line (for a Narration only, not for an event
  Narration or an Input), ``<LatestMessage>`` with the newest message, ``<Objectives>`` and
  ``QUESTION``.

The answer is read by ``done_answer.py``.

An ``objective`` case keeps the sentences asked by Objective id in ``quantifier.objectives`` (the
field ``labels_from_marks`` reads), its pack and ``owner_entry``. A sentence that joins outcomes
keeps its ``endings`` too: a list of endings, each a list of parts, and the Objective ends when
every part of one ending is true. A version names the form of the question
(``versions.py``):

- ``whole``: one Objective, id ``1``, whose ``<DoneWhen>`` is the stored sentence (or the
  Objectives as stored, for a case that asks more than one);
- ``list``: one Objective, id ``1``, whose ``<DoneWhen>`` holds the endings as lists;
- ``parts``: one Objective for each part, with the ids ``1``, ``2``, ``3`` and so on in the order of
  the endings. ``ending_ids`` says which ids make each ending, and code joins the answers
  (``objective_scoring.py``).

Only the ``<Objectives>`` block differs between the forms. ``check_form_built`` checks that the
story messages are the stored ones and that the block holds what the form says.
"""

from __future__ import annotations

import re
from typing import NamedTuple

from errors import EvalError
from full_story import GLOBAL_RULES_BLOCK, GLOBAL_RULES_MARKER

WHOLE = "whole"
LIST = "list"
PARTS = "parts"
FORMS = (WHOLE, LIST, PARTS)
OBJECTIVE_KIND = "objective"

INSTRUCTIONS = """<Role>
    You read an interactive story and say which outcomes have happened in it.
</Role>

<Instructions>
    The messages before the last one are the story so far: the World, its Characters and lore, the story memory, and the history. In the history, the user messages are the player's actions and the assistant messages are the narrator's replies. The last message gives the player's newest action in <PlayerInput>, the newest Narration in <LatestMessage>, and the outcomes to judge in <Objectives>.

    An outcome has happened when the narration shows it as a fact by the end of <LatestMessage>. It can have happened in <LatestMessage> or earlier in the story. A sentence about a state, such as "Cassie is free", is true only when the state holds at the end of <LatestMessage>.

    What the player attempts is not an outcome until the narration shows that it worked. What a Character says, hopes, plans or guesses is not an outcome. Something that is planned, promised or still under way has not happened.
</Instructions>"""

QUESTION = """Answer with JSON only: {"objectives_done": [{"id": "1", "quote": "..."}]}. The list has one item for each Objective of <Objectives> that has happened by the end of <LatestMessage>. The quote is the sentence of the story that shows it happened, copied word for word. When no Objective has happened, the list is empty."""

ONE_ENDING_LIST = "Every item of this list has happened:"
MANY_ENDINGS_LIST = "Every item of one of these lists has happened."
FINAL_USER = re.compile(
    r"(?:<PlayerInput>\n(?P<input>[\s\S]*?)\n</PlayerInput>\n\n)?"
    r"<LatestMessage>\n(?P<latest>[\s\S]*?)\n</LatestMessage>\n\n"
    r"<Objectives>\n(?P<block>[\s\S]*?)</Objectives>\n\n"
    r"(?P<question>\S[\s\S]*)"
)
OBJECTIVE_ITEM = re.compile(
    r'  <Objective id="(?P<id>[^"]+)">\n'
    r"    <DoneWhen>(?P<sentence>[\s\S]*?)</DoneWhen>\n"
    r"  </Objective>\n"
)


class ObjectiveRequestError(EvalError):
    pass


class ObjectiveRequest(NamedTuple):
    system_head: str
    global_rules: str
    story_messages: tuple
    player_input: str | None
    latest: str
    objectives: dict
    question: str


def objectives_block(objectives):
    items = "".join(
        f'  <Objective id="{objective_id}">\n    <DoneWhen>{sentence}</DoneWhen>\n  </Objective>\n'
        for objective_id, sentence in objectives.items()
    )
    return f"<Objectives>\n{items}</Objectives>"


def player_input_block(player_input):
    """``<PlayerInput>`` and the blank line after it, or nothing when there is no Input to give."""
    return "" if player_input is None else f"<PlayerInput>\n{player_input}\n</PlayerInput>\n\n"


def final_user_message(player_input, latest, objectives):
    given = player_input_block(player_input)
    return f"{given}<LatestMessage>\n{latest}\n</LatestMessage>\n\n{objectives_block(objectives)}\n\n{QUESTION}"


def objective_messages(story, objectives):
    """The request of the Objective call for ``story`` (a ``FullStory``) that asks ``objectives`` (id to sentence)."""
    return [
        {"role": "system", "content": f"{INSTRUCTIONS}\n\n{story.global_rules}"},
        *[dict(message) for message in story.messages],
        {"role": "user", "content": final_user_message(story.player_input, story.latest, objectives)},
    ]


def parse_objective_request(messages):
    """Read a built request back; the question may differ, the rest must be the shape of ``objective_messages``."""
    if len(messages) < 3 or messages[0]["role"] != "system" or messages[-1]["role"] != "user":
        raise ObjectiveRequestError("its request is not a system message, the story and a last user message")
    system = messages[0]["content"]
    markers = list(GLOBAL_RULES_MARKER.finditer(system))
    at = markers[-1].start() if markers else -1
    rules = system[at + 2 :] if at >= 0 else ""
    if not GLOBAL_RULES_BLOCK.fullmatch(rules):
        raise ObjectiveRequestError("its system message does not end with a <GlobalRules> block")
    found = FINAL_USER.fullmatch(messages[-1]["content"])
    if not found:
        raise ObjectiveRequestError(
            "its last user message is not <PlayerInput> (optional), <LatestMessage>, <Objectives> and a question"
        )
    block = found.group("block")
    objectives, position = {}, 0
    for item in OBJECTIVE_ITEM.finditer(block):
        if item.start() != position:
            break
        position = item.end()
        if item.group("id") in objectives:
            raise ObjectiveRequestError(f"its <Objectives> block holds the id {item.group('id')} twice")
        objectives[item.group("id")] = item.group("sentence")
    if position != len(block) or not objectives:
        raise ObjectiveRequestError("its <Objectives> block holds something other than Objectives with a <DoneWhen>")
    return ObjectiveRequest(
        system[:at], rules, tuple(messages[1:-1]), found.group("input"), found.group("latest"), objectives, found.group("question")
    )


def replace_objectives(final_user, objectives):
    """The last user message with its ``<Objectives>`` block replaced, nothing else touched."""
    found = FINAL_USER.fullmatch(final_user)
    if not found:
        raise ObjectiveRequestError(
            "its last user message is not <PlayerInput> (optional), <LatestMessage>, <Objectives> and a question"
        )
    block = objectives_block(objectives)
    return final_user[: found.start("block") - len("<Objectives>\n")] + block + final_user[found.end("block") + len("</Objectives>") :]


def ending_ids(endings):
    """The ids of the parts of each ending: ``1``, ``2``, ``3`` and so on, through the endings in order."""
    ids, next_id = [], 1
    for ending in endings:
        ids.append([str(next_id + number) for number in range(len(ending))])
        next_id += len(ending)
    return ids


def parts_objectives(endings):
    return {
        part_id: part
        for ids, ending in zip(ending_ids(endings), endings)
        for part_id, part in zip(ids, ending)
    }


def list_sentence(endings):
    if len(endings) == 1:
        return "\n".join([ONE_ENDING_LIST, *[f"- {part}" for part in endings[0]]])
    lines = [MANY_ENDINGS_LIST]
    for number, ending in enumerate(endings, 1):
        lines += [f"List {number}:", *[f"- {part}" for part in ending]]
    return "\n".join(lines)


def objectives_for_form(case, form):
    stored = case["quantifier"]["objectives"]
    if form == WHOLE:
        return dict(stored)
    endings = case.get("endings")
    if not endings or list(stored) != ["1"]:
        raise ObjectiveRequestError(
            f"case {case['case_id']}: the {form} form needs one Objective, id 1, and the endings of its sentence"
        )
    return {"1": list_sentence(endings)} if form == LIST else parts_objectives(endings)
