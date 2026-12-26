# Build: record the prompts that Rust sends

Type: build
Status: resolved
Blocked by: 44

## Question

Can one command record what the Rust program at any commit sends to the model and shows, so that Go can be compared with it?

## Context

- **What it is for.** The Go tests in `internal/promptproof` compare each prompt byte for byte with a request that Rust sent. The recordings are in `internal/application/prompt/testdata/rust/` of the Go repo: 34 requests, with the `state_*.json` inputs beside them. Each slice of [ticket 28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) needs new recordings from its own Rust commit.
- **How they were made [K].** A Python script started the Rust program with a fake model server, sent the requests, and copied `max_tokens` and `messages` from `llm_messages.raw_request_json`.
- **What is left [K].** Five scripts, recovered from old sessions: `~/.local/share/chronicler-evidence/go-port/prompt-recordings/`. They cover 25 of the 34. The other 9 are `options`, `options_guided`, `if_narration`, `authors_note`, `lore_placement`, `memory_writer`, `budget_cut`, `event_narration` and `retrigger`.

- **The pages too.** `TestScreenPartDOMParityAgainstRust` (`internal/scenarios/invariants_dom_parity_test.go`) compares Go with pages of the Rust program, in `internal/adapters/http/render/testdata/dom_parity/`. Slices 51 and 53 need its `worlds` page again. How those pages were recorded is not written down; the test holds the two Actions.
- **Disk [K].** `/workspace` had 16 GB free on 2026-12-24. The seven Rust commits must share one build folder.

## Plan

1. Make one script from the five, and add the 9. It takes a Rust commit and an output folder. It builds that commit in a throwaway Rust worktree and calls no real model. Read each request at the fake model server and not from the database, so that the script can drive any program with the same HTTP forms. Ticket [28](28-build-catch-up-with-rust-changes-since-the-last-sync.md) drives the Go program with it.
2. Put it in `work/wayfinder-maps/go-port/assets/record-prompts/`. It is a tool of this migration, the Go repo may not name this repo's paths, and the switch ends its use.
3. **Prove it before anyone trusts it:** at `0ca44729` it must give today's 34 files byte for byte. A file that differs is a finding. Explain it before you go on.
4. Record the `worlds` page of the DOM parity test in the same way, and prove it against today's file.
5. Let a later slice add a request with one entry. Slices [50](50-build-trigger-nudges.md) and [52](52-build-run-the-objective-check-in-the-job.md) add a nudge and an Objective check.

## Done when

One command gives the 34 files and the `worlds` page at `0ca44729` with no difference, or with each difference explained. A second run gives the same files. The throwaway worktree is gone. No Go code changes.

## Answer

Done on 2026-12-24. The script and its README are in `work/wayfinder-maps/go-port/assets/record-prompts/`: `python3 record_prompts.py <Rust commit> <output folder> --compare <folder>`.

- **Rust:** at `0ca44729` the 34 requests and the Worlds page equal today's files byte for byte, in three runs. It also ran at `84049670`, where 29 of the 35 files change.
- **Go:** the same script drives the Go program (the README has the command). At Go `209a1c3` the running program sends all 34 requests byte for byte as Rust does. Before this, only the prompt builders of Go were compared.
- **The page** differs between the programs only in white space between tags, which `TestScreenPartDOMParityAgainstRust` ignores.
- **Known difference, left as it is:** `/debug/state` names the kind of a Message in another form (`narration` in Go, `Narration` in Rust). The script reads both.
- **To add a request:** one entry in `recordings.json`. A request of a new kind that has no canned reply stops the run.
- **Clean up at the end of the catch-up:** the build folder `~/.cache/chronicler-targets/record-prompts-d88cc862` (3.6 GB).
