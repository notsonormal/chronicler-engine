# Build: the Games tab, narrator mode, Reset and the life of a Game (S5)

Type: build
Status: resolved
Blocked by: 05, 07

## Question

Does the Go version do what slice S5 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S5. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** Includes model 3 (the life of a Game).
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.

## Done when

The done-when of block S5 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Answer

Slice S5 is complete and merged into Go `main` at `4e02e0f` (`Merge S5: Games, narrator mode, Reset, and game life model`) on 2026-12-20 [K].

- **Shared files sync:** Checked `scripts/sync_shared.py --check --from /workspace/chronicler-engine` — `0 shared files changed` (`shared.lock` matches Rust `0ca44729`) [K].
- **What shipped:**
  - **Model 3 (`models/game_life/`):** TLA+ model (`GameLife.tla`, `Trace.tla`, `spec.md`, 3 accepted trace fixtures including `slot_reuse_drop_late.ndjson`, 4 refused fixtures) verified by TLC (5,798 states generated, 1,112 distinct states, 0 errors); `internal/application/gamelifeobs` observer; `internal/testkit/tlc/game_life.go`; live trace check (`TestLiveGameLifeTrace`) and 100-run `rapid` + TLC sequence suite (`TestGameLifeRapid`) wired into `scripts/gate.sh` [K].
  - **Game lifecycle, Narrator Mode, Reset, Author's Note & Saved Games pager:** `POST /reset`, `POST /games/{id}/switch`, `POST /games/{id}/delete`, `POST /games/{id}/settings`, `GET /fragment/games/{id}/settings`, `GET /screen?parts=games` (`games_page`), `games.html` + `game_settings_form.html`, serialized `HoldGameCreate`/`HoldGameSettings`/`ResetReturningID` under `jobs.engine`'s lock, full per-Job `jobspec.Settings` snapshot, and Interactive Fiction byte-for-byte `promptproof` (`state_if.json`, `if_narration.request.json`, `if_narration.response.txt`) [K].
- **Scenarios covered and skipped (`380 / 843` tagged, `0` gaps, `0` stale skips):**
  - Added **69 new scenarios** (+1 upgraded from partial): `games.md` 35 scenarios (`4, 6, 12–35, 38–39, 44–49, 54`; only `#11` remains skipped for Triggers), `narrator_mode.md` 3/3, `reset.md` 8/8, `actions.md` #30, `options.md` #9/#10/#22/#32, `browser_games.md` 18/18 (`tests/browser/games.spec.ts`), plus full `screen.md` #12 (`332` server + `48` browser = `380` total) [K].
- **Go lines vs guess (`port-plan.md` §2.4 S5 guessed +480):**
  - Real production + guardrails (excluding `internal/testkit/`): `21,525 -> 22,404` (**+879 lines** net across domain, application, observer, views, render, server, and templates); `internal/testkit/*`: `14,139 -> 14,211` (**+72 lines**) [K].
  - Package/file budgets: all files well under the 2,000-line per-file cap; 3 SQLite-linked test binaries [K].
- **Full gate (`./scripts/gate.sh` at `5a3a56e`):** Passed in **167 s** (`drift` 1 s, `public_check` 3 s, `gofmt+vet` 3 s, `golangci-lint` 7 s with 0 issues, `go test -race ./...` 30 s, 4 `rapid` suites 14 s, TLC trace validation including Model 3, Playwright 48 passed in 52 s) [K].
- **Group (i) tickets read:** None beyond D1/D2 rows already closed in S1 [K].
- **Fit notes (`docs/fit-notes.md`):** Updated scenario counts to `380 / 843` and removed stale later-slice notes for Games routes and the `games` part [K].
