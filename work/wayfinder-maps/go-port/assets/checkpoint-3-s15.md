# Checkpoint 3 (100 % parity close): Slice S15 evidence report

Prepared on 2026-12-21 on `/workspace/chronicler-engine-go` `main` at commit **`9cc7b76`** (after completing all feature slices S1–S14 and Trial CLI T.1). All automated prep for [ticket 19](../issues/19-build-close-parity-and-switch.md) (S15.1 and S15.2) is complete. Ticket `19` stays `Status: claimed` until the owner completes the four human-in-the-loop (HITL) switch checks below.

## 1. Executive summary [K]

| Check | Result at `9cc7b76` | Target / Status |
|---|---|---|
| Shared files (`scripts/sync_shared.py --check`) | Matches Rust `0ca44729`, **0 files changed** | **PASS** |
| Spec coverage (`internal/guardrails/skips.go`) | **843 / 843 declared scenarios tagged** (`624` server + `219` browser), **0 skipped** (`var Skips = []Skip{}`) | **PASS** |
| Full gate (`./scripts/gate.sh`) | **560 s** — `gofmt`, `go vet`, `golangci-lint`, `go test -race ./...`, all 3 TLA+ models + live trace validation, all `CHRONICLER_FULL_RAPID=1` suites, `public_check.sh`, **219 / 219** Playwright green | **PASS** |
| 16-part DOM parity vs Rust | **16 / 16** `render.KnownParts` matched (`internal/scenarios/invariants_dom_parity_test.go`) | **PASS** |
| Long-story Markdown parity vs Rust | **5 / 5** byte-for-byte (`internal/adapters/http/markdown/parity_test.go`) | **PASS** |
| Pre-public check (tracked files) | `./scripts/public_check.sh`: **0 findings** | **PASS** |
| Pre-public check (git history) | `./scripts/public_check.sh --history` (182 commits): **40 findings**, all in early pre-S1 prototype/judging commits -> confirms single clean initial commit export ([port-plan.md](port-plan.md) §8 Q4) | **OWNER DECISION (Q4)** |
| Trial tools T.2 live verification | `trial.py run`, `resume`, `rebuild`, `compare` on `origin/go-port/18-trial-export` (`e44ca7d4`) all exit `0` against Go `9cc7b76` (0 real API tokens) | **PASS** |
| Fresh release bundles (`./scripts/release.sh --target all`) | Built `windows-amd64/` (**121 MB**, verified PE32+) and `linux-amd64/` (**124 MB**) in `/workspace/chronicler-engine-go/tmp/release-s15/` | **BUILT (Windows smoke awaits owner)** |
| Coordinator Chrome DevTools real-model session | `redmist_estate`, `OpenCode Go / deepseek-v4.1-flash`, live `harper-ls` 3.4.0, all **16 / 16** `/screen?parts=` HTTP 200, **`35.3 MiB`** RSS, **6 visually verified PNGs** | **PASS** |
| Codebase size | **`35,936`** real prod + guardrails, **`14,822`** `internal/testkit/*`, **`50,745`** `*_test.go`; **47** packages, **39** test binaries (**4** SQLite-linked) | **WITHIN RE-BASELINED SCALE (+10.6 % vs 32.5k)** |
| 100 % speed check — 1-copy `all` / targeted median | **`23.34 s`** `all` / **`0.93 s`** targeted; uncached `go test -count=1 ./...` **`13.78 s`** | **FAST (1-copy & targeted)** |
| 100 % speed check — 3-copy `all` / targeted median | **`68.86 s`** `all` (p90 `103.33 s`) / **`2.78 s`** targeted; 3-copy anon growth **`3.485 GiB`** | **EXCEEDS 30 s PASS TARGET (diagnosed in §3)** |

---

## 2. Audit of `first-slice-fit-report.md` §7 ("What the slice did not test") [K]

Every bullet of the original first-slice gap list is accounted for:

| # | Gap in `first-slice-fit-report.md` §7 | Proof or disposition at `9cc7b76` |
|---|---|---|
| 1 | Text check (`harper-ls` 3.4.0) | **Proved.** Supervised stdio LSP adapter landed in S14 (`a54426d`), `actions.md` #36–40/#43 pass against real `harper-ls` 3.4.0, and live Chrome session verified `casle` -> `castle` preview (`s15-live-02-textcheck.png`). |
| 2 | Other 9 dashboard tabs (`games`, `settings`, `prompt-presets`, `worlds`, `llm-messages`, etc.) | **Proved.** All **16 / 16** `render.KnownParts` return HTTP 200 live and pass Rust DOM parity in `internal/scenarios/invariants_dom_parity_test.go`. |
| 3 | Remaining features (Autoplay, Triggers, Retrigger, Rewrite, Retry/Swipes, Impersonate, Options/Dock, Story Memory, Lorebook, IF mode, CardChanges, Room change, Objectives) | **Proved.** **843 / 843** scenarios tagged (`0` skipped in `internal/guardrails/skips.go`), **219 / 219** Playwright scenarios green, all 3 TLA+ models + live trace validation green in `scripts/gate.sh`. |
| 4 | Prompt parity beyond one Game | **Proved.** Byte-for-byte `internal/promptproof` fixtures cover Narration, Retry/Guide/Impersonate, Options (bare + guided), Interactive Fiction mode, Memory Writer, Lorebook placement, Author's Note, Budget Cut, Triggers & Objectives, all **10 / 10** shipped Prompt Presets in both Narrator Modes, and **6 / 6** Rewrite fixtures. |
| 5 | Streaming Narration | **Named post-switch skip (approved).** Group (ii) feature (`work/issues/pending/30-feature-stream-narration.md`, [port-plan.md](port-plan.md) §5.2). |
| 6 | Reading a Rust SQLite DB directly from Go | **Replaced by approved design (D2 + T.1).** Clean D2 schema plus read-only `chronicler export --db <path> --game <id>` CLI (`50dba79`), verified end-to-end with `trial.py`. |
| 7 | Markdown parity on stories longer than the opening | **Proved.** `internal/adapters/http/markdown/parity_test.go` matches Rust `pulldown-cmark` byte-for-byte on 5 entries covering full Markdown syntax (headings, lists, code blocks, quotes, links, images, raw HTML, line breaks). |
| 8 | 16-part DOM comparison against Rust | **Proved.** `internal/scenarios/invariants_dom_parity_test.go` compares all 16 `render.KnownParts` against snapshots from the Rust server (7 exact byte-for-byte, 9 exact after dynamic timestamp/whitespace/JSON-error normalization; documented in `docs/fit-notes.md` §6). |
| 9 | Windows `.exe` with `harper-ls.exe` and `data/` | **Built and PE32+ verified; native run awaits owner.** Fresh bundle built in `/workspace/chronicler-engine-go/tmp/release-s15/windows-amd64/` (121 MB) with `LockFileEx`/`UnlockFileEx` and Windows `.env` tests; Wine is not installed on `minipc` (see §6 for exact Windows smoke steps). |
| 10 | Real-model behaviour over multi-turn play | **Proved.** Coordinator Chrome DevTools session ran 2 Narration+Quantifier turns and 1 Rewrite Draft on `OpenCode Go / deepseek-v4.1-flash` (`s15-live-01`..`06.png`). Owner ~30-min play session still required before switch. |
| 11 | Memory with a real story | **Proved.** Live Go server RSS after multi-turn real-model play + `harper-ls` check: **`35.3 MiB`** (`36,132 KiB`, zero errors in server log). |

---

## 3. Final 100 % speed & memory measurement (`9cc7b76`)

Host `minipc`, Go 1.27.5. Same protocol as Checkpoints 1 and 2 ([port-plan.md](port-plan.md) §4.4): `quick_check.py` + `stats.py` unmodified across 3 warm detached worktrees, 4 edit kinds × 3 runs at 1 copy and 3 copies at once, both slots free, `rustc` max `0`, **0 errors**, **0 retries**.

### 3.1 Evolution across checkpoints (`all` = `go vet ./... && go test ./...`) [K]

