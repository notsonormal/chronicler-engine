# Code visualizer

Visual, deterministic tools in `/workspace/code-map` for checking and keeping a systemic understanding of `chronicler-engine-go`, paired with a read-only Claude chat sidebar.

## Live maps

- [Code visualizer](../../wayfinder-maps/code-visualizer/map.md) (open; one remaining build ticket: [Build the unified multi-view app](../../wayfinder-maps/code-visualizer/issues/23-build-multi-view-app.md)).

## Direction and lessons (2026-12-24)

- **Multi-view direction chosen ([ticket 17](../../wayfinder-maps/code-visualizer/issues/17-grilling-choose-the-direction.md), 2026-12-24):** Do not coalesce into a single viewpoint. Wrap three deterministic views behind one switcher on one port, sharing the commit selector and `lib/chat/` sidebar:
  1. **Package Map** (`code-map@bc25c3b`, [ticket 21](../../wayfinder-maps/code-visualizer/issues/21-prototype-package-map.md)): hexagonal Go package/import/binding map, zero dropped edges, symbol-level edge inspector.
  2. **Live Trace** (`code-map@b142427`, [ticket 22](../../wayfinder-maps/code-visualizer/issues/22-prototype-live-trace.md)): live un-instrumented mock-LLM dashboard showing UI Trigger -> HTTP (`X-Revision`, `GET /screen`) -> read-only SQLite row/JSON diffs & live DB browser -> updated UI parts, zero call stacks.
  3. **State Models**: the TLC-verified TLA+ diagrams from `chronicler-engine-go/docs/diagrams/`.
- **What did not work (2026-12-22 to 2026-12-24):**
  - Optimizing prototypes against a headless, screenshot-only LLM quiz (`code-map/test/` with `chat=off`) rewarded dense diff text dumps (`review`) and penalized spatial/visual views; both picks still lost to a plain diff page (79–81 % vs 100 %) and were rejected by the owner.
  - Fine-grained function call stacks (`go/ssa` call graphs) behaved like a worse IDE across all 10 early prototypes.
  - Transitive reduction (`implied()` in `shape.py.txt`) silently deleted 17 of `server`'s 18 outgoing package edges on `chronicler-engine-go@3a65cc7`, and resolving interface calls to concrete adapters hid `ports.Store`.
- **Cross-stream architectural findings surfaced by `package-map` (2026-12-24, `chronicler-engine-go@ad4735d`):**
  - `internal/application/` is flat with 18 packages mixing 100–300 LOC leaf wrappers (`options`, `textcheck`, `observe`, `revision`, `quantifier`, `games`) beside 2.4–4.0k LOC subsystems (`jobs`, `jobsteps`, `views`), splitting the Job/Narration pipeline across 8 sibling packages.
  - `internal/adapters/http/server` and `render` import driven `internal/application/ports` solely for 7 shared sentinel errors (`ErrNotFound`, `ErrInvalidInput`, etc.) and `ports.TextCheckResult`, not for any driven interface.
