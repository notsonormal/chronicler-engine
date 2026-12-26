# Task: skip browser tests when the engine's replies are unchanged

Type: task
Status: resolved
Blocked by: 01, 08, 24

## Question

After a change to Go code, can the gate replay each browser test's recorded requests against the new engine, with no browser, and skip the test when every reply is the same as before? How much time does that save, and does it ever skip a test that would have failed?

## Context

- Read the map's [Notes](../map.md#notes) first. The owner picked this idea on 2026-12-21 from a round of unusual ideas.
- The reasoning: a browser test's result depends on the page scripts, the test code, the browser, the engine's replies, and timing. If the first four are unchanged, only timing can change the result. Tickets [16](16-task-run-only-the-browser-tests-a-change-can-reach.md) and [17](17-task-reuse-a-pass-for-unchanged-inputs.md) look at which files changed. This ticket looks at what the page receives, so it can also skip after a Go change that touches the server but leaves its replies alone.
- Sources of difference between two recordings of the same commit [K, Go `229f16a`]: `crypto/rand` in `internal/application/revision`, `presets` and `settings`; the clocks in `internal/wiring`, `internal/bootstrap` and the SQLite adapter; and `modified` in `internal/adapters/http/server/server.go`. The page also asks for changes on a timer, so the number of these requests differs from run to run [I].
- [Ticket 08](08-task-replace-mock-delays-with-hold-gates.md) comes first, because fixed reply delays make the order of requests depend on speed.

## Steps

1. **Can it work at all?** Record the requests and replies of the whole browser suite twice at one commit, mask ids, stamps and times, and compare. If more than about a quarter of the tests still differ, record why and stop.
2. Replay the recordings against an engine with no browser. Measure the wall time and the CPU-seconds for all tests.
3. Make the rule: skip a test only if its replies match, and `assets/`, `tests/browser/`, `data/`, the Playwright version and the browser build are unchanged. A missing or old recording means the test runs. Store recordings outside the repo, like the passes of ticket 17.
4. **Outside check.** Collect changes that made a browser test fail: the real ones in [gate-step-catches.md](../assets/gate-step-catches.md) and in the Go history, plus at least 20 faults that you plant in the server code. For each, compare the tests that fail with the tests that the rule skips. One failing test that the rule skips is a defect: explain it, and fix the rule or drop the idea.
5. Replay the Go history as ticket 16 does, and compare the time saved by tickets 16, 17 and this one on the same commits.

## Failure modes

- A mask that is too wide hides a real change. List each mask and what it hides.
- The rule cannot see a change in the timing between page and engine. Say which existing tests check that, and run them always.

## Done when

The experiment branch is pushed (or the early stop is recorded), and the Answer follows the map's Answer rules, with the masks, the result of the outside check, and the comparison with tickets 16 and 17. Label: **coverage trade** (it loses timing between page and engine).

## Answer

**Verdict: drop (recommended). Label: coverage trade.** The rule works: it saves about **10–16 s per gate** [I] and, after one fix, skipped **0 failing tests** on 25 planted server faults [K]. It passes the 5 s bar. It does not earn its place, because a **same-coverage** change found on the way gets about 14 s per gate [I]: key the stored pass on the built engine instead of on the Go sources. That change is not built. The replay adds only about 3–6 s per gate on top of it [I], with 966 lines, a recording store, a patched harness and a timing blind spot.

The case against this verdict: on the newest commits the replay looks much better than on the whole history (see Stage 3).

Branch `speed/reply-replay`, tip `98531c3`, pushed, from `speed/integration` `d1a3fbd`: 2 new files (`scripts/reply_replay.go`, `scripts/reply_replay.py`), +966 lines, no change to the gate [K]. `public_check.sh`: no finding [K]. Evidence: `E` = `~/.local/share/chronicler-evidence/go-gate-speed/reply-replay/`.

### The rule

`python3 scripts/reply_replay.py run <checkout> <store>`:

1. Without a recording for the inputs outside the Go sources, it runs all tests, records them, and stores the recording of a pass. The key is the one of `gate_reuse.py`, without `cmd/`, `internal/`, `go.mod`, `go.sum`, the gate scripts and the linter settings.
2. With one, it replays each test's requests against the new engine, 2 at a time, and skips a test whose replies are the same.
3. A test that releases a held mock reply always runs (about 10 tests): it looks at the page in the middle of a Job.
4. After a pass, the tests that ran replace their old recordings. Without this, a test whose replies changed once ran at every later gate.

### Stage 1: repeatable

Two recordings of all 219 tests at `d1a3fbd` [K]:

