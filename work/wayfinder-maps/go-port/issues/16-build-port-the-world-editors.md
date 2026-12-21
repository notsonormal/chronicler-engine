# Build: the World, Character, Persona and Trigger editors (S13)

Type: build
Status: resolved
Blocked by: 04, 07

## Question

Does the Go version do what slice S13 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S13. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S13 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

- **Merged commit [K]:** Go `main` at `8c91fa9` (`Merge S13: World, Character, Persona, and Trigger editors`). Shared files verified unchanged against Rust `main` (`0ca44729`, 0 shared files changed).
- **Scenarios covered and skipped [K]:** **83 new scenarios covered** (`worlds.md` 25/25, `characters.md` 18/18, `personas.md` 14/14, `triggers.md` 9/9, `screen.md` #13, `browser_worlds.md` 4/4, `browser_characters.md` 6/6, `browser_personas.md` 4/4, `browser_triggers.md` 2/2). Total tagged: **802 / 843** (`591` server + `211` browser). Skipped: ONLY Autoplay (`autoplay.md` 32, `browser_autoplay.md` 8, `changes.md` #6 = 41 scenarios, in flight on S12).
- **Done-when proof [K]:**
  - Every World, Character, Persona, and Trigger editor saves as a user copy over read-only D2 shipped data, tombstones deleted shipped keys (`ErrKeyReserved`), blocks in-use deletes (`ErrInUse`), and cleans up newly uploaded images on failed card saves (`DeleteImage` + `gcImages`).
  - Portrait upload enforces magic-byte MIME detection (PNG/JPEG/WebP), 10 MB per-slot / 21 MB body limits, immutable `nosniff` serving (`GET /images/{hash}`), and path-traversal/symlink containment across `/data/images/` and mounted seed dirs.
  - Legacy Rust-era World directory loads cleanly into SQLite and edits as a user copy without mutating shipped files (`internal/bootstrap/legacy_world_load_test.go`).
  - **All 16 / 16 screen parts pass Rust DOM parity** (`TestScreenPartDOMParityAgainstRust`, promoting `worlds` alongside S11's `rewrite-panel`), all **74** words-table HTTP routes pass `TestEachRowOfWordsTableWordsItsRoute`, and obsolete S7 `worlds` route stubs were removed from `tests/browser/dashboard_part1.spec.ts` and `dashboard_part2.spec.ts`.
  - 100-run `rapid` copy-on-edit and tombstone suite (`TestRapidCopyOnEditAndTombstones` in `internal/application/catalogue/catalogue_rapid_test.go`) passed.
- **Go lines added vs guess [K]:** Real production lines grew from `31,101` to `35,788` (**`+4,687`** vs the pre-S1 `1,420`-line guess and vs `5,575` Rust lines, `~0.84x` consistent with Checkpoint 2's calibrated ratio). Testkit lines: `14,793`. Test binaries: **39** (**4** SQLite-linked). Every file stays within the 2,000-line budget.
- **Full gate [K]:** `./scripts/gate.sh` passed in **586 s** (`211 / 211` Playwright browser tests green, `golangci-lint`, `go vet`, `-race`, TLC trace validation, `CHRONICLER_FULL_RAPID=1`, and `scripts/public_check.sh` all green).
- **Group (i) ticket disposition [K]:**
  - `work/wayfinder-maps/invariant-audit/issues/02-grilling-runtime-world-validation.md` (HITL grilling): read during S13. Go's World/Character/Persona/Trigger editors already enforce key slug rules forbidding `/ ? # %` (`http-08`), strict 400 refusal of invalid posture/narrator-mode/perspective/tense (`http-09`), `DefaultScenarioID` matching `worlds.md` (`world-01`), and `map.json`/`scenarios.json` validation. The broader HITL grilling questions (cross-file boot validation of Scenario Characters / Trigger Rooms / Relationship partners / unknown JSON keys and the post-switch role of `validate_data.py`) stay open on `invariant-audit 02` for post-switch owner grilling. Noted on ticket 02.
- **`docs/fit-notes.md` rows added [K]:** Updated coverage and §6 DOM parity counts (16/16 parts active) in Go `docs/fit-notes.md`.
