#!/usr/bin/env python3
"""Run the Playwright browser tests inside `scripts/browser_slot.py`.

    python3 tests/browser/run.py                     # all tests
    python3 tests/browser/run.py -g "SCENARIO"       # arguments go to `playwright test`

`CHRONICLER_BROWSER` selects `split` (default), `chromium`, or `lightpanda`.
First run requires `npm ci && npx playwright install chromium-headless-shell` in `tests/browser/`, plus
`mise install` for the pinned Lightpanda binary.
"""
import os
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.join(HERE, "..", "..", "scripts"))
import browser_slot  # noqa: E402

DEFAULT_BROWSER = "split"

def browser_setup() -> str:
    return os.environ.get("CHRONICLER_BROWSER") or DEFAULT_BROWSER


def lightpanda_binary():
    found = os.environ.get("CHRONICLER_LIGHTPANDA")
    if not found:
        try:
            folder = subprocess.check_output(
                ["mise", "where", "http:lightpanda"], cwd=HERE, text=True, stderr=subprocess.DEVNULL
            )
        except (OSError, subprocess.CalledProcessError):
            return None
        found = os.path.join(folder.strip(), "lightpanda")
    return os.path.abspath(found) if os.path.isfile(found) else None


def missing_lightpanda():
    setup = browser_setup()
    if setup == "chromium" or lightpanda_binary():
        return None
    named = os.environ.get("CHRONICLER_LIGHTPANDA")
    fix = f"CHRONICLER_LIGHTPANDA names no file: {named}" if named else "run 'mise install'"
    return f"Lightpanda is missing (CHRONICLER_BROWSER={setup}): {fix}"


def ensure_node_modules() -> None:
    target = os.path.join(HERE, "node_modules")
    if os.path.exists(target) or os.path.islink(target):
        return
    try:
        git_dir = subprocess.check_output(
            ["git", "rev-parse", "--path-format=absolute", "--git-dir"],
            cwd=HERE,
            text=True,
            stderr=subprocess.DEVNULL,
        ).strip()
        common_dir = subprocess.check_output(
            ["git", "rev-parse", "--path-format=absolute", "--git-common-dir"],
            cwd=HERE,
            text=True,
            stderr=subprocess.DEVNULL,
        ).strip()
    except (OSError, subprocess.CalledProcessError):
        return
    if not git_dir or not common_dir or git_dir == common_dir:
        return
    main_root = os.path.dirname(common_dir)
    main_modules = os.path.join(main_root, "tests", "browser", "node_modules")
    if not os.path.isdir(os.path.join(main_modules, "@playwright", "test")):
        return
    try:
        os.symlink(main_modules, target)
    except FileExistsError:
        pass


def _images_status() -> str:
    try:
        return subprocess.check_output(
            ["git", "status", "--porcelain", "--", "data/images"],
            cwd=os.path.join(HERE, "..", ".."),
            text=True,
        )
    except (OSError, subprocess.CalledProcessError):
        return ""


def main() -> int:
    ensure_node_modules()
    if not os.path.isdir(os.path.join(HERE, "node_modules", "@playwright", "test")):
        print("tests/browser has no node_modules: run `npm ci && npx playwright install chromium-headless-shell` there first", file=sys.stderr)
        return 2
    env = dict(os.environ)
    setup = env["CHRONICLER_BROWSER"] = browser_setup()
    missing = missing_lightpanda()
    if missing:
        print(missing, file=sys.stderr)
        return 2
    if setup != "chromium":
        env["CHRONICLER_LIGHTPANDA"] = lightpanda_binary()
    go_bin = os.path.expanduser("~/.local/go/bin")
    if os.path.isdir(go_bin):
        env["PATH"] = go_bin + os.pathsep + env["PATH"]
    images_before = _images_status()
    asked = time.monotonic()
    with browser_slot.hold("go repo browser tests"):
        print(f"browser slot: waited {time.monotonic() - asked:.1f} s", flush=True)
        started = time.monotonic()
        code = subprocess.run(
            ["npx", "--no-install", "playwright", "test", *sys.argv[1:]], cwd=HERE, env=env
        ).returncode
        print(f"playwright: exit {code}, ran {time.monotonic() - started:.1f} s", flush=True)
    images_after = _images_status()
    if images_after != images_before:
        print("browser tests changed data/images/ (it is linked, so a test wrote through it):", file=sys.stderr)
        print(images_after, file=sys.stderr, end="")
        return code or 1
    return code


if __name__ == "__main__":
    sys.exit(main())
