#!/usr/bin/env python3
"""Record Rust model requests and the worlds page through a fake model server.

Usage:
  record_prompts.py <commit> <out_dir> [--compare <reference_dir>]
  record_prompts.py --start-cmd "<command>" <out_dir> [--compare <reference_dir>]

The program is started once per scenario with a fresh database and a fake OpenAI
compatible server as its provider. No real model or API key is used. The start
command may use {python}, {host}, {port}, {db}, {world}, {persona}, {seed_dir},
{seed_args} and {data}; see README.md. With --start-cmd, --data-dir and a
seeded scenario, {data} is a temporary folder that symlinks the shipped data and
adds the seed files.
"""

from __future__ import annotations

import argparse
import copy
import html
import http.server
import json
import os
import pathlib
import re
import shlex
import shutil
import signal
import socket
import subprocess
import sys
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request

HERE = pathlib.Path(__file__).resolve().parent
DEFAULT_WORKTREE = pathlib.Path("/workspace/worktrees/chronicler-engine/record-prompts")
TMP_ROOT = pathlib.Path("/tmp/record-prompts")


def repo_root() -> pathlib.Path:
    for parent in HERE.parents:
        if (parent / ".git").exists():
            return parent
    raise SystemExit("cannot find the Rust repository above this script")


def free_port() -> int:
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as sock:
        sock.bind(("127.0.0.1", 0))
        return int(sock.getsockname()[1])


def classify_request(body: dict) -> str:
    messages = body.get("messages") or []
    contents = [m.get("content", "") for m in messages if isinstance(m, dict)]
    first = str(contents[0]) if contents else ""
    joined = "\n".join(str(c) for c in contents)
    if "<ObjectiveCheck>" in joined:
        return "objective_check"
    if "<AvailableRooms>" in joined or "You are a scene quantifier" in first:
        return "quantifier"
    if "<PreviousEntry>" in joined and "<Messages>" in joined or "You write the memory entries" in first:
        return "memory"
    if (
        "Based on the scene above, respond with options" in joined
        or "You write pickable next-turn options" in first
        or "pickable next-action options" in first
        or "Options Generator" in first
    ):
        return "options"
    return "narration"


class FakeModel:
    def __init__(self, replies: dict[str, list[str]]):
        self.queues = {key: list(values) for key, values in replies.items()}
        self.calls: list[dict] = []
        self.errors: list[str] = []
        self.lock = threading.Lock()

    def handle(self, body: dict, raw: bytes = b"") -> tuple[int, dict]:
        kind = classify_request(body)
        with self.lock:
            index = len(self.calls)
            queue = self.queues.setdefault(kind, [])
            reply_text = None
            if queue:
                reply_text = queue.pop(0)
            elif kind == "objective_check":
                # No Objective is done. A program that does not make this call records the same.
                reply_text = "[]"
            else:
                kinds = [(call["index"], call["kind"]) for call in self.calls]
                message = (
                    f"no queued {kind} reply for call {index} (earlier calls {kinds}): "
                    f"{json.dumps(body)[:300]}"
                )
                self.errors.append(message)
            self.calls.append(
                {
                    "index": index,
                    "kind": kind,
                    "body": body,
                    "reply": reply_text,
                }
            )
        if reply_text is None:
            return 500, {"error": {"message": self.errors[-1]}}
        return 200, {
            "id": f"fake-{index}",
            "object": "chat.completion",
            "choices": [
                {
                    "index": 0,
                    "message": {"role": "assistant", "content": reply_text},
                    "finish_reason": "stop",
                }
            ],
        }

    def call_count(self) -> int:
        with self.lock:
            return len(self.calls)


