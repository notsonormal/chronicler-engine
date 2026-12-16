# Keep a deleted seeded record deleted

Type: task (AFK)
Status: claimed
Blocked by: —

## Question

Make the boot seed skip the key of each seeded World, Character and Persona that a person deleted, so that a delete stays deleted.

## Context

- **Decided** (owner, plan review Q1, 2026-12-05). The database keeps the key of each record that a person deleted, and the seed skips those keys. New seed files still arrive in an existing database.
- **Facts** (known, tree `06375654`):
  - The seed runs at every boot and adds each World, Character and Persona file whose key the database does not hold (`src/bootstrap/load.rs:114-124`, `:148`, `:176`; the test at `src/bootstrap/load_tests.rs:225` pins this).
  - The World delete exists today (`Storage::delete_world`, `src/adapters/driven/storage/worlds.rs`). It refuses while the World has Games. A deleted seeded World comes back at the next boot.
  - A Character key is unique inside its World, so the record of a deleted Character holds the World key and the Character key.
- The deletes of Characters and Personas come with the editor's build. This ticket builds the rule and uses it for the World delete, so the editor's deletes only call it.
- Write a spec scenario in `docs/specs/worlds.md` for the World delete across a restart, and a bootstrap smoke test (`tests/bootstrap/`) if no spec test can see the boot.

## Done when

- A deleted seeded World stays deleted after a restart, and a new World file still arrives.
- The storage of the deleted keys can hold Characters and Personas, ready for the editor's deletes.
- `python build.py` passes, a `/code-review` runs and its findings are fixed, and the owner approves the commit.
