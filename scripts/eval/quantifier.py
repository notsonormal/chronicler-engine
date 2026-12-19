"""The Quantifier answer reader in Python, and the Quantifier criteria of the eval loop.

``read_answer`` follows the engine's path for an answer. First ``engine_sanitized`` copies
the line trimming of ``ModelWorkarounds::clean_answer`` of
``src/adapters/driven/llm/model_workarounds.rs``, which the model adapter runs on every answer:
the leading spaces of each line go. It leaves out the line-break tags that ``clean_answer``
also takes out, because no fixture answer holds one. Then ``read_answer`` copies ``read_answer`` of
``src/application/agents/quantifier/utils/parser.rs``: the JSON shapes first (the whole
answer, a ```` ```json ```` fence, then the text from the first ``{`` to the last ``}``),
then a scan of the text for known Character ids. A reading with no Character found by
the scan is the one ``read_room_report`` refuses.

The JSON shapes read as serde reads the engine's structs. These rules were read from the
serde derive and checked by the Rust test ``the_engine_reads_each_fixture_answer_as_the_fixture_says``
in ``parser_tests.rs``:

- an object field that the struct does not know is ignored, repeated or nested alike;
  a known field given twice is an error, and ``npcs_in_room`` counts as
  ``characters_present``;
- a struct also reads from a list of its fields in order. The answer struct defaults its
  missing fields, so ``[]`` reads; the movement struct does not, so a movement list of 0
  or 1 items is an error;
- ``objective_done`` reads true only for the JSON value ``true``. Any other value, of any
  type, reads false and is no error, so a bad answer to that question never costs the
  Characters or the movement.

``scripts/tests/fixtures/eval/quantifier_answers_issue73.jsonl`` holds answers with the
reading the engine gives each one. ``test_eval_quantifier.py`` and the Rust test read the
same fixture, so the copy stays matched to the engine. The JSON error text is serde's in
the fixture; the copy matches only whether there is one.

The criteria score a reading against a frozen label with issue 73's rule
(``score.py`` of ``issue-73/quantifier/`` in the evidence folder), with the Room lookup of
the engine (``added_rooms.rs``): a destination names the Room of the request's list whose
id it is, else whose name or id it spells the same (``name_key``). A destination that names a Room other
than the current one is a move to it, one that names the current Room, a blank one and no
destination are a stay, and any other destination is a move off the map. A label marked
ambiguous accepts each reading it lists. An invalid answer counts as wrong, as issue 73
counted it, so the shares stay comparable with its tables.

The quantifier system grammar accepts the data block under the old and the new tag names,
with nothing after it, today's Objective block and question, or the new Objectives block
with one or two Objectives. ``map_of_request`` returns the sentence of each Objective asked,
by id as text.

``read_done_answer`` reads the new ``objectives_done`` answer the engine does not read yet:
each item's id as text and the place where its quote is found in the text the Quantifier
read, after straightening quotes, unescaping XML entities, joining whitespace and ignoring
case. The done criteria score each Objective's yes or no against a label that holds a
``done`` field, and the quote rule keeps a yes only when its quote is in ``<LatestMessage>``
or a ``Narrator`` entry. The engine does not read this answer yet.
"""

from __future__ import annotations

import html
import json
import re
import unicodedata
from typing import NamedTuple

from errors import EvalError

FENCE_START = "```json"
FENCE_END = "```"
STAY = "stay"
OFF_MAP = "offmap"
MOVEMENT_TYPES = {"entering": "Entering", "leaving": "Leaving"}
CHARACTERS_FIELD = "characters_present"
CHARACTERS_ALIAS = "npcs_in_room"
MOVEMENT_FIELD = "movement"
OBJECTIVE_DONE_FIELD = "objective_done"
ANSWER_FIELDS = (CHARACTERS_FIELD, MOVEMENT_FIELD, OBJECTIVE_DONE_FIELD)
MOVEMENT_FIELDS = ("type", "destination", "new_room_description")
# Python's `strip()` also takes U+001C to U+001F, which Rust's `trim` keeps.
RUST_WHITESPACE = (
    "\t\n\x0b\x0c\r \x85\xa0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008"
    "\u2009\u200a\u2028\u2029\u202f\u205f\u3000"
)


