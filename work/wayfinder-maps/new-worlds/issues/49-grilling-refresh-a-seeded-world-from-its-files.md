# Grilling: refresh a seeded World from its files

Type: grilling
Status: open
Blocked by: —

## Question

How should edits to a seeded World's files under `data/worlds/<world>/` reach an existing database without forcing the player to delete and recreate the database?

## Context

- **Origin (owner, [ticket 14](14-build-objectives.md) decision 9, repeated across tickets 29, 36, and 40).** Startup seeding skips any World ID that already exists in SQLite (`src/bootstrap/load.rs`), so edits to `world.json`, `objectives.json`, `triggers.json`, `lorebook.json`, `map.json`, or Character cards never reach an existing database. Every World-data change currently requires starting a fresh database.
- **Graduated from `Not yet specified` in [the map](../map.md)** on 2026-12-21 because every playtest and manual play session on `main` hits this friction.

## Questions to settle

1. **Trigger mechanism:** Automatic sync on server startup, an explicit CLI flag (such as `python build.py run --refresh-worlds`), or a "Reload from files" button in the dashboard Worlds view?
2. **Player edits:** How does a refresh treat a World or Character card that the player edited through the dashboard (overwrite, warn and confirm, or skip edited records)?
3. **Existing Games on that World:** What happens to an in-progress Game when Objectives, Triggers, or Rooms change on its World (keep existing Swipe state as-is, validate/migrate, or warn when keys disappeared)?
4. **World Personas and built-in presets:** Should the same refresh cover `data/personas/<world>/` or built-in prompt presets, or stay strictly scoped to Worlds and their Characters?

Use `/grilling` and `/lplan`. Words are from `CONTEXT.md`.

## Output

The chosen refresh behaviour under `## Answer` and the build ticket it asks for.
