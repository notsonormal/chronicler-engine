"""The builders of the cases of a case set: from a reading pack of ``scripts/trial.py``, and
from the labelled Quantifier cases of issue 73.

A Narration or Impersonate case set is made from a pack, read with that script's own
pack code. This is the command for the case sets of the Autoplay runs that wait for
issue 78::

    python scripts/eval/loop.py cases from-pack <pack folder> --name <set name> \\
        --source-commit <commit the Autoplay run played> [--kinds narration,impersonate] \\
        [--points 20] [--call-ids 39,57]

``--points`` picks that many calls of each kind, spread evenly over the story.
``case_sets.py`` stores what the builders give.
"""

from __future__ import annotations

import json
import sys
from pathlib import Path

from case_sets import CaseSetError
from files import read_jsonl
from quantifier import map_of_request

EVAL_DIR = Path(__file__).resolve().parent
sys.path.append(str(EVAL_DIR.parent))

import trial  # noqa: E402

PERSONAS = EVAL_DIR.parents[1] / "data/personas"
PACK_CASE_KINDS = ("narration", "impersonate")
DEFAULT_SKIP = 5


def quantifier_case(stored):
    request = stored["request"]
    messages = [{"role": m["role"], "content": m["content"]} for m in request["messages"]]
    system = next((m["content"] for m in messages if m["role"] == "system"), "")
    user = "\n\n".join(m["content"] for m in messages if m["role"] != "system")
    return {
        "case_id": stored["case"],
        "kind": "quantifier",
        "role": "quantifier",
        "story": "/".join(Path(stored["run"]).parts[-2:]),
        "source_call_id": int(stored["call_id"]),
        "max_tokens": request["max_tokens"],
        "messages": messages,
        "quantifier": map_of_request(system, user),
    }


def build_issue73_quantifier(cases_path):
    return [quantifier_case(stored) for stored in read_jsonl(cases_path)]


def persona_name(persona_key, personas=PERSONAS):
    path = Path(personas) / f"{persona_key}.json"
    if path.exists():
        return json.loads(path.read_text(encoding="utf-8")).get("name") or persona_key
    return persona_key


def spread_evenly(calls, points, skip=DEFAULT_SKIP):
    pool = calls[skip:] if len(calls) - skip >= points else calls
    if len(pool) <= points:
        return list(pool)
    if points == 1:
        return [pool[len(pool) // 2]]
    return [pool[round(index * (len(pool) - 1) / (points - 1))] for index in range(points)]


def message_kind(entry):
    return "input" if entry["message_type"] == "Input" else "narration"


def story_case(pack, call, persona, story_name):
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
    else:
        input_text = None
        previous = pack.story[:index]
    request = json.loads(call["raw_request_json"] or "{}")
    try:
        perspective, tense = trial.person_and_tense_of(pack.setup["posture"])
    except trial.TrialError as error:
        raise CaseSetError(str(error)) from error
    return {
        "case_id": f"{call['kind']}-{call['id']}",
        "kind": call["kind"],
        "role": call["agent_name"],
        "story": story_name,
        "source_call_id": call["id"],
        "max_tokens": request.get("max_tokens"),
        "messages": [{"role": m["role"], "content": m["text"]} for m in call["messages"]],
        "item": {
            "narrator_mode": pack.setup["narrator_mode"],
            "perspective": perspective,
            "tense": tense,
            "persona": persona,
            "input": input_text,
            "previous": [{"kind": message_kind(entry), "text": entry["text"]} for entry in previous],
        },
    }


def build_from_pack(pack_folder, kinds=PACK_CASE_KINDS, points=20, call_ids=None, personas=PERSONAS):
    unknown = set(kinds) - set(PACK_CASE_KINDS)
    if unknown:
        raise CaseSetError(f"a pack gives only {PACK_CASE_KINDS} cases, not {sorted(unknown)}")
    pack_folder = Path(pack_folder)
    pack = trial.load_pack(pack_folder)
    persona = persona_name(pack.setup["persona"], personas)
    story_name = "/".join(pack_folder.resolve().parts[-3:])
    usable = [
        call
        for call in pack.calls
        if call["kind"] in kinds and not call["error_message"] and call["owner"] is not None
    ]
    if call_ids:
        by_id = {call["id"]: call for call in usable}
        missing = [call_id for call_id in call_ids if call_id not in by_id]
        if missing:
            raise CaseSetError(f"{pack_folder}: no usable call of kind {kinds} with id {missing}")
        chosen = [by_id[call_id] for call_id in call_ids]
    else:
        chosen = [
            call
            for kind in kinds
            for call in spread_evenly([c for c in usable if c["kind"] == kind], points)
        ]
    return [story_case(pack, call, persona, story_name) for call in chosen]