class Reading(NamedTuple):
    character_ids: list
    movement_type: str | None
    destination: str | None
    new_room_description: str | None
    json_error: str | None
    refused: bool
    objective_done: bool = False

    def as_dict(self):
        return self._asdict()


class ShapeError(ValueError):
    pass


class JsonObject(list):
    """A JSON object as its key-value pairs in order, so a repeated key is still there to
    check against the struct that reads it."""


def rust_lines(text):
    """Rust's ``str::lines``: a lone ``\\r`` is not a line break."""
    parts = text.split("\n")
    lines = [part[:-1] if part.endswith("\r") else part for part in parts[:-1]] + [parts[-1]]
    return lines[:-1] if text.endswith("\n") else lines


def engine_sanitized(text):
    return "\n".join(line.lstrip(RUST_WHITESPACE) for line in rust_lines(text)).strip(RUST_WHITESPACE)


def fenced_json(text):
    start = text.find(FENCE_START)
    if start < 0:
        return None
    rest = text[start + len(FENCE_START) :]
    end = rest.find(FENCE_END)
    return rest[:end].strip(RUST_WHITESPACE) if end >= 0 else None


def json_object_in(text):
    start = text.find("{")
    end = text.rfind("}")
    if start < 0 or end < start:
        return None
    return text[start : end + 1]


def refuse_constant(name):
    raise ShapeError(f"{name} is not JSON")


def struct_fields(pairs, fields, aliases=None):
    aliases = aliases or {}
    found = {}
    for key, value in pairs:
        name = aliases.get(key, key)
        if name not in fields:
            continue
        if name in found:
            raise ShapeError(f"duplicate field `{name}`")
        found[name] = value
    return found


def optional_text(value, field):
    if value is None or isinstance(value, str):
        return value
    raise ShapeError(f"invalid type for `{field}`, expected a string")


def movement_of(value):
    if value is None:
        return None
    if isinstance(value, JsonObject):
        fields = struct_fields(value, MOVEMENT_FIELDS)
    elif isinstance(value, list):
        if len(value) != len(MOVEMENT_FIELDS):
            raise ShapeError(f"invalid length {len(value)}, expected struct MovementJson with 2 elements")
        fields = dict(zip(MOVEMENT_FIELDS, value))
    else:
        raise ShapeError("invalid type for `movement`, expected struct MovementJson")
    return tuple(optional_text(fields.get(name), name) for name in MOVEMENT_FIELDS)


def characters_of(value):
    if not isinstance(value, list) or isinstance(value, JsonObject) or not all(isinstance(item, str) for item in value):
        raise ShapeError(f"invalid type for `{CHARACTERS_FIELD}`, expected a sequence of strings")
    return value


def room_report_of(parsed):
    if isinstance(parsed, JsonObject):
        fields = struct_fields(parsed, ANSWER_FIELDS, {CHARACTERS_ALIAS: CHARACTERS_FIELD})
        return (
            characters_of(fields.get(CHARACTERS_FIELD, [])),
            movement_of(fields.get(MOVEMENT_FIELD)),
            fields.get(OBJECTIVE_DONE_FIELD) is True,
        )
    if isinstance(parsed, list):
        if len(parsed) > len(ANSWER_FIELDS):
            raise ShapeError("trailing fields in the answer")
        characters = characters_of(parsed[0]) if parsed else []
        return (
            characters,
            movement_of(parsed[1] if len(parsed) > 1 else None),
            len(parsed) > 2 and parsed[2] is True,
        )
    raise ShapeError("invalid type, expected struct QuantifierJsonResponse")


def parse_room_report(text):
    last_error = ""
    for shape in (text, fenced_json(text), json_object_in(text)):
        if shape is None:
            continue
        try:
            parsed = json.loads(shape, object_pairs_hook=JsonObject, parse_constant=refuse_constant)
            return room_report_of(parsed), None
        except (ValueError, ShapeError) as error:
            last_error = str(error)
    return None, last_error


def read_answer(text, known_character_ids):
    trimmed = engine_sanitized(text or "")
    report, json_error = parse_room_report(trimmed)
    if report is not None:
        characters, movement, objective_done = report
        movement_type, destination, new_room_description = movement or (None, None, None)
        return Reading(
            [cid for cid in characters if cid in known_character_ids],
            MOVEMENT_TYPES.get(movement_type.lower()) if movement_type else None,
            destination,
            new_room_description,
            None,
            False,
            objective_done,
        )
    lowered = trimmed.lower()
    found = [cid for cid in known_character_ids if cid.lower() in lowered]
    return Reading(found, None, None, None, json_error, not found)


