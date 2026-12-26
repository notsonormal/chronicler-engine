"""The builders of the cases of a case set: from a reading pack of ``scripts/trial.py``, from
the labelled Quantifier cases of issue 73, and from stored calls of any kind.

A case set of stored calls is made from the ``llm_messages`` table of an engine database,
read-only, or from the ``calls.jsonl`` of a pack whose run stopped before its pack was
written. It keeps each distinct request once, failed calls included, so a trial can
measure the token use of the calls that failed::

    python scripts/eval/loop.py cases from-calls db/eval08_third.db <pack>/calls.jsonl \\
        --name <set name> --source-commit <commit> [--kinds memory,event-narration]

A Narration or Impersonate case set is made from a pack, read with that script's own
pack code::

    python scripts/eval/loop.py cases from-pack <pack folder> --name <set name> \\
        --source-commit <commit the Autoplay run played> [--kinds narration,impersonate] \\
        [--points 20] [--call-ids 39,57]

``--points`` picks that many calls of each kind, spread evenly over the story.
``case_sets.py`` stores what the builders give.

``points=None`` takes every completed, owned call of the chosen kinds, in story order and
the first five included, and the evidence of a pack reads the answer each of those calls
already holds: ``loop.py score-pack`` scores a whole reading pack from the two.
"""

from __future__ import annotations

import json
import sqlite3
import sys
from dataclasses import dataclass
from pathlib import Path

import replay
from case_sets import CaseSetError
from checkers._options_parser import DEFAULT_OPTION_COUNT
from files import read_jsonl
from quantifier import map_of_request

EVAL_DIR = Path(__file__).resolve().parent
sys.path.append(str(EVAL_DIR.parent))

import engine_checkout  # noqa: E402
import game_export  # noqa: E402
import trial  # noqa: E402

DEFAULT_PACK_CASE_KINDS = ("narration", "impersonate")
PACK_CASE_KINDS = ("narration", "impersonate", "options")
CALL_CASE_KINDS = tuple(trial.CALL_KINDS)
DEFAULT_SKIP = 5
PACK_VERSION = "pack"


def load_pack(folder):
    return trial.load_pack(Path(folder).expanduser())


def case_dict(case_id, kind, role, story, source_call_id, max_tokens, messages, **extra):
    return {
        "case_id": case_id,
        "kind": kind,
        "role": role,
        "story": story,
        "source_call_id": source_call_id,
        "max_tokens": max_tokens,
        "messages": messages,
        **extra,
    }


def issue73_quantifier_case(stored):
    request = stored["request"]
    messages = [{"role": m["role"], "content": m["content"]} for m in request["messages"]]
    system = next((m["content"] for m in messages if m["role"] == "system"), "")
    user = "\n\n".join(m["content"] for m in messages if m["role"] != "system")
    return case_dict(
        stored["case"],
        "quantifier",
        "quantifier",
        "/".join(Path(stored["run"]).parts[-2:]),
        int(stored["call_id"]),
        request["max_tokens"],
        messages,
        quantifier=map_of_request(system, user),
    )


def build_issue73_quantifier(cases_path):
    return [issue73_quantifier_case(stored) for stored in read_jsonl(cases_path)]


def persona_name(persona_key, personas=None):
    personas = Path(personas or engine_checkout.data("personas"))
    candidates = [
        personas / f"{persona_key}.json",
        *sorted(personas.glob(f"*/{persona_key}.json")),
    ]
    for path in candidates:
        if path.exists():
            return json.loads(path.read_text(encoding="utf-8")).get("name") or persona_key
    return persona_key


def world_texts(world_key):
    """The two World texts that a System preset places; none when the engine ships no such World."""
    path = engine_checkout.data("worlds", str(world_key), "world.json")
    if not path.is_file():
        return {}
    world = json.loads(path.read_text(encoding="utf-8"))
    return {key: world.get(key) or "" for key in ("story_frame", "writing_style")}


