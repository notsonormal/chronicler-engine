#!/usr/bin/env python3
"""Play one Game on the Rust and the Go program and compare what they do.

Usage:
  compare_game.py [--go-commit <commit>] [--rust-commit <commit>] [--out <dir>] [--prove]

Both programs run at the same time, each with its own database and its own fake model server.
They get the same Actions (compare_game_steps.py) and the same canned answers. After each step
the script compares the model requests of each call kind byte for byte, `/debug/state` and parts
of `/screen`. At the end it compares the stored LLM messages and the screen after a restart.
No real model or API key is used. See README.md for the normalisations.
"""

from __future__ import annotations

import argparse
import difflib
import html.parser
import json
import os
import pathlib
import re
import shutil
import signal
import sqlite3
import subprocess
import sys
import time

import record_prompts as rp

GO_REPO = pathlib.Path("/workspace/worktrees/chronicler-engine-go/rust-catch-up")
GO_COMMIT = "8b7129d"
RUST_COMMIT = "8c4dbd92"
RUST_WORKTREE = pathlib.Path("/workspace/worktrees/chronicler-engine/compare-game")
OUT = pathlib.Path("/tmp/compare-game")
PARTS = ["story-log", "visual-sidebar", "options-dock", "status-display", "failure-banner"]
CONNECTION = {
    "id": "opencode-go-deepseek-v4.1-flash",
    "provider": "opencode-go",
    "model": "deepseek-v4.1-flash",
    "reasoning_effort": "low",
    "max_context_tokens": 64000,
    "max_history_tokens": 900,
    "max_output_tokens": 256,
}


class Fail:
    """A scripted HTTP failure of the model."""

    def __init__(self, status: int = 500):
        self.status = status


class Always:
    """A scripted reply that answers every call of its kind in the step, retries included."""

    def __init__(self, reply):
        self.reply = reply


class StopPlay(Exception):
    """A proof run has seen the step that it broke."""


class ScriptedModel(rp.FakeModel):
    """Replies are scripted per step, so one extra call of one program does not shift the rest."""

    def __init__(self):
        super().__init__({})
        self.step = ""
        self.scripted: dict = {}
        self.default = None
        self.served: dict[str, int] = {}

    def begin_step(self, step: str, scripted: dict, default) -> None:
        with self.lock:
            self.step = step
            self.scripted = {k: list(v) if isinstance(v, list) else v for k, v in scripted.items()}
            self.default = default
            self.served = {}

    def unused(self) -> list[str]:
        return [kind for kind, value in self.scripted.items() if isinstance(value, list) and value]

    def handle(self, body: dict, raw: bytes = b"") -> tuple[int, dict]:
        kind = rp.classify_request(body)
        with self.lock:
            index = len(self.calls)
            count = self.served.get(kind, 0)
            self.served[kind] = count + 1
            scripted = self.scripted.get(kind)
            if isinstance(scripted, Always):
                reply = scripted.reply
            elif scripted:
                reply = scripted.pop(0)
            else:
                reply = None
            if reply is None:
                reply = self.default(kind, self.step, count)
            if callable(reply):
                reply = reply(body)
            text = "\n".join(str(m.get("content", "")) for m in body.get("messages", []))
            self.calls.append(
                {
                    "index": index,
                    "kind": kind,
                    "raw": raw,
                    "body": body,
                    "text": text,
                    "reply": None if isinstance(reply, Fail) else reply,
                }
            )
        if isinstance(reply, Fail):
            return reply.status, {"error": {"message": "scripted failure"}}
        return 200, {
            "id": f"fake-{kind}-{self.served[kind]}",
            "object": "chat.completion",
            "choices": [
                {"index": 0, "message": {"role": "assistant", "content": reply}, "finish_reason": "stop"}
            ],
        }


