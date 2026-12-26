"""Run a test setup through Autoplay on a probe server and write its reading pack.

A trial fixes a World, a Persona, a mode, a posture, four prompt presets and
two Connections in one JSON file under ``scripts/trial_setups/``. This script
applies that setup through the HTTP routes, plays Autoplay until the Budget or
the token limit, restarts a run that a filtered answer ended, and writes one
reading pack for each repeat. The optional field ``options_always_on`` sets
"Generate options after each narration" of the new Game. Without it, the Game takes
the value of its World. The optional field ``history_tokens`` is the only
place that sets the history size of the Connections of a call that writes a
Narration, an Impersonate Input or an event Narration. The script writes it in the
probe DB before the run, or removes the size when the field is absent, so the
default applies. The pack shows the size. The optional field ``scenario`` names a
starting scenario of the World, and the script switches the opening Message of the
new Game to that scenario's Swipe before Autoplay starts. The optional field
``authors_note`` is the Author's Note of the new Game, which steers a story, for example
off the map of the World.

    python scripts/trial.py run scripts/trial_setups/redmist_julian.json
    python scripts/trial.py export tmp/pf18/redmist_julian/trial-1
    python scripts/trial.py compare tmp/pf18/redmist_julian/trial-*
    python scripts/trial.py rebuild tmp/pf18/redmist_julian/trial-1 --db db/x.db
    python scripts/trial.py resume tmp/pf18/redmist_julian/trial-1 --db db/x.db

``run`` needs a probe server (see ``/chronicler-ui-investigator``) and reads its
DB directly. It reads only the calls of the Game it plays. ``llm_messages`` keeps
the newest 1,000 rows over all Games, so ``run`` copies each new row of its Game
into ``calls.jsonl`` while the trial plays. ``run`` refuses to write into an
existing ``trial-{repeat}`` folder. The client writes ``story.json`` and
``run.json`` after the last Cycle, so a client that dies leaves a pack without
them. ``rebuild`` writes both from the DB, adds the rows of the pack's Game that
are still in the DB to ``calls.jsonl``, and exports the pack.

For a World with ``objectives.json`` the pack also holds ``objectives.json``: for each
Objective the Message where it became current and where it was done, its Narrations,
counted from the Messages and checked against the count in the Swipe state, and for a done
Objective its ``quote`` from the Swipe state, the Message that holds it (``quote_at``) and
its age in Messages (``quote_age``). ``pack.md`` has a Quote column that flags a quote older
than 4 Messages as stale and lists the quote texts under the table. ``export_pack`` writes
it, so ``run``, ``export``, ``rebuild`` and ``blind_playtest.py`` all do.

``resume`` needs the probe server too, and a pack with ``run.json``: run
``rebuild`` first on a pack that a dead client left. It plays the stopped Game of
the pack into the same pack until the Game has played the Budget of the pack's
``setup.json``. It does not set the Connections, so the probe server must still
hold the ones that the setup names. The token limit and the restart limit count
from the start of each ``resume``, not over the whole Game. ``run.json`` describes
the last pass. Its ``resumed_after`` list holds one entry for each earlier pass:
the Cycles played, tokens, seconds and restarts of that pass, and how it stopped.
"""

from __future__ import annotations

import argparse
import contextlib
import copy
import difflib
import html
import json
import os
import re
import sqlite3
import statistics
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from dataclasses import dataclass
from datetime import datetime, timezone
from enum import Enum
from pathlib import Path
from typing import Callable, NamedTuple

import engine_checkout
import game_export


DEFAULT_BASE = "http://127.0.0.1:3001"
DEFAULT_DB = "db/chronicler_3001.db"
DEFAULT_TOKEN_LIMIT = 6_000_000
DEFAULT_RESTART_LIMIT = 5
DEFAULT_TIMEOUT = 3600

# Mirrors `Budget::MAX` in `src/application/autoplay/budget.rs`.
BUDGET_MAX = 100
# Mirrors `Budget::DEFAULT` of the same file.
BUDGET_DEFAULT = 10

# Mirrors `DEFAULT_MAX_HISTORY_TOKENS` in `src/domain/model/settings.rs`.
HISTORY_TOKENS_DEFAULT = 24_576
# `CHARS_PER_TOKEN` of `src/application/prompting/token_budget.rs`.
CHARS_PER_TOKEN = 4

POLL_SECONDS = 2
IDLE_POLLS = 2
REQUEST_TIMEOUT = 30
GAME_HEADER = "X-Chronicler-Game"

SETUP_FIELDS = {
    "world",
    "persona",
    "mode",
    "perspective",
    "tense",
    "scenario",
    "authors_note",
    "options_always_on",
    "presets",
    "connections",
    "history_tokens",
    "cycles",
    "token_limit",
    "restart_limit",
    "repeats",
    "out",
}


class CallKind(NamedTuple):
    agent: str
    story: bool


CALL_KINDS = {
    "narration": CallKind("narrator", True),
    "impersonate": CallKind("narrator", True),
    "event-narration": CallKind("trigger", True),
    "quantifier": CallKind("quantifier", False),
    "objective-check": CallKind("objective_check", False),
    "options": CallKind("options", False),
    "memory": CallKind("memory", False),
}
STORY_AGENTS = frozenset(kind.agent for kind in CALL_KINDS.values() if kind.story)
STORY_KINDS = frozenset(name for name, kind in CALL_KINDS.items() if kind.story)
NON_STORY_KINDS = frozenset(name for name, kind in CALL_KINDS.items() if not kind.story)
NON_STORY_AGENTS = frozenset(
    kind.agent for kind in CALL_KINDS.values() if not kind.story
)


class Stop(Enum):
    def __new__(cls, key, words):
        member = object.__new__(cls)
        member._value_ = key
        member.words = words
        return member

    BUDGET = ("budget", "the run played its whole Budget")
    FILTERED = (
        "filtered",
        "a filtered story answer ended the run, and the script started it again",
    )
    TOKEN_LIMIT = (
        "token_limit",
        "the token limit of the trial was spent, so the script stopped the run",
    )
    RESTART_LIMIT = (
        "restart_limit",
        "each restart met the filter again, and the restart limit was reached",
    )
    FAILED = ("failed", "the run ended early, and no restart rule applied")
    TIMEOUT = (
        "timeout",
        "the run passed the `--timeout` of the script, so the script stopped it "
        "and sent `reset-busy`",
    )
    GAME_CHANGED = (
        "game_changed",
        "the active Game changed, so the probe server refused the script's request",
    )
    PROBE_REFUSED = (
        "probe_refused",
        "the probe server refused a request of the run, so the script stopped",
    )
    CLIENT_DIED = (
        "client_died",
        "the client of the trial died, so the script rebuilt the pack from the database",
    )


class TrialError(Exception):
    pass


class RouteRefused(TrialError):
    def __init__(self, request, status, body):
        super().__init__(f"{request.method} {request.path} answered {status}: {body[:500]}")
        self.status = status


class RunInterrupted(TrialError):
    def __init__(self, stop, message):
        super().__init__(message)
        self.stop = stop


class TrialRequest(NamedTuple):

    method: str
    path: str
    form: dict[str, str]


class StopDecision(NamedTuple):
    restart: bool
    reason: Stop


class Clock(NamedTuple):
    sleep: Callable[[float], None]
    now: Callable[[], float]


@dataclass(frozen=True)
class ProbeClient:
    base: str
    transport: Callable
    game_id: int | None = None

    def for_game(self, game_id):
        return ProbeClient(self.base, self.transport, game_id)

    def send(self, request, quiet=False):
        headers = game_header(self.game_id) if self.game_id is not None else {}
        status, body = self.transport(
            self.base, request.method, request.path, request.form, headers
        )
        if status != 200:
            raise RouteRefused(request, status, body)
        if not quiet:
            print(f"  {request.method} {request.path} -> 200")
        return body

    def send_during_run(self, request, quiet=False):
        try:
            return self.send(request, quiet)
        except RouteRefused as refusal:
            stop = Stop.GAME_CHANGED if refusal.status == 409 else Stop.PROBE_REFUSED
            raise RunInterrupted(stop, str(refusal)) from refusal

    def is_busy(self):
        body = self.send_during_run(TrialRequest("GET", "/debug/is_busy", None), quiet=True)
        return body.strip() == "true"

    def start_autoplay(self, cycles):
        self.send(TrialRequest("POST", "/autoplay", {"cycles": str(cycles)}), quiet=True)
        print(f"Autoplay {cycles} cycles started on Game {self.game_id}")

    def reset_busy(self):
        """Clears the failure line of the Game along with its busy state."""
        self.send_during_run(TrialRequest("POST", "/status/reset-busy", {}))


def http_request(base, method, path, form=None, headers=None):
    data = urllib.parse.urlencode(form).encode() if form is not None else None
    request = urllib.request.Request(
        base + path, data=data, method=method, headers=headers or {}
    )
    try:
        with urllib.request.urlopen(request, timeout=REQUEST_TIMEOUT) as answer:
            return answer.status, answer.read().decode()
    except urllib.error.HTTPError as refusal:
        return refusal.code, refusal.read().decode()


def rows(conn, sql, args=()):
    conn.row_factory = sqlite3.Row
    return [dict(row) for row in conn.execute(sql, args)]


def newest_game_id(conn):
    return rows(conn, "select coalesce(max(id), 0) as id from games")[0]["id"]


def newest_call_id(conn):
    return rows(conn, "select coalesce(max(id), 0) as id from llm_messages")[0]["id"]


def has_game_column(conn):
    return any(
        column["name"] == "game_id"
        for column in rows(conn, "pragma table_info(llm_messages)")
    )


def require_game_column(conn):
    if not has_game_column(conn):
        raise TrialError(
            "the database has no Game column in llm_messages; start the probe server "
            "once, so its engine migrates the database"
        )


def stored_failure(conn, game_id):
    """Read before a stop: `reset-busy` clears it."""
    found = rows(conn, "select failure from games where id = ?", (game_id,))
    return found[0]["failure"] if found else None


def story_rows(conn, game_id):
    return rows(
        conn,
        """select m.id, m.message_type, m.kind, m.timestamp, s.swipe_index, s.text,
                  s.event_header, s.impersonated, s.state, s.maker
           from messages m join message_swipes s on s.message_id = m.id
                and s.swipe_index = m.active_swipe_index
           where m.game_id = ? order by m.id""",
        (game_id,),
    )


# Copy of the SQL of `StoryReads::memory_entries_of` in `src/adapters/driven/storage/stories.rs`,
# without its `m.id < ?` bound.
def memory_entry_rows(conn, game_id):
    found = rows(
        conn,
        """select m.id as message_id, e.from_message, e.to_message, e.story_time,
                  e.place, e.took_part, e.others, e.what_happened
           from memory_entries e
           join message_swipes s on s.id = e.swipe_id
           join messages m on m.id = s.message_id
                and s.swipe_index = m.active_swipe_index
           where m.game_id = ? order by m.id, e.position""",
        (game_id,),
    )
    return [
        {
            "message_id": row["message_id"],
            "from": row["from_message"],
            "to": row["to_message"],
            "time": row["story_time"],
            "place": row["place"],
            "took_part": json.loads(row["took_part"]),
            "others": json.loads(row["others"]),
            "what_happened": row["what_happened"],
        }
        for row in found
    ]


def with_memory_entries(conn, game_id, story):
    by_message = {}
    for memory_entry in memory_entry_rows(conn, game_id):
        by_message.setdefault(memory_entry["message_id"], []).append(memory_entry)
    return [{**entry, "memory_entries": by_message.get(entry["id"], [])} for entry in story]


def game_story(conn, game_id):
    return with_card_changes(
        conn,
        game_id,
        with_memory_entries(conn, game_id, story_rows(conn, game_id)),
    )


