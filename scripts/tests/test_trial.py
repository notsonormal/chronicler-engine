"""Unit tests for scripts/trial.py: the setup apply, the Cycles count, the poll of a trial,
the restart rule and the reading pack.

The DB is a real in-memory SQLite built from the engine's own base schema,
``src/adapters/driven/storage/utils/schema.sql``, so the script's SQL runs against
the columns the engine makes. Only the HTTP function is a fake.
"""

from __future__ import annotations

import argparse
import contextlib
import io
import json
import re
import sqlite3
import sys
import tempfile
import types
import unittest
from pathlib import Path
from unittest import mock

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))

from engine_support import engine_at, fake_checkout, use_engine  # noqa: E402
import blind_playtest  # noqa: E402
import trial  # noqa: E402


def setUpModule():
    unittest.enterModuleContext(engine_at())


SCHEMA = SCRIPTS.parent / "src/adapters/driven/storage/utils/schema.sql"

EXAMPLE_SETUP = {
    "world": "redmist_estate",
    "persona": "julian",
    "mode": "novel",
    "perspective": "third",
    "tense": "past",
    "presets": {
        "system": "system_default",
        "impersonate": "impersonate_default",
        "quantifier": "quantifier_default",
        "options": "options_default",
    },
    "connections": {"narration": "conn-go", "quantifier": "conn-go"},
    "cycles": 100,
    "token_limit": 6000000,
    "restart_limit": 5,
    "repeats": 1,
    "out": "tmp/pf18/redmist_julian",
}

CONNECTIONS = [
    {
        "id": "conn-go",
        "provider": "OpenCodeGo",
        "model": "deepseek-v4.1-flash",
        "reasoning_effort": "none",
        "max_output_tokens": 4096,
    },
    {"id": "conn-other", "provider": "OpenRouter", "model": "deepseek/deepseek-v4-flash"},
]


OPENING_SCENARIOS = (
    ("bodyguard_intro", "front_gates"),
    ("bodyguard_intro_second", "front_gates"),
)


def make_db(game_column=True):
    conn = sqlite3.connect(":memory:")
    conn.executescript(SCHEMA.read_text(encoding="utf-8"))
    if not game_column:
        conn.executescript(
            """drop index idx_llm_messages_game;
               alter table llm_messages rename to llm_messages_with_game;
               create table llm_messages as
                   select id, agent_name, backend_name, model_name,
                          raw_request_json, raw_response_json,
                          parsed_response, error_message, created_at
                   from llm_messages_with_game;
               drop table llm_messages_with_game;"""
        )
    conn.execute(
        """insert into settings (id, connections, narration_connection_id,
                                 quantifier_connection_id, agents,
                                 created_at, updated_at)
           values (1, ?, 'conn-go', 'conn-go', '[]',
                   '2026-10-31T00:00:00Z', '2026-10-31T00:00:00Z')""",
        (json.dumps(CONNECTIONS),),
    )
    conn.execute(
        """insert into worlds (key, name, created_at, updated_at, options_always_on, scenarios)
           values ('redmist_estate', 'Redmist', '2026-10-31T00:00:00Z',
                   '2026-10-31T00:00:00Z', 1, ?)""",
        (
            json.dumps(
                [
                    {"id": scenario, "starting_room_id": room}
                    for scenario, room in OPENING_SCENARIOS
                ]
            ),
        ),
    )
    conn.execute(
        """insert into games (world_name, world_key, name, created_at, updated_at)
           values ('Redmist', 'redmist_estate', 'Trial 1',
                   '2026-10-31T00:00:00Z', '2026-10-31T00:00:00Z')"""
    )
    for preset_id, preset_type in (
        ("system_default", "system"),
        ("impersonate_default", "impersonate"),
        ("quantifier_default", "quantifier"),
        ("options_default", "options"),
    ):
        conn.execute(
            """insert into prompt_presets (id, name, preset_type, is_default,
                                           created_at, updated_at)
               values (?, 'Default', ?, 1, '2026-10-31T00:00:00Z',
                       '2026-10-31T00:00:00Z')""",
            (preset_id, preset_type),
        )
    return conn


def insert_entry(conn, game_id, message_type, text="text"):
    kind = "ImpersonateInput" if message_type == "Input" else "Narration"
    cursor = conn.execute(
        """insert into messages (game_id, message_type, kind, timestamp,
                                 active_swipe_index)
           values (?, ?, ?, '2026-10-31T00:00:00Z', 0)""",
        (game_id, json.dumps(message_type), json.dumps(kind)),
    )
    conn.execute(
        """insert into message_swipes (message_id, swipe_index, text, state, maker)
           values (?, 0, ?, '{}', '{}')""",
        (cursor.lastrowid, text),
    )


def create_game_2(conn):
    conn.execute(
        """insert into games (world_name, world_key, name, display_name,
                              created_at, updated_at)
           values ('Redmist', 'redmist_estate', 'Trial 2', 'Redmist 2',
                   '2026-10-31T00:00:01Z', '2026-10-31T00:00:01Z')"""
    )
    opening = conn.execute(
        """insert into messages (game_id, message_type, kind, timestamp,
                                 active_swipe_index)
           values (2, '"Narration"', '"Narration"', '2026-10-31T00:00:01Z', 0)"""
    ).lastrowid
    for index, (scenario, _room) in enumerate(OPENING_SCENARIOS):
        conn.execute(
            """insert into message_swipes (message_id, swipe_index, text, state, maker)
               values (?, ?, ?, '{}', '"WorldOpening"')""",
            (opening, index, f"opening of {scenario}"),
        )
    conn.commit()


class RecordingServer:
    def __init__(self, conn, refuse=None):
        self.conn = conn
        self.refuse = refuse or {}
        self.requests = []

    def __call__(self, base, method, path, form=None, headers=None):
        self.requests.append((method, path, form, headers))
        if path in self.refuse:
            return self.refuse[path]
        if path == "/games":
            create_game_2(self.conn)
        return 200, ""


def probe_client(server):
    return trial.ProbeClient("http://probe", server)


def write_setup(directory, data=None, **changes):
    payload = dict(EXAMPLE_SETUP if data is None else data)
    payload.update(changes)
    path = Path(directory) / "setup.json"
    path.write_text(json.dumps(payload), encoding="utf-8")
    return path


def without(*names):
    return {name: value for name, value in EXAMPLE_SETUP.items() if name not in names}


class PostureTests(unittest.TestCase):
    def test_the_posture_of_a_snapshot_reads_back_as_its_perspective_and_tense(self):
        posture = trial.posture_of("second", "present")

        self.assertEqual(posture, "second person, present tense")
        self.assertEqual(trial.person_and_tense_of(posture), ("second", "present"))

    def test_a_posture_of_another_form_is_refused(self):
        with self.assertRaises(trial.TrialError):
            trial.person_and_tense_of("second, present")


class SetupFileTests(unittest.TestCase):
    def test_a_file_of_the_required_fields_takes_the_decided_defaults(self):
        with tempfile.TemporaryDirectory() as directory:
            path = write_setup(
                directory,
                data=without("cycles", "token_limit", "restart_limit", "repeats"),
            )
            setup = trial.load_setup(path)
        self.assertEqual(setup["cycles"], trial.BUDGET_DEFAULT)
        self.assertEqual(setup["token_limit"], 6_000_000)
        self.assertEqual(setup["restart_limit"], 5)
        self.assertEqual(setup["repeats"], 1)

    def test_the_shipped_example_setup_passes_the_load(self):
        try:
            trial.load_setup(SCRIPTS / "trial_setups" / "redmist_julian.json")
        except trial.TrialError as refusal:
            self.fail(f"the shipped setup is refused: {refusal}")

    def test_the_cycles_flag_overrides_the_file(self):
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory), cycles_override=5)
        self.assertEqual(setup["cycles"], 5)

    def test_a_field_the_script_does_not_read_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            path = write_setup(directory, temperature=0.7)
            with self.assertRaisesRegex(trial.TrialError, "temperature"):
                trial.load_setup(path)

    def test_a_budget_the_route_would_refuse_is_refused_here(self):
        for cycles in (0, 101):
            with tempfile.TemporaryDirectory() as directory:
                path = write_setup(directory, cycles=cycles)
                with self.assertRaisesRegex(trial.TrialError, "1 to 100 cycles"):
                    trial.load_setup(path)


class ApplySetupTests(unittest.TestCase):
    def test_the_setup_goes_through_the_routes_in_order_and_binds_the_new_game(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))

            client = trial.apply_setup(probe_client(server), setup, conn)

        self.assertEqual(client.game_id, 2)
        self.assertEqual(
            server.requests,
            [
                ("POST", "/connections/set-narrator", {"connection_id": "conn-go"}, {}),
                ("POST", "/connections/set-quantifier", {"connection_id": "conn-go"}, {}),
                (
                    "POST",
                    "/games",
                    {
                        "world_key": "redmist_estate",
                        "persona_key": "julian",
                        "narrator_mode": "novel",
                        "narrative_perspective": "third",
                        "narrative_tense": "past",
                        "system_preset_id": "system_default",
                        "quantifier_preset_id": "quantifier_default",
                        "impersonate_preset_id": "impersonate_default",
                        "options_preset_id": "options_default",
                        "options_always_on": "true",
                    },
                    {},
                ),
            ],
        )

    def test_a_setup_that_names_an_authors_note_sends_it_with_the_new_game(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, authors_note="Take the story off the estate."))

            trial.apply_setup(probe_client(server), setup, conn)

        create = next(request for request in server.requests if request[1] == "/games")
        self.assertEqual(create[2]["authors_note"], "Take the story off the estate.")

    def test_a_setup_without_an_authors_note_sends_none(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))

            trial.apply_setup(probe_client(server), setup, conn)

        create = next(request for request in server.requests if request[1] == "/games")
        self.assertNotIn("authors_note", create[2])

    def test_a_blank_authors_note_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            with self.assertRaisesRegex(trial.TrialError, "authors_note"):
                trial.load_setup(write_setup(directory, authors_note="  "))

    def test_a_setup_that_names_a_scenario_switches_the_opening_message(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, scenario="bodyguard_intro_second"))

            client = trial.apply_setup(probe_client(server), setup, conn)

        self.assertEqual(client.game_id, 2)
        self.assertEqual(
            server.requests[-1],
            (
                "POST",
                "/message/1/swipe/1",
                {},
                {"X-Chronicler-Game": "2"},
            ),
            "the setup switches the opening Message to the second scenario's Swipe",
        )

    def test_a_scenario_the_world_lacks_is_refused_before_any_request(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, scenario="no_such_scenario"))
            with self.assertRaisesRegex(
                trial.TrialError,
                r"no starting scenario `no_such_scenario`.*bodyguard_intro,.*fresh DB",
            ):
                trial.apply_setup(probe_client(server), setup, conn)
        self.assertEqual(
            server.requests,
            [],
            "an unknown scenario leaves the DB untouched: no Settings, no Game",
        )

    def test_a_setup_that_names_options_always_on_overrides_the_world(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, options_always_on=False))

            trial.apply_setup(probe_client(server), setup, conn)

        create = server.requests[-1]
        self.assertEqual(create[1], "/games")
        self.assertNotIn("options_always_on", create[2])

    def test_options_always_on_that_is_not_true_or_false_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            path = write_setup(directory, options_always_on="yes")
            with self.assertRaisesRegex(trial.TrialError, "options_always_on"):
                trial.load_setup(path)

    def test_a_world_the_db_lacks_stops_the_setup_before_the_create(self):
        conn = make_db()
        server = RecordingServer(conn)
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, world="no_such_world"))
            with self.assertRaisesRegex(trial.TrialError, "no World `no_such_world`"):
                trial.apply_setup(probe_client(server), setup, conn)
        self.assertNotIn("/games", [request[1] for request in server.requests])

    def test_a_refused_route_stops_the_setup_and_names_the_answer(self):
        conn = make_db()
        server = RecordingServer(
            conn, refuse={"/games": (400, "<p>the mode forbids it</p>")}
        )
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))
            with self.assertRaisesRegex(
                trial.TrialError, r"POST /games answered 400: <p>the mode"
            ):
                trial.apply_setup(probe_client(server), setup, conn)

    def test_a_game_that_does_not_rise_stops_the_setup(self):
        conn = make_db()
        server = RecordingServer(conn, refuse={"/games": (200, "")})
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))
            with self.assertRaisesRegex(trial.TrialError, "did not rise"):
                trial.apply_setup(probe_client(server), setup, conn)


