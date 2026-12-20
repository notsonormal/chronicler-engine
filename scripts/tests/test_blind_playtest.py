"""Unit tests for scripts/blind_playtest.py: what the blind player is shown, what it can call,
the stops of a run and the pack that a run writes.

The DB is the real in-memory SQLite of ``test_trial.py``. The engine is a fake HTTP function
that renders the screen from that DB with the markup of the real templates and plays a Job
for each Action. The provider is a fake that records each payload, so no test reaches a model.
"""

from __future__ import annotations

import argparse
import contextlib
import copy
import inspect
import io
import json
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
SCRIPTS = HERE.parent
sys.path.insert(0, str(SCRIPTS))
sys.path.insert(0, str(SCRIPTS / "eval"))
sys.path.insert(0, str(HERE))

import blind_playtest  # noqa: E402
import case_builders  # noqa: E402
import trial  # noqa: E402
from provider import ProviderError  # noqa: E402
from test_trial import (  # noqa: E402
    CONTENT_FILTER_TEXT,
    FakeClock,
    add_call,
    insert_entry,
    make_db,
    probe_client,
    set_failure,
    write_setup,
)
from trial_context import TrialContext  # noqa: E402

CANARIES = {
    "secret": "CANARY-SECRET-OF-A-CARD",
    "lore": "CANARY-LORE-ENTRY",
    "trigger": "CANARY-TRIGGER-DIRECTION",
}
RAW_MARKER = "marker-in-data-raw-text"
OPTION_TEXT = "CANARY-OPTION-TEXT"
OPTION_RAW_TEXT = "CANARY-OPTION-RAW-TEXT"
WORLD_DESCRIPTION = "A dim hall of marble."

ALLOWED_AFTER_SETUP = {
    ("GET", "/screen"),
    ("GET", "/debug/is_busy"),
    ("POST", "/action/check"),
    ("POST", "/status/reset-busy"),
}
SCREEN_PATH = "/screen?parts=story-log,visual-sidebar,status-display"
SCREEN_PATH_WITH_OPTIONS = "/screen?parts=story-log,visual-sidebar,options-dock,status-display"
ACHIEVER_BRIEF = (
    "You play story games as an Achiever, in Bartle's sense. You want to get somewhere: solve "
    "what is going on, reach the next part, and come out on top.\n\n"
    "Type what you do or say next, as you would in a chat box."
)
OPENING_SCREEN = (
    "About this World\n\nA dim hall of marble.\n\n"
    "[The Front Gates]\nopening of bodyguard_intro\n\n"
    "Room image: The Front Gates\nCharacters here: Mara\n\n"
    "Status: Ready"
)
ACTIONS = ["look around", "ask the guard his name", "open the door", "say hello", "run", "wait", "sit down"]
GAME_ID = 2


def seed_canaries(conn):
    conn.execute(
        "update worlds set lorebook = ?, triggers = ?",
        (json.dumps({"entries": [CANARIES["lore"]]}), json.dumps([{"direction": CANARIES["trigger"]}])),
    )
    world_id = conn.execute("select id from worlds").fetchone()[0]
    conn.execute(
        """insert into characters (key, world_id, name, secrets, created_at, updated_at)
           values ('mara', ?, 'Mara', ?, '2026-10-31T00:00:00Z', '2026-10-31T00:00:00Z')""",
        (world_id, CANARIES["secret"]),
    )
    conn.commit()


def entry_html(entry, first):
    kind = trial.message_type_of(entry["message_type"]).lower()
    header = (
        '<span class="location-header">The Front Gates</span><span class="location-timestamp">- 10:00</span>'
        if first
        else '<span class="timestamp">10:00</span>'
    )
    return (
        f'<div class="log-entry {kind}" id="entry-{entry["id"]}" data-id="{entry["id"]}" '
        f'data-raw-text="{RAW_MARKER}"><div class="message-header"><div class="message-info">{header}</div>'
        f'<div class="message-actions"><button class="action-btn" hx-vals=\'{{"message": {entry["id"]}}}\' '
        f'title="{RAW_MARKER}">x</button></div></div><span class="text"><p>{entry["text"]}</p></span>'
        '<div class="swipe-controls"><span class="swipe-counter">1 / 1</span></div></div>'
    )


def default_options_dock_html():
    return (
        '<div class="options-strip">'
        '<div class="options-label"><span>Options — pick one, or type your own</span></div>'
        '<div class="option-item">'
        f'<button type="button" class="option-btn" data-raw-text="{OPTION_RAW_TEXT}">{OPTION_TEXT}</button>'
        "</div></div>"
    )


def options_dock_html(options=None, failure=None):
    if failure is not None:
        return (
            '<div class="options-notice" role="status">'
            f'<span class="options-notice-line">{failure}</span>'
            f'<details class="options-notice-details" data-keep="open"><summary>Details</summary><pre>{RAW_MARKER}</pre></details>'
            "</div>"
        )
    if options is None:
        return default_options_dock_html()
    if not options:
        return ""
    items = "".join(
        f'<div class="option-item"><button type="button" class="option-btn" data-raw-text="{raw}">{shown}</button></div>'
        for shown, raw in options
    )
    return (
        '<div class="options-strip">'
        '<div class="options-label"><span>Options — pick one, or type your own</span></div>'
        f"{items}</div>"
    )