def has_table(conn, name):
    return bool(
        rows(
            conn,
            "select 1 from sqlite_master where type = 'table' and name = ?",
            (name,),
        )
    )


def replace_user_placeholder(text, persona_name):
    if not persona_name or not persona_name.strip():
        return text
    return text.replace("{{user}}", persona_name)


def role_of_description(description):
    if "Appearance:" not in description:
        return None
    role = description.split("Appearance:", 1)[0].strip()
    return role or None


def starting_cards_of(conn, world_key, persona_key):
    if not (has_table(conn, "characters") and has_table(conn, "personas")):
        return None
    persona_rows = rows(
        conn,
        "select name, description, scenario, secrets from personas where key = ?",
        (persona_key,),
    )
    char_rows = rows(
        conn,
        """select c.key, c.name, c.description, c.scenario, c.secrets, c.relationships
           from characters c
           join worlds w on w.id = c.world_id
           where w.key = ?
           order by c.key""",
        (world_key,),
    )
    if not persona_rows and not char_rows:
        return None
    persona_name = persona_rows[0]["name"] if persona_rows else ""
    cards = {}
    id_to_name = {row["key"]: row["name"] for row in char_rows}
    for row in char_rows:
        rels = json.loads(row["relationships"] or "[]")
        cards[row["key"]] = {
            "kind": "character",
            "id": row["key"],
            "name": row["name"],
            "role": replace_user_placeholder(
                role_of_description(row["description"]) or "", persona_name
            )
            or None,
            "scenario": replace_user_placeholder(
                (row["scenario"] or "").strip(), persona_name
            )
            or None,
            "secrets": replace_user_placeholder(
                (row["secrets"] or "").strip(), persona_name
            )
            or None,
            "relationships": [
                {
                    "with_kind": "character",
                    "with_id": rel["with"],
                    "with_name": id_to_name.get(rel["with"], rel["with"]),
                    "text": replace_user_placeholder(rel.get("static", ""), persona_name),
                }
                for rel in rels
            ],
        }
    if persona_rows:
        p = persona_rows[0]
        cards["_persona"] = {
            "kind": "persona",
            "id": "_persona",
            "name": persona_name,
            "role": replace_user_placeholder(
                role_of_description(p["description"]) or "", persona_name
            )
            or None,
            "scenario": replace_user_placeholder(
                (p["scenario"] or "").strip(), persona_name
            )
            or None,
            "secrets": replace_user_placeholder(
                (p["secrets"] or "").strip(), persona_name
            )
            or None,
            "relationships": [],
        }
    return cards


# Copy of the SQL of `StoryReads::card_changes_of` in `src/adapters/driven/storage/stories.rs`.
def card_change_rows(conn, game_id):
    if not has_table(conn, "card_changes"):
        return []
    char_names = {}
    persona_name = "Persona"
    if has_table(conn, "characters") and has_table(conn, "games"):
        for row in rows(
            conn,
            """select c.key, c.name
               from characters c
               join worlds w on w.id = c.world_id
               join games g on g.world_key = w.key
               where g.id = ?""",
            (game_id,),
        ):
            char_names[row["key"]] = row["name"]
    if has_table(conn, "personas") and has_table(conn, "games"):
        found_p = rows(
            conn,
            """select p.name from personas p
               join games g on g.persona_key = p.key
               where g.id = ?""",
            (game_id,),
        )
        if found_p and found_p[0]["name"]:
            persona_name = found_p[0]["name"]
    found = rows(
        conn,
        """select s.message_id as message_id, c.origin, c.source_message,
                  c.card_kind, c.card_character_id, c.field,
                  c.with_kind, c.with_character_id, c.replaces_text, c.new_text
           from card_changes c
           left join message_swipes s on s.id = c.swipe_id
           left join messages m on m.id = s.message_id
                and s.swipe_index = m.active_swipe_index
           where c.game_id = ?
             and (c.swipe_id is null or m.id is not null)
           order by c.id asc""",
        (game_id,),
    )
    result = []
    for row in found:
        card_id = "_persona" if row["card_kind"] == "persona" else row["card_character_id"]
        card_name = (
            persona_name
            if row["card_kind"] == "persona"
            else char_names.get(card_id, card_id or "")
        )
        with_id = (
            "_persona"
            if row["with_kind"] == "persona"
            else row["with_character_id"]
        )
        with_name = (
            persona_name
            if row["with_kind"] == "persona"
            else (char_names.get(with_id, with_id) if with_id else None)
        )
        result.append(
            {
                "message_id": row["message_id"],
                "origin": row["origin"],
                "source_message": row["source_message"],
                "card_kind": row["card_kind"],
                "card_id": card_id,
                "card_name": card_name,
                "field": row["field"],
                "with_kind": row["with_kind"],
                "with_id": with_id,
                "with_name": with_name,
                "replaces": row["replaces_text"],
                "text": row["new_text"],
            }
        )
    return result


def with_card_changes(conn, game_id, story):
    by_message = {}
    for change in card_change_rows(conn, game_id):
        by_message.setdefault(change["message_id"], []).append(change)
    return [{**entry, "card_changes": by_message.get(entry["id"], [])} for entry in story]


def message_type_of(raw):
    try:
        value = json.loads(raw)
    except (TypeError, json.JSONDecodeError):
        return raw
    return value if isinstance(value, str) else raw


def cycles_played(story):
    inputs = [
        entry for entry in story if message_type_of(entry["message_type"]) == "Input"
    ]
    if story and message_type_of(story[-1]["message_type"]) == "Input":
        return max(len(inputs) - 1, 0)
    return len(inputs)


def usage_of(call):
    try:
        answer = json.loads(call["raw_response_json"].strip() or "{}")
    except json.JSONDecodeError:
        return {}
    usage = answer.get("usage") or {}
    details = usage.get("prompt_tokens_details") or {}
    completion_details = usage.get("completion_tokens_details") or {}
    opencode = usage.get("opencode") or {}
    cost = usage.get("cost")
    if cost is None:
        cost = opencode.get("list_cost")
    return {
        "prompt": usage.get("prompt_tokens", 0) or 0,
        "completion": usage.get("completion_tokens", 0) or 0,
        "cached": details.get("cached_tokens", 0) or 0,
        "reasoning": completion_details.get("reasoning_tokens", 0) or 0,
        "cost": cost or 0,
        "allowance": opencode.get("allowance"),
        "host": answer.get("provider", ""),
        "finish": ((answer.get("choices") or [{}])[0] or {}).get("finish_reason"),
    }


def text_field(given, name, label=None):
    value = given.get(name)
    if not isinstance(value, str) or not value.strip():
        raise TrialError(f"the setup file needs `{label or name}` as a non-empty string")
    return value


def text_fields(given, name, keys):
    group = given.get(name)
    if not isinstance(group, dict):
        raise TrialError(f"the setup file needs `{name}` as an object")
    return {key: text_field(group, key, f"{name}.{key}") for key in keys}


# The Connection slots that no route sets. The DB holds them, and a setup file may
# name one only to state the value it expects.
STORED_SLOTS = ("impersonate", "options")


def connection_fields(given):
    group = text_fields(given, "connections", ("narration", "quantifier"))
    for slot in STORED_SLOTS:
        if slot in given["connections"]:
            group[slot] = text_field(given["connections"], slot, f"connections.{slot}")
    return group


def whole_number(given, name, default):
    value = given.get(name, default)
    if not isinstance(value, int) or isinstance(value, bool) or value < 0:
        raise TrialError(f"the setup file needs `{name}` as a whole number of zero or more")
    return value


def history_tokens_field(given):
    if "history_tokens" not in given:
        return None
    value = given["history_tokens"]
    if not isinstance(value, int) or isinstance(value, bool) or value < 1:
        raise TrialError("the setup file needs `history_tokens` as a whole number of 1 or more")
    return value


def options_always_on_field(given):
    if "options_always_on" not in given:
        return None
    value = given["options_always_on"]
    if not isinstance(value, bool):
        raise TrialError("the setup file needs `options_always_on` as true or false")
    return value


def optional_text_field(given, name):
    if name not in given:
        return None
    return text_field(given, name)


