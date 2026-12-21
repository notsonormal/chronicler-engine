# Research: where the browser test time goes and what would cut it

Type: research
Status: resolved
Blocked by: 21

## Question

Where do the 172 seconds of the Playwright browser step go, and what would cut the step without losing coverage or flakiness?

## Context

- **Owner question (2026-12-21):** "I noticed you said the full build was quite long. I guess we still have a separate ticket to improve the performance of those, do we?" There is no such ticket. Ticket 21 was the speed ticket and brought the full gate from 560 s to 327 s. The browser step is now the largest one, at 172 s.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654`; Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain is at `~/.local/go/bin`. This is a read-only research ticket: measure and report, change no Go file, do not edit the gate.
- **Gate breakdown after ticket 21 [K, `./scripts/gate.sh` at `dfdd654`]:**

  | Step | Time |
  |---|---:|
  | Browser tests (219 tests, 2 workers) | 172 s |
  | `go test -race` (all packages) | 69 s |
  | Trace validation | 58 s |
  | Rapid property suites | 21 s |
  | Everything else | about 7 s |

- **What ticket 21 learned [K]:** each of the 219 browser tests starts its own server; the engine used to warm the text check synchronously at start (about 0.8–0.95 s per launch, about 170–200 s across the suite) and ticket 21 skipped that warm-up for the browser flag; each test copied all 41 MB of `data/` (9 GB per gate) and ticket 21 symlinked `data/images/`. Two workers beat three: three workers were only 5 s faster, one test flaked once, and memory went over the 2.5 GiB target.
- **Related tests and layout:** `tests/browser/` holds the Playwright specs; `tests/browser/run.py` runs them and compares `git status --porcelain -- data/images` before and after; `scripts/browser_slot.py` holds the machine slot; Playwright runs against the compiled `chronicler` binary on a virtual clock.

## Plan

1. **Measure, do not guess.** Run the browser step once with Playwright's JSON reporter and per-test timing, and record:
   - the slowest 20 tests and the slowest 5 spec files;
   - the split between server launch, page load and wait time, fixture setup, and the test body;
   - how long the binary build and the fixture copy take before the first test;
   - memory use and CPU use per worker, and whether the machine is CPU-bound or waiting on the virtual clock.
   - Write the raw numbers to `~/.local/share/chronicler-evidence/go-port/` (per the map's evidence rule) and a summary to `work/wayfinder-maps/go-port/assets/browser-speed-research.md`.
2. **Find the main costs** from the data, not from list of ideas. Check at least:
   - per-test server start and text-check warm-up (`tests/browser/support/engine.ts`, `internal/bootstrap/bootstrap.go`);
   - the support-server or fixture copy per test (`data/` symlink, `tmp/` directories);
   - the virtual clock: whether tests sit idle waiting until a timeout, and whether a shorter or shared advance would cut wall time;
   - worker count and machine limit (2 versus 3 workers, memory caps, slot);
   - whether some specs can share one page or one server without losing isolation;
   - Playwright report/screenshot/trace settings and launch flags.
3. **Write ranked proposals** in the report. For each: the measured cost it targets, the expected saving in seconds, the risk to flakiness and isolation, the files it would touch, and whether it fits one build ticket. Name the one you would do first and why. Mark guessed savings as guessed.
4. **Hand back to the coordinator.** The coordinator shows the report to the owner, who decides whether a build ticket runs before the switch (with ticket 28 and ticket 19 then waiting for it) or after.

## Not in scope

- Do not change Go code, tests, `scripts/gate.sh`, `tests/browser/run.py` or the Playwright configuration in this ticket.
- Do not drop or skip any of the 219 browser tests or any of the `843 / 843` spec scenarios.
- Do not revisit `go test -race` or trace validation time (decision on trace validation is in ticket 25).

## Answer

- **Baseline [K]:** 179.6 s wall (`run.py`, 219/219 passed; Playwright 177.97 s; ticket baseline 172 s). Machine: 3-core cgroup quota, 8 GiB cap, shared with other agents.
- **Report:** [browser-speed-research.md](../assets/browser-speed-research.md) with raw evidence under `~/.local/share/chronicler-evidence/go-port/`.
- **Main costs [K]:** fixed per-test overhead 100.8 s test-time sum (~50.4 s wall), 21.7 s worker imbalance (`fullyParallel: false` splits whole spec files), test bodies and waits 218.6 s sum (~109 s wall).
- **Proposals:** (1) `fullyParallel: true` (~10-11 s wall, one line); (2) collapse the two waits in `openDashboard` (~8 s wall, probe 22/22 passed); (3) stop loading and hashing the 41 MB of shipped images in `LoadShipped` (~5 s wall in the browser step, ~45 ms per user launch, ~40 MiB RSS; the SQLite store drops `Shipped.Images` and no production code reads it); (4) shorten or make deterministic the mock delays in two `rewrite.spec.ts` tests (11.8 s poll wait; optional); do not raise the worker count.
- **Next:** [ticket 35](35-build-cut-browser-step-time.md) does proposals 1-3 before the catch-up. Ideal fix: the same as recommended — keep per-test isolation, balance both workers, collapse the redundant initial wait, delete the unused shipped-image read.

## Done when

1. `work/wayfinder-maps/go-port/assets/browser-speed-research.md` holds the measured breakdown, the slowest tests, the ranked proposals with expected savings and risks, and a clear recommendation.
2. The report is committed and pushed to Rust `main`, and the owner has the recommendation to decide before or after the switch.