class ConnectionCheckTests(unittest.TestCase):
    def test_a_connection_the_db_holds_is_accepted(self):
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))
        known = trial.check_connections(make_db(), setup)
        self.assertEqual(sorted(known), ["conn-go", "conn-other"])

    def test_a_connection_the_db_lacks_is_refused_by_its_name(self):
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(
                write_setup(
                    directory,
                    connections={"narration": "conn-missing", "quantifier": "conn-go"},
                )
            )
            with self.assertRaisesRegex(trial.TrialError, "conn-missing"):
                trial.check_connections(make_db(), setup)


    def test_a_slot_the_setup_names_must_match_the_slot_the_db_holds(self):
        conn = make_db()
        conn.execute(
            "update settings set impersonate_connection_id = 'conn-other'"
        )
        with tempfile.TemporaryDirectory() as directory:
            matching = trial.load_setup(
                write_setup(
                    directory,
                    connections={
                        "narration": "conn-go",
                        "quantifier": "conn-go",
                        "impersonate": "conn-other",
                    },
                )
            )
            trial.check_connections(conn, matching)
            for slot, wanted, stored in (
                ("impersonate", "conn-go", "conn-other"),
                ("options", "conn-other", "empty"),
            ):
                setup = trial.load_setup(
                    write_setup(
                        directory,
                        connections={
                            "narration": "conn-go",
                            "quantifier": "conn-go",
                            slot: wanted,
                        },
                    )
                )
                with self.assertRaisesRegex(
                    trial.TrialError,
                    rf"{slot} slot `{stored}`.*asks for `{wanted}`.*no route sets it",
                ):
                    trial.check_connections(conn, setup)

    def test_a_setup_that_names_no_slot_accepts_the_stored_one(self):
        conn = make_db()
        conn.execute("update settings set options_connection_id = 'conn-other'")
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory))
        trial.check_connections(conn, setup)
        snapshot = trial.setup_snapshot(conn, setup, 1)
        self.assertEqual(snapshot["options_connection"]["id"], "conn-other")
        self.assertEqual(snapshot["impersonate_connection"]["id"], "conn-go")
        self.assertIsNone(snapshot["impersonate_slot"])
        self.assertNotIn("response_length", snapshot)

    def test_the_snapshot_records_the_authors_note_the_stored_game_holds(self):
        conn = make_db()
        with tempfile.TemporaryDirectory() as directory:
            setup = trial.load_setup(write_setup(directory, authors_note="Take the story off the estate."))
        self.assertEqual(trial.setup_snapshot(conn, setup, 1)["authors_note"], "")
        conn.execute("update games set authors_note = 'What the engine stored' where id = 1")

        self.assertEqual(trial.setup_snapshot(conn, setup, 1)["authors_note"], "What the engine stored")


class RunRefusalTests(unittest.TestCase):
    def run_arguments(self, directory, db_path):
        return argparse.Namespace(
            setup=str(write_setup(directory, out=str(Path(directory) / "pack"))),
            db=str(db_path),
            cycles=None,
            base="http://probe",
            timeout=60,
        )

    def test_a_missing_db_path_is_refused(self):
        with tempfile.TemporaryDirectory() as directory:
            arguments = self.run_arguments(directory, Path(directory) / "missing.db")
            server = RecordingServer(make_db())
            with self.assertRaisesRegex(trial.TrialError, "does not exist"):
                trial.cmd_run(arguments, transport=server, connect=lambda path: make_db())
            self.assertEqual(server.requests, [])

    def test_a_missing_connection_is_refused_before_any_request(self):
        with tempfile.TemporaryDirectory() as directory:
            db_path = Path(directory) / "probe.db"
            db_path.write_bytes(b"")
            conn = make_db()
            arguments = self.run_arguments(directory, db_path)
            arguments.setup = str(
                write_setup(
                    directory,
                    connections={
                        "narration": "conn-missing",
                        "quantifier": "conn-go",
                    },
                    out=str(Path(directory) / "pack"),
                )
            )
            server = RecordingServer(conn)
            with self.assertRaisesRegex(trial.TrialError, "conn-missing"):
                trial.cmd_run(arguments, transport=server, connect=lambda path: conn)
            self.assertEqual(server.requests, [])
            self.assertFalse((Path(directory) / "pack").exists())

    def test_a_db_without_the_game_column_is_refused_before_any_request(self):
        with tempfile.TemporaryDirectory() as directory:
            db_path = Path(directory) / "probe.db"
            db_path.write_bytes(b"")
            conn = make_db(game_column=False)
            arguments = self.run_arguments(directory, db_path)
            server = RecordingServer(conn)
            with self.assertRaisesRegex(trial.TrialError, "no Game column"):
                trial.cmd_run(arguments, transport=server, connect=lambda path: conn)
            self.assertEqual(server.requests, [])

    def test_an_existing_trial_folder_is_refused_and_points_at_resume(self):
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory) / "pack"
            existing = out / "trial-1"
            existing.mkdir(parents=True)
            marker = existing / "keep.txt"
            marker.write_text("keep", encoding="utf-8")
            db_path = Path(directory) / "probe.db"
            db_path.write_bytes(b"")
            arguments = self.run_arguments(directory, db_path)
            arguments.setup = str(write_setup(directory, out=str(out)))
            server = RecordingServer(make_db())

            with self.assertRaises(trial.TrialError) as refused:
                trial.cmd_run(arguments, transport=server, connect=lambda path: make_db())

            message = str(refused.exception)
            self.assertIn(str(existing), message)
            self.assertIn("resume", message)
            self.assertEqual(server.requests, [])
            self.assertEqual(marker.read_text(encoding="utf-8"), "keep")

    def test_an_existing_later_repeat_folder_is_refused_before_a_new_one_is_written(self):
        with tempfile.TemporaryDirectory() as directory:
            out = Path(directory) / "pack"
            existing = out / "trial-2"
            existing.mkdir(parents=True)
            db_path = Path(directory) / "probe.db"
            db_path.write_bytes(b"")
            arguments = self.run_arguments(directory, db_path)
            arguments.setup = str(write_setup(directory, out=str(out), repeats=2))
            server = RecordingServer(make_db())

            with self.assertRaisesRegex(trial.TrialError, "already exists"):
                trial.cmd_run(arguments, transport=server, connect=lambda path: make_db())

            self.assertEqual(server.requests, [])
            self.assertFalse((out / "trial-1").exists())
            self.assertEqual(sorted(p.name for p in existing.iterdir()), [])


class CyclesPlayedTests(unittest.TestCase):
    def cycles_for(self, message_types):
        conn = make_db()
        for message_type in message_types:
            insert_entry(conn, 1, message_type)
        return trial.cycles_played(trial.story_rows(conn, 1))

    def test_an_answered_input_counts_one_cycle(self):
        self.assertEqual(self.cycles_for(["Input", "Narration"]), 1)

    def test_each_answered_input_counts_its_own_cycle(self):
        self.assertEqual(
            self.cycles_for(["Input", "Narration", "Input", "Narration"]), 2
        )

    def test_an_input_the_story_ends_on_does_not_count(self):
        self.assertEqual(
            self.cycles_for(["Input", "Narration", "Input", "Narration", "Input"]), 2
        )

    def test_a_story_of_narrations_alone_has_no_cycle(self):
        self.assertEqual(self.cycles_for(["Narration"]), 0)


class StopDecisionTests(unittest.TestCase):
    def decide(self, **changes):
        facts = {
            "budget": 100,
            "cycles": 10,
            "tokens": 1_000,
            "token_limit": 6_000_000,
            "restarts": 0,
            "restart_limit": 5,
            "finish_reason": "content_filter",
        }
        facts.update(changes)
        return trial.stop_decision(**facts)

    def test_a_filtered_answer_restarts_while_a_restart_remains(self):
        self.assertEqual(self.decide(), trial.StopDecision(True, trial.Stop.FILTERED))

    def test_a_filtered_answer_at_the_restart_limit_stops(self):
        self.assertEqual(
            self.decide(restarts=5), trial.StopDecision(False, trial.Stop.RESTART_LIMIT)
        )

    def test_a_spent_token_limit_stops_even_a_filtered_answer(self):
        self.assertEqual(
            self.decide(tokens=6_000_001), trial.StopDecision(False, trial.Stop.TOKEN_LIMIT)
        )

    def test_another_reason_stops_the_trial(self):
        self.assertEqual(
            self.decide(finish_reason="stop"), trial.StopDecision(False, trial.Stop.FAILED)
        )
        self.assertEqual(
            self.decide(finish_reason=None), trial.StopDecision(False, trial.Stop.FAILED)
        )

    def test_a_played_budget_stops_the_trial(self):
        self.assertEqual(
            self.decide(cycles=100), trial.StopDecision(False, trial.Stop.BUDGET)
        )


class PackTests(unittest.TestCase):
    def test_usage_reads_the_tokens_and_the_finish_reason_of_a_canned_answer(self):
        call = {
            "raw_response_json": json.dumps(
                {
                    "provider": "OpenCodeGo",
                    "usage": {
                        "prompt_tokens": 1200,
                        "completion_tokens": 0,
                        "prompt_tokens_details": {"cached_tokens": 300},
                        "completion_tokens_details": {"reasoning_tokens": 12},
                        "opencode": {"allowance": 42},
                    },
                    "choices": [{"finish_reason": "content_filter"}],
                }
            )
        }
        self.assertEqual(
            trial.usage_of(call),
            {
                "prompt": 1200,
                "completion": 0,
                "cached": 300,
                "reasoning": 12,
                "cost": 0,
                "allowance": 42,
                "host": "OpenCodeGo",
                "finish": "content_filter",
            },
        )

    def test_usage_reads_the_list_cost_of_an_opencode_go_answer_when_no_cost_is_recorded(self):
        call = {
            "raw_response_json": json.dumps(
                {
                    "provider": "OpenCodeGo",
                    "usage": {"prompt_tokens": 10, "completion_tokens": 20, "opencode": {"list_cost": 0.0042}},
                    "choices": [{"finish_reason": "stop"}],
                }
            )
        }
        recorded = {
            "raw_response_json": json.dumps(
                {"usage": {"cost": 0.31, "opencode": {"list_cost": 0.0042}}, "choices": [{"finish_reason": "stop"}]}
            )
        }

        self.assertEqual(trial.usage_of(call)["cost"], 0.0042)
        self.assertEqual(trial.usage_of(recorded)["cost"], 0.31)

    def test_the_pack_line_of_a_failed_call_names_its_finish_reason(self):
        call = {
            "kind": "impersonate",
            "id": 507,
            "file": "calls/00507-impersonate.md",
            "error_message": "LLM returned an empty response",
            "usage": {"finish": "content_filter"},
        }
        self.assertEqual(
            trial.failed_call_line(call),
            "[impersonate 507](calls/00507-impersonate.md): **FAILED** LLM returned an "
            "empty response (finish_reason `content_filter`)",
        )


    def test_a_memory_call_is_its_own_kind_and_no_story_call(self):
        call = {"agent_name": "memory", "parsed_response": "Mara waits at the gate."}
        self.assertEqual(trial.call_kind(call, []), "memory")
        self.assertFalse(trial.is_story_call(call))

    def test_the_kind_table_counts_the_memory_calls(self):
        calls = [
            {"kind": "memory", "error_message": None, "usage": {"prompt": 900, "completion": 80}},
            {"kind": "memory", "error_message": "timed out", "usage": {}},
        ]
        self.assertEqual(
            trial.kind_totals(calls)["memory"],
            {"n": 2, "failed": 1, "in": 900, "out": 80, "cached": 0},
        )


def memory_entry(first, last, place="The gate", what_happened="Mara waited."):
    return {
        "from": first,
        "to": last,
        "time": "Evening",
        "place": place,
        "took_part": ["Mara"],
        "others": [],
        "what_happened": what_happened,
    }


def entry_with_memory_entries(entry_id, memory_entries):
    entry = story_entry(entry_id, f"Entry {entry_id}.", "Narration")
    entry["event_header"] = None
    entry["state"] = json.dumps({"movement": {"current_room_id": "hall"}})
    if memory_entries is not None:
        entry["memory_entries"] = memory_entries
    return entry


class StoryMemoryLineTests(unittest.TestCase):
    def story_text(self, story):
        pack = types.SimpleNamespace(run={}, story=story, by_entry={}, trailing=[])
        return "\n".join(trial.story_lines(pack))

    def test_an_entry_with_no_memory_entries_has_no_memory(self):
        self.assertEqual(trial.story_memory_of(entry_with_memory_entries(1, None)), [])
        self.assertEqual(trial.story_memory_of(entry_with_memory_entries(1, [])), [])

    def test_an_entry_shows_the_memory_entries_written_with_it_and_the_size_of_the_list(self):
        first = [memory_entry(1, 4, what_happened="Mara waits at the gate.")]
        second = [
            memory_entry(5, 6, "The hall", "The caravan left at noon."),
            memory_entry(7, 9, "The cellar", "The porter lied."),
        ]

        text = self.story_text(
            [
                entry_with_memory_entries(1, None),
                entry_with_memory_entries(5, first),
                entry_with_memory_entries(6, None),
                entry_with_memory_entries(10, second),
            ]
        )

        self.assertIn(
            "> Memory entries written here: 1 (list after this cut: 1 entry, ~",
            text,
        )
        self.assertIn(
            "> [#1-#4] Evening. The gate. Took part: Mara.\n> Mara waits at the gate.",
            text,
        )
        self.assertIn("> Memory entries written here: 2 (list after this cut: 3 entries, ~", text)
        self.assertIn("> [#7-#9] Evening. The cellar. Took part: Mara.\n> The porter lied.", text)
        self.assertEqual(
            text.count("Memory entries written here"), 2, "an entry with none shows nothing"
        )
        self.assertNotIn("Memory entries", text.split("### #1")[1].split("### #5")[0])

    def test_the_size_of_the_list_counts_four_characters_to_a_token(self):
        entries = [memory_entry(1, 2, what_happened="x" * 400)]

        lines = trial.memory_lines(entries, entries)

        size = trial.estimate_tokens(trial.render_memory_entry(entries[0]))
        self.assertGreaterEqual(size, 100)
        self.assertIn(f"~{size} tokens", lines[0])