def spread_evenly(calls, points, skip=DEFAULT_SKIP):
    pool = calls[skip:] if len(calls) - skip >= points else calls
    if len(pool) <= points:
        return list(pool)
    if points == 1:
        return [pool[len(pool) // 2]]
    return [pool[round(index * (len(pool) - 1) / (points - 1))] for index in range(points)]


def message_kind(entry):
    return "input" if entry["message_type"] == "Input" else "narration"


def option_count_of_pack(pack):
    preset = (pack.setup.get("presets") or {}).get("options")
    count = preset.get("option_count") if isinstance(preset, dict) else None
    return int(count) if count else DEFAULT_OPTION_COUNT


OPTIONS_CLOSING = "\nBased on the scene above, respond with options"


def scene_without_options_closing(user_text):
    at = user_text.rfind(OPTIONS_CLOSING)
    return None if at < 0 else user_text[:at].rstrip()


def scene_of_options_call(call):
    users = [message["text"] for message in call["messages"] if message["role"] == "user"]
    if not users:
        raise CaseSetError(f"call {call['id']}: its Options request holds no user message")
    scene = scene_without_options_closing(users[-1])
    if scene is None:
        raise CaseSetError(f"call {call['id']}: its Options user message holds no closing line")
    return scene


def story_case(pack, call, persona, texts, story_name):
    index = next(i for i, entry in enumerate(pack.story) if entry["id"] == call["owner"])
    if call["kind"] == "narration":
        inputs = [i for i in range(index) if pack.story[i]["message_type"] == "Input"]
        if not inputs:
            raise CaseSetError(f"call {call['id']}: no Input before the Narration it wrote")
        input_index = inputs[-1]
        input_text = pack.story[input_index]["text"]
        last_text = call["messages"][-1]["text"] if call["messages"] else ""
        if input_text.strip()[:100] not in last_text:
            raise CaseSetError(f"call {call['id']}: its request does not hold the Input before it")
        previous = pack.story[:input_index]
    elif call["kind"] == "options":
        input_text = None
        previous = pack.story[: index + 1]
    else:
        input_text = None
        previous = pack.story[:index]
    request = json.loads(call["raw_request_json"] or "{}")
    try:
        perspective, tense = trial.person_and_tense_of(pack.setup["posture"])
    except trial.TrialError as error:
        raise CaseSetError(str(error)) from error
    item = {
        "narrator_mode": pack.setup["narrator_mode"],
        "perspective": perspective,
        "tense": tense,
        "persona": persona,
        **texts,
        "input": input_text,
        "previous": [{"kind": message_kind(entry), "text": entry["text"]} for entry in previous],
    }
    if call["kind"] == "options":
        item["option_count"] = option_count_of_pack(pack)
        item["scene"] = scene_of_options_call(call)
    return case_dict(
        f"{call['kind']}-{call['id']}",
        call["kind"],
        call["agent_name"],
        story_name,
        call["id"],
        request.get("max_tokens"),
        [{"role": m["role"], "content": m["text"]} for m in call["messages"]],
        item=item,
    )


def stored_calls_of_database(path):
    """The Narrator records ``narrator`` for a Narration and an Impersonate Input alike, so the
    story of every Game of the database comes along for ``trial.call_kind``."""
    conn = sqlite3.connect(f"file:{Path(path).resolve()}?mode=ro", uri=True)
    try:
        calls = trial.rows(conn, "select * from llm_messages order by id")
        story = [
            entry
            for game in trial.rows(conn, "select id from games order by id")
            for entry in trial.story_rows(conn, game["id"])
        ]
    finally:
        conn.close()
    return calls, story


def stored_calls_of(path, binary=None, data_dir=None):
    path = Path(path)
    if path.suffix == ".jsonl":
        return read_jsonl(path), [], "/".join(path.resolve().parts[-4:-1])
    try:
        if path.suffix == ".json":
            source = game_export.StaticExportSource(game_export.load_export_file(path))
            calls, story = source.all_games_calls_and_story()
            return calls, story, path.stem
        if game_export.detect_db_kind(path, binary=binary) == "go":
            go_bin = game_export.require_go_binary(binary)
            source = game_export.GoExportSource(go_bin, path, data_dir=data_dir)
            calls, story = source.all_games_calls_and_story()
            return calls, story, path.stem
    except game_export.ExportError as error:
        raise CaseSetError(str(error)) from error
    calls, story = stored_calls_of_database(path)
    return calls, story, path.stem


def stored_call_case(call, kind, source_label):
    request = json.loads(call["raw_request_json"])
    return case_dict(
        f"{kind}-{source_label}-{call['id']}",
        kind,
        call["agent_name"],
        source_label,
        call["id"],
        request.get("max_tokens"),
        [{"role": m["role"], "content": m["content"]} for m in request["messages"]],
    )


def build_from_calls(sources, kinds=CALL_CASE_KINDS, binary=None, data_dir=None):
    unknown = set(kinds) - set(CALL_CASE_KINDS)
    if unknown:
        raise CaseSetError(f"stored calls give only {CALL_CASE_KINDS} cases, not {sorted(unknown)}")
    cases, seen = [], set()
    for source in sources:
        calls, story, label = stored_calls_of(source, binary=binary, data_dir=data_dir)
        for call in calls:
            if not call.get("raw_request_json"):
                continue
            try:
                trial.read_prompts(call)
            except trial.TrialError as error:
                raise CaseSetError(f"{source}: {error}") from error
            kind = trial.call_kind(call, story)
            if kind not in kinds:
                continue
            case = stored_call_case(call, kind, label)
            request_key = json.dumps([case["max_tokens"], case["messages"]], sort_keys=True)
            if request_key in seen:
                continue
            seen.add(request_key)
            cases.append(case)
    return cases


def build_from_pack(pack_folder, kinds=DEFAULT_PACK_CASE_KINDS, points=20, call_ids=None, personas=None):
    return pack_cases(load_pack(pack_folder), kinds, points, call_ids, personas)


def pack_cases(pack, kinds=DEFAULT_PACK_CASE_KINDS, points=20, call_ids=None, personas=None):
    unknown = set(kinds) - set(PACK_CASE_KINDS)
    if unknown:
        raise CaseSetError(f"a pack gives only {PACK_CASE_KINDS} cases, not {sorted(unknown)}")
    persona = persona_name(pack.setup["persona"], personas)
    story_name = "/".join(Path(pack.folder).resolve().parts[-3:])
    usable = [
        call
        for call in pack.calls
        if call["kind"] in kinds and not call["error_message"] and call["owner"] is not None
    ]
    if call_ids:
        by_id = {call["id"]: call for call in usable}
        missing = [call_id for call_id in call_ids if call_id not in by_id]
        if missing:
            raise CaseSetError(f"{pack.folder}: no usable call of kind {kinds} with id {missing}")
        chosen = [by_id[call_id] for call_id in call_ids]
    elif points is None:
        chosen = usable
    else:
        chosen = [
            call
            for kind in kinds
            for call in spread_evenly([c for c in usable if c["kind"] == kind], points)
        ]
    texts = world_texts(pack.setup.get("world"))
    return [story_case(pack, call, persona, texts, story_name) for call in chosen]


@dataclass(frozen=True)
class PackEvidence:
    """``outputs`` uses ``replay.py``'s row shape so the scorer reads a pack like a replayed trial;
    ``seconds`` is absent because packs record timestamps, not durations."""

    folder: Path
    version: str
    kinds: tuple
    setup: dict
    run: dict
    outputs: list
    failed_calls: int


def pack_output_row(job, call):
    usage = call["usage"]
    return replay.output_row(
        job,
        {
            "text": call["parsed_response"],
            "finish_reason": usage.get("finish"),
            "cost": usage.get("cost") or 0.0,
            "reasoning_tokens": usage.get("reasoning") or 0,
            "response": call["raw_response_json"],
        },
        seconds=None,
    )


def pack_evidence(pack, cases, kinds=DEFAULT_PACK_CASE_KINDS, version=PACK_VERSION):
    folder = Path(pack.folder).resolve()
    calls = {call["id"]: call for call in pack.calls}
    missing = sorted({case["source_call_id"] for case in cases} - set(calls))
    if missing:
        raise CaseSetError(f"{folder}: no call with id {missing} for these cases")
    jobs = [
        {
            "id": replay.job_id(case["case_id"], version, 1),
            "case_id": case["case_id"],
            "version": version,
            "repeat": 1,
        }
        for case in cases
    ]
    failed_calls = sum(
        1
        for call in pack.calls
        if call["kind"] in kinds and (call["error_message"] or call["owner"] is None)
    )
    return PackEvidence(
        folder=folder,
        version=version,
        kinds=tuple(kinds),
        setup=pack.setup,
        run=pack.run,
        outputs=[pack_output_row(job, calls[case["source_call_id"]]) for job, case in zip(jobs, cases)],
        failed_calls=failed_calls,
    )


def build_pack_scoring_inputs(pack_folder, kinds=DEFAULT_PACK_CASE_KINDS):
    pack = load_pack(pack_folder)
    cases = pack_cases(pack, kinds, points=None)
    return cases, pack_evidence(pack, cases, kinds)