def make_mock_server(fake: FakeModel):
    class Handler(http.server.BaseHTTPRequestHandler):
        def do_POST(self):
            length = int(self.headers.get("Content-Length", "0"))
            raw = self.rfile.read(length)
            try:
                body = json.loads(raw.decode("utf-8"))
                status, payload = fake.handle(body, raw)
            except Exception as exc:  # malformed body must fail the recording loudly
                status, payload = 400, {"error": {"message": str(exc)}}
            data = json.dumps(payload).encode("utf-8")
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def do_GET(self):
            data = b'{"data":[]}'
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(data)))
            self.end_headers()
            self.wfile.write(data)

        def log_message(self, fmt, *args):
            return

    server = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Handler)
    server.daemon_threads = True
    thread = threading.Thread(target=server.serve_forever, daemon=True)
    thread.start()
    return server, thread


def http_request(
    base: str,
    method: str,
    path: str,
    form: dict | None = None,
    active_game: str | None = None,
    timeout: float = 30.0,
) -> tuple[int, bytes, dict]:
    url = base + path
    data = None
    headers = {}
    if form is not None:
        cleaned = {str(k): str(v) for k, v in form.items() if v is not None}
        data = urllib.parse.urlencode(cleaned).encode("utf-8")
        headers["Content-Type"] = "application/x-www-form-urlencoded"
    if active_game:
        headers["X-Chronicler-Game"] = str(active_game)
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return response.status, response.read(), dict(response.headers.items())
    except urllib.error.HTTPError as exc:
        return exc.code, exc.read(), dict(exc.headers.items())


def active_game_from(base: str) -> str | None:
    status, _, headers = http_request(base, "GET", "/screen?parts=header")
    if status != 200:
        raise RuntimeError(f"GET /screen?parts=header returned {status}")
    lowered = {k.lower(): v for k, v in headers.items()}
    game_id = lowered.get("x-game")
    if game_id is None:
        raise RuntimeError("GET /screen?parts=header did not return X-Game")
    return game_id


def wait_ready(base: str, proc: subprocess.Popen, log_path: pathlib.Path, timeout: float = 1800.0) -> None:
    deadline = time.monotonic() + timeout
    started = time.monotonic()
    last_note = started
    while time.monotonic() < deadline:
        if proc.poll() is not None:
            raise RuntimeError(
                f"server exited with status {proc.returncode} before it was ready\n{log_tail(log_path)}"
            )
        try:
            status, _, _ = http_request(base, "GET", "/screen?parts=header", timeout=2.0)
            if status == 200:
                return
        except (urllib.error.URLError, OSError):
            pass
        now = time.monotonic()
        if now - last_note > 30:
            print(f"  still waiting for server ({int(now - started)}s)...", flush=True)
            last_note = now
        time.sleep(0.1)
    raise RuntimeError(f"server did not become ready in {timeout}s\n{log_tail(log_path)}")


def log_tail(path: pathlib.Path, lines: int = 40) -> str:
    try:
        text = path.read_text(errors="replace").splitlines()
        return "\n".join(text[-lines:])
    except OSError:
        return "(no server log)"


def wait_job(
    fake: FakeModel,
    before_calls: int,
    base: str,
    active_game: str | None,
    timeout: float = 120.0,
    step_label: str = "",
) -> None:
    """Wait until the request's Job is done: it appeared busy or made calls, and is idle again."""
    deadline = time.monotonic() + timeout
    start = time.monotonic()
    seen_busy = False
    while time.monotonic() < deadline:
        if fake.errors:
            raise RuntimeError(fake.errors[0])
        status, body, _ = http_request(base, "GET", "/debug/is_busy", active_game=active_game)
        if status != 200:
            raise RuntimeError(f"GET /debug/is_busy returned {status}: {body[:200]!r}")
        busy_text = body.decode("utf-8", errors="replace").strip()
        if busy_text not in ("true", "false"):
            raise RuntimeError(f"/debug/is_busy returned {busy_text!r}")
        if busy_text == "true":
            seen_busy = True
        elif seen_busy or fake.call_count() > before_calls:
            return
        elif time.monotonic() - start > 0.5:
            # A synchronous request (settings, delete) has no Job and made no model call.
            return
        time.sleep(0.02)
    raise RuntimeError(f"job did not finish after {step_label}")