class MemoryEntryReadTests(unittest.TestCase):
    def insert_swipe_with_entries(self, conn, message, swipe_index, entries):
        cursor = conn.execute(
            """insert into message_swipes (message_id, swipe_index, text, state, maker)
               values (?, ?, 'text', '{}', '{}')""",
            (message, swipe_index),
        )
        for position, entry in enumerate(entries):
            conn.execute(
                """insert into memory_entries
                   (swipe_id, position, from_message, to_message, story_time, place,
                    took_part, others, what_happened)
                   values (?, ?, ?, ?, ?, ?, ?, ?, ?)""",
                (
                    cursor.lastrowid,
                    position,
                    entry["from"],
                    entry["to"],
                    entry["time"],
                    entry["place"],
                    json.dumps(entry["took_part"]),
                    json.dumps(entry["others"]),
                    entry["what_happened"],
                ),
            )

    def test_only_the_memory_entries_of_the_active_swipes_reach_the_story(self):
        conn = make_db()
        insert_entry(conn, 1, "Narration")
        insert_entry(conn, 1, "Input")
        self.insert_swipe_with_entries(conn, 1, 1, [memory_entry(1, 2, "Retried")])
        self.insert_swipe_with_entries(
            conn, 2, 1, [memory_entry(3, 4, "The hall"), memory_entry(5, 6, "The cellar")]
        )
        conn.execute("update messages set active_swipe_index = 1 where id = 2")

        story = trial.with_memory_entries(conn, 1, trial.story_rows(conn, 1))

        self.assertEqual([entry["id"] for entry in story], [1, 2])
        self.assertEqual(story[0]["memory_entries"], [], "its Swipe 0 is the active one")
        self.assertEqual(
            [found["place"] for found in story[1]["memory_entries"]],
            ["The hall", "The cellar"],
            "the entries come back in the order they were written, as read lists",
        )
        self.assertEqual(story[1]["memory_entries"][0]["took_part"], ["Mara"])
        self.assertEqual(story[1]["memory_entries"][0]["from"], 3)


CONTENT_FILTER_TEXT = "LLM returned an empty response (finish_reason: content_filter)"
GAME_HEADER = {"X-Chronicler-Game": "2"}


class FakeClock:
    def __init__(self):
        self.time = 1000.0

    def now(self):
        return self.time

    def sleep(self, seconds):
        self.time += seconds

    def clock(self):
        return trial.Clock(self.sleep, self.now)


def add_call(
    conn, agent_name, finish="stop", error=None, prompt=100, completion=50, game_id=2
):
    raw = json.dumps(
        {
            "provider": "OpenCodeGo",
            "usage": {"prompt_tokens": prompt, "completion_tokens": completion},
            "choices": [{"finish_reason": finish}],
        }
    )
    conn.execute(
        """insert into llm_messages (agent_name, backend_name, model_name,
                                     raw_request_json, raw_response_json,
                                     parsed_response, error_message,
                                     created_at, game_id)
           values (?, 'OpenCodeGo', 'model', '{}', ?, '', ?,
                   '2026-10-31T00:00:00Z', ?)""",
        (agent_name, raw, error, game_id),
    )


def add_filtered_story_call(conn):
    add_call(conn, "narrator", "content_filter", CONTENT_FILTER_TEXT, completion=0)


def add_filtered_quantifier_call(conn):
    add_call(conn, "quantifier", "content_filter", CONTENT_FILTER_TEXT, completion=0)


def play_cycles(conn, count, game_id=2):
    for _ in range(count):
        insert_entry(conn, game_id, "Input")
        insert_entry(conn, game_id, "Narration")
        add_call(conn, "narrator")
        add_call(conn, "quantifier")


def set_failure(conn, text):
    conn.execute("update games set failure = ? where id = 2", (text,))


class ProbeServer(RecordingServer):
    def __init__(self, conn, runs, busy_polls=1, busy_answer=None):
        super().__init__(conn)
        self.runs = list(runs)
        self.busy_polls = busy_polls
        self.busy_left = 0
        self.busy_answer = busy_answer

    def __call__(self, base, method, path, form=None, headers=None):
        if path == "/autoplay":
            self.requests.append((method, path, form, headers))
            self.runs.pop(0)(self.conn)
            self.busy_left = self.busy_polls
            return 200, ""
        if path == "/debug/is_busy":
            self.requests.append((method, path, form, headers))
            if self.busy_answer:
                return self.busy_answer
            busy = self.busy_left > 0
            self.busy_left -= 1
            return 200, "true" if busy else "false"
        if path == "/status/reset-busy":
            self.requests.append((method, path, form, headers))
            self.busy_left = 0
            set_failure(self.conn, None)
            return 200, "reset"
        return super().__call__(base, method, path, form, headers)

    def autoplay_cycles(self):
        return [form["cycles"] for _, path, form, _ in self.requests if path == "/autoplay"]

    def paths(self):
        return [path for _, path, _, _ in self.requests]


class PlayTrialTests(unittest.TestCase):
    def play(self, runs, timeout=3600, busy_polls=1, busy_answer=None, **changes):
        conn = make_db()
        self.addCleanup(conn.close)
        server = ProbeServer(conn, runs, busy_polls, busy_answer)
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        setup = trial.load_setup(write_setup(directory.name, cycles=5, **changes))
        pack = Path(directory.name) / "pack"
        with contextlib.redirect_stdout(io.StringIO()):
            run = trial.play_trial(
                probe_client(server), conn, setup, pack, timeout, FakeClock().clock()
            )
        return server, run, pack

    def test_a_story_call_filtered_at_the_end_of_a_run_restarts_with_the_cycles_that_remain(
        self,
    ):
        def filtered_after_two_cycles(conn):
            play_cycles(conn, 2)
            add_filtered_story_call(conn)

        server, run, _ = self.play([filtered_after_two_cycles, lambda c: play_cycles(c, 3)])

        self.assertEqual(server.autoplay_cycles(), ["5", "3"])
        self.assertEqual(
            run["restarts"], [{"cycle": 2, "finish_reason": "content_filter"}]
        )
        self.assertEqual(run["stop"]["reason"], "budget")

    def test_a_filtered_quantifier_call_at_the_end_of_a_run_does_not_restart(self):
        def quantifier_filtered_last(conn):
            play_cycles(conn, 2)
            add_filtered_quantifier_call(conn)

        server, run, _ = self.play([quantifier_filtered_last])

        self.assertEqual(server.autoplay_cycles(), ["5"])
        self.assertEqual(run["restarts"], [])
        self.assertEqual(run["stop"]["reason"], "failed")

    def test_a_failed_memory_call_at_the_end_of_a_run_does_not_restart(self):
        def memory_failed_last(conn):
            play_cycles(conn, 2)
            add_call(conn, "memory", "content_filter", CONTENT_FILTER_TEXT, completion=0)

        server, run, _ = self.play([memory_failed_last])

        self.assertEqual(server.autoplay_cycles(), ["5"])
        self.assertEqual(run["restarts"], [])

    def test_a_filtered_quantifier_call_before_a_good_call_does_not_restart(self):
        def quantifier_filtered_earlier(conn):
            play_cycles(conn, 2)
            add_filtered_quantifier_call(conn)
            add_call(conn, "narrator")

        server, run, _ = self.play([quantifier_filtered_earlier])

        self.assertEqual(server.autoplay_cycles(), ["5"])
        self.assertEqual(run["stop"]["reason"], "failed")

    def test_a_story_call_filtered_at_the_restart_limit_stops_the_trial(self):
        def filtered_after_two_cycles(conn):
            play_cycles(conn, 2)
            add_filtered_story_call(conn)

        server, run, _ = self.play(
            [filtered_after_two_cycles, add_filtered_story_call], restart_limit=1
        )

        self.assertEqual(server.autoplay_cycles(), ["5", "3"])
        self.assertEqual(run["stop"]["reason"], "restart_limit")

    def test_every_busy_read_carries_the_game_header(self):
        server, _, _ = self.play([lambda c: play_cycles(c, 5)])

        reads = [headers for _, path, _, headers in server.requests if path == "/debug/is_busy"]
        self.assertTrue(reads)
        self.assertEqual(reads, [GAME_HEADER] * len(reads))

    def test_a_busy_read_that_names_a_changed_game_stops_the_trial_and_writes_the_pack(self):
        server, run, pack = self.play(
            [lambda c: play_cycles(c, 1)],
            busy_answer=(409, "<p>The active Game changed</p>"),
        )

        self.assertEqual(run["stop"]["reason"], "game_changed")
        self.assertNotIn("/status/reset-busy", server.paths())
        self.assertIn(
            "the active Game changed",
            (pack / "pack.md").read_text(encoding="utf-8"),
        )

    def test_a_busy_read_that_another_status_refuses_stops_the_trial_and_writes_the_pack(self):
        _, run, pack = self.play(
            [lambda c: play_cycles(c, 1)], busy_answer=(500, "<p>engine fault</p>")
        )

        self.assertEqual(run["stop"]["reason"], "probe_refused")
        self.assertIn("answered 500", run["stop"]["detail"])
        self.assertTrue((pack / "pack.md").is_file())

    def spend_the_token_limit(self):
        def two_cycles_that_spend_the_limit(conn):
            play_cycles(conn, 2)
            set_failure(conn, "the model failed")

        return self.play(
            [two_cycles_that_spend_the_limit], busy_polls=float("inf"), token_limit=100
        )

    def test_the_token_limit_stops_the_run_after_the_failure_line_is_read(self):
        server, run, _ = self.spend_the_token_limit()

        self.assertEqual(run["stop"]["reason"], "token_limit")
        self.assertEqual(server.paths().count("/status/reset-busy"), 1)
        self.assertEqual(run["stop"]["game_failure"], "the model failed")

    def test_the_token_limit_marks_the_last_cycle_as_cut(self):
        _, run, pack = self.spend_the_token_limit()

        self.assertEqual(
            run["cut_entries"],
            [4, 5],
            "the opening Message takes id 1, so the last Cycle holds Messages 4 and 5",
        )
        text = (pack / "pack.md").read_text(encoding="utf-8")
        marked = re.findall(r"^### #(\d+) .*cut by the token limit", text, re.M)
        self.assertEqual(marked, ["4", "5"])
        self.assertIn("The token limit cut the last Cycle", text)

    def test_a_trial_that_stays_under_the_token_limit_marks_no_cycle(self):
        _, run, pack = self.play([lambda c: play_cycles(c, 5)])

        self.assertEqual(run["cut_entries"], [])
        self.assertNotIn("cut by the token limit", (pack / "pack.md").read_text("utf-8"))

    def test_the_pack_shows_the_scenario_the_opening_switched_to(self):
        _, _, pack = self.play(
            [lambda c: play_cycles(c, 5)], scenario="bodyguard_intro_second"
        )

        text = (pack / "pack.md").read_text(encoding="utf-8")
        self.assertIn("| Scenario | `bodyguard_intro_second` |", text)

    def test_the_pack_says_when_the_opening_kept_the_world_default_scenario(self):
        _, _, pack = self.play([lambda c: play_cycles(c, 5)])

        text = (pack / "pack.md").read_text(encoding="utf-8")
        self.assertIn("| Scenario | World default |", text)

    def stop_by_timeout(self):
        def run_that_never_ends(conn):
            play_cycles(conn, 1)
            set_failure(conn, "the model failed")

        return self.play([run_that_never_ends], timeout=10, busy_polls=float("inf"))

    def test_the_timeout_stops_the_run_with_reset_busy_after_the_failure_line_is_read(self):
        server, run, _ = self.stop_by_timeout()

        self.assertEqual(run["stop"]["reason"], "timeout")
        self.assertEqual(server.paths().count("/status/reset-busy"), 1)
        self.assertEqual(run["stop"]["game_failure"], "the model failed")

    def test_the_pack_says_that_the_timeout_stopped_the_run_with_reset_busy(self):
        _, _, pack = self.stop_by_timeout()

        stop_line = next(
            line
            for line in (pack / "pack.md").read_text(encoding="utf-8").splitlines()
            if line.startswith("- Stop:")
        )
        self.assertIn("`--timeout`", stop_line)
        self.assertIn("`reset-busy`", stop_line)

    def test_the_pack_and_the_summary_count_the_same_cycles_when_an_input_is_unanswered(self):
        def two_cycles_and_an_unanswered_input(conn):
            play_cycles(conn, 2)
            insert_entry(conn, 2, "Input")

        _, _, pack = self.play([two_cycles_and_an_unanswered_input])

        self.assertIn(
            "Cycles played: 2 of 5", (pack / "pack.md").read_text(encoding="utf-8")
        )
        self.assertEqual(
            json.loads((pack / "summary.json").read_text(encoding="utf-8"))["cycles"], 2
        )
        compare = pack.parent / "compare.md"
        trial.cmd_compare(argparse.Namespace(packs=[str(pack)], out=str(compare)))
        self.assertIn("| Cycles played | 2 |", compare.read_text(encoding="utf-8"))

    def test_the_trial_copies_only_the_calls_of_its_own_game(self):
        def cycles_beside_another_game(conn):
            play_cycles(conn, 5)
            add_call(conn, "narrator", prompt=7_000, game_id=1)

        _, run, pack = self.play([cycles_beside_another_game])

        calls = [
            json.loads(line)
            for line in (pack / "calls.jsonl").read_text(encoding="utf-8").splitlines()
        ]
        self.assertEqual({call["game_id"] for call in calls}, {2})
        self.assertEqual(len(calls), 10)
        self.assertEqual(run["tokens_total"], 10 * 150)
        self.assertIn(
            "The count covers the calls of the trial's Game only.",
            (pack / "pack.md").read_text(encoding="utf-8"),
        )

    def test_a_pack_without_the_calls_of_game_field_still_loads_and_exports(self):
        _, _, pack = self.play([lambda c: play_cycles(c, 5)])

        built = trial.export_pack(pack)

        self.assertNotIn(
            "calls_of_game", built.run, "no pack writes the field any more"
        )
        self.assertEqual(built.run["cycles_played"], 5)


