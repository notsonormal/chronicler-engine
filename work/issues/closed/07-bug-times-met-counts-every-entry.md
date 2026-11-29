# `times_met` counts every entry, but its doc comment says the first one only

Source: ticket 02 of the state-machine map, the second scan (scan 2, 2026-11-09): `scan2-domain.md`, *Encounter* ([catalogue](../../wayfinder-maps/state-machines-next/assets/catalogue.md), row B4)

## The defect

The doc comment of `Encounter` (`src/domain/model/trigger.rs:39`) says: "`times_met`: Increments on first encounter (Entered from !currently_meeting)".

The code does not do this. `apply_character_transitions` (`src/domain/model/utils/game_rules.rs:147-155`) calls `increment_times_met` on every `Entered` event. A Character that leaves the Room and comes back gets a second count. The Scenario start sets `times_met = 1` directly (`src/domain/model/state/swipe_state.rs:76`), which is a second writer.

`docs/diataxis/reference/game_flow.md:146` says only that enter and leave events "update `currently_meeting` and `times_met`". It does not settle the count.

## Impact (inferred)

Low. A Trigger condition reads `times_met` (`trigger.rs:95-99`). A condition "`Eq` 1" fires only on the first meeting in both readings. A condition with a threshold above 1 fires after the second entry under the code, and after the second "first encounter" under the comment, which cannot happen. So the code is probably the intended rule and the comment is wrong. A World author who trusts the comment writes a Trigger that never fires.

## Done when

- ~~One rule for `times_met`: it counts every entry, or it counts first meetings only.~~ Decided (owner, 2026-11-29): it counts separate visits. See the comment below.
- The doc comment at `trigger.rs:39` and `game_flow.md` state that rule.
- A test moves a Character out and back in, and checks `times_met` against the rule.

## Comments

- 2026-11-29 (owner, through the ambition audit): `times_met` counts separate visits. A visit starts when a Character enters the scene from not present. A Character who stays in the scene for many Messages counts once. A Character who leaves and comes back counts twice.
  - The code already follows this rule (known): `apply_character_transitions` (`game_rules.rs:147-155`) counts one `Entered` event, and an `Entered` event comes only from not present (`game_rules_tests.rs`, `test_the_step_does_not_meet_a_character_again`). So the fix is the doc comment, `game_flow.md:76` (it moved from `:146`), and the leave-and-return test. The ambition audit wrote half of that test as a property: `prop_times_met_rises_only_when_the_character_enters` in `03-bugs-to-properties/properties.patch` of [the audit](../assets/ambition-audit-2026-11-28/README.md). It checks that `times_met` never falls, and rises by at most one, only on a step where the Character enters. It passes today. With the rule decided, it can check that each entry raises `times_met` by exactly one. The title of this issue says "every entry", which means every entry into the scene, not every Message.
  - The Scenario start sets `times_met = 1` for each Character present at the start (`swipe_state.rs:76`). That is the first visit, so it agrees with the rule (inferred). State this in the doc comment.
  - One bug breaks the rule: a Quantifier answer that names one Character twice counts one visit twice. It is [invariant-audit ticket 17](../../wayfinder-maps/invariant-audit/issues/17-task-a-character-named-twice-is-present-twice.md).
- 2026-11-29 (implementer): the doc comment of `Encounter::times_met` (`trigger.rs`) and the Trigger Evaluation list of `game_flow.md` now state the rule "counts separate visits; the Scenario start counts as the first visit". Added `test_the_step_counts_each_return_of_a_character_as_one_more_visit` and `prop_times_met_rises_by_exactly_one_on_each_entry_and_never_otherwise` to `game_rules_tests.rs`. No production code change.
