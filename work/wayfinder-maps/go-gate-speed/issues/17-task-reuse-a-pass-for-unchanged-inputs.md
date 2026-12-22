# Task: reuse a pass when the inputs did not change

Type: task
Status: resolved
Blocked by: 01

## Question

How much does the gate save if a step that passed before is skipped when none of its inputs changed, for example the browser step after an edit to docs only?

## Context

- Read the map's [Notes](../map.md#notes) first. This is a **coverage trade** that the owner asked to try (2026-12-21): a re-run would only catch a flake.
- `go test` already caches passing results, and `golangci-lint` caches its analysis. The steps without a cache are the browser step, the rapid suites (`-count=1`), trace validation (`-count=1`), the diagram check and the public check.
- Design the key of each step from its real inputs (for example the engine binary's build ID, `assets/`, `data/` and `tests/browser/` for the browser step), and store passes in a cache folder outside the repo, shared by the worktrees. A key that misses an input is the main risk: list the inputs and how you checked them.
- Measure on realistic sequences: a docs-only edit, a test-only edit, a Go edit, and a gate re-run after a failure fix.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with the key of each step and its inputs.

## Answer

**Verdict: keep (recommended). Label: coverage trade.** Branch `speed/reuse-pass`, tip `a55cb41`, pushed, from `speed/integration` `1c9ac14` [K]. 5 files, +364 −9; 307 of the lines are the new `scripts/gate_reuse.py`. `public_check.sh`: no finding on tracked files [K].

**What the trade loses.** A skipped step cannot find a random failure, and a skipped rapid suite draws no new random cases [K]. The key is a list of what the steps were seen to read; an input that is on neither the list nor in the checkout would let a step be skipped wrongly [I].

**How to switch it off or remove it.** `CHRONICLER_GATE_REUSE=0` runs every step. To remove: delete `scripts/gate_reuse.py`, the function `reused` in `gate.sh` and the word `reused` in three steps.

### Which steps reuse a pass

| Step | Time | Verdict |
|---|---|---|
| browser tests | 136–139 s | reuse |
| trace validation | 58–84 s | reuse |
| rapid property suites | 20–25 s | reuse |
| public check | 3 s | no: not worth a key that can be wrong |
| diagram check | 0.07 s | no |

### The keys

Each key is a SHA-256 over the following. What the script cannot name (no or an unknown browser, a `go.work` file, a `replace` to a folder, a linked folder in the checkout) makes the step run.

- **All three:** every file of the checkout, tracked or not (content and executable bit; of `.env` only size and time), except `tmp/`, `node_modules`, the Playwright results and the exclusions below; the Go on `PATH` and in `~/.local/go` (`go env`, C compiler version); `harper-ls`; `/var/lib/dpkg/status`, fonts, time zone, kernel, Python; environment variables by prefix (`CHRONICLER_`, `JOBSUITE_`, `STORESUITE_`, `GO*`, `CGO_`, `PLAYWRIGHT_`, `PW_`, `NODE_`, `JAVA_`, `TLC_`, `LC_`, `XDG_`, `LD_`, proxies, `HOME`, `TZ`, `CI`, `DEBUG` and some more).
- **browser:** excludes `docs/`, root `*.md`, `models/`, `internal/guardrails/`, `*_test.go`. Adds Playwright's Chromium builds (names, sizes, times), the other browsers that `CHRONICLER_BROWSER` names (binary content), Node's version, `node_modules` (sizes, times) and the size and time of the engine's `.env`.
- **rapid:** excludes `docs/`, root `*.md`, `tests/browser/`.
- **traces:** as rapid, plus the JDK release file and the TLC JAR.

**How the inputs were observed** [K, `E/observe/`]: `strace` of a full browser run and of the rapid and trace steps, and a log of the environment variables that the browser run read. The browser run opened no file under `docs/`, `models/` or `internal/guardrails/` and no Markdown; it opens some `_test.go` files (`go build` reads their headers), and the engine binary does not hold them.

**Adding a browser** is one line in `BROWSERS`. Chromium is always in the key, so `CHRONICLER_BROWSER=lightpanda` is safe both on this branch, which does not read it, and after `speed/other-browser` merges. `CHRONICLER_SLOW_ANSWERS` is in the key.

**Store.** `~/.cache/chronicler-engine-go/gate-passes/<step>/<key>`, shared by the worktrees (two worktrees gave the same keys [K]), 7 days. A step stores only when it passed, its key is the same before and after, and no input file changed during it. A failure drops the stored pass. The gate prints `reuse: skipped, the same inputs passed at commit … on … in … (… s)`.

### Changes and what ran

65 rows, 0 wrong, with a stand-in command inside the real `reused` function [K, `E/keys/prove.log`, `table.md`].

| Change (expected = got) | browser | rapid | traces |
|---|---|---|---|
| nothing; `docs/`; root Markdown; new docs file; `tmp/`; Playwright results; touched file; new commit; unrelated variable | skip | skip | skip |
| page script; template; stylesheet; Go file; new untracked Go file; `data/` JSON and picture; ignored file in `data/`; `go.mod`; `gate.sh`; `mise.toml`; new root folder; Go and C compiler version; `harper-ls`; `TLC_HEAP`; `JOBSUITE_ONLY`; `STORESUITE_ONLY`; executable bit; slow answers on or off | run | run | run |
| browser test; test helper; new untracked test file; Playwright config, lock file and installed version; `run.py`; Node; Chromium replaced or missing; Lightpanda replaced or missing; unknown browser name | run | skip | skip |
| Go `_test.go`; `internal/guardrails`; TLA+ trace log | skip | run | run |
| JDK and TLC JAR | skip | skip | run |
| `CHRONICLER_GATE_REUSE=0`; pass older than 7 days; after a failed, stopped or forced-and-failed run; file changed (or changed and put back) during the run; linked folder | run | run | run |

The engine's `.env` changes the browser key [K, `E/keys/dotenv.txt`, stat faked, no `.env` read].

### Times

One run each, under load from other agents (load 4–6) [K, `E/bench/runs.jsonl`]. "Without" is the measured time plus the skipped steps at their time in the other runs [I].

| Sequence | Gate with reuse | Without | Skipped |
|---|---|---|---|
| nothing stored (keys only add) | 229 s | — | none |
| docs-only edit | 10 s | about 225 s | all three |
| Go test-only edit | 88 s | about 225 s | browser |
| Go edit | 292 s | 292 s | none |
| re-run after a fix in a browser test | 146 s | about 225 s | rapid, traces |

- Real `./scripts/gate.sh` on `a55cb41` [K, `E/final/`]: **276 s** passed, then **11 s** with all three reused.
- Keys when nothing is skipped: **2.9 s wall, 2.4 CPU-s** per gate; a skipped step costs 0.2–0.5 s [K, `E/keys/cost.txt`].
- Trace validation runs on this branch because it touches traced files. On a branch without such a change it does not run anyway.
- Peak memory: no change [I]. Flake runs: 4 full browser runs, 219 passed each [K].
- `gate_bench.py` sets `CHRONICLER_GATE_REUSE=0` unless `--reuse` is given.

### History replay

`E/replay/replay.py` over the first-parent history of Go `main` at `346d68d`: 48 commits (30 merges, 18 direct); 43 have a browser step before them [K].

- **Browser step skipped: 6 of 43** (`1a4d190`, `5321d79`, `b986235`, `376ca0a`, `9d09f03`, `7eaf694`), so **about 19 s per gate** (6 × 137 / 43) [I]. Rapid suites: 2 of 43, about 1 s per gate [I].
- **None of the 6 could have changed a browser result:** each builds the same engine binary before and after (`-trimpath -buildvcs=false`), and `tests/browser/`, `data/` and `assets/` are the same [K]; nothing else they changed was opened in the trace [I].
- **The "13 of 48" estimate does not hold for this key.** With the engine's exact package list it is 8 of 48 [K]; 12 would need `scripts/` left out too [I, `E/replay/near.txt`]. `gate.sh` decides how the browser step runs, so it stays in. Leaving out `internal/testkit/` would add 1 skip of 43; it stays in too.
- One gate per landing is the floor. Agents re-run the gate on branches, so the real saving per gate is likely higher [G].

### Found on the way

- **`gate.sh` ignored failed commands inside the rapid and trace steps** (bash drops `set -e` under `if`): a failing TLC check or `-race` rapid run did not fail the gate when the last command passed [K, shown with a 4-line script, bash 5.2]. Fixed with `|| return` (`2dd377c`), because a reuse must not store such a run. The guardrail that reads `gate.sh` now accepts `gated rapid ` (`3176945`). Any parallel-step change to `gate.sh` must keep this.
- Not fixed: `public_check.sh --history` reports 40 findings in older history; none is from this branch [K].

`E` = `~/.local/share/chronicler-evidence/go-gate-speed/reuse-pass/`.
