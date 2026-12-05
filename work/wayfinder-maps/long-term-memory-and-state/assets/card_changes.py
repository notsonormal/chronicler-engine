"""The card change writer: at each history cut of a stored story, a writer changes the cards.

The design is the Answer of ticket 07 of the long-term memory map. At each history cut, a
writer reads the Messages that leave and the current cards of the Characters and the Persona.
It answers a list of card changes. Each change names a card, a field, the passage it replaces
word for word (or a new relationship line), the new text, and the Message it comes from. A
change may touch only the role sentence, `scenario`, `secrets` and the relationship lines, and
only from a scene that the Character took part in.

A candidate is a JSON file with a `kind`:

- ``separate``: its own call at each cut. Who took part in each scene comes from stored memory
  entries of the same Messages (``--scenes``, the scene entries of ticket 16).
- ``joint``: the memory writer's call (the scene entries prompt) also answers the card changes.
  Who took part comes from the scene entries of the same answer.

The runner applies each change to the current cards in order. A change whose passage is not in
the current card fails the answer, which gets one more try (the engine rule of the shared
two-try call). When both tries fail, the cards stay as they were, and the Messages of the call
go to the next cut. A change from a scene the Character did not take part in is dropped and
listed; it does not fail the answer.

    T=work/wayfinder-maps/long-term-memory-and-state/assets/card_changes.py
    python3 $T run work/wayfinder-maps/long-term-memory-and-state/assets/candidates/card_changes_separate.json --runs 3
    python3 $T report tmp/ltm24/card_changes_separate-r1
    python3 $T size work/wayfinder-maps/long-term-memory-and-state/assets/candidates/card_changes_joint.json

``--stub <answers.json>`` replaces the model with recorded answers, so a run costs nothing.

The key: the tool reads only ``OPENCODE_GO_API_KEY`` (through memory_test.api_key), and only
when no stub is given. It never prints or stores the key.
"""

from __future__ import annotations

import argparse
import copy
import json
import re
import sys
import uuid
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import card_probe  # noqa: E402  (the minimal cards of ticket 10)
import memory_test  # noqa: E402  (the model client, the pack and the scene entry reader)
from memory_test import ROOT, tokens_of  # noqa: E402

DEFAULT_PACK = ROOT / "~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1"
DEFAULT_OUT = ROOT / "tmp/ltm24"
DEFAULT_SCENES = HERE / "scene-entries/memory/scene_entries-r1"
KINDS = ("separate", "joint")
FIELDS = ("role", "scenario", "secrets", "relationship")
FIELD_LABELS = {"role": "Role", "scenario": "Scenario", "secrets": "Secrets"}
RANGE_RE = re.compile(r"Messages #(\d+) to #(\d+)")


class Refused(Exception):
    """An answer the runner refuses: the try fails, as an unreadable answer does."""


# ---------------------------------------------------------------- the cards


def starting_cards(pack_folder):
    """The cards of the cast and the Persona at the start of the story.

    A Character card holds the minimal form of ticket 10: the role sentence at the head of
    `description`, `scenario` with the secrets cut out, `secrets`, and one line toward each
    person. A field with no text is None, and only a relationship line can be added, so a
    card with no `secrets` never gets one. The Persona's `description` is a look with no role
    sentence, and the Persona has no secrets and no relationship lines.
    """
    spec = json.loads(card_probe.CARDS.read_text(encoding="utf-8"))["minimal"]
    raw = card_probe.load_cards()
    fill = card_probe.fill
    cards = {}
    for cid in card_probe.ORDER:
        card = raw[cid]
        scenario, secrets = card_probe.minimal_scenario_and_secrets(cid, card, spec[cid])
        role = card["description"].split("Appearance:", 1)[0].strip()
        cards[card["name"]] = {
            "role": fill(role),
            "scenario": fill(scenario.strip()),
            "secrets": fill(" ".join(secrets)) or None,
            "relationships": [
                {"with": raw[r["with"]]["name"], "text": fill(r["static"])}
                for r in card.get("relationships", [])
            ],
            "persona": False,
        }
    setup = json.loads((Path(pack_folder) / "setup.json").read_text(encoding="utf-8"))
    persona_file = ROOT / "data/personas" / f"{setup['persona']}.json"
    persona = json.loads(persona_file.read_text(encoding="utf-8"))
    cards[persona["name"]] = {
        "role": None,
        "scenario": fill(persona["scenario"]),
        "secrets": None,
        "relationships": [],
        "persona": True,
    }
    return cards