OBJECTIVES_DONE_FIELD = "objectives_done"
QUOTE_LATEST_MESSAGE = "LatestMessage"
QUOTE_NARRATOR = "Narrator entry"
QUOTE_PERSONA = "Persona entry"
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


def quote_sources(user_text):
    latest = LATEST_MESSAGE_BLOCK.search(user_text)
    history = RECENT_HISTORY_BLOCK.search(user_text)
    narrator, persona = [], []
    if history:
        for sender, text in HISTORY_ENTRY.findall(history.group(1)):
            if sender == "Narrator":
                narrator.append(text)
            elif sender != "System":
                persona.append(text)
    return (latest.group(1) if latest else ""), narrator, persona


def locate_quote(quote, user_text):
    if not isinstance(quote, str):
        return QUOTE_NOWHERE
    needle = normalize_for_quote(quote)
    if not needle:
        return QUOTE_NOWHERE
    latest, narrator, persona = quote_sources(user_text or "")
    if needle in normalize_for_quote(latest):
        return QUOTE_LATEST_MESSAGE
    if any(needle in normalize_for_quote(entry) for entry in narrator):
        return QUOTE_NARRATOR
    if any(needle in normalize_for_quote(entry) for entry in persona):
        return QUOTE_PERSONA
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


def read_done_answer(text, user_text):
    """Read the new ``objectives_done`` list and locate each quote in the text the Quantifier read.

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
        objectives.append(DoneObjective(objective_id, quote, locate_quote(quote, user_text)))
    return DoneReading(tuple(objectives), None)


ROOM_PATTERN = re.compile(r'<Room id="([^"]+)" name="([^"]+)"/>')
CHARACTER_PATTERN = re.compile(r'<Character id="([^"]+)" name="([^"]*)"/>')
CURRENT_ROOM_PATTERN = re.compile(r"<CurrentRoom>\s*<Name>(.*?)</Name>", re.S)


class RequestShapeError(EvalError):
    pass


DATA_MARKER = re.compile(r"\n\n<(available_character_ids|AvailableCharacterIds)>\n")
DATA_HEAD = re.compile(
    r"<(?P<ctag>available_character_ids|AvailableCharacterIds)>\n"
    r"(?P<characters>[\s\S]*?)"
    r"</(?P=ctag)>\n\n"
    r"<(?P<rtag>available_rooms|AvailableRooms)>\n"
    r"(?P<rooms>[\s\S]*?)"
    r"</(?P=rtag)>\n"
)
OLD_QUESTION = re.compile(
    r'Also add "objective_done" to your JSON answer\. Set it to true only if what <(?:done_when|DoneWhen)> says '
    r'has happened by the end of <LatestMessage>, and to false otherwise\.'
)
OLD_TAIL = re.compile(
    r"\n<(?P<otag>objective|Objective)>\n"
    r"  <(?P<dtag>done_when|DoneWhen)>(?P<sentence>[\s\S]*?)</(?P=dtag)>\n"
    r"</(?P=otag)>\n\n"
    + OLD_QUESTION.pattern
    + r"\n\Z"
)
NEW_QUESTION = re.compile(
    r'Also add "objectives_done" to your JSON answer\. It is a list with one item for each Objective of <Objectives> '
    r'whose <(?:DoneWhen|done_when)> has happened by the end of <LatestMessage>\. Something that is planned, promised '
    r'or still under way has not happened\. Each item gives the id of the Objective and the sentence of <LatestMessage> '
    r'or <RecentHistory> that shows it happened, copied word for word: \{"id": "1", "quote": "\.\.\."\}\. '
    r"When no Objective has happened, the list is empty\."
)
NEW_TAIL = re.compile(
    r"\n<Objectives>\n(?P<block>[\s\S]*?)</Objectives>\n\n"
    + NEW_QUESTION.pattern
    + r"\n\Z"
)
OBJECTIVE_ITEM = re.compile(
    r'  <(?P<otag>Objective|objective) id="(?P<id>[^"]+)">\n'
    r"    <(?P<dtag>DoneWhen|done_when)>(?P<sentence>[\s\S]*?)</(?P=dtag)>\n"
    r"  </(?P=otag)>\n"
)


QUESTION_NONE = "none"
QUESTION_TODAY = "objective_done"
QUESTION_NEW = "objectives_done"


class QuantifierSystem(NamedTuple):
    head: str
    data: str
    characters: tuple
    rooms: tuple
    objectives: dict
    question: str


def parse_quantifier_tail(tail):
    if tail == "":
        return QUESTION_NONE, {}
    old = OLD_TAIL.fullmatch(tail)
    if old:
        return QUESTION_TODAY, {"1": old.group("sentence")}
    new = NEW_TAIL.fullmatch(tail)
    if not new:
        raise RequestShapeError(
            "its data block is not <available_character_ids>..</available_character_ids>, a blank line, "
            "<available_rooms>..</available_rooms>, and nothing, today's Objective block and question, "
            "or the new Objectives block and question after it"
        )
    block = new.group("block")
    objectives = {}
    position = 0
    items = 0
    for item in OBJECTIVE_ITEM.finditer(block):
        if item.start() != position:
            break
        position = item.end()
        items += 1
        objective_id = item.group("id")
        if objective_id in objectives:
            raise RequestShapeError(f"its Objectives block holds the id {objective_id} twice")
        objectives[objective_id] = item.group("sentence")
    if position != len(block) or not 1 <= items <= 2:
        raise RequestShapeError("its Objectives block holds something other than one or two Objectives")
    return QUESTION_NEW, objectives


def parse_quantifier_system(text):
    markers = list(DATA_MARKER.finditer(text))
    if not markers:
        raise RequestShapeError("its system message holds no data block that starts with <available_character_ids>")
    marker = markers[-1]
    head = text[: marker.start() + 2]
    data = text[marker.start() + 2 :]
    found = DATA_HEAD.match(data)
    if not found:
        raise RequestShapeError(
            "its data block is not <available_character_ids>..</available_character_ids>, a blank line, "
            "<available_rooms>..</available_rooms>, and nothing, today's Objective block and question, "
            "or the new Objectives block and question after it"
        )
    characters = tuple((cid, html.unescape(name)) for cid, name in CHARACTER_PATTERN.findall(found.group("characters")))
    rooms = tuple((room_id, html.unescape(name)) for room_id, name in ROOM_PATTERN.findall(found.group("rooms")))
    question, objectives = parse_quantifier_tail(data[found.end() :])
    return QuantifierSystem(head, data, characters, rooms, objectives, question)


def split_quantifier_system(text):
    """Split at the last data block marker; the rules mention the tag first."""
    parsed = parse_quantifier_system(text)
    return parsed.head, parsed.data


def map_of_request(system_text, user_text):
    parsed = parse_quantifier_system(system_text)
    current = CURRENT_ROOM_PATTERN.search(user_text)
    return {
        "rooms": {room_id: name for room_id, name in parsed.rooms},
        "known_character_ids": [cid for cid, _ in parsed.characters],
        "current_room": current.group(1).strip() if current else None,
        "objectives": dict(parsed.objectives),
    }


APOSTROPHES = "'\u2019"


def name_key(name):
    """The engine's ``name_key`` (``added_rooms.rs``); both read ``added_room_name_keys.jsonl``."""
    kept = "".join(
        character if unicodedata.category(character)[0] in "LN" else " "
        for character in name.lower()
        if character not in APOSTROPHES and unicodedata.category(character)[0] != "M"
    )
    words = kept.split()
    if len(words) > 1 and words[0] == "the":
        words = words[1:]
    return " ".join(words)