class OpenConnection:
    """One in-memory DB that several `cmd_resume` calls each close."""

    def __init__(self, conn):
        self.conn = conn

    def close(self):
        pass

    def __getattr__(self, name):
        return getattr(self.conn, name)


class ResumeTests(unittest.TestCase):
    def stopped_pack(self):
        conn = make_db()
        self.addCleanup(conn.close)
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)

        def stop_after_two_cycles(conn):
            play_cycles(conn, 2)
            add_call(
                conn, "narrator", "stop", "OpenCode Go HTTP 503", completion=0
            )

        server = ProbeServer(conn, [stop_after_two_cycles])
        setup = trial.load_setup(write_setup(directory.name, cycles=5))
        pack = Path(directory.name) / "trial-1"
        with contextlib.redirect_stdout(io.StringIO()):
            first = trial.play_trial(
                probe_client(server), conn, setup, pack, 3600, FakeClock().clock()
            )
        db_path = Path(directory.name) / "probe.db"
        db_path.write_bytes(b"")
        return conn, pack, first, db_path

    def test_resume_switches_to_the_pack_game_and_plays_the_remaining_cycles(self):
        conn, pack, first, db_path = self.stopped_pack()
        previous_calls = trial.read_calls(pack)
        server = ProbeServer(conn, [lambda c: play_cycles(c, 3)])
        arguments = argparse.Namespace(
            pack=str(pack), base="http://probe", db=str(db_path), timeout=3600
        )

        with contextlib.redirect_stdout(io.StringIO()):
            run = trial.cmd_resume(
                arguments,
                transport=server,
                connect=lambda path: conn,
                clock=FakeClock().clock(),
            )

        self.assertEqual(first["cycles_played"], 2)
        self.assertEqual(server.requests[0][:3], ("POST", "/games/2/switch", {}))
        self.assertNotIn("/games", server.paths(), "resume skips the setup")
        self.assertNotIn("/connections/set-narration", server.paths())
        self.assertEqual(server.autoplay_cycles(), ["3"])
        self.assertEqual(run["cycles_played"], 5)
        self.assertEqual(run["stop"]["reason"], "budget")
        resumed = json.loads((pack / "run.json").read_text(encoding="utf-8"))
        self.assertEqual(
            resumed["resumed_after"],
            [
                {
                    "cycles_played": first["cycles_played"],
                    "tokens_total": first["tokens_total"],
                    "seconds": first["seconds"],
                    "restarts": first["restarts"],
                    **first["stop"],
                }
            ],
        )
        calls = trial.read_calls(pack)
        self.assertEqual(len(calls), len(previous_calls) + 6)
        self.assertEqual([call["id"] for call in calls], list(range(1, len(calls) + 1)))

    def resume_arguments(self, pack, db_path):
        return argparse.Namespace(
            pack=str(pack), base="http://probe", db=str(db_path), timeout=3600
        )

    def resume(self, conn, pack, db_path, runs):
        server = ProbeServer(conn, runs)
        with contextlib.redirect_stdout(io.StringIO()):
            return trial.cmd_resume(
                self.resume_arguments(pack, db_path),
                transport=server,
                connect=lambda path: OpenConnection(conn),
                clock=FakeClock().clock(),
            )

    def test_a_second_resume_keeps_the_stop_of_every_earlier_pass(self):
        conn, pack, first, db_path = self.stopped_pack()

        def stop_again(conn):
            play_cycles(conn, 1)
            add_call(conn, "narrator", "stop", "OpenCode Go HTTP 500", completion=0)

        second = self.resume(conn, pack, db_path, [stop_again])
        third = self.resume(conn, pack, db_path, [lambda c: play_cycles(c, 2)])

        history = third["resumed_after"]
        self.assertEqual([entry["cycles_played"] for entry in history], [2, 3])
        self.assertEqual(history[0]["reason"], first["stop"]["reason"])
        self.assertEqual(history[1]["reason"], second["stop"]["reason"])
        self.assertEqual(third["cycles_played"], 5)

    def test_a_pack_that_played_its_budget_is_refused_before_the_server_is_asked(self):
        conn, pack, _, db_path = self.stopped_pack()
        run_path = pack / "run.json"
        run = json.loads(run_path.read_text(encoding="utf-8"))
        run["cycles_played"] = 5
        run_path.write_text(json.dumps(run), encoding="utf-8")
        server = ProbeServer(conn, [])

        with self.assertRaisesRegex(trial.TrialError, "already played its Budget"):
            trial.cmd_resume(
                self.resume_arguments(pack, db_path),
                transport=server,
                connect=lambda path: conn,
                clock=FakeClock().clock(),
            )

        self.assertEqual(server.requests, [])
        self.assertEqual(json.loads(run_path.read_text(encoding="utf-8")), run)

    def test_a_pack_without_run_json_is_refused_and_points_at_rebuild(self):
        conn, pack, _, db_path = self.stopped_pack()
        (pack / "run.json").unlink()

        with self.assertRaisesRegex(trial.TrialError, "trial.py rebuild"):
            self.resume(conn, pack, db_path, [])

    def test_a_pack_without_setup_json_is_refused(self):
        conn, pack, _, db_path = self.stopped_pack()
        (pack / "setup.json").unlink()

        with self.assertRaisesRegex(trial.TrialError, "names no Game"):
            self.resume(conn, pack, db_path, [])


class RebuildTests(unittest.TestCase):
    def db(self):
        conn = make_db()
        self.addCleanup(conn.close)
        create_game_2(conn)
        play_cycles(conn, 2)
        return conn

    def pack(self, conn, live_calls):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        setup = trial.load_setup(write_setup(directory.name, cycles=5))
        pack = Path(directory.name) / "trial-1"
        pack.mkdir()
        (pack / "setup.json").write_text(
            json.dumps(trial.setup_snapshot(conn, setup, 2)), encoding="utf-8"
        )
        (pack / "calls.jsonl").write_text(
            "".join(json.dumps(call) + "\n" for call in live_calls),
            encoding="utf-8",
        )
        return pack

    def stored_calls(self, conn):
        return trial.rows(
            conn, "select * from llm_messages where game_id = 2 order by id"
        )

    def call_ids(self, pack):
        return [
            json.loads(line)["id"]
            for line in (pack / "calls.jsonl").read_text(encoding="utf-8").splitlines()
        ]

    def test_a_pack_whose_client_died_rebuilds_from_the_database_and_exports(self):
        conn = self.db()
        stored = self.stored_calls(conn)
        conn.execute("delete from llm_messages where id = ?", (stored[0]["id"],))
        pack = self.pack(conn, stored[:1])

        built = trial.rebuild(conn, pack)

        self.assertEqual(
            [call["id"] for call in built.calls],
            [1, 2, 3, 4],
            "the stored rows and the live copy of calls.jsonl, merged by id",
        )
        self.assertEqual(built.run["cycles_played"], 2)
        self.assertEqual(
            len(built.story), 5, "the story comes from the database"
        )
        self.assertEqual(built.run["tokens_total"], 4 * 150)
        self.assertEqual(built.run["budget"], 5)
        self.assertEqual(built.run["token_limit"], 6_000_000)
        self.assertEqual(built.run["restart_limit"], 5)
        self.assertEqual(built.run["stop"]["reason"], "client_died")
        self.assertIsNone(built.run["restarts"])
        self.assertIsNone(built.run["seconds"])
        for name in ("story.json", "run.json", "pack.md", "summary.json"):
            self.assertTrue((pack / name).is_file(), name)
        compare = pack.parent / "compare.md"
        trial.cmd_compare(argparse.Namespace(packs=[str(pack)], out=str(compare)))
        self.assertIn(
            "| Wall time (s) | unknown |", compare.read_text(encoding="utf-8")
        )

    def test_the_rebuilt_pack_says_which_fields_it_could_not_know(self):
        conn = self.db()
        pack = self.pack(conn, [])

        trial.rebuild(conn, pack)

        report = (pack / "pack.md").read_text(encoding="utf-8")
        self.assertIn("the client of the trial died", report)
        self.assertIn("cannot know these fields, so they are null", report)
        self.assertIn("the start time", report)
        self.assertIn("Restarts: unknown.", report)
        self.assertIn("Wall time: unknown.", report)

    def test_rebuild_twice_writes_the_same_files(self):
        conn = self.db()
        pack = self.pack(conn, self.stored_calls(conn)[:1])
        written = ("calls.jsonl", "story.json", "run.json", "pack.md", "summary.json")

        def files():
            return {name: (pack / name).read_text(encoding="utf-8") for name in written}

        trial.rebuild(conn, pack)
        first = files()

        trial.rebuild(conn, pack)

        self.assertEqual(files(), first)

    def test_rebuild_refuses_a_db_without_the_game_column(self):
        conn = make_db(game_column=False)
        self.addCleanup(conn.close)
        create_game_2(conn)
        pack = self.pack(conn, [{"id": 1, "game_id": 2}])

        with self.assertRaisesRegex(trial.TrialError, "no Game column"):
            trial.rebuild(conn, pack)
        self.assertEqual(self.call_ids(pack), [1], "the live copy stays as it was")

    def test_rebuild_command_reads_the_db_file(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        db_path = Path(directory.name) / "probe.db"
        conn = self.db()
        conn.commit()
        with contextlib.closing(sqlite3.connect(str(db_path))) as file_db:
            conn.backup(file_db)
        pack = self.pack(conn, [])

        with contextlib.redirect_stdout(io.StringIO()) as printed:
            trial.cmd_rebuild(argparse.Namespace(pack=str(pack), db=str(db_path)))

        self.assertIn("Rebuilt", printed.getvalue())
        self.assertEqual(self.call_ids(pack), [1, 2, 3, 4])


def stored_history_sizes(conn):
    stored = json.loads(conn.execute("select connections from settings").fetchone()[0])
    return {connection["id"]: connection.get("max_history_tokens") for connection in stored}


class HistorySizeTests(unittest.TestCase):
    def load(self, **changes):
        with tempfile.TemporaryDirectory() as directory:
            return trial.load_setup(write_setup(directory, **changes))

    def test_a_setup_without_the_field_removes_the_size_an_earlier_trial_left(self):
        conn = make_db()
        self.addCleanup(conn.close)
        conn.execute("update settings set impersonate_connection_id = 'conn-other'")
        trial.set_history_size(conn, self.load(history_tokens=16000))
        self.assertEqual(
            stored_history_sizes(conn), {"conn-go": 16000, "conn-other": 16000}
        )
        setup = self.load()

        trial.set_history_size(conn, setup)

        self.assertIsNone(setup["history_tokens"])
        self.assertEqual(
            stored_history_sizes(conn), {"conn-go": None, "conn-other": None}
        )
        kept = json.loads(conn.execute("select connections from settings").fetchone()[0])
        self.assertEqual(kept[0]["max_output_tokens"], 4096)

    def test_the_field_is_read_from_the_file(self):
        self.assertEqual(self.load(history_tokens=16000)["history_tokens"], 16000)

    def test_a_size_that_is_not_a_whole_number_of_one_or_more_is_refused(self):
        for size in (0, -1, 1.5, "16000", True):
            with self.subTest(size=size):
                with self.assertRaisesRegex(trial.TrialError, "history_tokens"):
                    self.load(history_tokens=size)

    def test_the_size_goes_on_the_narration_connection_and_no_other(self):
        conn = make_db()
        self.addCleanup(conn.close)
        setup = self.load(
            history_tokens=16000,
            connections={"narration": "conn-go", "quantifier": "conn-other"},
        )

        trial.set_history_size(conn, setup)

        self.assertEqual(
            stored_history_sizes(conn), {"conn-go": 16000, "conn-other": None}
        )
        kept = json.loads(conn.execute("select connections from settings").fetchone()[0])
        self.assertEqual(kept[0]["max_output_tokens"], 4096)

    def test_the_size_goes_on_the_impersonate_connection_when_it_has_its_own_slot(self):
        conn = make_db()
        self.addCleanup(conn.close)
        conn.execute("update settings set impersonate_connection_id = 'conn-other'")
        setup = self.load(history_tokens=16000)

        trial.set_history_size(conn, setup)

        self.assertEqual(
            stored_history_sizes(conn), {"conn-go": 16000, "conn-other": 16000}
        )

    def test_run_writes_the_size_before_it_sends_any_request(self):
        conn = make_db()
        self.addCleanup(conn.close)
        seen = []

        class Refusing(RecordingServer):
            def __call__(self, base, method, path, form=None, headers=None):
                seen.append(stored_history_sizes(conn))
                return 500, "refused"

        with tempfile.TemporaryDirectory() as directory:
            db_path = Path(directory) / "probe.db"
            db_path.write_bytes(b"")
            arguments = argparse.Namespace(
                setup=str(
                    write_setup(
                        directory, history_tokens=16000, out=str(Path(directory) / "pack")
                    )
                ),
                db=str(db_path),
                cycles=None,
                base="http://probe",
                timeout=60,
            )
            with contextlib.redirect_stdout(io.StringIO()):
                with self.assertRaises(trial.RouteRefused):
                    trial.cmd_run(
                        arguments, transport=Refusing(conn), connect=lambda path: conn
                    )

        self.assertEqual(seen[0]["conn-go"], 16000)

    def test_the_pack_shows_the_size_the_connection_held_for_the_run(self):
        conn = make_db()
        self.addCleanup(conn.close)
        setup = self.load(history_tokens=16000, cycles=5)
        trial.set_history_size(conn, setup)
        server = ProbeServer(conn, [lambda c: play_cycles(c, 5)])
        with tempfile.TemporaryDirectory() as directory:
            pack = Path(directory) / "pack"
            with contextlib.redirect_stdout(io.StringIO()):
                trial.play_trial(
                    probe_client(server), conn, setup, pack, 3600, FakeClock().clock()
                )
            text = (pack / "pack.md").read_text(encoding="utf-8")

        self.assertIn("| History size | 16,000 tokens |", text)

    def test_the_pack_of_a_connection_with_no_size_shows_the_default(self):
        conn = make_db()
        self.addCleanup(conn.close)
        setup = self.load(cycles=5)
        server = ProbeServer(conn, [lambda c: play_cycles(c, 5)])
        with tempfile.TemporaryDirectory() as directory:
            pack = Path(directory) / "pack"
            with contextlib.redirect_stdout(io.StringIO()):
                trial.play_trial(
                    probe_client(server), conn, setup, pack, 3600, FakeClock().clock()
                )
            text = (pack / "pack.md").read_text(encoding="utf-8")

        self.assertIn("| History size | 24,576 tokens (the default) |", text)


def payload_of(*messages):
    return json.dumps(
        {"model": "m", "messages": [{"role": role, "content": text} for role, text in messages]}
    )


def stored_call(call_id, agent, system="", user="", payload="", answer="", created="2026-11-02T10:00:10Z"):
    return {
        "id": call_id,
        "agent_name": agent,
        "backend_name": "OpenCodeGo",
        "model_name": "model",
        "system_prompt": system,
        "user_prompt": user,
        "raw_request_json": payload,
        "raw_response_json": "{}",
        "parsed_response": answer,
        "error_message": None,
        "created_at": created,
    }


def story_entry(entry_id, text, message_type, impersonated=False):
    return {
        "id": entry_id,
        "text": text,
        "message_type": json.dumps(message_type),
        "impersonated": impersonated,
        "timestamp": f"2026-11-02T10:00:0{entry_id}Z",
        "state": "{}",
    }


OPENING = "The gate stands open and the lamps are lit."
FIRST_INPUT = "Julian asks the porter about the gate."
REPLY = "The porter shrugs and points at the steps."

STORY = [
    story_entry(1, OPENING, "Narration"),
    story_entry(2, FIRST_INPUT, "Input", impersonated=True),
    story_entry(3, REPLY, "Narration"),
]


def write_pack_folder(directory, calls, story=STORY):
    folder = Path(directory) / "pack"
    folder.mkdir()
    (folder / "setup.json").write_text("{}", encoding="utf-8")
    (folder / "run.json").write_text("{}", encoding="utf-8")
    (folder / "story.json").write_text(json.dumps(story), encoding="utf-8")
    (folder / "calls.jsonl").write_text(
        "".join(json.dumps(call) + "\n" for call in calls), encoding="utf-8"
    )
    return folder


class SentMessagesTests(unittest.TestCase):
    def test_an_old_row_has_its_two_columns_as_messages(self):
        call = stored_call(1, "narrator", system="rules", user="blocks and history")

        self.assertEqual(
            trial.sent_messages(call),
            [
                {"role": "system", "text": "rules"},
                {"role": "user", "text": "blocks and history"},
            ],
        )

    def test_a_new_row_has_the_messages_of_its_payload_in_order(self):
        call = stored_call(
            1,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                ("user", "blocks"),
                ("assistant", OPENING),
                ("user", FIRST_INPUT),
            ),
        )

        self.assertEqual(
            [(message["role"], message["text"]) for message in trial.sent_messages(call)],
            [
                ("system", "rules"),
                ("user", "blocks"),
                ("assistant", OPENING),
                ("user", FIRST_INPUT),
            ],
        )

    def test_a_row_of_a_call_that_failed_before_any_send_has_no_message(self):
        self.assertEqual(trial.sent_messages(stored_call(1, "narrator")), [])
        self.assertEqual(
            trial.sent_messages(stored_call(1, "narrator", payload="{}")), []
        )