def render_cards(cards):
    """The changeable fields of every card, as the writer reads them."""
    parts = []
    for name, card in cards.items():
        head = f"--- {name} (the player character) ---" if card["persona"] else f"--- {name} ---"
        lines = [head]
        for field, label in FIELD_LABELS.items():
            if card[field]:
                lines.append(f"{label}: {card[field]}")
        if card["relationships"]:
            lines.append("Relationships:")
            lines += [f"- {line['with']}: {line['text']}" for line in card["relationships"]]
        else:
            lines.append("Relationships: (none)")
        parts.append("\n".join(lines))
    return "\n\n".join(parts)


# ---------------------------------------------------------------- the changes


def read_changes(items):
    """The card changes of an answer, checked for their fields. Raises Refused."""
    if not isinstance(items, list):
        raise Refused("the answer has no list of card changes")
    changes = []
    for index, item in enumerate(items, 1):
        if not isinstance(item, dict):
            raise Refused(f"change {index} is not an object")
        for field, kind in (("card", str), ("field", str), ("replaces", str), ("text", str)):
            if not isinstance(item.get(field), kind):
                raise Refused(f"change {index} has no text `{field}`")
        if not isinstance(item.get("message"), int) or isinstance(item.get("message"), bool):
            raise Refused(f"change {index} names no Message number")
        if item["field"] not in FIELDS:
            raise Refused(f"change {index} names the field `{item['field']}`, which cannot change")
        if item["field"] == "relationship" and not isinstance(item.get("with"), str):
            raise Refused(f"change {index} changes a relationship line and names no person")
        changes.append(
            {"card": item["card"], "field": item["field"], "with": item.get("with") or None,
             "replaces": item["replaces"], "text": item["text"], "message": item["message"]}
        )
    return changes


def scene_of(scenes, message):
    """The scene entry that holds the Message, or None."""
    for scene in scenes:
        if scene["from"] <= message <= scene["to"]:
            return scene
    return None


def apply_changes(cards, changes, first, last, scenes):
    """Apply the changes in order to a copy of the cards.

    Returns the new cards, the applied changes (each with the field text before and after)
    and the dropped changes (each with its reason). Raises Refused when a change cannot apply:
    its passage is not in the current card, it names a card, a field or a Message outside the
    call, or it adds a line that is not a new relationship line.
    """
    cards = copy.deepcopy(cards)
    applied, dropped = [], []
    for index, change in enumerate(changes, 1):
        name = change["card"]
        if name not in cards:
            raise Refused(f"change {index} names `{name}`, who has no card")
        if not first <= change["message"] <= last:
            raise Refused(f"change {index} names #{change['message']}, outside #{first} to #{last}")
        scene = scene_of(scenes, change["message"])
        if scene is None:
            dropped.append({**change, "reason": f"no scene entry holds #{change['message']}"})
            continue
        if name not in scene["took_part"]:
            dropped.append({
                **change,
                "reason": f"{name} did not take part in the scene of #{scene['from']} to #{scene['to']}",
            })
            continue
        card = cards[name]
        if change["replaces"]:
            change = placed(card, change)
        if change["field"] == "relationship":
            before, after = apply_to_relationship(cards, name, change, index)
        else:
            text = card[change["field"]]
            if text is None:
                raise Refused(f"change {index}: the card of {name} has no {change['field']}")
            if not change["replaces"]:
                raise Refused(f"change {index} names no passage of {name}'s {change['field']}")
            if change["replaces"] not in text:
                raise Refused(
                    f"change {index}: the passage is not in {name}'s {change['field']}: "
                    f"{change['replaces'][:80]!r}"
                )
            before, after = text, text.replace(change["replaces"], change["text"], 1).strip()
            card[change["field"]] = after
        applied.append({**change, "before": before, "after": after})
    return cards, applied, dropped


