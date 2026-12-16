# The other deletion ideas of the ambition audit

Source: the ambition audit of 2026-11-28, track 02 ([report](../assets/ambition-audit-2026-11-28/02-delete-half/report.md), Recommendations; [inventory](../assets/ambition-audit-2026-11-28/02-delete-half/inventory.md))

## The ideas

[Issue 33](../closed/33-chore-land-the-ambition-audit-deletions.md) holds the four patches that the audit made. These ideas were not tried. The line estimates are the audit's.

| Idea | Lines | Risk |
|---|---|---|
| Remove repeated test set-up in the other test files, cluster by cluster, as `B-dedup-actions.patch` did for `tests/http/actions.rs`. Each test keeps its name and its scenario tag, and hand mutants must still fail it | About 4,200 to 5,900 in total (estimate weighted by file size); about 150 to 250 per hour of agent work | Low |
| Pair the 53 tests left in `tests/http/requires_migration/` with the tests that repeat them, and delete the proven repeats | About 250 per hour | Low |
| Collapse other abstractions that have one implementation, as `C-traits.patch` did | 30 to 40 per change | Medium: docs and names of seams change |
| Remove the second settings write path: `Storage::save_settings` (`src/adapters/driven/storage/settings.rs:96`) has no production caller and 22 test calls | 5 production lines, plus the test calls | Low |
| Choose one of the two HTML systems of the dashboard: 25 Askama templates, and HTML built with `format!` in `http/builders/` and `templates.rs` | Unknown | Large: a design decision |

The audit found that the Rust code cannot reach half its size without deleting behaviour that the spec covers. Without decisions of the owner, deletion reaches about 5,000 to 7,000 lines, 6 to 8 % of the Rust code.

## Done when

- A decision on which ideas to do. Each one done passes the full gate, and the spec check still covers every scenario.

## Comments

- 2026-12-15 (owner decision): closed. Merged into the [test-suite-lean map](../../wayfinder-maps/test-suite-lean/map.md), under Not yet specified. The audit of 2026-12-15 found idea 2 stale (`requires_migration/` is deleted) and idea 4 stale (`save_settings` is a test-seeding helper). Idea 1 overlaps tickets 09 and 11 of that map.