class PackOfNewRowsTests(unittest.TestCase):
    def load(self, calls):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        return trial.load_pack(write_pack_folder(directory.name, calls)), directory

    def test_the_kind_of_a_new_impersonate_row_comes_from_its_system_message(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "You write as the player character."),
                ("user", "blocks"),
                ("assistant", OPENING),
            ),
            answer="An answer that reached no entry.",
        )

        pack, _ = self.load([call])

        self.assertEqual(pack.calls[0]["kind"], "impersonate")

    def test_a_new_row_names_the_entries_its_history_messages_hold_and_the_ones_it_drops(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                ("user", "blocks before"),
                ("assistant", f"<ConversationHistory>\n{OPENING}"),
                ("user", f"<LastMessage>\n{FIRST_INPUT}\n</LastMessage>\n\n<GameState>"),
            ),
            answer=REPLY,
            created="2026-11-02T10:00:09Z",
        )
        story = STORY + [story_entry(4, "A later entry.", "Narration")]
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)

        pack = trial.load_pack(write_pack_folder(directory.name, [call], story))

        cover = pack.calls[0]["cover"]
        self.assertEqual(cover["held"], [1, 2])
        self.assertEqual(cover["dropped"], [3, 4])

    def test_a_new_row_with_an_empty_system_part_keeps_its_first_history_entry(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("user", "blocks before"),
                ("assistant", f"<ConversationHistory>\n{OPENING}"),
                ("user", f"<LastMessage>\n{FIRST_INPUT}\n</LastMessage>\n\n<GameState>"),
            ),
            answer=REPLY,
            created="2026-11-02T10:00:09Z",
        )

        pack, _ = self.load([call])

        self.assertEqual(pack.calls[0]["cover"]["held"], [1, 2])

    def test_a_new_row_reads_its_history_inside_the_latest_message_tag(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                ("user", "blocks before"),
                ("assistant", f"<ConversationHistory>\n{OPENING}"),
                ("user", f"<LatestMessage>\n{FIRST_INPUT}\n</LatestMessage>\n\n<GameState>"),
            ),
            answer=REPLY,
            created="2026-11-02T10:00:09Z",
        )
        story = STORY + [story_entry(4, "A later entry.", "Narration")]
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)

        pack = trial.load_pack(write_pack_folder(directory.name, [call], story))

        cover = pack.calls[0]["cover"]
        self.assertEqual(cover["held"], [1, 2])
        self.assertEqual(cover["dropped"], [3, 4])

    def test_a_new_row_with_an_empty_history_holds_no_entry(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                (
                    "user",
                    "<ConversationHistory>\n(No history yet)\n</ConversationHistory>\n\n<GameState>",
                ),
            ),
            answer=REPLY,
            created="2026-11-02T10:00:09Z",
        )

        pack, _ = self.load([call])

        self.assertEqual(pack.calls[0]["cover"]["held"], [])

    def test_a_new_narrator_row_of_one_merged_message_stops_the_pack_with_its_call_id(self):
        merged = f"[SYSTEM]\nrules\n\nblocks\n\n[ASSISTANT]\n{OPENING}\n\n{FIRST_INPUT}"
        call = stored_call(7, "narrator", payload=payload_of(("user", merged)))
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        folder = write_pack_folder(directory.name, [call])

        for action in (trial.load_pack, trial.export_pack):
            with self.assertRaises(trial.TrialError) as stopped:
                action(folder)
            self.assertIn("7", str(stopped.exception))
            self.assertIn("single_user_message", str(stopped.exception))

    def test_a_merged_message_with_an_empty_system_part_and_an_assistant_header_stops_too(self):
        merged = f"blocks\n\n[ASSISTANT]\n{OPENING}\n\n{FIRST_INPUT}"
        call = stored_call(8, "narrator", payload=payload_of(("user", merged)))

        with self.assertRaises(trial.TrialError):
            self.load([call])

    def test_a_new_row_with_a_cut_history_names_the_dropped_entry(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                ("user", "blocks before"),
                ("assistant", f"<LastMessage>\n{FIRST_INPUT}\n</LastMessage>"),
            ),
            answer=REPLY,
            created="2026-11-02T10:00:02Z",
        )

        pack, _ = self.load([call])

        self.assertEqual(pack.calls[0]["cover"]["held"], [2])
        self.assertEqual(pack.calls[0]["cover"]["dropped"], [1])
        self.assertIs(pack.first_cut_call, pack.calls[0])

    def test_an_old_row_still_finds_its_history_in_the_conversation_history_tag(self):
        user = f"<ConversationHistory>\nNarrator: {OPENING}\n</ConversationHistory>\n\n"
        call = stored_call(
            5,
            "narrator",
            system="rules",
            user=user,
            answer=REPLY,
            created="2026-11-02T10:00:02Z",
        )

        pack, _ = self.load([call])

        cover = pack.calls[0]["cover"]
        self.assertEqual(cover["held"], [1])
        self.assertEqual(cover["dropped"], [2])

    def test_the_quantifier_owner_comes_from_the_latest_message_of_a_new_row(self):
        call = stored_call(
            6,
            "quantifier",
            payload=payload_of(
                ("system", "You find who is present."),
                ("user", f"<LatestMessage>\n{REPLY}\n</LatestMessage>"),
            ),
            created="2026-11-02T10:00:01Z",
        )

        pack, _ = self.load([call])

        self.assertEqual([c["id"] for c in pack.by_entry[3]], [6])

    def test_the_quantifier_owner_comes_from_the_latest_message_of_an_old_row(self):
        call = stored_call(
            6,
            "quantifier",
            system="You find who is present.",
            user=f"<LatestMessage>\n{REPLY}\n</LatestMessage>",
            created="2026-11-02T10:00:01Z",
        )

        pack, _ = self.load([call])

        self.assertEqual([c["id"] for c in pack.by_entry[3]], [6])

    def test_the_call_file_of_a_new_row_shows_each_message_under_its_role(self):
        call = stored_call(
            5,
            "narrator",
            payload=payload_of(
                ("system", "rules"),
                ("user", "blocks"),
                ("assistant", OPENING),
                ("user", FIRST_INPUT),
            ),
            answer=REPLY,
        )
        pack, _ = self.load([call])

        trial.write_call_files(pack)

        text = (pack.folder / pack.calls[0]["file"]).read_text(encoding="utf-8")
        headings = re.findall(r"^## (.*)$", text, re.M)
        self.assertEqual(
            headings, ["1. System", "2. User", "3. Assistant", "4. User", "Answer"]
        )
        self.assertIn(OPENING, text)

    def test_the_call_file_of_an_old_row_keeps_its_two_headings(self):
        call = stored_call(5, "narrator", system="rules", user="blocks", answer=REPLY)
        pack, _ = self.load([call])

        trial.write_call_files(pack)

        text = (pack.folder / pack.calls[0]["file"]).read_text(encoding="utf-8")
        self.assertEqual(re.findall(r"^## (.*)$", text, re.M), ["System", "User", "Answer"])