def named_room(rooms, destination):
    if destination in rooms:
        return destination
    key = name_key(destination)
    if not key:
        return None
    return next(
        (room_id for room_id, name in rooms.items() if key in (name_key(name), name_key(room_id))),
        None,
    )


def room_of(quantifier_map, reading):
    destination = reading.destination
    rooms = quantifier_map["rooms"]
    current_name = quantifier_map["current_room"] or ""
    current_id = next(
        (room_id for room_id, name in rooms.items() if name == current_name), current_name
    )
    if destination is None or not destination.strip():
        return STAY
    destination = destination.strip()
    named = named_room(rooms, destination)
    if named is not None:
        return STAY if named == current_id else named
    if name_key(destination) in (name_key(current_name), name_key(current_id)):
        return STAY
    return OFF_MAP


def accepted_moves(label):
    moves = {label["move"]}
    if label.get("amb"):
        moves |= set(label.get("alt", {}).get("move", []))
    return moves


def accepted_presents(label):
    presents = [sorted(label["present"])]
    if label.get("amb"):
        presents += [sorted(alt) for alt in label.get("alt", {}).get("present", [])]
    return presents


def outcome_of(case, label, reading):
    if reading is None or reading.refused:
        return {"move": False, "characters": False, "move_any": False, "characters_any": False}
    room = room_of(case["quantifier"], reading)
    present = sorted(set(reading.character_ids))
    return {
        "move": room == label["move"],
        "characters": present == sorted(label["present"]),
        "move_any": room in accepted_moves(label),
        "characters_any": present in accepted_presents(label),
    }


