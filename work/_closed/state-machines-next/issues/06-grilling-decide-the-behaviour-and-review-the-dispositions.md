# Decide the product behaviour, and review the dispositions that cost work

Type: grilling
Status: resolved
Blocked by: 03, 04, 05

## Question

1. **The behaviour questions.** Tickets 03 to 05 collect the product behaviour questions that only the owner can answer. At charting there were 14. What is the answer to each one?
2. **The dispositions that cost work.** Do you accept each disposition that is not "leave it"? The owner sees only these, each with the review sketch of its machine from tickets 03 to 05. The sketch is for validation: the owner checks the machine against intent and looks for an arrow that is missing or wrong (ticket 01).
3. **The work tickets.** For each accepted disposition, file one work ticket in `work/issues/pending/`. A work ticket names its machine, its disposition, the behaviour answer it depends on and its evidence.

## Context

- Ask the behaviour questions in rounds of five, with a recommended answer for each, as `/grilling` says. A behaviour answer can change a disposition. Ask the questions of a machine before its disposition.
- A behaviour answer that changes what a player sees needs a spec scenario in `docs/specs/`. Each such scenario goes into the work ticket, and not into this ticket.
- Read the three disposition assets of tickets 03 to 05 first.
- Use `/grilling` and `/domain-modeling`. The owner answers for themselves.

## Comments

- 2026-11-29 (owner, through the ambition audit): **question 13 is answered.** Keep the behaviour: an accept clears the failure line and keeps the Options failure. The Options failure belongs to the last saved Narration, and a Job that fails before it saves its Narration does not change that Narration. The work is a pinning scenario and a test, in [issue 13](../../../issues/closed/13-question-accept-keeps-the-options-failure.md).
- 2026-11-29 (owner, through the ambition audit): two answers of the same session touch this map. [Issue 14](../../../issues/closed/14-bug-trigger-choice-follows-hash-order.md), which came from question 9: the first matching Trigger fires, in the order of the Character ids and then the file order of the Triggers. [Issue 12](../../../issues/closed/12-bug-failed-job-with-no-failure-line.md), from row A2: when the failure line itself does not save, the engine only logs it, and the docs state that as a known limit.
- 2026-12-12 (coordinator, charting [the turn-flow map](../../../wayfinder-maps/turn-flow/map.md)): the work items of this ticket about the turn, the gate, the action area and Role health graduate into [the turn-flow map](../../../wayfinder-maps/turn-flow/map.md), not into new one-off issues in `work/issues/pending/`. The other work tickets still go where the Question says. Ten one-off issues closed into that map: 02, 11, 15, 17, 18, 39, 50, 57, 58 and 66 (for example [A refused request ends the pending state of an accepted send](../../../issues/closed/18-bug-a-refused-request-ends-the-pending-state-of-an-accepted-send.md) and [A failed turn gives the Action back to the Action input](../../../issues/closed/58-feature-a-failed-turn-gives-the-action-back.md)). The answers here on B1, B2/N1, B12, G1 and G5 feed [Decide the turn lifecycle: atomic save, Stop and early Send](../../../wayfinder-maps/turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md), and the answers on B10 (Q6, Q11, Q12) feed [Decide the boundary between Role health and failure feedback](../../../wayfinder-maps/turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md). Whether `verify-screen` is accepted decides item 5 of [Harden the action-area state and the failure-line writes](../../../wayfinder-maps/turn-flow/issues/04-task-harden-action-area-state-and-failure-writes.md).

## Answer

Owner, 2026-12-12. The behaviour answers keep today's behaviour except where a line says otherwise. The verification strategy replaces part of the disposition counts of tickets 03 to 05. The work went to four one-off issues and to [the turn-flow map](../../../wayfinder-maps/turn-flow/map.md).

### Verification strategy (a first-principles rebuild of the dispositions)

- **Races that share gate state** (B1 the two-step status read, B12 the preset mode check outside the hold, G5 the draft Game against the active pointer): extend `verify-gate` (TLA+), and reproduce each race with a tier-1 test and a held `ScriptedModel`.
- **Pure server logic with many transitions** (B2 the dock record; B4 the encounters, with the B3 fire mark): fast in-process Rust `proptest` sequence tests against a reference machine in the tests. No diagram is generated from a test table.
- **Browser state** (G1 to G15): no writer-count threshold, no `verify-screen` TLA+ skill, and no Playwright random-sequence harness over the 14 machines. G1 becomes an explicit pure reducer. G4 is fixed on the XHR (`beforeSend` and `loadend`), not on DOM bubbling. Targeted Playwright scenarios of the stub tier test the browser and DOM contracts. The G1 reducer can get a Node test later if it grows complex.
- The other dispositions of tickets 03 to 05 stand: the "explicit in the code" forms of D2, D3, D4 and E1, and "leave it" for the rest. B10 (Role health) goes to the turn-flow map.

### Behaviour answers, ticket 03 (server Game state)