class Side:
    def __init__(self, name: str, options):
        self.name = name
        self.options = options
        self.fake = ScriptedModel()
        self.server, self.thread = rp.make_mock_server(self.fake)
        self.db = options.out / f"{name}.db"
        self.log = options.out / f"{name}.log"
        self.proc = None
        self.base = ""
        for stale in options.out.glob(f"{name}.db*"):
            stale.unlink()
        self.log.unlink(missing_ok=True)

    def start(self) -> None:
        port = rp.free_port()
        self.base = f"http://127.0.0.1:{port}"
        flags = ["--world", "the_pk_girl", "--persona", "jake_calloway"]
        if self.name == "rust":
            command = [sys.executable, str(RUST_WORKTREE / "build.py"), "run", "--"]
            command += ["--host", "127.0.0.1", "--port", str(port), "--db", str(self.db), *flags]
            cwd = RUST_WORKTREE
        else:
            command = [str(self.options.out / "go-chronicler"), "-addr", f"127.0.0.1:{port}"]
            command += ["-db", str(self.db), "-world", "the_pk_girl", "-persona", "jake_calloway"]
            command += ["-data", str(self.options.out / "go-data"), "-skip-text-check-warmup"]
            cwd = self.options.out
        env = dict(
            os.environ,
            OPENCODE_GO_API_KEY="recorded",
            OPENROUTER_API_KEY="recorded",
            RUST_LOG="warn",
            NO_COLOR="1",
        )
        with self.log.open("ab") as log:
            self.proc = subprocess.Popen(
                command, cwd=cwd, env=env, stdout=log, stderr=subprocess.STDOUT, start_new_session=True
            )
        rp.wait_ready(self.base, self.proc, self.log)

    def stop(self) -> None:
        if self.proc is None or self.proc.poll() is not None:
            return
        os.killpg(self.proc.pid, signal.SIGTERM)
        try:
            self.proc.wait(timeout=10)
        except subprocess.TimeoutExpired:
            os.killpg(self.proc.pid, signal.SIGKILL)
            self.proc.wait(timeout=5)

    def close(self) -> None:
        self.stop()
        self.server.shutdown()
        self.server.server_close()

    def connect(self) -> None:
        rp.edit_connection(self.base, {"connection": CONNECTION}, self.server.server_address[1])

    def game(self) -> str:
        return rp.active_game_from(self.base)

    def get(self, path: str) -> str:
        status, body, _ = rp.http_request(self.base, "GET", path, active_game=self.game())
        return body.decode("utf-8", errors="replace") if status == 200 else f"HTTP {status}: {body[:300]!r}"

    def post(self, path: str, form: dict) -> str:
        status, body, _ = rp.http_request(
            self.base, "POST", path, form=form, active_game=self.game(), timeout=60.0
        )
        return f"{status} {body.decode('utf-8', errors='replace')}".strip()

    def state(self) -> dict:
        return json.loads(self.get("/debug/state"))

    def query(self, sql: str, *args) -> list:
        connection = sqlite3.connect(f"file:{self.db}?mode=ro", uri=True)
        try:
            return connection.execute(sql, args).fetchall()
        finally:
            connection.close()

    def normal_state(self) -> dict:
        state = self.state()
        state["added_rooms"] = sorted(state.get("added_rooms", []))
        if self.name == "go":
            return state
        first = self.query("SELECT min(id) FROM messages WHERE game_id = ?", int(self.game()))[0][0]
        return normal_state(state, first)

    def active_swipe_states(self) -> list[dict]:
        """The stored state of the active Swipe of each Message of the Game, oldest first."""
        table, column = ("message_swipes", "swipe_index") if self.name == "rust" else ("swipes", "idx")
        rows = self.query(
            f"SELECT s.state FROM messages m JOIN {table} s ON s.message_id = m.id AND s.{column} = "
            "m.active_swipe_index WHERE m.game_id = ? ORDER BY m.id",
            int(self.game()),
        )
        return [json.loads(row[0]) for row in rows]

    def failed_calls(self) -> list[str]:
        """The Role of each stored LLM message that holds an error, oldest first."""
        role, error = ("agent_name", "error_message") if self.name == "rust" else ("role", "error_text")
        rows = self.query(f"SELECT {role} FROM llm_messages WHERE coalesce({error}, '') != '' ORDER BY id")
        return [role_of(row[0]) for row in rows]

    def added_rooms(self) -> dict[str, str | None]:
        """The Region of each added Room, which `/debug/state` does not give."""
        state = self.active_swipe_states()[-1]
        rooms = state.get("added_rooms") or state.get("movement", {}).get("dynamic_rooms") or {}
        return {key: room.get("region_id") or None for key, room in rooms.items()}

    def memory_rows(self) -> dict[str, list]:
        """The story memory entries and the Card changes, each with the Swipe that owns it."""
        if self.name == "rust":
            entries = (
                "SELECT s.message_id, s.swipe_index, e.position, e.from_message, e.to_message, e.story_time, "
                "e.place, e.took_part, e.others, e.what_happened FROM memory_entries e "
                "JOIN message_swipes s ON s.id = e.swipe_id ORDER BY 1, 2, 3"
            )
            changes = (
                "SELECT s.message_id, s.swipe_index, lower(c.origin), c.source_message, "
                "lower(c.card_kind), c.card_character_id, lower(c.field), c.replaces_text, c.new_text "
                "FROM card_changes c LEFT JOIN message_swipes s ON s.id = c.swipe_id ORDER BY 1, 2, c.id"
            )
        else:
            entries = (
                "SELECT owning_message_id, owning_swipe_index, position, first_message_id, last_message_id, "
                "story_time, place, took_part, others, what_happened FROM memory_entries ORDER BY 1, 2, 3"
            )
            changes = (
                "SELECT owning_message_id, owning_swipe_index, lower(origin), source_message_id, "
                "lower(target_kind), target_id, lower(field), replaced_text, new_text "
                "FROM card_changes ORDER BY 1, 2, id"
            )
        return {
            "memory entries": [[*row[:7], parsed_json(row[7]), parsed_json(row[8]), row[9]]
                               for row in self.query(entries)],
            "Card changes": [list(row) for row in self.query(changes)],
        }

    def screen(self, part: str) -> str:
        return self.get(f"/screen?parts={part}")

    def last_id(self) -> int:
        return max(row["id"] for row in self.state()["narration_history_tail"])

    def settle(self, quiet: float) -> None:
        """Wait until the Game is idle and the model got no call for `quiet` seconds."""
        deadline = time.monotonic() + 120
        calls, since = -1, time.monotonic()
        while time.monotonic() < deadline:
            busy = self.get("/debug/is_busy").strip()
            if busy != "false" or self.fake.call_count() != calls:
                calls, since = self.fake.call_count(), time.monotonic()
            elif time.monotonic() - since >= quiet:
                return
            time.sleep(0.03)
        raise RuntimeError(f"{self.name}: the Game did not become idle in step {self.fake.step}")


