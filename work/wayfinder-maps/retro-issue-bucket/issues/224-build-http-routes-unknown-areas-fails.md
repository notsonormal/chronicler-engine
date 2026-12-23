# Fail the gate when http_routes.md has an Unknown areas section

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can `python build.py` fail when `scripts/extract_http_routes.py` puts a route under "Unknown areas", so a new handler module must be added to `AREA_GROUPS` when its routes land?

## Context

Source: `/retro` 2026-12-17 of the character-and-persona-editor integration session (`01a284c7-a900-707f-8198-7f3984f4eb29`), branch `character-and-persona-editor/integration`.

- **known** `scripts/extract_http_routes.py:212` writes a `## Unknown areas` section for routes whose handler module is in no `AREA_GROUPS` entry. The section asks the reader to add the area, and nothing fails.
- **known** The final document review of the branch (reviewer sub-agent, 2026-12-17) found the 29 new Character, Persona, Trigger and image routes under "Unknown areas" of the generated `docs/diataxis/reference/frontend/http_routes.md`. `/rewrite*` and `/screen` sat there from before. Four slices and their reviews had not noticed. The fix `75b6d072` added the areas, and the section is now empty.

## Done when

1. `http-routes-check` (and the `http-routes` step that the full gate runs) fails with a message that names each unknown route and `AREA_GROUPS`.
2. A test in `scripts/tests/` covers it.
3. `python build.py` passes on `main`.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has no generated route document. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
