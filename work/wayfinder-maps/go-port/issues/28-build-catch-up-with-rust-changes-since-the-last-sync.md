# Build: catch up with the Rust changes since the last sync

Type: build
Status: open
Blocked by: 21, 22, 23, 24, 25, 26, 27, 29, 30, 35, 40, 43, 44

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
  - **Ticket 29 (inherited defects, [report](../assets/go-inherited-defects.md)):** this catch-up carries row **D4 (#108, starting knowledge)** from Rust `main` (Options/Impersonate knowledge-boundary rule and PK Girl Scenarios 1–3 openings). On 2026-12-21, the owner moved **ticket 33** and **ticket 34** behind ticket 19 (after the switch), so this ticket does not wait on ticket 33 rulings; if any Rust fix for row **D2 (#103, scroll anchoring)** merged before the sync, this catch-up carries it with `assets/`.
- **What had already merged when ticket 28 was updated (2026-12-21) [K]:** all pre-catch-up hardening tickets (`21`–`27`, `29`, `30`, `32`, `35`) are resolved, so this ticket is unblocked whenever the owner is ready to sync with Rust.
- **Land the fix of [issue 103](../../../issues/pending/103-bug-scroll-anchoring-unpins-the-story-log-while-images-load.md) in Rust before the sync (coordinator, 2026-12-23).** The story log stops short of its end while images load. The fix is one CSS rule in the shared `assets/styles.css`, plus its test. Question 7 of ticket 33 recommended it before this sync, but ticket 33 itself moved behind the switch.
- **Add one scenario to Rust `docs/specs/story_memory.md` before the sync (coordinator, 2026-12-23).** The specs do not say that a new Game starts with entries loaded, so the port missed it ([ticket 40](40-build-start-a-game-with-the-lore-its-opening-names.md)). It changes no rule: both versions do this. Go's test for it is `testNewGameLoadsNamedEntries` in `internal/testkit/storesuite/games.go`. Proposed text:

  ```gherkin
  Given a World whose Scenario has a keyed Character present, an opening text that names a keyed Lore entry, and a starting Objective whose direction names another keyed Lore entry
  When the client starts a Game on that Scenario and sends its first Action
  Then the narrator prompt holds a <LoadedLore> block with the Character card and both Lore entries
  And it holds no keyed entry that the start does not name
  ```
- **Add one scenario to Rust `docs/specs/story_log.md` before the sync (coordinator, 2026-12-23).** The specs do not say what happens when a World gains a Scenario during a Game, and Go had it wrong ([ticket 43](43-build-remove-the-methods-that-only-tests-call.md)). It changes no rule: Rust does this. Go's test is `TestAnOpeningRetryShowsNoImageAfterTheWorldGainsAScenario`. Proposed text:

  ```gherkin
  Given a Game whose opening Narration has a Retry, and the text of that Retry holds an image line
  When the client adds a Scenario to the World of the Game
  Then the opening .log-entry shows no image
  ```
- **One rule turned around (known, owner decision of 2026-12-21, [new-worlds ticket 45](../../new-worlds/issues/45-build-fix-quantifier-event-room-lag-and-added-room-region.md)).** An event Narration now moves the player like any other Narration. So do a Retrigger, an event Retry, and a Draft used on an event Narration. The Go design still says the opposite in `../assets/d1/spec.md` ("does not move the player"). Do not undo the new rule.
  - Changed scenarios: `retrigger` 2 and 10, `swipe_new` 11 and 32 (and invariant I.6), `rewrite` 16, `actions` 44, `story_log` 28.
  - New Quantifier data: the prompt has `<AvailableRegions>` and a `region` on each `<Room>`. The answer may hold `new_room_region`.

## Before an agent claims this ticket

[Ticket 44](44-research-what-go-needs-to-catch-up-with-rust.md) lists the change set up to Rust `8c4dbd92` and proposes the slices. Before an agent starts, the coordinator adds what merged into Rust `main` after that commit, writes the full brief here (What already exists, Plan, Not in scope, Failure modes, sub-slices if it is too big for one session), and reviews it with `/improve-ai-plan` and `/sharpen`.

## Done when

1. `scripts/sync_shared.py` has synced the shared files from Rust `main` at a recorded commit, and `shared.lock` names it.
2. Every new or changed scenario is covered, with 0 skipped, and the prompt proofs pass byte for byte against the synced presets.
3. The TLA+ models, their traces and the generated diagrams (ticket 25) match any change to the Job, the screen sync or the Game life; the diagram staleness check passes.
4. The full gate passes, merged to Go `main` and pushed. The Answer records the Rust commit synced, the scenarios added, the Go lines added, and the gate time.
