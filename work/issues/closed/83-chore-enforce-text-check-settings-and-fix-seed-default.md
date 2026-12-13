# Text check settings cannot hold `Disabled` with auto-check on, and the shipped settings say so

Source: [Decide the product behaviour, and review the dispositions that cost work](../../_closed/state-machines-next/issues/06-grilling-decide-the-behaviour-and-review-the-dispositions.md), machine D2, question 10 of ticket 04 (owner, 2026-12-12). Evidence: the D2 section and work ticket A of [the ticket 04 dispositions](../../_closed/state-machines-next/assets/04-dispositions.md).

## Problem

`TextCheckSettings` (`src/domain/model/settings.rs`) has `pub` fields, so it can hold the pair `mode = Disabled` with `enable_auto_check = true`. The default holds that pair (`TextCheckMode::default()` is `Disabled`, `default_enable_auto_check()` is `true` in `src/domain/model/utils/settings_defaults.rs`), and the shipped `data/settings.json` holds it too (`"enable_auto_check": true`). `seed_settings` writes it with no normalisation. A normaliser (`effective_enable_auto_check`) repairs the pair on read, so no client sees a wrong result today. The invalid state exists only in the stored row and in the type.

Disposition: **explicit in the code** (no migration).

## Goal

- Private fields in `TextCheckSettings`, a checked constructor `TextCheckSettings::new(mode, requested_auto_check)` that normalises, and getters (`mode()`, `auto_check()`, `ignored_words()`).
- `#[serde(from = "RawTextCheckSettings")]` (or the same normaliser) repairs a stored or seeded pair on read. The stored JSON shape does not change.
- Remove `effective_enable_auto_check` and `set_mode_and_auto_check`. Their work moves into the constructor. Update the call sites (the Settings template, the action handler, the Settings handler).
- Change the shipped `data/settings.json` to `"enable_auto_check": false`, so the file shows the real value (owner, Q10).

Read each call site again first: the line numbers in the evidence date from 2026-11-09.

## Done when

1. No code path builds or reads a `TextCheckSettings` with `Disabled` and auto-check on.
2. A unit test reads the JSON `{"mode":"Disabled","enable_auto_check":true}` and finds auto-check off.
3. `data/settings.json` holds `"enable_auto_check": false`.
4. The text check scenarios in `docs/specs/` pass with no change, and no migration step is added.
5. `python build.py clippy` and `python build.py test-pattern` for the new tests pass.

## Answer

Closed 2026-12-13 as superseded by [simplify ticket 03](../../wayfinder-maps/simplify/issues/03-task-simplify-text-check-and-ignore-world-names.md) (merged to `main` in `1da60a6f`). `TextCheckSettings` and `data/settings.json` now hold only `mode` and `ignored_words` (no `enable_auto_check`), so the invalid `(Disabled, enable_auto_check = true)` state is unrepresentable. `src/domain/model/settings_tests.rs` verifies that older stored JSON carrying `enable_auto_check` still parses cleanly.
