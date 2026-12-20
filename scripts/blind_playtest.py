"""Play a Game blind, as one play style, and write a normal trial pack.

Autoplay is not a fair player: its Impersonate call runs inside the engine and reads the
prompt material of the narrator. A blind player reads only the screen text that a person
reads on the Game tab (``scripts/screen_text.py``) and answers as a person would.
A setup leaves Options off by default, or sets ``options_always_on`` to true. With Options
on, the screen includes the numbered Options (or an Options failure line), and the player
may pick one by number (for example ``Option 2``) or type an Action of its own; the
harness sends a picked Option's ``data-raw-text``, as a click does. It never calls a route
besides ``GET /screen``, ``GET /debug/is_busy``, ``POST /action/check`` and
``POST /status/reset-busy``, and it never reads the database. The harness reads the
database to copy the calls, to check that the screen and the story agree, and to stop when
a Game it did not make appears.

    python scripts/blind_playtest.py run scripts/trial_setups/pk_girl.json --style achiever \\
        --base http://127.0.0.1:3001 --db db/chronicler_3001.db --cycles 3 \\
        --player-connection opencode-go-deepseek-v4.1-flash --budget 0.5
    python scripts/blind_playtest.py export <out>/achiever/trial-1

The style is one of the four Bartle types of ``scripts/blind_styles/``. A run needs its own
probe server and database, because ``GET /screen`` reads the active Game of the engine.
The pack is a trial pack of ``scripts/trial.py``, in ``<out>/<style>/trial-1/``, with
``player.json`` (the style, its brief, the Connection, Options setting and the cost),
``player_calls.jsonl`` (each call of the player, with its payload), ``notes.md`` (the
playtester notes of the player) and, when Options are on, ``options.json`` (each Cycle's
Options, failure line and pick). ``trial.py export``, ``compare`` and ``rebuild`` read the
pack. ``blind_playtest.py export`` writes ``pack.md`` as ``trial.py export`` does, and adds
the section that names the style and the player's cost. ``docs/diataxis/reference/trials.md``
describes trials and blind playtests.

Every 5 Cycles, and once at the end, the player writes a short note tagged ``lost``,
``forced`` or ``fun``. The notes go to ``notes.md`` by Cycle, and the player sees its own
notes in each later call. Nothing reaches the Game or the screen.

An answer that is cut off, empty, or starts with ``/`` is asked for once more, and then the
run stops with its pack. The stop reasons are those of ``trial.py``. A spent dollar budget,
a failing provider and a refused Action stop the run as ``failed``, with the reason in the
detail of ``run.json``. So does an engine call that fails in a Cycle whose Narration was
saved: the call can lose an event or a change of state, and the blind player has no request
that brings it back.
"""

from __future__ import annotations

import argparse
import contextlib
import json
import re
import sqlite3
import sys
import time
from pathlib import Path
from typing import NamedTuple

SCRIPTS = Path(__file__).resolve().parent
sys.path.insert(0, str(SCRIPTS))
sys.path.append(str(SCRIPTS / "eval"))

import screen_text  # noqa: E402
import trial  # noqa: E402
from errors import EvalError, TrialStop  # noqa: E402
from loop import load_connection  # noqa: E402
from provider import OpenCodeGo, ProviderError, chat_payload, is_cut_off, read_key  # noqa: E402
from trial import RunInterrupted, Stop, TrialError, TrialRequest  # noqa: E402
from trial_context import TrialContext  # noqa: E402

STYLES_DIR = SCRIPTS / "blind_styles"
DEFAULT_PLAYER_CONNECTION = "opencode-go-deepseek-v4.1-flash"
DEFAULT_PLAYER_BUDGET = 0.5
DEFAULT_TURN_TIMEOUT = 900
PLAYER_MAX_TOKENS = 2000
ASK_ATTEMPTS = 2
NOTE_EVERY = 5
NOTE_TAGS = ("lost", "forced", "fun")
# `STORY_WINDOW_LIMIT` of `src/application/games/view_query.rs`: the story log shows no more.
MAX_SCREEN_MESSAGES = 50

ACTION_PATH = "/action/check"

