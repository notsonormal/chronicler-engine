# What each step of the Go gate has caught

Written for [ticket 20](../issues/20-research-find-what-each-gate-step-has-caught.md). Read-only research: no gate was run. Go repo: `/workspace/chronicler-engine-go`, 187 commits from 2026-12-19 to 2026-12-21, gate at `scripts/gate.sh`.

Labels: **K** known (a session id, a commit or a file), **I** inferred, **G** guessed.

## Method and sampling

- **A full scan, not a sample of sessions.** I scanned every file that can hold gate output with a script, not by hand.
  - 524 Antigravity (agy) transcripts in `~/.gemini/antigravity-cli/brain/*/.system_generated/logs/transcript.jsonl`, plus every `steps/*/output.txt` and `tasks/*.log` beside them.
  - 87 pi session files modified since 2026-12-19 under `~/.pi/agent/sessions/` (56 mention `chronicler-engine-go`). `~/.pi/agent/sessions-remote/wsl/` holds no Go-gate output [K: grep found nothing].
  - The marker lines that `scripts/gate.sh` prints: `==> <step>`, `<== <step>: N s`, `<== <step> FAILED after N s`, `gate passed in N s`.
  - 50 agy transcripts and 10 pi sessions have such lines. The scan found 141 failure records, which collapse to 51 distinct failure texts, and 63 gate runs whose step banners it could parse. The 141 records include duplicates (the same output is in a transcript and in a `steps/` file) and noise (about 20 records are the text of `gate.sh` read by an agent).
  - I classified the 51 distinct texts by reading each one, and, where the text was not enough, the agent's next reasoning step in the same transcript.
- **The cause of a failure** is read from the output and the agent's reaction. Where the log shows only a tail (`FAIL` and no test name) I say "cause not shown".
- **Standalone runs.** Agents often ran one step on its own before the gate (`golangci-lint run`, `go test`, `public_check.sh`). Those are counted separately: the same tool, not a gate run.
- **Go-port Answers** (`work/wayfinder-maps/go-port/issues/*.md`, 38 files) were grepped for gate failures and flakes; the hits are cited below.
- **Blind spots [I].**
  - A pass is not a catch, and I only see failures that an agent pasted or logged. Gate runs that an agent piped through `| tail` are partly hidden.
  - The gate changed during the three days (conditional trace validation and the diagram step came on 12-21 at `c00a78f`, `22d7e55`, `2e303fe`). Early failures ran an older script.
  - I cannot tell a flake from a real failure by the logs alone. I call a failure a flake only when an Answer or a fix commit says the test, not the code, was at fault.
  - Unique = no other step of the same gate would have failed on the same change (judged from `gate.sh`, `.golangci.yml` and the content of the later steps) [I].

## Per-step table

Step times are the medians of the parsed gate runs that passed the step. Ticket 01 has no times yet. The full gate took 307 s at `346d68d` under load [K: Answer of go-port ticket 35].

| Step | Runs that reached it | Median time | Distinct failures | Real catches (code or test was wrong) | Unique catches | Flakes / test-timing / harness | Note |
|---|---|---|---|---|---|---|---|
| Drift check | 52 | 1 s | 1 | 1 | 0 | 0 | The same test is inside `go test -race ./...` [K: gate.sh]. |
| Public check (tracked files) | 52 | 2 s | **0** in the gate; 2 standalone | 2 (standalone) | 2 | 0 | See below. |
| `gofmt` + `go vet` | 53 | 1 s | 9 | 7 on tracked files, 2 on scratch files | gofmt 6; vet 0 | 0 | `golangci-lint` runs `govet` too and has no gofmt formatter [K: `.golangci.yml`]. |
| `golangci-lint` | 34 | 3 s | 11 | 10, plus 1 on a scratch file | 10 | 0 | exhaustive, contextcheck, unparam, errcheck, gocritic, errorlint, sqlclosecheck, unused. |
| `go test -race` | 20 (partly hidden) | 10 s | about 16 | about 16 | about 12 (4 are guardrail tests, 1 is the drift test) | 1 possible (`jobbridge`, context canceled) | **No data race was ever reported** [K]. |
| Rapid suites (100 runs) | 7 | 21 s | 1 | 1 | 1 | 0 | A sqlite/memory divergence. |
| Diagram staleness check | 5 | 0 s | **0** | 0 | 0 | 0 | One day old; little evidence. |
| Trace validation (TLC) | 17 | 5 s when it ran (one slow run: 213 s) | 2 | 2 | 2 | 0 | The only place the TLC tests run. |
| Browser tests | 11 (partly hidden) | 162 s | 6, plus 1 setup error | 2 (1 shared-JS bug, 1 stale tests) | 2 [I] | 4 (timing or harness) | Retries are 0, so every timing slip fails the gate. |

