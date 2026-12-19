"""The Quantifier cases of reading packs: the candidates, the selection, the cases and the sheet.

A reading pack of ``scripts/trial.py`` holds every Quantifier call of an Autoplay run, with
the request as the engine sent it: the Rooms of the map and the added Rooms, the current
Room, the previous Characters present and the latest message. The commands::

    python scripts/eval/loop.py cases quantifier-candidates <pack>... --out <candidates.jsonl>
    python scripts/eval/loop.py cases select <candidates.jsonl> --out <selection.json> --seed <n> \\
        [--keyword-cases 18] [--random-cases 36]
    python scripts/eval/loop.py cases select <candidates.jsonl> --out <selection.json> --seed <n> \\
        --done-when [<sentences.json>]
    python scripts/eval/loop.py cases from-quantifier-packs --selection <selection.json> \\
        --name <set name> --source-commit <commit the Autoplay runs played>
    python scripts/eval/loop.py cases labels <set name> --marks <marks.jsonl> [--objective ID=SENTENCE]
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
the packs as the candidates name them, and the calls of each pack by id. With ``--done-when``
it instead takes every candidate that asks a "done when" question, or only those whose
sentences are in the JSON list file, in candidate order; the stratum of those rows is
``done-when``.

A selection file is a JSON list of ``{"pack": <pack folder>, "call": <call id>, "stratum":
<how it was chosen>}``. The cases go into the set in that order, as ``c01``, ``c02`` and so on,
and they hold no answer: the answers of the pack stay in the pack. Each case keeps its owner
entry id, its pack folder and the sentences of the Objectives asked. ``labels`` turns a marks
file into ``labels.jsonl`` of a Quantifier case set: each Objective of a case is done, not
done or unclear from the mark of its pack and sentence, and an extra Objective the check asks
can be named with ``--objective``. A case whose Objective has no mark is an error that names
the pack and sentence. ``sheet`` prints the cases as a reader needs them to label (and no
more), so a second reader sees what the first one saw and no stored answer.
"""

from __future__ import annotations

import json
import random
import re
from pathlib import Path

from case_builders import case_dict, load_pack
import case_sets
from case_sets import CaseSetError
from files import read_jsonl, write_jsonl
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
DONE_WHEN = "done-when"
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


