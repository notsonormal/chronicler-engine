# Task: profile and cut the Go steps

Type: task
Status: resolved
Blocked by: 01

## Question

Which parts of the Go steps of the gate cost the most, and which can be cut with the same coverage?

## Context

- Read the map's [Notes](../map.md#notes) first. The Go steps, in order: the drift check, the public check, `gofmt` and `go vet`, `golangci-lint`, `go test -race ./...`, the rapid suites, the diagram check, and trace validation when a traced package changed (`scripts/gate.sh`). They took about 91–115 s warm with no browser at Go `346d68d` [K].
- Ideas to measure, each on its own: `go vet` runs again although `.golangci.yml` enables `govet` [K, Go `346d68d`] (check that the two run the same analyzers before you drop one); the drift check compiling the guardrails test binary a second time; `go test -ldflags=-w` (no debug info) to cut link time; the rapid suites rebuilding test binaries; `golangci-lint` cache use; `GOFLAGS` and `-p`; the slowest test binaries from the breakdown of [ticket 01](01-task-build-the-benchmark-and-measure-the-baseline.md).
- Measure with the scenario "full gate after a small edit" of ticket 01, not only a gate with no change.
- Coverage trades (`-race` on fewer packages, lint on changed packages only) are for a later ticket. List them with their measured cost, but do not keep them here.

## Done when

The experiment branch is pushed, and the Answer follows the map's Answer rules, with a row per idea and the list of coverage trades and their cost.

## Answer

Label: **same coverage**. Verdict: keep branch `speed/go-steps`, tip `24b30c5`, based on `speed/integration` `365572a` (pushed, not merged).

**Total [K]** (`gate_bench.py --scenario go`, base and tip alternating, 3 rounds, all passed, `final/runs.jsonl`):

| | base `365572a` | tip `24b30c5` |
|---|---|---|
| Wall, median (min–max) | 188.6 s (185.9–200.2) | **135.1 s** (134.8–135.9), −53 s |
| CPU-seconds | 276.4 (276.1–279.4) | **227.5** (226.8–229.6), −49 |
| `go test -race` step | 111.5 s | 69.7 s |
| Rapid suites step | 35.5 s | 22.2 s |
| `golangci-lint` step | 30.6 s (20.0–32.7) | 37.1 s (36.7–37.9) |
| `gofmt` (+ `go vet` at base) | 9.7 s | 0.7 s |
| Peak memory of the gate's processes | 1.7 GB (1.5–1.7) | 2.9 GB (2.4–2.9), highest seen 3.5 GB |

**Coordinator, 2026-12-22:** other processes used more CPU during the base runs (1.45–1.56 CPUs) than during the tip runs (1.16–1.29), so −53 s is too high. At equal load the saving is 39.9 s of wall time (standard error 11.0) and 47.3 CPU-seconds (standard error 4.3) [K, `gate_bench.py report` at `1c9ac14`].

The machine was loaded (other processes used 160–310 CPU-seconds per run), so these are above ticket 01's 111.5 s and 258.7. Compare only the two columns. The saving on a quiet machine is not measured.

**Ideas.** "Gate" rows are 3 rounds of the go scenario, each commit against the one before. Other rows time the named part alone, which resolves small savings better. CPU is in CPU-seconds.

| Idea (commit) | Measured on | Wall before → after | CPU before → after | Verdict |
|---|---|---|---|---|
| Public check: one `cp` for all files, not one per file (`4041351`) | the script, 4 runs | 7.1 (5.0–8.3) → 4.3 (3.8–5.0) | 5.8 (5.1–6.0) → 4.0 (3.9–4.1) | **Keep.** 2.8 s of the rest is `gitleaks`. |
| Drop `go vet` (`a763ef5`) | vet then lint, against lint alone, after an edit | 40.0 (39.8–51.8) → 37.9 (36.9–38.9) | 77 (68–79) → 62 (62–62) | **Keep.** `go vet` filled the cache for lint, so the saving is less than the vet time. |
| `go test -vet=off` (`f912360`) | compile and link of all tests, 2 rounds | 27–40 → 25 | 66–82 → 60 | **Keep.** |
| `-gcflags=all=-dwarf=false` on race runs (`177704f`) | same, 5 paired rounds | paired median −2 (−9 to +1) | paired median −6 (−9 to +5) | **Keep.** The gate rounds agree: CPU −5, −25, −14. |
| Rapid suites inside the race run (`1e670b0`, reverted by `c5bc672`) | gate, after a Go edit | 157 (114–187) → 164 (121–196) | 258 (240–288) → 255 (240–285) | **Drop.** With no Go change, the test and rapid steps went from 35 to 63 CPU-s and from 18–29 s to 34–37 s. Two packages ran in full again. |
| Guardrails: parse each file once, skip lines without a digit (`495a384`) | the race test binary, 4 runs | 9.2 (7.2–10.4) → 4.1 (3.8–5.3) | 11.5 (11.1–11.6) → 5.6 (5.3–6.0) | **Keep.** |
| `GOGC=400` for the Go tools (`2ca8b12`) | gate | 177 (110–180) → 154 (152–181) | 254 (229–275) → 234 (226–257) | **Keep.** Per round CPU −19, −4, −20. Costs memory: 1.6 → 3.2 GB peak. The browser step keeps the default. |
| `go test -p` above the 3-CPU default (`ee4aafd`) | gate, with `-p 6` | 164.8 (160.9–173.6) → 142.7 (134.0–151.7) | 225 (224–245) → 228 (223–244) | **Keep.** Per round wall −31, −31, −9. The branch writes 2 × `nproc` (8 here), which the total above measures. |
| `go test -ldflags=-w` | action graph | – | – | **Drop.** `go test` already links with `-s -w` [K]. |
| Drift check, and proposal P2 (guardrails first, no drift step) | each alone | 0.2–0.3 → 0.5–0.6 | 0.3 → 0.9–1.0 | **Drop for speed.** P2 costs a little more and only reports a guardrail failure earlier. |
| `golangci-lint` cache | gate logs | – | – | **Nothing to change.** 1–4 s with no Go change, 27–39 s after an edit in a root package. |
| `-gcflags=-l` for the `internal/scenarios` tests | 3 rounds | not clear | 71, 62, 73 → 62, 69, 69 | **Drop.** |
| `TMPDIR=/dev/shm` for the SQLite tests | the binary | 16.0–19.7 → 16.1 | 18.4–19.9 → 18.7 | **Drop.** |