- As sequences of requests: 219 of 219 differ.
- As sets of distinct exchanges, with masks: 45 of 219 differ (21 %, under the bar of a quarter).
- Replayed, comparing of the GETs of one URL between two writes only the last: **5–9 of 219 differ (2–4 %)**.

| Mask | What it covers | What it hides |
|---|---|---|
| `uuid` | server run id, random ids | a reply that names a wrong, well-formed UUID |
| `random-hex` | 16 or more hex characters | a wrong id or content tag |
| `clock-time` | `HH:MM[:SS]` | a wrong time of day |
| `date-time` | ISO dates and times | a wrong timestamp |
| `day` | `12 Dec 2026` and the HTTP form | a wrong date |
| `elapsed` | `N ms`, `N µs` | a wrong duration |

- Without `uuid` or `clock-time`, all 219 differ. Without `random-hex`, 18 differ. The other three change 0–2 tests each.
- Also left out: the `Date` and `Content-Length` headers, and every intermediate GET (a wrong screen between two writes is not seen). Hashes of pictures and large bodies are compared unmasked. The revision number is compared.

### Stage 2: replay cost R

219 tests, 2 engines at a time, with the compare [K]:

| Case | Wall | CPU-s |
|---|---|---|
| Replies unchanged, load 2–4 | 24–28 s | 38–42 |
| Replies unchanged, load 6–10 | 36–64 s | 43–48 |
| Every reply changed, load 8 | **125 s** | 152 |

A test whose reply differs costs about 1 s more, because the replay asks again for 1 s.

### Stage 3: how often are the replies unchanged

19 of the 22 commits (3 are older than the browser runner). For each: record at the parent, replay against the commit and against the parent (the noise) [K, `E/analysis/share.py`, `E/h/`].

| Commits, newest first | Engine binary | Tests of the suite | Skipped at the commit | With no change |
|---|---|---|---|---|
| `2e303fe`, `c7f8324` | identical | – | all | – |
| `5e63213`, `f4670ce`, `a54426d`, `50dba79` | differs | 178–219 | 89–93 % | 90–94 % |
| `5905ab6` | differs | 30 | 87 % | 87 % |
| `a11c359`, `6d87ef2` | differs | 10 | **0 %** | 80 % |
| `1113144`, `233ab09`, `9d3db7d`, `cda24dd`, `6e2da76` | identical | – | all | – |
| `5b45a73`, `a10bc34`, `6980ed6`, `50a0199`, `4e4d00c` | differs | 10 | 80 % | 80 % |

- **p = 17 of 19** commits left the replies unchanged, within the noise.
- **7 of 19 build a byte-identical engine** (`-trimpath -buildvcs=false`): they change test-support packages and gate scripts.
- Caveats: many old commits had only 10 tests, which see less of the engine, so p is likely too high there [I]. The port was in a hardening phase; feature work will change replies more often [G].
- **For the replay:** of the 6 newest commits, the binary key skips 2, and the replay skips at least 89 % of the tests on all 6.

### Stage 4: the formula

`22/47 × (80 × p − R)` with p = 0.89: **21 s at R = 26 s**, 12 s at R = 45 s, 4 s at R = 62 s [I]. The built rule saves less than that formula at a good R, because a browser start and 16–17 tests remain, and a commit that changes every reply pays 125 s. With the measured step of about 42 s: `22/47 × (17/19 × (step − 42) − 2/19 × 125)` = **10 s** for a step of 80.7 s and **15–16 s** for one of 93 s [I].

### Time of the step, measured

Time without the wait for the browser slot [K]:

| Case | Full step | With the rule |
|---|---|---|
| Unchanged replies, load 2–5 | 93–95 s | 38–46 s |
| Unchanged replies, load 3–8 | 96–131 s | 50–62 s |
| Every reply changed (planted constant), load 8 | 93 s | **226 s** |

The rule holds the browser slot for about 12 s instead of 93 s, which helps when agents queue for it.

### Stage 5: outside check

- **24 planted server faults** (19 Go, 5 templates), 509 failing tests: **0 skipped** [K, `E/outside.json`, `E/analysis/outside.py`]. All 219 tests ran on each fault for the failing set.
- **A 25th fault at the rule's weak point found a defect.** The first rule replayed no `/changes` poll. A fault that makes `/changes` always report revision 0 failed 7 tests, and the rule skipped all 7 [K]. Fix: the polls are compared like other reads; then all 219 differ and 0 are skipped. The noise grew by about 2 tests. The 24 faults were run again with the fix.
- Faults in `assets/` and `data/` change the key, so every test runs.
- **Real catches** ([gate-step-catches.md](../assets/gate-step-catches.md)): the shared-JS scroll bug is in `assets/`, and the stale stub routes came with a feature change of the page, so both run every test [I]. The race between error persistence and the next screen fetch is a timing fault, which the rule cannot see. No commit of `main` can show a missed failure, because each passed its gate.
- **What the trade loses:** a change in when a reply arrives (a race, a lock held too long, a slow Job), a wrong intermediate screen, and what the masks hide. The tests that check timing through held replies still run; other timing checks do not.

