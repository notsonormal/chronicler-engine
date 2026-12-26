# Build: parity close and the switch (S15)

Type: build
Status: claimed
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 35, 40, 41, 42, 43, 54

## Question

Does the Go version do what slice S15 of the port plan covers?

## Context

- **The plan:** [port plan](../assets/port-plan.md), section 2.4, block S15. It names the specs, the Rust areas it replaces, the open tickets it reads, its done-when and its guessed Go lines. The plan wins when it and this ticket disagree.
- **In short:** Prove what the first slice did not prove, run the last test before the switch, and prepare the public repo.
- **Every slice also meets the common done-when** of section 2.3: the shared files synced at the start, each scenario covered or skipped with a reason, prompts proved byte for byte, browser scenarios green under the slot, the gate green, a `rapid` sequence test for the new state, the package budgets, and new rows of `docs/fit-notes.md` shown to the owner.
- **The last test** (plan, section 8, Question 7): no scenario skipped without an approved reason, the full gate green, a real-model session by the coordinator with evidence, and one session of about 30 minutes that the owner plays on Go.
- **Windows** (Question 6): the `.exe` with `harper-ls.exe` and the mock model.
- **Going public** (Question 4): `scripts/public_check.sh --history`. If it finds a private string, the public repo starts from one clean first commit. The private clone keeps its history.
- **Owner stops:** the approved skip reasons, his play session, and the moment of the switch.
- **Order to the switch (map Notes):** the pre-catch-up hardening wave (`21`–`27`, `29`, `30`, `32`, `35`) is complete; ticket 28 catches up with Rust; then this switch. Tickets `31` (retire migration-only checks), `33` (owner rulings on inherited defects), and `34` (Quantifier Character-match fix) run after this switch once Go owns all files.

## Done when

The done-when of block S15 and of section 2.3 hold. The Answer records the scenarios covered and skipped, the Go lines added against the guess, the gate time, and each group (i) ticket read with what became of it.

## Comments

### 2026-12-21 — S15 automated prep (S15.1 + S15.2) complete; paused at Checkpoint 3 HITL Switch Gate

All automated parity-close checks and evidence collection are complete at Go `main` **`9cc7b76`** (full report: [checkpoint-3-s15.md](../assets/checkpoint-3-s15.md)):

- **Shared files sync [K]:** matches Rust `0ca44729` (0 files changed).
- **Spec coverage [K]:** **843 / 843** declared scenarios tagged (`624` server + `219` browser), **0 skipped** (`internal/guardrails/skips.go` empty).
- **Full gate [K]:** `./scripts/gate.sh` passed in **560 s** (**219 / 219** Playwright green, all 3 TLA+ models + live trace validation, `CHRONICLER_FULL_RAPID=1`, `-race`, `golangci-lint`, `public_check.sh`).
- **Pre-public check [K]:** `./scripts/public_check.sh` has **0 findings** on tracked files; `--history` has **40 findings** in early pre-S1 prototype commits -> confirms single clean initial commit export ([port-plan.md](../assets/port-plan.md) §8 Q4).
- **Trial tools T.2 live check [K]:** `trial.py run`, `resume`, `rebuild`, and `compare` on `origin/go-port/18-trial-export` (`e44ca7d4`) all exited `0` against Go `9cc7b76` using a local mock server (0 real API tokens).
- **Release bundles [K]:** fresh `windows-amd64/` (121 MB, PE32+ verified) and `linux-amd64/` (124 MB) built in `/workspace/chronicler-engine-go/tmp/release-s15/`.
- **Coordinator live Chrome session [K]:** `redmist_estate` on `OpenCode Go / deepseek-v4.1-flash` + live `harper-ls` 3.4.0, all **16 / 16** screen parts HTTP 200, **`35.3 MiB`** RSS, **6 verified PNG screenshots** (`s15-live-01`..`06.png`).
- **100 % speed check [K]:** 1-copy `all` median **`23.34 s`** (targeted **`0.93 s`**), uncached `go test -count=1 ./...` **`13.78 s`**, 3-copy targeted median **`2.78 s`**, **3-copy `all` median `68.86 s` (exceeds `30 s` target)** and 3-copy anon growth `3.485 GiB`. Root causes diagnosed in [checkpoint-3-s15.md](../assets/checkpoint-3-s15.md) §3.5 (`21.12 s` 1-copy compile+link across 39 binaries, `TestExportCLI` nested `go build`, `783 MB` uncached `render.New()` template parsing).

