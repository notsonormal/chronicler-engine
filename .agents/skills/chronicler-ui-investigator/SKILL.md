---
name: chronicler-ui-investigator
description: "Chronicler UI investigation — drive the running dashboard through Chrome DevTools and capture shot, DOM and endpoint evidence for ad-hoc checks, gameplay debugging, and post-plan review. Triggers on: /chronicler-ui-investigator, chronicler ui, dashboard review, ui screenshot"
argument-hint: "[port] [world]"
---

# Chronicler UI Investigator

Drive a Chronicler dashboard and capture evidence for an expectation the caller supplies. This skill captures; the caller judges. Defaults: port 3001, world `redmist_estate`.

## Prerequisites

- Browser tools (in `pi`): `chrome_devtools_navigate`, `chrome_devtools_evaluate`, `chrome_devtools_screenshot`, `chrome_devtools_list_pages`, `chrome_devtools_select_page`, plus the `chrome_devtools_load` loader. If a capability is missing, call the loader with a task query (`/chrome-devtools enable` activates everything too); if the loader itself is missing, `/reload`.
- Start Chrome first with `scripts/start-browser.sh`, on either machine. It keeps a Chrome that already answers. If a tool reports an unreachable endpoint, run it and retry. If `Page.enable` times out on a wedged page, run it with `--restart` and retry. A `Runtime.evaluate` timeout is different. See the 10 s cap in step 2.
- In Antigravity (`agy`) or any session without `chrome_devtools_*` tools: drive `node scripts/cdp.mjs` (`list`, `shot`, `snap`, `html`, `eval`, `nav`, `click`, `type`) from the shell, or use the Playwright harness below.
- [ENVIRONMENT.md](ENVIRONMENT.md) has the rest of the machinery: the extension, viewports, delegated sweeps, and what breaks on each machine.

## Workflow

### 1. Serve

Never point a probe at the live dashboard. A realistic turn there changes the active game. Always start the probe's own server, against its own database, on its own port:

```bash
python build.py run -- --world redmist_estate --port 3001
curl -s -o /dev/null -w "%{http_code}" http://127.0.0.1:3001/   # 200 → reuse this probe server
```

`build.py run` replaces itself with the server, so start it in the background, alone in its own bash call, with its output in a file: `python build.py run -- --world redmist_estate --port 3001 > tmp/probe-3001.out 2>&1 &`. Do not wrap it in `nohup` or a subshell: the permission system asks for approval, and a sub-agent cannot give it. Poll the `curl` until it returns 200. The DB is `db/chronicler_3001.db`. When other agents edit the checkout, start the probe from its own worktree, so its code does not change between starts. Integration tests allocate ports 3010–3050 (`tests/test_config.json`), so keep the probe outside that band. A concurrent second probe needs its own port, which also gives it its own DB.

A probe of the Go version, for a trial or a check of that program, starts in two bash calls. The second one runs alone, in this repo's root, because the server reads the API keys from the `.env` of its working directory:

```bash
export PATH=$HOME/.local/go/bin:$PATH; (cd /workspace/chronicler-engine-go && go build -o /tmp/chronicler-3001 ./cmd/chronicler)
/tmp/chronicler-3001 -addr 127.0.0.1:3001 -data /workspace/chronicler-engine-go/data -db /tmp/chronicler-3001.sqlite -world redmist_estate -persona julian > tmp/probe-3001.out 2>&1 &
```

Stop it with `pkill -A -f "/tmp/chronicler-300[1]"`. For a trial, follow `docs/diataxis/reference/trials.md`: it also needs `CHRONICLER_ENGINE`, `--db` and `--binary`.

Use the real connections the settings already hold. A turn costs less than a cent, and only a real provider shows real failure shapes (a reasoning-only reply, a 401, a truncated answer). Ollama does not run in this container, so a role on an Ollama connection fails on every turn. Treat that failure as expected, not as a finding.