PLAYER_RULES = (
    "You are the player of an interactive story. The screen below shows what a person sees on "
    "the Game tab: the story so far, the Room image and the Characters shown. You know nothing "
    "about the story beyond it. Answer with your next Action only: the words you would type, "
    "with no quotation marks around them, no label and no explanation. Do not start it with "
    "a slash."
)
OPTIONS_RULE = (
    "When numbered Options are shown, you may either pick one by answering with Option and its "
    "number only (for example, Option 2), or type an Action of your own."
)
OPTION_PICK_PATTERN = re.compile(r"^\s*Option\s+#?(-?\d+)\s*[.!]?\s*$", re.IGNORECASE)
NOTE_REQUEST = (
    "Do not type an Action this time. Write a short playtester note about the story so far, "
    "in one line, and start it with one of these words and a colon. lost: you did not know "
    "what to do or what was going on. forced: the story pushed you where you did not choose "
    "to go. fun: something worked and you enjoyed it. Write the note only."
)
NOTE_PATTERN = re.compile(r"^\s*(lost|forced|fun)\s*:\s*(\S.*)$", re.IGNORECASE | re.DOTALL)


class BlindError(TrialError):
    pass


class Refusal(Exception):
    """An answer of the player that the harness will not use."""


class ActionChoice(NamedTuple):
    action: str | None
    picked: int | None


class Note(NamedTuple):
    cycle: int
    tag: str
    text: str
    final: bool = False


def screen_path(options_always_on=False):
    parts = screen_text.SCREEN_PARTS_WITH_OPTIONS if options_always_on else screen_text.SCREEN_PARTS_READ
    return "/screen?parts=" + ",".join(parts)


def player_rules(options_always_on=False):
    return f"{PLAYER_RULES} {OPTIONS_RULE}" if options_always_on else PLAYER_RULES


def style_names(styles_dir=STYLES_DIR):
    return sorted(path.stem for path in Path(styles_dir).glob("*.md"))


def load_style(name, styles_dir=STYLES_DIR):
    path = Path(styles_dir) / f"{name}.md"
    if name not in style_names(styles_dir):
        raise BlindError(
            f"the play style `{name}` is unknown; the styles are {', '.join(style_names(styles_dir))}"
        )
    return path.read_text(encoding="utf-8").strip()


def notes_block(notes):
    if not notes:
        return "Your notes so far: none."
    lines = (f"- Cycle {note.cycle} [{note.tag}] {note.text}" for note in notes)
    return "Your notes so far:\n" + "\n".join(lines)


def player_messages(brief, notes, screen, options_always_on=False):
    return [
        {"role": "system", "content": f"{brief}\n\n{player_rules(options_always_on)}"},
        {"role": "user", "content": f"{notes_block(notes)}\n\n{screen}"},
    ]


def note_messages(brief, notes, screen, options_always_on=False):
    messages = player_messages(brief, notes, screen, options_always_on)
    messages[1]["content"] += f"\n\n{NOTE_REQUEST}"
    return messages


def accept_action(text):
    action = text.strip()
    if not action:
        raise Refusal("the answer is empty")
    if action.startswith("/"):
        raise Refusal("the Action starts with a slash, so the engine would read it as a command")
    return action


def accept_action_or_option(text, option_count):
    stripped = text.strip()
    found = OPTION_PICK_PATTERN.match(stripped)
    if found is not None:
        number = int(found.group(1))
        if 1 <= number <= option_count:
            return ActionChoice(None, number)
        if option_count == 0:
            raise Refusal("there are no Options to pick from")
        raise Refusal(f"there is no Option {number}; the Options are 1 to {option_count}")
    return ActionChoice(accept_action(stripped), None)


def accept_note(text):
    found = NOTE_PATTERN.match(text)
    if found is None:
        raise Refusal(f"the note does not start with one of {', '.join(NOTE_TAGS)} and a colon")
    return found.group(1).lower(), " ".join(found.group(2).split())


def usage_of_answer(answer):
    usage = (answer.get("response") or {}).get("usage") or {}
    return {
        "prompt": usage.get("prompt_tokens", 0) or 0,
        "completion": usage.get("completion_tokens", 0) or 0,
        "cached": (usage.get("prompt_tokens_details") or {}).get("cached_tokens", 0) or 0,
        "reasoning": answer["reasoning_tokens"] or 0,
    }