def screen_html(conn, parts, drop_entries=False, dock_html=None):
    entries = trial.story_rows(conn, GAME_ID)
    log = (
        f'<details class="world-description" open><summary>About this World</summary>'
        f'<div class="world-description-text"><p>{WORLD_DESCRIPTION}</p></div></details>'
    )
    if not drop_entries:
        log += "".join(entry_html(found, index == 0) for index, found in enumerate(entries))
    rendered = {
        "story-log": log,
        "visual-sidebar": (
            '<div id="visual-sidebar" class="location-header-bar"><div class="image-container location-image">'
            '<img src="/img/gate.png" alt="The Front Gates" /></div></div>'
            '<div class="character-portrait-divider"></div><div class="character-portraits">'
            '<div class="image-container character-portrait"><img src="/img/mara.png" alt="Mara" />'
            '<div class="image-label" aria-hidden="true" title="Mara">Mara</div></div></div>'
        ),
        "options-dock": default_options_dock_html() if dock_html is None else dock_html,
        "status-display": '<span class="status ready" data-status="idle">Ready</span>',
    }
    return "".join(
        f'<template data-part="{name}">{rendered[name]}</template>' for name in parts.split("=")[1].split(",")
    )


def add_narrator_call(conn, action, narration):
    raw_request = json.dumps(
        {
            "model": "model",
            "max_tokens": 1000,
            "messages": [{"role": "system", "content": "rules"}, {"role": "user", "content": action}],
        }
    )
    raw_response = json.dumps(
        {
            "provider": "OpenCodeGo",
            "usage": {"prompt_tokens": 100, "completion_tokens": 50},
            "choices": [{"finish_reason": "stop"}],
        }
    )
    conn.execute(
        """insert into llm_messages (agent_name, backend_name, model_name, raw_request_json,
                                     raw_response_json, parsed_response, error_message, created_at, game_id)
           values ('narrator', 'OpenCodeGo', 'model', ?, ?, ?, null, '2026-10-31T00:00:00Z', ?)""",
        (raw_request, raw_response, narration, GAME_ID),
    )


class FakeEngine:
    """The probe server. One outcome in `outcomes` decides what each Action does; the default is a
    played Cycle. After the first `GET /screen` the player is playing, and any request outside the
    four routes of a blind run fails the test."""

    def __init__(self, conn, outcomes=(), busy_polls=1, docks=None):
        self.conn = conn
        self.outcomes = list(outcomes)
        self.busy_polls = busy_polls
        self.docks = list(docks) if docks is not None else None
        self.busy_left = 0
        self.requests = []
        self.playing = False
        self.actions = []
        self.resets = 0
        self.screens_without_entries = False
        self.screen_reads = 0

    def __call__(self, base, method, path, form=None, headers=None):
        self.requests.append((method, path, form))
        route = path.split("?")[0]
        if path.startswith("/screen"):
            self.playing = True
        if self.playing and (method, route) not in ALLOWED_AFTER_SETUP:
            raise AssertionError(f"the blind player's run called {method} {path}")
        if route == "/screen":
            dock_html = None
            if self.docks is not None:
                dock_html = self.docks[self.screen_reads] if self.screen_reads < len(self.docks) else ""
            self.screen_reads += 1
            return 200, screen_html(self.conn, path.split("?")[1], self.screens_without_entries, dock_html)
        if route == "/debug/is_busy":
            busy = self.busy_left > 0
            self.busy_left -= 1
            return 200, "true" if busy else "false"
        if route == "/status/reset-busy":
            self.busy_left = 0
            self.resets += 1
            set_failure(self.conn, None)
            return 200, "reset"
        if route == "/action/check":
            return self.play_action(form["command"])
        if path == "/games":
            from test_trial import create_game_2

            create_game_2(self.conn)
            self.conn.execute(
                "update games set options_always_on = ? where id = ?",
                (1 if form and form.get("options_always_on") == "true" else 0, GAME_ID),
            )
            self.conn.commit()
        return 200, ""

    def play_action(self, action):
        self.actions.append(action)
        outcome = self.outcomes.pop(0) if self.outcomes else "ok"
        if outcome == "preview":
            return 200, '<div class="preview">Text Check found an issue</div>'
        if outcome == "conflict":
            return 409, "busy"
        self.busy_left = self.busy_polls
        if outcome == "filtered":
            add_call(self.conn, "narrator", "content_filter", CONTENT_FILTER_TEXT, completion=0, game_id=GAME_ID)
            set_failure(self.conn, "filtered")
        elif outcome == "failed":
            add_call(self.conn, "narrator", "stop", "the narrator failed", completion=0, game_id=GAME_ID)
            set_failure(self.conn, "the narrator failed")
        else:
            number = len(trial.story_rows(self.conn, GAME_ID))
            narration = f"Narration {number}"
            insert_entry(self.conn, GAME_ID, "Input", action)
            insert_entry(self.conn, GAME_ID, "Narration", narration)
            add_narrator_call(self.conn, action, narration)
            add_call(self.conn, "quantifier", game_id=GAME_ID)
            if outcome == "event_failed":
                add_call(self.conn, "narrator", error="LLM API returned HTTP 429", completion=0, game_id=GAME_ID)
            if outcome == "new_game":
                self.conn.execute(
                    """insert into games (world_name, world_key, name, created_at, updated_at)
                       values ('Redmist', 'redmist_estate', 'Trial 3', '2026-10-31T00:00:02Z', '2026-10-31T00:00:02Z')"""
                )
        return 200, ""

    def paths(self):
        return [path for _, path, _ in self.requests]