# ---------------------------------------------------------------------------- normalisation

RUST_KINDS = {
    ("TypedInput", "Player"): "typed_input",
    ("ImpersonateInput", "Player"): "impersonate_input",
    ("Narration", "Narrator"): "narration",
    ("Narration", "WorldOpening"): "opening_narration",
    ("EventNarration", "Narrator"): "event_narration",
}


def normal_state(state: dict, first_message: int) -> dict:
    """Write the Rust Message kind as Go spells it. A Rust opening that was retried keeps the
    Narrator as its maker, so the first Message of the story also reads as the opening."""
    for row in state.get("narration_history_tail", []):
        kind = row.get("kind")
        if isinstance(kind, dict):
            kind = next(iter(kind))
        if "maker" in row:
            kind = RUST_KINDS.get((kind, row["maker"]), kind)
            if kind == "narration" and row["id"] == first_message:
                kind = "opening_narration"
            row["kind"] = kind
    return state


class Tokens(html.parser.HTMLParser):
    """A screen part as tags and texts. Whitespace at the edges of a text is dropped."""

    def __init__(self):
        super().__init__(convert_charrefs=True)
        self.tokens: list[str] = []
        self.classes: list[str] = []
        self.text = ""

    def flush(self) -> None:
        text, self.text = self.text.strip(), ""
        if not text:
            return
        owner = self.classes[-1] if self.classes else ""
        if "time" in owner:
            text = re.sub(r"\b\d{2}:\d{2}(:\d{2})?\b", "HH:MM", text)
        self.tokens.append(f"text {text!r}")

    def handle_starttag(self, tag, attrs):
        self.flush()
        shown = []
        for key, value in attrs:
            if key in ("data-failure-id", "data-dismiss-id", "id", "hx-get") and value:
                value = re.sub(r"(failure-id-|llm-msg-open-|llm-msg-|llm-messages/|^)\d+$", r"\1N", value)
            if key == "onclick" and value:
                value = re.sub(r"\( (\d+) \)", r"(\1)", value)
            if key == "aria-label" and value:
                value = re.sub(r"\b\d{2}:\d{2}:\d{2}\b", "HH:MM", value)
            shown.append(f" {key}={value!r}")
        self.tokens.append(f"<{tag}{''.join(shown)}>")
        if tag not in ("br", "hr", "img", "input", "meta", "link"):
            self.classes.append(dict(attrs).get("class") or "")

    def handle_endtag(self, tag):
        self.flush()
        self.tokens.append(f"</{tag}>")
        if self.classes and tag not in ("br", "hr", "img", "input", "meta", "link"):
            self.classes.pop()

    def handle_data(self, data):
        self.text += data