def placed(card, change):
    """The change aimed at the field that holds its passage: the named field first, then any other.

    The design asks for the passage word for word, and the field follows from where it is. In
    the first runs on story A, the writer copied Louise's goal word for word from her `scenario`
    and named it a line toward Julian, and both tries failed. A passage found nowhere keeps the
    named field, so the refusal names it. `named_field` records a field the writer named wrongly.
    """
    named = (change["field"], change["with"] if change["field"] == "relationship" else None)
    places = [named, ("role", None), ("scenario", None), ("secrets", None)]
    places += [("relationship", line["with"]) for line in card["relationships"]]
    for field, person in places:
        if field == "relationship":
            text = next((line["text"] for line in card["relationships"] if line["with"] == person), None)
        else:
            text = card[field]
        if text and change["replaces"] in text:
            if (field, person) == named:
                return change
            return {**change, "field": field, "with": person, "named_field": change["field"]}
    return change


def apply_to_relationship(cards, name, change, index):
    """Replace a passage of a relationship line, or add a new line. Returns the line before and after."""
    person = change["with"]
    if person == name or person not in cards:
        raise Refused(f"change {index}: {name} cannot have a relationship line toward `{person}`")
    lines = cards[name]["relationships"]
    line = next((item for item in lines if item["with"] == person), None)
    if not change["replaces"]:
        if line is not None:
            raise Refused(
                f"change {index} adds a line toward {person}, but {name}'s card has one: "
                "name the passage it replaces"
            )
        if not change["text"].strip():
            raise Refused(f"change {index} adds an empty relationship line")
        lines.append({"with": person, "text": change["text"].strip()})
        return None, change["text"].strip()
    if line is None:
        raise Refused(f"change {index}: {name}'s card has no line toward {person}")
    if change["replaces"] not in line["text"]:
        raise Refused(
            f"change {index}: the passage is not in {name}'s line toward {person}: "
            f"{change['replaces'][:80]!r}"
        )
    before = line["text"]
    line["text"] = before.replace(change["replaces"], change["text"], 1).strip()
    return before, line["text"]


# ---------------------------------------------------------------- the candidates and the calls


def load_candidate(path):
    candidate = json.loads(Path(path).read_text(encoding="utf-8"))
    for field in ("name", "kind", "writer_system", "writer_user"):
        if field not in candidate:
            raise SystemExit(f"candidate {path} has no `{field}`")
    if candidate["kind"] not in KINDS:
        raise SystemExit("kind must be one of " + ", ".join(f"`{k}`" for k in KINDS))
    return candidate


def stored_scenes(folder):
    """Every scene entry of a stored `append_cut` run, oldest first."""
    entries = []
    for path in Path(folder).glob("cut-*.json"):
        entries += json.loads(path.read_text(encoding="utf-8"))["entries"]
    return sorted(entries, key=lambda e: e["from"])


def render_scene_heads(scenes, first, last):
    """The range, place and people of each stored scene that overlaps the Messages."""
    lines = []
    for scene in scenes:
        if scene["to"] < first or scene["from"] > last:
            continue
        people = ", ".join(scene["took_part"]) or "nobody of the cast"
        lines.append(f"[#{scene['from']}-#{scene['to']}] {scene['place']}. Took part: {people}.")
    return "\n".join(lines) or "(no stored scene entry holds these Messages)"


