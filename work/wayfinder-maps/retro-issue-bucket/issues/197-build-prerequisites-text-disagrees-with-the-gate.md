# The prerequisites in `build.py` and `README.md` disagree with each other and with the gate

Type: build (AFK)
Status: open
Blocked by: —

## Question

Can the prerequisite lists name the same tools and versions that the gate needs?

## Context

Source: `/retro` 2026-12-15 of the `retro-fixes-1215` batch run (coordinator session and its sub-agents). Found by the document review of the batch (pre-existing, not caused by it).

- **Known:** `build.py:42` says "Rust 1.85 or later"; `README.md:7` says Rust 1.88.0, pinned in `rust-toolchain.toml`.
- **Known:** `README.md` lists no `cargo-nextest`, no Node 22 (the `pi-tests` step) and no Vale. `python build.py clippy` now needs Vale on `PATH` (build ticket 188), so a fresh machine fails the cheapest step for a tool that no README names.

## Done when

1. One list of the tools the gate needs (`cargo-nextest`, Vale, Node 22, the pinned Rust toolchain), in the one place that owns it, and the other place points to it. No version in text that `rust-toolchain.toml` already pins.
2. `python scripts/validate_docs.py` passes.