def tokens(page: str) -> list[str]:
    parser = Tokens()
    parser.feed(page)
    parser.close()
    parser.flush()
    return parser.tokens


# ---------------------------------------------------------------------------- comparison


def cards_by_role(page: list[str]) -> list[str]:
    """The LLM messages page with its cards grouped by Role, each group in the order of the page.
    The two calls after a Narration are stored in the order in which they end."""
    starts = [i for i, token in enumerate(page) if token.startswith("<div class='llm-message-card'")]
    if not starts:
        return page
    cards = [page[a:b] for a, b in zip(starts, [*starts[1:], len(page)])]
    cards.sort(key=lambda card: next(card[i + 1] for i, t in enumerate(card) if "llm-message-agent" in t))
    return page[: starts[0]] + [token for card in cards for token in card]


def generalise(text: str) -> str:
    return re.sub(r"\d+", "N", text)[:300]


class Report:
    """Differences grouped by what differs, so that one cause does not hide the next."""

    def __init__(self):
        self.groups: dict[str, dict] = {}
        self.per_step: dict[str, set[str]] = {}
        self.step_order: list[str] = []

    def add(self, step: str, channel: str, signature: str, detail: str) -> None:
        key = f"{channel} | {signature}"
        group = self.groups.setdefault(key, {"first": step, "steps": [], "detail": detail})
        if step not in group["steps"]:
            group["steps"].append(step)
        self.per_step.setdefault(step, set()).add(key)

    def values(self, step: str, channel: str, path: str, rust, go) -> None:
        if isinstance(rust, dict) and isinstance(go, dict):
            for key in sorted(set(rust) | set(go)):
                here = f"{path}.{key}"
                if key not in go:
                    self.add(step, channel, f"{here} only in Rust", json.dumps(rust[key])[:400])
                elif key not in rust:
                    self.add(step, channel, f"{here} only in Go", json.dumps(go[key])[:400])
                else:
                    self.values(step, channel, here, rust[key], go[key])
        elif isinstance(rust, list) and isinstance(go, list):
            if len(rust) != len(go):
                detail = f"rust={json.dumps(rust)[-600:]}\ngo={json.dumps(go)[-600:]}"
                self.add(step, channel, f"{path} length differs", detail)
            for a, b in zip(rust, go):
                self.values(step, channel, f"{path}[]", a, b)
        elif rust != go:
            a, b = json.dumps(rust), json.dumps(go)
            at = next((i for i, (x, y) in enumerate(zip(a, b)) if x != y), min(len(a), len(b)))
            cut = slice(max(0, at - 150), at + 250)
            signature = f"{path}: {generalise(a[cut][:80])} / {generalise(b[cut][:80])}"
            self.add(step, channel, signature, f"rust={a[cut]}\ngo  ={b[cut]}")

    def screen(self, step: str, channel: str, rust: str, go: str) -> None:
        a, b = tokens(rust), tokens(go)
        if channel == "screen llm-messages":
            a, b = cards_by_role(a), cards_by_role(b)
        if a == b:
            return
        for tag, i1, i2, j1, j2 in difflib.SequenceMatcher(None, a, b, autojunk=False).get_opcodes():
            if tag == "equal":
                continue
            left, right = " ".join(a[i1:i2]), " ".join(b[j1:j2])
            detail = f"after {a[max(0, i1 - 2):i1]}\nrust={left[:500]}\ngo  ={right[:500]}"
            self.add(step, channel, f"{tag}: {generalise(left)[:120]} / {generalise(right)[:120]}", detail)

    def requests(self, step: str, rust: list[dict], go: list[dict]) -> None:
        kinds = sorted({c["kind"] for c in rust} | {c["kind"] for c in go})
        for kind in kinds:
            a = [c for c in rust if c["kind"] == kind]
            b = [c for c in go if c["kind"] == kind]
            if len(a) != len(b):
                self.add(step, "requests", f"{kind}: number of calls", f"rust={len(a)} go={len(b)}")
            for number, (x, y) in enumerate(zip(a, b)):
                if x["raw"] == y["raw"]:
                    continue
                pretty = [
                    json.dumps(c["body"], indent=1, ensure_ascii=False).replace("\\n", "\n").splitlines()
                    for c in (x, y)
                ]
                lines = list(difflib.unified_diff(*pretty, "rust", "go", n=2, lineterm=""))
                if not lines:
                    lines = ["the JSON is equal, the bytes differ", repr(x["raw"][:300]), repr(y["raw"][:300])]
                changed = [l for l in lines[2:] if l[:1] in "+-"]
                signature = generalise(" ".join(changed[:2]))[:200]
                self.add(step, "requests", f"{kind}: {signature}", f"call {number}\n" + "\n".join(lines[:40]))

    def summary(self) -> str:
        if not self.groups:
            return "no differences"
        lines = []
        for number, (key, group) in enumerate(self.groups.items(), 1):
            lines.append(f"--- D{number}: {key}")
            lines.append(f"    first at {group['first']}; {len(group['steps'])} step(s): {', '.join(group['steps'][:60])}")
            lines.extend("    " + line for line in group["detail"].splitlines())
        return "\n".join(lines)