Done when `/` returns 200. A dead session can leave the port bound — check before starting a second engine. For how `python build.py run` works, see the repo-root [ENVIRONMENT.md](../../../ENVIRONMENT.md).

### 2. Drive

```javascript
chrome_devtools_navigate(url="http://127.0.0.1:3001")
```

`chrome_devtools_evaluate` awaits the promise it is given, so poll inside it for dynamic content:

```javascript
chrome_devtools_evaluate(expression="(async () => { for (let i = 0; i < 30; i++) { if (document.querySelector('#story-log .log-entry')) return 'ready'; await new Promise(r => setTimeout(r, 250)); } return 'not yet'; })()")
```

**Each `chrome_devtools_evaluate` call has a fixed 10 s cap** (`Timed out waiting for CDP response: Runtime.evaluate`), and an LLM turn takes longer. Click in one call, then poll in short calls of 8 s or less until the state you want appears. A timed-out call does not stop the page's JS or undo the click. Poll again, and keep the browser running.

While a Job runs, poll `#status-display` until it reads "Ready". During generation it reads a step label such as "Generating narration…", "Writing an Impersonate Input…", "Quantifying…", or "Writing the story memory…" (Scenario 1 of docs/specs/dashboard.md). The `status-display` part (`GET /screen?parts=status-display`) carries the label inside an element with `data-status` (`idle`, `thinking`, `autoplay` or `failed`), and the page loads the screen again when the revision of `GET /changes` moves. To see why a part did not load, compare `<html data-revision>` with the `server:revision` of `GET /changes`: they match when the page shows the screen of the server. `<html data-screen-busy>` says that an ask or a load is in flight, and `#screen-error` shows the failure of the last ask or load.

Done when the surface under test is on screen.

### 3. Capture

```javascript
// DOM structure — replaces accessibility-tree snapshots
chrome_devtools_evaluate(expression="(() => ({ title: document.title, sections: [...document.querySelectorAll('[id]')].map(e => e.id).slice(0, 30), storyLogEntries: document.querySelectorAll('#story-log .log-entry').length, actionArea: !!document.querySelector('#action-area'), statusDisplay: document.querySelector('#status-display')?.textContent.trim() }))()")

// Fragments and status respond from page context, leaving the dashboard loaded
chrome_devtools_evaluate(expression="(async () => { const paths = ['/screen?parts=options-dock', '/screen?parts=visual-sidebar', '/screen?parts=status-display']; const out = {}; for (const p of paths) { out[p] = (await fetch(p)).status; } return out; })()")

// Shot — returns the image inline and writes it to savePath (a temp file if omitted)
chrome_devtools_screenshot(savePath="tmp/chronicler-ui.png")
```

For a long review, or for a viewport other than the default, use `node scripts/cdp.mjs shot`: see ENVIRONMENT.md's *Long reviews and viewports*.

For a post-plan pass, fetch the full dashboard set instead — `header`, `story-log`, `visual-sidebar`, `options-dock`, `status-display`, `settings`, `prompt-presets`, `games`, `worlds` and `llm-messages`, each through `GET /screen?parts=<name>` — and confirm each is 200.

**Done only when you have looked at a shot.** A green test, a DOM dump, a clean engine log and a delegated agent's report are each narrower evidence, and none of them stands in for a shot of the rendered page that you have personally compared against expectations. Write findings to the ticket as they are established, so a dead session costs the shots rather than the analysis. Console messages have no tool equivalent. A hand-started server writes its log to `logs/chronicler_<date>.<date>.log` under its working directory, for example `logs/chronicler_20261009.2026-10-09.log`. Every server started that day writes to the same file. Filter it by time or by request id. The server's stdout shows only the build. For test server logs, see `tests/AGENTS.md`.

### 4. Stop

```bash
pkill -f "[c]hronicler_engine.*--port 3001"                       # the brackets keep pkill from matching its own shell
curl -s http://127.0.0.1:9222/json/close/<id>                     # <id>: the full page id from chrome_devtools_list_pages
```

