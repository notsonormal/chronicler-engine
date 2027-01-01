#!/usr/bin/env python3
"""Lets scripts/gate.py skip a slow step that already passed with the same inputs.

The steps are `browser`, `race`, `rapid`, and `traces`. `browser`, `rapid`, and `traces` have
no cache of their own. `race` avoids re-running `go test -race` on non-guardrail packages
for 7 days.

    key=$(python3 scripts/gate_reuse.py check <step> <command...>)   # exit 0: a pass is stored, skip the step
    python3 scripts/gate_reuse.py store <step> "$key" <start> <command...>   # it passed; start: date +%s.%N
    python3 scripts/gate_reuse.py forget <step> "$key"             # the step failed

What the key cannot name (a missing browser, a Go workspace) has no key, and then the step runs.

A reuse gives up what only a second run of the same inputs can find: a random failure, and for the
rapid suites a failure on new random cases.

CHRONICLER_GATE_REUSE=0 runs every step, and CHRONICLER_FORCE_TRACES=1 runs `traces`.
CHRONICLER_GATE_REUSE_DIR moves the stored passes.
"""

import contextlib
import hashlib
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MAX_AGE_SECS = 7 * 24 * 3600

SHARED_NOT_READ = (
    r"[.]agents/skills/|[^/]+\.md$|docs/|\.golangci\.yml$"
    r"|scripts/(hooks/|changed\.py$|clean_images\.go$|gate_slot\.py$"
    r"|gen_diagrams\.py$|public_check\.py$|release\.py$|tla_verify\.py$|trim_go_cache\.py$)"
)
GO_TEST_STEPS_DO_NOT_READ = (
    SHARED_NOT_READ + r"|tests/browser/|scripts/(browser_slot\.py|slot\.py|small_images\.go)$"
)
# scripts/gate.py is read: an edit to the browser step or its command must change the key.
BROWSER_ONLY_NOT_READ = (
    r"models/|internal/guardrails/|internal/testkit/|.*_test\.go$"
    r"|scripts/(gated_tests\.go|tlc_check\.py|trace_to_tla\.py)$"
)
# internal/testkit/ is not in the engine that the browser tests start: the guardrail
# TestTheImportsFollowTheLayers refuses it outside test files ("only a test file imports testkit"),
# and it runs in every gate.
# internal/guardrails runs uncached in scripts/gate.py so it always checks root *.md, docs/,
# .agents/skills/, scripts/hooks/, and tests/browser/.
NOT_READ = {
    "browser": SHARED_NOT_READ + "|" + BROWSER_ONLY_NOT_READ,
    "race": GO_TEST_STEPS_DO_NOT_READ + r"|scripts/(gated_tests\.go|tlc_check\.py|trace_to_tla\.py)$",
    "rapid": GO_TEST_STEPS_DO_NOT_READ + r"|scripts/(tlc_check\.py|trace_to_tla\.py)$",
    "traces": GO_TEST_STEPS_DO_NOT_READ,
}
NOT_WALKED = {"tmp", "db", "tests/browser/node_modules", "tests/browser/test-results", "tests/browser/playwright-report"}

ENV_NAMES = re.compile(
    r"(CHRONICLER_|JOBSUITE_|STORESUITE_|CGO_|GO|PW_|PWDEBUG|PWTEST|PLAYWRIGHT_|npm_config_(playwright|pw)|NODE_|LC_|XDG_|FONTCONFIG|LD_|LIGHTPANDA|TLC_|_?JAVA_|JDK_|CHROME_|SELENIUM_)\w*"
    r"|CC|CXX|CI|DEBUG|FORCE_COLOR|NO_COLOR|LANG|LANGUAGE|TZ|TMPDIR|HOME|DISPLAY|(?i:(https?|all|no)_proxy)"
)
ENV_IGNORED = re.compile(
    r"CHRONICLER_(GATE_SLOT|BROWSER_SLOT|GATE_REUSE|FORCE_TRACES|EXTRA_DATA_DIRS)\w*|GOROOT|GOBIN|GOPATH|GOCACHE|GOMODCACHE"
)


class Unknown(Exception):
    pass


def output(*command: str) -> str:
    done = subprocess.run(command, cwd=ROOT, capture_output=True, text=True, check=True)
    return done.stdout.strip()


def content(path) -> str:
    with open(path, "rb") as file:
        return hashlib.file_digest(file, "sha256").hexdigest()


def stats(folder) -> list:
    found = []
    for parent, _, names in os.walk(folder):
        for name in names:
            path = os.path.join(parent, name)
            try:
                stat = os.stat(path)
            except OSError:
                continue
            found.append((os.path.relpath(path, folder), stat.st_size, stat.st_mtime_ns))
    return sorted(found)