def load_setup(path, cycles_override=None):
    try:
        given = json.loads(Path(path).read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise TrialError(f"cannot read the setup file {path}: {error}")
    if not isinstance(given, dict):
        raise TrialError(f"the setup file {path} holds no object")
    unknown = sorted(set(given) - SETUP_FIELDS)
    if unknown:
        raise TrialError(
            f"{path} names fields the script does not read: {', '.join(unknown)}"
        )
    setup = {
        "world": text_field(given, "world"),
        "persona": text_field(given, "persona"),
        "mode": text_field(given, "mode"),
        "perspective": text_field(given, "perspective"),
        "tense": text_field(given, "tense"),
        "scenario": optional_text_field(given, "scenario"),
        "authors_note": optional_text_field(given, "authors_note"),
        "options_always_on": options_always_on_field(given),
        "presets": text_fields(
            given, "presets", ("system", "impersonate", "quantifier", "options")
        ),
        "connections": connection_fields(given),
        "history_tokens": history_tokens_field(given),
        "cycles": (
            cycles_override
            if cycles_override is not None
            else whole_number(given, "cycles", BUDGET_DEFAULT)
        ),
        "token_limit": whole_number(given, "token_limit", DEFAULT_TOKEN_LIMIT),
        "restart_limit": whole_number(given, "restart_limit", DEFAULT_RESTART_LIMIT),
        "repeats": whole_number(given, "repeats", 1),
        "out": text_field(given, "out"),
    }
    if not 1 <= setup["cycles"] <= BUDGET_MAX:
        raise TrialError(
            f"an Autoplay run takes 1 to {BUDGET_MAX} cycles, and the setup asks for "
            f"{setup['cycles']}"
        )
    if setup["repeats"] < 1:
        raise TrialError("`repeats` is 1 or more: each repeat is one trial")
    return setup


def check_connections(conn, setup):
    found = rows(conn, "select * from settings")
    if not found:
        raise TrialError("the database holds no settings row")
    known = {
        connection.get("id"): connection
        for connection in json.loads(found[0]["connections"] or "[]")
    }
    missing = [
        f'{name} `{setup["connections"][name]}`'
        for name in ("narration", "quantifier")
        if setup["connections"][name] not in known
    ]
    if missing:
        raise TrialError(f"the database holds no Connection {', '.join(missing)}")
    for slot in STORED_SLOTS:
        wanted = setup["connections"].get(slot)
        stored = stored_slot(found[0], slot)
        if wanted is not None and wanted != stored:
            raise TrialError(
                f"the database holds the {slot} slot `{stored or 'empty'}`, and the "
                f"setup asks for `{wanted}`: no route sets it"
            )
    return known


def set_history_size(conn, setup):
    """No route edits one field of a Connection: the edit form would clear the key that it
    does not hold. The engine reads the settings for each call, so the next
    call uses the new size."""
    settings = rows(conn, "select * from settings")[0]
    narrator_ids = {
        setup["connections"]["narration"],
        stored_slot(settings, "impersonate") or setup["connections"]["narration"],
    }
    connections = json.loads(settings["connections"] or "[]")
    for connection in connections:
        if connection.get("id") in narrator_ids:
            if setup["history_tokens"] is None:
                connection.pop("max_history_tokens", None)
            else:
                connection["max_history_tokens"] = setup["history_tokens"]
    conn.execute("update settings set connections = ?", (json.dumps(connections),))
    conn.commit()


def stored_slot(settings_row, slot):
    return settings_row[f"{slot}_connection_id"] or None


def slot_connection(settings, setup, slot):
    """Mirrors `AppSettings::connection_for`."""
    connections = {
        connection["id"]: connection
        for connection in json.loads(settings["connections"] or "[]")
    }
    return connections.get(
        stored_slot(settings, slot) or setup["connections"]["narration"]
    )


def connection_requests(setup):
    """Both routes set a setting for every Game, so neither takes the Game header."""
    return [
        TrialRequest(
            "POST",
            "/connections/set-narrator",
            {"connection_id": setup["connections"]["narration"]},
        ),
        TrialRequest(
            "POST",
            "/connections/set-quantifier",
            {"connection_id": setup["connections"]["quantifier"]},
        ),
    ]


def world_options_always_on(conn, world_key):
    found = rows(conn, "select options_always_on from worlds where key = ?", (world_key,))
    if not found:
        raise TrialError(f"the database holds no World `{world_key}`")
    return bool(found[0]["options_always_on"])


def create_game_request(setup, options_always_on):
    """An unchecked "Generate options after each narration" sends no field, as a browser does."""
    fields = {
        "world_key": setup["world"],
        "persona_key": setup["persona"],
        "narrator_mode": setup["mode"],
        "narrative_perspective": setup["perspective"],
        "narrative_tense": setup["tense"],
        "system_preset_id": setup["presets"]["system"],
        "quantifier_preset_id": setup["presets"]["quantifier"],
        "impersonate_preset_id": setup["presets"]["impersonate"],
        "options_preset_id": setup["presets"]["options"],
    }
    if options_always_on:
        fields["options_always_on"] = "true"
    if setup["authors_note"] is not None:
        fields["authors_note"] = setup["authors_note"]
    return TrialRequest("POST", "/games", fields)


def game_header(game_id):
    return {GAME_HEADER: str(game_id)}


def opening_swipe_request(conn, game_id, index):
    opening_id = as_source(conn).opening_message_id(game_id)
    if opening_id is None:
        raise TrialError(f"the Game {game_id} holds no opening Message")
    return TrialRequest("POST", f"/message/{opening_id}/swipe/{index}", {})


def scenario_swipe_index(conn, setup):
    """The World's starting scenarios are the Swipes of the opening Message, in the order of
    the World. The index is read before any request goes out, so a scenario the World lacks
    leaves the DB untouched."""
    if setup["scenario"] is None:
        return None
    found = as_source(conn).world_scenarios(setup["world"])
    index = next(
        (
            position
            for position, scenario in enumerate(found)
            if scenario.get("id") == setup["scenario"]
        ),
        None,
    )
    if index is None:
        known = ", ".join(scenario.get("id", "") for scenario in found) or "none"
        raise TrialError(
            f"the World `{setup['world']}` holds no starting scenario "
            f"`{setup['scenario']}`; it holds {known}. start the probe with a fresh DB "
            "(-- --db db/<name>.db) if the World changed."
        )
    return index


def apply_setup(client, setup, conn):
    source = as_source(conn)
    scenario_index = scenario_swipe_index(source, setup)
    for request in connection_requests(setup):
        client.send(request)
    options_always_on = setup["options_always_on"]
    if options_always_on is None:
        options_always_on = source.world_options_always_on(setup["world"])
    before = source.newest_game_id()
    client.send(create_game_request(setup, options_always_on))
    game_id = source.newest_game_id()
    if game_id <= before:
        raise TrialError(
            "POST /games answered 200, but the newest Game id did not rise"
        )
    client = client.for_game(game_id)
    if scenario_index is not None:
        client.send(opening_swipe_request(source, game_id, scenario_index))
    return client


POSTURE_PATTERN = re.compile(r"^(\w+) person, (\w+) tense$")


def posture_of(perspective, tense):
    return f"{perspective} person, {tense} tense"


def person_and_tense_of(posture):
    found = POSTURE_PATTERN.match(posture)
    if found is None:
        raise TrialError(f"the posture {posture!r} is not '<perspective> person, <tense> tense'")
    return found.group(1), found.group(2)


def setup_snapshot(conn, setup, game_id):
    settings = rows(conn, "select * from settings")[0]
    game = rows(conn, "select * from games where id = ?", (game_id,))[0]
    connections = {
        connection["id"]: connection
        for connection in json.loads(settings["connections"])
    }
    presets = {}
    for role, preset_id in setup["presets"].items():
        found = rows(conn, "select * from prompt_presets where id = ?", (preset_id,))
        presets[role] = found[0] if found else {"id": preset_id, "missing": True}
    snapshot = {
        "game_id": game_id,
        "world": setup["world"],
        "persona": setup["persona"],
        "narrator_mode": setup["mode"],
        "posture": posture_of(setup["perspective"], setup["tense"]),
        "scenario": setup["scenario"],
        "authors_note": game["authors_note"],
        "options_always_on": bool(game["options_always_on"]),
        "cycles": setup["cycles"],
        "token_limit": setup["token_limit"],
        "restart_limit": setup["restart_limit"],
        "narration_connection": connections.get(setup["connections"]["narration"]),
        "quantifier_connection": connections.get(setup["connections"]["quantifier"]),
        "impersonate_slot": stored_slot(settings, "impersonate"),
        "impersonate_connection": slot_connection(settings, setup, "impersonate"),
        "options_slot": stored_slot(settings, "options"),
        "options_connection": slot_connection(settings, setup, "options"),
        "agents": json.loads(settings["agents"]),
        "presets": presets,
    }
    starting_cards = starting_cards_of(conn, setup["world"], setup["persona"])
    if starting_cards is not None:
        snapshot["starting_cards"] = starting_cards
    return snapshot


class RustDBSource:
    """Adapter over a legacy Rust SQLite connection."""

    def __init__(self, conn):
        self.conn = conn

    def require_ready(self):
        require_game_column(self.conn)

    def newest_game_id(self):
        return newest_game_id(self.conn)

    def newest_call_id(self, game_id=None):
        return newest_call_id(self.conn)

    def stored_failure(self, game_id):
        return stored_failure(self.conn, game_id)

    def story_rows(self, game_id):
        return story_rows(self.conn, game_id)

    def game_story(self, game_id):
        return game_story(self.conn, game_id)

    def opening_message_id(self, game_id):
        opening = rows(
            self.conn,
            "select id from messages where game_id = ? order by id asc limit 1",
            (game_id,),
        )
        return opening[0]["id"] if opening else None

    def new_calls(self, game_id, after_id):
        return rows(
            self.conn,
            "select * from llm_messages where id > ? and game_id = ? order by id",
            (after_id, game_id),
        )

    def all_calls(self, game_id):
        return rows(
            self.conn,
            "select * from llm_messages where game_id = ? order by id",
            (game_id,),
        )

    def world_options_always_on(self, world_key):
        return world_options_always_on(self.conn, world_key)

    def world_scenarios(self, world_key):
        scenarios = rows(
            self.conn, "select scenarios from worlds where key = ?", (world_key,)
        )
        if not scenarios:
            raise TrialError(f"the database holds no World `{world_key}`")
        return json.loads(scenarios[0]["scenarios"] or "[]")

    def check_connections(self, setup, stored_slots=STORED_SLOTS):
        return check_connections(self.conn, setup)

    def set_history_size(self, setup, client=None, request_factory=TrialRequest):
        set_history_size(self.conn, setup)

    def setup_snapshot(self, setup, game_id):
        return setup_snapshot(self.conn, setup, game_id)


def as_source(db_or_source):
    if isinstance(
        db_or_source,
        (RustDBSource, game_export.GoExportSource, game_export.StaticExportSource),
    ):
        return db_or_source
    return RustDBSource(db_or_source)


@contextlib.contextmanager
def open_source(
    db_path=None,
    *,
    binary=None,
    data_dir=None,
    export_path=None,
    connect=sqlite3.connect,
):
    try:
        if export_path is not None:
            engine_checkout.require_kind("go")
            yield game_export.StaticExportSource(game_export.load_export_file(export_path))
            return
        if db_path is None:
            raise TrialError("pass --db <path> (or --export <file.json> for rebuild)")
        db = Path(db_path)
        if not db.is_file():
            raise TrialError(
                f"the database {db} does not exist; --db names the probe server's DB"
            )
        if binary is not None:
            go_bin = game_export.require_go_binary(binary)
            yield game_export.GoExportSource(go_bin, db, data_dir=data_dir)
            return
        if connect is not sqlite3.connect:
            with contextlib.closing(connect(str(db))) as conn:
                yield RustDBSource(conn)
            return
        if game_export.detect_db_kind(db) == "go":
            go_bin = game_export.require_go_binary()
            yield game_export.GoExportSource(go_bin, db, data_dir=data_dir)
            return
        engine_checkout.require_kind("rust")
        with contextlib.closing(connect(str(db))) as conn:
            yield RustDBSource(conn)
    except game_export.ExportError as error:
        raise TrialError(str(error)) from error


class TrialState:
    def __init__(self, calls_path, last_call_id, token_limit, game_id):
        self.calls_path = calls_path
        self.last_call_id = last_call_id
        self.game_id = game_id
        self.token_limit = token_limit
        self.tokens = 0
        self.failure_line = None
        self.run_newest_call = None
        self.run_failed_call = None
        self.stopped_by_limit = False
        self.timed_out = False

    def begin_run(self):
        """A run answers for its own calls: an older run's failure must not restart it."""
        self.run_newest_call = None
        self.run_failed_call = None

    def copy_new_calls(self, conn):
        """Copies new rows out before retention drops them from `llm_messages`."""
        new_calls = as_source(conn).new_calls(self.game_id, self.last_call_id)
        with self.calls_path.open("a", encoding="utf-8") as handle:
            for call in new_calls:
                handle.write(json.dumps(call) + "\n")
                self.last_call_id = call["id"]
                usage = usage_of(call)
                self.tokens += usage.get("prompt", 0) + usage.get("completion", 0)
                self.run_newest_call = call
                if call["error_message"]:
                    self.run_failed_call = call
                flag = (
                    f' FAILED: {call["error_message"][:80]}'
                    if call["error_message"]
                    else ""
                )
                print(
                    f'  call {call["id"]} {call["agent_name"]} '
                    f'{usage.get("prompt", 0)}+{usage.get("completion", 0)} tok, '
                    f'cached {usage.get("cached", 0)}{flag}'
                )


def poll_run(client, conn, state, deadline, clock):
    source = as_source(conn)
    idle_polls = 0
    while True:
        clock.sleep(POLL_SECONDS)
        state.copy_new_calls(source)
        if state.tokens > state.token_limit and not state.stopped_by_limit:
            print(
                f"Token limit {state.token_limit:,} passed ({state.tokens:,}); "
                "stopping the run"
            )
            state.failure_line = source.stored_failure(client.game_id)
            client.reset_busy()
            state.stopped_by_limit = True
        if client.is_busy():
            idle_polls = 0
        else:
            idle_polls += 1
            if idle_polls >= IDLE_POLLS:
                return
        if clock.now() > deadline:
            print("Timeout; stopping the run")
            state.failure_line = source.stored_failure(client.game_id)
            client.reset_busy()
            state.timed_out = True
            return


def is_story_call(call):
    return call["agent_name"] not in NON_STORY_AGENTS


def restart_reason(call):
    """A failure of another agent does not end a run, so it never asks for a restart."""
    if call is None or not call["error_message"] or not is_story_call(call):
        return None
    return usage_of(call).get("finish")


def stop_decision(
    budget, cycles, tokens, token_limit, restarts, restart_limit, finish_reason
):
    if cycles >= budget:
        return StopDecision(False, Stop.BUDGET)
    if tokens > token_limit:
        return StopDecision(False, Stop.TOKEN_LIMIT)
    if finish_reason == "content_filter":
        if restarts < restart_limit:
            return StopDecision(True, Stop.FILTERED)
        return StopDecision(False, Stop.RESTART_LIMIT)
    return StopDecision(False, Stop.FAILED)


def last_cycle_entries(story):
    for index in range(len(story) - 1, -1, -1):
        if message_type_of(story[index]["message_type"]) == "Input":
            return [entry["id"] for entry in story[index:]]
    return []


def run_record(
    *,
    game_id,
    started,
    seconds,
    budget,
    story,
    token_limit,
    restart_limit,
    tokens_total,
    stopped_by_limit,
    cut_entries,
    restarts,
    stop,
    detail,
    failed,
    game_failure,
):
    return {
        "game_id": game_id,
        "started": started,
        "seconds": seconds,
        "budget": budget,
        "cycles_played": cycles_played(story),
        "token_limit": token_limit,
        "restart_limit": restart_limit,
        "tokens_total": tokens_total,
        "stopped_by_limit": stopped_by_limit,
        "cut_entries": cut_entries,
        "restarts": restarts,
        "stop": {
            "reason": stop.value,
            "detail": detail,
            "failed_call": failed["id"] if failed else None,
            "finish_reason": usage_of(failed).get("finish") if failed else None,
            "game_failure": game_failure,
        },
    }


def play_game(client, conn, setup, pack, timeout, clock):
    source = as_source(conn)
    game_id = client.game_id
    calls_path = pack / "calls.jsonl"
    state = TrialState(
        calls_path, source.newest_call_id(game_id), setup["token_limit"], game_id
    )

    budget = setup["cycles"]
    started = clock.now()
    restarts = []
    stop = None
    interruption = None
    while stop is None:
        played = cycles_played(source.story_rows(game_id))
        remaining = budget - played
        if remaining < 1:
            stop = StopDecision(False, Stop.BUDGET)
            break
        state.begin_run()
        try:
            client.start_autoplay(remaining)
            poll_run(client, source, state, clock.now() + timeout, clock)
        except RunInterrupted as interrupted:
            print(f"Run interrupted: {interrupted}")
            stop = StopDecision(False, interrupted.stop)
            interruption = str(interrupted)
            break
        if state.timed_out:
            stop = StopDecision(False, Stop.TIMEOUT)
            break
        played = cycles_played(source.story_rows(game_id))
        finish_reason = restart_reason(state.run_newest_call)
        decision = stop_decision(
            budget=budget,
            cycles=played,
            tokens=state.tokens,
            token_limit=setup["token_limit"],
            restarts=len(restarts),
            restart_limit=setup["restart_limit"],
            finish_reason=finish_reason,
        )
        if decision.restart:
            restarts.append({"cycle": played, "finish_reason": finish_reason})
            print(
                f'Restart {len(restarts)} of {setup["restart_limit"]}: the run ended at '
                f"cycle {played} on finish_reason `{finish_reason}`"
            )
            continue
        stop = decision

    story = source.game_story(game_id)
    run = run_record(
        game_id=game_id,
        started=started,
        seconds=round(clock.now() - started),
        budget=budget,
        story=story,
        token_limit=setup["token_limit"],
        restart_limit=setup["restart_limit"],
        tokens_total=state.tokens,
        stopped_by_limit=state.stopped_by_limit,
        cut_entries=last_cycle_entries(story) if state.stopped_by_limit else [],
        restarts=restarts,
        stop=stop.reason,
        detail=interruption,
        failed=state.run_failed_call,
        game_failure=state.failure_line or source.stored_failure(game_id),
    )
    (pack / "story.json").write_text(json.dumps(story, indent=2), encoding="utf-8")
    (pack / "run.json").write_text(json.dumps(run, indent=2), encoding="utf-8")
    export_pack(pack)
    return run


def play_trial(client, conn, setup, pack, timeout, clock):
    source = as_source(conn)
    pack.mkdir(parents=True, exist_ok=True)
    client = apply_setup(client, setup, source)
    game_id = client.game_id
    snapshot = source.setup_snapshot(setup, game_id)
    (pack / "setup.json").write_text(json.dumps(snapshot, indent=2), encoding="utf-8")
    (pack / "calls.jsonl").write_text("", encoding="utf-8")
    return play_game(client, source, setup, pack, timeout, clock)


def refuse_existing_packs(out, repeats):
    for repeat in range(1, repeats + 1):
        pack = out / f"trial-{repeat}"
        if pack.exists():
            raise TrialError(
                f"{pack} already exists: `trial.py run` does not overwrite a trial "
                f"pack. Move it aside, or continue its Game with "
                f"`trial.py resume {pack}`"
            )


def cmd_run(
    args,
    transport=http_request,
    connect=sqlite3.connect,
    clock=Clock(time.sleep, time.time),
):
    setup = load_setup(args.setup, cycles_override=args.cycles)
    out = Path(setup["out"])
    refuse_existing_packs(out, setup["repeats"])
    with open_source(
        args.db,
        binary=getattr(args, "binary", None),
        data_dir=getattr(args, "data", None),
        connect=connect,
    ) as source:
        try:
            source.require_ready()
            source.check_connections(setup, STORED_SLOTS)
            client = ProbeClient(args.base, transport)
            source.set_history_size(setup, client, TrialRequest)
            out.mkdir(parents=True, exist_ok=True)
            packs = []
            trials = []
            for repeat in range(1, setup["repeats"] + 1):
                pack = out / f"trial-{repeat}"
                print(f"Trial {repeat} of {setup['repeats']}: {pack}")
                trials.append(play_trial(client, source, setup, pack, args.timeout, clock))
                packs.append(pack)
        except game_export.ExportError as error:
            raise TrialError(str(error)) from error
        compare_packs(packs, out / "compare.md")
        for number, trial in enumerate(trials, start=1):
            print(f'trial-{number}: {trial["tokens_total"]:,} tokens')
        print(f'total: {sum(trial["tokens_total"] for trial in trials):,} tokens')
        return trials


def cmd_resume(
    args,
    transport=http_request,
    connect=sqlite3.connect,
    clock=Clock(time.sleep, time.time),
):
    pack = Path(args.pack)
    setup_path = pack / "setup.json"
    if not setup_path.is_file():
        raise TrialError(f"{setup_path} does not exist; the pack names no Game")
    run_path = pack / "run.json"
    if not run_path.is_file():
        raise TrialError(
            f"{run_path} does not exist; run `trial.py rebuild` first to record "
            "how the Game stopped"
        )
    setup = json.loads(setup_path.read_text(encoding="utf-8"))
    previous = json.loads(run_path.read_text(encoding="utf-8"))
    game_id = setup.get("game_id")
    if not isinstance(game_id, int) or isinstance(game_id, bool):
        raise TrialError(f"{setup_path} names no Game id")
    previous_stop = previous.get("stop")
    if not isinstance(previous_stop, dict) or not isinstance(
        previous.get("cycles_played"), int
    ):
        raise TrialError(f"{run_path} holds no stop record to resume after")
    if previous["cycles_played"] >= setup["cycles"]:
        raise TrialError(
            f"{pack} already played its Budget of {setup['cycles']} Cycles; "
            "there is nothing to resume"
        )
    earlier_pass = {
        "cycles_played": previous["cycles_played"],
        "tokens_total": previous.get("tokens_total"),
        "seconds": previous.get("seconds"),
        "restarts": previous.get("restarts"),
        **previous_stop,
    }
    with open_source(
        args.db,
        binary=getattr(args, "binary", None),
        data_dir=getattr(args, "data", None),
        connect=connect,
    ) as source:
        try:
            source.require_ready()
            client = ProbeClient(args.base, transport)
            client.send(TrialRequest("POST", f"/games/{game_id}/switch", {}))
            client = client.for_game(game_id)
            run = play_game(client, source, setup, pack, args.timeout, clock)
            merge_stored_calls(source, pack, game_id)
        except game_export.ExportError as error:
            raise TrialError(str(error)) from error
    run["resumed_after"] = [*previous.get("resumed_after", []), earlier_pass]
    run_path.write_text(json.dumps(run, indent=2), encoding="utf-8")
    export_pack(pack)
    return run


def words(text):
    return len(text.split())


def sent_messages(call):
    system, user = call.get("system_prompt") or "", call.get("user_prompt") or ""
    if system or user:
        return [
            {"role": role, "text": text}
            for role, text in (("system", system), ("user", user))
            if text
        ]
    try:
        payload = json.loads(call.get("raw_request_json") or "")
    except json.JSONDecodeError:
        return []
    messages = payload.get("messages") if isinstance(payload, dict) else None
    return [
        {"role": message.get("role"), "text": message.get("content") or ""}
        for message in messages or []
        if isinstance(message, dict)
    ]


def read_prompts(call):
    call["old_row"] = bool(call.get("system_prompt") or call.get("user_prompt"))
    call["messages"] = sent_messages(call)
    call["system_prompt"] = "\n\n".join(
        message["text"] for message in call["messages"] if message["role"] == "system"
    )
    call["user_prompt"] = "\n\n".join(
        message["text"] for message in call["messages"] if message["role"] != "system"
    )
    refuse_a_merged_message(call)


def refuse_a_merged_message(call):
    """A `single_user_message` Connection merges the whole call into one user message with
    `[SYSTEM]` and `[ASSISTANT]` headers: the pack cannot split it and would be wrong with no
    error."""
    if call["old_row"] or call["agent_name"] not in STORY_AGENTS:
        return
    messages = call["messages"]
    if len(messages) != 1 or messages[0]["role"] == "system":
        return
    text = messages[0]["text"]
    if text.startswith("[SYSTEM]\n") or "\n[ASSISTANT]\n" in "\n" + text:
        raise TrialError(
            f"call {call['id']} sent its whole prompt as one merged user message: "
            "a `single_user_message` pack is not supported"
        )


def call_kind(call, story):
    names = [
        name for name, kind in CALL_KINDS.items() if kind.agent == call["agent_name"]
    ]
    if len(names) == 1:
        return names[0]
    if not names:
        return call["agent_name"]
    answer = (call["parsed_response"] or "").strip()[:120]
    for entry in story:
        if answer and answer in entry["text"]:
            return "impersonate" if entry["impersonated"] else "narration"
    # An Impersonate call records `narrator` because `GameViewQuery::role_health` counts the
    # rows of a Role by agent name, so an answer that reached no entry is named by its prompt.
    if "player character" in call["system_prompt"]:
        return "impersonate"
    return "narration"


def timestamp_key(value):
    parsed = datetime.fromisoformat(value)
    if parsed.tzinfo is None:
        return parsed.replace(tzinfo=timezone.utc)
    return parsed.astimezone(timezone.utc)


def owner_entry(call, story):
    if call["agent_name"] == "quantifier":
        match = re.search(
            r"<LatestMessage>\s*(.*?)</LatestMessage>", call["user_prompt"], re.S
        )
        probe = match.group(1).strip()[:100] if match else ""
    else:
        probe = (call["parsed_response"] or "").strip()[:100]
    if probe:
        for entry in story:
            if probe in entry["text"]:
                return entry["id"]
    call_time = timestamp_key(call["created_at"])
    before = [entry for entry in story if timestamp_key(entry["timestamp"]) <= call_time]
    return before[-1]["id"] if before else None


def history_block(call):
    """An empty system message is skipped, so positions move: the tags find the history,
    not a position. The last closing tag ends the last entry, or the placeholder text of an
    empty history."""
    if call["old_row"]:
        match = re.search(
            r"<ConversationHistory>(.*?)</ConversationHistory>",
            call["user_prompt"],
            re.S,
        )
        return match.group(1) if match else None
    text = call["user_prompt"]
    opens = [
        index
        for index in (
            text.find("<ConversationHistory>"),
            text.find("<LastMessage>"),
            text.find("<LatestMessage>"),
        )
        if index >= 0
    ]
    if not opens:
        return None
    for closing in ("</LatestMessage>", "</LastMessage>", "</ConversationHistory>"):
        end = text.rfind(closing)
        if end >= 0:
            return text[min(opens) : end + len(closing)]
    return None


def history_cover(call, story_before):
    block = history_block(call)
    if block is None:
        return None
    held = [entry["id"] for entry in story_before if entry["text"].strip()[:100] in block]
    dropped = [entry["id"] for entry in story_before if entry["id"] not in held]
    return {"held": held, "dropped": dropped, "chars": len(block)}


def swipe_state(entry):
    try:
        return json.loads(entry["state"])
    except (TypeError, json.JSONDecodeError):
        return None


def state_line(entry):
    state = swipe_state(entry)
    if state is None:
        return "?", []
    room = (state.get("movement") or {}).get("current_room_id", "?")
    present = list((state.get("scene") or {}).get("characters_present", []))
    return room, present


def story_memory_of(entry):
    return entry.get("memory_entries") or []


def card_changes_of(entry):
    return entry.get("card_changes") or []


def apply_card_changes(cards_state, changes):
    if not cards_state or not changes:
        return cards_state
    cards = copy.deepcopy(cards_state)
    for change in changes:
        card = cards.get(change["card_id"])
        if card is None:
            continue
        field = change["field"]
        replaces = change["replaces"]
        text = change["text"]
        if field == "relationship":
            with_id = change.get("with_id")
            rels = card["relationships"]
            idx = next((i for i, r in enumerate(rels) if r.get("with_id") == with_id), None)
            if not replaces:
                if idx is None and text.strip():
                    rels.append(
                        {
                            "with_kind": change.get("with_kind"),
                            "with_id": with_id,
                            "with_name": change.get("with_name") or with_id or "",
                            "text": text.strip(),
                        }
                    )
            elif idx is not None and replaces in rels[idx]["text"]:
                updated = rels[idx]["text"].replace(replaces, text, 1).strip()
                if updated:
                    rels[idx]["text"] = updated
                else:
                    rels.pop(idx)
        elif field in ("role", "scenario", "secrets"):
            current = card.get(field) or ""
            if replaces and replaces in current:
                card[field] = current.replace(replaces, text, 1).strip() or None
    return cards


def render_cards_block(cards_state):
    parts = []
    ordered_keys = sorted(k for k in cards_state if k != "_persona")
    if "_persona" in cards_state:
        ordered_keys.append("_persona")
    for key in ordered_keys:
        card = cards_state[key]
        head = (
            f"--- {card['name']} (the player character) ---"
            if card.get("kind") == "persona"
            else f"--- {card['name']} ---"
        )
        lines = [head]
        for field, label in (("role", "Role"), ("scenario", "Scenario"), ("secrets", "Secrets")):
            if card.get(field):
                lines.append(f"{label}: {card[field]}")
        if card.get("relationships"):
            lines.append("Relationships:")
            for rel in card["relationships"]:
                lines.append(f"- {rel['with_name']}: {rel['text']}")
        elif card.get("kind") != "persona":
            lines.append("Relationships: (none)")
        parts.append("\n".join(lines))
    return "\n\n".join(parts)


def format_card_change(change):
    target = change.get("card_name") or change.get("card_id") or "?"
    field = change["field"]
    src = f"#{change['source_message']}" if change.get("source_message") is not None else change.get("origin", "person")
    if field == "relationship":
        partner = change.get("with_name") or change.get("with_id") or "?"
        scope = f"relationship toward {partner}"
    else:
        scope = field
    if not change["replaces"]:
        return f'- **{target}** ({scope}, {src}): added "{change["text"]}"'
    if not change["text"]:
        return f'- **{target}** ({scope}, {src}): removed "{change["replaces"]}"'
    return f'- **{target}** ({scope}, {src}): "{change["replaces"]}" -> "{change["text"]}"'


def card_change_lines(written, total_count, cards_state):
    if not written:
        return []
    lines = [f"> Card changes written here: {len(written)} (total after this cut: {total_count})"]
    for change in written:
        lines.append(f"> {format_card_change(change)}")
    if cards_state:
        lines.append(">")
        lines.append("> Cards after this cut:")
        for line in render_cards_block(cards_state).splitlines():
            lines.append(f"> {line}".rstrip())
    return lines


# Copy of `estimate_tokens` in `src/application/prompting/token_budget.rs`.
def estimate_tokens(text):
    return -(-len(text) // CHARS_PER_TOKEN)


# Copy of `render_memory_entry` in `src/application/prompting/builders/sections.rs`.
def render_memory_entry(memory_entry):
    others = f" Others: {', '.join(memory_entry['others'])}." if memory_entry["others"] else ""
    took_part = ", ".join(memory_entry["took_part"]) or "nobody of the cast"
    return (
        f"[#{memory_entry['from']}-#{memory_entry['to']}] {memory_entry['time']}. "
        f"{memory_entry['place']}. Took part: {took_part}.{others}\n"
        f"{memory_entry['what_happened'].strip()}"
    )


def memory_lines(written, listed):
    if not written:
        return []
    size = estimate_tokens("\n\n".join(render_memory_entry(found) for found in listed))
    noun = "entry" if len(listed) == 1 else "entries"
    lines = [
        f"> Memory entries written here: {len(written)} "
        f"(list after this cut: {len(listed)} {noun}, ~{size} tokens)"
    ]
    for memory_entry in written:
        lines.extend(f"> {line}".rstrip() for line in render_memory_entry(memory_entry).splitlines())
    return lines


def failed_call_line(call, summary=""):
    lead = f"{summary} — " if summary else ""
    return (
        f'[{call["kind"]} {call["id"]}]({call["file"]}): {lead}'
        f'**FAILED** {call["error_message"][:200]} '
        f'(finish_reason `{call["usage"].get("finish")}`)'
    )


def entry_label(entry):
    return "Impersonate Input" if entry["impersonated"] else entry["message_type"]


def median_of(values):
    return sorted(values)[len(values) // 2] if values else "-"


def read_story(pack):
    story = json.loads((pack / "story.json").read_text(encoding="utf-8"))
    for entry in story:
        entry["message_type"] = message_type_of(entry["message_type"])
    return story


def world_objective_keys(world_key):
    if not world_key:
        return []
    path = engine_checkout.data("worlds", str(world_key), "objectives.json")
    if not path.is_file():
        return []
    return [objective["key"] for objective in json.loads(path.read_text(encoding="utf-8"))]


def objective_map(entry):
    progress = (swipe_state(entry) or {}).get("objectives")
    return progress if isinstance(progress, dict) else None


def objective_state_of(progress_map, key):
    value = progress_map.get(key) if progress_map else None
    return value.get("state") if isinstance(value, dict) else None


def is_counted_narration(entry):
    return entry["message_type"] == "Narration" and not entry.get("event_header")


QUOTE_MATCH_RATIO = 0.85
QUOTE_STALE_AGE = 4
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
QUOTE_DASHES = str.maketrans(
    {
        "\u2010": "-",
        "\u2011": "-",
        "\u2012": "-",
        "\u2013": "-",
        "\u2014": "-",
        "\u2015": "-",
        "\u2212": "-",
    }
)


def normalize_quote_text(text):
    straightened = html.unescape(text or "").translate(QUOTE_STRAIGHTENING).translate(QUOTE_DASHES)
    return " ".join(straightened.split()).lower()


def quote_match_ratio(needle, text):
    matcher = difflib.SequenceMatcher(None, needle, text, autojunk=False)
    matched = sum(block.size for block in matcher.get_matching_blocks())
    return matched / len(needle)


def quote_source_in(story, done_at, quote):
    needle = normalize_quote_text(quote)
    if not needle:
        return None
    candidates = sorted(
        (
            (entry["id"], normalize_quote_text(entry.get("text")))
            for entry in story
            if entry["id"] <= done_at
        ),
        reverse=True,
    )
    for entry_id, text in candidates:
        if needle in text:
            return entry_id
    best_id, best_ratio = None, 0.0
    for entry_id, text in candidates:
        ratio = quote_match_ratio(needle, text)
        if ratio > best_ratio:
            best_id, best_ratio = entry_id, ratio
    return best_id if best_ratio >= QUOTE_MATCH_RATIO else None


def new_objective_row(key):
    return {
        "key": key,
        "status": "waiting",
        "became_current": "not reached",
        "done_at": None,
        "done_at_position": None,
        "narrations": 0,
        "event_narrations": 0,
        "state_narrations": None,
        "count_matches": None,
        "quote": None,
        "quote_at": None,
        "quote_age": None,
    }


def objective_rows(story, keys):
    """A Narration belongs to every Objective marked `current` in the previous Swipe state,
    because the engine counts it before any Objective can end. The opening Message is skipped,
    and event Narrations are counted apart because the engine does not count them."""
    rows_by_index = [new_objective_row(key) for key in keys]
    maps = [objective_map(entry) for entry in story]
    previous = None
    finishing_counted = {}
    for place, (entry, progress_map) in enumerate(zip(story, maps)):
        if progress_map is None:
            continue
        for index, key in enumerate(keys):
            row = rows_by_index[index]
            curr = progress_map.get(key)
            curr_state = objective_state_of(progress_map, key)
            if previous is None:
                if curr_state == "current":
                    row["became_current"] = "start"
                elif curr_state in ("done", "skipped"):
                    row["became_current"] = "before the start"
            else:
                prev_state = objective_state_of(previous, key)
                if prev_state == "current":
                    if is_counted_narration(entry):
                        row["narrations"] += 1
                    elif entry.get("event_header"):
                        row["event_narrations"] += 1
                if curr_state == "current" and prev_state != "current":
                    row["became_current"] = entry["id"]
                if curr_state in ("done", "skipped") and prev_state not in ("done", "skipped"):
                    row["done_at"] = entry["id"]
                    row["done_at_position"] = place
                    finishing_counted[index] = prev_state == "current" and is_counted_narration(entry)
                    if curr_state == "done" and isinstance(curr, dict):
                        quote = curr.get("quote")
                        if isinstance(quote, str) and quote.strip():
                            row["quote"] = quote
            if curr_state == "current" and isinstance(curr, dict) and curr.get("narrations") is not None:
                row["state_narrations"] = curr["narrations"]
            if curr_state is not None:
                row["status"] = curr_state
        previous = progress_map
    for index, row in enumerate(rows_by_index):
        if row["state_narrations"] is not None:
            expected = row["narrations"] - (1 if finishing_counted.get(index) else 0)
            row["count_matches"] = expected == row["state_narrations"]
        if row["quote"] is not None and row["done_at"] is not None:
            quote_at = quote_source_in(story, row["done_at"], row["quote"])
            row["quote_at"] = quote_at
            if quote_at is not None:
                row["quote_age"] = row["done_at"] - quote_at
    return rows_by_index, maps


def _ended_keys(progress_map, keys):
    return {
        key for key in keys if objective_state_of(progress_map, key) in ("done", "skipped")
    }


def longest_stretch(story, maps, keys):
    known = [place for place, progress_map in enumerate(maps) if progress_map is not None]
    if not known:
        return None
    boundaries = [known[0]]
    for before, after in zip(known, known[1:]):
        if _ended_keys(maps[after], keys) != _ended_keys(maps[before], keys):
            boundaries.append(after)
    ends_on_progress = boundaries[-1] == known[-1]
    if not ends_on_progress:
        boundaries.append(known[-1])
    best = None
    for start, end in zip(boundaries, boundaries[1:]):
        if best is None or end - start > best[1] - best[0]:
            best = (start, end)
    if best is None:
        best = (known[0], known[-1])
    start, end = best
    return {
        "messages": end - start,
        "from_message": story[start]["id"],
        "to_message": story[end]["id"],
        "open": end == known[-1] and not ends_on_progress,
    }


def objective_record(setup, story):
    keys = world_objective_keys(setup.get("world"))
    if not keys:
        return None
    rows_by_index, maps = objective_rows(story, keys)
    if all(progress_map is None for progress_map in maps):
        return None
    return {
        "world": setup["world"],
        "objectives": rows_by_index,
        "longest_stretch": longest_stretch(story, maps, keys),
    }


def objective_summary(record):
    if record is None:
        return None
    rows_by_index = record["objectives"]
    return {
        "done": sum(1 for row in rows_by_index if row["done_at"] is not None),
        "not_reached": [
            row["key"] for row in rows_by_index if row["became_current"] == "not reached"
        ],
        "longest_stretch": record["longest_stretch"],
    }


def objective_lines(pack):
    record = pack.objective_record
    if record is None:
        return []
    lines = [
        "## Objectives\n",
        "Each Message's Swipe state tracks every Objective (`waiting`, `current`, `done`, or "
        "`skipped`). An Objective ends at the first Message whose state marks it `done` or "
        "`skipped`. Narrations are the Narrations while the Objective was `current`, counted "
        "from the Messages as the engine counts them: an event Narration does not add, and its "
        "own number is beside it. The opening Message counts for none. `differs` marks a count "
        "that the Swipe state does not confirm.\n",
        "| Objective | Became current | Done at | Narrations | Event Narrations | Quote |\n"
        "|---|---|---|---|---|---|",
    ]
    for row in record["objectives"]:
        became = row["became_current"]
        became = f"#{became}" if isinstance(became, int) else became
        done = f'#{row["done_at"]}' if row["done_at"] is not None else "-"
        narrations = str(row["narrations"]) if row["became_current"] != "not reached" else "-"
        if row["count_matches"] is False:
            narrations += f' (differs: state says {row["state_narrations"]})'
        events = str(row["event_narrations"]) if row["became_current"] != "not reached" else "-"
        quote_cell = "-"
        if row["quote"] is not None and row["done_at"] is not None:
            if row["quote_at"] is None:
                quote_cell = "not found"
            else:
                age = row["quote_age"]
                quote_cell = f'#{row["quote_at"]} ({age} old{", stale" if age > QUOTE_STALE_AGE else ""})'
        lines.append(
            f'| `{row["key"]}` | {became} | {done} | {narrations} | {events} | {quote_cell} |'
        )
    quoted = [row for row in record["objectives"] if row.get("quote")]
    if quoted:
        lines.append("\nQuotes:")
        for row in quoted:
            quote_text = " ".join(row["quote"].split())
            lines.append(f'- `{row["key"]}`: {quote_text}')
    stretch = record["longest_stretch"]
    if stretch:
        lines.append(
            f'\nLongest stretch with no Objective done: {stretch["messages"]} Messages, '
            f'from #{stretch["from_message"]} to #{stretch["to_message"]}'
            + (", still open at the end of the story" if stretch["open"] else "")
            + "."
        )
    lines.append("")
    return lines


STORY_CALL_LABELS_IN_PACK_ORDER = {
    "narration": "Narration",
    "impersonate": "Impersonate",
    "event-narration": "Event Narration",
}
WRITER_FIRST_MESSAGE = re.compile(r"<Messages>\s*\[#(\d+)\b")


@dataclass
class Turn:
    story_call: dict
    backup_calls: list
    wait: float | None
    writer_time: float | None
    cut: bool


@dataclass
class WriteAhead:
    after: dict
    calls: list
    hold: float


@dataclass
class Waits:
    turns: list
    write_aheads: list


def seconds_between(earlier, later):
    return (
        datetime.fromisoformat(later["created_at"])
        - datetime.fromisoformat(earlier["created_at"])
    ).total_seconds()


def written_owner(call, owner_of_first):
    if call["error_message"]:
        return None
    match = WRITER_FIRST_MESSAGE.search(call["user_prompt"])
    return owner_of_first.get(int(match.group(1))) if match else None


def history_start(call):
    held = (call["cover"] or {}).get("held")
    return min(held) if held else None


def read_waits(calls, story):
    """Failed writer calls cannot be matched to an entry, so they count in the next Job as
    worst case; trailing writer calls are all write-ahead because a Job holds the Game until they
    finish."""
    owner_of_first = {
        memory_entry["from"]: entry["id"]
        for entry in story
        for memory_entry in story_memory_of(entry)
    }
    turns, write_aheads, writers = [], [], []
    previous, previous_start = None, None
    for index, call in enumerate(calls + [None]):
        if call is not None and call["kind"] == "memory":
            writers.append(index)
            continue
        is_story = call is not None and call["kind"] in STORY_KINDS
        if previous is None:
            ahead = []
        elif is_story:
            ahead = [
                found
                for found in writers
                if written_owner(calls[found], owner_of_first) == previous["owner"]
            ]
        else:
            ahead = writers
        if ahead:
            write_aheads.append(
                WriteAhead(
                    previous,
                    [calls[found] for found in ahead],
                    seconds_between(calls[ahead[0] - 1], calls[ahead[-1]]),
                )
            )
        if is_story:
            backup = [found for found in writers if found not in ahead]
            job = set(backup) | {index}
            before = next(
                (found for found in range(index - 1, -1, -1) if found not in job), None
            )
            start = history_start(call)
            history_moved = None not in (start, previous_start) and start > previous_start
            turns.append(
                Turn(
                    call,
                    [calls[found] for found in backup],
                    None if before is None else seconds_between(calls[before], call),
                    None
                    if before is None or not backup
                    else seconds_between(calls[before], calls[backup[-1]]),
                    bool(backup) or history_moved,
                )
            )
            previous, previous_start = call, start
        writers = []
    return Waits(turns, write_aheads)


def middle(values):
    return statistics.median(values) if values else None


def wait_summary(waits):
    summary = {}
    for kind in STORY_CALL_LABELS_IN_PACK_ORDER:
        turns = [turn for turn in waits.turns if turn.story_call["kind"] == kind]
        write_aheads = [found for found in waits.write_aheads if found.after["kind"] == kind]
        if not turns and not write_aheads:
            continue
        cut = [turn.wait for turn in turns if turn.cut and turn.wait is not None]
        other = [turn.wait for turn in turns if not turn.cut and turn.wait is not None]
        holds = [found.hold for found in write_aheads]
        summary[kind] = {
            "turns": len(turns),
            "other_median": middle(other),
            "cut_turns": sum(1 for turn in turns if turn.cut),
            "cut_median": middle(cut),
            "cut_largest": max(cut, default=None),
            "backup_calls": sum(len(turn.backup_calls) for turn in turns),
            "write_ahead_calls": sum(len(found.calls) for found in write_aheads),
            "hold_median": middle(holds),
            "hold_largest": max(holds, default=None),
        }
    return summary


@dataclass
class PackData:
    folder: Path
    setup: dict
    story: list
    run: dict
    calls: list
    by_entry: dict
    trailing: list
    kinds: dict
    waits: Waits
    objective_record: dict | None = None

    @property
    def tokens_in(self):
        return sum(kind["in"] for kind in self.kinds.values())

    @property
    def tokens_out(self):
        return sum(kind["out"] for kind in self.kinds.values())

    @property
    def tokens_cached(self):
        return sum(kind["cached"] for kind in self.kinds.values())

    @property
    def failed_calls(self):
        return [call for call in self.calls if call["error_message"]]

    @property
    def first_cut_call(self):
        return next(
            (call for call in self.calls if call["cover"] and call["cover"]["dropped"]),
            None,
        )


def kind_totals(calls):
    kinds = {}
    for call in calls:
        kind = kinds.setdefault(
            call["kind"], {"n": 0, "failed": 0, "in": 0, "out": 0, "cached": 0}
        )
        kind["n"] += 1
        kind["failed"] += 1 if call["error_message"] else 0
        kind["in"] += call["usage"].get("prompt", 0)
        kind["out"] += call["usage"].get("completion", 0)
        kind["cached"] += call["usage"].get("cached", 0)
    return kinds


def read_calls(folder):
    calls_path = Path(folder) / "calls.jsonl"
    if not calls_path.is_file():
        return []
    return [
        json.loads(line)
        for line in calls_path.read_text(encoding="utf-8").splitlines()
        if line.strip()
    ]


def load_pack(folder):
    setup = json.loads((folder / "setup.json").read_text(encoding="utf-8"))
    run = json.loads((folder / "run.json").read_text(encoding="utf-8"))
    story = read_story(folder)
    calls = read_calls(folder)
    by_entry = {entry["id"]: [] for entry in story}
    trailing = []
    story_times = [(entry, timestamp_key(entry["timestamp"])) for entry in story]
    for call in calls:
        read_prompts(call)
        call["kind"] = call_kind(call, story)
        call["usage"] = usage_of(call)
        call_time = timestamp_key(call["created_at"])
        before = [entry for entry, entry_time in story_times if entry_time <= call_time]
        call["cover"] = (
            history_cover(call, before) if call["kind"] in STORY_KINDS else None
        )
        call["owner"] = owner_entry(call, story)
        (by_entry[call["owner"]] if call["owner"] is not None else trailing).append(call)
        call["file"] = f'calls/{call["id"]:05d}-{call["kind"]}.md'
    return PackData(
        folder,
        setup,
        story,
        run,
        calls,
        by_entry,
        trailing,
        kind_totals(calls),
        read_waits(calls, story),
        objective_record(setup, story),
    )


def message_sections(call):
    numbered = len(call["messages"]) > 2
    sections = []
    for number, message in enumerate(call["messages"], start=1):
        role = (message["role"] or "?").capitalize()
        heading = f"{number}. {role}" if numbered else role
        sections.append(f'## {heading}\n\n```text\n{message["text"]}\n```\n\n')
    return "".join(sections)


def write_call_files(pack):
    (pack.folder / "calls").mkdir(exist_ok=True)
    for call in pack.calls:
        usage = call["usage"]
        (pack.folder / call["file"]).write_text(
            f'# Call {call["id"]} — {call["kind"]} ({call["model_name"]} via '
            f'{usage.get("host") or call["backend_name"]})\n\n'
            f'{call["created_at"]}. Tokens: {usage.get("prompt")} in, '
            f'{usage.get("completion")} out, {usage.get("cached")} cached. '
            f'Finish: {usage.get("finish")}. Allowance: {usage.get("allowance")}. '
            f'Cost: {usage.get("cost")}.\n\n'
            + (
                f'**FAILED:** {call["error_message"]}\n\n'
                if call["error_message"]
                else ""
            )
            + message_sections(call)
            + f'## Answer\n\n```text\n{call["parsed_response"]}\n```\n',
            encoding="utf-8",
        )


def setup_lines(pack):
    setup = pack.setup
    narration_connection = setup["narration_connection"] or {}
    quantifier_connection = setup["quantifier_connection"] or {}
    lines = ["## Test setup\n", "| Part | Value |\n|---|---|"]
    lines.append(f'| World / Persona | `{setup["world"]}` / `{setup["persona"]}` |')
    lines.append(
        f'| Mode, posture | {setup["narrator_mode"]}, {setup["posture"]}; '
        f'Options always on: {setup["options_always_on"]} |'
    )
    lines.append(
        f'| Scenario | `{setup["scenario"]}` |'
        if setup["scenario"]
        else "| Scenario | World default |"
    )
    lines.append(
        f'| Narration connection | {narration_connection.get("provider")} '
        f'`{narration_connection.get("model")}` '
        f'reasoning={narration_connection.get("reasoning_effort")} '
        f'max_output_tokens={narration_connection.get("max_output_tokens")} |'
    )
    history_tokens = narration_connection.get("max_history_tokens")
    lines.append(
        f'| History size | {history_tokens:,} tokens |'
        if history_tokens
        else f'| History size | {HISTORY_TOKENS_DEFAULT:,} tokens (the default) |'
    )
    lines.append(
        f'| Quantifier connection | {quantifier_connection.get("provider")} '
        f'`{quantifier_connection.get("model")}` '
        f'reasoning={quantifier_connection.get("reasoning_effort")} |'
    )
    for role, preset in setup["presets"].items():
        lines.append(f'| {role} preset | `{preset.get("id")}` ({preset.get("name", "?")}) |')
    for slot in STORED_SLOTS:
        slot_row = setup[f"{slot}_connection"] or {}
        where = "own slot" if setup[f"{slot}_slot"] else "the Narration Connection"
        lines.append(
            f'| {slot.capitalize()} connection | {slot_row.get("provider")} '
            f'`{slot_row.get("model")}` ({where}) |'
        )
    lines.append(
        f'| Budget | {setup["cycles"]} cycles, token limit {setup["token_limit"]:,}, '
        f'restart limit {setup["restart_limit"]} |'
    )
    lines.append("")
    return lines


def shown(value):
    return "unknown" if value is None else value


def duration_text(seconds):
    return "unknown" if seconds is None else f"{seconds} s"


def summary_lines(pack):
    run = pack.run
    stop = Stop(run["stop"]["reason"])
    hosts = sorted(
        {call["usage"].get("host") for call in pack.calls if call["usage"].get("host")}
    )
    allowances = [
        call["usage"]["allowance"]
        for call in pack.calls
        if call["usage"].get("allowance") is not None
    ]
    tokens_in = pack.tokens_in
    lines = ["## Summary\n"]
    lines.append(
        f'- Cycles played: {run["cycles_played"]} of {pack.setup["cycles"]}. '
        f'Story entries: {len(pack.story)}. Wall time: {duration_text(run["seconds"])}.'
    )
    lines.append(
        f'- Stopped by the token limit: {shown(run["stopped_by_limit"])}. '
        f'Game failure at the end: {run["stop"]["game_failure"] or "none"}.'
    )
    cut = run["cut_entries"] or []
    if cut:
        lines.append(
            f"- The token limit cut the last Cycle: entries #{cut[0]} to #{cut[-1]} may be "
            "incomplete, and the story shows them marked."
        )
    lines.append(
        f"- Stop: {stop.words}"
        + (f' ({run["stop"]["detail"]})' if run["stop"].get("detail") else "")
        + f'. Newest failed call: {run["stop"]["failed_call"] or "none"} '
        f'(finish_reason `{run["stop"]["finish_reason"] or "none"}`).'
    )
    if run["restarts"] is None:
        lines.append(
            f'- Restarts: unknown. Restart limit: {shown(run["restart_limit"])}.'
        )
    else:
        lines.append(
            f'- Restarts: {len(run["restarts"])} of {shown(run["restart_limit"])}.'
            + "".join(
                f'\n    - after cycle {gap["cycle"]}: finish_reason `{gap["finish_reason"]}`'
                for gap in run["restarts"]
            )
        )
    lines.append(
        f'- Tokens: {tokens_in:,} in, {pack.tokens_out:,} out, '
        f'{pack.tokens_cached:,} cached '
        f'({(100 * pack.tokens_cached / tokens_in if tokens_in else 0):.0f} % of input). '
        f'Hosts: {", ".join(hosts) or "?"}. The count covers the calls of the trial\'s '
        "Game only."
    )
    if allowances:
        lines.append(
            f'- OpenCode Go allowance, first and last call: '
            f"{allowances[0]} → {allowances[-1]}."
        )
    lines.append("")
    lines.append(
        "| Call kind | Calls | Failed | Tokens in | Tokens out | Cached |\n"
        "|---|---|---|---|---|---|"
    )
    for name, kind in sorted(pack.kinds.items()):
        lines.append(
            f'| {name} | {kind["n"]} | {kind["failed"]} | {kind["in"]:,} | '
            f'{kind["out"]:,} | {kind["cached"]:,} |'
        )
    lines.append("")
    return lines


def failure_and_cut_lines(pack):
    lines = []
    if pack.failed_calls:
        lines.append("### Failed calls\n")
        lines.extend(f"- {failed_call_line(call)}" for call in pack.failed_calls)
        lines.append("")
    first_cut = pack.first_cut_call
    lines.append("### History cut\n")
    if first_cut:
        lines.append(
            f'- First cut: [call {first_cut["id"]}]({first_cut["file"]}) drops '
            f'{len(first_cut["cover"]["dropped"])} entries.'
        )
    else:
        last = next((call for call in reversed(pack.calls) if call["cover"]), None)
        size = (
            f'; the last history block held {last["cover"]["chars"]:,} characters'
            if last
            else ""
        )
        lines.append(
            f"- No story entry fell out of the history in this trial{size}."
        )
    lines.append("")
    all_changes = [c for entry in pack.story for c in card_changes_of(entry)]
    setup = getattr(pack, "setup", {})
    if all_changes or setup.get("starting_cards"):
        lines.append("### Card changes\n")
        if all_changes:
            lines.append(f"- Card changes recorded across cuts: {len(all_changes)}.")
            for change in all_changes:
                lines.append(f"  {format_card_change(change)}")
            if setup.get("starting_cards"):
                evolved = apply_card_changes(setup["starting_cards"], all_changes)
                lines.append("")
                lines.append("```text")
                lines.append(render_cards_block(evolved))
                lines.append("```")
        else:
            lines.append("- No card changes were written in this trial.")
        lines.append("")
    return lines


def seconds_text(value):
    return "-" if value is None else f"{value:.2f} s"


def writer_count_text(calls):
    failed = sum(1 for call in calls if call["error_message"])
    if not failed:
        return str(len(calls))
    if failed == len(calls):
        return f'{len(calls)} ({"both" if failed == 2 else "all"} failed)'
    return f"{len(calls)} ({failed} failed)"


def call_link(call):
    return f'[{call["id"]}]({call["file"]})'


def wait_lines(pack):
    waits = pack.waits
    lines = [
        "### Wait\n",
        "A wait runs from the end of the newest call outside the Job to the end of its story "
        "call. The page shows the entry within its 1 s poll after that. The writer calls of a "
        "Job come right before its story call. A writer call whose entries belong to the story "
        "entry before is the write ahead of the Job before, and its hold runs from that Job's "
        "last other call to its last writer call. A failed writer call counts in the Job after "
        "it. A cut turn has writer calls in its Job, or a history that starts later than the "
        "story call before.\n",
        "| Kind of Job | Turns | Other turns, median | Cut turns | Cut wait, median | "
        "Cut wait, largest | Backup writer calls | Write-ahead calls | Write-ahead hold, "
        "median | Write-ahead hold, largest |",
        "|---|---|---|---|---|---|---|---|---|---|",
    ]
    for kind, row in wait_summary(waits).items():
        lines.append(
            f'| {STORY_CALL_LABELS_IN_PACK_ORDER[kind]} | {row["turns"]} | '
            f'{seconds_text(row["other_median"])} | '
            f'{row["cut_turns"]} | {seconds_text(row["cut_median"])} | '
            f'{seconds_text(row["cut_largest"])} | {row["backup_calls"]} | '
            f'{row["write_ahead_calls"]} | {seconds_text(row["hold_median"])} | '
            f'{seconds_text(row["hold_largest"])} |'
        )
    lines.append("")
    cut_turns = [turn for turn in waits.turns if turn.cut]
    if cut_turns:
        lines.append(
            "| Story call | Kind of Job | Writer calls before it | Writer time | Wait |\n"
            "|---|---|---|---|---|"
        )
        lines.extend(
            f'| {call_link(turn.story_call)} | '
            f'{STORY_CALL_LABELS_IN_PACK_ORDER[turn.story_call["kind"]]} | '
            f"{writer_count_text(turn.backup_calls)} | {seconds_text(turn.writer_time)} | "
            f"{seconds_text(turn.wait)} |"
            for turn in cut_turns
        )
    else:
        lines.append("- No turn cut its history in this trial.")
    lines.append("")
    if waits.write_aheads:
        lines.append(
            "| After story call | Kind of Job | Write-ahead calls | Hold |\n|---|---|---|---|"
        )
        lines.extend(
            f'| {call_link(found.after)} | '
            f'{STORY_CALL_LABELS_IN_PACK_ORDER[found.after["kind"]]} | '
            f"{writer_count_text(found.calls)} | {seconds_text(found.hold)} |"
            for found in waits.write_aheads
        )
    else:
        lines.append("- No write ahead in this trial.")
    lines.append("")
    return lines


def call_line(call):
    usage = call["usage"]
    cover = ""
    if call["cover"]:
        cover = f', history holds {len(call["cover"]["held"])} entries' + (
            f' (dropped {len(call["cover"]["dropped"])})'
            if call["cover"]["dropped"]
            else ""
        )
    tokens = (
        f'{usage.get("prompt")}+{usage.get("completion")} tok, '
        f'cached {usage.get("cached")}{cover}'
    )
    if call["error_message"]:
        return f"> - {failed_call_line(call, tokens)}"
    answer = ""
    if call["kind"] in NON_STORY_KINDS:
        answer = f' → `{(call["parsed_response"] or "").strip()[:160]}`'
    return f'> - [{call["kind"]} {call["id"]}]({call["file"]}): {tokens}{answer}'


def story_lines(pack):
    lines = ["## Story\n"]
    lines.append(
        "Each entry shows the Room and the Characters present of its Swipe state "
        "(Δ marks a change), and the memory entries written with it, with the size of the "
        "list after them, then the call that wrote it and the Quantifier call that judged it. "
        "A failed call with no entry is listed under the last entry before it.\n"
    )
    cut = set(pack.run.get("cut_entries") or [])
    prev_room, prev_present = None, None
    listed = []
    written_change_count = 0
    current_cards = copy.deepcopy(getattr(pack, "setup", {}).get("starting_cards"))
    for entry in pack.story:
        label = entry_label(entry)
        if entry["event_header"]:
            label += f' — {entry["event_header"]}'
        if entry["id"] in cut:
            label += " — cut by the token limit"
        lines.append(f'### #{entry["id"]} {label} ({words(entry["text"])} words)\n')
        lines.append(entry["text"].strip() + "\n")
        room, present = state_line(entry)
        mark = (
            " Δ"
            if (room, present) != (prev_room, prev_present) and prev_room is not None
            else ""
        )
        lines.append(f'> State: room `{room}`, present {present or "nobody"}{mark}')
        prev_room, prev_present = room, present
        written = story_memory_of(entry)
        listed = listed + written
        lines.extend(memory_lines(written, listed))
        changes_here = card_changes_of(entry)
        if changes_here:
            written_change_count += len(changes_here)
            current_cards = apply_card_changes(current_cards, changes_here)
            lines.extend(card_change_lines(changes_here, written_change_count, current_cards))
        lines.extend(call_line(call) for call in pack.by_entry.get(entry["id"], []))
        lines.append("")
    if pack.trailing:
        lines.append("### Calls after the last entry\n")
        for call in pack.trailing:
            lines.append(
                f"- {failed_call_line(call)}"
                if call["error_message"]
                else f'- [{call["kind"]} {call["id"]}]({call["file"]})'
            )
    return lines


def write_pack_markdown(pack):
    lines = [f"# Reading pack — {pack.folder.name}\n"]
    lines += setup_lines(pack)
    lines += summary_lines(pack)
    lines += objective_lines(pack)
    lines += failure_and_cut_lines(pack)
    lines += wait_lines(pack)
    lines += story_lines(pack)
    (pack.folder / "pack.md").write_text("\n".join(lines) + "\n", encoding="utf-8")


def write_summary(pack):
    first_cut = pack.first_cut_call
    summary = {
        "cycles": pack.run["cycles_played"],
        "entries": len(pack.story),
        "seconds": pack.run["seconds"],
        "tokens_in": pack.tokens_in,
        "tokens_out": pack.tokens_out,
        "cached": pack.tokens_cached,
        "kinds": pack.kinds,
        "failed": len(pack.failed_calls),
        "card_changes": sum(len(card_changes_of(entry)) for entry in pack.story),
        "first_cut_call": first_cut["id"] if first_cut else None,
        "waits": wait_summary(pack.waits),
        "objectives": objective_summary(pack.objective_record),
        "words_narration": [
            words(entry["text"])
            for entry in pack.story
            if entry["message_type"] == "Narration"
        ],
        "words_input": [
            words(entry["text"])
            for entry in pack.story
            if entry["message_type"] == "Input"
        ],
    }
    (pack.folder / "summary.json").write_text(
        json.dumps(summary, indent=2), encoding="utf-8"
    )


def write_objective_record(pack):
    path = pack.folder / "objectives.json"
    if pack.objective_record is None:
        path.unlink(missing_ok=True)
        return
    path.write_text(json.dumps(pack.objective_record, indent=2), encoding="utf-8")


def export_pack(folder):
    pack = load_pack(Path(folder))
    write_call_files(pack)
    write_pack_markdown(pack)
    write_summary(pack)
    write_objective_record(pack)
    return pack


def cmd_export(args):
    pack = export_pack(args.pack)
    print(f"Wrote {pack.folder / 'pack.md'}")


def pack_names(paths):
    absolute = [Path(os.path.abspath(path)) for path in paths]
    common = Path(os.path.commonpath([str(path.parent) for path in absolute]))
    return [path.relative_to(common).as_posix() for path in absolute]


def compare_packs(packs, out):
    paths = [Path(pack) for pack in packs]
    names = pack_names(paths)
    sums = [
        json.loads((path / "summary.json").read_text(encoding="utf-8"))
        for path in paths
    ]
    stories = [read_story(path) for path in paths]
    lines = [
        "# Trials side by side\n",
        "| | " + " | ".join(names) + " |",
        "|---|" + "---|" * len(paths),
    ]

    def row(label, read):
        lines.append(f"| {label} | " + " | ".join(str(read(s)) for s in sums) + " |")

    row("Cycles played", lambda s: s["cycles"])
    row("Story entries", lambda s: s["entries"])
    row("Wall time (s)", lambda s: shown(s["seconds"]))
    row("Tokens in / out", lambda s: f'{s["tokens_in"]:,} / {s["tokens_out"]:,}')
    row(
        "Cached input",
        lambda s: f'{(100 * s["cached"] / s["tokens_in"] if s["tokens_in"] else 0):.0f} %',
    )
    row("Failed calls", lambda s: s["failed"])
    row("Card changes", lambda s: s.get("card_changes", 0))
    row("First history cut (call)", lambda s: s["first_cut_call"] or "none")
    row(
        "Objectives done / not reached",
        lambda s: (
            f'{s["objectives"]["done"]} / {len(s["objectives"]["not_reached"])}'
            if s.get("objectives")
            else "-"
        ),
    )
    row(
        "Longest stretch with no Objective done (Messages)",
        lambda s: (
            (s["objectives"]["longest_stretch"] or {}).get("messages", "-")
            if s.get("objectives")
            else "-"
        ),
    )
    row("Narration words (median)", lambda s: median_of(s["words_narration"]))
    row("Input words (median)", lambda s: median_of(s["words_input"]))
    kinds = [
        kind for kind in STORY_CALL_LABELS_IN_PACK_ORDER if any(kind in s["waits"] for s in sums)
    ]
    for kind in kinds:
        label = STORY_CALL_LABELS_IN_PACK_ORDER[kind]

        def of_kind(text, kind=kind):
            return lambda s: text(s["waits"][kind]) if kind in s["waits"] else "-"

        row(
            f"Wait of the other turns, {label} (median)",
            of_kind(lambda waits: seconds_text(waits["other_median"])),
        )
        row(
            f"Wait of the cut turns, {label} (median / largest)",
            of_kind(
                lambda waits: f'{seconds_text(waits["cut_median"])} / '
                f'{seconds_text(waits["cut_largest"])}'
            ),
        )
        row(
            f"Writer calls, {label} (backup / write ahead)",
            of_kind(lambda waits: f'{waits["backup_calls"]} / {waits["write_ahead_calls"]}'),
        )
        row(
            f"Write-ahead hold, {label} (median / largest)",
            of_kind(
                lambda waits: f'{seconds_text(waits["hold_median"])} / '
                f'{seconds_text(waits["hold_largest"])}'
            ),
        )
    lines.append("\n## Story, entry by entry\n")
    longest = max(len(story) for story in stories)
    for index in range(longest):
        lines.append(f"### Entry {index + 1}\n")
        for name, story in zip(names, stories):
            if index < len(story):
                entry = story[index]
                lines.append(
                    f"**{name}** — {entry_label(entry)} "
                    f"({words(entry['text'])} words)\n"
                )
                lines.append("> " + entry["text"].strip().replace("\n", "\n> ") + "\n")
    path = Path(out) if out else paths[0].parent / "compare.md"
    path.write_text("\n".join(lines) + "\n", encoding="utf-8")
    return path


def cmd_compare(args):
    print(f"Wrote {compare_packs(args.packs, args.out)}")


def rebuilt_run(setup, story, calls):
    budget = setup.get("cycles")
    token_limit = setup.get("token_limit")
    restart_limit = setup.get("restart_limit")
    unknown = [
        "the start time",
        "the wall time",
        "the token-limit stop",
        "the cut entries",
        "the restarts",
    ]
    for name, value in (
        ("the Budget", budget),
        ("the token limit", token_limit),
        ("the restart limit", restart_limit),
    ):
        if value is None:
            unknown.append(name)
    tokens_total = 0
    for call in calls:
        usage = usage_of(call)
        tokens_total += usage["prompt"] + usage["completion"]
    return run_record(
        game_id=setup["game_id"],
        started=None,
        seconds=None,
        budget=budget,
        story=story,
        token_limit=token_limit,
        restart_limit=restart_limit,
        tokens_total=tokens_total,
        stopped_by_limit=None,
        cut_entries=None,
        restarts=None,
        stop=Stop.CLIENT_DIED,
        detail=(
            "the database and `setup.json` cannot know these fields, so they are null: "
            + ", ".join(unknown)
        ),
        failed=None,
        game_failure=None,
    )


def merge_stored_calls(conn, pack, game_id):
    """The live `calls.jsonl` can hold rows that retention has dropped from the DB since."""
    live = read_calls(pack)
    stored = as_source(conn).all_calls(game_id)
    by_id = {call["id"]: call for call in live}
    by_id.update({call["id"]: call for call in stored})
    calls = [by_id[call_id] for call_id in sorted(by_id)]
    (pack / "calls.jsonl").write_text(
        "".join(json.dumps(call) + "\n" for call in calls), encoding="utf-8"
    )
    return calls


def rebuild(conn, pack):
    source = as_source(conn)
    pack = Path(pack)
    setup_path = pack / "setup.json"
    if not setup_path.is_file():
        raise TrialError(f"{setup_path} does not exist; the pack names no Game")
    source.require_ready()
    setup = json.loads(setup_path.read_text(encoding="utf-8"))
    calls = merge_stored_calls(source, pack, setup["game_id"])
    story = source.game_story(setup["game_id"])
    (pack / "story.json").write_text(json.dumps(story, indent=2), encoding="utf-8")
    (pack / "run.json").write_text(
        json.dumps(rebuilt_run(setup, story, calls), indent=2), encoding="utf-8"
    )
    return export_pack(pack)


def cmd_rebuild(args, connect=sqlite3.connect):
    export_path = getattr(args, "export", None)
    with open_source(
        None if export_path else args.db,
        binary=getattr(args, "binary", None),
        data_dir=getattr(args, "data", None),
        export_path=export_path,
        connect=connect,
    ) as source:
        try:
            pack = rebuild(source, args.pack)
        except game_export.ExportError as error:
            raise TrialError(str(error)) from error
    origin = f"export {export_path}" if export_path else "the database"
    print(f"Rebuilt {pack.folder} from {origin}")


def main():
    parser = argparse.ArgumentParser(
        description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter
    )
    commands = parser.add_subparsers(dest="cmd", required=True)
    run_parser = commands.add_parser("run", help="apply a setup file and play its trials")
    run_parser.add_argument(
        "setup", help="the setup file, such as scripts/trial_setups/redmist_julian.json"
    )
    run_parser.add_argument(
        "--base", default=DEFAULT_BASE, help=f"the probe server ({DEFAULT_BASE})"
    )
    run_parser.add_argument(
        "--db", default=DEFAULT_DB, help=f"the probe server's DB ({DEFAULT_DB})"
    )
    run_parser.add_argument(
        "--binary",
        default=None,
        help="path to a Go chronicler binary that supports `export` (avoids opening SQLite directly)",
    )
    run_parser.add_argument(
        "--data",
        default=None,
        help="data directory passed to `chronicler export --data` (matches the probe server)",
    )
    run_parser.add_argument(
        "--cycles",
        type=int,
        default=None,
        help="the Budget of each trial, over the value of the setup file",
    )
    run_parser.add_argument(
        "--timeout",
        type=int,
        default=DEFAULT_TIMEOUT,
        help="seconds to wait for one run before the script stops it",
    )
    export_parser = commands.add_parser("export", help="write a pack from a trial folder")
    export_parser.add_argument("pack")
    resume_parser = commands.add_parser(
        "resume",
        help="continue the stopped Game of a trial pack to its Budget",
        description=(
            "Continue the stopped Game of a trial pack, in the same pack, until "
            "the Game has played the Budget of the pack's setup.json. The token "
            "limit and the restart limit count from the start of this resume, "
            "not over the whole Game."
        ),
    )
    resume_parser.add_argument(
        "pack", help="the trial pack folder, such as tmp/pf18/redmist_julian/trial-1"
    )
    resume_parser.add_argument(
        "--base", default=DEFAULT_BASE, help=f"the probe server ({DEFAULT_BASE})"
    )
    resume_parser.add_argument(
        "--db", default=DEFAULT_DB, help=f"the probe server's DB ({DEFAULT_DB})"
    )
    resume_parser.add_argument(
        "--binary",
        default=None,
        help="path to a Go chronicler binary that supports `export`",
    )
    resume_parser.add_argument(
        "--data",
        default=None,
        help="data directory passed to `chronicler export --data`",
    )
    resume_parser.add_argument(
        "--timeout",
        type=int,
        default=DEFAULT_TIMEOUT,
        help="seconds to wait for one run before the script stops it",
    )
    compare_parser = commands.add_parser(
        "compare", help="write the summary of two or more packs side by side"
    )
    compare_parser.add_argument("packs", nargs="+")
    compare_parser.add_argument(
        "--out", default=None, help="the summary path (compare.md beside the first pack)"
    )
    rebuild_parser = commands.add_parser(
        "rebuild",
        help="rebuild a pack from its database, after its client died",
    )
    rebuild_parser.add_argument("pack")
    rebuild_parser.add_argument(
        "--db", default=DEFAULT_DB, help=f"the probe server's DB ({DEFAULT_DB})"
    )
    rebuild_parser.add_argument(
        "--binary",
        default=None,
        help="path to a Go chronicler binary that supports `export`",
    )
    rebuild_parser.add_argument(
        "--data",
        default=None,
        help="data directory passed to `chronicler export --data`",
    )
    rebuild_parser.add_argument(
        "--export",
        default=None,
        help="saved `chronicler export` JSON file to rebuild from instead of --db",
    )
    args = parser.parse_args()
    commands_by_name = {
        "run": cmd_run,
        "export": cmd_export,
        "resume": cmd_resume,
        "compare": cmd_compare,
        "rebuild": cmd_rebuild,
    }
    try:
        commands_by_name[args.cmd](args)
    except (TrialError, engine_checkout.EngineCheckoutError) as refusal:
        sys.exit(f"trial: {refusal}")


if __name__ == "__main__":
    main()
