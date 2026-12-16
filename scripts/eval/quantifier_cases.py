"""The Quantifier cases of reading packs: the candidates, the selection, the cases and the sheet.

A reading pack of ``scripts/trial.py`` holds every Quantifier call of an Autoplay run, with
the request as the engine sent it: the Rooms of the map and the added Rooms, the current
Room, the previous Characters present and the latest message. The commands::

    python scripts/eval/loop.py cases quantifier-candidates <pack>... --out <candidates.jsonl>
    python scripts/eval/loop.py cases select <candidates.jsonl> --out <selection.json> --seed <n> \\
        [--keyword-cases 18] [--random-cases 36]
    python scripts/eval/loop.py cases from-quantifier-packs --selection <selection.json> \\
        --name <set name> --source-commit <commit the Autoplay runs played>
    python scripts/eval/loop.py cases sheet <set name> [--ids c01,c02] [--out <file>]

``quantifier-candidates`` writes one row per Quantifier call that gave an answer. A row holds
what the request shows (the current Room, the Rooms listed, the latest message) and one thing
the engine decided: ``current_room_in_next_request``, the current Room of the next Quantifier
request that gave an answer. Inferred: that Room is where the engine put the Persona after
this call; no request says so directly. A choice made with that field has seen what the
engine did, so ``select`` names its stratum ``engine-moved (inferred)``, and the case keeps
that name in its ``selection`` field.

``select`` draws three strata, with the seed, from the candidates: every call after which the
next request names another Room (``engine-moved (inferred)``), a draw of the calls not in it
whose latest message holds ``--keyword-hits`` or more movement words (``request-keywords``),
and a draw of the calls in neither (``random``). It writes the selection file, in the order of
the packs as the candidates name them, and the calls of each pack by id.

A selection file is a JSON list of ``{"pack": <pack folder>, "call": <call id>, "stratum":
<how it was chosen>}``. The cases go into the set in that order, as ``c01``, ``c02`` and so on,
and they hold no answer: the answers of the pack stay in the pack. ``sheet`` prints the cases as
a reader needs them to label (and no more), so a second reader sees what the first one saw and
no stored answer.
"""

from __future__ import annotations

import json
import random
import re
from pathlib import Path

from case_builders import case_dict, load_pack
from case_sets import CaseSetError
from files import read_jsonl
from quantifier import map_of_request

ADDED_ROOM_PREFIX = "added_"
LATEST_MESSAGE = re.compile(r"<LatestMessage>\s*(.*?)\s*</LatestMessage>", re.S)
PREVIOUS_CHARACTERS = re.compile(r"<PreviousCharactersPresent>(.*?)</PreviousCharactersPresent>", re.S)
CHARACTER_ID = re.compile(r'<Character id="([^"]+)"')
HISTORY_ENTRIES = re.compile(r'<Entry sender="([^"]*)">(.*?)</Entry>', re.S)
SELECTION_KEYS = {"pack", "call", "stratum"}
MOVEMENT_WORDS = re.compile(
    r"\b(walked|walks|went|goes|go to|headed|heads|stepped|steps|left|leaves|leave|climbed|arrived|arrives|"
    r"entered|enters|reached|reaches|crossed|returned|returns|back to|outside|inside|door)\b",
    re.I,
)
ENGINE_MOVED = "engine-moved (inferred)"
REQUEST_KEYWORDS = "request-keywords"
RANDOM = "random"
DEFAULT_KEYWORD_HITS = 3
DEFAULT_KEYWORD_CASES = 18
DEFAULT_RANDOM_CASES = 36


def usable_quantifier_calls(pack):
    return sorted(
        (
            call
            for call in pack.calls
            if call["kind"] == "quantifier" and not call["error_message"] and call["owner"] is not None
        ),
        key=lambda call: call["id"],
    )


def latest_message_of(user_prompt):
    found = LATEST_MESSAGE.search(user_prompt)
    return found.group(1) if found else ""


def previous_characters_of(user_prompt):
    block = PREVIOUS_CHARACTERS.search(user_prompt)
    return CHARACTER_ID.findall(block.group(1)) if block else []


def added_room_ids(rooms):
    return [room_id for room_id in rooms if room_id.startswith(ADDED_ROOM_PREFIX)]


def candidate_rows(pack):
    calls = usable_quantifier_calls(pack)
    entries = {entry["id"]: entry for entry in pack.story}
    narrations_so_far = {}
    count = 0
    for entry in pack.story:
        if entry["message_type"] != "Input":
            count += 1
        narrations_so_far[entry["id"]] = count
    maps = [map_of_request(call["system_prompt"], call["user_prompt"]) for call in calls]
    rows = []
    for position, (call, quantifier_map) in enumerate(zip(calls, maps)):
        rooms = quantifier_map["rooms"]
        owner = entries[call["owner"]]
        rows.append(
            {
                "pack": str(Path(pack.folder).resolve()),
                "call": call["id"],
                "narrations_so_far": narrations_so_far[owner["id"]],
                "latest_message_is": "Input" if owner["message_type"] == "Input" else "Narration",
                "current_room": quantifier_map["current_room"],
                "current_room_is_listed": quantifier_map["current_room"] in rooms.values(),
                "rooms_listed": len(rooms),
                "added_rooms": added_room_ids(rooms),
                "previous_characters": previous_characters_of(call["user_prompt"]),
                "current_room_in_next_request": maps[position + 1]["current_room"] if position + 1 < len(maps) else None,
                "latest_message": latest_message_of(call["user_prompt"]),
            }
        )
    return rows


