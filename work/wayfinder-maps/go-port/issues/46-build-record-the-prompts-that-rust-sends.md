# Build: record the prompts that Rust sends

Type: build
Status: open
Blocked by: 44

## Question

Can one command record every model request that the prompt checks compare Go against, from any Rust commit?

## Context

- **What it is for.** The Go tests in `internal/promptproof` compare each prompt byte for byte with a request that Rust sent. The recordings are in `internal/application/prompt/testdata/rust/` of the Go repo: 34 requests, with the `state_*.json` inputs beside them. Each slice of [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) needs new recordings from its own Rust commit.
- **How they were made [K].** A Python script started the Rust program with a fake model server, sent the requests, and copied `max_tokens` and `messages` from `llm_messages.raw_request_json`.
- **What is left [K].** Five scripts, recovered from old sessions: `~/.local/share/chronicler-evidence/go-port/prompt-recordings/`. They cover 25 of the 34. The other 9 are `options`, `options_guided`, `if_narration`, `authors_note`, `lore_placement`, `memory_writer`, `budget_cut`, `event_narration` and `retrigger`.

## Plan

1. Make one script from the five, and add the 9. It takes a Rust commit and an output folder. It builds that commit in a throwaway Rust worktree and calls no real model.
2. Put it in `work/wayfinder-maps/go-port/assets/record-prompts/`. It is a tool of this migration, the Go repo may not name this repo's paths, and the switch ends its use.
3. **Prove it before anyone trusts it:** at `0ca44729` it must give today's 34 files byte for byte. A file that differs is a finding. Explain it before you go on.
4. Let a later slice add a request with one entry. Slices [50](50-build-trigger-nudges.md) and [52](52-build-run-the-objective-check-in-the-job.md) add a nudge and an Objective check.

## Done when

One command gives the 34 files at `0ca44729` with no difference, and a second run gives the same files. No Go code changes.
