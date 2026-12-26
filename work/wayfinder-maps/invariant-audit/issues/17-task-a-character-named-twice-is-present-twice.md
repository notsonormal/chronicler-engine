# Keep each Character present once, also when the Quantifier names it twice

Type: task (AFK, decide and do)
Status: resolved
Blocked by: —

## Question

Make the Characters present hold each Character at most once. Choose the enforcement point under the enforcement order of the map Notes, and put it in place.

Today a Quantifier answer `{"characters_present":["carla","carla"]}` makes Carla present twice and raises her `times_met` by 2 in one step (known, at `8e1f2c77`):

- `known_ids_among` (`src/application/agents/quantifier/utils/parser.rs:32-37`) keeps the known ids and drops no repeat.
- `CharacterTransitions::from_diff` (`src/domain/model/quantifier.rs:49-73`) pushes one `Entered` event for each entry of the list, so the repeat gives two events.
- `apply_character_transitions` (`src/domain/model/utils/game_rules.rs:147-155`) raises `times_met` once for each `Entered` event.
- `assert_state_consistency` (`game_rules.rs:224`) does not check for a repeat, so nothing refuses the state.

The candidate fixes, in the order of the map Notes:

1. The type system: the Characters present are a set type, or a list type whose constructor refuses or drops a repeat. Then the parser, the rule step and the stored Swipe state cannot hold a repeat.
2. One validating constructor: the Quantifier reading removes repeats in one place, before the rule step.

A model can write this answer at any time, so this is real play (inferred). The owner's rule for `times_met` is one count for each visit ([issue 07](../../../issues/closed/07-bug-times-met-counts-every-entry.md)), and this defect breaks it.

## Context

- Found by the ambition audit of 2026-11-28 as B7. It is outside the 53 invariants of this map. [The audit summary](../../../issues/assets/ambition-audit-2026-11-28/README.md), and `04-invariants/report.md` next to it, row B7.
- Tests that fail today, in `04-invariants/checks.patch` of the audit:
  - `test_audit_b7_the_quantifier_reader_keeps_a_repeated_character` (in `src/application/prompting/invariants_audit_tests.rs`);
  - `test_audit_b7_a_character_named_twice_is_met_twice` and `prop_audit_b7_rule_steps_keep_the_scene_without_duplicates` (in `src/domain/model/invariants_audit_tests.rs`).
  The unit-test guardrail does not allow the two audit files. Place the tests under "The one rule" of `tests/STRATEGY.md`. The patch was written at `d0c84fc1`, so `plan_cut` in it is now `reserve_cut`.
- Choice 1 and choice 2 of [ticket 01](01-grilling-game-rules.md) decide what a Quantifier answer with names means. This ticket does not decide that. It only removes the repeat.
- The six end conditions of the map Notes apply.

## Answer

**Go port note (2026-12-20):** Closed for Go in [go-port ticket 04](../../go-port/issues/04-build-rework-the-first-slice.md) (S1, Go `main` `fa87eed`): `quantifier.Read` and `rules.Apply` deduplicate `CharactersPresent`, with unit tests verifying a repeated Character id increments `times_met` once. Rust remains untouched until the switch.

Closed on 2026-12-23 (owner): already fixed or settled. The Quantifier reading and the rule step both drop a repeated Character. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-audits.md`.
