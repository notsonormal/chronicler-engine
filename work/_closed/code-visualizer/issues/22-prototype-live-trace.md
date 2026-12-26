# Live boundary trace (UI -> Requests -> Database -> UI)

Type: prototype
Status: resolved

## Question

When the owner interacts with the running Chronicler dashboard, does a deterministic boundary-level trace — showing the UI control clicked, the HTTP requests and `X-Revision` / `GET /screen?parts=...` responses, the exact SQLite row-level database diff, and which UI parts updated on screen (with zero function call-stack dumps) plus an open Claude chat sidebar — give a clear runtime overview of how UI actions flow through the system?

## Answer

- **Commit:** `/workspace/code-map@b142427` (`prototypes/live-trace/`, plain un-instrumented binary of `chronicler-engine-go@ad4735d` with mock LLM).
- **Start command & URL:** `PORT=19445 node prototypes/live-trace/start.mjs` (`http://localhost:19445/`).
- **Screenshots:** [01-action-trace.png](../assets/live-trace/01-action-trace.png), [02-ui-highlight-and-diff.png](../assets/live-trace/02-ui-highlight-and-diff.png), [03-db-tables.png](../assets/live-trace/03-db-tables.png).
- **What worked:**
  - Builds the plain `chronicler` Go binary in ~32 s with zero `-overlay` call-stack instrumentation.
  - Captures real clicks in the live dashboard and groups async Jobs cleanly into 4 deterministic boundary cards: **UI Trigger** (with `ad4735d` template location), **HTTP Boundary** (matched route handler, `X-Revision` advance, folded `GET /changes` polls), **Database Boundary** (read-only `node:sqlite` row-level `INSERT`/`UPDATE`/`DELETE` diffs plus key-level `swipes.state` JSON diffs and a live 20-table **DB Tables** browser), and **UI Parts Updated** (hover/click outlines the updated `[data-part]` region in the live iframe).
  - Open Claude chat sidebar wired with live trace context, read-only trace/DB/source tools, and visual commands (`trace_focus`, `trace_highlight_part`, `trace_note`, `trace_clear`).
- **Owner reaction (2026-12-24):** *"That looks good actually. I'm not sure what could be added to it, it might be good as a first draft at least."* Kept as View 2 (Live boundary trace) alongside `package-map` (View 1: Structure).