### Comparison on the same commits

The 47 first-parent commits up to `346d68d`, step 80.7 s [I]:

| Rule | Saved per gate | Trade |
|---|---|---|
| [17](17-task-reuse-a-pass-for-unchanged-inputs.md): reuse of a pass (6 of 47) | about 10 s | reuse |
| [16](16-task-run-only-the-browser-tests-a-change-can-reach.md): tests by reach (44 commits) | 3.7 s | coverage |
| 26: reply replay, on top of 17 | 10–16 s | coverage |
| Engine-binary key, on top of 17 (built, then replaced: see Follow-up) | about 7.3 s with the script list, under 1 s without (the 14 s estimate was wrong) | none beyond reuse |
| Both, on top of 17 | 17–22 s | coverage |

The ranges are for a full step of 80.7 s and 93 s, both measured on this machine.

**The binary key, if wanted:** in `gate_reuse.py`, for the browser step, hash an engine built with `-trimpath -buildvcs=false` in place of `cmd/`, `internal/` and `go.*`, and leave the gate scripts and linter settings out of the key. With the scripts left in, only 2 of the 19 commits would skip.

### Planted faults that nothing catches

14 faults failed no browser test. `go test ./...` was run on each (without `-race`, at `d1a3fbd`) [K, `E/gotest/`]. 11 are caught by a Go test. **Gaps:**

- `g02`: `internal/application/views/worlds.go`, the singular is used for a count of 0 and not of 1 (Worlds tree). No test.
- `t02`: `settings.html`, another text for a passed connection test. No test.
- `c01`: `styles.css`, the Rewrite close control is hidden. No behaviour test; only the lock of the shared files fails, which fails on any edit of that file.

### Side findings

- With no memory entry read (`g16`), packages `internal/application/jobsteps` and `internal/scenarios` hang to the 10-minute test timeout instead of failing [K].
- `dashboard_part2.spec.ts:770`, "a message edit names the game that it was opened for", failed once on unchanged code at load 6 [K, `E/rule-2.log`].

### Follow-up

**Built in the end** (Go branch `speed/engine-key`, tip `9a4c072`, merged into `speed/integration` as `206b768`):

1. **Browser key, by file names only:** `NOT_READ` for the browser step now also names `internal/testkit/` and the scripts and linter settings of the other steps, and the key holds the command of the step. No engine build.
2. **`scripts/gate.sh --release`:** the gate to run before a release. No stored pass counts, trace validation runs, and every browser test runs on Chromium.

**The engine-binary key was built first and dropped** (`a4924b0`, removed by `e7615f0`): the two rules above give the same skips at no build cost.

**The 14 s estimate above was wrong** [K]. It counted the 7 of 19 commits with a byte-identical engine, but most of them also changed gate scripts or test data that stay in the key. The engine key alone newly skips 1 of 46 commits.

- **Replay** [K]: of 46 first-parent commits with a browser runner (Go `main` at `a54a06c`), the old key skips 6 and the new one 11; of the 19 Go-only commits, 0 and 4. All 11 skips build the same engine bytes and have unchanged tests, data, assets and step scripts.
- **Saving** [I]: 5/46 x 75 s = about **8 s per gate**; on the 19-commit population, 4/47 x 75 = about 6 s.
- **Proof of the key** [K]: 96 planted rows as expected; the guardrail `TestTheImportsFollowTheLayers` fails on a testkit import planted in an engine file; a trace of the whole step (219 passed, on `a4924b0`) opens none of the 15 left-out scripts and settings.
- **Proof of `--release`** [K]: one run passed in 255 s with a stored pass for each of the three steps and a caller environment that set the other value for each switch and named no real Lightpanda. Times: drift 0, public check 4, gofmt 0, lint 15, `go test -race` 37, rapid 32, diagrams 0, trace validation 44, browser 123 s (219 Chromium tests, 15 s of it waiting for the slot).
- **Go's own test cache** [K]: in that run 35 of the 40 packages of `go test -race` said `(cached)`. The coordinator's `9a4c072` adds `-count=1` to every Go test of `--release`. A second run passed in 352 s on a busy machine with no cached package, 219 tests on Chromium, and trace validation in a clone where a normal gate skips it (`release-gate/run-1.out`).