def writer_messages(pack, candidate, cards, part, scenes, previous_entry):
    persona, cast = pack.cast()
    user = candidate["writer_user"].format(
        persona=persona,
        cast=", ".join([persona] + cast),
        cards=render_cards(cards),
        scenes=render_scene_heads(scenes, part[0]["id"], part[-1]["id"]),
        previous_entry=(
            memory_test.render_scene(previous_entry) if previous_entry
            else "(none: these are the first Messages of the story)"
        ),
        entries=pack.transcript(part),
        first=part[0]["id"],
        last=part[-1]["id"],
    )
    return [{"role": "system", "content": candidate["writer_system"]}, {"role": "user", "content": user}]


def read_answer(candidate, text, cards, first, last, scenes):
    """The scene entries, the new cards, the applied and the dropped changes. Raises Refused."""
    data = memory_test.answer_json(text)
    if not isinstance(data, dict):
        raise Refused("the tool cannot read the answer as one JSON object")
    entries = []
    if candidate["kind"] == "joint":
        entries = memory_test.parse_scene_answer(text)
        if entries is None:
            raise Refused("the answer has no readable scene entries")
        scenes = entries
        changes = read_changes(data.get("card_changes"))
    else:
        changes = read_changes(data.get("changes"))
    new_cards, applied, dropped = apply_changes(cards, changes, first, last, scenes)
    return entries, new_cards, applied, dropped


def writer_call(model, candidate, messages, cards, part, scenes):
    """One writer call with the engine's second try. Returns its record and the new cards."""
    first, last = part[0]["id"], part[-1]["id"]
    tries = []
    result = None
    for _ in range(2):
        answer = model.call_full(messages, candidate.get("max_tokens", 2048))
        failed = None
        if answer["finish_reason"] == "length":
            failed = "cut off at the response length"
        else:
            try:
                result = read_answer(candidate, answer["content"], cards, first, last, scenes)
            except Refused as refusal:
                failed = str(refusal)
        tries.append({"failed": failed, "finish_reason": answer["finish_reason"],
                      "prompt_tokens": answer["prompt"], "completion_tokens": answer["completion"],
                      "answer": answer["content"]})
        if not failed:
            break
    entries, new_cards, applied, dropped = result if not failed else ([], cards, [], [])
    record = {
        "first": first,
        "last": last,
        "failed": failed,
        "tries": len(tries),
        "prompt_tokens": sum(t["prompt_tokens"] for t in tries),
        "completion_tokens": sum(t["completion_tokens"] for t in tries),
        "answer": tries[-1]["answer"],
        "failed_tries": [t for t in tries if t["failed"]],
        "changes": applied,
        "dropped": dropped,
        "entries": entries,
    }
    return record, new_cards


def cut_parts(pack, start, oldest):
    """The Messages from `start` up to the cut, at most one history space of them."""
    pending, size = [], 0
    for entry in pack.story:
        if start <= entry["id"] < oldest:
            size += tokens_of(entry["text"])
            if pending and size > memory_test.HISTORY_SPACE:
                break
            pending.append(entry)
    return pending