| Metric | CP1 (`1113144`, 50 %) | CP2 (`c7f8324`, 75 %) | CP3 (`9cc7b76`, 100 %) | Target |
|---|---:|---:|---:|---|
| Real prod + guardrails lines | 17,048 | 21,525 | **35,936** | ~32.5k re-baselined |
| `internal/testkit/*` / `*_test.go` lines | 14,017 / 8,041 | 14,130 / 20,784 | **14,822 / 50,745** | — |
| Packages / test binaries (SQLite-linked) | 63 / 40 (4) | 41 / 33 (3) | **47 / 39 (4)** | SQLite <= 3 |
| 1-copy targeted median / `all` median | — / — | 0.70 s / 9.41 s | **0.93 s / 23.34 s** | — |
| 3-copy targeted median (max) | 1.57 s (3.13 s) | 1.69 s (3.71 s) | **2.78 s (6.46 s)** | <= 5 s median |
| **3-copy `all` median (p90 / max)** | **24.86 s** (36.39 s) | **28.58 s** (45.15 s) | **68.86 s** (103.33 s / 109.18 s) | **<= 30 s (EXCEEDED)** |
| 3-copy anon memory growth (peak) | 0.632 GiB | 0.409 GiB (2.882 GiB) | **3.485 GiB** (6.700 GiB) | <= 6 GiB |
| Uncached `go test -count=1 ./...` | 21.20 s | 7.12 s | **13.78 s** | — |
| `golangci-lint run ./...` | 1.35 s (warm) | 1.35 s (warm) | **14.77 s** (cold/fresh) | — |
| Static TLC trace validation (10 logs, 4 models) | — | — | **16.60 s** | Recorded separately |
| Full `./scripts/gate.sh` (incl. Playwright) | 55 s (10 browser) | 126 s (30 browser) | **560 s** (219 browser) | — |

### 3.2 Detailed 1-copy results (`9cc7b76`, n = 3 per kind, 12 runs, wall 306 s) [K]

| Kind | n | Targeted med | Targeted max | `all` med | `all` max |
|---|--:|--:|--:|--:|--:|
| `domain-type` (`world.go`) | 3 | 0.50 s | 0.57 s | 29.90 s | 33.88 s |
| `http-handler` (`images.go`) | 3 | 2.17 s | 2.34 s | 16.67 s | 16.80 s |
| `template-view` (`sidebar.html`) | 3 | 0.78 s | 0.80 s | 16.59 s | 16.90 s |
| `shared-type` (`ident.go`) | 3 | 1.08 s | 1.30 s | 31.33 s | 35.78 s |
| **Overall** | **12** | **0.93 s (p90 2.17 s)** | **2.34 s** | **23.34 s (p90 33.88 s)** | **35.78 s** |

Memory: idle anon `3.113 GiB`, peak anon `4.487 GiB`, anon growth **`1.374 GiB`**. Errors `0`, retries `0`, `rustc` max `0`.

### 3.3 Detailed 3-copy results (`9cc7b76`, n = 9 per kind, 36 runs, wall 919 s) [K]

| Kind | n | Targeted med | Targeted max | `all` med | `all` max |
|---|--:|--:|--:|--:|--:|
| `domain-type` (`world.go`) | 9 | 2.04 s | 2.97 s | 93.00 s | 104.04 s |
| `http-handler` (`images.go`) | 9 | 6.19 s | 6.46 s | 48.57 s | 49.10 s |
| `template-view` (`sidebar.html`) | 9 | 2.32 s | 2.86 s | 49.07 s | 51.42 s |
| `shared-type` (`ident.go`) | 9 | 3.90 s | 4.69 s | 96.79 s | 109.18 s |
| **Overall** | **36** | **2.78 s (p90 6.29 s)** | **6.46 s** | **68.86 s (p90 103.33 s)** | **109.18 s** |

Memory: idle anon `3.215 GiB`, peak anon `6.700 GiB`, anon growth **`3.485 GiB`** (`memory.current` peak `8.000 GiB`, load max `14.74`). Errors `0`, retries `0`, `rustc` max `0`.