class Player:
    """The model call of the blind player. It holds no database connection and no HTTP client:
    its only input is the text that it is given."""

    def __init__(self, style, brief, connection, context, calls_path, options_always_on=False):
        self.style = style
        self.brief = brief
        self.connection = connection
        self.context = context
        self.calls_path = Path(calls_path)
        self.options_always_on = options_always_on
        self.calls = 0

    @property
    def spent(self):
        return self.context.spent

    def ask(self, kind, cycle, messages, accept):
        """Asks again once after a failed call, a cut-off answer or a refused answer. A stop of the
        context (a spent budget, repeated failures) is not asked again."""
        reason = None
        for attempt in range(1, ASK_ATTEMPTS + 1):
            record = {"cycle": cycle, "kind": kind, "attempt": attempt, "messages": messages}
            try:
                answer = self.context.answer(
                    chat_payload(
                        self.connection["model"],
                        messages,
                        PLAYER_MAX_TOKENS,
                        self.connection["reasoning_effort"],
                    )
                )
            except ProviderError as error:
                reason = f"the provider failed: {error}"
                self._record({**record, "error": reason})
                continue
            self.calls += 1
            record.update(
                text=answer["text"],
                finish_reason=answer["finish_reason"],
                cost=answer["cost"],
                tokens=usage_of_answer(answer),
            )
            if is_cut_off(answer):
                reason = "the answer was cut off at max_tokens"
            else:
                try:
                    accepted = accept(answer["text"])
                except Refusal as refusal:
                    reason = str(refusal)
                else:
                    self._record({**record, "refused": None})
                    return accepted
            self._record({**record, "refused": reason})
        raise RunInterrupted(
            Stop.FAILED,
            f"the player's {kind} of Cycle {cycle} failed {ASK_ATTEMPTS} times in a row: {reason}",
        )

    def next_action(self, cycle, notes, screen, option_count=0):
        messages = player_messages(self.brief, notes, screen, self.options_always_on)
        if not self.options_always_on:
            return ActionChoice(self.ask("action", cycle, messages, accept_action), None)
        return self.ask("action", cycle, messages, lambda text: accept_action_or_option(text, option_count))

    def next_note(self, cycle, notes, screen, final=False):
        tag, text = self.ask(
            "note", cycle, note_messages(self.brief, notes, screen, self.options_always_on), accept_note
        )
        return Note(cycle, tag, text, final)

    def _record(self, record):
        with self.calls_path.open("a", encoding="utf-8") as handle:
            handle.write(json.dumps(record) + "\n")


def read_player_screen(client, conn, game_id, include_options=False):
    """The harness checks the screen against the stored story: a markup change that hides the
    Messages must stop the run, not leave the player on a blank screen."""
    body = client.send_during_run(TrialRequest("GET", screen_path(include_options), None), quiet=True)
    try:
        screen = screen_text.read_screen(body, include_options=include_options)
    except screen_text.ScreenError as error:
        raise RunInterrupted(Stop.FAILED, str(error)) from error
    stored = min(len(trial.story_rows(conn, game_id)), MAX_SCREEN_MESSAGES)
    if screen.message_count != stored:
        raise RunInterrupted(
            Stop.FAILED,
            f"the screen shows {screen.message_count} Messages and the story holds {stored}: "
            "the markup of the story log may have changed",
        )
    return screen


def check_game_is_ours(conn, game_id):
    newest = trial.newest_game_id(conn)
    if newest != game_id:
        raise RunInterrupted(
            Stop.GAME_CHANGED,
            f"the newest Game of the database is {newest}, and the run plays Game {game_id}",
        )


def send_action(client, action):
    answer = client.send_during_run(TrialRequest("POST", ACTION_PATH, {"command": action}))
    if answer.strip():
        raise RunInterrupted(
            Stop.FAILED,
            "POST /action/check answered a preview and started no Job: the Text Check setting "
            "is on in the probe database. Turn it off",
        )