def chat_response(text, finish="stop", cost=0.001):
    return {
        "choices": [{"finish_reason": finish, "message": {"content": text}}],
        "usage": {
            "prompt_tokens": 300,
            "completion_tokens": 20,
            "prompt_tokens_details": {"cached_tokens": 100},
            "completion_tokens_details": {"reasoning_tokens": 5},
            "opencode": {"list_cost": cost},
        },
    }


class FakeProvider:
    """`replies` is a list of texts, responses or exceptions, used in order; a call after the list
    gets the next action of `ACTIONS`, or a note for a note request."""

    def __init__(self, replies=(), cost=0.001):
        self.replies = list(replies)
        self.cost = cost
        self.payloads = []
        self.actions_given = 0

    def chat(self, payload, session=None):
        self.payloads.append(copy.deepcopy(payload))
        if self.replies:
            reply = self.replies.pop(0)
        elif payload["messages"][-1]["content"].endswith(blind_playtest.NOTE_REQUEST):
            reply = "fun: the story moved well"
        else:
            reply = ACTIONS[self.actions_given % len(ACTIONS)]
            self.actions_given += 1
        if isinstance(reply, Exception):
            raise reply
        if isinstance(reply, str):
            return chat_response(reply, cost=self.cost)
        return reply

    def action_payloads(self):
        return [
            payload
            for payload in self.payloads
            if not payload["messages"][-1]["content"].endswith(blind_playtest.NOTE_REQUEST)
        ]


CONNECTION = {
    "id": "player-go",
    "provider": "OpenCodeGo",
    "model": "deepseek-v4.1-flash",
    "reasoning_effort": "low",
}


class Run:
    """One blind run on the fakes, with the pieces a test looks at."""

    def __init__(self, test, outcomes=(), replies=(), cycles=3, budget=0.5, cost=0.001, style="achiever", docks=None, **changes):
        self.conn = make_db()
        test.addCleanup(self.conn.close)
        seed_canaries(self.conn)
        directory = tempfile.TemporaryDirectory()
        test.addCleanup(directory.cleanup)
        self.directory = Path(directory.name)
        self.engine = FakeEngine(self.conn, outcomes, docks=docks)
        self.provider = FakeProvider(replies, cost)
        setup_path = write_setup(self.directory, cycles=cycles, out=str(self.directory / "out"), **changes)
        self.setup = blind_playtest.load_blind_setup(setup_path, None)
        self.pack = self.directory / "pack"
        self.player = blind_playtest.Player(
            style,
            blind_playtest.load_style(style),
            CONNECTION,
            TrialContext(self.provider, budget),
            self.pack / "player_calls.jsonl",
            options_always_on=self.setup["options_always_on"],
        )
        with contextlib.redirect_stdout(io.StringIO()):
            self.run = blind_playtest.play_blind_trial(
                probe_client(self.engine),
                self.conn,
                self.setup,
                self.player,
                budget,
                self.pack,
                60,
                FakeClock().clock(),
            )

    def stop(self):
        return self.run["stop"]["reason"]

    def detail(self):
        return self.run["stop"]["detail"]

    def player_calls(self):
        text = (self.pack / "player_calls.jsonl").read_text(encoding="utf-8")
        return [json.loads(line) for line in text.splitlines()]

    def notes(self):
        return (self.pack / "notes.md").read_text(encoding="utf-8")


def user_content(payload):
    return payload["messages"][1]["content"]


class PayloadTests(unittest.TestCase):
    def test_each_payload_is_the_brief_the_rules_the_notes_and_the_screen_text_exactly(self):
        run = Run(self, replies=["look around", "ask the guard his name", "open the door"], cycles=3)

        payloads = run.provider.action_payloads()

        system = f"{ACHIEVER_BRIEF}\n\n{blind_playtest.PLAYER_RULES}"
        second = OPENING_SCREEN.replace("\n\nRoom image", "\n\nYou: look around\n\nNarration 1\n\nRoom image")
        third = second.replace("\n\nRoom image", "\n\nYou: ask the guard his name\n\nNarration 3\n\nRoom image")
        self.assertEqual(len(payloads), 3)
        for payload, screen in zip(payloads, (OPENING_SCREEN, second, third)):
            self.assertEqual(
                payload["messages"],
                [
                    {"role": "system", "content": system},
                    {"role": "user", "content": f"Your notes so far: none.\n\n{screen}"},
                ],
            )
            self.assertEqual(payload["model"], "deepseek-v4.1-flash")
            self.assertEqual(payload["reasoning_effort"], "low")

    def test_a_card_secret_a_lore_entry_a_trigger_and_an_option_never_reach_a_payload(self):
        run = Run(self, cycles=3)

        self.assert_no_canary(run.provider.payloads)

    def assert_no_canary(self, payloads, extra=()):
        sent = json.dumps(payloads)
        for canary in (*CANARIES.values(), OPTION_TEXT, OPTION_RAW_TEXT, RAW_MARKER, *extra):
            self.assertNotIn(canary, sent)

    def test_the_canary_check_fails_when_a_canary_is_added_to_a_payload(self):
        run = Run(self, cycles=2)
        tainted = copy.deepcopy(run.provider.payloads)
        tainted[0]["messages"][1]["content"] += f"\n{CANARIES['secret']}"

        with self.assertRaises(AssertionError):
            self.assert_no_canary(tainted)

    def test_the_screen_asked_for_holds_no_options_part(self):
        run = Run(self, cycles=2)

        screens = [path for path in run.engine.paths() if path.startswith("/screen")]

        self.assertEqual(set(screens), {SCREEN_PATH})
        self.assertNotIn("options-dock", SCREEN_PATH)

    def test_a_note_every_five_cycles_and_one_at_the_end_go_to_the_notes_and_back_to_the_player(self):
        run = Run(self, cycles=6)

        self.assertEqual(
            run.notes(),
            "# Playtester notes: achiever, Game 2\n\n"
            "- Cycle 5 [fun]: the story moved well\n"
            "- End, after Cycle 6 [fun]: the story moved well\n",
        )
        sixth_action = run.provider.action_payloads()[-1]
        self.assertTrue(
            user_content(sixth_action).startswith(
                "Your notes so far:\n- Cycle 5 [fun] the story moved well\n\n"
            )
        )
        note_payloads = [p for p in run.provider.payloads if p not in run.provider.action_payloads()]
        self.assertEqual(len(note_payloads), 2)
        for payload in note_payloads:
            self.assertTrue(user_content(payload).endswith(f"\n\n{blind_playtest.NOTE_REQUEST}"))

    def test_a_note_never_reaches_the_game(self):
        run = Run(self, cycles=6)

        sent_forms = [form for _, _, form in run.engine.requests if form is not None and "command" in form]

        self.assertEqual([form["command"] for form in sent_forms], ACTIONS[:6])
        self.assertNotIn("the story moved well", json.dumps(run.engine.requests))

    def test_the_notes_are_tagged_and_an_untagged_note_is_asked_for_again(self):
        run = Run(self, cycles=1, replies=["look around", "it was fine", "lost: I did not know where to go"])

        self.assertIn("- End, after Cycle 1 [lost]: I did not know where to go", run.notes())
        self.assertEqual(
            [(c["kind"], c["attempt"], c["refused"] is None) for c in run.player_calls()],
            [("action", 1, True), ("note", 1, False), ("note", 2, True)],
        )