def story_rows(base: str, active_game: str | None) -> list[dict]:
    status, body, _ = http_request(base, "GET", "/debug/state", active_game=active_game)
    if status != 200:
        raise RuntimeError(f"GET /debug/state returned {status}: {body[:200]!r}")
    data = json.loads(body.decode("utf-8"))
    rows = data.get("narration_history_tail") or []
    return sorted(rows, key=lambda row: int(row.get("id", 0)))


KIND_NAMES = {
    "narration": "Narration",
    "opening_narration": "Narration",
    "event_narration": "EventNarration",
    "typed_input": "TypedInput",
    "impersonate_input": "ImpersonateInput",
    "Narration": "Narration",
    "OpeningNarration": "Narration",
    "EventNarration": "EventNarration",
    "TypedInput": "TypedInput",
    "ImpersonateInput": "ImpersonateInput",
}


def kind_name(row: dict) -> str:
    kind = row.get("kind")
    if isinstance(kind, str):
        return KIND_NAMES.get(kind, kind)
    if isinstance(kind, dict) and kind:
        return KIND_NAMES.get(next(iter(kind)), next(iter(kind)))
    return ""


def resolve_value(value: str, base: str, active_game: str | None) -> str:
    if not isinstance(value, str) or not value.startswith("$"):
        return value
    rows = story_rows(base, active_game)
    if value == "$last_message":
        if not rows:
            raise RuntimeError("no story rows for $last_message")
        return str(rows[-1]["id"])
    if value == "$last_narration":
        narrations = [row for row in rows if kind_name(row) == "Narration"]
        if not narrations:
            raise RuntimeError("no Narration row for $last_narration")
        return str(narrations[-1]["id"])
    if value == "$last_event_narration":
        events = [row for row in rows if kind_name(row) == "EventNarration"]
        if not events:
            raise RuntimeError("no EventNarration row for $last_event_narration")
        return str(events[-1]["id"])
    if value == "$game":
        if active_game is None:
            raise RuntimeError("no active game for $game")
        return active_game
    raise RuntimeError(f"unknown token {value!r}")


def display_name(base: str, active_game: str) -> str:
    status, body, _ = http_request(
        base, "GET", f"/fragment/games/{active_game}/settings", active_game=active_game
    )
    if status != 200:
        raise RuntimeError(f"GET settings fragment returned {status}: {body[:200]!r}")
    match = re.search(r'name="display_name"[^>]*value="([^"]*)"', body.decode("utf-8", errors="replace"))
    if not match:
        raise RuntimeError("could not read display_name from settings fragment")
    return html.unescape(match.group(1))


def materialize_seed(state: dict, dest: pathlib.Path) -> None:
    world = copy.deepcopy(state["world"])
    world_id = world.get("id") or world.get("key")
    if not world_id:
        raise RuntimeError("seed state world has no id")
    world_dir = dest / "worlds" / world_id
    world_dir.mkdir(parents=True, exist_ok=True)
    (world_dir / "world.json").write_text(json.dumps(world, ensure_ascii=False, indent=2), encoding="utf-8")
    map_file = world.get("map_file") or "map.json"
    if "map" in state:
        (world_dir / map_file).write_text(
            json.dumps(state["map"], ensure_ascii=False, indent=2), encoding="utf-8"
        )
    for key, filename in (("lorebook", "lorebook.json"), ("triggers", "triggers.json"), ("objectives", "objectives.json")):
        if key in state and state[key] is not None:
            (world_dir / filename).write_text(
                json.dumps(state[key], ensure_ascii=False, indent=2), encoding="utf-8"
            )
    if "characters" in state:
        chars_dir = dest / "characters" / (world.get("characters_dir") or world_id)
        chars_dir.mkdir(parents=True, exist_ok=True)
        for character in state["characters"]:
            char_id = character.get("id") or character.get("key")
            (chars_dir / f"{char_id}.json").write_text(
                json.dumps(character, ensure_ascii=False, indent=2), encoding="utf-8"
            )
    if "persona" in state:
        persona_dir = dest / "personas" / world_id
        persona_dir.mkdir(parents=True, exist_ok=True)
        (persona_dir / "leon.json").write_text(
            json.dumps(state["persona"], ensure_ascii=False, indent=2), encoding="utf-8"
        )