FIRST_CUT_STAMPS = {
    "narration": "2026-11-22T18:47:29.391692574+00:00",
    "quantifier": "2026-11-22T18:47:30.675027346+00:00",
    "failed writer": "2026-11-22T18:47:41.014964607+00:00",
    "failed writer again": "2026-11-22T18:47:52.315113224+00:00",
    "impersonate": "2026-11-22T18:47:57.126505673+00:00",
    "impersonate quantifier": "2026-11-22T18:47:59.056040597+00:00",
    "writer": "2026-11-22T18:48:11.991283463+00:00",
    "second writer": "2026-11-22T18:48:15.805009463+00:00",
    "next narration": "2026-11-22T18:48:19.497758815+00:00",
}

SECOND_INPUT = "Julian climbs the steps and knocks."
SECOND_REPLY = "A maid opens the door and lets him in."


def writer_call(call_id, first_message, created, error=None):
    call = stored_call(
        call_id,
        "memory",
        payload=payload_of(
            ("system", "You write the scene entries of the memory of an interactive story."),
            (
                "user",
                "<PreviousEntry>\n[#1-#1] Day 1, evening. The gate.\n</PreviousEntry>\n\n"
                f"These are the story Messages #{first_message} to #{first_message}.\n\n"
                f"<Messages>\n[#{first_message} Narration]\nThe lamps are lit.\n</Messages>",
            ),
        ),
        answer='{"entries": []}',
        created=created,
    )
    call["error_message"] = error
    return call


def judged(call_id, text, created):
    return stored_call(
        call_id,
        "quantifier",
        payload=payload_of(("user", f"<LatestMessage>\n{text}\n</LatestMessage>")),
        created=created,
    )


def told(call_id, text, created, system="rules", history=None):
    messages = [("system", system)]
    if history is not None:
        block = "\n\n".join(history)
        messages.append(("user", f"<ConversationHistory>\n{block}\n</ConversationHistory>"))
    return stored_call(call_id, "narrator", payload=payload_of(*messages), answer=text, created=created)


def with_written(entry, *first_messages):
    entry = dict(entry)
    entry["memory_entries"] = [memory_entry(first, first) for first in first_messages]
    return entry


WAIT_STORY = [
    story_entry(1, OPENING, "Narration"),
    story_entry(2, FIRST_INPUT, "Input", impersonated=True),
    story_entry(3, REPLY, "Narration"),
    story_entry(4, SECOND_INPUT, "Input", impersonated=True),
    story_entry(5, SECOND_REPLY, "Narration"),
]