- **Q1 (B2, B8):** an edit of a Message keeps the failure line and the Options failure (today).
- **Q2 (B8):** an edit leaves the Swipe state unchanged (today, `game_flow.md`).
- **Q3 (B3):** a one-time Trigger stays unfired when its event Narration fails (today).
- **Q6 (B10, E5):** superseded by [issue 80](../../../issues/closed/80-feature-link-each-llm-message-to-its-game-and-keep-1000.md) (1,000 rows and a lookup for each Role).
- **Q10 (B9):** the Persona can walk back into an existing added Room: the Quantifier room list and the match include the added Rooms. **Changed.**
- **Q11, Q12 (B10):** deferred to [Decide the boundary between Role health and failure feedback](../../../wayfinder-maps/turn-flow/issues/03-grilling-role-health-and-failure-feedback-boundary.md).
- **Q13 (B2):** answered 2026-11-29: an accept keeps the Options failure ([issue 13](../../../issues/closed/13-question-accept-keeps-the-options-failure.md)).
- **N1 (B2):** deferred to [Decide the turn lifecycle: atomic save, Stop and early Send](../../../wayfinder-maps/turn-flow/issues/02-grilling-turn-lifecycle-atomic-save-stop-and-early-send.md). Under an atomic turn save no Input is left with no answer, so the old Options stay valid.
- **N2 (B1):** a restart during a Job leaves the Game `Idle` with no failure line (today).

### Behaviour answers, ticket 04 (the rest of the server)

- **Q1 (E3):** the database wins after the first boot for World, Character, Persona and Settings seeding (today).
- **Q2 (E3):** a malformed `data/settings.json` fails the boot (today, pinned by `load_tests.rs`).
- **Q3 (D4):** both Allowed Modes boxes clear answer a validation error on Create and on Edit; a checked `AllowedModes` type (one or two modes), and a seed warning with a fallback on `[]`. **Changed.**
- **Q4 (D1, D6):** moot today: `SettingsTemplate::role_rows` renders only the Narrator and the Quantifier, and the optional slots are not in the UI. If optional-slot dropdowns come later, they get an explicit "Follow Narrator" option.
- **Q5 (E1):** refuse a database whose `user_version` is above `LATEST_VERSION`, with an error that names both versions. **Changed.**
- **Q6 (E4):** `--persona` acts only when a new Game is made (today).
- **Q7 (E4):** the boot resume order follows the Games list order (`updated_at`), not the newest Message. **Changed.**
- **Q8 (C5):** skip an unknown `agent_type` with `tracing::warn!` and load the other valid Agents, instead of `.unwrap_or_default()` dropping every Agent. **Changed.**
- **Q9 (D3):** refuse a preset edit that removes a mode that `mode_preset_registry` uses that preset for, and refuse a seed whose `mode_preset_registry` names a missing preset (`check_preset_slots`). **Changed.**
- **Q10 (D2):** `TextCheckSettings` enforces "Disabled cannot have auto-check on" in code (private fields, a constructor, a serde normaliser, no migration), and the shipped `data/settings.json` says `"enable_auto_check": false`. **Changed.**

### Behaviour answers, ticket 05 (the dashboard)

- **Q2 (G11):** "Saved" clears as soon as the next save on that control starts. No timer.
- **Q4 (G4, G8):** fix the hold of a detached dialog on the XHR, and show a failed dialog Save in the notice bar even after the player pressed Escape.
- **Q5 (G15):** a Game switch resets the announcement memories, so the switch does not read out the story and the Options of the other Game in one block.
- **Q6 (G15):** the live region announces "Ready" when a failure line clears.

### Work filed

One-off issues in `work/issues/pending/`:

- [83 — Text check settings cannot hold `Disabled` with auto-check on, and the shipped settings say so](../../../issues/pending/83-chore-enforce-text-check-settings-and-fix-seed-default.md) (D2, Q10).
- [84 — Validate the Allowed Modes of a preset and the presets of the mode preset registry](../../../issues/pending/84-feature-validate-allowed-modes-and-mode-preset-slots.md) (D3 Q9, D4 Q3).
- [85 — Refuse a newer database, log an unknown Agent type, and resume the Game at the top of the Games list](../../../issues/pending/85-bug-guard-db-version-unknown-agent-type-and-boot-resume-order.md) (E1 Q5, C5 Q8, E4 Q7).
- [86 — Sequence tests of the dock record and the encounters, and a walk back into an added Room](../../../issues/pending/86-feature-server-state-proptests-and-return-to-added-rooms.md) (B2, B4 with B3, B9 Q10). `Tx::clear_dock` no longer exists, so the issue deletes no dead write.

Tickets of [the turn-flow map](../../../wayfinder-maps/turn-flow/map.md):

- [Harden the action-area state and the failure-line writes](../../../wayfinder-maps/turn-flow/issues/04-task-harden-action-area-state-and-failure-writes.md) gains G1 (the pure reducer over `{checking, pending: count, preview}`), G4 and G8 (the hold on the XHR and the late notice after Escape), G11, G15, the `dashboard.md` update of issue 17 (needed, because `verify-screen` was declined), and the targeted stub-tier Playwright scenarios.
- [Extend `verify-gate` with the status read, the preset check and the draft Game](../../../wayfinder-maps/turn-flow/issues/05-task-extend-verify-gate-for-status-read-preset-check-and-draft-game.md) (B1, B12, G5), in the same `/verify-gate` pass as ticket 02.
- N1 feeds ticket 02, and Q11 and Q12 feed ticket 03.

The open points of the map are settled: no JS test runner is needed now (targeted Playwright scenarios, and Node only if the G1 reducer grows complex), and the work is grouped as above.
