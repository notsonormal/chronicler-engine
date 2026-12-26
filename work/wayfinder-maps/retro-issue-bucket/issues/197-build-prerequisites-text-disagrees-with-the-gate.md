# The prerequisites in `build.py` and `README.md` disagree with each other and with the gate

Type: build (AFK)
Status: resolved
Blocked by: —

## Question

Can the prerequisite lists name the same tools and versions that the gate needs?

## Context

Source: `/retro` 2026-12-15 of the `retro-fixes-1215` batch run (coordinator session and its sub-agents). Found by the document review of the batch (pre-existing, not caused by it).

- **Known:** `build.py:42` says "Rust 1.85 or later"; `README.md:7` says Rust 1.88.0, pinned in `rust-toolchain.toml`.
- **Known:** `README.md` lists no `cargo-nextest`, no Node 22 (the `pi-tests` step) and no Vale. `python build.py clippy` now needs Vale on `PATH` (build ticket 188), so a fresh machine fails the cheapest step for a tool that no README names.
- **Recurrence (2026-12-16, `prompt-evals-2` tickets 05–06, `5a1fdb8a`):** Three commits (`10496d9c`, `420bd768`, `3e8f467d`) merged to `origin/main` with Vale `SentenceLength` errors (`ENVIRONMENT.md:104`, `docs/diataxis/reference/frontend/dashboard.md:63`, `docs/specs/dashboard.md:342`), blocking `python build.py` on `prompt-evals-2/integration` until fixed there (`e1a04183`).

## Done when

1. One list of the tools the gate needs (`cargo-nextest`, Vale, Node 22, the pinned Rust toolchain), in the one place that owns it, and the other place points to it. No version in text that `rust-toolchain.toml` already pins.
2. `python scripts/validate_docs.py` passes.

## Answer

Closed on 2026-12-23 (owner): only the Rust version has this problem, and the Go port replaces it. Go has one list, `mise.toml`, and the gate checks that each tool exists. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
