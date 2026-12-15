# Land the deletions of the ambition audit

Source: the ambition audit of 2026-11-28, track 02 ([report](../assets/ambition-audit-2026-11-28/02-delete-half/report.md), [review](../assets/ambition-audit-2026-11-28/02-delete-half/review.md))

## The change

The audit deleted 824 Rust code lines (89,053 to 88,229) in four patches, with no change of behaviour (the sums of the review, after one test came back). The gate without the browser tier and the browser tier passed with all four patches applied together, and the spec check stayed at 590 of 590 scenarios:

| Patch | Lines | What it deletes |
|---|---|---|
| `02-delete-half/A-free.patch` | -204 | The `parking_lot` dependency, 4 test helpers that nothing calls, and 10 production items that only their own unit tests called, with those tests |
| `02-delete-half/B-dedup-actions.patch` | -249 | Repeated set-up in `tests/http/actions.rs` (1,047 to 798 lines). The 27 test names and the 27 scenario tags stay, and three hand mutants are still caught |
| `02-delete-half/C-traits.patch` | -36 | The three Agent hook traits, which each have one implementation and no test double. The runner and the Job hold the Agent types directly |
| `02-delete-half/D-quarantine.patch` | -335 | 14 tests of `tests/http/requires_migration/` that each repeat a test with a scenario tag. The pinned count of that folder goes from 67 to 53 |

The review restored one test that the quarantine had deleted (`test_create_game_with_world_key`), because it was the only check that a new Game stores its World key. The restored test passed alone. The full gates ran before it came back.

## Why it is not ready

- Only `A-free.patch` was checked alone. B, C and D passed only together (`cumulative.patch`).
- The patches were made at `d0c84fc1`. They apply to `8e1f2c77` without conflict, but they were not compiled there.
- `C-traits.patch` changes the Agent hook traits. [Long-term memory ticket 21](../../_closed/long-term-memory-and-state/issues/21-write-the-story-memory-after-the-response.md) can add a writer step, so check the patch against it first.

## Done when

- Each patch that lands passes the full gate alone, on the current branch.
- The spec check still covers every scenario, and the pinned count of `requires_migration` matches the folder.

## Comments

- 2026-12-15 (owner decision): closed. The patches are out of date. They were made at `d0c84fc1`. Patch D is void, because `tests/http/requires_migration/` was deleted by test-suite-lean ticket 06 (`e7693dc3`). Patch B is far out of date, because `tests/http/actions.rs` now has 1,574 lines. Patch C (the three Agent traits, one impl each) is not landed, and the idea is a note on the [test-suite-lean map](../../wayfinder-maps/test-suite-lean/map.md). Patch A is down to one item: the unused `parking_lot = "0.12"` line in `Cargo.toml`. The build of [issue 26](../ready/26-chore-dead-entries-in-the-guardrail-registers.md) removes it.