def play_action(client, conn, setup, state, restarts, action, timeout, clock):
    """Sends the Action and waits for the end of its Job. Returns the stop decision, or `None` when
    the Cycle is played. A Job that fails saves no Input, so the Action is sent again after a
    `content_filter` and never otherwise. A played Cycle with a failed engine call stops the run."""
    while True:
        played = trial.cycles_played(trial.story_rows(conn, client.game_id))
        state.begin_run()
        send_action(client, action)
        trial.poll_run(client, conn, state, clock.now() + timeout, clock)
        if state.timed_out:
            raise RunInterrupted(Stop.TIMEOUT, "the Job of the Action passed the timeout")
        after = trial.cycles_played(trial.story_rows(conn, client.game_id))
        if state.stopped_by_limit:
            return trial.StopDecision(False, Stop.TOKEN_LIMIT)
        if after > played:
            if state.run_failed_call is not None:
                raise RunInterrupted(Stop.FAILED, failed_call_detail(state.run_failed_call, after))
            return None
        finish_reason = trial.restart_reason(state.run_newest_call)
        decision = trial.stop_decision(
            budget=setup["cycles"],
            cycles=after,
            tokens=state.tokens,
            token_limit=setup["token_limit"],
            restarts=len(restarts),
            restart_limit=setup["restart_limit"],
            finish_reason=finish_reason,
        )
        if not decision.restart:
            return decision
        restarts.append({"cycle": after, "finish_reason": finish_reason})
        print(
            f'Restart {len(restarts)} of {setup["restart_limit"]}: Cycle {after + 1} met '
            f"finish_reason `{finish_reason}`"
        )
        state.failure_line = trial.stored_failure(conn, client.game_id)
        client.reset_busy()


def failed_call_detail(call, cycle):
    return (
        f'engine call {call["id"]} ({call["agent_name"]}) of Cycle {cycle} failed: '
        f'{call["error_message"][:200]}. The call can lose an event or a change of state, so the '
        "run is not a valid trial: run it again"
    )


def play_cycles(client, conn, setup, player, state, restarts, notes, cycle_options, timeout, clock):
    """Plays until the Budget or a stop. Returns the stop decision and the detail of an interruption."""
    noted_at = None
    include_options = setup["options_always_on"]
    while True:
        played = trial.cycles_played(trial.story_rows(conn, client.game_id))
        if played >= setup["cycles"]:
            return trial.StopDecision(False, Stop.BUDGET), None
        check_game_is_ours(conn, client.game_id)
        screen = read_player_screen(client, conn, client.game_id, include_options=include_options)
        if played and played % NOTE_EVERY == 0 and noted_at != played:
            notes.append(player.next_note(played, notes, screen.text))
            noted_at = played
        choice = player.next_action(played + 1, notes, screen.text, len(screen.options))
        action = screen.options[choice.picked - 1].raw_text if choice.picked is not None else choice.action
        if include_options:
            cycle_options.append(
                {
                    "cycle": played + 1,
                    "options": [
                        {"number": index, "text": option.text, "raw_text": option.raw_text}
                        for index, option in enumerate(screen.options, start=1)
                    ],
                    "failure": screen.options_failure,
                    "picked": choice.picked,
                }
            )
        picked_note = f" (Option {choice.picked})" if choice.picked is not None else ""
        print(f"Cycle {played + 1} of {setup['cycles']}{picked_note}: {action[:100]}")
        decision = play_action(client, conn, setup, state, restarts, action, timeout, clock)
        if decision is not None:
            detail = None
            if decision.reason is Stop.FAILED:
                detail = "the Job of the Action saved no Input, and no restart rule applied"
            return decision, detail


def play_to_the_end(client, conn, setup, player, state, restarts, notes, cycle_options, timeout, clock):
    try:
        return play_cycles(client, conn, setup, player, state, restarts, notes, cycle_options, timeout, clock)
    except RunInterrupted as interrupted:
        print(f"Run interrupted: {interrupted}")
        return trial.StopDecision(False, interrupted.stop), str(interrupted)
    except TrialStop as stopped:
        print(f"Run stopped: {stopped}")
        return trial.StopDecision(False, Stop.FAILED), f"the player's calls stopped: {stopped}"


def write_final_note(client, conn, player, notes, played):
    """The final note needs a screen and a call that can fail after the run has ended: its failure
    is told in `notes.md` and leaves the stop of the run as it is."""
    try:
        screen = read_player_screen(
            client, conn, client.game_id, include_options=player.options_always_on
        )
        notes.append(player.next_note(played, notes, screen.text, final=True))
        return None
    except (RunInterrupted, TrialStop) as failure:
        return str(failure)


def notes_markdown(style, game_id, notes, final_failure):
    lines = [f"# Playtester notes: {style}, Game {game_id}\n"]
    for note in notes:
        where = f"End, after Cycle {note.cycle}" if note.final else f"Cycle {note.cycle}"
        lines.append(f"- {where} [{note.tag}]: {note.text}")
    if final_failure:
        lines.append(f"- End: no final note, because {final_failure}")
    return "\n".join(lines) + "\n"


