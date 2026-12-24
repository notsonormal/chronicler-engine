# Build the unified multi-view app

Type: build
Status: open
Blocked by: 17

## Question

Combine the three chosen deterministic views into one small local app in `/workspace/code-map` on one port, sharing the commit selector and open Claude chat sidebar, and retire the rejected call-stack prototypes and automated benchmark.

## What already exists (reuse)

- **Package Map view:** `/workspace/code-map/prototypes/package-map/` (`model.mjs`, `chat.mjs`, `public/{map.js,inspector.js,styles.css}`, `test/verify.mjs`, committed at `bc25c3b`).
- **Live Trace view:** `/workspace/code-map/prototypes/live-trace/` (`server/{build.mjs,app.mjs,trace.mjs,sqlite-diff.mjs}`, `chat.mjs`, `public/{db-views.js,live/inject.js}`, `test/verify.mjs`, committed at `b142427`).
- **Shared server & chat plumbing:** `lib/server.mjs`, `lib/chat/{server.mjs,sidebar.js,sidebar.css,session.mjs,command.mjs,tools.mjs,tool-defs.mjs,extension.ts,markdown.js,sources.mjs}`, `lib/index-reader.mjs`, `lib/diff-load.mjs`, `lib/tables.mjs`.
- **Indexer & repo preparation:** `cmd/codemap`, `internal/{index,indexer,diff,gitrepo}`, `prepare.mjs`.
- **State model diagrams source:** `docs/diagrams/*.md` (and `models/*/*.tla`) read directly from `cache/repo` at the selected commit via `git show` (zero edits to `/workspace/chronicler-engine-go`).

## Scope

1. **One multi-view local app on one port** (default `19446`, bound to `0.0.0.0`, `PORT=` override, `--commit <hash>` default newest indexed / `ad4735d`) with a clean top switcher across three views sharing one commit selector and one right-hand `lib/chat/` sidebar:
   - **Package Map** — the hexagonal package/import/binding map + symbol inspector (`bc25c3b`).
   - **Live Trace** — live mock-LLM dashboard + `UI -> HTTP -> SQLite -> UI` boundary trace + live `DB Tables` (`b142427`). Start the plain `chronicler` Go child process **lazily on first click of the Live Trace tab** (and stop it on idle / server exit) so startup is instant when using Package Map or State Models.
   - **State Models** — lists and renders the TLC-verified diagrams and invariants from `docs/diagrams/*.md` at the selected commit (`d1_job_busy_state`, `screen_sync_state`, `game_life_state`, plus sequence traces). Note: `/workspace/code-map` has no `node_modules`, so bundle/vendor a local Mermaid renderer or render SVG locally without relying on an external CDN. Wire read-only tools so Claude can inspect the selected diagram, its `.tla`/spec source, and related Go files.
2. **Unified Claude chat context:** One `lib/chat/` sidebar that reports `activeView` plus the active view's live selection/trace/diagram context, exposing each view's read-only tools and visual page commands without losing the conversation when switching tabs.
3. **Update `prepare.mjs`:** Replace its `prototypes/live-story/server/build.mjs` call (line 75) with the plain un-instrumented binary build used by Live Trace, and support preparing a single commit cleanly without requiring a two-commit diff.
4. **Retire dead prototypes & benchmark in `/workspace/code-map`** (all remain in git history): remove `prototypes/{first-version,request-tree,zoomable-map,three-columns,recorded-run,change-view,live-page,unrolled,matrix,review,live-story}`, `results/`, `test/`, `cmd/coderecord`, `internal/record`, and any `lib/` files only used by retired diff/call-stack prototypes (`lib/change-doc.mjs`, `lib/changes.mjs`, `lib/control-words.mjs`, `lib/ui/`, `lib/diff-reader.mjs` — verify zero remaining callers before removing).
5. **Update `/workspace/code-map/README.md` and `AGENTS.md`** to document the single start command, the three views, and `prepare.mjs`.

## Not in scope

- Structural branch-delta overlay on Package Map (deferred until after real use).
- A fourth view (e.g. standalone SQLite schema/ownership graph).
- Any edits to `/workspace/chronicler-engine-go` or pushing `/workspace/code-map` to GitHub.

## Failure modes to handle

- **Older commit lacks `docs/diagrams/`:** State Models tab shows a clear empty state ("No generated model diagrams in this commit") instead of throwing 500.
- **Live Trace binary not yet built for selected commit:** Clicking Live Trace shows a clean inline build progress banner (running inside `gate_slot.py`) and handles build errors visibly without breaking Package Map or State Models.
- **Commit switched while Live Trace is running:** Cleanly stop the previous commit's `chronicler` child process and reset Live Trace state to lazy/unstarted for the new commit.
- **Process cleanup on exit:** `SIGINT`/`SIGTERM` cleanly terminates any running `chronicler` child process and Pi RPC chat session.

## Done when

- One start command serves all three views on one port; switching across **Package Map**, **Live Trace**, and **State Models** works with zero console/page/HTTP errors, verified in Playwright (`1600×960`, inside `browser_slot.py`) with inspected screenshots for all three tabs.
- Data accuracy checks for Package Map (`40` prod packages, `204` imports, `19` `server` outgoing imports), Live Trace (real action capture + SQLite row/JSON diff), and State Models (diagram count and Mermaid render matching `docs/diagrams/` at `ad4735d`) all pass.
- `node prepare.mjs --help` / single-commit prepare succeeds with zero broken imports after retiring the old prototypes, and `/workspace/chronicler-engine-go` is untouched.
