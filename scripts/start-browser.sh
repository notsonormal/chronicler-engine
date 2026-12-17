#!/usr/bin/env bash
# Start a headless Chrome with remote debugging on a fixed port, for the two
# browser toolchains of `.agents/skills/chronicler-ui-investigator/`:
#   - the `chrome_devtools_*` tools attach to http://127.0.0.1:$CDP_PORT;
#   - `scripts/cdp.mjs` finds the browser through a DevToolsActivePort file.
# The same script serves both machines (the `minipc` container and `wsl`).
#
# Chrome writes DevToolsActivePort only with a dynamic port, and the tools need
# a fixed one, so the script writes the file itself from the live endpoint.
# Chrome refuses remote debugging on its default profile, so it gets its own.
#
# Usage: scripts/start-browser.sh [--restart]
#   Without --restart, a Chrome that already answers on the port is kept, so a
#   second agent does not kill the first one's browser. --restart replaces it,
#   for a wedged page.
set -euo pipefail

PORT="${CDP_PORT:-9222}"
PROFILE="${CDP_PROFILE:-/tmp/pi-chrome-devtools}"
PORT_FILE="${CDP_PORT_FILE:-$HOME/.config/google-chrome/DevToolsActivePort}"
BIN="${CDP_CHROME:-$(command -v google-chrome || command -v chromium || true)}"
LOG="${CDP_LOG:-/tmp/chrome-launch.log}"
# headless=new reserves 143 px of window frame: 943 px gives a 1280x800 viewport.
WINDOW="${CDP_WINDOW:-1280,943}"

endpoint_ws_path() {
  # Both substitutions tolerate failure: under `set -e` and `pipefail`, a bare
  # assignment from a failed pipeline would end the script.
  local body
  body=$(curl -s -m 2 "http://127.0.0.1:${PORT}/json/version" 2>/dev/null || true)
  printf '%s' "$body" |
    sed -n 's#.*"webSocketDebuggerUrl":[[:space:]]*"ws://[^/]*\(/devtools/browser/[^"]*\)".*#\1#p' || true
}

write_port_file() {
  mkdir -p "$(dirname "$PORT_FILE")"
  printf '%s\n%s\n' "$PORT" "$1" >"$PORT_FILE"
  echo "Chrome ready on 127.0.0.1:${PORT}"
  echo "profile            -> ${PROFILE}"
  echo "DevToolsActivePort -> ${PORT_FILE}"
}

if [ "${1:-}" != "--restart" ]; then
  ws=$(endpoint_ws_path)
  if [ -n "$ws" ]; then
    write_port_file "$ws"
    exit 0
  fi
fi

if [ -z "$BIN" ]; then
  echo "No google-chrome or chromium on PATH; set CDP_CHROME" >&2
  exit 1
fi

rm -f "$PORT_FILE"
for pid in $(pgrep -f "user-data-dir=${PROFILE}" 2>/dev/null || true); do
  kill "$pid" 2>/dev/null || true
done
sleep 1
rm -rf "$PROFILE"
mkdir -p "$PROFILE"

# --no-sandbox and --disable-dev-shm-usage are what the container needs; they
# are harmless on wsl.
setsid nohup "$BIN" \
  --headless=new \
  --window-size="$WINDOW" \
  --no-sandbox \
  --disable-gpu \
  --disable-dev-shm-usage \
  --no-first-run \
  --remote-debugging-port="$PORT" \
  --user-data-dir="$PROFILE" \
  about:blank >"$LOG" 2>&1 &
disown

for _ in $(seq 1 30); do
  ws=$(endpoint_ws_path)
  if [ -n "$ws" ]; then
    write_port_file "$ws"
    exit 0
  fi
  sleep 1
done

echo "Chrome did not expose CDP on port ${PORT}; see ${LOG}" >&2
exit 1