Docs and the profiler follow the flags (`ac6ac35`, `44c2375`, `24b30c5`).

**Where the three large costs go [K]** (pprof, compile `-bench`, base `97a5683`).
- `internal/scenarios` compile: about 80 % is the compiler back end on 2,424 functions (29k lines in one test package) with race instrumentation.
- SQLite adapter run: `checkptr` (which `-race` turns on) is 34 % of CPU samples, inside `modernc.org/sqlite`. Migrating a new database in each test is about 30 %. A migrated template file was not tried: `OpenSQLite` seeds default settings only on a new database, so the tests would take another code path [K].
- `internal/guardrails`: repeated parsing of the same files, fixed above.

**Coverage trades** (not on the branch). Each was measured on top of the kept flags, after a small edit, in 2 runs (`trades.sh`).

| Trade | Saves wall | Saves CPU | What it loses |
|---|---|---|---|
| `go test` without `-race` at all (upper bound for "`-race` on fewer packages") | 30–42 s of 66–71 | 61–74 of 128 | every data race |
| Lint only the changed package (measured on `domain/ident`) | about 36 s of 37 | about 53 of 54 | findings in the packages that depend on the change |
| `-rapid.checks=25`, not 100 | 16 s of 24 | 23 of 33 | three quarters of the random cases |
| `checkptr=0` for `modernc.org` | 1–5 s | 11–15 | pointer checks inside the SQLite library |
| Guardrails without `-race` | 3–6 s of 4–6 | 4.4–5.7 | races in the guardrail tests themselves |
| `GORACE=atexit_sleep_ms=0` | none at `-p 8` | none | races reported in the last second. Not worth it. |

**Why no check is lost.**
- Public check: the old and new snapshot hold the same 810 files (`diff -r`), and `gitleaks` runs unchanged [K].
- `go vet`: 17 planted findings from 14 analyzers were reported by `go vet` and by lint. The 35 analyzers that lint enables are `go vet`'s list without `loopclosure` (it reports nothing at this Go version) and with `inline` [K]. Lint skipped generated files, so that exclusion is now off, and a `//nolint` must name its linter. One difference stays: `//nolint:govet` with a reason can now silence a finding that `go vet` would report. None exists.
- `-vet=off`: the vet subset of `go test` is inside the analyzers above [K].
- DWARF: a planted race report and a panic trace are the same with and without it, and no package reads DWARF [K].
- Guardrails: planted violations still fail the hygiene, struct-tag and spec-reference tests. The reference pattern needs a digit [K].
- `GOGC` and `-p`: no flag changes which tests or analyzers run. No code tests the garbage collector [I, search]. More packages at once could expose a timing flake. The 10 gate runs with a higher `-p` had none [K].
- The rapid merge and its revert: the same 1,568 tests passed before and with the merge [K]. The revert restores the old steps.

**Runs on the tip [K].** `./scripts/gate.sh` passed (323 s, 219 browser tests). `dashboard_part2.spec.ts:65` did not fail. It skipped trace validation, so `CHRONICLER_FORCE_TRACES=1 ./scripts/gate.sh --no-browser` also ran and passed. `public_check.sh`: no finding.

Raw data: `~/.local/share/chronicler-evidence/go-gate-speed/go-steps/` (`chain/` per commit, `pbench/` for `-p`, `final/` for the total).