**Remaining owner HITL items before resolving this ticket (after Tickets 21–26 land on Go `main`):**
1. Rebuild fresh Linux and Windows release bundles (`scripts/release.sh`) from the post-Ticket-26 Go `main` commit.
2. Owner ~30-minute play session on post-Ticket-26 Go `main` (including Rewrite panel refit check per Decision 3A).
3. Native Windows mock smoke check on the rebuilt `windows-amd64/` release bundle.
4. Rulings on `Redmist Estate` / `Death Flag` public origin and single-clean-commit public export (Q4). **Origin ruled on 2026-12-21: the owner said every World may go public (`Redmist Estate` and `Death Flag` included).** The single-clean-commit export still needs his approval at the switch.
5. Approval to merge `origin/go-port/18-trial-export` (`e44ca7d4`) onto Rust `main` (Decision 4A), remove `shared.lock` / `scripts/sync_shared.py` / the 4-line shared-files note from Go `AGENTS.md`, and execute the repo switch.

### 2026-12-24 — Do these when Go owns the shared files

They waited for the switch so that nobody writes a Rust test for them first. Go already has the behaviour and a test for items 1 and 2.

1. Add a scenario to `story_memory.md`: a new Game starts with the entries that its opening names ([ticket 40](40-build-start-a-game-with-the-lore-its-opening-names.md)). Test: `testNewGameLoadsNamedEntries`.

   ```gherkin
   Given a World whose Scenario has a keyed Character present, an opening text that names a keyed Lore entry, and a starting Objective whose direction names another keyed Lore entry
   When the client starts a Game on that Scenario and sends its first Action
   Then the narrator prompt holds a <LoadedLore> block with the Character card and both Lore entries
   And it holds no keyed entry that the start does not name
   ```
2. Add a scenario to `story_log.md`: a World gains a Scenario during a Game ([ticket 43](43-build-remove-the-methods-that-only-tests-call.md)). Test: `TestAnOpeningRetryShowsNoImageAfterTheWorldGainsAScenario`.

   ```gherkin
   Given a Game whose opening Narration has a Retry, and the text of that Retry holds an image line
   When the client adds a Scenario to the World of the Game
   Then the opening .log-entry shows no image
   ```
3. Add the `/screen` consistency scenario from the Answer of [ticket 22](22-build-review-and-harden-go-architecture.md), drift 6.
4. Add scenarios for the rules R1 to R18 of [the catch-up report](../assets/rust-catch-up.md), section 4. Proposed texts are there, and ticket 28 writes their Go tests.
5. Fix [issue 103](../../../issues/pending/103-bug-scroll-anchoring-unpins-the-story-log-while-images-load.md): the story log stops short of its end while images load. It is one CSS rule and its test.

### 2026-12-24 — The trial tools get a ticket of their own

[Ticket 54](54-build-move-the-trial-tools-to-the-go-version.md) now holds the merge of `origin/go-port/18-trial-export`, which item 5 of the owner list above names. It also makes the replays read the Go data. Without it, a replay after the switch tests the presets of the archived repo in silence. Tickets [55](55-build-repair-the-go-tests-that-cannot-fail.md) and [56](56-build-the-go-gate-keeps-its-log-and-times.md) come from the same audit and do not hold up the switch.

### 2026-12-26 — Final checks repeated on Go `aebea4f`; the owner's session is next

Rust `main` has changed no shared file and no code since the catch-up (`8c4dbd92`).

- **Release gate:** `scripts/gate.sh --release` passed in 371 s: no reused result, forced trace validation, all 256 browser tests on Chromium. No scenario is skipped (`internal/guardrails/skips.go` is empty).
- **Bundles:** `scripts/release.sh` built Linux and Windows from `aebea4f`.
- **Real-model session on the Linux bundle** (The PK Girl): Actions, an event, text check preview with the bundled `harper-ls`, Retry, a Rewrite put into the story, Options, Stop, and a kill of the program during a Narration. The story was whole after the restart, and the next turn worked. The page had no sideways scroll at 375 px. Pictures and database: `~/.local/share/chronicler-evidence/go-port/play/coordinator/`.
- **Trial tools:** done, ticket 54.
- **Public check:** no finding in the tracked files, 40 in the history of the first prototype. So the single clean first commit still applies.
- **Open branch:** `new-worlds/start-and-chase` changes `data/` (three prompt presets and the three Worlds) and is not on Rust `main`. If it merges before the switch, Go needs one more sync. If not, it moves to the Go repo after the switch.

**Left for the owner:** the play session of 30 minutes (`~/.local/share/chronicler-evidence/go-port/play/start.sh`, port 19441), the check on Windows, and the approval of the switch.
