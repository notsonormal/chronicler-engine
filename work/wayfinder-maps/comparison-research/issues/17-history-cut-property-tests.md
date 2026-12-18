# Property tests for HistoryCut

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-3 (Robert Penner's Law-Driven Development: laws that hold for all inputs, in Rust with `proptest` on pure domain functions).

## The idea

`src/domain/model/history_cut.rs` is a pure function whose doc comments already state two properties. A `proptest` test checks them for generated inputs. `proptest` is a dev-dependency, used in seven test files at `5791b16`.

The two properties are those of the doc comments: the calls of `HistoryCut::writer_calls` cover their range with no gap, and the blocks of `HistoryCut::blocks` cover `0..kept_from` with no gap ([research: the model and property checks](06-vibestack-model-checks.md)). Commit `6ad4547d` (2026-12-01) added a `proptest!` block to `src/domain/model/history_cut_tests.rs`, but it checks other rules of `HistoryCut::of`: the kept history fits, it stays within three quarters of the space after a cut, and the cut drops the fewest Messages. Neither of the two properties has a property test yet (known, 2026-12-18).

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Research: the model and property checks](06-vibestack-model-checks.md): found the two stated properties.
- The [state machines dispositions](../../../_closed/state-machines-next/assets/03-dispositions.md): generated sequences through `GameWriter`.
- [Save each failing generated case](16-saved-failing-cases-and-seeds.md).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). No bug was found in `HistoryCut::writer_calls` or `HistoryCut::blocks`. Hand tests and the assert of `434e25d7` cover their shapes, so a property test would guard a fault that has not happened.
