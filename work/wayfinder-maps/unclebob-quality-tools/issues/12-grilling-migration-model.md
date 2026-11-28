# Grilling: how should the schema change, without a chain of steps that only grows?

Type: grilling (HITL)
Status: open
Blocked by: 10

## Question

How does the database follow a schema change, so that the code that does it stays small? Today every change adds a step to `MIGRATION_STEPS`, and no step can be deleted.

## Context

This came up in the review of the branch `long-term-memory-2` against `main` (2026-11-28), after [Task: split `migrate_up_to`…](./10-task-split-migrate-up-to.md). The thermo-nuclear review flagged `src/adapters/driven/storage/utils/plumbing.rs` at 1043 lines (801 on `main`). The owner said that moving the steps to another file misses the point: the migration code is too complicated for what the project needs.

Known, at HEAD `26f606cb`:

- `MIGRATION_STEPS` holds 26 steps up to version 35. `migrate_up_to` runs each step after the stored `user_version`. A new database runs every step, from version 0.
- **A step can never be deleted.** Any database must be able to climb from version 0. So frozen copies of domain rules stay too, for example `display_name_as_of_step_25`.
- Some steps rewrite data, not only the schema: `rename_available_npc_ids_in_presets`, `rename_latest_narration_in_presets` and `move_response_length_into_system_preset`.
- One step already drops data: `erase_games_for_event_record_change` deletes every Game.
- `plumbing_tests.rs` runs the steps up to version 27, and seven assertions pin version 35, in `plumbing_tests.rs` and `settings_tests.rs`.
- `CODING_STANDARDS.md` says: "Do not preserve backward compatibility unless the user asks for it." The owner said that no compatibility is needed between releases today. He also said that no data in the database matters more than any other data: Games, Settings, Connections and presets are equal. Not overindexing on that: the data has value, and a schema change should not throw it away as a rule.
- The dev database is `<target-dir>/debug/chronicler_<port>.db` (`ENVIRONMENT.md`). The boot fills a new database from `data/`.

Options raised in the chat (inferred, not prototyped):

1. **Steps that expire (the coordinator's lean).** One baseline function creates the schema as of a chosen version. A schema change adds a step, so a current database keeps its data. When every database in use has passed the steps, they fold into a new baseline. A database older than the baseline is refused with a clear message, or created again. With compatibility later, the baseline moves once per release.
2. **No steps.** One schema function, and a version (it could be a hash of the schema text). On a mismatch the database is created again from `data/`. The smallest code, but every schema change loses the whole database.
3. **Export and import through the domain types.** On a mismatch, every row goes out through serde, the database is created again, and the rows come back in. Not weighed yet: whether the domain types can round-trip a whole Game.
4. **Compare the schema automatically and alter the tables to match.** Not recommended: SQLite can alter tables only in limited ways, and a data rewrite cannot be derived from a schema difference.

## Decisions wanted

1. Model: which option, or another one?
2. How old a database must still open. This decides how long the tail of steps is, and when it folds.
3. What happens to a database that is too old: refused with a message, or created again on its own?
4. Who folds the tail, and when: at each commit that changes the schema, by hand, or at a release?
5. What the migration tests check after the change. The step tests that run up to version 27 lose their reason.

## Out of scope

The build. This ticket decides the model; a task ticket follows.
