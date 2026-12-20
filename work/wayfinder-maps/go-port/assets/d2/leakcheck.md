# D2 clean-room leak check (2026-12-20)

Prompt assembled: `prompt-full.md` (90,865 bytes, 11,233 words: `designer-prompt.md`, `spec.md`, and all 7 Go files of `internal/application/storespec/`).

## `research-15-leakcheck.py`

```text
# identifiers in list: 3399
file	words	distinct_ids	id_hits	src_paths	id_hits_per_1k_words	examples
work/wayfinder-maps/go-port/assets/d2/prompt-full.md	11233	78	291	0	25.9	NarratorMode, ResponseLength, CallKind, MessageKind, SwipeState, EventRecord, user_version, DisplayName
```

## Extra D2 storage checks

- `src_paths`: **0**
- Rust paths / `.rs` / `src/` / `::` / `/workspace` / `/home/` / `work/`: **0**
- Rust SQLite schema table names (`message_swipes`, `game_docks`, `deleted_seeds`, `prompt_presets`, `mode_preset_registry`, `story_messages`, `schema_migrations`, `world_maps`, `world_triggers`): **0**
- Internal bracketed traceability tags in `spec.md`: **0**
- All 78 distinct identifier hits audited: every hit is a `CONTEXT.md` / `storespec` exported symbol, a `GameExport` JSON tag (`export.go`), a public provider/data-schema name, or SQLite's built-in `PRAGMA user_version`.