def overlay_shipped_data(shipped: pathlib.Path, dest: pathlib.Path) -> None:
    """Make a data folder that symlinks shipped data and can receive seed files."""
    dest.mkdir(parents=True, exist_ok=True)
    merged_dirs = {"worlds", "characters", "personas"}
    for entry in shipped.iterdir():
        target = dest / entry.name
        if entry.name in merged_dirs and entry.is_dir():
            target.mkdir(parents=True, exist_ok=True)
            for child in entry.iterdir():
                os.symlink(child.resolve(), target / child.name, target_is_directory=child.is_dir())
        else:
            os.symlink(entry.resolve(), target, target_is_directory=entry.is_dir())


def prepare_data_with_seed(shipped: pathlib.Path, state: dict, dest: pathlib.Path) -> pathlib.Path:
    overlay_shipped_data(shipped, dest)
    materialize_seed(state, dest)
    return dest


def load_inputs() -> dict:
    recordings = json.loads((HERE / "recordings.json").read_text(encoding="utf-8"))
    cache: dict[pathlib.Path, dict] = {}
    for scenario in recordings["scenarios"]:
        for key, value in list(scenario.items()):
            if key == "connection":
                continue
            if isinstance(value, str) and value.startswith("inputs/") and value.endswith(".json"):
                path = HERE / value
                if path not in cache:
                    cache[path] = json.loads(path.read_text(encoding="utf-8"))
                scenario[key] = cache[path]
            elif isinstance(value, str) and value.startswith("inputs/") and value.endswith(".txt"):
                scenario[key] = (HERE / value).read_text(encoding="utf-8")
        replies = scenario.get("replies", {})
        for queue_name, queue in list(replies.items()):
            new_queue = []
            for item in queue:
                if isinstance(item, dict) and "input" in item:
                    path = HERE / item["input"]
                    new_queue.append(path.read_text(encoding="utf-8"))
                else:
                    new_queue.append(item)
            replies[queue_name] = new_queue
        for step in scenario.get("steps", []):
            if isinstance(step.get("form"), dict):
                for field, value in list(step["form"].items()):
                    if isinstance(value, dict) and "input" in value:
                        path = HERE / value["input"]
                        step["form"][field] = path.read_text(encoding="utf-8")
    return recordings


def scenario_settings(scenario: dict, base_url: str) -> dict:
    conn = scenario["connection"]
    form = {
        "conn_name": conn["id"],
        "conn_provider": conn["provider"],
        "conn_model": conn["model"],
        "conn_api_key": "recorded",
        "conn_base_url": base_url + "/v1",
        "conn_call_timeout_secs": "",
        "conn_max_context_tokens": "" if conn.get("max_context_tokens") is None else str(conn["max_context_tokens"]),
        "conn_max_history_tokens": "" if conn.get("max_history_tokens") is None else str(conn["max_history_tokens"]),
        "conn_max_output_tokens": "" if conn.get("max_output_tokens") is None else str(conn["max_output_tokens"]),
        "conn_reasoning_effort": conn.get("reasoning_effort") or "",
    }
    if conn.get("single_user_message"):
        form["single_user_message"] = "true"
    return form


def edit_connection(base: str, scenario: dict, mock_port: int) -> None:
    conn_id = scenario["connection"]["id"]
    base_url = f"http://127.0.0.1:{mock_port}"
    form = scenario_settings(scenario, base_url)
    status, body, _ = http_request(base, "POST", f"/connections/{conn_id}/edit", form=form)
    if status >= 400 or body:
        raise RuntimeError(f"connection edit failed ({status}): {body[:500]!r}")


