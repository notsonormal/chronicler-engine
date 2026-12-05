# Task: delete the dead code that the mutation survivors point at

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

12 survivors of the ticket 20 run (all already sorted dead code in [asset 11](../assets/11-full-mutation-run.md)) point at code no behaviour needs: `Message::is_input_or_narration` (callers only in `tests/http/actions.rs`), `WorldManifest::default_scenario`, the unread `updated_at` / `created_at` row fields, the flag loop in `game_rules.rs` `movement`, and six migration steps in `storage/utils/plumbing.rs` that later steps undo. Delete them.

## Done when

- The code and the tests that only exercise it are gone; a migration step goes only after a check that an older-version database still migrates to the same schema.
- `python build.py mutants start` on the change leaves no survivor; `python build.py --no-browser` passes.

## Round 1 (2026-12-05)

- Implementer (worktree `dead-code-survivors`): all 12 deleted, none live. Also removed `DbCharacter.created_at` and `DbPersona.updated_at` (equally unread) and the `created_at, updated_at` reads from four `SELECT`s; the table columns stay.
- Migration steps 15, 17, 18 and 21 deleted without renumbering: the step before each one now covers the retired version (`MigrationStep::retiring`, the way step 10 already writes 11), so every stored `user_version` keeps its meaning and `LATEST_VERSION` stays 35. Known differences: a fresh database has the `games` posture columns mid-table (reads name their columns), and a database below 17 keeps `messages.sender` until step 28 drops it.
- Proof: a baseline from HEAD (schemas at v14–21, the rows of a seeded story at v27, the final schema) and two tests that migrate from v0 and from each older version; both passed with the old `plumbing.rs` and with the new one. The coordinator removed the two tests and the baseline before landing: the baseline freezes the v35 schema, so the next migration would fail them without a fault, and the mutants of `retiring` are all unviable (the compile-time chain check), so the tests caught none. Both are kept in [assets/26-migration-proof](../assets/26-migration-proof/).
- Mutants: run `20261205-003009-all` over the 9 changed functions, 25 mutants, 15 caught, 10 unviable, 0 missed. The changed-function form failed its baseline because the tool copies only `src/` changes, so the agent ran `--all --commit` on a dangling commit of the working tree.
- Tool fault found: `copy_caller_changes` in `scripts/mutation.py` fails on an untracked file in a new folder (no parent folder made). Not fixed here.
- `--no-browser` passed (`logs/build_20261205_015022_628185.log`, 1,827 passed, 3 skipped).
- Review (2026-12-05): the steps retired are four (15, 17, 18, 21), as asset 11 lists; "six migration steps" above counted the two survivors of step 18 and the two of step 15 as steps. The proof compared columns as a set: column order differs on a fresh database (the `games` posture columns), and nothing reads `games` by position (`SELECT *` or an `INSERT` without names), so order is not part of the schema here. The `retiring` constructor was replaced by plain `version_after` fields, as step 10 has.

## Answer

2026-12-05: committed as `21ee22a1`. All 12 dead-code survivors are gone. Migration steps 15, 17, 18 and 21 are retired: the step before each carries its number in `version_after`, so every stored version still migrates (checked against a v14 baseline, column sets equal). Mutation run `20261205-003009-all` left no survivor; the rerun after the review fixes (`20261205-113648-all`) is handled in a follow-up commit, per the after-plan rule of 2026-12-05. Full gate green: `build_20261205_125509_2846536` (with ticket 29).