class WhitelistTests(unittest.TestCase):
    def test_a_run_calls_only_the_four_routes_of_a_blind_player_after_the_setup(self):
        run = Run(self, cycles=3)

        after_setup = run.engine.requests[run.engine.paths().index(SCREEN_PATH) :]

        self.assertEqual({(method, path.split("?")[0]) for method, path, _ in after_setup}, ALLOWED_AFTER_SETUP - {("POST", "/status/reset-busy")})
        self.assertEqual(run.stop(), "budget")

    def test_the_player_holds_no_database_connection_and_takes_text_only(self):
        for method in (blind_playtest.Player.__init__, blind_playtest.Player.ask, blind_playtest.Player.next_action):
            names = list(inspect.signature(method).parameters)
            self.assertNotIn("conn", names)
            self.assertNotIn("client", names)
        self.assertEqual(
            list(inspect.signature(blind_playtest.Player.next_action).parameters),
            ["self", "cycle", "notes", "screen", "option_count"],
        )

    def test_a_blind_run_keeps_options_off_in_the_new_game(self):
        run = Run(self, cycles=1)

        create = next(form for method, path, form in run.engine.requests if path == "/games")

        self.assertNotIn("options_always_on", create)
        self.assertFalse(trial.rows(run.conn, "select options_always_on from games where id = 2")[0]["options_always_on"])


class SlashTests(unittest.TestCase):
    def test_an_action_that_starts_with_a_slash_is_never_sent_and_the_player_is_asked_once_more(self):
        run = Run(self, cycles=2, replies=["/impersonate", "look around", "  /guide go left", "wait"])

        self.assertEqual(run.engine.actions, ["look around", "wait"])

    def test_two_slash_answers_in_a_row_stop_the_run_with_its_pack(self):
        run = Run(self, cycles=3, replies=["look around", "/guide go left", "/impersonate"])

        self.assertEqual(run.engine.actions, ["look around"])
        self.assertEqual(run.stop(), "failed")
        self.assertIn("failed 2 times in a row", run.detail())
        self.assertIn("starts with a slash", run.detail())
        self.assertEqual(run.run["cycles_played"], 1)
        self.assertTrue((run.pack / "pack.md").is_file())

    def test_the_second_ask_sends_the_same_payload(self):
        run = Run(self, cycles=1, replies=["/guide", "look around"])

        first, second = run.provider.payloads[:2]

        self.assertEqual(first, second)
        self.assertEqual(run.engine.actions, ["look around"])

    def test_an_empty_answer_is_never_sent_as_an_action(self):
        run = Run(self, cycles=2, replies=["   ", "", "look around"])

        self.assertEqual(run.engine.actions, [])
        self.assertEqual(run.stop(), "failed")
        self.assertIn("the answer is empty", run.detail())


