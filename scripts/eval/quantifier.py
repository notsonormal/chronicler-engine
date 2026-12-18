"""The Quantifier answer reader in Python, and the Quantifier criteria of the eval loop.

``read_answer`` follows the engine's path for an answer. First ``engine_sanitized`` copies
``ModelWorkarounds::clean_answer`` of ``src/adapters/driven/llm/model_workarounds.rs``, which the
model adapter runs on every answer: thought blocks and turn markers go, and so do the leading
spaces of each line. Then ``read_answer`` copies ``read_answer`` of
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
"""

from __future__ import annotations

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
# Rust's `trim` and the regex crate's `\s` take the Unicode White_Space set. Python's `\s`
# and `strip()` take more (U+001C to U+001F), so the set is spelled out.
RUST_WHITESPACE = (
    "\t\n\x0b\x0c\r \x85\xa0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008"
    "\u2009\u200a\u2028\u2029\u202f\u205f\u3000"
)
RUST_WHITESPACE_CLASS = "[" + re.escape(RUST_WHITESPACE) + "]"
LEADING_CHANNEL = re.compile(rf"\A{RUST_WHITESPACE_CLASS}*<channel\|>")
THOUGHT_BLOCK = re.compile(r"<thought>.*?</thought>", re.S)
CHANNEL_THOUGHT = re.compile(r"<\|channel>thought.*?<channel\|>", re.S)
TURN_MARKERS = re.compile(r"<\|turn>model|<turn\|>|<\|turn>")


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
    """Rust's ``str::lines``: a line ends at ``\\n`` or ``\\r\\n``; a lone ``\\r`` stays."""
    parts = text.split("\n")
    lines = [part[:-1] if part.endswith("\r") else part for part in parts[:-1]] + [parts[-1]]
    return lines[:-1] if text.endswith("\n") else lines


def engine_sanitized(text):
    result = LEADING_CHANNEL.sub("", text, count=1)
    result = THOUGHT_BLOCK.sub("", result)
    result = CHANNEL_THOUGHT.sub("", result)
    result = TURN_MARKERS.sub("", result)
    return "\n".join(line.lstrip(RUST_WHITESPACE) for line in rust_lines(result)).strip(RUST_WHITESPACE)


def fenced_json(text):
    start = text.find(FENCE_START)
    if start < 0:
        return None
    rest = text[start + len(FENCE_START) :]
    end = rest.find(FENCE_END)
    return rest[:end].strip(RUST_WHITESPACE) if end >= 0 else None


def json_object_in(text):
    """The engine's ``sanitize::json_object_in``, unbalanced: a reading must match the Rust one."""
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


ROOM_PATTERN = re.compile(r'<Room id="([^"]+)" name="([^"]+)"/>')
CHARACTER_PATTERN = re.compile(r'<Character id="([^"]+)" name="[^"]*"/>')
CURRENT_ROOM_PATTERN = re.compile(r"<CurrentRoom>\s*<Name>(.*?)</Name>", re.S)


class RequestShapeError(EvalError):
    """A Quantifier system message whose data block is missing or not the engine's."""


DATA_BLOCK_MARKER = "\n\n<available_character_ids>\n"
TAGLESS = r"(?:(?!</?available_)[\s\S])*"
DATA_BLOCK = re.compile(
    rf"<available_character_ids>\n({TAGLESS})</available_character_ids>\n\n"
    rf"<available_rooms>\n({TAGLESS})</available_rooms>\n"
)


def split_quantifier_system(text):
    """The head, up to and with the blank line before the data block, and the data block.

    The data block starts at the last ``<available_character_ids>`` that opens a block
    after a blank line (the first mention is inside the rules). It must be exactly
    ``<available_character_ids>...</available_character_ids>``, a blank line,
    ``<available_rooms>...</available_rooms>`` and a newline, with nothing after it.
    """
    start = text.rfind(DATA_BLOCK_MARKER)
    if start < 0:
        raise RequestShapeError("its system message holds no data block that starts with <available_character_ids>")
    head, data = text[: start + 2], text[start + 2 :]
    if not DATA_BLOCK.fullmatch(data):
        raise RequestShapeError(
            "its data block is not <available_character_ids>..</available_character_ids>, a blank line, "
            "<available_rooms>..</available_rooms> and a newline with nothing after it"
        )
    return head, data


def map_of_request(system_text, user_text):
    _, data = split_quantifier_system(system_text)
    characters_block, rooms_block = DATA_BLOCK.fullmatch(data).groups()
    current = CURRENT_ROOM_PATTERN.search(user_text)
    return {
        "rooms": {
            room_id: name.replace("&amp;", "&")
            for room_id, name in ROOM_PATTERN.findall(rooms_block)
        },
        "known_character_ids": CHARACTER_PATTERN.findall(characters_block),
        "current_room": current.group(1).strip() if current else None,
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


def is_clear_label(label):
    return not label.get("amb")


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
        lambda label: not is_clear_label(label),
        lambda outcome: outcome["move_any"],
    ),
    QuantifierCriterion(
        "Characters right, ambiguous cases (any reading the label accepts)",
        lambda label: not is_clear_label(label),
        lambda outcome: outcome["characters_any"],
    ),
)
