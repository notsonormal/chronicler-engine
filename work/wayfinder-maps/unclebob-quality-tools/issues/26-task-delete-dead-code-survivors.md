# Task: delete the dead code that the mutation survivors point at

Type: task (AFK)
Status: open
Blocked by: —

## Question

12 survivors of the ticket 20 run (all already sorted dead code in [asset 11](../assets/11-full-mutation-run.md)) point at code no behaviour needs: `Message::is_input_or_narration` (callers only in `tests/http/actions.rs`), `WorldManifest::default_scenario`, the unread `updated_at` / `created_at` row fields, the flag loop in `game_rules.rs` `movement`, and six migration steps in `storage/utils/plumbing.rs` that later steps undo. Delete them.

## Done when

- The code and the tests that only exercise it are gone; a migration step goes only after a check that an older-version database still migrates to the same schema.
- `python build.py mutants start` on the change leaves no survivor; `python build.py --no-browser` passes.