def read_selection(path):
    rows = json.loads(Path(path).expanduser().read_text(encoding="utf-8"))
    if not isinstance(rows, list) or not rows:
        raise CaseSetError(f"{path}: a selection is a non-empty JSON list")
    for row in rows:
        if not isinstance(row, dict) or set(row) != SELECTION_KEYS:
            raise CaseSetError(f"{path}: a selection row has the keys {sorted(SELECTION_KEYS)}, not {row!r}")
        if not (isinstance(row["pack"], str) and isinstance(row["stratum"], str) and type(row["call"]) is int):
            raise CaseSetError(f"{path}: a selection row has a pack folder and a stratum as text and a call id as a number, not {row!r}")
    keys = [(row["pack"], row["call"]) for row in rows]
    if len(set(keys)) != len(keys):
        raise CaseSetError(f"{path}: a call is selected twice")
    return rows


def selected_quantifier_case(case_id, pack, call, stratum):
    request = json.loads(call["raw_request_json"] or "{}")
    return case_dict(
        case_id,
        "quantifier",
        call["agent_name"],
        "/".join(Path(pack.folder).resolve().parts[-3:]),
        call["id"],
        request.get("max_tokens"),
        [{"role": m["role"], "content": m["text"]} for m in call["messages"]],
        quantifier=map_of_request(call["system_prompt"], call["user_prompt"]),
        selection=stratum,
    )


def build_from_selection(selection):
    packs, cases = {}, []
    for number, row in enumerate(selection, 1):
        folder = Path(row["pack"]).expanduser().resolve()
        if folder not in packs:
            packs[folder] = load_pack(folder)
        pack = packs[folder]
        usable = {call["id"]: call for call in usable_quantifier_calls(pack)}
        if row["call"] not in usable:
            raise CaseSetError(f"{folder}: no Quantifier call with an answer has the id {row['call']}")
        cases.append(selected_quantifier_case(f"c{number:02d}", pack, usable[row["call"]], row["stratum"]))
    return cases


def case_sheet(case):
    """What a reader needs to label a case, in the words of the request, with no answer."""
    quantifier = case["quantifier"]
    user = case["messages"][-1]["content"]
    entries = HISTORY_ENTRIES.findall(user)
    last_entry = f"{entries[-1][0]}: {entries[-1][1].strip()}" if entries else "(none)"
    rooms = quantifier["rooms"]
    listed = ", ".join(
        f"{room_id}{' (added Room)' if room_id.startswith(ADDED_ROOM_PREFIX) else ''}: {name}" for room_id, name in rooms.items()
    )
    previous = previous_characters_of(user)
    return "\n".join(
        [
            f"## {case['case_id']}",
            f"CurrentRoom: {quantifier['current_room']}",
            f"Rooms listed: {listed}",
            f"Known Characters: {', '.join(quantifier['known_character_ids']) or '(none)'}",
            f"PreviousCharactersPresent: {', '.join(previous) or '(none)'}",
            "",
            "Last entry of RecentHistory:",
            last_entry,
            "",
            "LatestMessage:",
            latest_message_of(user),
            "",
        ]
    )


def case_sheets(case_set, case_ids=None):
    if case_set.meta.get("kind") != "quantifier":
        raise CaseSetError(f"{case_set.name}: a sheet is for a quantifier set, and this one holds {case_set.meta.get('kind')} cases")
    wanted = set(case_ids) if case_ids else None
    cases = [case for case in case_set.cases if wanted is None or case["case_id"] in wanted]
    if wanted and len(cases) != len(wanted):
        raise CaseSetError(f"{case_set.name}: no case for {sorted(wanted - {case['case_id'] for case in cases})}")
    return "\n".join(case_sheet(case) for case in cases)


def moved_by_the_engine(row):
    return row["current_room_in_next_request"] not in (None, row["current_room"])


def select_calls(candidates, seed, keyword_cases=DEFAULT_KEYWORD_CASES, random_cases=DEFAULT_RANDOM_CASES, keyword_hits=DEFAULT_KEYWORD_HITS):
    """The three strata of the module docstring, drawn in this order from one ``random.Random(seed)``."""
    moved, keyword, rest = [], [], []
    for row in candidates:
        if moved_by_the_engine(row):
            moved.append(row)
        elif len(MOVEMENT_WORDS.findall(row["latest_message"])) >= keyword_hits:
            keyword.append(row)
        else:
            rest.append(row)
    for stratum, pool, wanted in ((REQUEST_KEYWORDS, keyword, keyword_cases), (RANDOM, rest, random_cases)):
        if len(pool) < wanted:
            raise CaseSetError(f"{wanted} {stratum} cases are asked for and the candidates hold {len(pool)}")
    chosen = random.Random(seed)
    keyword = chosen.sample(keyword, keyword_cases)
    rest = chosen.sample(rest, random_cases)
    pack_order = {pack: position for position, pack in enumerate(dict.fromkeys(row["pack"] for row in candidates))}
    rows = [(row, ENGINE_MOVED) for row in moved] + [(row, REQUEST_KEYWORDS) for row in keyword] + [(row, RANDOM) for row in rest]
    rows.sort(key=lambda chosen_row: (pack_order[chosen_row[0]["pack"]], chosen_row[0]["call"]))
    return [{"pack": row["pack"], "call": row["call"], "stratum": stratum} for row, stratum in rows]


def write_selection(candidates_path, out_path, seed, **strata):
    selection = select_calls(read_jsonl(Path(candidates_path).expanduser()), seed, **strata)
    Path(out_path).expanduser().write_text(json.dumps(selection, indent=1) + "\n", encoding="utf-8")
    return selection
