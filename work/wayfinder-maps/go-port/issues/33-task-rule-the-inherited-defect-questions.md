# Task: rule the inherited-defect questions before the switch

Type: task
Status: open
Blocked by: 19, 29

## Question

Which rulings does the owner give on the inherited-defect questions from ticket 29, so every known defect is either fixed before the switch or explicitly accepted?

## Context

- **Input:** [go-inherited-defects.md](../assets/go-inherited-defects.md) (report of ticket 29) — 14 rows: 10 present in Go, 4 not present. Read it, and the Rust issues it quotes in `work/issues/pending/` and `work/issues/in-progress/`.
- **Why this ticket exists:** the owner ruled that no unresolved known defect is carried silently into Go. On 2026-12-21, the owner moved this ticket and ticket 34 behind ticket 19 (after the switch) so every remaining inherited defect is ruled and fixed once in Go after Rust is retired, instead of splitting fixes across Rust-owned shared files and Go.
- **Repos and baseline [K]:** Rust tracker at `/workspace/chronicler-engine`; Go repo at `/workspace/chronicler-engine-go` at `dfdd654` (read-only in this ticket). No code changes here.
- **Public-repo hygiene rule [K]:** every Go build ticket that follows must pass `./scripts/public_check.sh` with 0 findings and never mention Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace` or `/home/` in the Go repo.

## Questions and the coordinator's recommendations

Present each question to the owner once with the report evidence and your recommendation, then record the rulings in this ticket's Answer. Ask in the chat (or the harness's question tool), one round.

1. **D1, Ollama window (#101).** Options from the issue:
   - **(A)** lower the default max context to 4,096;
   - **(B)** call Ollama's `/api/chat` with `num_ctx` set to the configured window (recommended: keeps the 8,192 default for capable machines and tells Ollama the window; the `/v1` endpoint ignores it);
   - **(C)** split UI guidance only;
   - **(D)** probe the loaded model's window if available.
   Recommendation: **B**. Changes `domain/settings/connection.go` (`baseURL`/endpoint), `adapters/llm` wire tests and maybe `docs/specs/settings.md` (shared).
2. **D3, Room dialog (#107).** What is the dialog for, and which Rooms should it list? Recommendation: **list only Rooms the Persona has already visited (plus the current Room); hide the dialog if none**. This stops late-story spoilers and skipping story events; it changes shared `docs/specs/room.md`, `views/room.go`, `room_dialog.html` and its tests.
3. **D4, starting knowledge (#108).** Confirm the recorded direction (state starting knowledge in the Scenario opening + add the knowledge-boundary rule to the Options and Impersonate presets) and that **ticket 28** carries the Rust `main` preset/World changes after the sync; no separate Go fix unless the owner wants one. Recommendation: **yes, ticket 28 carries it** (the rule already exists in Rust `main` at `59254c05` / `df56a98f`; see ticket 28).
4. **D7, XML speaker tags (#93).** Choose:
   - **(A)** no change;
   - **(B)** count the tags in the Rust trial script;
   - **(C)** strip a tag pair whose name is a known Character in `CleanAnswer` (Go + equivalent Rust);
   - **(D)** add "plain prose, no XML tags" to the default Narrator preset (shared preset change + promptproof fixtures update).
   Recommendation: **D** (removes the cause: the model copies prompt XML style), possibly with **C** as a guard. Needs the owner's player-visible ruling.
5. **D10, plain-text Character matching (`failure_display` 21).** The spec says "naming no known Character"; the current substring match violates it. Confirm the fix: **whole-word, case-insensitive match of known Character ids only** (recommended; no spec change), or also match Character display names (would need a spec line). The fix itself is ticket 34.
6. **D11, `story_log` 23 raw Markdown in `data-raw-text`.** Accept the escaped raw source (the shown text strips unsafe links; the edit form needs the raw text) or ask for sanitisation before storage (changes shared `story_log.md` Scenario 23). Recommendation: **accept as parity and close**.
7. **D2, scroll anchoring (#103).** Fix in Rust shared `assets/` (one-line `#story-log { overflow-anchor: none }` tested in the issue plus deferred-load test) before ticket 28 syncs, since Go cannot edit shared files. Recommendation: **do the shared fix in Rust now, ticket 28 brings it over**. (Owner may instead schedule the Rust fix under the new-worlds work; it must land before the switch.)
8. **Go tests on Windows.** The Rust-only issues #109, #94, #34 and #104 are closed (owner, 2026-12-23). One question of #34 is left: must the Go tests run on Windows, or are the Windows release build and file locking enough, as today? Recommendation: **release build only for now**.
9. **Ticket 22 grouping (D12–D14).** Confirm the three target-architecture drifts stay in ticket 22 (atomic World create, World cache rule in A2, single failure-line text in A1) rather than separate tickets. Already written into ticket 22; confirm.
10. **Stop during the Quantifier of an event Narration (found 2026-12-24 in ticket 49).** The Trigger counts as fired, but the Objective that it ends stays current. A Trigger that fires once then never ends that Objective. Go was run, Rust was read: both do it. Options: (A) end the Objective when the event Narration is saved, before the Quantifier; (B) leave it, because the Objective check of ticket 52 can still end an Objective that has a `done_when`. Recommendation: **A**, after a look at how Rust orders the two saves.
11. **An event Narration shows a due nudge but does not record it (found 2026-12-24 in ticket 50).** So a nudge without `every` can show twice: in the event Narration and again in the next Narration. `docs/specs/triggers.md` says that it shows once. Go was run, Rust was read (`narrator.rs`, `Generation::Event`; `game_rules.rs::apply` records only for `Kind::Narration`): both do it. Options: (A) an event Narration shows no nudge; (B) it records what it showed; (C) leave it and correct the spec. Recommendation: **A**, because an event Narration already has its own direction. The deeper fix is that the narrator call hands the keys that it showed to the Game rules, so the two can never differ.
12. **The Trigger editor changes a nudge Trigger that it saves (found 2026-12-24 in ticket 50).** The form does not show the nudge text. It asks for a Name and a Direction and then drops them. It also adds the condition "met <the first Character> exactly 0 times" to a nudge without a condition, so the nudge stops once the player meets that Character. Go was run, Rust was read: both do it. All 16 nudges of The PK Girl have no condition. Options: (A) the form edits a nudge as a nudge; (B) the editor refuses to open a nudge and says why; (C) leave it. Recommendation: **A**. Seen on the page on 2026-12-25: the list also says "once" for a nudge that repeats. An event Trigger whose only condition is an Objective, such as "The Kidnapping", opens with the same condition preselected [I: a save adds it; not tried].
13. **Deleting the Connection of the Objective check gives no warning (found 2026-12-25).** Its slot goes back to "Same as Quantifier" without a word, and the Connection shows no badge for this use. The Connections of the Narrator and the Quantifier are protected. Both versions do it. Options: (A) show a badge, and name the fallback in the confirm text; (B) refuse the deletion; (C) leave it. Recommendation: **A**.
14. **The status line says "Quantifying…" while only the Objective check runs (found 2026-12-25).** A player does not know the word. `docs/specs/dashboard.md` asks for it, and both versions show it. Options: (A) words for the player, such as "Updating the scene…"; (B) leave it. Recommendation: **A**.

## Plan

1. Read the report and answers above.
2. Put the questions to the owner, with a recommendation and the cost for each. Record the owner's ruling for every question in this ticket's Answer.
3. File the build tickets the rulings need, with exact scope and done-when (for example the Ollama fix, the Room dialog fix, the XML-tag fix; the scroll-anchoring Rust shared fix; ticket 28 additions), or note where an existing ticket already covers it.
4. Update the map's "Decisions so far" and file any follow-up build tickets in the Go repo's tracker.

## Not in scope

- Do not change any Go file, Rust shared file, spec or model in this ticket.
- Do not implement fixes here; fixes are build tickets.

## Done when

1. The Answer holds a numbered ruling from the owner for each question in the list above, or "no ruling needed" with the reason.
2. Every ruling that needs code has a build ticket (or an existing ticket updated) with clear done-when; the map and blockers are updated.
