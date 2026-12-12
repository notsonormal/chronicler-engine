# Fix POST /games validation and remove dead deps and duplicate images

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

How do we fix `POST /games` form validation and drop dead Cargo dependencies and unreferenced duplicate images in one small cleanup?

## Context

- Sending an empty `POST /games` body returns a raw Serde `422` (`missing field world_key`) because the form struct in `src/adapters/driving/http/games/handlers/games.rs` lacks `#[serde(default)]`.
- Sending a nonexistent `world_key` to `POST /games` returns `400` `"The Game settings are incomplete."` instead of naming the unknown World.
- Five Redmist images in `data/images/` (`carla_crop.png`, `gabriella_crop.png`, `jezebel_crop.png`, `lisette_crop.png`, `louise_crop.png`, 5.3 MB total) are byte-for-byte identical to their `*_headshot.png` files and have zero references in `src/`, `data/`, `assets/`, `tests/`, or `docs/`.
- `Cargo.toml` enables the unused `axum` `"ws"` feature (zero WebSocket uses in `src/` or `assets/`) and depends on `once_cell` even though Rust 1.88 provides `std::sync::LazyLock`.

## Scope

1. Add `#[serde(default)]` to the `POST /games` form struct in `src/adapters/driving/http/games/handlers/games.rs` and return a clear `400` validation message for an empty body or nonexistent `world_key`.
2. Delete the five unused duplicate `data/images/*_crop.png` files.
3. Drop the unused `"ws"` feature from `axum` in `Cargo.toml`.
4. Replace `once_cell` usages (`src/application/prompting/sanitize.rs`, `src/application/agents/options/utils/parser.rs`, and any others) with `std::sync::LazyLock` and remove `once_cell` from `Cargo.toml`.
5. Update any affected specs in `docs/specs/games.md` and HTTP tests in `tests/http/games.rs`.

## Done when

- Empty `POST /games` and unknown `world_key` return clean `400` error messages instead of raw Serde `422` or misleading copy.
- The five unused `data/images/*_crop.png` files, `axum`'s `"ws"` feature, and `once_cell` are removed.
- `python build.py --no-browser` passes cleanly.

## Answer

Resolved 2026-12-12 in `f6c83234`: added `#[serde(default)]` to `CreateGameForm` (`SCENARIO: 17.10`), deleted all 5 duplicate `data/images/*_crop.png` files, removed `axum`'s `"ws"` feature, and replaced `once_cell` with `std::sync::LazyLock`. `python build.py --no-browser` passed (269 guardrails, 980 integration tests, 671/671 spec scenarios).
