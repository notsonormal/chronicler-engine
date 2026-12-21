# Build: catch up with the Rust changes since the last sync

Type: build
Status: open
Blocked by: 21, 22, 23, 24, 25, 26, 27, 29, 30, 33, 34, 35

## Question

Does the Go version do everything that Rust `main` does at the moment this ticket starts, including every change merged into Rust since the last shared-file sync?

## Context

- **Why this ticket exists (owner, 2026-12-21):** The Go port is hardened until it is in a good state (tickets 21 to 27). Rust keeps changing meanwhile, mostly through the new-worlds map, and Go does not chase each change. When the hardening is done, this ticket ports every Rust change since the last sync in one pass. Then ticket 19 runs the switch. See the map's Notes, "Order to the switch".
- **The last sync [K]:** Go's `shared.lock` records Rust `0ca44729`. Every Go ticket after it ran against those shared files.
- **What had already merged when this ticket was filed [K, `git diff --stat 0ca44729 bb8e6d56 -- data docs/specs CONTEXT.md VISION.md PRODUCT.md assets`]:** the merge of `new-worlds/integration` into Rust `main` at `bb8e6d56` changed 32 shared files (+660, −417 lines). Among them: `docs/specs/objectives.md` (Objectives with needs, the Objective check that runs concurrently in the Job), `triggers.md` (Trigger nudges), `worlds.md` (`story_frame`, `writing_style`), `settings.md`, `games.md`, `browser_games.md`, `prompt_presets.md`; 6 shipped prompt presets (the byte-for-byte prompt proofs will fail until ported); the schemas; and the The PK Girl World data. More may merge before this ticket starts: the new-worlds map had 9 open tickets on 2026-12-21.
- **The parity source:** the specs and data are the contract. Where a spec leaves a case open, read what the Rust code does at the synced commit (map Notes, "Specs, code and model check each other").
- **Inputs from the hardening tickets [K]:**
  - Ticket 22 adds the `/screen` consistency rule to `models/screen/ScreenSync.tla` and writes the proposed spec scenario text in its Answer (drift 6). This ticket adds that scenario to Rust `docs/specs/` (owner approval if it changes a rule) and syncs it.
  - Ticket 22 changes the `jobbridge` name only if the owner asks; the Go files named in the new specs must match Go after tickets 22–26.
  - Ticket 23 changes the spec-coverage guardrail (one scenario may have more than one tagged test) and adds the form-field check; keep both green when adding scenarios.
  - Ticket 25 adds the on-demand TLA+ verification script and the conditional trace rule; this ticket changes the `d1` model (the Objective check in the Job), so run that script and regenerate `docs/diagrams/` after the model change (done when item 3).
  - **Ticket 29 (inherited defects, [report](../assets/go-inherited-defects.md)):** this catch-up carries row **D4 (#108, starting knowledge)**: Rust `main` already added the knowledge-boundary rule to the Options and Impersonate presets and the PK Girl data after `0ca44729` (`59254c05`, `df56a98f`), and any new-worlds Round-2 scenario lines follow; confirm at brief time that no owner-directed starting-knowledge item is left out. Row **D2 (#103, scroll anchoring)** needs a Rust shared-asset fix (`#story-log { overflow-anchor: none }` plus the deferred-load regression) before the sync; if the ruling in ticket 33 accepts that fix, make it in Rust's shared `assets/` before running the sync, and if it has not landed, note it in the Answer rather than editing Go's shared copy.
  - **Ticket 33 rulings and ticket 34** may add other shared-spec or prompt changes; read ticket 33's Answer before writing this brief.
- **What had already merged when ticket 28 was updated (2026-12-21) [K]:** tickets 29 and 30 are in front of this ticket: the inherited-defect fixes and the logging changes land before the catch-up. Any build ticket filed from ticket 29's report that touches shared files or the Job seams must also be checked here.

## Before an agent claims this ticket

This ticket's scope is only known when it starts. Before an agent starts, the coordinator lists the change set (`git diff` of the shared files and of the Rust engine code from `0ca44729` to Rust `main`), writes the full brief here (What already exists, Plan, Not in scope, Failure modes, sub-slices if it is too big for one session), and reviews it with `/improve-ai-plan` and `/sharpen`.

## Done when

1. `scripts/sync_shared.py` has synced the shared files from Rust `main` at a recorded commit, and `shared.lock` names it.
2. Every new or changed scenario is covered, with 0 skipped, and the prompt proofs pass byte for byte against the synced presets.
3. The TLA+ models, their traces and the generated diagrams (ticket 25) match any change to the Job, the screen sync or the Game life; the diagram staleness check passes.
4. The full gate passes, merged to Go `main` and pushed. The Answer records the Rust commit synced, the scenarios added, the Go lines added, and the gate time.
