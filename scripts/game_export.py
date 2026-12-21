"""Read-only Go Game export client and normalizer for trial and eval tools.

Go builds replace direct SQLite table layouts with a versioned read-only CLI:

    chronicler export --db <path> (--game <id|active> | --list-games) [--data <dir>] [--out <path>]

This module calls that subcommand (or reads a saved export JSON file) and normalizes
the payload into the Python dict shapes that ``scripts/trial.py``,
``scripts/blind_playtest.py``, and ``scripts/eval/case_builders.py`` already consume.
It never queries Go's SQLite tables directly.
"""

from __future__ import annotations

import json
import os
import shutil
import sqlite3
import subprocess
from datetime import datetime, timezone
from html.parser import HTMLParser
from pathlib import Path
from typing import Literal

SUPPORTED_SCHEMA_VERSION = 1
DEFAULT_WORLDS_DIR = Path(__file__).resolve().parent.parent / "data" / "worlds"

GO_MARKER_TABLES = frozenset(
    {"active_game", "swipes", "mode_defaults", "presets", "tombstones", "docks"}
)
RUST_MARKER_TABLES = frozenset({"message_swipes", "prompt_presets", "game_docks"})

# Mirrors `provider` wire IDs in `internal/domain/settings/connection.go`.
PROVIDER_WIRE_IDS = {
    "OpenRouter": "openrouter",
    "OpenCodeGo": "opencode-go",
    "Ollama": "ollama",
    "Mock": "mock",
}

CARD_ORIGIN_MAP = {
    "memory_writer": "writer",
    "player": "person",
}


class ExportError(Exception):
    """Raised when a Go export cannot be read, validated, or mapped."""


def replace_user_placeholder(text: str, persona_name: str) -> str:
    if not persona_name or not persona_name.strip():
        return text
    return text.replace("{{user}}", persona_name)


def role_of_description(description: str) -> str | None:
    if "Appearance:" not in description:
        return None
    role = description.split("Appearance:", 1)[0].strip()
    return role or None


def provider_wire_id(provider: str) -> str:
    return PROVIDER_WIRE_IDS.get(provider, provider)


def binary_supports_export(binary: str | Path) -> bool:
    """Return True when ``binary`` responds to ``export --help`` as the Go CLI."""
    try:
        completed = subprocess.run(
            [str(binary), "export", "--help"],
            capture_output=True,
            text=True,
            check=False,
        )
    except OSError:
        return False
    combined = (completed.stdout or "") + (completed.stderr or "")
    return completed.returncode == 0 and "usage: chronicler export" in combined


def require_go_binary(binary: str | Path | None = None) -> str:
    """Resolve and validate the Go ``chronicler`` binary for ``export`` calls."""
    if binary is not None:
        candidate = str(binary)
        if not binary_supports_export(candidate):
            raise ExportError(
                f"the binary {candidate!r} does not support `chronicler export`"
            )
        return candidate
    env_bin = os.environ.get("CHRONICLER_GO_BIN")
    if env_bin:
        if not binary_supports_export(env_bin):
            raise ExportError(
                f"CHRONICLER_GO_BIN={env_bin!r} does not support `chronicler export`"
            )
        return env_bin
    found = shutil.which("chronicler")
    if found and binary_supports_export(found):
        return found
    raise ExportError(
        "the database uses the Go schema; pass --binary <path-to-chronicler> "
        "(or set CHRONICLER_GO_BIN, or pass --export <file.json>)"
    )


def detect_db_kind(
    db_path: str | Path, binary: str | Path | None = None
) -> Literal["go", "rust"]:
    """Identify whether ``db_path`` belongs to Go or Rust.

    When ``binary`` is supplied, returns ``"go"`` immediately without opening
    ``db_path`` in ``sqlite3``. Otherwise inspects ``sqlite_master`` table names
    only (read-only URI) so no Go application table is ever queried.
    """
    if binary is not None:
        return "go"
    resolved = Path(db_path).expanduser().resolve()
    conn = None
    try:
        conn = sqlite3.connect(f"file:{resolved}?mode=ro", uri=True)
        tables = {
            row[0]
            for row in conn.execute(
                "select name from sqlite_master where type = 'table'"
            )
        }
    except sqlite3.Error as error:
        raise ExportError(f"cannot inspect database {db_path}: {error}") from error
    finally:
        if conn is not None:
            conn.close()
    if tables & RUST_MARKER_TABLES:
        return "rust"
    if tables & GO_MARKER_TABLES:
        return "go"
    raise ExportError(
        f"cannot identify the schema of {db_path} (tables: {', '.join(sorted(tables)) or 'none'})"
    )