class StopTests(unittest.TestCase):
    def test_a_job_that_failed_stops_the_run_and_the_failure_is_in_the_record(self):
        run = Run(self, cycles=3, outcomes=["ok", "failed"])

        self.assertEqual(run.stop(), "failed")
        self.assertEqual(run.run["cycles_played"], 1)
        self.assertEqual(run.run["stop"]["game_failure"], "the narrator failed")
        self.assertIn("saved no Input", run.detail())
        self.assertEqual(run.engine.resets, 0)

    def test_a_failed_engine_call_in_a_played_cycle_stops_the_run_and_names_the_call(self):
        run = Run(self, cycles=3, outcomes=["ok", "event_failed", "ok"])

        self.assertEqual(run.stop(), "failed")
        self.assertEqual(run.run["cycles_played"], 2)
        self.assertEqual(len(run.engine.actions), 2, "no Action is sent after the failed call")
        self.assertIn("of Cycle 2 failed: LLM API returned HTTP 429", run.detail())
        self.assertIn("run it again", run.detail())

    def test_a_filtered_story_answer_clears_the_failure_and_sends_the_same_action_again(self):
        run = Run(self, cycles=2, outcomes=["filtered", "ok", "ok"])

        self.assertEqual(run.engine.actions, ["look around", "look around", "ask the guard his name"])
        self.assertEqual(run.engine.resets, 1)
        self.assertEqual(run.run["restarts"], [{"cycle": 0, "finish_reason": "content_filter"}])
        self.assertEqual(run.stop(), "budget")
        self.assertEqual(len(run.provider.action_payloads()), 2, "the player is not asked again for the same Action")

    def test_filtered_answers_past_the_restart_limit_stop_the_run(self):
        run = Run(self, cycles=2, outcomes=["filtered", "filtered"], restart_limit=1)

        self.assertEqual(run.stop(), "restart_limit")

    def test_a_409_on_the_action_stops_the_run_as_a_game_change(self):
        run = Run(self, cycles=3, outcomes=["conflict"])

        self.assertEqual(run.stop(), "game_changed")
        self.assertIn("409", run.detail())
        self.assertTrue((run.pack / "run.json").is_file())

    def test_a_game_that_the_run_did_not_make_stops_it_before_the_next_screen(self):
        run = Run(self, cycles=3, outcomes=["new_game"])

        self.assertEqual(run.stop(), "game_changed")
        self.assertIn("newest Game of the database is 3", run.detail())

    def test_a_preview_answer_stops_the_run_and_names_the_text_check_setting(self):
        run = Run(self, cycles=3, outcomes=["preview"])

        self.assertEqual(run.stop(), "failed")
        self.assertIn("Text Check", run.detail())
        self.assertEqual(run.run["cycles_played"], 0)

    def test_a_screen_that_shows_fewer_messages_than_the_story_stops_the_run(self):
        conn_run = self.run_with_blank_log()

        self.assertEqual(conn_run.stop(), "failed")
        self.assertIn("shows 0 Messages and the story holds 1", conn_run.detail())
        self.assertEqual(conn_run.provider.payloads, [])

    def run_with_blank_log(self):
        original = FakeEngine.__init__

        def blank(engine, *args, **kwargs):
            original(engine, *args, **kwargs)
            engine.screens_without_entries = True

        FakeEngine.__init__ = blank
        try:
            return Run(self, cycles=2)
        finally:
            FakeEngine.__init__ = original

    def test_the_engine_token_limit_stops_the_run_with_the_reason_of_the_trial_script(self):
        run = Run(self, cycles=5, token_limit=400)

        self.assertEqual(run.stop(), "token_limit")
        self.assertTrue(run.run["stopped_by_limit"])
        self.assertEqual(run.run["cycles_played"], 2)

    def test_a_job_that_does_not_end_stops_the_run_at_the_timeout(self):
        conn = make_db()
        self.addCleanup(conn.close)
        engine = FakeEngine(conn, busy_polls=10_000)
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        setup = blind_playtest.load_blind_setup(write_setup(directory.name, cycles=2, out=str(Path(directory.name) / "out")), None)
        player = blind_playtest.Player(
            "explorer",
            blind_playtest.load_style("explorer"),
            CONNECTION,
            TrialContext(FakeProvider(), 0.5),
            Path(directory.name) / "pack" / "player_calls.jsonl",
        )

        with contextlib.redirect_stdout(io.StringIO()):
            run = blind_playtest.play_blind_trial(
                probe_client(engine), conn, setup, player, 0.5, Path(directory.name) / "pack", 20, FakeClock().clock()
            )

        self.assertEqual(run["stop"]["reason"], "timeout")
        self.assertGreaterEqual(engine.resets, 1)


class PlayerFailureTests(unittest.TestCase):
    def test_a_cut_off_answer_is_asked_for_again_once(self):
        run = Run(self, cycles=1, replies=[chat_response("look ar", finish="length"), "look around"])

        self.assertEqual(run.engine.actions, ["look around"])
        calls = run.player_calls()
        self.assertEqual(calls[0]["refused"], "the answer was cut off at max_tokens")
        self.assertIsNone(calls[1]["refused"])

    def test_two_cut_off_answers_in_a_row_stop_the_run(self):
        run = Run(self, cycles=2, replies=[chat_response("lo", finish="length"), chat_response("lo", finish="length")])

        self.assertEqual(run.engine.actions, [])
        self.assertEqual(run.stop(), "failed")
        self.assertIn("cut off", run.detail())

    def test_a_failed_provider_call_is_tried_again_once_and_then_stops_the_run(self):
        run = Run(self, cycles=2, replies=[ProviderError("HTTP 500: down"), ProviderError("HTTP 500: down")])

        self.assertEqual(run.stop(), "failed")
        self.assertIn("HTTP 500: down", run.detail())
        self.assertEqual(run.engine.actions, [])

    def test_a_provider_failure_that_one_retry_clears_does_not_stop_the_run(self):
        run = Run(self, cycles=1, replies=[ProviderError("HTTP 500: down"), "look around"])

        self.assertEqual(run.stop(), "budget")
        self.assertIn("HTTP 500: down", run.player_calls()[0]["error"])

    def test_a_spent_dollar_budget_stops_the_run_and_the_pack_is_still_written(self):
        run = Run(self, cycles=5, budget=0.5, cost=0.3)

        self.assertEqual(run.stop(), "failed")
        self.assertIn("the budget is spent", run.detail())
        self.assertEqual(run.run["cycles_played"], 2)
        for name in ("run.json", "story.json", "pack.md", "player.json", "notes.md"):
            self.assertTrue((run.pack / name).is_file(), name)
        self.assertIn("no final note", run.notes())
        self.assertAlmostEqual(json.loads((run.pack / "player.json").read_text())["spent"], 0.6)

    def test_a_failed_final_note_leaves_the_stop_of_a_finished_run_as_it_was(self):
        run = Run(self, cycles=1, replies=["look around", "no tag", "still no tag"])

        self.assertEqual(run.stop(), "budget")
        self.assertIn("- End: no final note, because", run.notes())


