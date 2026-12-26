"""Unit and Go-integration tests for ``scripts/game_export.py`` and dual-mode trial/eval tools.

The unit tests run everywhere without a Go toolchain by using saved ``GameExport`` JSON
payloads, a tiny Python shim posing as ``chronicler export``, and fake HTTP transports.
``GoIntegrationTests`` compiles ``/workspace/chronicler-engine-go/cmd/chronicler`` into a
temporary directory (or uses ``CHRONICLER_GO_BIN``) and drives a live Go server with the
Mock provider, asserting zero ``sqlite3.connect`` calls on Go databases.
"""

from __future__ import annotations

import argparse
import json
import os
import shutil
import socket
import sqlite3
import stat
import subprocess
import sys
import tempfile
import time
import unittest
import urllib.request
from pathlib import Path
from unittest import mock

HERE = Path(__file__).resolve().parent
SCRIPTS = HERE.parent
REPO_ROOT = SCRIPTS.parent
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))
sys.path.insert(0, str(HERE))

from engine_support import engine_at, fake_checkout, use_engine  # noqa: E402
import blind_playtest  # noqa: E402
import case_builders  # noqa: E402
import case_sets  # noqa: E402
import engine_checkout  # noqa: E402
import game_export  # noqa: E402
import loop as eval_loop  # noqa: E402
import trial  # noqa: E402
from test_trial import FakeClock, write_setup  # noqa: E402


def setUpModule():
    unittest.enterModuleContext(engine_at())


GO_REPO = Path("/workspace/chronicler-engine-go")
GO_PATH_PREFIX = "/home/node/.local/go/bin:/home/node/go/bin:/home/node/.local/bin"