The counts are of distinct incidents, not of repeated gate runs on the same bug (an agent often reran a failing gate 2 to 4 times). The "reached" column counts the runs I could parse; the true number of gate runs is higher [I].

### Reading the table

- Steps with a unique real catch: `gofmt`, `golangci-lint`, `go test` (as tests), rapid, trace validation, the public check (when run), browser.
- Steps with no catch in the gate: the public check (0 in 54 passes), the diagram check (0 in 5), the drift check beyond its first catch, and the `-race` part of `go test -race` (0 races in the whole history).
- The cheap steps fail fast: 12 of the 63 runs stopped at `gofmt`/`go vet` within 0-3 s. Without them those runs would have paid 10-100 s of `golangci-lint` or `go test` first [I].

## Step by step

### Drift check (`TestTheSharedFilesMatchTheLock`, 1 s)

- 1 failure: 2026-12-19 17:28, pi `f67a6780`: `CONTEXT.md: changed from the lock` [K]. Real: a shared file was edited in the Go repo.
- Not unique [K]: the test lives in `internal/guardrails`, so `go test -race ./...` runs it again.
- Value: it fails in 1 s instead of after about 100 s [I].

### Public check (`scripts/public_check.sh`, 2 s)

- **0 failures in 54 gate passes** [K: no `public check (tracked files) FAILED` in the scan].
- Real catches, all outside a gate run:
  - 12-19, commit `f2e0056` "Pre-public check, and clear the private strings it found" [K]: the first run found private strings; they were cleared in the same commit.
  - 12-21 02:33, agy `91341271`: `FINDING [tracked] path: internal/adapters/textcheck/harper/harper_test.go:506: "C:/Users/First Last/..."`; the agent renamed the test path to `C:/Accounts/...` [K]. No other step checks this [K: no linter or test greps for paths].
- Not gate catches: the planted-findings self test (pi `f67a6780`, 12-19 17:29-17:30) and the one-time `--history` run with 40 findings on 12-20 (agy `f3253787`), which `gate.sh` does not run [K].
- Low evidence either way [I]: two real catches in three days, both on hand runs of the script. The gate's own run found none.

### `gofmt` and `go vet` (1 s)

- 9 distinct failures (12 events counting reruns):
  - gofmt, 6 distinct, "these files are not formatted": 12-20 13:10 pi `6df87f17`; 12-20 15:57 agy `3f161247`; 12-20 16:28 agy `f8844e7c`; 12-20 16:39 agy `388533e6`; 12-21 00:02 agy `f3253787` (fixed in `6906884` "Format card_change and promptproof_test with gofmt"); 12-20 15:06 agy `f3253787` (a scratch file in `tmp/harper-spike/`) [K].
  - vet or compile: `steps.go:252: missing return` (12-20 16:18 agy `eaa35326`), `undefined: ident` in a test (16:28 agy `f8844e7c`), `too many arguments in call to games.New` (16:39 agy `388533e6`), `too many arguments in call to autoplayPauseBeforeFirst` (12-21 04:18 agy `f3253787`), and a missing module in scratch `tmp/judge/dbg` (12-20 04:14 pi `cba42b56`) [K].
- Unique: gofmt yes (`.golangci.yml` enables no formatter [K]). `go vet` no: `golangci-lint` has `govet` enabled, and the compile errors above also fail `golangci-lint` (typecheck) and `go test` [K/I].
- The gofmt part looks at untracked `.go` files that git does not ignore, so scratch files in `tmp/` fail it (2 of 9) [K: `gate.sh` `format()`].

### `golangci-lint` (3 s median, up to 22 s)

- 11 distinct failures; all real findings of a linter that no other step runs [K]:
  - `exhaustive` (4 in gate runs): 12-20 04:30 pi `cba42b56`; 12-20 16:17 agy `eaa35326`; 12-20 16:28 agy `f8844e7c`; 12-20 16:39 agy `388533e6`.
  - `contextcheck` (3): 12-20 04:14 pi `cba42b56`; 12-20 13:49 agy `3192535c`; 12-20 16:17.
  - `unparam` (2): 12-20 16:57 agy `491e6ac5`, 12-21 04:17 agy `f3253787`. `errcheck` (2, same two runs). `gocritic ifElseChain`: 12-21 01:57. `errorlint`: 12-21 16:38 agy `4e8bde60` (`p == http.ErrAbortHandler`). `sqlclosecheck`: 12-20 13:49. `unused`: 12-20 15:42, a deliberately dirty scratch file (agy `f3253787`).
- Standalone runs: 112 runs, 24 with a non-zero exit, several of them `command not found` (exit 127) [K: agy transcripts].
- Some findings are the kind that becomes a bug later (`errorlint` on a wrapped `ErrAbortHandler`, `exhaustive` on an enum value nobody handles) [I].

### `go test -race ./...` (10 s median; 30-93 s on the big runs)