### 3.4 Slowest packages (`go test -count=1 ./...` = `13.78 s` wall) [K]

| Package | Time (s) | Cause |
|---|--:|---|
| `internal/scenarios` | 4.78 | 624 server scenarios on `memstore` (dominated by repeated template parsing + store cloning; see §3.5) |
| `cmd/chronicler` | 2.39 | `TestExportCLI` spawns a nested `go build` of the SQLite-linked CLI binary |
| `internal/adapters/storage/sqlite` | 1.80 | `TestContract` (disk SQLite + `memstore` contract suite) |
| `internal/testkit/jobsuite` | 1.31 | D1 suite + `TestAHungDesignFailsOnlyItsScenario` |
| `internal/bootstrap` | 0.76 | Real SQLite bootstrap, seeding, and `.env` tests |
| `internal/promptproof` | 0.74 | Byte-for-byte prompt comparisons across all recorded Rust fixtures |
| `internal/guardrails` | 0.54 | Repo walk, AST, spec coverage, and hygiene checks |
| `internal/adapters/textcheck/harper` | 0.42 | Real `harper-ls` 3.4.0 supervisor tests |

### 3.5 Root-cause diagnosis of the 3-copy `68.86 s` result and unused levers [K]

Because the 3-copy `all` median (`68.86 s`) exceeded the `30 s` pass target, we profiled compile, link, execution, and heap allocation:

1. **Compile + link scale across 39 test binaries (primary time cost):**
   - After editing `world.go`, compiling and linking all 39 test binaries with **0 tests run** (`go test -exec=true ./...`) takes **`21.12 s`** at 1 copy (`go vet ./...` `7.66 s` + `go test ./...` `20.66 s` = `28.31 s`).
   - From Checkpoint 2 to 100 %, the codebase grew from `21.5k` to `35.9k` real prod lines and from `20.8k` to `50.7k` test lines (33 -> 39 test binaries; 3 -> 4 SQLite-linked binaries: `cmd/chronicler`, `sqlite`, `bootstrap`, `storesuite`, plus a 5th SQLite link from `TestExportCLI`'s nested `go build`).
   - Three copies contending for 4 vCPUs multiply single-copy compile+link by ~3× (`29.90 s -> 93.00 s`, `16.67 s -> 48.57 s`).
   - Lever 5 (`-vet=off -ldflags="-s -w"`) was measured and gave **no** single-run compile+link reduction (`25.77 s` / `18.61 s`).
2. **Heap & RAM spike in `internal/scenarios` (`+1.1–1.2 GiB` per copy -> `+3.485 GiB` at 3 copies, hitting the 8 GiB container cap):**
   - `render.New()` re-parses all 25 embedded HTML templates from scratch on every test harness startup (600+ times across `internal/scenarios`), allocating **`783 MB`** (`32.55 %` of all `alloc_space`).
   - `memstore.cloneSwipeState` and `cloneMessage` add another **`677 MB`** of test allocations.
3. **Concrete cleanups & unused levers available (for owner decision: before or after the switch):**
   - **Cache parsed templates in `render.New()` via `sync.Once`** (cloning the parsed template set or sharing immutable templates): eliminates ~`783 MB` of allocations per run, cutting `internal/scenarios` runtime and 3-copy RAM pressure sharply [I].
   - **Remove the nested `go build` in `cmd/chronicler/export_test.go` (`TestExportCLI`)**: call the exported CLI runner function in-process instead of compiling a 5th SQLite binary during `go test ./...`, saving ~`2.3 s` per copy (`~7 s` CPU across 3 copies) [K/I].
   - **Move `internal/testkit/storesuite/migrations_test.go` into `internal/adapters/storage/sqlite/`**: returns SQLite-linked test binaries from **4 back to 3** (Lever 1) [K].
   - **Use Lever 4 (`./scripts/changed.sh`) for daily edit loops**: targeted medians are **`0.93 s`** (1-copy) and **`2.78 s`** (3-copy), so day-to-day agent edits remain fast even at 100 % parity [K].

---

## 4. Pre-public readiness (`scripts/public_check.sh`) [K]

- **Tracked files at `9cc7b76` (`./scripts/public_check.sh`):** **`public_check: no finding`** (0 findings across all tracked files, including synced shared files).
- **Full git history (`./scripts/public_check.sh --history`, 182 commits):** **40 findings**, all in early pre-S1 prototype/judging commits (branch names `go-port/02-d1-judge-*` and `03-d2-judge-*`, early `docs/design.md` drafts, `.rs` comment strings, and `/workspace/chronicler-engine` paths).
- **Conclusion ([port-plan.md](port-plan.md) §8 Q4):** Publish the public Go repository from **one clean initial commit** exported from the approved Go `main` tree (`9cc7b76` or the post-cleanup commit), while keeping the full history in the private clone.
- **Open origin check ([map.md](../map.md) Not yet specified):** Confirm whether `Redmist Estate` and `Death Flag` may be included in the public repo.

---

## 5. Trial & eval tools live verification (T.2) [K]

Verified `origin/go-port/18-trial-export` (`e44ca7d4`) end-to-end against the Go `9cc7b76` binary using a local OpenAI-compatible mock server (0 real API tokens spent):

- `trial.py run` (3-cycle budget with `token_limit: 1500` stop via `POST /status/reset-busy`): **exit `0`**
- `trial.py resume` (continuing Game 2 via `POST /games/2/switch`, `POST /autoplay`, and `chronicler export` to 3 cycles): **exit `0`**
- `trial.py rebuild`: **exit `0`** (`cycles: 3`, `entries: 7`, `tokens_in: 2400`, `tokens_out: 1200`, `failed: 0`)
- `trial.py run` (1-cycle) + `trial.py compare`: **exit `0`**
- `trial.py run` (clean 2-cycle budget completion): **exit `0`**

All **1,605 / 1,605** Python tests already passed on `origin/go-port/18-trial-export` (`e44ca7d4`). Ready for owner approval to merge onto Rust `main` (Decision 4A).

---

## 6. Fresh Windows & Linux release bundles (`9cc7b76`) [K]

Built via `./scripts/release.sh --target all` into `/workspace/chronicler-engine-go/tmp/release-s15/` (gitignored):

- **`windows-amd64/` (121 MB):**
  - `chronicler.exe` (18 MB, SHA-256 `403f5e8dbe2ca0949249b8316e3c5b9fce2a57cd8a882c3a8b4cc19277c8da6a`) — verified PE32+ (`MZ`, `PE\0\0`, machine `0x8664`, opt_magic `0x020b`)
  - `harper-ls.exe` (63 MB, v3.4.0, SHA-256 `b4aa68943de8c0b8fcb71d62c2d45960753efc23e83dc6c612e6a6784f2ced3d`) — verified PE32+
  - `data/` (41 MB)
- **`linux-amd64/` (124 MB):** `chronicler` (18 MB), `harper-ls` (66 MB), `data/` (41 MB).

**Windows mock smoke check steps for the owner ([port-plan.md](port-plan.md) §8 Q6):**
1. Copy `/workspace/chronicler-engine-go/tmp/release-s15/windows-amd64/` to a Windows folder.
2. Run `.\chronicler.exe` from that folder (leaving `harper-ls.exe` and `data\` beside it).
3. Open `http://127.0.0.1:3000/`, confirm the dashboard loads, select the Mock connection in Settings, enable Text check (`Spell + Grammar`), send an Action with a typo (e.g. `I walk toward the casle.`) to confirm `harper-ls.exe` flags it, and send a turn to confirm a Mock Narration renders.

---

## 7. Coordinator live Chrome DevTools session (`9cc7b76`) [K]

Drove `/workspace/chronicler-engine-go` `9cc7b76` live in Chrome DevTools against a real model (`OpenCode Go / deepseek-v4.1-flash`) on `redmist_estate` with real `harper-ls` 3.4.0:

- All **16 / 16** `GET /screen?parts=<name>` endpoints returned HTTP `200` (including `rewrite-panel&rewrite_message=1`).
- Ran 2 real-model Narration+Quantifier turns, 1 live `harper-ls` 3.4.0 Spell+Grammar preview (`casle` -> `castle` with `Send Original` / `Send with edits` / `Cancel`), 1 real-model Rewrite Draft (`"Keep it concise and tense."`), and inspected the Worlds and LLM Messages tabs.
- Live Go server RSS after the full session: **`35.3 MiB`** (`36,132 KiB`), **0 errors** in server log.
- All **6 screenshots** were visually inspected and verified clean (no broken images, no layout glitches, no error banners):
  1. [s15-live-01-opening.png](s15-live-01-opening.png) — Redmist Estate opening Narration (`Front Gates`, Carla portrait & estate image, `1 / 2` swipes, Rewrite & Front Gates buttons, `Ready`).
  2. [s15-live-02-textcheck.png](s15-live-02-textcheck.png) — Live `harper-ls` 3.4.0 Text check card flagging `` `casle` `` -> `castle`.
  3. [s15-live-03-turn2-story.png](s15-live-03-turn2-story.png) — Two real-model Narration turns rendered cleanly with styled dialogue, controls, and sidebar images.
  4. [s15-live-04-rewrite-draft.png](s15-live-04-rewrite-draft.png) — Split-pane Rewrite panel with direction, real-model Draft `1 / 1`, `Show changes`, and `Use this`.
  5. [s15-live-05-worlds.png](s15-live-05-worlds.png) — Worlds tab showing `Death Flag`, 8 Characters with headshot thumbnails, 2 World Personas, 3 Rooms, and tree controls.
  6. [s15-live-06-llm-messages.png](s15-live-06-llm-messages.png) — LLM Messages tab listing all 5 live real-model calls (`NARRATOR Narration`, `QUANTIFIER Quantifier` ×2, `NARRATOR Rewrite`) with `Open` buttons.

---

## 8. Spec vs Rust disagreements (`docs/fit-notes.md` §2) for owner review [K]

All **17 rows** of `/workspace/chronicler-engine-go/docs/fit-notes.md` §2 follow the approved rule ("the spec wins over the Rust code"). The two rows added in Batch C since Checkpoint 2 are:

1. **`actions.md` 37 (`harper-ls` 3.4.0 quote style):** Harper 0.25.x quoted flagged words with curly quotes (`“casle”`); `harper-ls` 3.4.0 quotes them with backticks (`` `casle` ``). Preview markup and issue kinds are unchanged.
2. **`screen.md` I.2 vs `autoplay.md` 14 & 32 (`POST /games/:id/settings` error precedence):** `screen.md` I.2 lists Display name validation before busy check, while `models/d1/spec.md` G34 and `autoplay.md` #14/#32 require busy refusal (`409`) before Display name and preset validation. Go enforces busy-first inside the write hold.

---

## 9. Owner HITL items required before the switch

Ticket [19](../issues/19-build-close-parity-and-switch.md) remains `Status: claimed` until the owner completes and rules on:

1. **Owner play session (~30 minutes on Go `9cc7b76`)**, including using the Rewrite panel to refit one Narration (deferred from S11 per Decision 3A).
2. **Windows mock smoke check** on `/workspace/chronicler-engine-go/tmp/release-s15/windows-amd64/` (§6).
3. **Pre-public and speed decisions:**
   - Whether `Redmist Estate` and `Death Flag` may go into the public repo ([map.md](../map.md) Not yet specified).
   - Confirm single-clean-commit public export per `public_check.sh --history` (§4).
   - Whether to apply the 3 speed/RAM cleanups (`render.New()` template caching, `TestExportCLI` in-process, moving `storesuite/migrations_test.go` into `sqlite/`) before or after the switch (§3.5).
4. **Switch & merge approvals:**
   - Merge `origin/go-port/18-trial-export` (`e44ca7d4`) onto Rust `main` (Decision 4A).
   - Authorize switching the default repo to Go, resolving Ticket `19`, removing `shared.lock`/`scripts/sync_shared.py` from Go, and archiving the Rust repo.