def run_writer(pack, candidate, model, folder, cards, scenes):
    """Run the writer at every history cut of the pack. Returns the record of each call.

    Each cut writes `cut-<cut>.json` and `cards-<cut>.json`, so a run that stopped starts again
    at the first cut it has not written. A failed call leaves the cards as they were, and its
    Messages go to the next cut.
    """
    folder = Path(folder)
    folder.mkdir(parents=True, exist_ok=True)
    (folder / "cards-start.json").write_text(json.dumps(cards, indent=1), encoding="utf-8")
    records, entries = [], []
    start = pack.story[0]["id"]
    for oldest in pack.cuts(max(pack.narration)):
        part = cut_parts(pack, start, oldest)
        if not part:
            continue
        record_path, cards_path = folder / f"cut-{oldest}.json", folder / f"cards-{oldest}.json"
        if record_path.exists() and cards_path.exists():
            record = json.loads(record_path.read_text(encoding="utf-8"))
            cards = json.loads(cards_path.read_text(encoding="utf-8"))
        else:
            previous = entries[-1] if entries else None
            messages = writer_messages(pack, candidate, cards, part, scenes, previous)
            record, cards = writer_call(model, candidate, messages, cards, part, scenes)
            record["cut"] = oldest
            for change in record["changes"]:
                change["cut"] = oldest
            record_path.write_text(json.dumps(record, indent=1), encoding="utf-8")
            cards_path.write_text(json.dumps(cards, indent=1), encoding="utf-8")
        records.append(record)
        if not record["failed"]:
            entries += record["entries"]
            start = record["last"] + 1
    changes = [change for record in records for change in record["changes"]]
    (folder / "changes.json").write_text(json.dumps(changes, indent=1), encoding="utf-8")
    return records


def run_cost(model, records):
    return {
        **model.cost,
        "writer_calls": len(records),
        "failed_writer_calls": sum(1 for r in records if r["failed"]),
        "failed_tries": sum(len(r["failed_tries"]) for r in records),
        "changes": sum(len(r["changes"]) for r in records),
        "dropped": sum(len(r["dropped"]) for r in records),
    }


# ---------------------------------------------------------------- the stub model


class StubModel:
    """Recorded answers in place of the model, so a run costs nothing.

    The answers file maps the Message range of a call (`"524-548"`) to the answers of its
    tries, in order. An answer is a JSON value, sent as its JSON text, or a string, sent as it
    is (for an answer the tool cannot read). The token counts are the sizes of the prompt and
    the answer at `memory_test.CHARS_PER_TOKEN`.
    """

    def __init__(self, path):
        self.answers = {k: list(v) for k, v in json.loads(Path(path).read_text(encoding="utf-8"))["calls"].items()}
        self.cost = {"calls": 0, "prompt": 0, "cached": 0, "completion": 0, "failed": 0}

    def call_full(self, messages, max_tokens):
        match = RANGE_RE.search(messages[-1]["content"])
        if not match:
            raise SystemExit("stub: the prompt names no `Messages #<first> to #<last>`")
        key = f"{match.group(1)}-{match.group(2)}"
        if not self.answers.get(key):
            raise SystemExit(f"stub: no recorded answer left for Messages #{key}")
        answer = self.answers[key].pop(0)
        content = answer if isinstance(answer, str) else json.dumps(answer, indent=1)
        prompt = sum(tokens_of(m["content"]) for m in messages)
        completion = tokens_of(content)
        self.cost["calls"] += 1
        self.cost["prompt"] += prompt
        self.cost["completion"] += completion
        return {"content": content, "finish_reason": "stop", "prompt": prompt, "completion": completion}


# ---------------------------------------------------------------- the report


def quote(text):
    return "> " + text.strip().replace("\n", "\n> ") if text.strip() else "> (removed)"


def change_lines(change, pack):
    where = change["field"] if change["field"] != "relationship" else f"line toward {change['with']}"
    if change.get("named_field"):
        where += f"; the writer named the field {change['named_field']}"
    lines = [f"#### {change['card']}, {where} (from #{change['message']})", ""]
    if change["field"] == "relationship" and change.get("before") is None and not change["replaces"]:
        lines += ["New line:", "", quote(change["text"]), ""]
    else:
        lines += ["Replaces:", "", quote(change["replaces"]), "", "With:", "", quote(change["text"]), ""]
    message = pack.by_id.get(change["message"]) if pack else None
    if message:
        lines += [
            f"<details><summary>Message #{change['message']} ({pack.label(message)})</summary>",
            "",
            message["text"].strip(),
            "",
            "</details>",
            "",
        ]
    return lines