# ---------------------------------------------------------------------------- the run


class Run:
    def __init__(self, options, report: Report, sabotage: dict | None = None):
        self.options = options
        self.report = report
        self.sabotage = sabotage or {}
        self.sides = [Side("rust", options), Side("go", options)]
        self.number = 0
        self.items: dict[str, dict[str, list[str]]] = {}
        self.steps: list[tuple[str, str]] = []
        self.calls_by_step: list[dict] = []
        self.records = ""
        self.stored_rows: dict[str, int] = {}
        self.problems: list[str] = []
        self.transcript: list[str] = []

    def step(self, title: str, action, replies=None, default=None, checks=None, parts=(), quiet=0.4):
        """Run one step on both programs, compare, and record which items really happened.

        `action(side)` sends the requests and returns their answers. `checks` maps an item to a
        predicate over one side's context."""
        if self.sabotage and self.number >= max(self.sabotage.values()):
            raise StopPlay
        self.number += 1
        label = f"{self.number:02d} {title}"
        print(label, flush=True)
        contexts = []
        for side in self.sides:
            scripted = dict(replies or {})
            if side.name == "go" and self.sabotage.get("reply") == self.number:
                scripted["narration"] = Always("This canned answer differs for Go only.")
            side.fake.begin_step(label, scripted, default)
            before = side.normal_state()
            first_call = side.fake.call_count()
            failed_before = len(side.failed_calls())
            answers = action(side)
            side.settle(quiet)
            after = side.normal_state()
            if side.name == "go" and self.sabotage.get("state") == self.number:
                del after["current_room_id"]
            screen = {part: side.screen(part) for part in [*PARTS, *parts]}
            calls = side.fake.calls[first_call:]
            if side.fake.unused():
                self.problems.append(f"{label}: {side.name} did not use the replies for {side.fake.unused()}")
            contexts.append(
                {
                    "side": side,
                    "before": before,
                    "after": after,
                    "added_rooms": side.added_rooms(),
                    "screen": screen,
                    "calls": calls,
                    "answers": answers,
                    "game": side.game(),
                    "failed": sorted(set(side.failed_calls()[failed_before:])),
                }
            )
        rust, go = contexts
        self.report.requests(label, rust["calls"], go["calls"])
        self.report.values(label, "debug/state", "", rust["after"], go["after"])
        for part in rust["screen"]:
            self.report.screen(label, f"screen {part}", rust["screen"][part], go["screen"][part])
        self.report.values(label, "answer", "", rust["answers"], go["answers"])
        self.report.values(label, "stored added Rooms", "", rust["added_rooms"], go["added_rooms"])
        self.report.values(label, "Roles of failed calls", "", rust["failed"], go["failed"])
        self.stored_story(label)
        memory = [side.memory_rows() for side in self.sides]
        for name in memory[0]:
            self.report.values(label, f"stored {name}", "", memory[0][name], memory[1][name])
            self.stored_rows[name] = max(self.stored_rows.get(name, 0), len(memory[0][name]))
        for item, check in (checks or {}).items():
            done = self.items.setdefault(item, {"rust": [], "go": []})
            for context in contexts:
                try:
                    happened = check(context)
                except (KeyError, IndexError, StopIteration, ValueError):
                    happened = False
                if happened:
                    done[context["side"].name].append(label.split()[0])
                else:
                    self.problems.append(f"{label}: {context['side'].name}: did not happen: {item}")
        self.steps.append((label, " ".join(c["kind"] for c in rust["calls"])))
        self.calls_by_step.append({c["side"].name: (label.split()[0], c["calls"]) for c in contexts})
        for context in contexts:
            state = context["after"]
            tail = state["narration_history_tail"]
            self.transcript.append(
                f"{label} [{context['side'].name}] room={state.get('current_room_id')} "
                f"calls={[c['kind'] for c in context['calls']]} answers={context['answers']} "
                f"last={tail[-1]['id']}:{tail[-1]['kind']} n={len(tail)} fired={state['fired_triggers']} "
                f"objectives={[(o['key'], o['state'], o.get('narrations')) for o in state['objectives'] if o['state'] != 'waiting']} "
                f"added={state['added_rooms']} options={state['current_options']}"
            )
        return contexts

    def happened(self, item: str, found) -> None:
        """Record an item that shows only over several steps. `found(calls_by_step)` gives the
        step numbers for one side, or an empty list."""
        done = self.items.setdefault(item, {"rust": [], "go": []})
        for side in self.sides:
            steps = found([entry[side.name] for entry in self.calls_by_step])
            done[side.name] = steps
            if not steps:
                self.problems.append(f"{side.name}: did not happen: {item}")

    def stored_story(self, label: str) -> None:
        """Every Message of every Game with all its Swipes, the ones that no screen shows too."""
        stories = []
        for side in self.sides:
            rust = side.name == "rust"
            table, column = ("message_swipes", "swipe_index") if rust else ("swipes", "idx")
            event = "s.event_header" if rust else "nullif(s.event_name, '')"
            rows = side.query(
                f"SELECT m.game_id, m.id, m.active_swipe_index, s.{column}, s.text, {event} FROM messages m "
                f"JOIN {table} s ON s.message_id = m.id ORDER BY m.game_id, m.id, s.{column}"
            )
            stories.append([list(row) for row in rows])
        self.report.values(label, "stored Messages and Swipes", "", *stories)

    def export_game(self, game: int) -> None:
        """Only the Go program has a Game export, so it is kept and not compared."""
        out = self.options.out
        result = subprocess.run(
            [str(out / "go-chronicler"), "export", "-db", str(out / "go.db"), "-game", str(game),
             "-data", str(out / "go-data"), "-out", str(out / "go-export.json")],
            capture_output=True, text=True, check=False,
        )
        if result.returncode:
            self.problems.append(f"go: the Game export failed: {result.stderr.strip()}")

    def restart(self) -> None:
        """Stop both programs, start them again on the same databases and compare the pages."""
        self.number += 1
        label = f"{self.number:02d} restart on the same database"
        print(label, flush=True)
        pages = []
        for side in self.sides:
            def read(side=side):
                parts = [*PARTS, "header", "games", "settings", "send-control", "llm-messages"]
                return side.normal_state(), {part: side.screen(part) for part in parts}

            before = read()
            side.stop()
            side.start()
            after = read()
            for part, page in after[1].items():
                if tokens(page) != tokens(before[1][part]):
                    self.report.add(label, "restart", f"{side.name} {part} changed", page[:400])
            self.report.values(label, f"restart {side.name} state", "", before[0], after[0])
            pages.append(after)
        self.report.values(label, "debug/state", "", pages[0][0], pages[1][0])
        for part in pages[0][1]:
            self.report.screen(label, f"screen {part}", pages[0][1][part], pages[1][1][part])
        self.steps.append((label, ""))


