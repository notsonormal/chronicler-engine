---
diataxis: reference
title: Startup and Bootstrap
---

## Two-Phase Bootstrap

Bootstrap has two phases with a strict boundary:

- **File seeding** reads JSON seed files and creates missing database rows for keys absent from `deleted_seeds`. Seeding is idempotent. When a seeded World sits in `deleted_seeds`, startup skips its World, map, Triggers, Lorebook, Characters and World Personas without warning on its persona folder.
- **DB-first runtime** uses database rows for all subsequent reads.

Seeding only creates rows. An edit to a seed file never reaches a database that already holds its key. The seed pass checks for the key before it writes. Seed files are the World, map, Trigger, Lorebook, Character and Persona files. The key of a map, Trigger file or Lorebook file is the key of its World. A deleted World, Character or Persona does not come back, because its key stays in `deleted_seeds` as a tombstone.

File seeding reads the Worlds, Triggers, Lorebooks, Characters and Personas of `data/` and of each `--seed-dir` folder, and the HTTP server serves `images/` from each folder under `/data/images/` (and under `/<seed-dir>/images/` for a relative `--seed-dir`). The test World, its Characters, the test Personas and the test images live in `tests/data/`, so only a run with `--seed-dir tests/data` seeds and serves them.

### Seeding Order

The dependency invariant for seed rows is:

- **Worlds and maps precede Characters and World Personas.** Character and World Persona rows depend on the World being present.
- **Settings are independent.** Their seed pass inserts the singleton row when it is absent. A malformed `data/settings.json` halts bootstrap. It is the one fail-loud exception to skip-and-continue.

Seeding completes before the HTTP server starts. A malformed World, map, Trigger, Lorebook, Character, Persona or preset file is skipped with a warning, and seeding goes on. A malformed map file skips its World.

## Game-State Initialization

Bootstrap picks the most recently updated Game of the selected World through `GameCatalogue`. The selection uses the same order as the Games list.
A World with no Game gets one through
`GameCatalogue::create_game`, the path the Games page uses.

## Schema Files

`validate-data` checks the World, map, Trigger, Lorebook, Objectives, Character, Persona and settings files against the JSON Schema files under `data/schemas/`. The schemas name the fields of each file and refuse other fields. A Persona file uses the Character schema without the fields that only a Character has. Trigger files must keep unique keys within their World, and Lorebook files must keep unique Character mode and lore entry keys. `validate-data` fails on invalid Scenario fired Triggers, Lorebook Character modes, or Trigger entry loads. It warns on missing Trigger Character, Room, or Region references, unreachable keyed entries, or always-on entries in Trigger loads.

## Invariants Outside the Schemas

### Character identity and file locations

- The key of a Persona is the stem of its file name.
- World Persona files live at `personas/<world_id>/*.json` inside a seed folder (`data/` or a `--seed-dir` folder). Free Persona files live directly at `personas/*.json`.
- Character files live at `characters/<group>/*.json` inside a seed folder (`data/` or a `--seed-dir` folder), where `<group>` is the world's `characters_dir` value. When that value is empty, the loader uses the world `id`.
- World Trigger files live at `worlds/<world_id>/triggers.json` inside a seed folder (`data/` or a `--seed-dir` folder).
- Optional World Objective files live at `worlds/<world_id>/objectives.json` inside a seed folder: an ordered array of Objectives. A World without the file has none. Like the other World files, it is read only when the World is not yet in the database. So an edit of it never reaches a World that a database already holds.
- Optional World Lorebook files live at `worlds/<world_id>/lorebook.json` inside a seed folder (`data/` or a `--seed-dir` folder).

### Seed-only world pointers

`WorldManifest.map_file` and `WorldManifest.characters_dir` are file pointers used during seeding. Conversion to `WorldCard` strips those pointers, so the runtime world card carries no filesystem locations.

## Document References

- [Storage design](../explanation/storage_design.md) — why seeding blocks startup, why it runs in its order, and why it writes outside `GameWriter`.
