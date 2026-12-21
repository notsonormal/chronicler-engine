# Where the browser test time goes and what would cut it

Status: research complete (read-only; no Go file, test, gate script or Playwright config was changed).

Claims are marked **[K]** (known, from a measurement or cited file), **[I]** (inferred) or **[G]** (guessed).

## Method and raw evidence

Measured on 2026-12-21 against the Go repo at commit `dfdd654`:

- Baseline: `python3 tests/browser/run.py --reporter=json` in the browser slot, 219 / 219 tests passed, **179.6 s** wall by `run.py` (Playwright stats duration **177.97 s**; the ticket's recorded baseline was 172 s). Playwright JSON and process samples: `~/.local/share/chronicler-evidence/go-port/browser-baseline.{json,out,samples.jsonl}`.
- Instrumented profile: a temporary copy of `tests/browser/` under Go `tmp/browser-profile/` (removed afterwards), with timestamp logs around `startEngine`, `openDashboard`, `page.goto`, engine `stop` and the `pollUntil*` helpers. No tracked file changed. 219 tests ran, 218 passed; `dashboard_part1.spec.ts:340` failed on a 5 s `expect` timeout (it passed in the baseline run), so its duration is excluded from the component means. Run wall **173.4 s**, Playwright stats **172.02 s**. Raw: `browser-profile.{json,out,timing.jsonl,samples.jsonl}` and per-test breakdown `browser-profile-test-breakdown.csv`.
- Startup probe: a temporary Go program under Go `tmp/startup-probe/` (removed) timed `datafiles.LoadShipped`, `render.New`, `sqlite.OpenSQLite` and full `bootstrap.Build`; a second run compared `data/` with and without `data/images/`. Raw: `startup-probe.txt`, `loadshipped-images-probe.txt`.
- Dashboard wait probe: the temporary copy's `openDashboard` was reduced to `goto` + one `expect(#status-display).toHaveText("Ready")`; `screen_more.spec.ts` 22 / 22 passed. Raw: `browser-open-dashboard-probe.*`.
- `--fully-parallel` experiment: run wall **223.7 s**, invalid as a wall comparison because another worktree ran `go test -race ./...` at the same time (cgroup CPU throttling 139 s during this run vs 40 s in the profile run). Its worker split is still useful: worker busy times 219.4 s vs 218.5 s (span 221.4 s vs 220.3 s), against 173.7 s vs 152.0 s in the baseline. Raw: `browser-fully-parallel.*`.
- Summarised numbers: `browser-speed-metrics.json`.

Machine limits seen during the measurements: `nproc` is 4, but the cgroup CPU quota is **3 cores** (`cpu.max 300000 100000`) and the memory cap is **8 GiB**, shared with other agents on the container. Host load average and cgroup throttling varied with other agents' work. The cgroup memory current reached its 8 GiB ceiling during the profile run, with about 7.0 GiB used before our run; our own process tree peaked at 2.3 GiB summed RSS.

## Baseline numbers

| Measure | Value |
|---|---:|
| `run.py` wall (browser slot waited 0.0 s) | 179.6 s |
| Playwright stats duration | 177.97 s |
| First test start offset from Playwright start | 3.18 s |
| Test span (first start to last end) | 174.67 s |
| Sum of all test durations | 325.68 s |
| Ideal 2-worker lower bound (`sum / 2`) | 162.84 s |
| Worker 0: 115 tests | busy 173.68 s, span 174.67 s, gaps 0.99 s |
| Worker 1: 104 tests | busy 152.00 s, span 152.98 s, gaps 0.98 s |
| Worker imbalance (worker 0 span - worker 1 span) | **21.69 s** |
| Warm `go build -o ... ./cmd/chronicler` | 1.37 s |

Worker assignment is by whole spec file (`fullyParallel: false`): the 20 files split 9 / 11, which left worker 1 finishing 21.7 s before worker 0 even though both workers were busy with almost no idle gaps.

### Slowest 20 tests (baseline)

| # | Duration | Worker | Test |
|---:|---:|---:|---|
| 1 | 10.87 s | 0 | `rewrite.spec.ts:117` the panel locks its controls while writing and keeps the new request and Draft in view |
| 2 | 4.91 s | 0 | `story_log.spec.ts:914` a picture that arrives after the swap leaves an unpinned log alone |
| 3 | 4.71 s | 0 | `story_log.spec.ts:714` a load that adds the story memory line follows the log's bottom |
| 4 | 4.26 s | 1 | `dashboard_part2.spec.ts:1606` a /options action is given back when its job or its options call fails, and not when it works |
| 5 | 4.15 s | 0 | `rewrite.spec.ts:501` Use this makes the Draft the active Swipe, and the panel stays open and marks it |
| 6 | 3.97 s | 0 | `dashboard_part1.spec.ts:22` stop replaces send during generation and send returns after confirming a preview |
| 7 | 3.69 s | 1 | `characters.spec.ts:218` creating, editing, and deleting a Character from the Worlds tab updates the tree and preview |
| 8 | 3.44 s | 0 | `story_log.spec.ts:1019` a load that adds the pending input row follows the log's bottom |
| 9 | 3.31 s | 1 | `screen.spec.ts:392` a load keeps the engaged state of each part |
| 10 | 3.23 s | 1 | `personas.spec.ts:135` creating, editing, and deleting a World Persona and a Free Persona from the Worlds tab updates the tree and preview |
| 11 | 3.23 s | 0 | `prompt_presets.spec.ts:68` the panel marks the presets the active Game uses, and reloads when Game settings or the active Game change |
| 12 | 3.08 s | 1 | `dashboard_part2.spec.ts:717` a command names the game that it was typed for |
| 13 | 3.04 s | 1 | `dashboard_part2.spec.ts:309` request answers route by status and context and format line one and details |
| 14 | 2.94 s | 0 | `autoplay.spec.ts:90` an Autoplay run starts with the default budget, locks story and Game controls, marks the Games list, and ends on Stop |
| 15 |2.84 s | 1 | `dashboard_part2.spec.ts:1036` a switch to another game keeps the unsaved action of its own game |
| 16 | 2.76 s | 1 | `dashboard_part2.spec.ts:913` text typed during the job stays after a failed job |
| 17 | 2.71 s | 1 | `screen_more.spec.ts:263` the action input clears when the screen shows the send, and only if it still holds the sent text |
| 18 | 2.70 s | 1 | `dashboard_part2.spec.ts:542` no answer raises the unreachable banner and nothing else |
| 19 | 2.65 s | 0 | `dashboard.spec.ts:106` the pending Input row shows the Action, and the saved Messages replace it |
| 20 | 2.65 s | 0 | `dashboard_part2.spec.ts:1182` a game switch resets the announcement memories, and a cleared failure line announces ready |

### Slowest 5 spec files (baseline, sum of test durations)

| Spec | Tests | Sum | Max | Mean |
|---|---:|---:|---:|---:|
| `dashboard_part2.spec.ts` | 34 | 57.83 s | 4.26 s | 1.70 s |
| `dashboard_part1.spec.ts` | 33 | 42.79 s | 3.97 s | 1.30 s |
| `story_log.spec.ts` | 23 | 35.33 s | 4.91 s | 1.54 s |
| `rewrite.spec.ts` | 14 | 31.78 s | 10.87 s | 2.27 s |
| `screen.spec.ts` | 22 | 27.12 s | 3.31 s | 1.23 s |

## Where the time goes (instrumented profile)

Sums are across the 219 tests; wall equivalents divide by 2 workers. The fixed per-test overhead is `launch setup + openDashboard + teardown`.

| Component | Sum | Per test mean / median | Wall equiv. | Share of test-time sum |
|---|---:|---:|---:|---:|
| Fixture copy (`mkdtemp` + `cpSync(data/)` + settings + script) | 4.63 s | 21.1 / 18.3 ms | 2.3 s | 1.4% |
| Server launch (spawn -> `msg=serving`) | 29.64 s | 135.4 / 123.2 ms | 14.8 s | 9.3% |
| `openDashboard` (`goto` + `waitForScreen` + Ready) | 62.11 s | 283.6 / 277.5 ms | 31.1 s | 19.4% |
| — `page.goto` (all 219 tests; 25.9 s total) | 25.93 s | 118.4 / 107.7 ms | 13.0 s | 8.1% |
| — `waitForScreen` | 19.77 s | 94.2 / 87.5 ms | 9.9 s | 6.2% |
| — `expect(#status-display).toHaveText("Ready")` | 17.24 s | 82.1 / 75.1 ms | 8.6 s | 5.4% |
| Engine stop / teardown | 4.40 s | 20.1 / 17.7 ms | 2.2 s | 1.4% |
| **Fixed overhead per test** | **100.83 s** | **460 ms mean** | **50.4 s** | **31.6%** |
| Explicit `pollUntil*` helper time | 22.38 s | 102 ms mean over 160 calls | 11.2 s | 7.0% |
| Test body remainder (interactions + Playwright assertion waits; includes the poll helpers) | 218.59 s | — | 109.3 s | 68.4% |

- `openDashboard` is called by 210 of 219 tests; the other 9 call `page.goto` directly. `page.goto` is 26 s of the total.
- `waitForScreen` (19.8 s sum) and then the Ready check (17.2 s sum) are two sequential waits; the Ready text arrives with the same `/screen` morph as `data-revision`. The 22-test probe replacing both with one `expect(...).toHaveText("Ready")` passed 22 / 22; the probe's `openDashboard` mean fell from 238.1 ms to 134.9 ms (goto was also 28.5 ms faster in the quieter probe run), while Ready wait stayed ~60 ms, so the isolated saving is the removed `waitForScreen` mean of 74.3 ms/test -> ~15.6 s test-time sum, ~7.8 s wall at 2 workers [K for probe, I for extrapolated wall].
- Startup probe: full `bootstrap.Build` is 61-67 ms; `datafiles.LoadShipped` is 45-59 ms of it with `data/images/`, and **2.7-3.1 ms** on the same 55 JSON files with images excluded. `render.New` takes 0.0-2.5 ms; `sqlite.OpenSQLite` 9.5-11.4 ms. `loadImages` walks 44 image files, reads 41 MB and SHA-256s every file on every engine launch; `sqlite.cloneShipped` drops `Shipped.Images`, and no production code reads the field (only the definition, the loader and `datafiles_test.go`). That is ~46 ms per launch = ~10.1 s test-time sum, ~5.0 s wall at 2 workers, plus ~40 MiB engine RSS [K for LoadShipped/OpenSQLite; I for attribution to `loadImages`, from the code and the no-images probe].
- Explicit poll helper time: the top 5 calls are four ~2.95-2.96 s polls and one 3.41 s poll; the four ~2.95 s polls are in `rewrite.spec.ts:117` (three 2_500 ms mock replies = 8.87 s poll wait, test total 10.49 s) and `rewrite.spec.ts:501` (one 2_000 ms quantifier reply = 2.96 s poll wait, test total 4.20 s). Those two tests hold **11.8 s of measured poll waiting** in two tests. The other 155 poll calls total 10.5 s.
- There is **no virtual clock** in the Go engine for the mock provider: `internal/adapters/llm/mock/mock.go:126` waits on real `time.After(reply.Delay)`. Only a handful of tests use Playwright's `page.clock` for browser timers. The delayed-reply tests therefore sit on wall time.
- Teardown kills the engine with SIGKILL; stop costs 20 ms median (wait for exit + `rmSync` temp folder) and is not a large lever.

### CPU, memory and whether the machine is CPU-bound

Baseline process-tree sampling (1 s snapshots; 219 tests, 179.6 s):

| Process class | CPU | Share of CPU | Peak single RSS |
|---|---:|---:|---:|
| Chromium (renderers 125.4 s, utility 49.4 s, main 48.3 s, gpu 20.9 s, zygote 0.5 s) | 244.5 s | 73% | 366.9 MiB renderer |
| Playwright worker node processes (2) | 46.3 s | 14% | 353.3 MiB |
| `chronicler` engine processes (218 sampled) | 36.2 s | 11% | 80.0 MiB |
| Playwright runner node | 5.9 s | 2% | 328.6 MiB |
| `go build` / link | 1.4 s | <1% | 286.2 MiB |
| **Total** | **334.9 s** | 100% | — |

- Average CPU use over the baseline wall was ~1.87 cores of the container's 3-core quota, with worker busy times ~93% of the 2-worker test span. On a quiet machine with 2 workers the step is **latency/wait-bound, not saturated on CPU**; Chromium's 245 s is still by far the largest CPU consumer, and the test bodies spend time in browser/assertion waits and real timer delays. Under concurrent `go test -race` the shared 3-core quota was hit hard (cgroup throttling 139 s), so raising workers collides with other work.
- Memory: summed RSS of all descendants peaked at **2300 MiB**; per-worker subtree peaks were 1086 MiB and 998 MiB; peak aggregate Chromium 1259 MiB; peak engine aggregate 152 MiB. Engine launch median lifetime 0.52 s, median CPU 0.15 s. 218 engine processes and 228 Chromium processes were sampled for 219 tests.

## Ranked proposals

| Rank | Proposal | Measured cost targeted | Expected saving | Risk to flakiness / isolation | Files touched | One build ticket? |
|---:|---|---|---:|---|---|---|
| 1 | **Set `fullyParallel: true`** (balance individual tests across the 2 workers; tests already have their own engine, DB and page/context and no `beforeAll`/order dependency) | 21.7 s worker imbalance in baseline (173.7 vs 152.0 s busy; ideal `sum/2` = 162.8 s vs 174.7 s span) | **~10-11 s wall** [I: baseline makespan; contended probe reduced worker busy gap from 21.7 s to 0.9 s but wall was not comparable] | Very low: no semantic or isolation change; Playwright already creates a fresh context/page and fixture per test. Verify ordering assumptions with two clean full runs | `tests/browser/playwright.config.ts` (one line) | Yes, tiny |
| 2 | **Collapse the two waits in `openDashboard`**: keep one `expect(#status-display).toHaveText("Ready")` (Ready appears in the same `/screen` morph that sets `data-revision`); keep `waitForScreen` for direct callers | `openDashboard` 62.1 s sum; `waitForScreen` 19.8 s sum (~9.9 s wall) | **~8 s wall** [K probe: 22/22 `screen_more` passed, `openDashboard` mean 238->135 ms; isolated `waitForScreen` 74.3 ms/test -> 15.6 s sum / 2 = 7.8 s; I extrapolation] | Low: if a screen can be Ready without the revision stamp, one test relying on `data-revision` could break; full browser run needed | `tests/browser/support/fixtures.ts` | Yes, tiny |
| 3 | **Stop loading/hashing shipped images in `LoadShipped`** (or add a startup option used by browser/server boots; the SQLite store drops `Shipped.Images` and no production consumer reads it) | 46 ms per engine launch (`LoadShipped` 49.5 ms with images vs 2.8 ms without); server launch total 29.6 s sum | **~5 s wall** [K component: 10.1 s test-time sum / 2; I extrapolation], plus ~40 MiB engine RSS and ~45 ms faster user startup | Low if `Shipped.Images` is truly dead; update/remove `datafiles_test.go` expectation. If images remain a public contract, cache the image metadata/hash manifest instead | `internal/adapters/datafiles/shipped.go`; optionally `internal/application/ports/store.go`; `internal/adapters/datafiles/datafiles_test.go` | Yes |
| 4 | **Shorten or make deterministic the mock delays that tests wait on** (rewrite test 117: three 2.5 s delays; test 501: one 2 s delay; also 0.8-2 s delays in `story_log`, `dashboard_part2`, `dashboard`, `screen_more`) | 11.8 s measured poll wait in two `rewrite` tests (9.33 s + 3.41 s); total explicit poll 22.4 s sum; those two tests total 14.7 s | **~5-8 s wall** [G for shortened delays: e.g. 800 ms saves ~9-10 s test-time sum / 2; measured part is 11.8 s test-time sum in two tests]. Deterministic hold/release would also remove timer flakiness | Moderate: a too-short delay can make the busy-state assertions flaky; a deterministic hold/release needs a mock/engine control and is a broader change; simple delay cut is test-only | `tests/browser/rewrite.spec.ts` (and the other delayed tests if done); deterministic hold adds `internal/adapters/llm/mock/` + a test control | Yes for delay reduction; larger for deterministic gate |
| 5 | **Trim per-test fixture copy** (copy fewer files, or a prepared read-only data template with copy-on-write; handle `prepareData` carefully) | Fixture copy 4.6 s sum (~2.3 s wall) and teardown 4.4 s sum (~2.2 s wall) | **~2-4 s wall** [G] | Medium: `prepareData` tests mutate copied data; symlinking or hardlinking writable data would risk changing the checkout (only `data/images` is guarded by `run.py`) | `tests/browser/support/engine.ts`, maybe data template | Yes, small but lower value |
| — | **3 workers** | — | ~5 s (ticket 21: 164 s -> 159 s), but our cgroup is 3 cores shared with other agents and 2 workers already peak 2.3 GiB summed RSS | Known high: 3.2 GiB, one flake / connection reset in ticket 21; our contended run throttled at 139 s | `playwright.config.ts` / `run.py` | Not recommended |
| — | **Share one engine/page across tests** | Fixed overhead 100.8 s sum (~50.4 s wall) in theory [I] | Up to ~50 s wall if fully eliminated [G], not realistic in one ticket | High: tests mutate settings, Worlds, Characters, Personas, Games and use route handlers; would need reset/namespace design and would lose the current fresh-copy/fresh-SQLite isolation | Many Go/test files | Not recommended as a speed ticket |
| — | Reporter/trace/launch flags | Already `trace: off`, `retries: 0`, list/JSON only; Chromium launch flags not a measured bottleneck | Negligible [I] | None | — | No |

## Recommendation

**Do proposal 1 first.** It is a one-line Playwright configuration change, keeps every test and every assertion, adds no Go or test semantics, and targets the largest single non-test cost in the baseline (21.7 s of worker imbalance, worth ~10-11 s of wall [I]). Proposal 2 is a small follow-up in `tests/browser/support/fixtures.ts` worth ~8 s wall and has passed a 22-test probe; proposals 1 and 2 together would cut roughly 18-19 s (~10%) from the browser step with test-only edits. Proposal 3 is the best production-side startup cleanup (~5 s wall in the browser step, ~45 ms per user launch and ~40 MiB RSS) and fits a small Go build ticket. Proposal 4 is worth doing only if more is needed; prefer deterministic holds over tighter sleeps if the rewrite tests must stop sleeping on wall time.

Do not raise the worker count for this: the container has a shared 3-core quota and an 8 GiB memory cap, and the existing 2-worker run already peaks around 2.3 GiB summed RSS.

Ideal fix: the same — keep per-test isolation, make the two workers finish together (`fullyParallel`), collapse the redundant initial-screen wait, and delete the unused shipped-image read from engine startup.