class StyleTests(unittest.TestCase):
    def test_the_four_styles_are_the_bartle_types_with_the_brief_of_the_decision(self):
        tail = "\n\nType what you do or say next, as you would in a chat box."

        self.assertEqual(blind_playtest.style_names(), ["achiever", "explorer", "killer", "socialiser"])
        self.assertEqual(blind_playtest.load_style("achiever"), ACHIEVER_BRIEF)
        self.assertEqual(
            blind_playtest.load_style("explorer"),
            "You play story games as an Explorer, in Bartle's sense. You want to see what is there: "
            "new places, how things work, what lies behind each door." + tail,
        )
        self.assertEqual(
            blind_playtest.load_style("socialiser"),
            "You play story games as a Socialiser, in Bartle's sense. Here the people are the story's "
            "characters. You want to know them, talk with them and spend time with them." + tail,
        )
        self.assertEqual(
            blind_playtest.load_style("killer"),
            "You play story games as a Killer, in Bartle's sense. Here there are no other players, so "
            "you act on the world and its characters. You want your actions to have an effect: you push, "
            "provoke and do what the story does not expect. You stay inside the story's world." + tail,
        )

    def test_an_unknown_style_is_refused_and_names_the_known_ones(self):
        with self.assertRaisesRegex(blind_playtest.BlindError, "`active` is unknown.*achiever, explorer, killer, socialiser"):
            blind_playtest.load_style("active")

    def test_a_style_name_cannot_walk_out_of_the_styles_folder(self):
        with self.assertRaises(blind_playtest.BlindError):
            blind_playtest.load_style("../blind_playtest")


class SetupRefusalTests(unittest.TestCase):
    def load(self, **changes):
        with tempfile.TemporaryDirectory() as directory:
            return blind_playtest.load_blind_setup(write_setup(directory, **changes), None)

    def test_a_setup_that_asks_for_options_gets_them_on(self):
        self.assertIs(self.load(options_always_on=True)["options_always_on"], True)

    def test_a_setup_with_more_than_one_repeat_is_refused(self):
        with self.assertRaisesRegex(blind_playtest.BlindError, "one Game"):
            self.load(repeats=2)

    def test_a_setup_that_leaves_options_to_its_world_gets_them_off(self):
        self.assertIs(self.load()["options_always_on"], False)


