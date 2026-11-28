# Task: split `migrate_up_to` into one function per migration step

Type: task (AFK)
Status: resolved
Blocked by: 05

## Question

`migrate_up_to` in `src/adapters/driven/storage/utils/plumbing.rs` is one function of about 800 lines with CC 73: a flat list of `if due(N) { … set user_version N }` blocks. It grows with every schema change. Split it so each migration step is its own function, and `migrate_up_to` runs an ordered list of steps.

## Done when

- Behaviour is unchanged: same SQL, same order, same `user_version` after each step, same errors. The existing migration tests pass; add a test that the step list is in strictly rising version order with no gaps, if none exists.
- A new migration is added by writing one step function and one list entry.
- `python build.py` passes. `/code-review` run on the diff.

Context: [ticket 05](./05-grilling-crap-report-value.md).

## Answer

Done on 2026-11-28 (HEAD `81f7462d`, uncommitted). `migrate_up_to` in `src/adapters/driven/storage/utils/plumbing.rs` is now a runner over an ordered list. It holds no SQL itself.

- **Shape.** `MIGRATION_STEPS` is a private `const` list of `MigrationStep { version, version_after, apply }`, built with `MigrationStep::at(version, apply)`. The runner opens the transaction, runs each step with `version < step.version <= up_to`, sets `user_version` to `step.version_after` after it, and commits. `LATEST_VERSION` is the `version_after` of the last entry.
- **Order check.** A compile-time `const _: () = { … assert!(…) }` beside the list fails the build when a step does not follow the version the step before it sets.
- **How to add a migration.** Write one step function at the end of the file and add `MigrationStep::at(36, <fn>),` at the end of `MIGRATION_STEPS`. The runner writes `user_version`. Keep the steps in version order in the file: `scripts/tests/test_trial.py` reads the SQL literals of the file in source order.
- **Kept oddity.** Step 10 has always written `user_version` 11. Its entry says so, with a comment.
- **Shared helpers with the same SQL.** `replace_in_preset_texts` serves both preset rename steps. `warn_games_with_unknown_world` serves the orphan warnings of steps 19, 23 and 24.
- **Frozen logic.** Step 25 calls `display_name_as_of_step_25`, its own copy of the display-name rule, so the applied migration does not change when the domain rule changes. It and the step 23 column re-add carry `jscpd:ignore` marks with a reason.
- **Proof.** `tmp/sql_compare.py`: all 108 step literals identical and in order, same versions, same `user_version` writes, same error texts. The spec reviewer's own structural compare matched all 26 steps. Full gate: `logs/build_20261128_154917_629736.log`. `/code-review` by the coordinator: Spec no findings; Standards findings all applied.
