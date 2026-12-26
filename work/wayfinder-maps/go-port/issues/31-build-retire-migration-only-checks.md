# Build: retire the migration-only checks after the switch

Type: build
Status: open
Blocked by: 19, 28

## Question

After the switch, which Go tests, fixtures, guardrails and docs exist only to prove that Go matched Rust, and which should be deleted or turned into Go's own checks?

## Context

- **Owner request (2026-12-21):** "Ideally, I don't want anything to be after the switch, but obviously there's probably a certain amount of cleanup that needs to be done afterwards... This is more like, what excess can we remove that's only there for the verified migration?" The owner approved this ticket as the one piece of work that belongs after the switch.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` after tickets 19 and 28 merge; Rust repo becomes the private archive after ticket 19. Rust paths, ticket numbers and `work/` paths must not appear in the Go repo (`./scripts/public_check.sh`).
- **Why this runs after the switch:** Each item below compares Go against Rust or Rust artefacts. Once ticket 28 has synced the last Rust change and ticket 19 has switched, the comparison has served its purpose, and keeping it costs gate time and confuses a new contributor.
- **Candidates known at `dfdd654` [K]:**
  - `internal/promptproof`: 3 test files and recorded Rust requests in `testdata/rust/` (`narration.request.json`, `quantifier.request.json`, the two answers, `state_death_flag.json`), proving prompts byte-for-byte against Rust.
  - The 16-part DOM parity check against Rust snapshots (`render/testdata/dom_parity/`) and the 5-case Markdown parity check against Rust output (`markdown/parity_test.go`).
  - `shared.lock` and the `shared` guardrail (`internal/guardrails/shared.go`), `scripts/sync_shared.py` (ticket 19 already deals with both at the switch; check what remains).
  - `legacy_world_load_test.go`: loads a World directory in the Rust format.
  - `docs/fit-notes.md` (the Rust-to-Go parity notes) and references to Rust or "the reference implementation" in Go docs and comments.
  - The dual-mode Python trial tools (`scripts/game_export.py`, `trial.py`, `blind_playtest.py`, `eval/`) that ticket 19 merges from `origin/go-port/18-trial-export`; they run against both Rust and Go.
  - Any other check the inventory finds that reads a Rust file, a Rust fixture or compares with Rust output.

## Plan

1. **Inventory every migration-only item** in the Go repo at the post-switch commit: tests, fixtures, guardrails, scripts, docs and comments that mention Rust or read Rust artefacts. Search broadly (`grep -rli rust`, testdata names, `shared`, `parity`, `legacy`, `fit-notes`).
2. **Classify each item** and present the table to the owner once for approval (this is the owner-decision checkpoint):
   - **Delete:** no longer protects Go behaviour (for example a guardrail that only reads Rust-owned shared files).
   - **Convert:** still catches a real Go regression, but as Go's own check. For example `promptproof` can keep a fixed expected prompt for a shipped Game without saying it equals Rust, and the DOM snapshots can stay as Go's regression snapshots; say what the expected value is anchored on.
   - **Keep:** still needed for another reason (for example a test that a provider wire format is byte-correct).
   - For each, say what coverage is lost and why that is acceptable.
3. **After the owner rules, do the deletions and conversions:** remove dead files and fixtures, rewrite tests so they stand on Go's own contracts, update `docs/testing.md` and every doc link, and keep the spec coverage (`843 / 843`) and the three TLA+ model checks intact.
4. **Verify with the full gate** (`./scripts/gate.sh`) and `./scripts/public_check.sh` (0 findings). Record the old and new gate time. Merge to Go `main` and push.

## Not in scope

- Do not change player-visible behaviour, prompts, specs or the TLA+ models.
- Do not delete tests that prove Go's own contracts or the spec scenarios; only migration-comparison material goes.
- Do not add new features or start group (ii) work.

## Failure modes

- **Deleting a check that still protects Go:** a converted regression check must still fail when the protected behaviour breaks; prove one mutation or one temporary break per converted check.
- **Breaking trace tests or the `843 / 843` guardrail:** some parity tests carry the only tag for a spec scenario; move the coverage, never drop it silently.
- **Leaving a Rust path or ticket number in a comment or fixture:** `./scripts/public_check.sh` must report 0 findings on tracked files.

## Done when

1. The Answer holds the inventory table and the owner's rulings for each item.
2. Every migration-only item is deleted or converted, and `docs/testing.md` describes the resulting test suite.
3. The full gate passes with `843 / 843` scenarios, all TLA+ traces, all rapid suites and 219/219 Playwright, `./scripts/public_check.sh` has 0 findings, and the gate time is recorded.
4. Changes are merged to Go `main` and pushed, with the commit SHA in the Answer.

## Comments

- 2026-12-25: keep `compare_game.py` and its steps (`assets/record-prompts/`). They become a check between two versions of Go: retro ticket [247](../../retro-issue-bucket/issues/247-build-the-long-game-compares-two-versions-of-go.md). Only its Rust side goes.