def player_record(player, budget, setup, cycle_options=()):
    record = {
        "style": player.style,
        "brief": player.brief,
        "rules": player_rules(setup["options_always_on"]),
        "note_request": NOTE_REQUEST,
        "note_every": NOTE_EVERY,
        "connection": player.connection,
        "max_tokens": PLAYER_MAX_TOKENS,
        "budget_dollars": budget,
        "options_always_on": setup["options_always_on"],
    }
    if setup["options_always_on"]:
        record["actions"] = len(cycle_options)
        record["picked_options"] = sum(1 for entry in cycle_options if entry["picked"] is not None)
    return record


def blind_pack_section(player_json):
    if player_json.get("options_always_on"):
        picked = player_json.get("picked_options", 0)
        actions = player_json.get("actions")
        count = f"{picked} of {actions}" if actions is not None else str(picked)
        options_line = f"- Options were on, and the player picked an Option for {count} Actions. Options per Cycle: `options.json`."
    else:
        options_line = "- The player never picked an Option, and Options were off."
    return "\n".join(
        [
            "",
            "## Blind playtest\n",
            f'- Play style: `{player_json["style"]}`. Brief: `player.json`. Notes of the player: '
            "`notes.md`.",
            f'- Player Connection: {player_json["connection"]["provider"]} '
            f'`{player_json["connection"]["model"]}` reasoning={player_json["connection"]["reasoning_effort"]}. '
            f'Player calls: {player_json.get("calls", "unknown")}, list cost '
            f'${player_json.get("spent", 0.0):.4f} of ${player_json["budget_dollars"]:.2f}. The '
            "player's calls are in `player_calls.jsonl`. The token and cost tables above count "
            "the engine's calls only.",
            options_line,
            "- The wait before each story call holds the time of the player's own call. Compare "
            "this run with an Autoplay run by its tokens and cost, not by its waits.",
            "",
        ]
    )


def write_blind_pack(pack, player_json):
    """`trial.py export` writes `pack.md` again without this section, so `cmd_export` writes both."""
    trial.export_pack(pack)
    with (Path(pack) / "pack.md").open("a", encoding="utf-8") as handle:
        handle.write(blind_pack_section(player_json))


def play_blind_game(client, conn, setup, player, budget, pack, timeout, clock):
    game_id = client.game_id
    state = trial.TrialState(pack / "calls.jsonl", trial.newest_call_id(conn), setup["token_limit"], game_id)
    started = clock.now()
    restarts, notes, cycle_options = [], [], []
    stop, detail = play_to_the_end(
        client, conn, setup, player, state, restarts, notes, cycle_options, timeout, clock
    )
    played = trial.cycles_played(trial.story_rows(conn, game_id))
    final_failure = write_final_note(client, conn, player, notes, played)
    story = trial.game_story(conn, game_id)
    run = trial.run_record(
        game_id=game_id,
        started=started,
        seconds=round(clock.now() - started),
        budget=setup["cycles"],
        story=story,
        token_limit=setup["token_limit"],
        restart_limit=setup["restart_limit"],
        tokens_total=state.tokens,
        stopped_by_limit=state.stopped_by_limit,
        cut_entries=trial.last_cycle_entries(story) if state.stopped_by_limit else [],
        restarts=restarts,
        stop=stop.reason,
        detail=detail,
        failed=state.run_failed_call,
        game_failure=state.failure_line or trial.stored_failure(conn, game_id),
    )
    (pack / "story.json").write_text(json.dumps(story, indent=2), encoding="utf-8")
    (pack / "run.json").write_text(json.dumps(run, indent=2), encoding="utf-8")
    (pack / "notes.md").write_text(notes_markdown(player.style, game_id, notes, final_failure), encoding="utf-8")
    if setup["options_always_on"]:
        (pack / "options.json").write_text(json.dumps(cycle_options, indent=2), encoding="utf-8")
    player_json = {
        **player_record(player, budget, setup, cycle_options),
        "calls": player.calls,
        "spent": player.spent,
    }
    (pack / "player.json").write_text(json.dumps(player_json, indent=2), encoding="utf-8")
    write_blind_pack(pack, player_json)
    return run


def play_blind_trial(client, conn, setup, player, budget, pack, timeout, clock):
    pack.mkdir(parents=True, exist_ok=True)
    client = trial.apply_setup(client, setup, conn)
    snapshot = trial.setup_snapshot(conn, setup, client.game_id)
    (pack / "setup.json").write_text(json.dumps(snapshot, indent=2), encoding="utf-8")
    (pack / "calls.jsonl").write_text("", encoding="utf-8")
    (pack / "player.json").write_text(json.dumps(player_record(player, budget, setup), indent=2), encoding="utf-8")
    return play_blind_game(client, conn, setup, player, budget, pack, timeout, clock)