class QuantifierCriterion(NamedTuple):
    name: str
    selects: object
    right: object
    objective_id: str | None = None
    needs_quote: bool = False


def has_room_fields(label):
    return "move" in label or "present" in label


def is_clear_label(label):
    return has_room_fields(label) and not label.get("amb")


CRITERIA = (
    QuantifierCriterion(
        "Movement right, clear cases", is_clear_label, lambda outcome: outcome["move"]
    ),
    QuantifierCriterion(
        "Characters exact, clear cases", is_clear_label, lambda outcome: outcome["characters"]
    ),
    QuantifierCriterion(
        "Both right, clear cases",
        is_clear_label,
        lambda outcome: outcome["move"] and outcome["characters"],
    ),
    QuantifierCriterion(
        "Movement right, clear cases where the Persona moves",
        lambda label: is_clear_label(label) and label["move"] != STAY,
        lambda outcome: outcome["move"],
    ),
    QuantifierCriterion(
        "Movement right, clear cases where the Persona moves off the map",
        lambda label: is_clear_label(label) and label["move"] == OFF_MAP,
        lambda outcome: outcome["move"],
    ),
    QuantifierCriterion(
        "Movement right, clear cases where the Persona moves to a listed Room",
        lambda label: is_clear_label(label) and label["move"] not in (STAY, OFF_MAP),
        lambda outcome: outcome["move"],
    ),
    QuantifierCriterion(
        "Movement right, clear cases where the Persona stays",
        lambda label: is_clear_label(label) and label["move"] == STAY,
        lambda outcome: outcome["move"],
    ),
    QuantifierCriterion(
        "Movement right, ambiguous cases (any reading the label accepts)",
        lambda label: has_room_fields(label) and not is_clear_label(label),
        lambda outcome: outcome["move_any"],
    ),
    QuantifierCriterion(
        "Characters right, ambiguous cases (any reading the label accepts)",
        lambda label: has_room_fields(label) and not is_clear_label(label),
        lambda outcome: outcome["characters_any"],
    ),
)

DONE_OBJECTIVE_IDS = ("1", "2")


def has_done_objective(label, objective_id):
    return "done" in label and objective_id in label["done"]


def done_is_clear(label, objective_id):
    return has_done_objective(label, objective_id) and label["done"][objective_id] is not None


def _done_criteria_for(objective_id):
    label_name = f"Objective {objective_id}"
    return (
        QuantifierCriterion(
            f"{label_name} answer right, clear cases",
            lambda label: done_is_clear(label, objective_id),
            lambda outcome: outcome["yes"] == outcome["label"],
            objective_id,
            False,
        ),
        QuantifierCriterion(
            f"{label_name} answer right, not done labels (wrong yes)",
            lambda label: has_done_objective(label, objective_id) and label["done"][objective_id] is False,
            lambda outcome: outcome["yes"] is False,
            objective_id,
            False,
        ),
        QuantifierCriterion(
            f"{label_name} answer right, done labels (missed yes)",
            lambda label: has_done_objective(label, objective_id) and label["done"][objective_id] is True,
            lambda outcome: outcome["yes"] is True,
            objective_id,
            False,
        ),
        QuantifierCriterion(
            f"{label_name} answer right after the quote rule",
            lambda label: done_is_clear(label, objective_id),
            lambda outcome: outcome["after_quote"] == outcome["label"],
            objective_id,
            True,
        ),
    )


DONE_CRITERIA = tuple(
    criterion for objective_id in DONE_OBJECTIVE_IDS for criterion in _done_criteria_for(objective_id)
)
ALL_CRITERIA = CRITERIA + DONE_CRITERIA
