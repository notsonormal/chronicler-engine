# The probe database ran a draft of migration step 35

Source: the ambition audit of 2026-11-28, track 04 (a side finding of its database checks)

## The defect

The probe database `target/ui-investigator/debug/chronicler_3001.db` has `user_version` 35 and a `scene_entries` table, and no `memory_entries` table (known, read on 2026-11-29). Step 35 of the migrations now creates `memory_entries` (`src/adapters/driven/storage/utils/plumbing.rs:75`). No commit ever created `scene_entries` in the migration code. The name appears only in the plan of [long-term memory ticket 17](../../wayfinder-maps/long-term-memory-and-state/issues/17-build-scene-entries.md) (commit `0aefa79a`). So a probe server ran an uncommitted draft of step 35, and the database now reads as migrated (inferred).

The migration runner trusts `user_version`, so step 35 never runs again on this database. The database file was last changed on 2026-11-22 at 18:59. Ticket 17's code landed at 23:47 the same day (`0aefa79a`). The track 04 report says that two branches used the same step number. No commit supports that, so the draft is the more likely cause (inferred).

## Impact

Every narrator Job reads the memory entries before it narrates (`memory_entries_before`, `src/application/pipeline/job.rs:277`, which reads `FROM memory_entries` in `src/adapters/driven/storage/stories.rs:205`). So on this database every Send, Retry and Autoplay turn fails with "no such table" (inferred from the code). The probe server of `/chronicler-ui-investigator` and the trials of `scripts/trial.py` use this database by default.

The track 01 agent of the audit met the fault in practice (known). It had to set `user_version` to 34 on its copy, so that step 35 ran again and created the table ([report](../assets/ambition-audit-2026-11-28/01-faster/report.md), section B1).

## Done when

- The probe database has the tables of the current schema: rebuilt, or repaired once by hand. Setting `user_version` to 34 is enough, because step 35 uses `CREATE TABLE IF NOT EXISTS` (`plumbing.rs:1027`). The leftover `scene_entries` table can then be dropped.
- A decision: whether the engine checks at startup that the tables of its schema exist, and fails loudly with the missing table, as the [invariant-audit map](../../wayfinder-maps/invariant-audit/map.md) asks of a migration.

## Comments

- 2026-11-29 (owner decision): delete the probe database instead of repairing it, and add **no** startup check of the tables. Owner: "we shouldn't be keeping all these massive target folders when we are done with them."
- 2026-11-29 (coordinator): done. `target/ui-investigator/` is deleted with its database. The next probe server makes a new database, seeded from `data/`. The Connection "Go check" (`conn-1793449507061-3a1cb15f`) lived only in that database, so `scripts/trial_setups/redmist_julian.json` now names the seeded Connection `opencode-go-deepseek-v4.1-flash`: the same provider and model, with `reasoning_effort` none. One difference: the seeded Connection sets a context window of 1,000,000 tokens, and "Go check" used the default of 32,768. The history stays at the 16,000 tokens of the setup. `scripts/tests/test_trial.py` passes (70 tests). The folder cleanup that this raised is [issue 43](../pending/43-chore-named-target-folders-in-the-main-checkout-are-never-pruned.md).