- About 16 distinct failures, each a failing test; 12 show a test name, the rest show only the last `FAIL` (cause not shown). Examples:
  - 12-20 22:24, agy `f3253787`: `TestTheImportsFollowTheLayers` and `TestTheTestsFollowTheHygieneRules`: `os.Getenv in domain or application` in `internal/application/jobbridge/dock_rapid_test.go:185` [K].
  - 12-21 15:02 and 15:03, agy `187f402c`: the same two guardrail tests, and `TestEverySpecScenarioIsCoveredOrSkippedWithAReason` ("843 declared, 843 tagged; 1 problem") [K].
  - 12-21 15:04, agy `187f402c`: `TestAStatusReadAcrossTheFailedToBusyTransitionNeverAnswersIdle`: a status read between Failed and Busy answered idle [K]. A product bug in new code [I].
  - 12-20 16:47, agy `df6cb3a6`: `TestTheStampOfAScreenIsNotNewerThanItsData` [K].
  - 12-21 01:58, agy `f3253787`: `TestPromptPresetsViewFormReturnsReadOnlyForm` (2 disabled textareas, want 4) [K].
  - 12-19 17:28, pi `f67a6780`: `TestTLCAcceptsTheAllowedLogAndRefusesTheOneThatGoesDown` in tracelog [K].
  - Others: a `promptproof` request that differs from Rust at byte 442; `CleanAnswer` thought-channel fixed point; `TestLateStoppedJobCannotCorruptNewerJobCallsOrReadings` in `jobbridge` (`context canceled`; the one that may be a flake, not confirmed) [K/I].
- **The race detector has caught nothing.** I searched every transcript and session for `WARNING: DATA RACE` in a tool result. The only hits are the text of the judge scripts that look for the phrase [K]. No failure text above mentions a race, so every one would also fail without `-race` [I].
- Commits that fix races (`376ca0a` "Remove select race in jobbridge cancellation test", `54d0a2d` "fix AutoplayPause TOCTOU race", `26127f6` "Fix snapshot pending race") cannot be tied to a `-race` failure [K: commit messages; I: not tied].
- The guardrail tests (imports follow layers, test hygiene, spec coverage, drift) are static checks that take 2.7-6.1 s in their own package [K: `repo_test.go` times in the failures], but they fail inside a 30-90 s run.

### Rapid property suites, full 100 runs (21 s)

- 1 failure: 12-21 04:21, agy `f3253787`: `TestRapid/Differential` in `internal/adapters/storage/sqlite`: `ListImageHashes: value mismatch sqlite: []string(nil) memory: []string{}` [K]. Fixed in `23873ed` "Return nil from memstore ListImageHashes when empty to match SQLite"; the go-port ticket 15 Answer says the same [K].
- Unique [K]: `go test -race ./...` had passed in the same gate run just before; the 100-run mode exists only in this step.
- Time: the on-disk SQLite suite is 32 s with `-race` and 2 s without [K: `ENVIRONMENT.md`].

### Diagram staleness check (0 s)

- 0 failures in 5 runs [K]. It costs about 0 s, so it does not matter for speed. It has existed for one day [K: `22d7e55`].

### Trace validation (TLC; 5 s typical, 213 s once)

- 2 failures, both real divergences between code and model, found only by the TLC tests [K]:
  - 12-21 01:07, agy `f3253787`: `TLC REFUSED ... the log of rapid-27 at step 32 {"step":"WriteAheadDone"...}` in `internal/application/jobs`, `TestEngine/Rapid/TLC` (170 s).
  - 12-21 15:07, agy `187f402c`: `TestScreenSyncRapid/TLC`: `model screen does not allow this run`.
- Unique [K]: nothing else sets `CHRONICLER_TLC=1`.
- Since `22d7e55` the step runs only when a traced package changed [K: `gate.sh`].

### Browser tests (162 s median)

- 6 distinct failures plus 1 setup error (`tests/browser has no node_modules`, 12-20 13:11, pi `6df87f17`):
  1. 12-19 17:07-17:34, pi `f67a6780` (3 runs): `story_log`, "a load that appends an entry follows the log's bottom". The go-port ticket 01 Answer says 5 of the first 9 gate runs failed it, and the cause was a **bug in the shared dashboard JS** (scroll anchoring unpins the log while images load). The Go test was changed to hold the image requests (`2b5d7c2`, `3e9a112`) [K]. This is the one product bug that only the browser step has caught, and it showed as a flake.
  2. 12-20 21:51, agy `47d27aba`: `toHaveCount` 4 vs 5; the agent's cause: the test read the log before the last narration was appended [K]. Test timing.
  3. 12-21 00:06, agy `f3253787`: 4 tests failed because the mock connection's context window was 4096 tokens; fixed by `a12369f` [K]. Harness config.
  4. 12-21 00:09, agy `f3253787`: `options.spec.ts:110`; fixed by `adee766` "Wait for sent Action entries before snapshotting story log count" [K]. Test timing.
  5. 12-21 02:04, agy `f3253787`: 3 tests (`dashboard_part1`, `screen.spec`): stale stub-route assertions that broke when the real Prompt Presets tab landed (`4634979`) [K]. Real: tests out of date with a feature change.
  6. 12-21 02:10, agy `f3253787`: "status-display changes are announced": an extra pending entry in the log. The agent's reasoning names a race between error persistence and the next screen fetch. I don't know whether the code or the test was at fault.
