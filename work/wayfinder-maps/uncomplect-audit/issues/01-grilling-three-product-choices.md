# Decide three product choices: the change numbers, the default scenario and the empty answer

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

What does the owner want in these three places, and who owns each fix?

1. **The per-kind change numbers (U16).** The server keeps a number for each kind of data and for each Game (`adapters/driven/storage/changes.rs`, `domain/model/change.rs`). The dashboard compares only `server` and `revision` (`assets/dashboard-screen.js:333`). Only tests read the other numbers. One stated reason is false: the Saved Games list orders by `updated_at`, not by the newest Message. Choices: keep the numbers for a planned reader (then correct the false reason), or delete them and keep one revision (this changes `docs/specs/changes.md`).
2. **The default scenario (U9).** The World editor keeps `default_scenario_id` valid, but both `default_scenario()` functions in `domain/model/world.rs` return the first scenario. Choices: a new Game reads the stored id, or the field, its column and its schema key go.
3. **The words for an empty answer (U6).** Today an answer that is empty on the wire reads "could not be read" (`UnreadableAnswer`), and an answer that is empty only after the markers are removed reads "gave an empty answer" (`EmptyText`). Ticket 06 makes them one failure. Which words does the player see?

For each one, also decide ownership from [the overlap check](../assets/overlap.md): U16 sits in invariant-audit ticket 03 and in `work/issues/pending/10` and `15`. U9 sits in invariant-audit ticket 02. U6 sits in state-machines-next ticket 06.

## Context

- Findings in full: U16 in [the storage report](../assets/areas/storage.md) (F1), U9 in [the domain report](../assets/areas/domain-config.md) (F8), U6 in [the model call report](../assets/areas/llm.md) (F2).
- The answer graduates a task for U16 and for U9. The U6 answer feeds [ticket 06](06-task-judge-an-empty-answer-once.md).