def load_blind_setup(path, cycles_override):
    """A blind pack holds one Game, and Options stay off unless the setup sets them on."""
    setup = trial.load_setup(path, cycles_override=cycles_override)
    if setup["repeats"] != 1:
        raise BlindError("a blind run plays one Game: start the command again for another run")
    setup["options_always_on"] = bool(setup["options_always_on"])
    return setup


def pack_folder(setup, style):
    return Path(setup["out"]) / style / "trial-1"


def default_provider(session):
    return OpenCodeGo(read_key(), session)


def session_name(style):
    return f"blind-{style}-{time.time_ns()}"


def cmd_run(
    args,
    transport=trial.http_request,
    connect=sqlite3.connect,
    clock=trial.Clock(time.sleep, time.time),
    connection_loader=load_connection,
    provider_factory=default_provider,
):
    brief = load_style(args.style)
    setup = load_blind_setup(args.setup, args.cycles)
    connection = connection_loader(args.player_connection)
    db_path = Path(args.db)
    if not db_path.is_file():
        raise TrialError(f"the database {db_path} does not exist; --db names the probe server's DB")
    pack = pack_folder(setup, args.style)
    if pack.exists():
        raise TrialError(f"{pack} already exists: `blind_playtest.py run` does not overwrite a pack")
    context = TrialContext(provider_factory(session_name(args.style)), args.budget)
    with contextlib.closing(connect(str(db_path))) as conn:
        trial.require_game_column(conn)
        trial.check_connections(conn, setup)
        trial.set_history_size(conn, setup)
        player = Player(
            args.style,
            brief,
            connection,
            context,
            pack / "player_calls.jsonl",
            options_always_on=setup["options_always_on"],
        )
        client = trial.ProbeClient(args.base, transport)
        print(f"Blind run, style {args.style}: {pack}")
        run = play_blind_trial(client, conn, setup, player, args.budget, pack, args.timeout, clock)
    print(f'{run["tokens_total"]:,} engine tokens; player ${player.spent:.4f} in {player.calls} calls')
    return run


def cmd_export(args):
    pack = Path(args.pack)
    player_json = json.loads((pack / "player.json").read_text(encoding="utf-8"))
    write_blind_pack(pack, player_json)
    print(f"Wrote {pack / 'pack.md'}")


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest="cmd", required=True)
    run_parser = commands.add_parser("run", help="play one Game blind, as one play style")
    run_parser.add_argument("setup", help="a setup file of trial.py, such as scripts/trial_setups/pk_girl.json")
    run_parser.add_argument("--style", required=True, help=f"one of {', '.join(style_names())}")
    run_parser.add_argument("--base", default=trial.DEFAULT_BASE, help=f"the probe server ({trial.DEFAULT_BASE})")
    run_parser.add_argument("--db", default=trial.DEFAULT_DB, help=f"the probe server's DB ({trial.DEFAULT_DB})")
    run_parser.add_argument("--cycles", type=int, default=None, help="the Budget, over the value of the setup file")
    run_parser.add_argument(
        "--player-connection",
        default=DEFAULT_PLAYER_CONNECTION,
        help=f"the id of the player's Connection in data/settings.json ({DEFAULT_PLAYER_CONNECTION})",
    )
    run_parser.add_argument(
        "--budget",
        type=float,
        default=DEFAULT_PLAYER_BUDGET,
        help=f"dollars of list cost for the player's calls ({DEFAULT_PLAYER_BUDGET})",
    )
    run_parser.add_argument(
        "--timeout",
        type=int,
        default=DEFAULT_TURN_TIMEOUT,
        help=f"seconds to wait for the Job of one Action before the script stops it ({DEFAULT_TURN_TIMEOUT})",
    )
    export_parser = commands.add_parser("export", help="write pack.md of a blind pack, with its blind section")
    export_parser.add_argument("pack")
    args = parser.parse_args()
    try:
        {"run": cmd_run, "export": cmd_export}[args.cmd](args)
    except (TrialError, EvalError) as refusal:
        sys.exit(f"blind_playtest: {refusal}")


if __name__ == "__main__":
    main()