def sample_export(
    *,
    game_id: int = 1,
    calls: list[dict] | None = None,
    story: list[dict] | None = None,
    connections: list[dict] | None = None,
    history_tokens: int = 0,
) -> dict:
    if connections is None:
        conn = {
            "id": "mock-main",
            "name": "Mock Main",
            "provider": "Mock",
            "model": "mock-1",
            "single_user_message": False,
        }
        if history_tokens:
            conn["max_history_tokens"] = history_tokens
        connections = [conn]
    if story is None:
        story = [
            {
                "id": 1,
                "kind": "opening_narration",
                "timestamp": "2026-12-21T01:00:00.123456789Z",
                "active_swipe_index": 0,
                "swipes": [
                    {
                        "index": 0,
                        "active": True,
                        "text": "The hall stands silent.",
                        "swipe_state": {
                            "current_room_id": "hall",
                            "added_rooms": {},
                            "player_chosen_room": False,
                            "characters_present": ["alec"],
                            "encounters": {
                                "alec": {"times_met": 1, "currently_meeting": True}
                            },
                            "fired_triggers": [],
                            "loaded_entries": {"characters": {"alec": 1}, "lore": {}},
                            "held_by_repeating_triggers": [
                                {"kind": "character", "character_id": "alec"}
                            ],
                            "objectives": {
                                "meet_alec": {"state": "current", "started_at": 0},
                                "leave": {"state": "waiting"},
                            },
                        },
                        "memory_entries": [],
                        "card_changes": [],
                    },
                    {
                        "index": 1,
                        "active": False,
                        "text": "Alternate opening ignored.",
                        "swipe_state": {
                            "current_room_id": "cellar",
                            "added_rooms": {},
                            "player_chosen_room": False,
                            "characters_present": [],
                            "encounters": {},
                            "fired_triggers": [],
                            "loaded_entries": {"characters": {}, "lore": {}},
                            "objectives": {},
                        },
                        "memory_entries": [],
                        "card_changes": [],
                    },
                ],
            },
            {
                "id": 2,
                "kind": "impersonate_input",
                "timestamp": "2026-12-21T01:00:01Z",
                "active_swipe_index": 0,
                "swipes": [
                    {
                        "index": 0,
                        "active": True,
                        "text": "Leon steps forward.",
                        "swipe_state": {
                            "current_room_id": "hall",
                            "added_rooms": {},
                            "player_chosen_room": False,
                            "characters_present": ["alec"],
                            "encounters": {},
                            "fired_triggers": [],
                            "loaded_entries": {"characters": {}, "lore": {}},
                            "objectives": {
                                "meet_alec": {
                                    "state": "done",
                                    "started_at": 0,
                                    "ended_at": 2,
                                    "quote": "Leon steps forward.",
                                },
                                "leave": {"state": "current", "narrations": 1, "started_at": 2},
                            },
                            "narration_count": 1,
                            "nudge_first_shown": {"hurry": 1},
                        },
                        "memory_entries": [],
                        "card_changes": [],
                    }
                ],
            },
            {
                "id": 3,
                "kind": "event_narration",
                "timestamp": "2026-12-21T01:00:02Z",
                "active_swipe_index": 0,
                "swipes": [
                    {
                        "index": 0,
                        "active": True,
                        "text": "A bell tolls in the yard.",
                        "event_record": {
                            "trigger_key": "bell_rings",
                            "repeat": False,
                            "name": "The Bell",
                            "direction": "Ring the bell.",
                        },
                        "swipe_state": {
                            "current_room_id": "hall",
                            "added_rooms": {},
                            "player_chosen_room": False,
                            "characters_present": ["alec"],
                            "encounters": {},
                            "fired_triggers": ["bell_rings"],
                            "event_record": {
                                "trigger_key": "bell_rings",
                                "repeat": False,
                                "name": "The Bell",
                                "direction": "Ring the bell.",
                            },
                            "loaded_entries": {"characters": {}, "lore": {}},
                            "objectives": {},
                        },
                        "memory_entries": [
                            {
                                "id": 1,
                                "owning_message_id": 3,
                                "owning_swipe_index": 0,
                                "first_message_id": 1,
                                "last_message_id": 2,
                                "story_time": "Morning",
                                "place": "Hall",
                                "took_part": ["Leon"],
                                "others": ["Alec"],
                                "what_happened": "They met in the hall.",
                                "position": 0,
                            }
                        ],
                        "card_changes": [
                            {
                                "id": 1,
                                "game_id": game_id,
                                "owning_message_id": 3,
                                "owning_swipe_index": 0,
                                "origin": "memory_writer",
                                "source_message_id": 2,
                                "target_kind": "character",
                                "target_id": "alec",
                                "target_name": "Alec",
                                "field": "relationship",
                                "partner_kind": "persona",
                                "partner_id": "leon_blackwood",
                                "partner_name": "Leon",
                                "replaced_text": "",
                                "new_text": "Wary of Leon.",
                                "created_at": "2026-12-21T01:00:02Z",
                            },
                            {
                                "id": 2,
                                "game_id": game_id,
                                "owning_message_id": 3,
                                "owning_swipe_index": 0,
                                "origin": "player",
                                "source_message_id": 2,
                                "target_kind": "persona",
                                "target_id": "leon_blackwood",
                                "target_name": "Leon",
                                "field": "secrets",
                                "replaced_text": "Old secret.",
                                "new_text": "New secret.",
                                "created_at": "2026-12-21T01:00:02Z",
                            },
                        ],
                    }
                ],
            },
        ]
    if calls is None:
        calls = [
            {
                "id": 1,
                "game_id": game_id,
                "role": "narrator",
                "kind": "impersonate",
                "connection_name": "Mock Main",
                "provider": "Mock",
                "model": "mock-1",
                "at": "2026-12-21T01:00:01Z",
                "raw_request": {
                    "model": "mock-1",
                    "messages": [
                        {"Role": "system", "Text": "Write the player character."},
                        {"Role": "user", "Text": "The hall stands silent."},
                    ],
                },
                "raw_response": {"content": "Leon steps forward."},
                "parsed_text": "Leon steps forward.",
                "error": "",
            },
            {
                "id": 2,
                "game_id": game_id,
                "role": "trigger",
                "kind": "event",
                "connection_name": "Mock Main",
                "provider": "Mock",
                "model": "mock-1",
                "at": "2026-12-21T01:00:02Z",
                "raw_request": {
                    "max_tokens": 1000,
                    "messages": [
                        {"role": "system", "content": "Write the event."},
                        {"role": "user", "content": "Ring the bell."},
                    ],
                },
                "raw_response": None,
                "parsed_text": "",
                "error": "boom",
                "unprompted_entries": ["alec"],
            },
        ]
    return {
        "schema_version": 2,
        "exported_at": "2026-12-21T01:01:00Z",
        "game": {
            "id": game_id,
            "world_key": "death_flag",
            "persona_key": "leon_blackwood",
            "name": "Death Flag",
            "display_name": "Death Flag",
            "created_at": "2026-12-21T01:00:00Z",
            "updated_at": "2026-12-21T01:00:02Z",
            "settings": {
                "narrator_mode": "novel",
                "perspective": "third",
                "tense": "past",
                "presets": {
                    "system": "system_default",
                    "quantifier": "quantifier_default",
                    "impersonate": "impersonate_default",
                    "options": "options_default",
                },
                "options_always_on": False,
                "authors_note": "Stay alert.",
            },
        },
        "world": {
            "world_key": "death_flag",
            "name": "Death Flag",
            "options_always_on": False,
            "scenarios": [
                {
                    "id": "dungeon_start",
                    "name": "Dungeon",
                    "description": "",
                    "starting_room_id": "hall",
                    "text": "The hall stands silent.",
                    "characters": ["alec"],
                },
                {
                    "id": "courtyard_start",
                    "name": "Courtyard",
                    "description": "",
                    "starting_room_id": "hall",
                    "text": "The courtyard is empty.",
                    "characters": ["alec"],
                },
            ],
            "objectives": [],
            "persona": {
                "key": "leon_blackwood",
                "name": "Leon",
                "description": "Young noble. Appearance: dark coat.",
                "personality": "",
                "scenario": "Trapped.",
                "secrets": "Knows the future.",
                "example_dialogue": "",
                "inventory": [],
            },
            "characters": [
                {
                    "id": "alec",
                    "name": "Alec",
                    "description": "Guard of {{user}}. Appearance: steel plate.",
                    "personality": "",
                    "scenario": "Watches {{user}}.",
                    "secrets": "Loyal.",
                    "example_dialogue": "",
                    "inventory": [],
                    "relationships": [{"with": "alec", "static": "Knows {{user}}."}],
                }
            ],
        },
        "story": story,
        "card_changes": [],
        "llm_messages": calls,
        "settings": {
            "connections": connections,
            "slots": {"narration": "mock-main", "quantifier": "mock-main"},
            "agents": [],
            "presets": {
                "system": {
                    "id": "system_default",
                    "name": "Default",
                    "kind": "system",
                    "role": "Narrate",
                    "instructions": "",
                    "writing_style": "",
                    "output_format": "",
                    "allowed_modes": ["novel"],
                    "is_default": True,
                },
                "quantifier": {
                    "id": "quantifier_default",
                    "name": "Default",
                    "kind": "quantifier",
                    "role": "",
                    "instructions": "",
                    "writing_style": "",
                    "output_format": "",
                    "allowed_modes": ["novel"],
                    "is_default": True,
                },
                "impersonate": {
                    "id": "impersonate_default",
                    "name": "Default",
                    "kind": "impersonate",
                    "role": "",
                    "instructions": "",
                    "writing_style": "",
                    "output_format": "",
                    "allowed_modes": ["novel"],
                    "is_default": True,
                },
                "options": {
                    "id": "options_default",
                    "name": "Default",
                    "kind": "options",
                    "role": "",
                    "instructions": "",
                    "writing_style": "",
                    "output_format": "",
                    "allowed_modes": ["novel"],
                    "is_default": True,
                    "option_count": 3,
                },
            },
        },
    }


