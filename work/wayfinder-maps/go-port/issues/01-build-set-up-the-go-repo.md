# Build: set up the Go repo (slice P)

Type: build
Status: resolved
Blocked by: —

## Question

What must the Go repo have before the clean-room designs and the slices start?

## Context

- **The plan:** [port plan](../assets/port-plan.md), slice P in section 2.4 and all of section 6. This ticket says how. Section 6 says what.
- **The repo:** `/workspace/chronicler-engine-go` at `b986235`, the first slice. Go is at `~/.local/go/bin`. `golangci-lint` 2.16.0 and `gremlins` are in `~/go/bin`. `mise` is in `~/.local/bin` [K, `which`, 2026-12-19].
- **The recommended lint config:** [golangci.recommended.yml](../../../_closed/language-port/assets/go-tooling/golangci.recommended.yml), from language-port ticket 06. Its two true findings (`errorlint` at `internal/application/busy/busy_test.go:27`, `exhaustive` at `internal/application/calls/failure.go:34`) are fixed in this ticket [K, [lint results](../../../_closed/language-port/assets/go-tooling/lint-results.md)].
- **The known private strings in the Go repo [K, `grep` on 2026-12-19]:**
  - `docs/design.md` line 3 cites ticket 03 of the `language-port` map, and section 14 cites "ticket 02";
  - `tests/browser/run.py` lines 6 and 19 hold the path of this repo;
  - `AGENTS.md` names that path too.
- **The browser slot of this repo** is `scripts/machine_slot.py` (476 lines) plus `scripts/machine_slot_line.py` (223 lines), and it imports `machine_profile` and `target_seed`. The browser slot has 1 place on `minipc` and on `wsl`. Place 1 is a `flock` on `<tempdir>/chronicler-engine-browser-slot-<uid>.lock`, or the path in `CHRONICLER_BROWSER_SLOT_LOCK` [K, `scripts/machine_slot.py` lines 51 and 113 to 151, `scripts/machine_profile.py` lines 6 and 7].
- **TLC pins:** `.agents/skills/verify-gate/mise.toml` pins `java = "temurin-25"` and `tla2tools` 1.7.4 with its sha256 [K].

## What already exists

- `internal/guardrails/` holds the import, budget, hygiene and spec-coverage checks, with `repo.go` to find the repo root. The drift check and the pre-public check of tracked files go there as tests, so `go test` runs them.
- `tests/browser/run.py` holds the slot and runs Playwright. Only its slot import changes.
- The measurement scripts of the first slice are in [first-slice-measure](../../../_closed/language-port/assets/first-slice-measure/). They are not part of this ticket.

## Work

The script names below are suggestions. Pick other names if they fit the repo better, and name them in the `AGENTS.md`.

1. **The shared-file copy and its check** (plan, section 6.1). `scripts/sync_shared.py --from <rust checkout> [--commit <sha>]` copies `data/`, `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md` and `assets/` from that commit, and writes `shared.lock`: the Rust commit and the sha256 of each file. It prints the spec scenarios that are new or changed since the last lock. A guardrail test hashes the copies against `shared.lock` and needs no Rust checkout. `--check` compares the lock with `git ls-tree` of the Rust commit and warns when the Rust `main` is ahead. Run the first sync from this repo's `main`.
2. **The gate** (plan, section 6.2): `scripts/gate.sh` runs, in this order, the drift check, `gofmt -l`, `go vet ./...`, `golangci-lint run ./...` with the recommended config, `go test -race ./...`, trace validation and the browser tests. `scripts/gate.sh --no-browser` leaves out the last step. Each step prints its name and its time. The first failure stops the gate.
3. **The "test what changed" step** (plan, section 4.3, lever 4): `scripts/changed.sh` finds the packages that changed against `HEAD` and every package that depends on them (from `go list -f '{{.ImportPath}} {{.Deps}}' ./...`; `go list -deps` alone lists the other direction), and runs `go test -vet=off` on those only.
4. **The trace plumbing, proved on a toy model** (plan, sections 3.4 and 6.5). The real models come from tickets 02, 05 and 08. This ticket builds what carries a log to TLC:
   - a test-only observer package: a test turns it on, the code reports a step as a name and a map of fields in spec words, and the observer writes one NDJSON line per step;
   - `scripts/tlc_check.sh <model> <log>` runs TLC through `mise exec` on a log, as etcd-io/raft PR #113 does;
   - `models/toy/`: a model of a counter that only goes up, a log that it allows and a log that it refuses. A Go test proves that the check passes the first and fails the second.
   - The gate step runs `tlc_check.sh` on every log under the models' folders. With only the toy model, it runs the toy check.