# ---------------------------------------------------------------------------- stored records

def role_of(name: str) -> str:
    """Both spellings of a Role, `ObjectiveCheck` and `objective_check`, as one."""
    return name.lower().replace("_", "")


def parsed_json(value):
    if value in (None, "", b""):
        return None
    if isinstance(value, bytes):
        value = value.decode("utf-8", errors="replace")
    try:
        return json.loads(value)
    except ValueError:
        return value


def stored_records(side: Side) -> dict[str, list[dict]]:
    connection = sqlite3.connect(f"file:{side.db}?mode=ro", uri=True)
    connection.row_factory = sqlite3.Row
    roles: dict[str, list[dict]] = {}
    for row in connection.execute("SELECT * FROM llm_messages ORDER BY id"):
        row = dict(row)
        rust = side.name == "rust"
        role = row["agent_name"] if rust else row["role"]
        role = role_of(role)
        kind = (row["call_kind"] if rust else row["kind"]) or ""
        error = row["error_message" if rust else "error_text"] or ""
        record = {
            "game": row["game_id"],
            "kind": kind.lower().replace("_", ""),
            # Rust names a record's provider `backend_name`; Go's `connection_name` is a field of its own.
            "provider": row["backend_name" if rust else "provider"],
            "model": row["model_name" if rust else "model"],
            "status": "error" if error else "ok",
            "error": error,
            "request": parsed_json(row["raw_request_json" if rust else "raw_request"]),
            "response": parsed_json(row["raw_response_json" if rust else "raw_response"]),
            "parsed": row["parsed_response" if rust else "parsed_text"],
            "unprompted": parsed_json(row["unprompted_entries"]) or [],
        }
        roles.setdefault(role, []).append(record)
    connection.close()
    return roles