At the end of the review, also stop Chrome with the `pgrep -x chrome` loop in ENVIRONMENT.md. Chrome holds about 2 GB. Done when `curl` to the probe port fails and no tab points at the probe port.

## Reproducible checks: the Playwright harness

When the browser tools are unavailable, or the check should ship as coverage: real Chromium against a real server, driven by Rust tests in `tests/browser/`. Reuse `send_action` / `wait_for_status_ready` / `capture_failure_state` from `tests/test_utils/` — failure dumps write a shot and a DOM dump under `tmp/`. `SLOW_MO=500 python build.py test-pattern <name>` slows a run down for watching; `HEADED=1` cannot work here (no display). Register a throwaway test in `tests/browser/mod.rs` and delete it afterwards; shipped coverage belongs to a spec ticket.

## Delegated sweeps

For a broad sweep, delegate to an `implementer` subagent with the exact `node scripts/cdp.mjs` commands in the task — viewports, method and the review's P1–P3 scale live in ENVIRONMENT.md's *Delegated screenshot sweeps*. Its report does not discharge the look-at-the-shot rule.

## Driving gameplay

Before you drive a feature, read its spec in `docs/specs/<feature>.md`. Its `Given` lines name the state the feature needs, and its error scenarios say when a control is absent on purpose.

Everything below is **POST**: a GET returns 405, a bodyless POST 415, so send a JSON body with the right content type.

- `/action` submit a player command, and the two sends of the text-check preview · `/action/check` text check before submitting
- `/swipe/new` new swipe · `/message/:id/swipe/:index` switch swipe
- `/retrigger` retrigger the last event · `/history/:id` edit a history entry · `/history/delete` delete the last one

A fetch proves an endpoint responds, not that the UI updates — drive the real DOM from `chrome_devtools_evaluate` for click Send, switch swipe and retrigger, and for the slash flows (`/impersonate`, `/guide`, `/options`) that submit through `#slash-menu` (spec `browser_slash_menu.md`). Full route list: `docs/diataxis/reference/frontend/http_routes.md`, generated from `router.rs`.

Selector vocabulary: `docs/specs/browser_*.md`, enforced in `tests/browser/` (`dashboard.rs`, `games.rs`, `options.rs`, `prompt_presets.rs`, `worlds.rs`, plus `stub/`). Tabs switch through `.tab[data-tab="<name>"]`; the `#<name>-tab` id is the hidden content panel, so clicking the id does nothing. Common handles: `.log-entry`, `.edit-btn` / `#edit-textarea` / `.cancel-btn` (edit mode), `.delete-btn`, `#command-form input[name="command"]`, `#status-display`, `#status-display .error-disclosure`, `#failure-banner`, `[data-error-slot]`, `#slash-menu` / `.slash-suggestion`. Every form that waits for a Save (the Game settings form for New Game and for a Game, preset, World, connection) and the record of an LLM message open in the modal `#edit-dialog`; its form is in `#edit-dialog-body`, and Cancel is `[data-close-dialog]`.

## Troubleshooting

| Symptom | Check |
|---|---|
| Status display or another part frozen | `GET /changes` for the revision, `<html data-revision>` for the stamp that the page shows, `<html data-screen-busy>` for an ask or a load in flight, and `#screen-error` for the failure of the last ask or load. A part of a closed tab is empty by design |
| Capability tool missing | `chrome_devtools_load`; loader missing → `/reload` |
| Endpoint unreachable | `scripts/start-browser.sh`, then retry |
| `Page.enable` times out | `scripts/start-browser.sh --restart`, then retry |
| `Timed out waiting for CDP response: Runtime.evaluate` | The 10 s cap (step 2). The page's JS is still running. Poll again in a short call |
| Engine won't start | Port already bound. Stop that process or pass `-- --port <other>` |
| World JSON edits do not appear | The boot copies a data file into the DB only when its record is missing (see `ENVIRONMENT.md`). Start the probe with a new DB: `-- --db db/<name>.db`. |