def card_lines(name, card, start):
    lines = [f"### {name}", ""]
    for field, label in FIELD_LABELS.items():
        if card[field] is None:
            continue
        lines += [f"**{label}:** {card[field]}", ""]
        if card[field] != start[field]:
            lines += [f"<details><summary>The author's {field}</summary>", "", start[field], "", "</details>", ""]
    authored = {line["with"]: line["text"] for line in start["relationships"]}
    if card["relationships"]:
        lines += ["**Relationships:**", ""]
        for line in card["relationships"]:
            mark = ""
            if line["with"] not in authored:
                mark = " *(new)*"
            elif authored[line["with"]] != line["text"]:
                mark = f" *(changed; the author wrote: {authored[line['with']]})*"
            lines.append(f"- {line['with']}: {line['text']}{mark}")
        lines.append("")
    return lines


def write_report(folder, pack):
    """`report.md` in a run folder: each cut's changes beside the passage they replace, and
    the cards after the last cut, for the owner to read."""
    folder = Path(folder)
    records = sorted(
        (json.loads(p.read_text(encoding="utf-8")) for p in folder.glob("cut-*.json")),
        key=lambda r: r["cut"],
    )
    start = json.loads((folder / "cards-start.json").read_text(encoding="utf-8"))
    cost_path = folder / "cost.json"
    cost = json.loads(cost_path.read_text(encoding="utf-8")) if cost_path.exists() else {}
    lines = [
        f"# The card changes of {folder.name}",
        "",
        f"Writer calls: {len(records)}. Failed calls: {sum(1 for r in records if r['failed'])}. "
        f"Failed tries: {sum(len(r['failed_tries']) for r in records)}. "
        f"Changes: {sum(len(r['changes']) for r in records)}. "
        f"Dropped changes: {sum(len(r['dropped']) for r in records)}.",
        f"Prompt tokens: {cost.get('prompt', sum(r['prompt_tokens'] for r in records)):,}. "
        f"Cached: {cost.get('cached', 0):,}. "
        f"Completion tokens: {cost.get('completion', sum(r['completion_tokens'] for r in records)):,}.",
        "",
    ]
    for record in records:
        lines += [f"## History cut at #{record['cut']}: Messages #{record['first']} to #{record['last']}", ""]
        if record["failed"]:
            lines += [f"The writer call failed: {record['failed']}. The cards stay as they were, "
                      "and its Messages go to the next cut.", ""]
        elif not record["changes"]:
            lines += ["No card change.", ""]
        for change in record["changes"]:
            lines += change_lines(change, pack)
        for change in record["dropped"]:
            where = change["field"] if change["field"] != "relationship" else f"line toward {change['with']}"
            lines += [f"Dropped: {change['card']}, {where} (from #{change['message']}): {change['reason']}.", "",
                      "Replaces:", "", quote(change["replaces"]), "", "With:", "", quote(change["text"]), ""]
        for index, failed in enumerate(record["failed_tries"], 1):
            lines += [f"<details><summary>Failed try {index}: {failed['failed']}</summary>", "",
                      "```", failed["answer"], "```", "", "</details>", ""]
    last = json.loads((folder / f"cards-{records[-1]['cut']}.json").read_text(encoding="utf-8")) if records else start
    lines += ["## The cards after the last cut", ""]
    for name, card in last.items():
        lines += card_lines(name, card, start[name])
    path = folder / "report.md"
    path.write_text("\n".join(lines), encoding="utf-8")
    return path, records, cost


# ---------------------------------------------------------------- the commands


def run_command(args):
    candidate = load_candidate(args.candidate)
    pack = memory_test.Pack(args.pack)
    scenes = stored_scenes(args.scenes) if candidate["kind"] == "separate" else []
    for number in range(args.first_run, args.first_run + args.runs):
        folder = Path(args.out) / f"{candidate['name']}-r{number}"
        if args.stub:
            model = StubModel(args.stub)
        else:
            session = f"ltm24-{candidate['name']}-r{number}-{uuid.uuid4().hex[:8]}"
            model = memory_test.Model(args.model, args.temperature, session)
        records = run_writer(pack, candidate, model, folder, starting_cards(pack.folder), scenes)
        cost = run_cost(model, records)
        (folder / "cost.json").write_text(json.dumps(cost, indent=1), encoding="utf-8")
        path, _, _ = write_report(folder, pack)
        print(f"{folder.name}: {cost}\n  wrote {path}")