def compare_records(run: Run) -> str:
    rust, go = (stored_records(side) for side in run.sides)
    label = "stored LLM messages"
    counts = []
    for role in sorted(set(rust) | set(go)):
        a, b = rust.get(role, []), go.get(role, [])
        statuses = [[r["status"] for r in records] for records in (a, b)]
        counts.append(f"{role}: rust {len(a)} ({statuses[0].count('error')} errors), "
                      f"go {len(b)} ({statuses[1].count('error')} errors)")
        if len(a) != len(b):
            run.report.add(label, "llm_messages", f"{role}: number of records", f"rust={len(a)} go={len(b)}")
        for x, y in zip(a, b):
            run.report.values(label, f"llm_messages {role}", "", x, y)
    made = [side.fake.call_count() for side in run.sides]
    counts.append(f"calls that reached the fake model: rust {made[0]}, go {made[1]}")
    return "\n".join(counts)


def prepare(options) -> None:
    """Build the Go program from a copy of its commit, and Rust in a worktree of its own.

    The Go repository is only read, so other work in its worktrees does not change the run."""
    options.out.mkdir(parents=True, exist_ok=True)
    source = options.out / "go-src"
    for folder in (source, options.out / "go-data"):
        shutil.rmtree(folder, ignore_errors=True)
    source.mkdir()
    archive = subprocess.run(["git", "-C", str(options.go_repo), "archive", options.go_commit],
                             capture_output=True, check=True).stdout
    subprocess.run(["tar", "-x", "-C", str(source)], input=archive, check=True)
    subprocess.run(["go", "build", "-o", str(options.out / "go-chronicler"), "./cmd/chronicler"],
                   cwd=source, check=True)
    shutil.move(source / "data", options.out / "go-data")
    shutil.rmtree(source)
    print(f"Go {options.go_commit}, Rust {options.rust_commit}")
    rp.prepare_worktree(rp.repo_root(), RUST_WORKTREE, options.rust_commit)
    subprocess.run([sys.executable, "build.py", "run", "--", "--help"], cwd=RUST_WORKTREE, check=True,
                   stdout=subprocess.DEVNULL)