def pack_from_home(path):
    resolved = Path(path).expanduser().resolve()
    home = Path.home().resolve()
    try:
        relative = resolved.relative_to(home)
    except ValueError:
        return str(resolved)
    return "~" if str(relative) == "." else "~/" + relative.as_posix()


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
                "pack": pack_from_home(pack.folder),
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
                "objectives": quantifier_map["objectives"],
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
    case = case_dict(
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
    case["owner_entry"] = call["owner"]
    case["pack"] = pack_from_home(pack.folder)
    return case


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


def read_sentences(path):
    sentences = json.loads(Path(path).expanduser().read_text(encoding="utf-8"))
    if not isinstance(sentences, list) or not sentences or not all(isinstance(sentence, str) and sentence for sentence in sentences):
        raise CaseSetError(f"{path}: a sentences file is a non-empty JSON list of sentences")
    return sentences


def select_done_when_calls(candidates, sentences_path=None):
    sentences = None if sentences_path is None else set(read_sentences(sentences_path))
    chosen = []
    for row in candidates:
        sentences_asked = list((row.get("objectives") or {}).values())
        if not sentences_asked:
            continue
        if sentences is not None and not any(sentence in sentences for sentence in sentences_asked):
            continue
        chosen.append({"pack": row["pack"], "call": row["call"], "stratum": DONE_WHEN})
    if not chosen:
        raise CaseSetError("no candidate asks a done-when question" + (f" of {sentences_path}" if sentences_path else ""))
    return chosen


def write_selection_rows(selection, out_path):
    Path(out_path).expanduser().write_text(json.dumps(selection, indent=1) + "\n", encoding="utf-8")
    return selection


def write_selection(candidates_path, out_path, seed, **strata):
    selection = select_calls(read_jsonl(Path(candidates_path).expanduser()), seed, **strata)
    return write_selection_rows(selection, out_path)


def normalize_pack(pack):
    return str(Path(pack).expanduser().resolve())


def index_marks(rows):
    marks = {}
    for row in rows:
        if not isinstance(row, dict):
            raise CaseSetError(f"a mark row is a JSON object, not {row!r}")
        missing = [key for key in ("pack", "done_when", "true_from", "unclear") if key not in row]
        if missing:
            raise CaseSetError(f"a mark row lacks {', '.join(missing)}: {row!r}")
        pack, sentence = row["pack"], row["done_when"]
        true_from, unclear = row["true_from"], row["unclear"]
        if not isinstance(pack, str) or not isinstance(sentence, str):
            raise CaseSetError(f"a mark row names its pack and sentence as text: {row!r}")
        if true_from is not None and (type(true_from) is not int):
            raise CaseSetError(f"a mark row has true_from as a Message id or null: {row!r}")
        if not isinstance(unclear, list) or any(type(entry) is not int for entry in unclear):
            raise CaseSetError(f"a mark row has unclear as a list of Message ids: {row!r}")
        key = (normalize_pack(pack), sentence)
        if key in marks:
            raise CaseSetError(f"a mark appears twice for pack {pack} and sentence {sentence!r}")
        marks[key] = (true_from, set(unclear))
    return marks


def label_from_mark(owner_entry, mark):
    true_from, unclear = mark
    if owner_entry in unclear:
        return None
    if true_from is None:
        return False
    return owner_entry >= true_from


def parse_objective_spec(spec):
    if "=" not in spec:
        raise CaseSetError(f"an objective is ID=SENTENCE, not {spec!r}")
    objective_id, sentence = spec.split("=", 1)
    if not objective_id or not sentence:
        raise CaseSetError(f"an objective is ID=SENTENCE, not {spec!r}")
    return objective_id, sentence


def labels_from_marks(cases, marks_rows, extra_objectives=None):
    marks = index_marks(marks_rows)
    extra = dict(extra_objectives or {})
    labels = []
    for case in cases:
        case_id = case["case_id"]
        if "owner_entry" not in case or "pack" not in case:
            raise CaseSetError(f"case {case_id} has no owner_entry or pack; rebuild the set")
        owner_entry, pack = case["owner_entry"], case["pack"]
        if type(owner_entry) is not int:
            raise CaseSetError(f"case {case_id} has owner_entry {owner_entry!r}, not a Message id")
        objectives = dict((case.get("quantifier") or {}).get("objectives") or {})
        for objective_id, sentence in extra.items():
            if objective_id in objectives:
                raise CaseSetError(f"objective {objective_id} is asked already in case {case_id}")
            objectives[objective_id] = sentence
        if not objectives:
            raise CaseSetError(f"case {case_id} asks no done-when Objective")
        done = {}
        for objective_id, sentence in objectives.items():
            mark = marks.get((normalize_pack(pack), sentence))
            if mark is None:
                raise CaseSetError(f"no mark for pack {pack} and sentence {sentence!r} (case {case_id}, Objective {objective_id})")
            done[objective_id] = label_from_mark(owner_entry, mark)
        labels.append({"case": case_id, "done": done})
    return labels


def write_labels_for_set(set_name, marks_path, objective_specs=(), out_path=None):
    case_set = case_sets.load_case_set_without_labels(set_name)
    if out_path is None and case_set.meta.get("labels_sha256"):
        raise CaseSetError(f"{set_name}: the labels are frozen already")
    extra = {}
    for spec in objective_specs:
        objective_id, sentence = parse_objective_spec(spec)
        if objective_id in extra:
            raise CaseSetError(f"objective {objective_id} is named twice")
        extra[objective_id] = sentence
    marks_rows = read_jsonl(Path(marks_path).expanduser())
    labels = labels_from_marks(case_set.cases, marks_rows, extra)
    target = Path(out_path).expanduser() if out_path else case_set.folder / case_sets.LABELS_FILE
    write_jsonl(target, labels)
    return target, labels