def mock_edit_form_html(
    *,
    name: str = "Mock Main",
    model: str = "mock-1",
    history: str = "",
    api_key: str = "",
    selected_provider: str | None = None,
    single_user: bool = False,
) -> str:
    def opt(value: str, label: str) -> str:
        sel = " selected" if selected_provider == value else ""
        return f'<option value="{value}"{sel}>{label}</option>'

    checked = " checked" if single_user else ""
    return (
        '<div class="connection-form" data-dialog-form>'
        '<form hx-post="/connections/mock-main/edit" hx-swap="none">'
        f'<input type="text" name="conn_name" value="{name}" />'
        '<select name="conn_provider">'
        + opt("openrouter", "OpenRouter")
        + opt("opencode-go", "OpenCode Go")
        + opt("ollama", "Ollama")
        + "</select>"
        f'<input type="text" name="conn_model" value="{model}" />'
        '<input type="number" name="conn_max_context_tokens" value="32768" />'
        f'<input type="number" name="conn_max_history_tokens" value="{history}" />'
        '<input type="number" name="conn_max_output_tokens" value="" />'
        '<input type="number" name="conn_call_timeout_secs" value="" />'
        '<select name="conn_reasoning_effort"><option value="" selected>Provider default</option></select>'
        f'<input type="password" name="conn_api_key" value="{api_key}" />'
        '<input type="text" name="conn_base_url" value="" />'
        f'<input type="checkbox" name="single_user_message" value="true"{checked} />'
        '<input type="text" name="conn_provider_order" value="" />'
        '<input type="checkbox" name="pin_provider_order" value="true" />'
        "</form></div>"
    )


def write_fake_go_cli(directory: Path, state_path: Path, log_path: Path | None = None) -> Path:
    script = directory / "fake_chronicler.py"
    script.write_text(
        f"""#!/usr/bin/env python3
import json, sys
from pathlib import Path
args = sys.argv[1:]
log_path = {str(log_path) if log_path is not None else None!r}
if log_path is not None:
    with Path(log_path).open("a", encoding="utf-8") as fh:
        fh.write(json.dumps(args) + "\\n")
if args == ["export", "--help"]:
    print("usage: chronicler export --db <path> (--game <id|active> | --list-games)")
    sys.exit(0)
if args[:1] != ["export"]:
    sys.exit(2)
state = json.loads(Path({str(state_path)!r}).read_text(encoding="utf-8"))
if "--list-games" in args:
    ids = sorted(int(k) for k in state["games"])
    active = state.get("active_game_id")
    print(json.dumps({{"active_game_id": active, "game_ids": ids}}))
    sys.exit(0)
if "--game" in args:
    idx = args.index("--game")
    selector = args[idx + 1]
    gid = state["active_game_id"] if selector == "active" else int(selector)
    print(json.dumps(state["games"][str(gid)]))
    sys.exit(0)
sys.exit(2)
""",
        encoding="utf-8",
    )
    script.chmod(script.stat().st_mode | stat.S_IEXEC)
    return script


class FakeGoEnv:
    def __init__(self, directory: Path):
        self.directory = directory
        self.state_path = directory / "state.json"
        self.log_path = directory / "cli_args.jsonl"
        self.db_path = directory / "go.sqlite"
        self.db_path.write_bytes(b"not-a-real-sqlite-opened-by-python")
        self.requests: list[tuple[str, str, dict | None]] = []
        self.busy = False
        self.state = {
            "active_game_id": 1,
            "games": {"1": sample_export(game_id=1)},
        }
        self._save()
        self.binary = write_fake_go_cli(directory, self.state_path, self.log_path)

    def _save(self):
        self.state_path.write_text(json.dumps(self.state), encoding="utf-8")

    def transport(self, base, method, path, form=None, headers=None):
        self.requests.append((method, path, dict(form) if form is not None else None))
        if method == "GET" and path == "/fragment/connections/mock-main/edit":
            conn = self.state["games"]["1"]["settings"]["connections"][0]
            hist = str(conn.get("max_history_tokens") or "")
            return 200, mock_edit_form_html(history=hist, api_key="sk-keep-me")
        if method == "POST" and path == "/connections/mock-main/edit":
            conn = self.state["games"]["1"]["settings"]["connections"][0]
            assert form["conn_provider"] == "mock", form
            assert form["conn_api_key"] == "sk-keep-me", form
            raw = form.get("conn_max_history_tokens", "").strip()
            if raw:
                conn["max_history_tokens"] = int(raw)
            else:
                conn.pop("max_history_tokens", None)
            self._save()
            return 200, ""
        if method == "POST" and path in (
            "/connections/set-narrator",
            "/connections/set-quantifier",
            "/status/reset-busy",
        ):
            return 200, ""
        if method == "POST" and path == "/games":
            new_id = max(int(k) for k in self.state["games"]) + 1
            exp = sample_export(game_id=new_id, calls=[], story=sample_export()["story"][:1])
            exp["settings"] = self.state["games"]["1"]["settings"]
            self.state["games"][str(new_id)] = exp
            self.state["active_game_id"] = new_id
            self._save()
            return 200, ""
        if method == "POST" and path.startswith("/games/") and path.endswith("/switch"):
            gid = int(path.split("/")[2])
            self.state["active_game_id"] = gid
            self._save()
            return 200, ""
        if method == "POST" and path.startswith("/message/") and "/swipe/" in path:
            parts = path.strip("/").split("/")
            msg_id = int(parts[1])
            swipe_index = int(parts[3])
            gid = int(headers["X-Chronicler-Game"])
            game = self.state["games"][str(gid)]
            for message in game["story"]:
                if message["id"] == msg_id:
                    message["active_swipe_index"] = swipe_index
                    for swipe in message["swipes"]:
                        swipe["active"] = swipe["index"] == swipe_index
            self._save()
            return 200, ""
        if method == "POST" and path == "/autoplay":
            gid = int(headers["X-Chronicler-Game"])
            cycles = int(form["cycles"])
            game = self.state["games"][str(gid)]
            for _ in range(cycles):
                next_msg = len(game["story"]) + 1
                next_call = len(game["llm_messages"]) + 1
                game["story"].append(
                    {
                        "id": next_msg,
                        "kind": "typed_input",
                        "timestamp": f"2026-12-21T01:0{next_msg}:00Z",
                        "active_swipe_index": 0,
                        "swipes": [
                            {
                                "index": 0,
                                "active": True,
                                "text": f"action {next_msg}",
                                "swipe_state": game["story"][0]["swipes"][0]["swipe_state"],
                                "memory_entries": [],
                                "card_changes": [],
                            }
                        ],
                    }
                )
                game["story"].append(
                    {
                        "id": next_msg + 1,
                        "kind": "narration",
                        "timestamp": f"2026-12-21T01:0{next_msg}:01Z",
                        "active_swipe_index": 0,
                        "swipes": [
                            {
                                "index": 0,
                                "active": True,
                                "text": f"narration for {next_msg}",
                                "swipe_state": game["story"][0]["swipes"][0]["swipe_state"],
                                "memory_entries": [],
                                "card_changes": [],
                            }
                        ],
                    }
                )
                game["llm_messages"].append(
                    {
                        "id": next_call,
                        "game_id": gid,
                        "role": "narrator",
                        "kind": "narration",
                        "connection_name": "Mock Main",
                        "provider": "Mock",
                        "model": "mock-1",
                        "at": f"2026-12-21T01:0{next_msg}:01Z",
                        "raw_request": {
                            "messages": [
                                {"Role": "system", "Text": "Narrate."},
                                {"Role": "user", "Text": f"<LatestMessage>action {next_msg}</LatestMessage>"},
                            ]
                        },
                        "raw_response": {
                            "usage": {"prompt_tokens": 100, "completion_tokens": 20}
                        },
                        "parsed_text": f"narration for {next_msg}",
                        "error": "",
                    }
                )
            self._save()
            return 200, ""
        if method == "GET" and path == "/debug/is_busy":
            return 200, "false"
        raise AssertionError(f"unexpected request {method} {path} {form}")


