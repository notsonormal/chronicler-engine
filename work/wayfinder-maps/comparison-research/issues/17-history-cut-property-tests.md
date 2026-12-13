# Property tests for HistoryCut

Type: task
Status: open
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-3 (Robert Penner's Law-Driven Development: laws that hold for all inputs, in Rust with `proptest` on pure domain functions).

## The idea

`src/domain/model/history_cut.rs` is a pure function whose doc comments already state two properties. A `proptest` test checks them for generated inputs. `proptest` is a dev-dependency used today in one file, `src/domain/model/utils/game_rules_tests.rs`.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the model and property checks](06-vibestack-model-checks.md): found the two stated properties.
- The [state machines dispositions](../../../_closed/state-machines-next/assets/03-dispositions.md): generated sequences through `GameWriter`.
- [Save each failing generated case](16-saved-failing-cases-and-seeds.md).