def checkout_paths(step: str):
    not_read = re.compile(NOT_READ[step])
    for parent, folders, names in os.walk(ROOT):
        relative = Path(parent).relative_to(ROOT)
        walked = []
        for folder in folders:
            path = (relative / folder).as_posix()
            if folder in (".git", "__pycache__") or path in NOT_WALKED:
                continue
            if os.path.islink(ROOT / path):
                raise Unknown(f"{path} is a linked folder, so the key cannot name its files")
            walked.append(folder)
        folders[:] = walked
        for name in names:
            path = (relative / name).as_posix()
            if name != ".git" and not not_read.match(path) and os.path.isfile(ROOT / path):
                yield path


def checkout_files(step: str) -> list:
    found = []
    for path in checkout_paths(step):
        name, stat = os.path.basename(path), os.stat(ROOT / path)
        if name.startswith(".env") and not name.endswith(".example"):  # .env holds secrets, so key on its stat only
            found.append((path, stat.st_size, stat.st_mtime_ns))
        else:
            found.append((path, content(ROOT / path), stat.st_mode & 0o111))
    return sorted(found)


def go_toolchains() -> list:
    """Matches tests/browser/run.py, which prepends ~/.local/go/bin/go ahead of PATH."""
    if re.search(r"=>\s*[./]", (ROOT / "go.mod").read_text()):
        raise Unknown("go.mod replaces a module with a folder")
    found = []
    for go in (shutil.which("go"), os.path.expanduser("~/.local/go/bin/go")):
        if not go or not os.path.isfile(go):
            continue
        env = json.loads(output(go, "env", "-json", "GOVERSION", "GOFLAGS", "GOOS", "GOARCH", "GOAMD64",
                                "GOEXPERIMENT", "GODEBUG", "GOFIPS140", "GOWORK", "CGO_ENABLED", "CC",
                                "CXX", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_LDFLAGS"))
        if env["GOWORK"] not in ("", "off"):
            raise Unknown("a go.work file adds modules")
        if env["CGO_ENABLED"] == "1":
            env["compiler"] = output(*env["CC"].split(), "--version")
        found.append(env)
    return found


def browser_runner():
    sys.path.insert(0, str(ROOT / "tests" / "browser"))
    import run

    return run


def program(path, name: str) -> str:
    if not path:
        raise Unknown(f"no {name} binary")
    return content(path)


def playwright_chromium() -> list:
    cache = os.environ.get("XDG_CACHE_HOME") or os.path.expanduser("~/.cache")
    store = Path(os.environ.get("PLAYWRIGHT_BROWSERS_PATH") or Path(cache) / "ms-playwright")
    builds = sorted(store.glob("chromium*"))
    if not builds:
        raise Unknown(f"no Chromium build in {store}")
    return [(build.name, stats(build)) for build in builds]


BROWSERS = {
    "lightpanda": lambda run: program(run.lightpanda_binary(), "lightpanda"),
}
BROWSER_MIXES = {"chromium": (), "split": ("lightpanda",)}


def browser_inputs() -> dict:
    run = browser_runner()
    setup = run.browser_setup()
    names = BROWSER_MIXES.get(setup, (setup,))
    unknown = [name for name in names if name not in BROWSERS]
    if unknown:
        raise Unknown(f"CHRONICLER_BROWSER names no known browser: {setup}")
    run.ensure_node_modules()
    modules = ROOT / "tests" / "browser" / "node_modules"
    if not modules.is_dir():
        raise Unknown("tests/browser has no node_modules")
    return {
        "chromium": playwright_chromium(),
        "browsers": {name: BROWSERS[name](run) for name in names},
        "node": output("node", "--version"),
        "node_modules": stats(os.path.realpath(modules)),
    }


def java_inputs() -> dict:
    java = Path(output("mise", "where", "java"))
    jar = Path(output("mise", "where", "http:tla2tools")) / "tla2tools.jar"
    return {"java": (java / "release").read_text(), "tlc": content(jar)}


def engine_dotenv():
    """The first .env the browser test engine finds above its folder or its binary; stat only, since .env holds secrets."""
    temp = Path(tempfile.gettempdir())
    for folder in (temp, *temp.parents, ROOT / "tmp", ROOT, *ROOT.parents):
        try:
            stat = os.stat(folder / ".env")
        except OSError:
            continue
        return (stat.st_size, stat.st_mtime_ns)
    return None


def system() -> dict:
    home = Path.home()
    harper = [shutil.which("harper-ls"), str(ROOT / "tmp" / "harper-ls")]
    fonts = ["/etc/fonts", "/usr/share/fonts", "/usr/local/share/fonts", home / ".fonts",
             home / ".local/share/fonts", home / ".config/fontconfig"]
    return {
        "kernel": (os.uname().release, os.uname().machine),
        "python": sys.version,
        "packages": [content(p) for p in ("/var/lib/dpkg/status", "/etc/localtime") if os.path.exists(p)],
        "fonts": [stats(folder) for folder in fonts],
        "harper-ls": [content(p) for p in harper if p and os.path.isfile(p)],
    }


def key_of(step: str, command: list) -> str:
    inputs = {
        "step": step,
        "files": checkout_files(step),
        "go": go_toolchains(),
        "system": system(),
        "env": sorted(
            (name, value)
            for name, value in os.environ.items()
            if ENV_NAMES.fullmatch(name) and not ENV_IGNORED.fullmatch(name)
        ),
    }
    if step == "browser":
        inputs.update(browser_inputs())
        inputs["dotenv"] = engine_dotenv()
        inputs["command"] = command
    if step == "traces":
        inputs.update(java_inputs())
    return hashlib.sha256(json.dumps(inputs, sort_keys=True).encode()).hexdigest()


def passes_of(step: str) -> Path:
    cache = os.environ.get("XDG_CACHE_HOME") or os.path.expanduser("~/.cache")
    default = Path(cache) / "chronicler-engine-go" / "gate-passes"
    return Path(os.environ.get("CHRONICLER_GATE_REUSE_DIR") or default) / step


def say(text: str) -> None:
    print(f"reuse: {text}", file=sys.stderr, flush=True)


def unaffected(step: str, changed: list[str]) -> bool:
    if not changed:
        return False
    pattern = re.compile(NOT_READ[step])
    return all(pattern.match(path) for path in changed)


def lookup(step: str, command: list) -> tuple[bool, str]:
    key = key_of(step, command)
    if os.environ.get("CHRONICLER_GATE_REUSE") == "0":
        say("off (CHRONICLER_GATE_REUSE=0)")
        return False, key
    if step == "traces" and os.environ.get("CHRONICLER_FORCE_TRACES") == "1":
        say("a stored pass does not count: CHRONICLER_FORCE_TRACES=1 runs trace validation")
        return False, key
    try:
        stored = json.loads((passes_of(step) / key).read_text())
    except (OSError, ValueError):
        return False, key
    if time.time() - stored["time"] > MAX_AGE_SECS:
        return False, key
    when = time.strftime("%Y-%m-%d %H:%M UTC", time.gmtime(stored["time"]))
    say(f"skipped, the same inputs passed at commit {stored['commit']} on {when} "
        f"in {stored['checkout']} ({stored['seconds']} s); CHRONICLER_GATE_REUSE=0 runs it")
    return True, key


def check(step: str, command: list) -> int:
    hit, key = lookup(step, command)
    print(key)
    return 0 if hit else 1


def run_with_reuse(step: str, command: list, fn) -> None:
    started = time.time()
    key = ""
    try:
        hit, key = lookup(step, command)
        if hit:
            return
    except Exception as error:  # a broken key must never fail the gate or skip a step
        detail = getattr(error, "stderr", None) or error
        say(f"not used for this step: {str(detail).strip()}")

    try:
        fn()
    except Exception:
        if key:
            with contextlib.suppress(Exception):
                (passes_of(step) / key).unlink(missing_ok=True)
        raise

    if key:
        try:
            store(step, key, started, command)
        except Exception as error:
            detail = getattr(error, "stderr", None) or error
            say(f"not used for this step: {str(detail).strip()}")


def store_record(folder: Path, name: str, record: dict) -> None:
    folder.mkdir(parents=True, exist_ok=True)
    part = folder / f".{name}.{os.getpid()}"
    part.write_text(json.dumps(record))
    part.replace(folder / name)


def changed_since(started: float, paths: list) -> bool:
    for path in paths:
        try:
            if os.stat(ROOT / path).st_ctime > started:
                return True
        except OSError:
            return True
    return False


def store(step: str, key: str, started: float, command: list) -> None:
    seconds = int(time.time() - started)
    # A file that changed and changed back has the same content, and a new time of change.
    if key_of(step, command) != key or changed_since(started, checkout_paths(step)):
        say("the inputs changed while the step ran: this pass is not stored")
        return
    commit = output("git", "rev-parse", "--short", "HEAD")
    if output("git", "status", "--porcelain"):
        commit += " with uncommitted changes"
    record = {"commit": commit, "time": time.time(), "checkout": str(ROOT), "seconds": seconds}
    folder = passes_of(step)
    store_record(folder, key, record)
    for path in folder.iterdir():
        if time.time() - path.stat().st_mtime > MAX_AGE_SECS:
            path.unlink(missing_ok=True)


def main(args: list) -> int:
    if len(args) < 2 or args[0] not in ("check", "store", "forget") or args[1] not in NOT_READ:
        print(__doc__, file=sys.stderr)
        return 2
    action, step, rest = args[0], args[1], args[2:]
    try:
        if action == "check":
            return check(step, rest)
        key = rest[0]
        if not key:
            return 0
        if action == "store":
            store(step, key, float(rest[1]), rest[2:])
        else:
            (passes_of(step) / key).unlink(missing_ok=True)
        return 0
    except Exception as error:  # a broken key must never fail the gate or skip a step
        detail = getattr(error, "stderr", None) or error
        say(f"not used for this step: {str(detail).strip()}")
        return 1 if action == "check" else 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
