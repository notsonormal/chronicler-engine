"""The Quantifier cases of reading packs: the candidates to choose from, the cases, and the sheet
that a reader labels them from.

A reading pack of ``scripts/trial.py`` holds every Quantifier call of an Autoplay run, with
the request as the engine sent it: the Rooms of the map and the added Rooms, the current
Room, the previous Characters present and the latest message. The commands::

    python scripts/eval/loop.py cases quantifier-candidates <pack>... --out <candidates.jsonl>
    python scripts/eval/loop.py cases from-quantifier-packs --selection <selection.json> \\
        --name <set name> --source-commit <commit the Autoplay runs played>
    python scripts/eval/loop.py cases sheet <set name> [--ids c01,c02] [--out <file>]

``quantifier-candidates`` writes one row per Quantifier call that gave an answer. A row holds
what the request shows (the current Room, the Rooms listed, the latest message) and one thing
the engine decided: ``current_room_in_next_request``, the current Room of the next Quantifier
request, which is where the engine put the Persona after this call. A choice made with that
field has seen what the engine did, and the case says so in its ``selection`` field.

A selection file is a JSON list of ``{"pack": <pack folder>, "call": <call id>, "stratum":
<how it was chosen>}``. The cases go into the set in that order, as ``c01``, ``c02`` and so on,
and they hold no answer: the answers of the pack stay in the pack. ``sheet`` prints the cases as
a reader needs them to label (and no more), so a second reader sees what the first one saw and
no stored answer.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

from case_sets import CaseSetError
from files import read_jsonl
from quantifier import map_of_request

EVAL_DIR = Path(__file__).resolve().parent
sys.path.append(str(EVAL_DIR.parent))

import trial  # noqa: E402

ADDED_ROOM_PREFIX = "added_"
LATEST_MESSAGE = re.compile(r"<LatestMessage>\s*(.*?)\s*</LatestMessage>", re.S)
PREVIOUS_CHARACTERS = re.compile(r"<PreviousCharactersPresent>(.*?)</PreviousCharactersPresent>", re.S)
CHARACTER_ID = re.compile(r'<Character id="([^"]+)"')
HISTORY_ENTRIES = re.compile(r'<Entry sender="([^"]*)">(.*?)</Entry>', re.S)
SELECTION_KEYS = {"pack", "call", "stratum"}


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
    keys = [(row["pack"], row["call"]) for row in rows]
    if len(set(keys)) != len(keys):
        raise CaseSetError(f"{path}: a call is selected twice")
    return rows


def quantifier_case(case_id, pack, call, stratum):
    request = json.loads(call["raw_request_json"] or "{}")
    return {
        "case_id": case_id,
        "kind": "quantifier",
        "role": call["agent_name"],
        "story": "/".join(Path(pack.folder).resolve().parts[-3:]),
        "source_call_id": call["id"],
        "max_tokens": request.get("max_tokens"),
        "messages": [{"role": m["role"], "content": m["text"]} for m in call["messages"]],
        "quantifier": map_of_request(call["system_prompt"], call["user_prompt"]),
        "selection": stratum,
    }


def build_from_selection(selection):
    packs, cases = {}, []
    for number, row in enumerate(selection, 1):
        folder = Path(row["pack"]).expanduser().resolve()
        if folder not in packs:
            packs[folder] = trial.load_pack(folder)
        pack = packs[folder]
        usable = {call["id"]: call for call in usable_quantifier_calls(pack)}
        if row["call"] not in usable:
            raise CaseSetError(f"{folder}: no Quantifier call with an answer has the id {row['call']}")
        cases.append(quantifier_case(f"c{number:02d}", pack, usable[row["call"]], row["stratum"]))
    return cases


def build_from_selection_file(path):
    return build_from_selection(read_selection(path))


def read_candidates(path):
    return read_jsonl(path)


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
    wanted = set(case_ids) if case_ids else None
    cases = [case for case in case_set.cases if wanted is None or case["case_id"] in wanted]
    if wanted and len(cases) != len(wanted):
        raise CaseSetError(f"{case_set.name}: no case for {sorted(wanted - {case['case_id'] for case in cases})}")
    return "\n".join(case_sheet(case) for case in cases)