def validate_export_payload(data: object, source: str) -> dict:
    if not isinstance(data, dict):
        raise ExportError(f"{source}: export JSON must be an object")
    version = data.get("schema_version")
    if version != SUPPORTED_SCHEMA_VERSION:
        raise ExportError(
            f"{source}: unsupported export schema_version {version!r} "
            f"(expected {SUPPORTED_SCHEMA_VERSION})"
        )
    for key in ("game", "world", "story", "llm_messages", "settings"):
        if key not in data:
            raise ExportError(f"{source}: export JSON is missing `{key}`")
    return data


def load_export_file(path: str | Path) -> dict:
    target = Path(path)
    try:
        data = json.loads(target.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise ExportError(f"cannot read export file {target}: {error}") from error
    return validate_export_payload(data, str(target))


def run_export(
    binary: str | Path,
    db_path: str | Path,
    *,
    game: int | str | None = None,
    list_games: bool = False,
    data_dir: str | Path | None = None,
) -> dict:
    cmd = [str(binary), "export", "--db", str(db_path)]
    if list_games:
        cmd.append("--list-games")
    elif game is not None:
        cmd.extend(["--game", str(game)])
    else:
        raise ExportError("run_export needs either game=... or list_games=True")
    if data_dir is not None:
        cmd.extend(["--data", str(data_dir)])
    try:
        completed = subprocess.run(cmd, capture_output=True, text=True, check=False)
    except OSError as error:
        raise ExportError(f"cannot run `{cmd[0]} export`: {error}") from error
    if completed.returncode != 0:
        detail = (completed.stderr or completed.stdout or "").strip()
        raise ExportError(
            f"`{cmd[0]} export` exited {completed.returncode}: {detail or 'no output'}"
        )
    try:
        payload = json.loads(completed.stdout)
    except json.JSONDecodeError as error:
        raise ExportError(f"`{cmd[0]} export` emitted invalid JSON: {error}") from error
    if list_games:
        if not isinstance(payload, dict) or not isinstance(payload.get("game_ids"), list):
            raise ExportError(f"`{cmd[0]} export --list-games` returned an unexpected shape")
        return payload
    return validate_export_payload(payload, f"{cmd[0]} export --game {game}")


def _raw_json_text(value: object) -> str:
    if value is None:
        return ""
    if isinstance(value, str):
        return value
    return json.dumps(value)


def normalize_timestamp(value: str) -> str:
    """Normalize RFC3339Nano timestamps to fixed-width UTC microseconds so string order matches time order."""
    if not value:
        return value
    parsed = datetime.fromisoformat(value)
    if parsed.tzinfo is None:
        parsed = parsed.replace(tzinfo=timezone.utc)
    else:
        parsed = parsed.astimezone(timezone.utc)
    return parsed.strftime("%Y-%m-%dT%H:%M:%S.%fZ")


def normalize_swipe_state(state: dict | None) -> dict:
    """Convert Go ``ExportSwipeState`` into Rust's serialized ``SwipeState`` shape."""
    state = state or {}
    out: dict = {
        "movement": {
            "current_room_id": state.get("current_room_id", ""),
            "added_rooms": dict(state.get("added_rooms") or {}),
            "player_chosen_room": bool(state.get("player_chosen_room")),
        },
        "scene": {
            "characters_present": list(state.get("characters_present") or []),
        },
        "encounters": {
            "characters": dict(state.get("encounters") or {}),
        },
        "fired_triggers": list(state.get("fired_triggers") or []),
    }
    event_record = state.get("event_record")
    if event_record:
        out["event_record"] = {
            "trigger_key": event_record.get("trigger_key", ""),
            "repeat": bool(event_record.get("repeat")),
            "header_name": event_record.get("name", ""),
            "direction": event_record.get("direction", ""),
        }
    loaded = state.get("loaded_entries") or {}
    if loaded.get("characters") or loaded.get("lore"):
        out["loaded_entries"] = {
            "characters": dict(loaded.get("characters") or {}),
            "lore": dict(loaded.get("lore") or {}),
        }
    held = state.get("held_by_repeating_triggers") or []
    if held:
        out["held_by_repeating_triggers"] = list(held)
    progress = state.get("objective_progress")
    if isinstance(progress, dict):
        if progress.get("done"):
            out["objective"] = "done"
        elif progress.get("current_key"):
            out["objective"] = {
                "current": {
                    "key": progress["current_key"],
                    "narrations": progress.get("narration_count", 0),
                }
            }
    return out


def normalize_memory_entry(entry: dict) -> dict:
    return {
        "message_id": entry["owning_message_id"],
        "from": entry["first_message_id"],
        "to": entry["last_message_id"],
        "time": entry["story_time"],
        "place": entry["place"],
        "took_part": list(entry.get("took_part") or []),
        "others": list(entry.get("others") or []),
        "what_happened": entry["what_happened"],
    }


def normalize_card_change(change: dict) -> dict:
    target_kind = change["target_kind"]
    card_id = "_persona" if target_kind == "persona" else change.get("target_id")
    partner_kind = change.get("partner_kind") or None
    partner_id_raw = change.get("partner_id") or None
    with_id = "_persona" if partner_kind == "persona" else partner_id_raw
    with_name = change.get("partner_name") or (with_id if with_id else None)
    origin = CARD_ORIGIN_MAP.get(change["origin"], change["origin"])
    return {
        "message_id": change.get("owning_message_id"),
        "origin": origin,
        "source_message": change["source_message_id"],
        "card_kind": target_kind,
        "card_id": card_id,
        "card_name": change.get("target_name") or card_id or "",
        "field": change["field"],
        "with_kind": partner_kind,
        "with_id": with_id,
        "with_name": with_name,
        "replaces": change.get("replaced_text", ""),
        "text": change.get("new_text", ""),
    }


def _active_swipe(message: dict) -> dict:
    swipes = message.get("swipes") or []
    active_index = message.get("active_swipe_index")
    for swipe in swipes:
        if swipe.get("active"):
            return swipe
    for swipe in swipes:
        if swipe.get("index") == active_index:
            return swipe
    raise ExportError(f"message {message.get('id')} has no active swipe")


def _message_type_and_flags(kind: str, event_record: dict | None) -> tuple[str, int, str | None]:
    if kind == "typed_input":
        return "Input", 0, None
    if kind == "impersonate_input":
        return "Input", 1, None
    if kind == "event_narration":
        header = (event_record or {}).get("name") or None
        return "Narration", 0, header
    return "Narration", 0, None


def normalize_story(export: dict, *, include_attachments: bool = True) -> list[dict]:
    """Convert Go ``ExportMessage[]`` into the story row dicts used by ``trial.py``."""
    rows = []
    for message in export.get("story") or []:
        swipe = _active_swipe(message)
        state = swipe.get("swipe_state") or {}
        event_record = swipe.get("event_record") or state.get("event_record")
        message_type, impersonated, event_header = _message_type_and_flags(
            message.get("kind", ""), event_record
        )
        row: dict = {
            "id": message["id"],
            "message_type": message_type,
            "kind": message.get("kind", ""),
            "timestamp": normalize_timestamp(message["timestamp"]),
            "swipe_index": swipe["index"],
            "text": swipe.get("text", ""),
            "event_header": event_header,
            "impersonated": impersonated,
            "state": json.dumps(normalize_swipe_state(state)),
            "maker": None,
        }
        if include_attachments:
            row["memory_entries"] = [
                normalize_memory_entry(entry)
                for entry in (swipe.get("memory_entries") or [])
            ]
            row["card_changes"] = [
                normalize_card_change(change)
                for change in (swipe.get("card_changes") or [])
            ]
        rows.append(row)
    return rows


def _normalize_raw_request(value: object) -> str:
    if isinstance(value, dict) and isinstance(value.get("messages"), list):
        # Go's mock adapter marshals `ports.PromptPart` without JSON tags (`Role`/`Text`).
        messages = value["messages"]
        if messages and all(
            isinstance(m, dict) and "role" not in m and "Role" in m and "Text" in m
            for m in messages
        ):
            normalized = {
                **value,
                "messages": [
                    {"role": m["Role"], "content": m["Text"]} for m in messages
                ],
            }
            return json.dumps(normalized)
    return _raw_json_text(value)


def normalize_llm_message(msg: dict) -> dict:
    """Convert Go ``ExportLLMMessage`` into Rust's ``llm_messages`` row dict shape."""
    return {
        "id": msg["id"],
        "agent_name": msg["role"],
        "backend_name": msg["provider"],
        "model_name": msg["model"],
        "raw_request_json": _normalize_raw_request(msg.get("raw_request")),
        "raw_response_json": _raw_json_text(msg.get("raw_response")),
        "parsed_response": msg.get("parsed_text", ""),
        "error_message": msg.get("error") or None,
        "created_at": normalize_timestamp(msg["at"]),
        "game_id": msg.get("game_id"),
        "call_kind": msg.get("kind"),
        "unprompted_entries": json.dumps(msg.get("unprompted_entries") or []),
    }


def normalize_connection(conn: dict | None) -> dict | None:
    if conn is None:
        return None
    out: dict = {
        "id": conn["id"],
        "name": conn.get("name", ""),
        "provider": conn["provider"],
        "model": conn["model"],
        "single_user_message": bool(conn.get("single_user_message")),
    }
    for key in ("base_url", "reasoning_effort", "provider_order"):
        value = conn.get(key)
        if value:
            out[key] = list(value) if isinstance(value, list) else value
    for key in (
        "max_context_tokens",
        "max_history_tokens",
        "max_output_tokens",
        "call_timeout_secs",
    ):
        value = conn.get(key)
        if value:
            out[key] = value
    if conn.get("pin_provider_order"):
        out["pin_provider_order"] = True
    return out


def normalize_preset(preset: dict | None, preset_id: str) -> dict:
    if preset is None or preset.get("id") != preset_id:
        return {"id": preset_id, "missing": True}
    return {
        "id": preset["id"],
        "name": preset["name"],
        "preset_type": preset["kind"],
        "role": preset.get("role") or None,
        "instructions": preset.get("instructions") or None,
        "writing_style": preset.get("writing_style") or None,
        "output_format": preset.get("output_format") or None,
        "is_default": 1 if preset.get("is_default") else 0,
        "allowed_modes": json.dumps(preset.get("allowed_modes") or []),
        "option_count": preset.get("option_count"),
        "response_length": preset.get("response_length") or None,
    }


def starting_cards_from_export(export: dict) -> dict | None:
    world = export.get("world") or {}
    persona = world.get("persona")
    characters = sorted(world.get("characters") or [], key=lambda c: c.get("id", ""))
    if not persona and not characters:
        return None
    persona_name = persona.get("name", "") if persona else ""
    id_to_name = {char["id"]: char["name"] for char in characters}
    cards: dict = {}
    for char in characters:
        rels = char.get("relationships") or []
        cards[char["id"]] = {
            "kind": "character",
            "id": char["id"],
            "name": char["name"],
            "role": replace_user_placeholder(
                role_of_description(char.get("description") or "") or "", persona_name
            )
            or None,
            "scenario": replace_user_placeholder(
                (char.get("scenario") or "").strip(), persona_name
            )
            or None,
            "secrets": replace_user_placeholder(
                (char.get("secrets") or "").strip(), persona_name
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
    if persona:
        cards["_persona"] = {
            "kind": "persona",
            "id": "_persona",
            "name": persona_name,
            "role": replace_user_placeholder(
                role_of_description(persona.get("description") or "") or "", persona_name
            )
            or None,
            "scenario": replace_user_placeholder(
                (persona.get("scenario") or "").strip(), persona_name
            )
            or None,
            "secrets": replace_user_placeholder(
                (persona.get("secrets") or "").strip(), persona_name
            )
            or None,
            "relationships": [],
        }
    return cards


def setup_snapshot_from_export(export: dict, setup: dict, game_id: int) -> dict:
    game_settings = (export.get("game") or {}).get("settings") or {}
    settings = export.get("settings") or {}
    slots = settings.get("slots") or {}
    connections = {
        conn["id"]: normalize_connection(conn)
        for conn in (settings.get("connections") or [])
    }
    exported_presets = settings.get("presets") or {}
    presets = {
        role: normalize_preset(exported_presets.get(role), preset_id)
        for role, preset_id in setup["presets"].items()
    }
    impersonate_slot = slots.get("impersonate") or None
    options_slot = slots.get("options") or None
    snapshot = {
        "game_id": game_id,
        "world": setup["world"],
        "persona": setup["persona"],
        "narrator_mode": setup["mode"],
        "posture": f"{setup['perspective']} person, {setup['tense']} tense",
        "scenario": setup["scenario"],
        "authors_note": game_settings.get("authors_note", ""),
        "options_always_on": bool(game_settings.get("options_always_on")),
        "cycles": setup["cycles"],
        "token_limit": setup["token_limit"],
        "restart_limit": setup["restart_limit"],
        "narration_connection": connections.get(setup["connections"]["narration"]),
        "quantifier_connection": connections.get(setup["connections"]["quantifier"]),
        "impersonate_slot": impersonate_slot,
        "impersonate_connection": connections.get(
            impersonate_slot or setup["connections"]["narration"]
        ),
        "options_slot": options_slot,
        "options_connection": connections.get(
            options_slot or setup["connections"]["narration"]
        ),
        "agents": list(settings.get("agents") or []),
        "presets": presets,
    }
    starting_cards = starting_cards_from_export(export)
    if starting_cards is not None:
        snapshot["starting_cards"] = starting_cards
    return snapshot


class _ConnectionFormParser(HTMLParser):
    """Extracts submitted form values from ``GET /fragment/connections/{id}/edit``."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.in_form = False
        self.fields: dict[str, str] = {}
        self._select_name: str | None = None
        self._select_options: list[tuple[str, bool]] = []
        self._textarea_name: str | None = None
        self._textarea_parts: list[str] = []

    def handle_starttag(self, tag: str, attrs: list[tuple[str, str | None]]) -> None:
        attr = dict(attrs)
        if tag == "form":
            self.in_form = True
            return
        if not self.in_form:
            return
        if tag == "input":
            name = attr.get("name")
            if not name:
                return
            input_type = (attr.get("type") or "text").lower()
            if input_type in ("checkbox", "radio"):
                if "checked" in attr:
                    self.fields[name] = attr.get("value") or "on"
            elif input_type not in ("submit", "button", "reset"):
                self.fields[name] = attr.get("value") or ""
        elif tag == "select":
            self._select_name = attr.get("name")
            self._select_options = []
        elif tag == "option" and self._select_name is not None:
            value = attr.get("value")
            if value is not None:
                self._select_options.append((value, "selected" in attr))
        elif tag == "textarea":
            self._textarea_name = attr.get("name")
            self._textarea_parts = []

    def handle_data(self, data: str) -> None:
        if self._textarea_name is not None:
            self._textarea_parts.append(data)

    def handle_endtag(self, tag: str) -> None:
        if tag == "form":
            self.in_form = False
        elif tag == "select" and self._select_name is not None:
            selected = next(
                (val for val, is_sel in self._select_options if is_sel), None
            )
            if selected is not None:
                self.fields[self._select_name] = selected
            self._select_name = None
            self._select_options = []
        elif tag == "textarea" and self._textarea_name is not None:
            self.fields[self._textarea_name] = "".join(self._textarea_parts)
            self._textarea_name = None
            self._textarea_parts = []


def parse_connection_edit_form(html_body: str, *, fallback_provider: str | None = None) -> dict[str, str]:
    """Parse all fields of a Connection edit form HTML fragment.

    Go omits ``Mock`` from ``SelectableProviders``, so the edit form leaves no
    ``conn_provider`` option selected for a Mock Connection; ``fallback_provider``
    preserves it instead of letting the caller submit an empty or wrong provider.
    """
    parser = _ConnectionFormParser()
    parser.feed(html_body)
    parser.close()
    if "conn_provider" not in parser.fields and fallback_provider:
        parser.fields["conn_provider"] = fallback_provider
    for required in ("conn_name", "conn_provider", "conn_model"):
        if not parser.fields.get(required):
            raise ExportError(
                f"the Connection edit form did not contain `{required}`"
            )
    if "conn_api_key" not in parser.fields:
        raise ExportError(
            "the Connection edit form did not contain `conn_api_key`"
        )
    return parser.fields


def update_connection_history_size(
    client,
    connection: dict,
    history_tokens: int | None,
    request_factory,
) -> None:
    """Update ``max_history_tokens`` through Settings HTTP routes, preserving all other fields."""
    current = connection.get("max_history_tokens") or None
    if current == history_tokens:
        return
    conn_id = connection["id"]
    html_body = client.send(
        request_factory("GET", f"/fragment/connections/{conn_id}/edit", None),
        quiet=True,
    )
    form = parse_connection_edit_form(
        html_body,
        fallback_provider=provider_wire_id(connection.get("provider", "")),
    )
    form["conn_max_history_tokens"] = "" if history_tokens is None else str(history_tokens)
    client.send(request_factory("POST", f"/connections/{conn_id}/edit", form))


def _load_world_json(worlds_dir: Path, world_key: str) -> dict:
    path = worlds_dir / world_key / "world.json"
    if not path.is_file():
        raise ExportError(f"the database holds no World `{world_key}` (and {path} does not exist)")
    try:
        return json.loads(path.read_text(encoding="utf-8"))
    except (OSError, json.JSONDecodeError) as error:
        raise ExportError(f"cannot read World file {path}: {error}") from error


class StaticExportSource:
    """Read-only source backed by one saved ``GameExport`` JSON payload."""

    def __init__(self, export: dict):
        self._export = export

    def export_game(self, game_id: int) -> dict:
        exported_id = (self._export.get("game") or {}).get("id")
        if exported_id != game_id:
            raise ExportError(
                f"the export file holds Game {exported_id}, not Game {game_id}"
            )
        return self._export

    def require_ready(self) -> None:
        return None

    def newest_game_id(self) -> int:
        game_id = (self._export.get("game") or {}).get("id")
        return int(game_id) if isinstance(game_id, int) else 0

    def newest_call_id(self, game_id: int | None = None) -> int:
        calls = self.all_calls(game_id if game_id is not None else self.newest_game_id())
        return max((call["id"] for call in calls), default=0)

    def stored_failure(self, game_id: int) -> str | None:
        failure = (self.export_game(game_id).get("game") or {}).get("failure")
        if isinstance(failure, dict):
            return failure.get("line") or failure.get("raw") or None
        return None

    def story_rows(self, game_id: int) -> list[dict]:
        return normalize_story(self.export_game(game_id), include_attachments=False)

    def game_story(self, game_id: int) -> list[dict]:
        return normalize_story(self.export_game(game_id), include_attachments=True)

    def opening_message_id(self, game_id: int) -> int | None:
        story = self.story_rows(game_id)
        return story[0]["id"] if story else None

    def all_calls(self, game_id: int) -> list[dict]:
        export = self.export_game(game_id)
        calls = [
            normalize_llm_message(msg) for msg in (export.get("llm_messages") or [])
        ]
        calls.sort(key=lambda call: call["id"])
        return calls

    def new_calls(self, game_id: int, after_id: int) -> list[dict]:
        return [call for call in self.all_calls(game_id) if call["id"] > after_id]

    def objective_keys(self, game_id: int) -> list[str]:
        objectives = (self.export_game(game_id).get("world") or {}).get("objectives") or []
        return [obj["key"] for obj in objectives if isinstance(obj, dict) and obj.get("key")]

    def all_games_calls_and_story(self) -> tuple[list[dict], list[dict]]:
        game_id = self.newest_game_id()
        return self.all_calls(game_id), self.story_rows(game_id)


class GoExportSource:
    """Read-only source backed by ``<binary> export`` over a Go SQLite database."""

    def __init__(
        self,
        binary: str | Path,
        db_path: str | Path,
        data_dir: str | Path | None = None,
    ):
        self.binary = str(binary)
        self.db_path = Path(db_path)
        self.data_dir = Path(data_dir) if data_dir is not None else None
        self.worlds_dir = (self.data_dir / "worlds") if self.data_dir else DEFAULT_WORLDS_DIR

    def list_games(self) -> dict:
        return run_export(
            self.binary, self.db_path, list_games=True, data_dir=self.data_dir
        )

    def export_game(self, game_id: int | str) -> dict:
        return run_export(
            self.binary, self.db_path, game=game_id, data_dir=self.data_dir
        )

    def _active_or_latest_export(self) -> dict:
        listing = self.list_games()
        active = listing.get("active_game_id")
        game_ids = listing.get("game_ids") or []
        if active is not None:
            return self.export_game(active)
        if game_ids:
            return self.export_game(game_ids[-1])
        raise ExportError(
            "the database holds no Games; start the probe server once so it boots a Game"
        )

    def require_ready(self) -> None:
        return None

    def newest_game_id(self) -> int:
        game_ids = self.list_games().get("game_ids") or []
        return max(game_ids, default=0)

    def newest_call_id(self, game_id: int | None = None) -> int:
        if game_id is not None:
            calls = self.all_calls(game_id)
            return max((call["id"] for call in calls), default=0)
        calls = [
            normalize_llm_message(msg)
            for msg in (self._active_or_latest_export().get("llm_messages") or [])
        ]
        return max((call["id"] for call in calls), default=0)

    def stored_failure(self, game_id: int) -> str | None:
        failure = (self.export_game(game_id).get("game") or {}).get("failure")
        if isinstance(failure, dict):
            return failure.get("line") or failure.get("raw") or None
        return None

    def story_rows(self, game_id: int) -> list[dict]:
        return normalize_story(self.export_game(game_id), include_attachments=False)

    def game_story(self, game_id: int) -> list[dict]:
        return normalize_story(self.export_game(game_id), include_attachments=True)

    def opening_message_id(self, game_id: int) -> int | None:
        story = self.story_rows(game_id)
        return story[0]["id"] if story else None

    def all_calls(self, game_id: int) -> list[dict]:
        export = self.export_game(game_id)
        calls = [
            normalize_llm_message(msg) for msg in (export.get("llm_messages") or [])
        ]
        calls.sort(key=lambda call: call["id"])
        return calls

    def new_calls(self, game_id: int, after_id: int) -> list[dict]:
        return [call for call in self.all_calls(game_id) if call["id"] > after_id]

    def objective_keys(self, game_id: int) -> list[str]:
        objectives = (self.export_game(game_id).get("world") or {}).get("objectives") or []
        return [obj["key"] for obj in objectives if isinstance(obj, dict) and obj.get("key")]

    def _world_meta(self, world_key: str) -> dict:
        export = self._active_or_latest_export()
        world = export.get("world") or {}
        if world.get("world_key") == world_key:
            return world
        return _load_world_json(self.worlds_dir, world_key)

    def world_options_always_on(self, world_key: str) -> bool:
        return bool(self._world_meta(world_key).get("options_always_on"))

    def world_scenarios(self, world_key: str) -> list[dict]:
        return list(self._world_meta(world_key).get("scenarios") or [])

    def settings(self) -> dict:
        return self._active_or_latest_export().get("settings") or {}

    def check_connections(self, setup: dict, stored_slots: tuple[str, ...]) -> dict:
        settings = self.settings()
        known = {
            conn["id"]: conn for conn in (settings.get("connections") or [])
        }
        missing = [
            f'{name} `{setup["connections"][name]}`'
            for name in ("narration", "quantifier")
            if setup["connections"][name] not in known
        ]
        if missing:
            raise ExportError(f"the database holds no Connection {', '.join(missing)}")
        slots = settings.get("slots") or {}
        for slot in stored_slots:
            wanted = setup["connections"].get(slot)
            stored = slots.get(slot) or None
            if wanted is not None and wanted != stored:
                raise ExportError(
                    f"the database holds the {slot} slot `{stored or 'empty'}`, and the "
                    f"setup asks for `{wanted}`: no route sets it"
                )
        return known

    def set_history_size(self, setup: dict, client, request_factory) -> None:
        settings = self.settings()
        slots = settings.get("slots") or {}
        connections = {
            conn["id"]: conn for conn in (settings.get("connections") or [])
        }
        narrator_ids = {
            setup["connections"]["narration"],
            (slots.get("impersonate") or None) or setup["connections"]["narration"],
        }
        for conn_id in sorted(narrator_ids):
            conn = connections.get(conn_id)
            if conn is None:
                continue
            update_connection_history_size(
                client, conn, setup["history_tokens"], request_factory
            )

    def setup_snapshot(self, setup: dict, game_id: int) -> dict:
        return setup_snapshot_from_export(self.export_game(game_id), setup, game_id)

    def all_games_calls_and_story(self) -> tuple[list[dict], list[dict]]:
        game_ids = self.list_games().get("game_ids") or []
        calls_by_id: dict[int, dict] = {}
        story: list[dict] = []
        for game_id in game_ids:
            export = self.export_game(game_id)
            for msg in export.get("llm_messages") or []:
                call = normalize_llm_message(msg)
                calls_by_id[call["id"]] = call
            story.extend(normalize_story(export, include_attachments=False))
        calls = [calls_by_id[call_id] for call_id in sorted(calls_by_id)]
        return calls, story
