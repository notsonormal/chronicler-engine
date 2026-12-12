# A name-matching script stood in for the reading that the owner's rule required

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When a cleanup rule keeps items for a reason that no automatic proof sees, how must the coordinator check the filter that applies it?

## Context

Source: `/retro` 2026-12-05, the chief-of-staff session of unclebob tickets 26, 27 and 29 ([map](../../../_closed/unclebob-quality-tools/map.md)).

- **known** Ticket 29's rule keeps a non-spec test when it checks a stored format or the edge inputs of an exception function. The owner chose: read only those candidates, delete the rest, prove each batch.
- **known** `assets/20-run/spec_first.py` found those candidates by name in the test body. The coordinator's brief let it decide alone. The proof (every caught mutant still caught) cannot see a stored format, so it passed.
- **known** The spec review of the after-plan step found the loss. A full reading then restored 50 of 969 deleted tests (36 stored format, 14 exception edges reached through a helper), `assets/20-run/restore_review.tsv`.
- **known** The script's kill test compared it with an older reading made under another rule, and the coordinator explained its failure away instead of building a kill test for the new keep reasons.
- **inferred** A kill test that seeded known stored-format tests (for example the old-key Swipe state tests) would have failed the script before any deletion.

## Options to decide

- **A.** A rule for the coordinator: a filter that replaces a reading gets a kill test built from the keep reasons of the current rule, before it deletes anything.
- **B.** Keep reasons that no proof sees are always read, never filtered.
- **C.** Nothing: the after-plan spec review caught it, and the restore was cheap.
