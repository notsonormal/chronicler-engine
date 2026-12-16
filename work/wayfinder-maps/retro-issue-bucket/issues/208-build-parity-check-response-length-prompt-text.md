# `scripts/eval/versions.py` duplicates `ResponseLength::prompt_text()` without a Rust parity test

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can `scripts/tests/test_eval_preset_versions.py` verify that `RESPONSE_LENGTH_PROMPTS` in `scripts/eval/versions.py` matches `ResponseLength::prompt_text()` in `src/domain/model/settings.rs`, so edits to the Rust prompt text cannot silently drift from eval replays?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`, Standards and Spec reviews of `prompt-evals-2/integration`).

- **Known:** `scripts/eval/versions.py` (added on `prompt-evals-2/integration`) mirrors `ResponseLength::prompt_text()` from `src/domain/model/settings.rs:339-350`.
- **Known:** `scripts/eval/request_staleness.py` intentionally excludes `src/domain/model/settings.rs` from its narrow request-path map, so changing `ResponseLength::prompt_text()` triggers neither a staleness warning nor a Python test failure.

## Done when

1. `scripts/tests/test_eval_preset_versions.py` parses or compares the four `ResponseLength::prompt_text()` strings in `src/domain/model/settings.rs` against `versions.RESPONSE_LENGTH_PROMPTS` and fails on mismatch.
2. `python build.py py-tests` passes.