def report_command(args):
    pack = memory_test.Pack(args.pack)
    print("| Run | Writer calls | Failed calls | Failed tries | Changes | Dropped | Prompt tokens | Completion tokens |")
    print("|---|---|---|---|---|---|---|---|")
    for folder in args.folders:
        path, records, cost = write_report(folder, pack)
        print(
            f"| {Path(folder).name} | {len(records)} | {sum(1 for r in records if r['failed'])} | "
            f"{sum(len(r['failed_tries']) for r in records)} | {sum(len(r['changes']) for r in records)} | "
            f"{sum(len(r['dropped']) for r in records)} | {cost.get('prompt', 0):,} | {cost.get('completion', 0):,} |"
        )
    print("\nwrote report.md in each folder")


def size_command(args):
    """The prompt size of each call at the starting cards, when no call fails. No model call."""
    candidate = load_candidate(args.candidate)
    pack = memory_test.Pack(args.pack)
    scenes = stored_scenes(args.scenes)
    cards = starting_cards(pack.folder)
    start, total = pack.story[0]["id"], 0
    previous = None
    print("| Cut | Messages | Message tokens | Card tokens | Prompt tokens |")
    print("|---|---|---|---|---|")
    for oldest in pack.cuts(max(pack.narration)):
        part = cut_parts(pack, start, oldest)
        messages = writer_messages(pack, candidate, cards, part, scenes, previous)
        prompt = sum(tokens_of(m["content"]) for m in messages)
        total += prompt
        print(f"| #{oldest} | #{part[0]['id']}-#{part[-1]['id']} ({len(part)}) | "
              f"{sum(tokens_of(e['text']) for e in part)} | {tokens_of(render_cards(cards))} | {prompt} |")
        held = [s for s in scenes if part[0]["id"] <= s["from"] <= part[-1]["id"]]
        previous = held[-1] if held else previous
        start = part[-1]["id"] + 1
    print(f"\nPrompt tokens of one run, no failed try: {total:,}")


def main():
    parser = argparse.ArgumentParser(description=__doc__.split("\n\n")[0])
    sub = parser.add_subparsers(dest="command", required=True)
    run = sub.add_parser("run", help="run a candidate at every history cut of the pack")
    run.add_argument("candidate")
    run.add_argument("--runs", type=int, default=1)
    run.add_argument("--first-run", type=int, default=1)
    run.add_argument("--pack", default=str(DEFAULT_PACK))
    run.add_argument("--out", default=str(DEFAULT_OUT))
    run.add_argument("--scenes", default=str(DEFAULT_SCENES),
                     help="the stored scene entries that name who took part (`separate` only)")
    run.add_argument("--stub", help="recorded answers in place of the model (no paid call)")
    run.add_argument("--model", default="deepseek-v4.1-flash")
    run.add_argument("--temperature", type=float, default=0.0)
    rep = sub.add_parser("report", help="write report.md in each run folder and print the counts")
    rep.add_argument("folders", nargs="+")
    rep.add_argument("--pack", default=str(DEFAULT_PACK))
    size = sub.add_parser("size", help="the prompt size of each call of a candidate, with no call")
    size.add_argument("candidate")
    size.add_argument("--pack", default=str(DEFAULT_PACK))
    size.add_argument("--scenes", default=str(DEFAULT_SCENES))
    args = parser.parse_args()
    {"run": run_command, "report": report_command, "size": size_command}[args.command](args)


if __name__ == "__main__":
    main()
