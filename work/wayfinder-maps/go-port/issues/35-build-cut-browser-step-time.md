# Build: cut browser test step time (worker balance, dashboard wait, shipped images)

Type: build
Status: open
Blocked by: 21, 32

## Question

Can we cut the ~172-180 s browser step by about 24 s without changing any test's assertions or isolation: balance the two workers, collapse the redundant dashboard wait, and stop reading the 41 MB of shipped images at engine startup?

## Context

- **Input:** [browser-speed-research.md](../assets/browser-speed-research.md) (ticket 32), measured at Go `dfdd654`. The owner asked for the speed ticket and approved the research; proposals 1-3 are low risk and all keep per-test isolation. Proposal 4 (shorten/deterministic mock delays) is optional and not required here.
- **Repos and baseline [K]:** Go repo at `/workspace/chronicler-engine-go` at `dfdd654` (or later Go `main`); Rust archive/tracker at `/workspace/chronicler-engine`. Go toolchain at `~/.local/go/bin`. Work in a linked Go worktree and merge to Go `main` + push when done.
- **Public-repo hygiene rule [K]:** every branch name, commit message, comment, doc and test name must pass `./scripts/public_check.sh` (0 findings). Never write Rust ticket numbers, `ticket`, `issue <n>`, `wayfinder`, `language-port`, `work/`, `/workspace` or `/home/` in the Go repo.
- **Measured costs [K]:**
  1. **Worker imbalance 21.7 s:** `tests/browser/playwright.config.ts` has `fullyParallel: false`, so whole spec files split 9/11 across the 2 workers (worker 0 busy 173.7 s, worker 1 152.0 s). Expected ~10-11 s wall saving [I].
  2. **Dashboard wait 62.1 s sum:** `tests/browser/support/fixtures.ts` `openDashboard` does `page.goto`, then `waitForScreen` (19.8 s sum), then `expect(#status-display).toHaveText("Ready")` (17.2 s sum), two sequential waits for the same screen morph. The probe with one Ready `expect` passed 22/22 `screen_more` tests and cut `openDashboard` mean from 238 to 135 ms. Expected ~8 s wall saving [I].
  3. **Shipped images read at every engine launch:** `datafiles.LoadShipped` takes 45-59 ms with `data/images/` and 2.7-3.1 ms without; `loadImages` walks 44 files, reads 41 MB and SHA-256s every file on every launch; `sqlite.cloneShipped` drops `Shipped.Images` and no production code reads it (only the field, the loader and `datafiles_test.go`). ~46 ms per launch = ~10.1 s test-time sum, ~5 s wall at 2 workers, ~40 MiB RSS, and ~45 ms off every user server start. Expected ~5 s wall saving [I].

## Plan

1. **Proposal 1: `fullyParallel: true` in `tests/browser/playwright.config.ts`.** Check no spec has `beforeAll`/order dependencies across tests; then run the full browser step twice cleanly and compare wall time and worker balance. Confirm 219/219 and no new flakes.
2. **Proposal 2: collapse the two waits in `openDashboard` (`tests/browser/support/fixtures.ts`).** Keep one `expect(#status-display).toHaveText("Ready")`; keep `waitForScreen` for direct callers and for anything that still needs `data-revision` before Ready; if a test relies on `data-revision` being set when `openDashboard` returns, make the single wait also assert the revision or keep the order for that caller. Run the full browser step; prove `data-revision` is not read before Ready.
3. **Proposal 3: stop loading and hashing shipped images at startup (`internal/adapters/datafiles/shipped.go`, `ports.Store` if needed, `datafiles_test.go`).** Check every reader of `Shipped.Images` first (the audit found none in production; `sqlite.cloneShipped` drops it). If it is dead, remove the field and its load; if something still needs it (for example an export path), cache image metadata or add a startup option instead of reading 41 MB every time. Keep `data/` untouched. Update the tests and measure `bootstrap.Build` before and after.
4. **Verify with the full gate** (`./scripts/gate.sh`, which holds the gate slot), then `./scripts/public_check.sh` (0 findings). Record before/after browser-step time, total gate time, and `LoadShipped` timing in the Answer.
5. **Merge to Go `main` and push.**

## Not in scope

- Do not raise the browser worker count (3 workers flaked and peaked over the memory target; the container has a shared 3-core quota and 8 GiB cap).
- Do not share an engine or page across tests, and do not drop or skip any of the 219 browser tests or 843 scenarios.
- Do not edit `data/`, `imageFiles`, or any Rust-owned shared file.
- Do not do proposal 4 (mock delay changes) in this ticket; it is a separate decision if more speed is needed.

## Failure modes

- **A parallel-only ordering bug:** a spec that relied on another test's side effect would flake under `fullyParallel`. Two clean full runs, plus checking for `test.describe.configure` and shared temp paths, prove it.
- **Dropping `waitForScreen` too eagerly:** a test that reads `data-revision` or another screen attribute before Ready could fail intermittently. Assert the attribute in the wait or keep the explicit call where it is needed.
- **Removing `Shipped.Images` while a path uses it:** grep the whole Go module, including export and template code, before removing the field; the gate's contract and DOM parity tests are the backstop.
- **Timing measurements on a loaded machine:** other agents share the 3 cores; take the baseline and after numbers under the same conditions and note load in the Answer.

## Done when

1. `fullyParallel: true`, the collapsed `openDashboard` wait, and the removed or cached shipped-image load are in the code and tests, with before/after measurements in the Answer.
2. `./scripts/gate.sh` passes green (`843 / 843` scenarios, all TLA+ traces, all rapid suites, 219/219 Playwright with 0 retries) and `./scripts/public_check.sh` reports 0 findings.
3. Changes are merged to Go `main` and pushed, and the Answer records the commit SHA, the before/after browser-step and gate times, and the `LoadShipped` timing.
