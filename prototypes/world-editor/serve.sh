#!/usr/bin/env bash
# PROTOTYPE, throwaway. Serves the World editor prototype with a Mock Connection and a scratch database.
#   prototypes/world-editor/serve.sh start | stop
set -euo pipefail
root=$(cd "$(dirname "$0")/../.." && pwd); run="$root/tmp/world-editor"; port=19440; pid="$run/server.pid"
stop() { if [ -f "$pid" ]; then kill "$(cat "$pid")" 2>/dev/null || true; rm -f "$pid"; sleep 0.5; fi; }
[ "${1:-start}" = stop ] && { stop; exit 0; }
stop; mkdir -p "$run"; rm -rf "$run/data" "$run"/chronicler.sqlite*
python3 "$root/prototypes/world-editor/make.py"
(cd "$root" && go build -o "$run/chronicler" ./cmd/chronicler)
cp -r "$root/data" "$run/data"; mv "$root/tmp/private-worlds.js" "$run/data/images/"
python3 - "$run/data/settings.json" <<'PY'
import json, sys
s = json.load(open(sys.argv[1]))
s["connections"] = [{"id": "mock", "name": "Mock", "provider": "Mock", "model": "mock-1", "max_context_tokens": 32768, "single_user_message": False}]
s["narration_connection_id"] = s["quantifier_connection_id"] = "mock"
json.dump(s, open(sys.argv[1], "w"), indent=2)
PY
echo '{}' > "$run/mock.json"; cd "$run"
OPENROUTER_API_KEY="" OPENCODE_GO_API_KEY="" setsid nohup ./chronicler -addr "0.0.0.0:$port" -data data -db chronicler.sqlite -world the_pk_girl -mock-script mock.json > server.log 2>&1 < /dev/null &
echo $! > "$pid"
for _ in $(seq 100); do curl -s -o /dev/null "http://127.0.0.1:$port/" && { echo "http://localhost:$port/?variant=E"; exit 0; }; sleep 0.1; done
tail server.log >&2; exit 1
