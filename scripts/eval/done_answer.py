"""The reader of the Objective answer ``{"objectives_done": [{"id", "quote"}]}`` and the place of each quote.

Both kinds that ask the "done" question import it: the ``quantifier`` kind (the ``objectives_done``
question of the Quantifier request) and the ``objective`` kind (``objective_request.py``). The engine
does not read this answer yet.

``read_done_answer`` reads each item's id as text and finds its quote in the messages of the request
after straightening quotes, unescaping XML entities, joining whitespace and ignoring case. The place
of a quote is the first of these that holds it:

- ``LatestMessage``: the ``<LatestMessage>`` block of the last message;
- ``Narrator entry``: an assistant message of the history, or a ``Narrator`` entry of ``<RecentHistory>``;
- ``Persona entry``: a user message of the history, or another entry of ``<RecentHistory>``;
- ``PlayerInput``: the ``<PlayerInput>`` block of the last message;
- ``first user message``: the first user message, which holds the Character cards, the lore and the
  story memory;
- ``nowhere``.

The quote rule keeps a "yes" only when its quote is in ``LatestMessage`` or a ``Narrator entry``
(``QUOTE_KEPT_PLACES``): what the player typed, the cards and the lore do not show that an outcome
happened.
"""

from __future__ import annotations

import html
import json
import re
from typing import NamedTuple

from quantifier import JsonObject, ShapeError, engine_sanitized, fenced_json, json_object_in, refuse_constant

OBJECTIVES_DONE_FIELD = "objectives_done"
QUOTE_LATEST_MESSAGE = "LatestMessage"
QUOTE_NARRATOR = "Narrator entry"
QUOTE_PERSONA = "Persona entry"
QUOTE_PLAYER_INPUT = "PlayerInput"
QUOTE_FIRST_MESSAGE = "first user message"
QUOTE_NOWHERE = "nowhere"
QUOTE_KEPT_PLACES = frozenset({QUOTE_LATEST_MESSAGE, QUOTE_NARRATOR})
QUOTE_STRAIGHTENING = str.maketrans(
    {
        "\u2018": "'",
        "\u2019": "'",
        "\u201a": "'",
        "\u201b": "'",
        "\u2032": "'",
        "\u02bc": "'",
        "\u201c": '"',
        "\u201d": '"',
        "\u201e": '"',
        "\u201f": '"',
        "\u2033": '"',
    }
)
LATEST_MESSAGE_BLOCK = re.compile(r"<LatestMessage>\s*(.*?)\s*</LatestMessage>", re.S)
PLAYER_INPUT_BLOCK = re.compile(r"<PlayerInput>\s*(.*?)\s*</PlayerInput>", re.S)
RECENT_HISTORY_BLOCK = re.compile(r"<RecentHistory>(.*?)</RecentHistory>", re.S)
HISTORY_ENTRY = re.compile(r'<Entry sender="([^"]*)">(.*?)</Entry>', re.S)


class DoneObjective(NamedTuple):
    id: str
    quote: str | None
    place: str

    def as_dict(self):
        return self._asdict()


class DoneReading(NamedTuple):
    objectives: tuple
    json_error: str | None

    def item_for(self, objective_id):
        return next((item for item in self.objectives if item.id == objective_id), None)

    def as_dict(self):
        return {"objectives": [item.as_dict() for item in self.objectives], "json_error": self.json_error}


def normalize_for_quote(text):
    """Straighten quotes, unescape the engine's XML entities, join whitespace and ignore case."""
    straightened = html.unescape(text).translate(QUOTE_STRAIGHTENING)
    return " ".join(straightened.split()).lower()


class QuoteSources(NamedTuple):
    latest: str
    narrator: tuple
    persona: tuple
    player_input: str
    first_message: str


def final_message_of(messages):
    story = [message for message in messages if message.get("role") != "system"]
    return story, (story[-1]["content"] if story else "")


def quote_sources(messages):
    story, final = final_message_of(messages)
    before = story[:-1]
    first_message = before[0]["content"] if before else ""
    history = before[1:]
    latest = LATEST_MESSAGE_BLOCK.search(final)
    player_input = PLAYER_INPUT_BLOCK.search(final)
    recent = RECENT_HISTORY_BLOCK.search(final)
    narrator = [message["content"] for message in history if message["role"] == "assistant"]
    persona = [message["content"] for message in history if message["role"] == "user"]
    if recent:
        for sender, text in HISTORY_ENTRY.findall(recent.group(1)):
            if sender == "Narrator":
                narrator.append(text)
            elif sender != "System":
                persona.append(text)
    return QuoteSources(
        latest.group(1) if latest else "",
        tuple(narrator),
        tuple(persona),
        player_input.group(1) if player_input else "",
        first_message,
    )


def locate_quote(quote, messages):
    if not isinstance(quote, str):
        return QUOTE_NOWHERE
    needle = normalize_for_quote(quote)
    if not needle:
        return QUOTE_NOWHERE
    sources = quote_sources(messages or [])
    if needle in normalize_for_quote(sources.latest):
        return QUOTE_LATEST_MESSAGE
    if any(needle in normalize_for_quote(entry) for entry in sources.narrator):
        return QUOTE_NARRATOR
    if any(needle in normalize_for_quote(entry) for entry in sources.persona):
        return QUOTE_PERSONA
    if needle in normalize_for_quote(sources.player_input):
        return QUOTE_PLAYER_INPUT
    if needle in normalize_for_quote(sources.first_message):
        return QUOTE_FIRST_MESSAGE
    return QUOTE_NOWHERE

def parse_json_value(text):
    last_error = ""
    for shape in (text, fenced_json(text), json_object_in(text)):
        if shape is None:
            continue
        try:
            parsed = json.loads(shape, object_pairs_hook=JsonObject, parse_constant=refuse_constant)
        except (ValueError, ShapeError) as error:
            last_error = str(error)
            continue
        if isinstance(parsed, (JsonObject, list)):
            return parsed, None
        last_error = "invalid type, expected a JSON object or list"
    return None, last_error


def objective_id_text(value):
    if isinstance(value, str):
        return value
    if isinstance(value, bool):
        return None
    if isinstance(value, (int, float)):
        return json.dumps(value)
    return None


def objectives_done_items(parsed):
    if not isinstance(parsed, JsonObject):
        return []
    values = [value for key, value in parsed if key == OBJECTIVES_DONE_FIELD]
    if len(values) != 1:
        return []
    value = values[0]
    if not isinstance(value, list) or isinstance(value, JsonObject):
        return []
    return value


def read_done_answer(text, messages):
    """Read the ``objectives_done`` list and locate each quote in the messages of the request.

    The engine does not read this answer yet.
    """
    trimmed = engine_sanitized(text or "")
    parsed, json_error = parse_json_value(trimmed)
    if parsed is None:
        return DoneReading((), json_error)
    objectives = []
    for raw in objectives_done_items(parsed):
        if not isinstance(raw, JsonObject):
            continue
        ids = [value for key, value in raw if key == "id"]
        if len(ids) != 1:
            continue
        objective_id = objective_id_text(ids[0])
        if objective_id is None:
            continue
        quotes = [value for key, value in raw if key == "quote"]
        quote = quotes[0] if len(quotes) == 1 and isinstance(quotes[0], str) else None
        objectives.append(DoneObjective(objective_id, quote, locate_quote(quote, messages)))
    return DoneReading(tuple(objectives), None)