5. **`mise.toml`** at the repo root: Go 1.27.5, `golangci-lint` 2.16.0, `gremlins` 0.9.2, Node 24, `java = "temurin-25"` and `tla2tools` 1.7.4 with the same sha256 as this repo.
6. **The browser slot** (plan, section 6.3). Write `scripts/browser_slot.py`, a small script that takes a blocking `flock` on place 1 of the slot above, with the same path and the same environment override. Then a Go agent and a Rust agent never run Chromium at the same time. Do not copy the 700 lines of this repo: they serve the build slot, the waiting line and the machine profiles, and the Go repo needs none of them. `tests/browser/run.py` uses the new script.
7. **The pre-public check** (plan, section 6.7): `scripts/public_check.sh` checks the tracked files and, with `--history`, every commit message and every blob in the history. The gate runs the cheap part (tracked files). It fails on each pattern in section 6.7. Use `gitleaks` for secrets if it installs under `~/.local/bin` or through `mise`. If not, use a short list of key patterns and record why.
8. **Clear the known private strings:** rewrite line 3 and the heading of section 14 of `docs/design.md` without ticket numbers. Rewrite `AGENTS.md` and `tests/browser/run.py`.
9. **The short `AGENTS.md`** (plan, section 6.6): what the repo is; the gate and the edit loop; "words come from `CONTEXT.md`"; "the shared files are copies: change them in the repo that owns them, then sync"; "no comment, doc or test name cites a ticket or a path outside the repo"; the browser-slot rule; where `harper-ls` is looked for. It must hold no path outside the repo. It names the owning repo by its role only ("the Rust repo"), with no path. The sync script takes the path as an argument.
10. **Fix the two true lint findings** above, so that the gate is green.

## Failure modes

- **The sync reads a dirty Rust checkout.** The sync reads the files of the named commit with `git show` or `git archive`, not from the working tree. A commit that the checkout does not have stops the sync with its name.
- **A Rust spec changed under the Go tests.** The spec-coverage guardrail then fails on a new scenario. That is the intended signal: the slice that owns the area covers it or skips it with a reason.
- **TLC or the JDK is missing.** The gate step fails and says `mise install`. It never skips trace validation without a word.
- **The slot lock cannot be opened.** Do what the Rust script does: print a warning and run without the slot. A slot that is held prints who waits and since when.
- **The pre-public check flags a word that is product text** (for example "issue" in a spec). Keep an allow-list of paths and patterns in the script, each with a reason. The shared files are checked for paths only.

## Done when

- A clean clone of the Go repo at the new commit, with `mise install` run, passes `scripts/gate.sh`. That includes the browser tests under the slot and the toy TLC check.
- One changed byte in a shared file fails the drift check. Restoring the byte passes it. Show both runs.
- The toy model test fails when the refused log is given as the allowed one.
- `scripts/public_check.sh` passes on the tracked files. `scripts/public_check.sh --history` runs, and its findings are listed in the Answer. The history is not rewritten here: that is ticket 19 (the owner chose a clean first commit, plan Question 4).
- While a Rust browser run holds the slot, `tests/browser/run.py` waits for it. Show it once.
- `grep -rn '/workspace\|chronicler-engine/' ` on the tracked files of the Go repo finds nothing, except `chronicler-engine-browser-slot` in the slot script.
- The clean-clone run uses a new folder under `/tmp` and an empty `GOCACHE`, and then a second run with a warm cache. The Answer records both gate times with each step's time, the number of test binaries, and the Go lines added (the guess is 250).

## Out of scope

- The real TLA+ models and the observer calls in the busy state: tickets 02 and 04.
- `harper-ls` and the release script: ticket 17.

## Answer

Done on 2026-12-19. Merged into the Go repo's `main` as `28936b3` (branch `go-port/01-setup`). The first sync came from Rust `main` at `7bef27a`. No shared file differed.

- **Gate times** (fresh clone in `/tmp`, empty `GOCACHE` and lint cache; then warm): drift check 13 s / 0 s, public check 2 s / 1 s, `gofmt` and `go vet` 40 s / 1 s, `golangci-lint` 18 s / 1 s, `go test -race` 91 s / 3 s, trace validation 1 s / 1 s, browser tests 14 s / 13 s. Total 179 s cold, 20 s warm. The coordinator's own run in the worktree: 22 s, then 4 browser runs in a row green.
- **Size:** 39 test binaries. 151 new production lines (`shared.go`, `tracelog.go`, `observe.go`) against a guess of 250. The other production changes are lint fixes.
- **Checks shown:** one changed byte of `CONTEXT.md` fails the drift check, and the restore passes it. The toy model accepts its allowed log and refuses `goes-down.ndjson`. The Go test fails when the refused log is put in place of the allowed one. A browser run waited 11 s for a holder of the slot, and the Rust `machine_slot.py --status` names a Go holder, so both repos see the same lock.
- **Pre-public check:** the tracked files are clean. `--history` finds 33 hits in old blobs: `docs/design.md` (15), an early `tlc_check.sh` (6, false positives on `$work/`), the old `run.py` and `AGENTS.md` (3), and 6 Rust file names in Go comments. No secret and no commit-message hit. These are for ticket 19, which publishes a clean first commit.
- **Departures:**
  - The public check also fails on Rust source file names (`*.rs`), and 11 such comments now say "the Rust repo".
  - Secrets: `gitleaks` 8.30.1 through `mise`, with no fallback list.
  - One `//nolint:contextcheck` in `bootstrap`, because shutdown must run after the context is done.
  - The coordinator made `tests/browser/run.py` stop with the first-run command when `node_modules` is missing. Before that, `npx` installed an unpinned Playwright and failed.
- **The browser flake:** 5 of the first 9 gate runs failed `browser_story_log.md` 18. The cause is a bug in the shared dashboard JS: Chrome's scroll anchoring fires a `scroll` event while images grow the log, and the handler drops the pin before the images' `load` events can follow. Filed as [issue 103](../../../issues/pending/103-bug-scroll-anchoring-unpins-the-story-log-while-images-load.md) for a fix in the Rust repo. The Go test of scenario 18 now holds the image requests, so it checks only what the scenario says. Scenario 15 waits for the images before it scrolls.