class GameExportUnitTests(unittest.TestCase):
    def setUp(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        engine = fake_checkout(directory.name, "go.mod")
        shutil.copytree(REPO_ROOT / "data", engine / "data", dirs_exist_ok=True)
        use_engine(self, engine)

    def test_validate_export_payload_rejects_bad_version_or_missing_keys(self):
        with self.assertRaises(game_export.ExportError):
            game_export.validate_export_payload([], "bad")
        with self.assertRaises(game_export.ExportError):
            game_export.validate_export_payload({"schema_version": 9}, "bad")
        with self.assertRaises(game_export.ExportError):
            game_export.validate_export_payload({"schema_version": 2}, "bad")

    def test_normalizes_story_state_memory_card_changes_and_calls(self):
        exp = sample_export()
        story = game_export.normalize_story(exp)
        self.assertEqual([e["id"] for e in story], [1, 2, 3])
        self.assertEqual([e["message_type"] for e in story], ["Narration", "Input", "Narration"])
        self.assertEqual([e["impersonated"] for e in story], [0, 1, 0])
        self.assertEqual(story[0]["text"], "The hall stands silent.")
        self.assertEqual(story[2]["event_header"], "The Bell")

        state0 = json.loads(story[0]["state"])
        self.assertEqual(state0["movement"]["current_room_id"], "hall")
        self.assertEqual(state0["scene"]["characters_present"], ["alec"])
        self.assertEqual(state0["encounters"]["characters"]["alec"]["times_met"], 1)
        self.assertEqual(
            state0["objectives"],
            {"meet_alec": {"state": "current", "started_at": 0}, "leave": {"state": "waiting"}},
        )
        state1 = json.loads(story[1]["state"])
        self.assertEqual(state1["objectives"]["meet_alec"]["quote"], "Leon steps forward.")
        self.assertEqual((state1["narration_count"], state1["nudge_first_shown"]), (1, {"hurry": 1}))
        self.assertNotIn("objectives", json.loads(story[2]["state"]))
        self.assertEqual(
            json.loads(story[2]["state"])["event_record"]["header_name"], "The Bell"
        )

        self.assertEqual(story[2]["memory_entries"][0]["from"], 1)
        self.assertEqual(story[2]["memory_entries"][0]["to"], 2)
        self.assertEqual(story[2]["memory_entries"][0]["time"], "Morning")
        self.assertEqual(story[2]["card_changes"][0]["origin"], "writer")
        self.assertEqual(story[2]["card_changes"][0]["with_id"], "_persona")
        self.assertEqual(story[2]["card_changes"][1]["origin"], "person")
        self.assertEqual(story[2]["card_changes"][1]["card_id"], "_persona")

        call0 = game_export.normalize_llm_message(exp["llm_messages"][0])
        self.assertIsNone(call0["error_message"])
        req0 = json.loads(call0["raw_request_json"])
        self.assertEqual(
            req0["messages"][0],
            {"role": "system", "content": "Write the player character."},
        )
        call1 = game_export.normalize_llm_message(exp["llm_messages"][1])
        self.assertEqual(call1["error_message"], "boom")
        self.assertEqual(call1["raw_response_json"], "")
        self.assertEqual(json.loads(call1["unprompted_entries"]), ["alec"])

    def test_starting_cards_and_setup_snapshot_replace_user_placeholder(self):
        exp = sample_export()
        setup = {
            "world": "death_flag",
            "persona": "leon_blackwood",
            "mode": "novel",
            "perspective": "third",
            "tense": "past",
            "scenario": None,
            "options_always_on": False,
            "presets": {
                "system": "system_default",
                "quantifier": "quantifier_default",
                "impersonate": "impersonate_default",
                "options": "missing_preset",
            },
            "connections": {"narration": "mock-main", "quantifier": "mock-main"},
            "cycles": 2,
            "token_limit": 1000,
            "restart_limit": 1,
        }
        snap = game_export.setup_snapshot_from_export(exp, setup, 1)
        self.assertEqual(snap["authors_note"], "Stay alert.")
        self.assertEqual(snap["starting_cards"]["alec"]["role"], "Guard of Leon.")
        self.assertEqual(snap["starting_cards"]["_persona"]["name"], "Leon")
        self.assertEqual(
            snap["starting_cards"]["alec"]["relationships"][0]["text"], "Knows Leon."
        )
        self.assertTrue(snap["presets"]["options"]["missing"])

    def test_parse_connection_edit_form_and_update_history_size(self):
        html = mock_edit_form_html(history="", api_key="sk-secret", single_user=True)
        parsed = game_export.parse_connection_edit_form(html, fallback_provider="mock")
        self.assertEqual(parsed["conn_provider"], "mock")
        self.assertEqual(parsed["conn_api_key"], "sk-secret")
        self.assertEqual(parsed["single_user_message"], "true")
        self.assertNotIn("pin_provider_order", parsed)

        sent = []

        class StubClient:
            def send(self, req, quiet=False):
                sent.append(req)
                if req.method == "GET":
                    return html
                return ""

        conn = {"id": "mock-main", "provider": "Mock", "max_history_tokens": 8192}
        game_export.update_connection_history_size(
            StubClient(), conn, 8192, trial.TrialRequest
        )
        self.assertEqual(sent, [])

        game_export.update_connection_history_size(
            StubClient(), conn, 4096, trial.TrialRequest
        )
        self.assertEqual([r.method for r in sent], ["GET", "POST"])
        self.assertEqual(sent[1].form["conn_max_history_tokens"], "4096")
        self.assertEqual(sent[1].form["conn_provider"], "mock")
        self.assertEqual(sent[1].form["conn_api_key"], "sk-secret")

    def test_detect_db_kind_and_zero_sqlite_when_binary_supplied(self):
        with tempfile.TemporaryDirectory() as directory:
            go_db = Path(directory) / "go.sqlite"
            rust_db = Path(directory) / "rust.db"
            sqlite3.connect(go_db).executescript(
                "create table active_game(id integer); create table swipes(id integer);"
            )
            sqlite3.connect(rust_db).executescript(
                "create table message_swipes(id integer); create table prompt_presets(id text);"
            )
            self.assertEqual(game_export.detect_db_kind(go_db), "go")
            self.assertEqual(game_export.detect_db_kind(rust_db), "rust")
            with mock.patch.object(
                game_export.sqlite3, "connect", side_effect=AssertionError("sqlite touched")
            ):
                self.assertEqual(game_export.detect_db_kind(go_db, binary="/bin/fake"), "go")

    def test_rebuild_from_export_json_and_case_builders_from_json(self):
        exp = sample_export()
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            export_path = tmp / "export.json"
            export_path.write_text(json.dumps(exp), encoding="utf-8")
            pack = tmp / "trial-1"
            pack.mkdir()
            snap = game_export.setup_snapshot_from_export(
                exp,
                {
                    "world": "death_flag",
                    "persona": "leon_blackwood",
                    "mode": "novel",
                    "perspective": "third",
                    "tense": "past",
                    "scenario": None,
                    "options_always_on": False,
                    "presets": {
                        "system": "system_default",
                        "quantifier": "quantifier_default",
                        "impersonate": "impersonate_default",
                        "options": "options_default",
                    },
                    "connections": {"narration": "mock-main", "quantifier": "mock-main"},
                    "cycles": 1,
                    "token_limit": 1000,
                    "restart_limit": 1,
                },
                1,
            )
            (pack / "setup.json").write_text(json.dumps(snap), encoding="utf-8")
            with mock.patch.object(
                sqlite3, "connect", side_effect=AssertionError("sqlite touched")
            ):
                trial.cmd_rebuild(
                    argparse.Namespace(
                        pack=str(pack), db=None, binary=None, data=None, export=str(export_path)
                    )
                )
                cases = case_builders.build_from_calls([export_path])
            self.assertTrue((pack / "pack.md").is_file())
            self.assertEqual(
                sorted(c["kind"] for c in cases), ["event-narration", "impersonate"]
            )
            self.assertEqual(
                cases[0]["messages"][0]["content"], "Write the player character."
            )
            self.assertEqual(
                cases[1]["messages"][0]["content"], "Write the event."
            )

    def test_trial_run_resume_rebuild_compare_with_go_shim_never_touches_sqlite(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            env = FakeGoEnv(tmp)
            out = tmp / "out"
            setup_path = write_setup(
                tmp,
                {
                    "world": "death_flag",
                    "persona": "leon_blackwood",
                    "mode": "novel",
                    "perspective": "third",
                    "tense": "past",
                    "presets": {
                        "system": "system_default",
                        "impersonate": "impersonate_default",
                        "quantifier": "quantifier_default",
                        "options": "options_default",
                    },
                    "connections": {"narration": "mock-main", "quantifier": "mock-main"},
                    "history_tokens": 8192,
                    "cycles": 1,
                    "token_limit": 100000,
                    "restart_limit": 1,
                    "repeats": 1,
                    "out": str(out),
                },
            )
            poison = lambda *_a, **_kw: (_ for _ in ()).throw(AssertionError("sqlite touched"))
            clock = FakeClock()
            trial.cmd_run(
                argparse.Namespace(
                    setup=str(setup_path),
                    base="http://fake",
                    db=str(env.db_path),
                    binary=str(env.binary),
                    data=None,
                    cycles=1,
                    timeout=60,
                ),
                transport=env.transport,
                connect=poison,
                clock=clock,
            )
            pack = out / "trial-1"
            self.assertEqual(
                env.state["games"]["1"]["settings"]["connections"][0]["max_history_tokens"],
                8192,
            )
            self.assertTrue((pack / "pack.md").is_file())
            setup_json = json.loads((pack / "setup.json").read_text(encoding="utf-8"))
            setup_json["cycles"] = 2
            (pack / "setup.json").write_text(json.dumps(setup_json), encoding="utf-8")

            resumed = trial.cmd_resume(
                argparse.Namespace(
                    pack=str(pack),
                    base="http://fake",
                    db=str(env.db_path),
                    binary=str(env.binary),
                    data=None,
                    timeout=60,
                ),
                transport=env.transport,
                connect=poison,
                clock=clock,
            )
            self.assertEqual(resumed["cycles_played"], 2)
            self.assertEqual(len(resumed["resumed_after"]), 1)

            trial.cmd_rebuild(
                argparse.Namespace(
                    pack=str(pack),
                    db=str(env.db_path),
                    binary=str(env.binary),
                    data=None,
                    export=None,
                ),
                connect=poison,
            )
            compare_path = trial.compare_packs([pack, pack], tmp / "compare.md")
            self.assertTrue(compare_path.is_file())

    def test_opening_message_id_and_scenario_swipe_in_cmd_run(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            env = FakeGoEnv(tmp)
            env.state["games"]["2"] = sample_export(game_id=2, story=[], calls=[])
            env._save()
            source = game_export.GoExportSource(env.binary, env.db_path)
            self.assertEqual(source.opening_message_id(1), 1)
            self.assertIsNone(source.opening_message_id(2))

            out = tmp / "out"
            setup_path = write_setup(
                tmp,
                {
                    "world": "death_flag",
                    "persona": "leon_blackwood",
                    "mode": "novel",
                    "perspective": "third",
                    "tense": "past",
                    "scenario": "courtyard_start",
                    "presets": {
                        "system": "system_default",
                        "impersonate": "impersonate_default",
                        "quantifier": "quantifier_default",
                        "options": "options_default",
                    },
                    "connections": {"narration": "mock-main", "quantifier": "mock-main"},
                    "cycles": 1,
                    "token_limit": 100000,
                    "restart_limit": 1,
                    "repeats": 1,
                    "out": str(out),
                },
            )
            poison = lambda *_a, **_kw: (_ for _ in ()).throw(AssertionError("sqlite touched"))
            trial.cmd_run(
                argparse.Namespace(
                    setup=str(setup_path),
                    base="http://fake",
                    db=str(env.db_path),
                    binary=str(env.binary),
                    data=None,
                    cycles=1,
                    timeout=60,
                ),
                transport=env.transport,
                connect=poison,
                clock=FakeClock(),
            )
            self.assertIn(("POST", "/message/1/swipe/1", {}), env.requests)
            setup_json = json.loads((out / "trial-1" / "setup.json").read_text(encoding="utf-8"))
            self.assertEqual(setup_json["scenario"], "courtyard_start")

    def test_require_go_binary_and_run_export_error_cases(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            missing = tmp / "does-not-exist"
            with self.assertRaises(game_export.ExportError):
                game_export.require_go_binary(missing)

            bad_help = tmp / "bad_help.py"
            bad_help.write_text("#!/usr/bin/env python3\nimport sys\nsys.exit(1)\n", encoding="utf-8")
            bad_help.chmod(bad_help.stat().st_mode | stat.S_IEXEC)
            with mock.patch.dict(os.environ, {"CHRONICLER_GO_BIN": str(bad_help)}):
                with self.assertRaises(game_export.ExportError):
                    game_export.require_go_binary()
            with mock.patch.dict(os.environ, {}, clear=False):
                os.environ.pop("CHRONICLER_GO_BIN", None)
                with mock.patch.object(game_export.shutil, "which", return_value=None):
                    with self.assertRaises(game_export.ExportError):
                        game_export.require_go_binary()

            env = FakeGoEnv(tmp)
            with mock.patch.dict(os.environ, {"CHRONICLER_GO_BIN": str(env.binary)}):
                self.assertEqual(game_export.require_go_binary(), str(env.binary))

            with self.assertRaises(game_export.ExportError):
                game_export.run_export(missing, env.db_path, list_games=True)
            with self.assertRaises(game_export.ExportError):
                game_export.run_export(bad_help, env.db_path, list_games=True)
            with self.assertRaises(game_export.ExportError):
                game_export.run_export(env.binary, env.db_path)

            bad_json = tmp / "bad_json.py"
            bad_json.write_text("#!/usr/bin/env python3\nprint('not-json')\n", encoding="utf-8")
            bad_json.chmod(bad_json.stat().st_mode | stat.S_IEXEC)
            with self.assertRaises(game_export.ExportError):
                game_export.run_export(bad_json, env.db_path, game=1)

            bad_shape = tmp / "bad_shape.py"
            bad_shape.write_text("#!/usr/bin/env python3\nprint('{\"ok\": true}')\n", encoding="utf-8")
            bad_shape.chmod(bad_shape.stat().st_mode | stat.S_IEXEC)
            with self.assertRaises(game_export.ExportError):
                game_export.run_export(bad_shape, env.db_path, list_games=True)

    def test_set_history_size_clears_max_history_tokens_when_none(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            env = FakeGoEnv(tmp)
            env.state["games"]["1"]["settings"]["connections"][0]["max_history_tokens"] = 8192
            env._save()
            source = game_export.GoExportSource(env.binary, env.db_path)
            client = trial.ProbeClient("http://fake", env.transport)
            setup = {"connections": {"narration": "mock-main"}, "history_tokens": None}
            source.set_history_size(setup, client, trial.TrialRequest)
            self.assertEqual(
                [(m, p) for m, p, _ in env.requests],
                [
                    ("GET", "/fragment/connections/mock-main/edit"),
                    ("POST", "/connections/mock-main/edit"),
                ],
            )
            self.assertEqual(env.requests[1][2]["conn_max_history_tokens"], "")
            self.assertNotIn(
                "max_history_tokens", env.state["games"]["1"]["settings"]["connections"][0]
            )

            env.requests.clear()
            source.set_history_size(setup, client, trial.TrialRequest)
            self.assertEqual(env.requests, [])

    def test_eval_loop_cases_from_calls_with_binary_and_data(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            env = FakeGoEnv(tmp)
            data_dir = tmp / "custom_data"
            data_dir.mkdir()
            cases_root = tmp / "cases"
            with mock.patch.object(case_sets, "CASES_ROOT", cases_root):
                with mock.patch.object(
                    sqlite3, "connect", side_effect=AssertionError("sqlite touched")
                ):
                    exit_code = eval_loop.main(
                        [
                            "cases",
                            "from-calls",
                            str(env.db_path),
                            "--name",
                            "go-calls",
                            "--source-commit",
                            "abc123",
                            "--binary",
                            str(env.binary),
                            "--data",
                            str(data_dir),
                        ]
                    )
            self.assertEqual(exit_code, 0)
            set_meta = json.loads((cases_root / "go-calls" / "set.json").read_text(encoding="utf-8"))
            self.assertEqual(set_meta["cases"], 2)
            cli_calls = [
                json.loads(line)
                for line in env.log_path.read_text(encoding="utf-8").splitlines()
            ]
            self.assertTrue(
                any("--data" in argv and str(data_dir) in argv for argv in cli_calls)
            )

    def test_a_go_export_or_database_beside_the_rust_checkout_is_refused(self):
        use_engine(self, REPO_ROOT)
        with tempfile.TemporaryDirectory() as directory:
            env = FakeGoEnv(Path(directory))
            saved = Path(directory) / "export.json"
            saved.write_text("{}", encoding="utf-8")
            for source in ({"db_path": env.db_path, "binary": env.binary}, {"export_path": saved}):
                with self.subTest(source=list(source)), self.assertRaisesRegex(
                    engine_checkout.EngineCheckoutError, "belongs to the go engine"
                ):
                    with trial.open_source(**source):
                        pass

    def test_detect_db_kind_raises_export_error_on_missing_or_unknown_path(self):
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            with self.assertRaises(game_export.ExportError):
                game_export.detect_db_kind(tmp / "missing.sqlite")
            empty_db = tmp / "empty.sqlite"
            sqlite3.connect(empty_db).close()
            with self.assertRaises(game_export.ExportError):
                game_export.detect_db_kind(empty_db)

    def test_parse_connection_edit_form_requires_api_key_and_model(self):
        full_html = mock_edit_form_html(api_key="")
        parsed = game_export.parse_connection_edit_form(full_html, fallback_provider="mock")
        self.assertEqual(parsed["conn_api_key"], "")

        missing_key_html = full_html.replace('name="conn_api_key"', 'name="renamed_api_key"')
        with self.assertRaises(game_export.ExportError):
            game_export.parse_connection_edit_form(missing_key_html, fallback_provider="mock")

        missing_model_html = full_html.replace('name="conn_model"', 'name="renamed_model"')
        with self.assertRaises(game_export.ExportError):
            game_export.parse_connection_edit_form(missing_model_html, fallback_provider="mock")

        empty_model_html = mock_edit_form_html(model="")
        with self.assertRaises(game_export.ExportError):
            game_export.parse_connection_edit_form(empty_model_html, fallback_provider="mock")

    def test_timestamps_normalized_and_compared_chronologically(self):
        exp = sample_export()
        exp["story"][0]["timestamp"] = "2026-12-21T01:00:00Z"
        exp["story"][1]["timestamp"] = "2026-12-21T01:00:00.5Z"
        exp["story"][2]["timestamp"] = "2026-12-21T03:00:00.123456789+02:00"
        exp["llm_messages"][0]["at"] = "2026-12-21T01:00:00Z"
        exp["llm_messages"][1]["at"] = "2026-12-21T01:00:00.5Z"

        story = game_export.normalize_story(exp)
        calls = [game_export.normalize_llm_message(m) for m in exp["llm_messages"]]
        self.assertEqual(story[0]["timestamp"], "2026-12-21T01:00:00.000000Z")
        self.assertEqual(story[1]["timestamp"], "2026-12-21T01:00:00.500000Z")
        self.assertEqual(story[2]["timestamp"], "2026-12-21T01:00:00.123456Z")
        self.assertLess(story[0]["timestamp"], story[1]["timestamp"])
        self.assertEqual(calls[0]["created_at"], "2026-12-21T01:00:00.000000Z")
        self.assertEqual(calls[1]["created_at"], "2026-12-21T01:00:00.500000Z")
        self.assertLess(calls[0]["created_at"], calls[1]["created_at"])

        mixed_story = [
            {"id": 1, "text": "a", "timestamp": "2026-12-21T01:00:00Z", "message_type": '"Narration"', "impersonated": 0, "state": "{}"},
            {"id": 2, "text": "b", "timestamp": "2026-12-21T01:00:00.5Z", "message_type": '"Input"', "impersonated": 0, "state": "{}"},
        ]
        call_at_zero = {
            "id": 10,
            "agent_name": "narrator",
            "user_prompt": "",
            "parsed_response": "unmatched",
            "created_at": "2026-12-21T01:00:00Z",
        }
        self.assertEqual(trial.owner_entry(call_at_zero, mixed_story), 1)
        call_at_half = {**call_at_zero, "created_at": "2026-12-21T01:00:00.5Z"}
        self.assertEqual(trial.owner_entry(call_at_half, mixed_story), 2)


class FixedPlayerProvider:
    def __init__(self, actions):
        self._actions = list(actions)
        self._index = 0

    def chat(self, payload):
        user = payload["messages"][-1]["content"]
        if "Do not type an Action this time." in user:
            text = "fun: the scene moved forward cleanly."
        else:
            text = self._actions[min(self._index, len(self._actions) - 1)]
            self._index += 1
        return {
            "choices": [{"message": {"content": text}, "finish_reason": "stop"}],
            "usage": {
                "prompt_tokens": 10,
                "completion_tokens": 5,
                "opencode": {"list_cost": 0.0},
            },
        }


def _wait_ready(proc: subprocess.Popen, base: str) -> None:
    for _ in range(100):
        if proc.poll() is not None:
            out, err = proc.communicate()
            raise RuntimeError(f"server exited {proc.returncode}: {out.decode()} {err.decode()}")
        try:
            with urllib.request.urlopen(base + "/changes", timeout=1) as resp:
                if resp.status == 200:
                    return
        except Exception:
            time.sleep(0.1)
    raise RuntimeError(f"{base} did not become ready")


def _free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return sock.getsockname()[1]


class GoIntegrationTests(unittest.TestCase):
    go_bin: Path | None = None
    _tmpdir: tempfile.TemporaryDirectory | None = None

    @classmethod
    def setUpClass(cls) -> None:
        env_bin = os.environ.get("CHRONICLER_GO_BIN")
        if env_bin and game_export.binary_supports_export(env_bin):
            cls.go_bin = Path(env_bin)
            return
        if not GO_REPO.is_dir():
            raise unittest.SkipTest("Go repo /workspace/chronicler-engine-go not present")
        cls._tmpdir = tempfile.TemporaryDirectory()
        out_bin = Path(cls._tmpdir.name) / "chronicler"
        env = dict(os.environ)
        env["PATH"] = f"{GO_PATH_PREFIX}:{env.get('PATH', '')}"
        try:
            completed = subprocess.run(
                ["go", "build", "-o", str(out_bin), "./cmd/chronicler"],
                cwd=str(GO_REPO),
                env=env,
                capture_output=True,
                text=True,
                check=False,
            )
        except OSError as error:
            raise unittest.SkipTest(f"cannot run go build: {error}") from error
        if completed.returncode != 0:
            raise RuntimeError(f"cannot build the Go program: {completed.stderr.strip()}")
        cls.go_bin = out_bin

    @classmethod
    def tearDownClass(cls) -> None:
        if cls._tmpdir is not None:
            cls._tmpdir.cleanup()

    def test_blind_playtest_rebuild_compare_and_case_builders_against_live_go_server(self):
        assert self.go_bin is not None
        use_engine(self, GO_REPO)
        with tempfile.TemporaryDirectory() as directory:
            tmp = Path(directory)
            data_dir = tmp / "data"
            shutil.copytree(REPO_ROOT / "data", data_dir)
            settings_path = data_dir / "settings.json"
            settings = json.loads(settings_path.read_text(encoding="utf-8"))
            settings["connections"] = [
                {
                    "id": "mock-main",
                    "name": "Mock Main",
                    "provider": "Mock",
                    "model": "mock-1",
                    "max_context_tokens": 32768,
                },
                {
                    "id": "keyed-conn",
                    "name": "Keyed Conn",
                    "provider": "OpenRouter",
                    "model": "openai/gpt-4o-mini",
                    "api_key": "sk-never-exported",
                },
            ]
            settings["narration_connection_id"] = "mock-main"
            settings["quantifier_connection_id"] = "mock-main"
            settings_path.write_text(json.dumps(settings, indent=2), encoding="utf-8")

            db_path = tmp / "go.sqlite"
            port = _free_port()
            base = f"http://127.0.0.1:{port}"
            proc = subprocess.Popen(
                [
                    str(self.go_bin),
                    "-world",
                    "death_flag",
                    "-persona",
                    "leon_blackwood",
                    "-addr",
                    f"127.0.0.1:{port}",
                    "-data",
                    str(data_dir),
                    "-db",
                    str(db_path),
                ],
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
            )
            try:
                _wait_ready(proc, base)
                self.assertTrue(game_export.binary_supports_export(self.go_bin))
                out_dir = tmp / "blind_out"
                setup_path = write_setup(
                    tmp,
                    {
                        "world": "death_flag",
                        "persona": "leon_blackwood",
                        "mode": "novel",
                        "perspective": "third",
                        "tense": "past",
                        "presets": {
                            "system": "system_default",
                            "impersonate": "impersonate_default",
                            "quantifier": "quantifier_default",
                            "options": "options_default",
                        },
                        "connections": {"narration": "mock-main", "quantifier": "mock-main"},
                        "history_tokens": 8192,
                        "cycles": 2,
                        "token_limit": 100000,
                        "restart_limit": 1,
                        "repeats": 1,
                        "out": str(out_dir),
                    },
                )
                poison = lambda *_a, **_kw: (_ for _ in ()).throw(AssertionError("sqlite touched"))
                run = blind_playtest.cmd_run(
                    argparse.Namespace(
                        setup=str(setup_path),
                        style="achiever",
                        base=base,
                        db=str(db_path),
                        binary=str(self.go_bin),
                        data=str(data_dir),
                        cycles=2,
                        player_connection="mock-main",
                        budget=1.0,
                        timeout=60,
                    ),
                    connect=poison,
                    clock=trial.Clock(lambda _s: time.sleep(0.05), time.time),
                    connection_loader=lambda _cid: {
                        "provider": "Mock",
                        "model": "mock-1",
                        "reasoning_effort": "none",
                    },
                    provider_factory=lambda _s: FixedPlayerProvider(
                        ["look around the courtyard", "speak to alec"]
                    ),
                )
                self.assertEqual(run["cycles_played"], 2)
                self.assertEqual(run["stop"]["reason"], "budget")

                exported = game_export.run_export(
                    self.go_bin, db_path, game="active", data_dir=data_dir
                )
                by_id = {c["id"]: c for c in exported["settings"]["connections"]}
                self.assertEqual(by_id["mock-main"]["max_history_tokens"], 8192)
                self.assertNotIn("api_key", by_id["keyed-conn"])
                edit_html = trial.ProbeClient(base, trial.http_request).send(
                    trial.TrialRequest("GET", "/fragment/connections/keyed-conn/edit", None),
                    quiet=True,
                )
                self.assertEqual(
                    game_export.parse_connection_edit_form(
                        edit_html, fallback_provider="openrouter"
                    )["conn_api_key"],
                    "sk-never-exported",
                )
            finally:
                proc.terminate()
                proc.communicate(timeout=10)

            pack = out_dir / "achiever" / "trial-1"
            export_file = tmp / "saved_export.json"
            export_file.write_text(json.dumps(exported), encoding="utf-8")

            with mock.patch.object(
                sqlite3, "connect", side_effect=AssertionError("sqlite touched")
            ):
                trial.cmd_rebuild(
                    argparse.Namespace(
                        pack=str(pack),
                        db=str(db_path),
                        binary=str(self.go_bin),
                        data=str(data_dir),
                        export=None,
                    )
                )
                pack_md_db = (pack / "pack.md").read_text(encoding="utf-8")
                trial.cmd_rebuild(
                    argparse.Namespace(
                        pack=str(pack),
                        db=None,
                        binary=None,
                        data=None,
                        export=str(export_file),
                    )
                )
                pack_md_file = (pack / "pack.md").read_text(encoding="utf-8")
                self.assertEqual(pack_md_db, pack_md_file)

                from_db = case_builders.build_from_calls(
                    [db_path], binary=self.go_bin, data_dir=data_dir
                )
                from_file = case_builders.build_from_calls([export_file])
                from_pack = case_builders.build_from_pack(pack, kinds=("narration",), points=None)

            self.assertEqual(len(from_db), 4)
            self.assertEqual(len(from_file), 4)
            self.assertEqual(len(from_pack), 2)
            self.assertTrue(
                all(m["role"] in ("system", "user", "assistant") for c in from_db for m in c["messages"])
            )
            compare_file = trial.compare_packs([pack, pack], tmp / "compare.md")
            self.assertTrue(compare_file.is_file())


if __name__ == "__main__":
    unittest.main()