class OptionsTests(unittest.TestCase):
    def test_a_run_with_options_on_asks_for_options_dock_and_sets_options_always_on(self):
        run = Run(self, cycles=1, options_always_on=True)

        create = next(form for _, path, form in run.engine.requests if path == "/games")
        screens = [path for path in run.engine.paths() if path.startswith("/screen")]

        self.assertEqual(create["options_always_on"], "true")
        self.assertTrue(trial.rows(run.conn, "select options_always_on from games where id = 2")[0]["options_always_on"])
        self.assertEqual(set(screens), {SCREEN_PATH_WITH_OPTIONS})

    def test_player_sees_shown_text_and_pick_sends_raw_text_without_leaking_canaries(self):
        docks = [
            "",
            options_dock_html([(OPTION_TEXT, OPTION_RAW_TEXT), ("Walk north", "/walk north")]),
            "",
        ]
        run = Run(self, cycles=2, replies=["look around", "Option 1"], options_always_on=True, docks=docks)

        payloads = run.provider.action_payloads()
        self.assertIn(blind_playtest.OPTIONS_RULE, payloads[0]["messages"][0]["content"])
        self.assertNotIn(OPTION_TEXT, json.dumps(payloads[0]))
        self.assertIn(f"Options — pick one, or type your own\n1. {OPTION_TEXT}\n2. Walk north", user_content(payloads[1]))
        for secret in (*CANARIES.values(), RAW_MARKER):
            self.assertNotIn(secret, json.dumps(run.provider.payloads))
        self.assertNotIn(OPTION_RAW_TEXT, json.dumps(payloads[1]))
        self.assertEqual(run.engine.actions, ["look around", OPTION_RAW_TEXT])

    def test_a_picked_option_whose_raw_text_starts_with_a_slash_is_sent_and_a_typed_slash_is_refused(self):
        docks = [
            options_dock_html([("Use slash option", "/custom command")]),
            "",
        ]
        run = Run(
            self,
            cycles=2,
            replies=["Option 1", "/typed command", "look around"],
            options_always_on=True,
            docks=docks,
        )

        self.assertEqual(run.engine.actions, ["/custom command", "look around"])
        self.assertEqual(run.player_calls()[1]["refused"], "the Action starts with a slash, so the engine would read it as a command")

    def test_an_out_of_range_option_number_is_refused_and_asked_again_once(self):
        docks = [
            options_dock_html([(OPTION_TEXT, OPTION_RAW_TEXT)]),
            "",
        ]
        run = Run(self, cycles=1, replies=["Option 2", "Option 1"], options_always_on=True, docks=docks)

        self.assertEqual(run.engine.actions, [OPTION_RAW_TEXT])
        self.assertEqual(run.provider.action_payloads()[0], run.provider.action_payloads()[1])
        calls = run.player_calls()
        self.assertEqual(calls[0]["refused"], "there is no Option 2; the Options are 1 to 1")
        self.assertIsNone(calls[1]["refused"])

    def test_two_invalid_option_numbers_stop_the_run(self):
        docks = [options_dock_html([(OPTION_TEXT, OPTION_RAW_TEXT)])]
        run = Run(self, cycles=2, replies=["Option 3", "Option 0"], options_always_on=True, docks=docks)

        self.assertEqual(run.stop(), "failed")
        self.assertIn("there is no Option 0", run.detail())
        self.assertEqual(run.engine.actions, [])

    def test_an_options_failure_shows_its_line_lets_player_type_and_records_the_failure(self):
        docks = [
            options_dock_html(failure="Options generation failed"),
            options_dock_html([(OPTION_TEXT, OPTION_RAW_TEXT)]),
            "",
        ]
        run = Run(self, cycles=2, replies=["Option 1", "look around", "Option 1"], options_always_on=True, docks=docks)

        self.assertIn("Options generation failed", user_content(run.provider.action_payloads()[0]))
        self.assertNotIn(RAW_MARKER, json.dumps(run.provider.payloads))
        self.assertEqual(run.player_calls()[0]["refused"], "there are no Options to pick from")
        self.assertEqual(run.engine.actions, ["look around", OPTION_RAW_TEXT])

        recorded = json.loads((run.pack / "options.json").read_text(encoding="utf-8"))
        self.assertEqual(
            recorded,
            [
                {"cycle": 1, "options": [], "failure": "Options generation failed", "picked": None},
                {
                    "cycle": 2,
                    "options": [{"number": 1, "text": OPTION_TEXT, "raw_text": OPTION_RAW_TEXT}],
                    "failure": None,
                    "picked": 1,
                },
            ],
        )

    def test_the_pack_and_report_record_options_picks(self):
        docks = [
            "",
            options_dock_html([(OPTION_TEXT, OPTION_RAW_TEXT), ("Second", "Raw second")]),
            options_dock_html([("Third", "Raw third")]),
            "",
        ]
        run = Run(
            self,
            cycles=3,
            replies=["look around", "Option 2", "ask the guard"],
            options_always_on=True,
            docks=docks,
        )

        player_json = json.loads((run.pack / "player.json").read_text(encoding="utf-8"))
        report = (run.pack / "pack.md").read_text(encoding="utf-8")
        self.assertTrue(player_json["options_always_on"])
        self.assertEqual(player_json["actions"], 3)
        self.assertEqual(player_json["picked_options"], 1)
        self.assertIn("Options were on, and the player picked an Option for 1 of 3 Actions.", report)

        with contextlib.redirect_stdout(io.StringIO()):
            blind_playtest.cmd_export(argparse.Namespace(pack=str(run.pack)))
        self.assertIn(
            "Options were on, and the player picked an Option for 1 of 3 Actions.",
            (run.pack / "pack.md").read_text(encoding="utf-8"),
        )


class CommandTests(unittest.TestCase):
    def arguments(self, directory, **changes):
        db_path = Path(directory) / "probe.db"
        db_path.write_bytes(b"")
        values = dict(
            setup=str(write_setup(directory, cycles=2, out=str(Path(directory) / "out"))),
            style="achiever",
            base="http://probe",
            db=str(db_path),
            cycles=None,
            player_connection="player-go",
            budget=0.5,
            timeout=60,
        )
        values.update(changes)
        return argparse.Namespace(**values)

    def run_command(self, arguments, conn, engine, provider):
        def provider_factory(session):
            provider.session = session
            return provider

        with contextlib.redirect_stdout(io.StringIO()):
            return blind_playtest.cmd_run(
                arguments,
                transport=engine,
                connect=lambda path: conn,
                clock=FakeClock().clock(),
                connection_loader=lambda connection_id: CONNECTION,
                provider_factory=provider_factory,
            )

    def test_an_unknown_style_is_refused_before_any_request(self):
        with tempfile.TemporaryDirectory() as directory:
            conn = make_db()
            engine = FakeEngine(conn)

            with self.assertRaisesRegex(blind_playtest.BlindError, "unknown"):
                self.run_command(self.arguments(directory, style="chaotic"), conn, engine, FakeProvider())

            self.assertEqual(engine.requests, [])
            self.assertFalse((Path(directory) / "out").exists())

    def test_a_run_writes_its_pack_under_the_style_and_one_session_for_the_player(self):
        with tempfile.TemporaryDirectory() as directory:
            conn = make_db()
            provider = FakeProvider()

            run = self.run_command(self.arguments(directory), conn, FakeEngine(conn), provider)

            pack = Path(directory) / "out/achiever/trial-1"
            names = sorted(path.name for path in pack.iterdir() if path.is_file())
            for name in ("calls.jsonl", "notes.md", "pack.md", "player.json", "player_calls.jsonl", "run.json", "setup.json", "story.json", "summary.json"):
                self.assertIn(name, names)
            self.assertEqual(run["game_id"], 2)
            self.assertTrue(provider.session.startswith("blind-achiever-"))
            player_json = json.loads((pack / "player.json").read_text(encoding="utf-8"))
            self.assertEqual(player_json["style"], "achiever")
            self.assertEqual(player_json["brief"], ACHIEVER_BRIEF)
            self.assertEqual(player_json["connection"], CONNECTION)
            self.assertEqual(player_json["calls"], 3)
            self.assertEqual(player_json["budget_dollars"], 0.5)

    def test_an_existing_pack_is_refused_before_any_request(self):
        with tempfile.TemporaryDirectory() as directory:
            existing = Path(directory) / "out/achiever/trial-1"
            existing.mkdir(parents=True)
            conn = make_db()
            engine = FakeEngine(conn)

            with self.assertRaisesRegex(trial.TrialError, "already exists"):
                self.run_command(self.arguments(directory), conn, engine, FakeProvider())

            self.assertEqual(engine.requests, [])

    def test_two_runs_of_two_styles_write_two_packs_that_each_name_their_own_game(self):
        with tempfile.TemporaryDirectory() as directory:
            for style in ("achiever", "killer"):
                conn = make_db()
                self.run_command(self.arguments(directory, style=style), conn, FakeEngine(conn), FakeProvider())

            runs = [
                json.loads((Path(directory) / f"out/{style}/trial-1/run.json").read_text(encoding="utf-8"))
                for style in ("achiever", "killer")
            ]
            stories = [
                json.loads((Path(directory) / f"out/{style}/trial-1/story.json").read_text(encoding="utf-8"))
                for style in ("achiever", "killer")
            ]
            self.assertTrue(all(run["game_id"] == 2 for run in runs))
            self.assertEqual([len(story) for story in stories], [5, 5])