- Unique [I]: the browser tests are the only step that runs real Chromium against the real JS. Whether the Go server tests (`internal/scenarios`, 843 scenarios) would have caught items 1 and 5 is for [ticket 13](../issues/13-task-move-server-only-browser-tests-out-of-the-browser.md). Item 1 needs the browser (scroll events, image loads).
- Flake evidence: go-port ticket 21 found 3 workers flaking and 2 workers clean; ticket 20 went from 5 retries in 48 runs to 0 [K: those Answers]. Rust issue 94 (a rewrite/delete browser check that flakes under load) was fixed for Go with a virtual clock [K: ticket 14 Answer].

## Catches that no gate step made

- The pre-merge `strong-reviewer` found two production bugs (`cutFloors` premature deletion; SQLite `UseDraft` omitting `event_repeat`) in go-port ticket 12 [K]. The gate had passed them.

## Proposals

Each is a coverage trade unless it says otherwise. The evidence is in the sections above; the loss is in the last column.

| # | Proposal | Evidence | What it loses |
|---|---|---|---|
| P1 | Run `go test -race` only on the packages that start goroutines or hold locks. Run the rest without `-race`. Run the full `-race` before a merge, or nightly. | 0 data races reported in three days [K]. No gate failure mentions one [I]. | A race in a package that the list misses shows up later, at the merge run. `-race` costs 2-16x on some suites (SQLite: 32 s against 2 s) [K: `ENVIRONMENT.md`]. |
| P2 | Run `go test ./internal/guardrails` (4 static tests, about 6 s) first, before `golangci-lint`, and drop the separate drift step. | 5 failures came from these tests, mostly after the 30+ s steps [K]. The drift step is 1 s with 0 unique catches [K]. | Nothing, if the guardrails stay in `go test ./...`. Same coverage. It saves the 1 s of the drift step and moves a guardrail failure about 60 s earlier. |
| P3 | Drop `go vet ./...` from the `gofmt` step and keep `gofmt -l`. | `govet` is in `.golangci.yml`; the 5 vet failures were compile errors that `golangci-lint` and `go test` also report [K/I]. | A vet analyzer that golangci's default govet set leaves out [G]. It saves only 1-3 s. Probably not worth it. |
| P4 | Leave the public check in the gate. | 2 s. 0 gate failures, 2 real catches on hand runs [K]. | Moving it to commit time would save 2 s and let a private path reach a branch. Not worth a change. |
| P5 | Keep `gofmt -l`, `golangci-lint`, the rapid suites and trace validation. | Each has a unique real catch and a typical cost of 1-21 s [K]. | — |
| P6 | Add a fast tier for between changes: drift and guardrails, `gofmt`, `golangci-lint`, `go test` without `-race`, no browser. Run the full gate before a merge. | The Go steps are about 135 s and the browser about 170 s at `346d68d` [K: map Notes]. 6 of the 11 gate runs that reached the browser step failed there; 4 of the 6 incidents were test timing or harness [K/I]. | A change that breaks only a browser path shows at the merge run. This is [ticket 21](../issues/21-task-try-a-fast-gate-tier-for-between-changes.md). |
| P7 | Run the browser tests only when the change can reach them (`tests/browser/`, templates, shared JS, `render`, `server`, `wiring`, `data/`). | Item 1 (shared JS) and item 5 (a feature change) were reachable from the changed files [I]. | A path that the reach list misses. This is [ticket 16](../issues/16-task-run-only-the-browser-tests-a-change-can-reach.md). |
| P8 | Keep the diagram check (0 s). | 0 failures, 0 s. | — |

Not proposed: dropping a whole step. Every step that costs more than a few seconds (`golangci-lint`, rapid, trace validation, browser) has at least one unique real catch [K]. The only large cost without a catch in the history is the `-race` flag (P1).

### What would settle the open points

- Whether the race detector pays for itself: run `go test -race ./...` and `go test ./...` side by side on 10 gates of ordinary changes and compare the failures [G].
- Whether the 4 browser timing slips were test flakes or product races: read the fix commits `adee766` and `bf07b52` ("Eliminate browser polling races") [I].
- Whether items 1 and 5 would be caught by Go HTTP tests: ticket 13.