def post_game_settings(base: str, active_game: str, scenario_game_settings: dict) -> None:
    existing_name = display_name(base, active_game)
    form = {"display_name": scenario_game_settings.get("display_name") or existing_name}
    for key, value in scenario_game_settings.items():
        if key == "display_name":
            continue
        form[key] = value
    status, body, _ = http_request(
        base, "POST", f"/games/{active_game}/settings", form=form, active_game=active_game
    )
    if status >= 400 or body:
        raise RuntimeError(f"saving game settings failed ({status}): {body[:500]!r}")


def render_request(call: dict, format_name: str) -> bytes:
    body = call["body"]
    if format_name == "raw":
        return json.dumps(body, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    if format_name == "raw-messages":
        return json.dumps(
            {"messages": body["messages"]}, ensure_ascii=False, separators=(",", ":")
        ).encode("utf-8")
    if format_name == "pretty-all":
        return (json.dumps(body, ensure_ascii=True, indent=2) + "\n").encode("utf-8")
    if format_name == "pretty-escaped":
        obj = {"max_tokens": body["max_tokens"], "messages": body["messages"]}
        return json.dumps(obj, ensure_ascii=True, indent=2).encode("utf-8")
    if format_name == "pretty-escaped-nl":
        obj = {"max_tokens": body["max_tokens"], "messages": body["messages"]}
        return (json.dumps(obj, ensure_ascii=True, indent=2) + "\n").encode("utf-8")
    if format_name == "pretty-utf8-nl":
        obj = {"max_tokens": body["max_tokens"], "messages": body["messages"]}
        return (json.dumps(obj, ensure_ascii=False, indent=2) + "\n").encode("utf-8")
    raise RuntimeError(f"unknown format {format_name}")


def run_scenario(args, scenario: dict, work_dir: pathlib.Path) -> dict[str, bytes]:
    name = scenario["name"]
    print(f"scenario {name}", flush=True)
    scenario_dir = work_dir / name
    scenario_dir.mkdir(parents=True, exist_ok=True)
    seed_dir = None
    if "seed" in scenario:
        seed_dir = scenario_dir / "seed"
        materialize_seed(scenario["seed"], seed_dir)
    data_dir = args.data_dir
    if args.start_cmd and args.data_dir and "seed" in scenario:
        data_dir = prepare_data_with_seed(
            pathlib.Path(args.data_dir), scenario["seed"], scenario_dir / "data"
        )
    port = free_port()
    fake = FakeModel(scenario.get("replies", {}))
    server, server_thread = make_mock_server(fake)
    mock_port = int(server.server_address[1])
    db_path = scenario_dir / "capture.db"
    log_path = scenario_dir / "server.log"

    env = os.environ.copy()
    env.update(
        {
            "OPENCODE_GO_API_KEY": "recorded",
            "OPENROUTER_API_KEY": "recorded",
            "RUST_LOG": "warn",
            "NO_COLOR": "1",
        }
    )
    log_handle = log_path.open("wb")
    proc = None
    base = f"http://127.0.0.1:{port}"
    outputs: dict[str, bytes] = {}
    try:
        if args.start_cmd:
            values = {
                "python": sys.executable,
                "host": "127.0.0.1",
                "port": str(port),
                "db": str(db_path),
                "world": scenario["world"],
                "persona": scenario["persona"],
                "seed_dir": str(seed_dir) if seed_dir else "",
                "seed_args": f"--seed-dir {shlex.quote(str(seed_dir))}" if seed_dir else "",
                "data": str(data_dir) if data_dir else "",
            }
            command = shlex.split(args.start_cmd.format(**values))
            cwd = args.start_cwd or None
        else:
            command = [
                sys.executable,
                str(args.worktree / "build.py"),
                "run",
                "--",
                "--host",
                "127.0.0.1",
                "--port",
                str(port),
                "--db",
                str(db_path),
                "--world",
                scenario["world"],
                "--persona",
                scenario["persona"],
            ]
            if seed_dir:
                command += ["--seed-dir", str(seed_dir)]
            cwd = str(args.worktree)

        proc = subprocess.Popen(
            command,
            cwd=cwd,
            env=env,
            stdout=log_handle,
            stderr=subprocess.STDOUT,
            start_new_session=True,
        )
        wait_ready(base, proc, log_path)
        active_game = active_game_from(base)
        edit_connection(base, scenario, mock_port)
        active_game = active_game_from(base)
        if "game_settings" in scenario:
            post_game_settings(base, active_game, scenario["game_settings"])

        for step in scenario.get("steps", []):
            raw_path = step.get("path", "")
            path = raw_path.replace("$game", active_game or "")
            raw_form = step.get("form", {})
            resolved = {}
            for key, value in raw_form.items():
                if isinstance(value, str) and value.startswith("$"):
                    resolved[key] = resolve_value(value, base, active_game)
                else:
                    resolved[key] = value
            label = f"{name} {step.get('path', '')} {step.get('action', '')[:40]}"
            before_calls = fake.call_count()
            status, body, _ = http_request(
                base, "POST", path, form=resolved, active_game=active_game, timeout=60.0
            )
            if status >= 400 or body:
                raise RuntimeError(f"{label} failed ({status}): {body[:500]!r}")
            active_game = active_game_from(base)
            wait_job(fake, before_calls, base, active_game, step_label=label)
            if fake.errors:
                raise RuntimeError(fake.errors[0])

        if fake.errors:
            raise RuntimeError(fake.errors[0])

        for recording in scenario.get("recordings", []):
            capture = recording["capture"]
            if "screen" in capture:
                status, body, _ = http_request(
                    base, "GET", f"/screen?parts={capture['screen']}", active_game=active_game
                )
                if status != 200:
                    raise RuntimeError(f"GET screen {capture['screen']} returned {status}: {body[:300]!r}")
                if recording.get("format") == "page-without-times":
                    body = re.sub(rb"\b\d{2}:\d{2}\b", b"HH:MM", body)
                outputs[recording["output"]] = body
                continue
            kind = capture["kind"]
            occurrence = int(capture.get("occurrence", 0))
            matching = [call for call in fake.calls if call["kind"] == kind]
            if occurrence >= len(matching):
                raise RuntimeError(
                    f"{name}: no {kind} call #{occurrence} for {recording['output']} "
                    f"(have {len(matching)}; kinds {[(c['index'], c['kind']) for c in fake.calls]})"
                )
            outputs[recording["output"]] = render_request(matching[occurrence], recording["format"])
    finally:
        if proc is not None and proc.poll() is None:
            try:
                os.killpg(proc.pid, signal.SIGTERM)
            except ProcessLookupError:
                pass
            try:
                proc.wait(timeout=10)
            except subprocess.TimeoutExpired:
                try:
                    os.killpg(proc.pid, signal.SIGKILL)
                except ProcessLookupError:
                    pass
                proc.wait(timeout=5)
        server.shutdown()
        server.server_close()
        server_thread.join(timeout=5)
        log_handle.close()
    return outputs


def prepare_worktree(rust_repo: pathlib.Path, worktree: pathlib.Path, commit: str) -> None:
    subprocess.run(
        ["git", "-C", str(rust_repo), "rev-parse", "--verify", f"{commit}^{{commit}}"],
        check=True,
        stdout=subprocess.DEVNULL,
    )
    if worktree.exists():
        listed = subprocess.run(
            ["git", "-C", str(rust_repo), "worktree", "list", "--porcelain"],
            check=True,
            capture_output=True,
            text=True,
        ).stdout
        if str(worktree) in listed:
            subprocess.run(
                ["git", "-C", str(rust_repo), "worktree", "remove", "--force", str(worktree)],
                check=True,
            )
        elif any(worktree.iterdir()):
            raise SystemExit(f"refusing to remove non-worktree directory {worktree}")
        else:
            worktree.rmdir()
    worktree.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(
        ["git", "-C", str(rust_repo), "worktree", "add", "--detach", str(worktree), commit],
        check=True,
    )


def remove_worktree(rust_repo: pathlib.Path, worktree: pathlib.Path) -> None:
    if not worktree.exists():
        return
    subprocess.run(
        ["git", "-C", str(rust_repo), "worktree", "remove", "--force", str(worktree)],
        check=False,
    )
    if worktree.exists():
        shutil.rmtree(worktree, ignore_errors=True)
    subprocess.run(["git", "-C", str(rust_repo), "worktree", "prune"], check=False)


def compare_outputs(out_dir: pathlib.Path, reference_dir: pathlib.Path, expected_names: list[str]) -> bool:
    ok = True
    for name in expected_names:
        out_file = out_dir / name
        ref_file = reference_dir / name
        if not out_file.exists():
            print(f"MISSING {name} in {out_dir}")
            ok = False
            continue
        if not ref_file.exists():
            print(f"MISSING {name} in {reference_dir}")
            ok = False
            continue
        if out_file.read_bytes() == ref_file.read_bytes():
            print(f"MATCH {name}")
        else:
            print(f"DIFF {name}")
            ok = False
    return ok


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("commit", nargs="?")
    parser.add_argument("out_dir", nargs="?")
    parser.add_argument("--compare", metavar="REFERENCE_DIR")
    parser.add_argument("--start-cmd", help="start command for a program that serves the same HTTP forms")
    parser.add_argument("--start-cwd")
    parser.add_argument("--data-dir", help="value for {data} in --start-cmd")
    parser.add_argument("--worktree", type=pathlib.Path, default=DEFAULT_WORKTREE)
    parser.add_argument("--rust-repo", type=pathlib.Path, default=repo_root())
    parser.add_argument("--only", help="record only this scenario")
    parser.add_argument("--keep-worktree", action="store_true")
    args = parser.parse_args()

    if args.start_cmd:
        if args.out_dir is None and args.commit is not None:
            args.out_dir, args.commit = args.commit, None
        if args.out_dir is None:
            parser.error("--start-cmd needs an output folder")
    else:
        if args.commit is None or args.out_dir is None:
            parser.error("give a Rust commit and an output folder, or --start-cmd and an output folder")
    out_dir = pathlib.Path(args.out_dir).resolve()
    os.makedirs(TMP_ROOT, exist_ok=True)
    work_root = pathlib.Path(tempfile.mkdtemp(prefix="work-", dir=TMP_ROOT))
    all_outputs: dict[str, bytes] = {}
    try:
        recordings = load_inputs()
        scenarios = recordings["scenarios"]
        if args.only:
            scenarios = [s for s in scenarios if s["name"] == args.only]
            if not scenarios:
                raise SystemExit(f"no scenario named {args.only}")
        if not args.start_cmd:
            prepare_worktree(args.rust_repo, args.worktree, args.commit)
            print(f"worktree {args.worktree} at {args.commit}", flush=True)
        for scenario in scenarios:
            all_outputs.update(run_scenario(args, scenario, work_root))
        out_dir.mkdir(parents=True, exist_ok=True)
        for name, data in all_outputs.items():
            (out_dir / name).write_bytes(data)
        print(f"wrote {len(all_outputs)} files to {out_dir}")
        if args.compare:
            ok = compare_outputs(out_dir, pathlib.Path(args.compare), sorted(all_outputs))
            print("COMPARE " + ("EQUAL" if ok else "DIFFERENT"))
            return 0 if ok else 1
        return 0
    finally:
        shutil.rmtree(work_root, ignore_errors=True)
        if not args.start_cmd and not args.keep_worktree:
            remove_worktree(args.rust_repo, args.worktree)


if __name__ == "__main__":
    sys.exit(main())