class PackTests(unittest.TestCase):
    def setUp(self):
        self.run = Run(self, cycles=3)
        self.pack = self.run.pack

    def test_the_pack_loads_exports_and_compares_as_a_trial_pack(self):
        data = trial.load_pack(self.pack)
        trial.export_pack(self.pack)
        compare = trial.compare_packs([self.pack, self.pack], self.run.directory / "compare.md")

        self.assertEqual(data.run["game_id"], 2)
        self.assertEqual(data.run["cycles_played"], 3)
        self.assertEqual({call["kind"] for call in data.calls}, {"narration", "quantifier"})
        self.assertIn("| Cycles played | 3 | 3 |", compare.read_text(encoding="utf-8"))

    def test_the_pack_builds_cases_for_the_judges(self):
        data = trial.load_pack(self.pack)

        cases = case_builders.pack_cases(data, ("narration",), points=None, personas=self.run.directory)

        self.assertEqual(len(cases), 3)
        self.assertEqual(
            [case["input"] for case in cases if "input" in case] or [c["item"]["input"] for c in cases],
            ["look around", "ask the guard his name", "open the door"],
        )

    def test_the_player_calls_stay_out_of_the_engine_calls(self):
        calls = [json.loads(line) for line in (self.pack / "calls.jsonl").read_text(encoding="utf-8").splitlines()]
        player_calls = self.run.player_calls()

        self.assertEqual({call["agent_name"] for call in calls}, {"narrator", "quantifier"})
        self.assertEqual(len(player_calls), 4, "three Actions and the final note")
        self.assertEqual({call["kind"] for call in player_calls}, {"action", "note"})
        self.assertEqual(player_calls[0]["tokens"], {"prompt": 300, "completion": 20, "cached": 100, "reasoning": 5})
        self.assertEqual(player_calls[0]["cost"], 0.001)

    def test_the_pack_says_that_its_waits_hold_the_players_time(self):
        report = (self.pack / "pack.md").read_text(encoding="utf-8")

        self.assertIn("## Blind playtest", report)
        self.assertIn("Play style: `achiever`", report)
        self.assertIn("holds the time of the player's own call", report)
        self.assertIn("never picked an Option", report)

    def test_the_blind_export_keeps_the_section_that_the_trial_export_drops(self):
        trial.export_pack(self.pack)
        self.assertNotIn("## Blind playtest", (self.pack / "pack.md").read_text(encoding="utf-8"))

        with contextlib.redirect_stdout(io.StringIO()):
            blind_playtest.cmd_export(argparse.Namespace(pack=str(self.pack)))

        self.assertIn("## Blind playtest", (self.pack / "pack.md").read_text(encoding="utf-8"))

    def test_a_pack_whose_client_died_rebuilds_without_touching_the_players_files(self):
        before = {name: (self.pack / name).read_bytes() for name in ("player.json", "player_calls.jsonl", "notes.md")}

        trial.rebuild(self.run.conn, self.pack)

        for name, content in before.items():
            self.assertEqual((self.pack / name).read_bytes(), content, name)
        self.assertEqual(json.loads((self.pack / "run.json").read_text(encoding="utf-8"))["stop"]["reason"], "client_died")

    def test_the_story_holds_one_game_and_the_run_names_it(self):
        story = json.loads((self.pack / "story.json").read_text(encoding="utf-8"))
        setup = json.loads((self.pack / "setup.json").read_text(encoding="utf-8"))

        self.assertEqual(self.run.run["game_id"], setup["game_id"])
        self.assertEqual(len(story), 7)
        self.assertEqual([entry["message_type"] for entry in story].count('"Input"'), 3)


if __name__ == "__main__":
    unittest.main()