class WaitTests(unittest.TestCase):
    def load(self, calls, story):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        return trial.load_pack(write_pack_folder(directory.name, calls, story))

    def backup_pack(self):
        stamps = FIRST_CUT_STAMPS
        story = WAIT_STORY[:4] + [with_written(WAIT_STORY[4], 1, 2)]
        calls = [
            told(10, REPLY, stamps["narration"]),
            judged(11, REPLY, stamps["quantifier"]),
            writer_call(12, 1, stamps["failed writer"], error="the answer was cut off"),
            writer_call(13, 1, stamps["failed writer again"], error="the answer was cut off"),
            told(14, SECOND_INPUT, stamps["impersonate"], system="You write as the player character."),
            judged(15, SECOND_INPUT, stamps["impersonate quantifier"]),
            writer_call(16, 1, stamps["writer"]),
            writer_call(17, 2, stamps["second writer"]),
            told(18, SECOND_REPLY, stamps["next narration"]),
        ]
        return self.load(calls, story)

    def turn(self, pack, call_id):
        return next(turn for turn in pack.waits.turns if turn.story_call["id"] == call_id)

    def test_backup_writer_calls_count_in_the_wait_of_the_story_call_after_them(self):
        pack = self.backup_pack()

        impersonate, narration = self.turn(pack, 14), self.turn(pack, 18)

        self.assertEqual(round(impersonate.wait, 2), 26.45)
        self.assertEqual(round(impersonate.writer_time, 2), 21.64)
        self.assertEqual([call["id"] for call in impersonate.backup_calls], [12, 13])
        self.assertEqual(round(narration.wait, 2), 20.44)
        self.assertEqual(round(narration.writer_time, 2), 16.75)
        self.assertEqual([call["id"] for call in narration.backup_calls], [16, 17])
        self.assertTrue(impersonate.cut and narration.cut)
        self.assertEqual(pack.waits.write_aheads, [])

    def test_the_first_story_call_of_a_pack_has_no_wait(self):
        pack = self.backup_pack()

        first_turn = self.turn(pack, 10)

        self.assertIsNone(first_turn.wait, "no call comes before the first story call")
        self.assertFalse(first_turn.cut)
        self.assertIsNone(first_turn.writer_time)

    def test_a_writer_call_whose_entries_belong_to_the_story_entry_before_is_a_write_ahead(self):
        story = WAIT_STORY[:2] + [with_written(WAIT_STORY[2], 1)] + [
            with_written(WAIT_STORY[3], 2),
            WAIT_STORY[4],
        ]
        calls = [
            told(10, REPLY, "2026-12-05T10:00:00.000Z"),
            judged(11, REPLY, "2026-12-05T10:00:01.500Z"),
            writer_call(12, 1, "2026-12-05T10:00:15.250Z"),
            writer_call(13, 2, "2026-12-05T10:00:20.000Z"),
            told(14, SECOND_INPUT, "2026-12-05T10:00:24.000Z", system="You write as the player character."),
        ]

        pack = self.load(calls, story)

        [write_ahead] = pack.waits.write_aheads
        self.assertEqual(write_ahead.after["id"], 10)
        self.assertEqual(write_ahead.after["kind"], "narration")
        self.assertEqual([call["id"] for call in write_ahead.calls], [12])
        self.assertEqual(write_ahead.hold, 13.75)
        impersonate = self.turn(pack, 14)
        self.assertEqual([call["id"] for call in impersonate.backup_calls], [13])
        self.assertEqual(impersonate.wait, 8.75, "the Job starts when the write ahead ends")
        self.assertEqual(impersonate.writer_time, 4.75)

    def test_a_failed_writer_call_counts_in_the_job_of_the_story_call_after_it(self):
        story = WAIT_STORY[:2] + [with_written(WAIT_STORY[2], 1)] + WAIT_STORY[3:]
        calls = [
            told(10, REPLY, "2026-12-05T10:00:00.000Z"),
            judged(11, REPLY, "2026-12-05T10:00:01.500Z"),
            writer_call(12, 1, "2026-12-05T10:00:15.250Z"),
            writer_call(13, 1, "2026-12-05T10:00:20.000Z", error="timed out"),
            told(14, SECOND_INPUT, "2026-12-05T10:00:24.000Z", system="You write as the player character."),
        ]

        pack = self.load(calls, story)

        self.assertEqual(
            [call["id"] for call in pack.waits.write_aheads[0].calls],
            [12],
            "the failed call starts at the Message whose entry the story entry before owns",
        )
        self.assertEqual([call["id"] for call in self.turn(pack, 14).backup_calls], [13])

    def test_writer_calls_that_no_story_call_follows_are_all_write_ahead(self):
        calls = [
            told(10, REPLY, "2026-12-05T10:00:00.000Z"),
            judged(11, REPLY, "2026-12-05T10:00:01.500Z"),
            writer_call(12, 2, "2026-12-05T10:00:15.250Z"),
        ]

        pack = self.load(calls, WAIT_STORY)

        [write_ahead] = pack.waits.write_aheads
        self.assertEqual(write_ahead.after["id"], 10)
        self.assertEqual([call["id"] for call in write_ahead.calls], [12])
        self.assertEqual(write_ahead.hold, 13.75)

    def test_the_pack_shows_the_waits_of_event_narration_jobs(self):
        calls = [
            told(10, REPLY, "2026-12-05T10:00:00.000Z"),
            judged(11, REPLY, "2026-12-05T10:00:01.500Z"),
            stored_call(
                12,
                "trigger",
                payload=payload_of(("system", "rules")),
                answer=SECOND_REPLY,
                created="2026-12-05T10:00:04.000Z",
            ),
        ]

        pack = self.load(calls, WAIT_STORY)

        self.assertEqual(trial.wait_summary(pack.waits)["event-narration"]["turns"], 1)
        self.assertIn(
            "| Event Narration | 1 | 2.50 s | 0 | - | - | 0 | 0 | - | - |",
            "\n".join(trial.wait_lines(pack)),
        )

    def test_a_turn_whose_history_starts_later_is_a_cut_turn_with_no_writer_call(self):
        calls = [
            told(10, REPLY, "2026-12-05T10:00:03.000Z", history=[OPENING, FIRST_INPUT]),
            judged(11, REPLY, "2026-12-05T10:00:04.000Z"),
            told(
                12,
                SECOND_INPUT,
                "2026-12-05T10:00:05.000Z",
                system="You write as the player character.",
                history=[FIRST_INPUT, REPLY],
            ),
            judged(13, SECOND_INPUT, "2026-12-05T10:00:06.000Z"),
            told(14, SECOND_REPLY, "2026-12-05T10:00:09.000Z", history=[FIRST_INPUT, REPLY, SECOND_INPUT]),
        ]

        pack = self.load(calls, WAIT_STORY)

        self.assertTrue(self.turn(pack, 12).cut, "its history starts at #2, the one before at #1")
        self.assertEqual(self.turn(pack, 12).backup_calls, [])
        self.assertFalse(self.turn(pack, 14).cut, "its history starts at #2 too")

    def test_the_median_of_two_cut_waits_lies_between_them(self):
        narration = {"kind": "narration"}
        waits = trial.Waits(
            [
                trial.Turn(narration, [], 26.66, None, True),
                trial.Turn(narration, [], 18.88, None, True),
            ],
            [],
        )

        self.assertAlmostEqual(trial.wait_summary(waits)["narration"]["cut_median"], 22.77)

    def test_the_pack_shows_each_cut_turn_and_the_waits_of_each_kind_of_job(self):
        pack = self.backup_pack()

        text = "\n".join(trial.wait_lines(pack))

        self.assertIn(
            "| [14](calls/00014-impersonate.md) | Impersonate | 2 (both failed) | 21.64 s | 26.45 s |",
            text,
        )
        self.assertIn("| [18](calls/00018-narration.md) | Narration | 2 | 16.75 s | 20.44 s |", text)
        self.assertIn("| Impersonate | 1 | - | 1 | 26.45 s | 26.45 s | 2 | 0 | - | - |", text)
        self.assertIn("No write ahead in this trial.", text)

    def test_the_pack_lists_the_hold_of_each_write_ahead(self):
        story = WAIT_STORY[:2] + [with_written(WAIT_STORY[2], 1)] + WAIT_STORY[3:]
        calls = [
            told(10, REPLY, "2026-12-05T10:00:00.000Z"),
            judged(11, REPLY, "2026-12-05T10:00:01.500Z"),
            writer_call(12, 1, "2026-12-05T10:00:15.250Z"),
            told(14, SECOND_INPUT, "2026-12-05T10:00:19.000Z", system="You write as the player character."),
        ]

        text = "\n".join(trial.wait_lines(self.load(calls, story)))

        self.assertIn("| [10](calls/00010-narration.md) | Narration | 1 | 13.75 s |", text)
        self.assertIn("| Narration | 1 | - | 0 | - | - | 0 | 1 | 13.75 s | 13.75 s |", text)

    def test_compare_puts_the_waits_of_two_packs_side_by_side(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        reference = trial.wait_summary(self.backup_pack().waits)
        check = {
            "narration": {**reference["narration"], "cut_median": 4.1, "cut_largest": 4.6},
        }
        folders = []
        for name, waits in (("reference", reference), ("check", check)):
            folder = Path(directory.name) / name
            folder.mkdir()
            summary = {
                "cycles": 1, "entries": 5, "seconds": 60, "tokens_in": 1, "tokens_out": 1,
                "cached": 0, "failed": 0, "first_cut_call": None, "words_narration": [],
                "words_input": [], "waits": waits,
            }
            (folder / "summary.json").write_text(json.dumps(summary), encoding="utf-8")
            (folder / "story.json").write_text("[]", encoding="utf-8")
            folders.append(folder)

        text = trial.compare_packs(folders, Path(directory.name) / "compare.md").read_text(
            encoding="utf-8"
        )

        self.assertIn("| Wait of the cut turns, Narration (median / largest) | 20.44 s / 20.44 s | 4.10 s / 4.60 s |", text)
        self.assertIn("| Wait of the cut turns, Impersonate (median / largest) | 26.45 s / 26.45 s | - |", text)


    def test_compare_names_two_packs_of_the_same_folder_name_apart(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        summary = {
            "cycles": 1, "entries": 1, "seconds": 60, "tokens_in": 1, "tokens_out": 1,
            "cached": 0, "failed": 0, "first_cut_call": None, "words_narration": [],
            "words_input": [], "waits": {},
        }
        folders = []
        for style in ("achiever", "explorer"):
            folder = Path(directory.name) / style / "trial-1"
            folder.mkdir(parents=True)
            (folder / "summary.json").write_text(json.dumps(summary), encoding="utf-8")
            story = [story_entry(1, f"The {style} story begins.", "Narration")]
            (folder / "story.json").write_text(json.dumps(story), encoding="utf-8")
            folders.append(folder)

        text = trial.compare_packs(folders, Path(directory.name) / "compare.md").read_text(
            encoding="utf-8"
        )

        self.assertIn("| | achiever/trial-1 | explorer/trial-1 |", text)
        self.assertIn("**achiever/trial-1** — Narration", text)
        self.assertIn("**explorer/trial-1** — Narration", text)

    def test_compare_names_packs_of_one_folder_by_their_own_name(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        summary = {
            "cycles": 1, "entries": 1, "seconds": 60, "tokens_in": 1, "tokens_out": 1,
            "cached": 0, "failed": 0, "first_cut_call": None, "words_narration": [],
            "words_input": [], "waits": {},
        }
        folders = []
        for name in ("trial-1", "trial-2"):
            folder = Path(directory.name) / name
            folder.mkdir()
            (folder / "summary.json").write_text(json.dumps(summary), encoding="utf-8")
            (folder / "story.json").write_text("[]", encoding="utf-8")
            folders.append(folder)

        text = trial.compare_packs(folders, Path(directory.name) / "compare.md").read_text(
            encoding="utf-8"
        )

        self.assertIn("| | trial-1 | trial-2 |", text)


class CardChangeTrialTests(unittest.TestCase):
    def make_card_db(self):
        conn = make_db()
        conn.executescript(
            """
            CREATE TABLE IF NOT EXISTS card_changes (
                id INTEGER PRIMARY KEY AUTOINCREMENT,
                game_id INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
                swipe_id INTEGER REFERENCES message_swipes(id) ON DELETE CASCADE,
                position INTEGER NOT NULL,
                origin TEXT NOT NULL,
                source_message INTEGER,
                card_kind TEXT NOT NULL,
                card_character_id TEXT,
                field TEXT NOT NULL,
                with_kind TEXT,
                with_character_id TEXT,
                replaces_text TEXT NOT NULL,
                new_text TEXT NOT NULL
            );
            """
        )
        world_id = conn.execute(
            "select id from worlds where key = 'redmist_estate'"
        ).fetchone()[0]
        conn.execute(
            """insert into personas (key, name, description, scenario, secrets, created_at, updated_at)
               values ('julian', 'Julian', 'Julian arrives.', 'Julian arrived for the estate.', '', '2026-01-01', '2026-01-01')"""
        )
        conn.execute(
            """insert into characters (key, world_id, name, description, scenario, secrets, relationships, created_at, updated_at)
               values ('carla', ?, 'Carla', 'Carla is the bodyguard of {{user}}.\nAppearance: Tall.', 'Carla protects {{user}}.', '', '[]', '2026-01-01', '2026-01-01')""",
            (world_id,),
        )
        conn.execute("update games set persona_key = 'julian' where id = 1")
        return conn

    def test_only_active_swipe_card_changes_are_read_and_evolved_across_cuts(self):
        conn = self.make_card_db()
        self.addCleanup(conn.close)
        insert_entry(conn, 1, "Narration")
        insert_entry(conn, 1, "Narration")
        inactive = conn.execute(
            "select id from message_swipes where message_id = 2 and swipe_index = 0"
        ).fetchone()[0]
        active = conn.execute(
            "insert into message_swipes (message_id, swipe_index, text, state, maker) values (2, 1, 'b', '{}', '{}')"
        ).lastrowid
        conn.execute("update messages set active_swipe_index = 1 where id = 2")
        conn.execute(
            """insert into card_changes
               (game_id, swipe_id, position, origin, source_message, card_kind, card_character_id,
                field, with_kind, with_character_id, replaces_text, new_text)
               values (1, ?, 0, 'writer', 1, 'character', 'carla', 'scenario', NULL, NULL, 'protects Julian.', 'inactive text')""",
            (inactive,),
        )
        conn.execute(
            """insert into card_changes
               (game_id, swipe_id, position, origin, source_message, card_kind, card_character_id,
                field, with_kind, with_character_id, replaces_text, new_text)
               values
               (1, ?, 0, 'writer', 1, 'character', 'carla', 'scenario', NULL, NULL, 'Carla protects Julian.', 'Carla watches the gate for Julian.'),
               (1, ?, 1, 'writer', 1, 'persona', NULL, 'relationship', 'character', 'carla', '', 'Julian respects Carla.')""",
            (active, active),
        )

        story = trial.game_story(conn, 1)
        self.assertEqual(len(story[1]["card_changes"]), 2)
        self.assertEqual(story[1]["card_changes"][0]["card_name"], "Carla")
        self.assertEqual(story[1]["card_changes"][1]["card_name"], "Julian")

        starting = trial.starting_cards_of(conn, "redmist_estate", "julian")
        evolved = trial.apply_card_changes(starting, story[1]["card_changes"])
        self.assertEqual(evolved["carla"]["scenario"], "Carla watches the gate for Julian.")
        self.assertEqual(
            evolved["_persona"]["relationships"],
            [
                {
                    "with_kind": "character",
                    "with_id": "carla",
                    "with_name": "Carla",
                    "text": "Julian respects Carla.",
                }
            ],
        )

        rendered = trial.card_change_lines(story[1]["card_changes"], 2, evolved)
        text = "\n".join(rendered)
        self.assertIn("> Card changes written here: 2 (total after this cut: 2)", text)
        self.assertIn("> Cards after this cut:", text)
        self.assertIn("Scenario: Carla watches the gate for Julian.", text)
        self.assertIn("- Carla: Julian respects Carla.", text)

    def test_pack_has_one_card_changes_section_and_omits_empty_persona_relationships(self):
        conn = self.make_card_db()
        self.addCleanup(conn.close)
        starting = trial.starting_cards_of(conn, "redmist_estate", "julian")
        rendered_start = trial.render_cards_block(starting)
        self.assertIn("--- Julian (the player character) ---", rendered_start)
        persona_part = rendered_start.split("--- Julian (the player character) ---")[1]
        self.assertNotIn("Relationships:", persona_part)

        pack_dir = tempfile.TemporaryDirectory()
        self.addCleanup(pack_dir.cleanup)
        pack_path = Path(pack_dir.name) / "pack_once"
        pack_path.mkdir()
        snapshot = {
            "game_id": 1,
            "world": "redmist_estate",
            "persona": "julian",
            "narrator_mode": "novel",
            "posture": "third, past",
            "scenario": None,
            "authors_note": None,
            "options_always_on": False,
            "narration_connection": {"provider": "mock", "model": "mock"},
            "quantifier_connection": {"provider": "mock", "model": "mock"},
            "impersonate_connection": {"provider": "mock", "model": "mock"},
            "impersonate_slot": False,
            "options_connection": {"provider": "mock", "model": "mock"},
            "options_slot": False,
            "presets": {
                "system": {"id": "system_default", "name": "Default"},
                "impersonate": {"id": "impersonate_default", "name": "Default"},
                "quantifier": {"id": "quantifier_default", "name": "Default"},
                "options": {"id": "options_default", "name": "Default"},
            },
            "history_tokens": 16000,
            "cycles": 1,
            "token_limit": 1000,
            "restart_limit": 0,
            "starting_cards": starting,
        }
        (pack_path / "setup.json").write_text(json.dumps(snapshot), encoding="utf-8")
        (pack_path / "story.json").write_text(json.dumps(trial.game_story(conn, 1)), encoding="utf-8")
        (pack_path / "calls.jsonl").write_text("", encoding="utf-8")
        (pack_path / "run.json").write_text(
            json.dumps(
                {
                    "game_id": 1,
                    "cycles_played": 0,
                    "seconds": 1,
                    "token_limit": 1000,
                    "restart_limit": 0,
                    "tokens_total": 0,
                    "stopped_by_limit": False,
                    "cut_entries": [],
                    "restarts": [],
                    "stop": {
                        "reason": "budget",
                        "detail": None,
                        "failed_call": None,
                        "finish_reason": None,
                        "game_failure": None,
                    },
                }
            ),
            encoding="utf-8",
        )
        trial.export_pack(pack_path)
        pack_md = (pack_path / "pack.md").read_text(encoding="utf-8")
        self.assertEqual(pack_md.count("### Card changes"), 1)


def objectives_map(keys, current_key, narrations, skipped=()):
    if current_key == "done":
        return {key: {"state": "skipped" if key in skipped else "done"} for key in keys}
    current_index = keys.index(current_key)
    result = {}
    for index, key in enumerate(keys):
        if index < current_index:
            result[key] = {"state": "skipped" if key in skipped else "done"}
        elif index == current_index:
            result[key] = {"state": "current", "narrations": narrations, "started_at": 0}
        else:
            result[key] = {"state": "waiting"}
    return result


def objective_entry(
    entry_id,
    message_type,
    objective,
    event_header=None,
    keys=("meet", "run", "hide", "leave"),
    state_map=None,
):
    if state_map is None:
        if objective == "done":
            state_map = objectives_map(keys, "done", 0)
        else:
            state_map = objectives_map(keys, objective[0], objective[1])
    return {
        **story_entry(entry_id, f"text {entry_id}", message_type),
        "message_type": message_type,
        "event_header": event_header,
        "state": json.dumps({"objectives": state_map}),
    }


def write_world_objectives(directory, world, keys):
    folder = Path(directory) / "data/worlds" / world
    folder.mkdir(parents=True)
    (folder / "objectives.json").write_text(
        json.dumps([{"key": key, "direction": "pressure", "done_when": "it happened"} for key in keys]),
        encoding="utf-8",
    )


STORY_OF_THREE_OBJECTIVES = [
    objective_entry(1, "Narration", ("meet", 0)),
    objective_entry(2, "Input", ("meet", 0)),
    objective_entry(3, "Narration", ("meet", 1)),
    objective_entry(4, "Input", ("meet", 1)),
    objective_entry(5, "Narration", ("run", 0)),
    objective_entry(6, "Narration", ("run", 0), event_header="The Alarm"),
    objective_entry(7, "Input", ("run", 0)),
    objective_entry(8, "Narration", ("run", 1)),
    objective_entry(9, "Input", ("run", 1)),
    objective_entry(10, "Narration", ("run", 2)),
    objective_entry(11, "Narration", ("run", 2), event_header="The Cellar"),
    objective_entry(12, "Input", ("run", 2)),
    objective_entry(13, "Narration", ("hide", 0)),
]


class ObjectiveRecordTests(unittest.TestCase):
    def record(self, story, keys=("meet", "run", "hide", "leave")):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        write_world_objectives(directory.name, "w", keys)
        with engine_at(fake_checkout(directory.name)):
            return trial.objective_record({"world": "w"}, story)

    def rows(self, story, **options):
        return {row["key"]: row for row in self.record(story, **options)["objectives"]}

    def test_an_objective_is_done_at_the_first_message_whose_state_names_a_later_one(self):
        rows = self.rows(STORY_OF_THREE_OBJECTIVES)

        self.assertEqual(rows["meet"]["became_current"], "start")
        self.assertEqual(rows["meet"]["done_at"], 5)
        self.assertEqual(rows["run"]["became_current"], 5)
        self.assertEqual(rows["run"]["done_at"], 13)
        self.assertEqual(rows["hide"]["became_current"], 13)
        self.assertIsNone(rows["hide"]["done_at"])

    def test_the_narrations_are_counted_from_the_messages_and_an_event_narration_apart(self):
        rows = self.rows(STORY_OF_THREE_OBJECTIVES)

        self.assertEqual(rows["meet"]["narrations"], 2, "Messages 3 and 5; the opening counts for none")
        self.assertEqual(rows["run"]["narrations"], 3, "Messages 8, 10 and 13, which ends it")
        self.assertEqual(rows["run"]["event_narrations"], 2)
        self.assertEqual(rows["meet"]["event_narrations"], 0)
        self.assertEqual(rows["hide"]["narrations"], 0)

    def test_the_count_that_the_swipe_state_keeps_confirms_it(self):
        rows = self.rows(STORY_OF_THREE_OBJECTIVES)

        self.assertEqual(rows["meet"]["state_narrations"], 1, "the ending Narration is in no state of it")
        self.assertTrue(all(row["count_matches"] for row in rows.values() if row["became_current"] != "not reached"))

    def test_a_count_that_the_swipe_state_does_not_confirm_is_marked(self):
        story = [dict(entry) for entry in STORY_OF_THREE_OBJECTIVES]
        story[2] = objective_entry(3, "Narration", ("meet", 0))
        story[3] = objective_entry(4, "Input", ("meet", 0))

        rows = self.rows(story)

        self.assertFalse(rows["meet"]["count_matches"])

    def test_an_objective_that_no_message_reached_shows_not_reached(self):
        rows = self.rows(STORY_OF_THREE_OBJECTIVES)

        self.assertEqual(rows["leave"]["became_current"], "not reached")
        summary = trial.objective_summary(self.record(STORY_OF_THREE_OBJECTIVES))
        self.assertEqual(summary["not_reached"], ["leave"])

    def test_the_objectives_before_the_start_of_a_later_scenario_are_marked(self):
        story = [
            objective_entry(1, "Narration", ("hide", 0)),
            objective_entry(2, "Input", ("hide", 0)),
            objective_entry(3, "Narration", ("leave", 0)),
        ]

        rows = self.rows(story)

        self.assertEqual(rows["meet"]["became_current"], "before the start")
        self.assertEqual(rows["run"]["became_current"], "before the start")
        self.assertEqual(rows["hide"]["became_current"], "start")
        self.assertEqual(rows["hide"]["done_at"], 3)
        self.assertEqual(rows["leave"]["became_current"], 3)

    def test_the_last_objective_done_reads_the_done_state(self):
        story = [
            objective_entry(1, "Narration", ("leave", 0)),
            objective_entry(2, "Input", ("leave", 0)),
            objective_entry(3, "Narration", "done"),
        ]

        rows = self.rows(story)

        self.assertEqual(rows["leave"]["done_at"], 3)
        self.assertEqual(rows["leave"]["narrations"], 1)

    def test_the_longest_stretch_with_no_objective_done_counts_messages_between_two_progress_points(self):
        stretch = self.record(STORY_OF_THREE_OBJECTIVES)["longest_stretch"]

        self.assertEqual(stretch, {"messages": 8, "from_message": 5, "to_message": 13, "open": False})

    def test_a_stretch_that_runs_to_the_end_of_the_story_is_open(self):
        story = STORY_OF_THREE_OBJECTIVES[:4] + [
            objective_entry(5, "Narration", ("meet", 2)),
            objective_entry(6, "Input", ("meet", 2)),
            objective_entry(7, "Narration", ("meet", 3)),
        ]

        stretch = self.record(story)["longest_stretch"]

        self.assertEqual(stretch, {"messages": 6, "from_message": 1, "to_message": 7, "open": True})

    def test_a_story_whose_states_name_no_objective_has_no_record(self):
        self.assertIsNone(self.record([story_entry(1, "text", "Narration"), story_entry(2, "text", "Input")]))

    def test_a_world_without_objectives_has_no_record(self):
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        with engine_at(fake_checkout(directory.name)):
            self.assertIsNone(trial.objective_record({"world": "none"}, STORY_OF_THREE_OBJECTIVES))

    def test_skipped_and_concurrent_current_objectives_are_recorded(self):
        story = [
            objective_entry(
                1,
                "Narration",
                None,
                state_map={
                    "meet": {"state": "current", "narrations": 0, "started_at": 0},
                    "run": {"state": "waiting"},
                    "side": {"state": "current", "narrations": 0, "started_at": 0},
                },
            ),
            objective_entry(
                2,
                "Input",
                None,
                state_map={
                    "meet": {"state": "current", "narrations": 0, "started_at": 0},
                    "run": {"state": "waiting"},
                    "side": {"state": "current", "narrations": 0, "started_at": 0},
                },
            ),
            objective_entry(
                3,
                "Narration",
                None,
                state_map={
                    "meet": {"state": "skipped", "started_at": 0, "ended_at": 3},
                    "run": {"state": "done", "ended_at": 3},
                    "side": {"state": "current", "narrations": 1, "started_at": 0},
                },
            ),
        ]

        rows = self.rows(story, keys=("meet", "run", "side"))

        self.assertEqual(rows["meet"]["status"], "skipped")
        self.assertEqual(rows["meet"]["done_at"], 3)
        self.assertEqual(rows["run"]["status"], "done")
        self.assertEqual(rows["run"]["done_at"], 3)
        self.assertEqual(rows["side"]["status"], "current")
        self.assertEqual(rows["side"]["narrations"], 1)
        self.assertTrue(rows["side"]["count_matches"])

    def done_story(self, done_at, text_by_id, quote):
        story = []
        for entry_id in range(1, done_at + 1):
            state_map = {"meet": {"state": "current", "narrations": entry_id - 1, "started_at": 0}}
            if entry_id == done_at:
                state_map = {"meet": {"state": "done", "started_at": 0, "ended_at": done_at, "quote": quote}}
            story.append(objective_entry(entry_id, "Narration", None, keys=("meet",), state_map=state_map))
        for entry_id, text in text_by_id.items():
            story[entry_id - 1]["text"] = text
        return story

    def test_a_done_objectives_quote_is_found_in_the_latest_matching_message(self):
        quote = "The gate stands open — and the lamps are lit."
        story = self.done_story(
            3,
            {2: 'She says “The gate stands open - and the lamps are lit.” quietly.', 3: "Nothing else."},
            quote,
        )

        rows = self.rows(story, keys=("meet",))

        self.assertEqual(rows["meet"]["quote"], quote)
        self.assertEqual((rows["meet"]["quote_at"], rows["meet"]["quote_age"]), (2, 1))

    def test_a_paraphrased_quote_still_matches_a_message(self):
        quote = "The gate stands open and the lamps are lit."
        story = self.done_story(3, {2: "The gate stands open and the lamps are lighted."}, quote)

        rows = self.rows(story, keys=("meet",))

        self.assertEqual((rows["meet"]["quote_at"], rows["meet"]["quote_age"]), (2, 1))

    def test_a_quote_no_message_holds_is_recorded_as_not_found(self):
        quote = "Cassie walks free."
        story = self.done_story(3, {2: "Rain falls on the empty street."}, quote)

        rows = self.rows(story, keys=("meet",))

        self.assertEqual(rows["meet"]["quote"], quote)
        self.assertIsNone(rows["meet"]["quote_at"])
        self.assertIsNone(rows["meet"]["quote_age"])

    def test_a_stale_quote_gets_its_age_and_the_stale_flag(self):
        quote = "Cassie walks free."
        story = self.done_story(6, {1: "Cassie walks free."}, quote)
        record = self.record(story, keys=("meet",))

        lines = "\n".join(trial.objective_lines(types.SimpleNamespace(objective_record=record)))

        self.assertIn("| `meet` | start | #6 | 5 | 0 | #1 (5 old, stale) |", lines)
        self.assertIn("- `meet`: Cassie walks free.", lines)

    def test_a_lightly_paraphrased_quote_in_a_long_message_matches(self):
        quote = "The gate stands open and the lamps are lit."
        filler = "The caravan rolled east through the afternoon, and the dust followed it like a slow brown river. " * 25
        story = self.done_story(
            3,
            {2: filler + "The gate stands open and the lamps are lighted. " + filler},
            quote,
        )

        rows = self.rows(story, keys=("meet",))

        self.assertEqual((rows["meet"]["quote_at"], rows["meet"]["quote_age"]), (2, 1))

    def test_an_unrelated_long_message_does_not_match_a_quote(self):
        quote = "The gate stands open and the lamps are lit."
        filler = "The caravan rolled east through the afternoon, and the dust followed it like a slow brown river. " * 25
        story = self.done_story(3, {2: filler}, quote)

        rows = self.rows(story, keys=("meet",))

        self.assertIsNone(rows["meet"]["quote_at"])
        self.assertIsNone(rows["meet"]["quote_age"])

    def test_a_message_after_the_end_holding_the_quote_is_never_matched(self):
        quote = "Cassie walks free."
        story = self.done_story(2, {1: "Nothing here."}, quote)
        story.append(
            objective_entry(
                3,
                "Narration",
                None,
                keys=("meet",),
                state_map={"meet": {"state": "done", "started_at": 0, "ended_at": 2, "quote": quote}},
            )
        )
        story[2]["text"] = "Cassie walks free."

        rows = self.rows(story, keys=("meet",))

        self.assertEqual(rows["meet"]["done_at"], 2)
        self.assertIsNone(rows["meet"]["quote_at"])

    def test_the_latest_message_before_the_end_that_holds_the_quote_is_taken(self):
        quote = "Cassie walks free."
        story = self.done_story(4, {1: "Cassie walks free.", 3: "Then Cassie walks free. At last."}, quote)

        rows = self.rows(story, keys=("meet",))

        self.assertEqual((rows["meet"]["quote_at"], rows["meet"]["quote_age"]), (3, 1))

    def test_an_age_of_four_is_not_stale(self):
        quote = "Cassie walks free."
        story = self.done_story(5, {1: "Cassie walks free."}, quote)
        record = self.record(story, keys=("meet",))

        lines = "\n".join(trial.objective_lines(types.SimpleNamespace(objective_record=record)))

        self.assertIn("| `meet` | start | #5 | 4 | 0 | #1 (4 old) |", lines)
        self.assertNotIn("stale", lines)

    def test_a_quote_with_line_breaks_is_joined_in_the_quote_list(self):
        quote = "Cassie walks\nfree."
        story = self.done_story(3, {1: "Cassie walks free."}, quote)
        record = self.record(story, keys=("meet",))

        lines = "\n".join(trial.objective_lines(types.SimpleNamespace(objective_record=record)))

        self.assertIn("- `meet`: Cassie walks free.", lines)

    def test_an_old_done_state_without_a_quote_shows_a_dash(self):
        story = [
            objective_entry(1, "Narration", None, keys=("meet",), state_map={"meet": {"state": "current", "narrations": 0, "started_at": 0}}),
            objective_entry(2, "Narration", None, keys=("meet",), state_map={"meet": {"state": "done"}}),
        ]
        record = self.record(story, keys=("meet",))

        lines = "\n".join(trial.objective_lines(types.SimpleNamespace(objective_record=record)))

        self.assertIn("| `meet` | start | #2 | 1 | 0 | - |", lines)
        self.assertNotIn("Quotes:", lines)


class ObjectivePackTests(unittest.TestCase):
    def setUp(self):
        self.conn = make_db()
        self.addCleanup(self.conn.close)
        create_game_2(self.conn)
        play_cycles(self.conn, 3)
        message_ids = [row["id"] for row in trial.rows(self.conn, "select id from messages where game_id = 2 order by id")]
        for message_id, objective in zip(
            message_ids, [("meet", 0), ("meet", 0), ("meet", 1), ("meet", 1), ("run", 0), ("run", 0), ("run", 1)]
        ):
            self.conn.execute(
                "update message_swipes set state = ? where message_id = ?",
                (
                    json.dumps(
                        {
                            "objectives": objectives_map(
                                ("meet", "run", "hide"), objective[0], objective[1]
                            )
                        }
                    ),
                    message_id,
                ),
            )
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        write_world_objectives(self.directory.name, "redmist_estate", ["meet", "run", "hide"])
        use_engine(self, fake_checkout(self.directory.name))

    def pack(self, folder):
        setup = trial.load_setup(write_setup(self.directory.name, cycles=3))
        folder.mkdir(parents=True)
        (folder / "setup.json").write_text(
            json.dumps(trial.setup_snapshot(self.conn, setup, 2)), encoding="utf-8"
        )
        trial.rebuild(self.conn, folder)
        return folder

    def objective_rows(self, pack):
        return {row["key"]: row for row in json.loads((pack / "objectives.json").read_text(encoding="utf-8"))["objectives"]}

    def test_export_writes_the_record_the_table_and_the_summary(self):
        pack = self.pack(Path(self.directory.name) / "trial-1")
        (pack / "objectives.json").unlink()

        trial.cmd_export(argparse.Namespace(pack=str(pack)))

        rows = self.objective_rows(pack)
        self.assertEqual(rows["meet"]["done_at"], rows["run"]["became_current"])
        self.assertEqual(rows["hide"]["became_current"], "not reached")
        report = (pack / "pack.md").read_text(encoding="utf-8")
        self.assertIn("## Objectives", report)
        self.assertIn("| `hide` | not reached | - | - | - | - |", report)
        summary = json.loads((pack / "summary.json").read_text(encoding="utf-8"))
        self.assertEqual(summary["objectives"]["not_reached"], ["hide"])
        compare = trial.compare_packs([pack], pack.parent / "compare.md").read_text(encoding="utf-8")
        self.assertIn("| Objectives done / not reached | 1 / 1 |", compare)
        self.assertIn("| Longest stretch with no Objective done (Messages) |", compare)

    def test_a_blind_pack_has_the_record_beside_the_blind_section(self):
        pack = self.pack(Path(self.directory.name) / "out/achiever/trial-1")
        (pack / "objectives.json").unlink()
        player_json = {
            "style": "achiever",
            "connection": {"provider": "P", "model": "m", "reasoning_effort": "none"},
            "budget_dollars": 0.5,
            "calls": 1,
            "spent": 0.0,
        }

        blind_playtest.write_blind_pack(pack, player_json)

        self.assertEqual(self.objective_rows(pack)["meet"]["narrations"], 2)
        report = (pack / "pack.md").read_text(encoding="utf-8")
        self.assertIn("## Objectives", report)
        self.assertIn("## Blind playtest", report)

    def test_a_pack_of_a_world_without_objectives_writes_no_record(self):
        (Path(self.directory.name) / "data/worlds/redmist_estate/objectives.json").unlink()

        pack = self.pack(Path(self.directory.name) / "trial-1")

        self.assertFalse((pack / "objectives.json").exists())
        self.assertNotIn("## Objectives", (pack / "pack.md").read_text(encoding="utf-8"))
        self.assertIsNone(json.loads((pack / "summary.json").read_text(encoding="utf-8"))["objectives"])


if __name__ == "__main__":
    unittest.main()