def play(options, sabotage=None) -> tuple[Report, Run]:
    import compare_game_steps

    report = Report()
    run = Run(options, report, sabotage)
    try:
        for side in run.sides:
            side.start()
            side.connect()
        try:
            compare_game_steps.play(run)
        except StopPlay:
            pass
    finally:
        for side in run.sides:
            side.close()
    return report, run


def write_output(options, report: Report, run: Run) -> str:
    lines = ["# Steps"]
    lines += [f"{label} | calls: {kinds}" for label, kinds in run.steps]
    lines += ["", "# Items (steps at which each happened)"]
    for item, done in run.items.items():
        lines.append(f"{item} | rust {','.join(done['rust']) or 'NEVER'} | go {','.join(done['go']) or 'NEVER'}")
    lines += ["", "# Problems of the Game script", *(run.problems or ["none"])]
    lines += ["", "# Stored LLM messages", run.records]
    lines += ["", "# Most rows compared at one step", *(f"{name}: {n}" for name, n in run.stored_rows.items())]
    lines += ["", f"# Differences ({len(report.groups)} groups)", report.summary()]
    text = "\n".join(lines) + "\n"
    (options.out / "comparison.txt").write_text(text, encoding="utf-8")
    (options.out / "transcript.txt").write_text("\n".join(run.transcript) + "\n", encoding="utf-8")
    return text


def prove(options, baseline: Report) -> bool:
    """Break one side on purpose and show that the comparison goes red at that step."""
    proven = True
    for what, key in (("one canned answer changed for Go only", "reply"),
                      ("one field dropped from one Go state", "state")):
        step = options.sabotage_reply_step if key == "reply" else options.sabotage_state_step
        report, _ = play(options, {key: step})
        new = {label: groups - baseline.per_step.get(label, set()) for label, groups in report.per_step.items()}
        red = sorted((label for label, groups in new.items() if groups), key=lambda l: l.split()[0])
        first = int(red[0].split()[0]) if red else None
        shown = sorted(new[red[0]])[:3] if red else []
        print(f"PROOF {what} at step {step}: first new difference at step {first}: {shown}")
        proven = proven and first == step
    return proven


def main() -> int:
    # The steps file imports this script by name; it must get this module, not a second copy.
    sys.modules["compare_game"] = sys.modules[__name__]
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--go-repo", type=pathlib.Path, default=GO_REPO)
    parser.add_argument("--go-commit", default=GO_COMMIT)
    parser.add_argument("--rust-commit", default=RUST_COMMIT)
    parser.add_argument("--out", type=pathlib.Path, default=OUT)
    parser.add_argument("--prove", action="store_true", help="also prove that the comparison can fail")
    parser.add_argument("--sabotage-reply-step", type=int, default=5)
    parser.add_argument("--sabotage-state-step", type=int, default=9)
    parser.add_argument("--keep-worktree", action="store_true")
    options = parser.parse_args()
    options.out = options.out.resolve()
    proven = True
    try:
        prepare(options)
        if options.prove:
            baseline, _ = play(options)
            proven = prove(options, baseline)
        report, run = play(options)
        text = write_output(options, report, run)
        for side in ("rust", "go"):  # one file per database, without its write-ahead log
            connection = sqlite3.connect(options.out / f"{side}.db")
            connection.execute("PRAGMA journal_mode=DELETE")
            connection.close()
            (options.out / f"{side}.db.lock").unlink(missing_ok=True)
        print(text[text.index("# Items"):])
        print(f"wrote {options.out}/comparison.txt, transcript.txt, rust.db, go.db, go-export.json")
        print("COMPARE " + ("EQUAL" if not report.groups else f"DIFFERENT ({len(report.groups)} groups)"))
        if run.problems or not proven:
            print(f"SCRIPT PROBLEMS: {len(run.problems)}; proofs hold: {proven}")
            return 2
        return 1 if report.groups else 0
    finally:
        if not options.keep_worktree:
            rp.remove_worktree(rp.repo_root(), RUST_WORKTREE)


if __name__ == "__main__":
    sys.exit(main())
