# First Go slice: measurement and viability

chronicler-engine-go at commit `b986235`, measured on 2026-12-19 for [ticket 03](../issues/03-prototype-build-the-first-go-slice-and-measure-it.md).

Host `minipc`, Go 1.27.5. Script, raw data and the per-package table: [first-slice-measure/](first-slice-measure/) (`quick_check.py` is ticket 01's script plus a `chronicler-go` entry; `cg-load1.json` and `cg-load3.json` are the raw runs; `packages.md` is the per-package table).

## Protocol
3 worktrees `/tmp/research/chronicler-go-wt{1,2,3}` at HEAD, warmed once untimed (go vet + go test). 4 edits x 3 runs x (1 copy | 3 copies at once).
Each edit: unique marker, restored byte for byte, `git diff --exit-code` clean. Warm cache, no -count=1.
- domain-type: `internal/domain/world/world.go`; targeted `go test ./internal/domain/world`
- http-handler: `internal/adapters/http/server/images.go`; targeted `go test ./internal/adapters/http/server`
- template-view: `internal/adapters/http/render/templates/sidebar.html` (HTML comment inserted in the embedded template; go:embed makes `render` rebuild); targeted `go test ./internal/adapters/http/render`
- shared-type: `internal/domain/ident/ident.go`; targeted `go test ./internal/domain/ident ./internal/domain/story` (ident has NO test files, so `go test ./internal/domain/ident` alone builds nothing; story is its largest dependent with tests)
- all = `go vet ./... && go test ./...` (one timed command).
Marker: `var quickCheckSink string` + `func init() { quickCheckSink = "<marker>" }`. A plain exported `var X = "marker"` was dead-code-eliminated by the linker: the test binary stayed identical and `go test` answered `(cached)` (first 1-copy batch, kept as `invalid-cg-load1-var-marker-served-cached.json`, not used). The init-written sink stays in the binary; no targeted log of the valid batches contains `(cached)`.
Before each batch: both slots free, rustc count 0.

## Results (seconds, wall of the whole command)

## 1 copy/copies (n per kind = 3)
| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type | 3 | 0.30 | 0.30 | 6.96 | 9.31 |
| http-handler | 3 | 0.95 | 0.98 | 3.81 | 4.86 |
| template-view | 3 | 0.52 | 0.60 | 4.51 | 4.65 |
| shared-type | 3 | 0.38 | 0.39 | 7.77 | 9.91 |
| **overall** | 12 | 0.45 (p90 0.95) | 0.98 | 5.88 (p90 9.31) | 9.91 |

Memory: idle anon 1.356 GiB, peak anon 1.514 GiB, anon growth 0.158 GiB; memory.current idle 7.828, peak 7.999, delta 0.171 GiB. Load before 2.23, max during 4.24; rustc max 0; wall 81 s; errors 0, retries 0

## 3 copy/copies (n per kind = 9)
| kind | n | targeted median | targeted max | all median | all max |
|---|--:|--:|--:|--:|--:|
| domain-type | 9 | 1.15 | 2.01 | 21.56 | 29.18 |
| http-handler | 9 | 3.44 | 4.90 | 12.42 | 14.62 |
| template-view | 9 | 1.76 | 2.81 | 14.17 | 14.89 |
| shared-type | 9 | 1.40 | 1.76 | 24.84 | 32.39 |
| **overall** | 36 | 1.42 (p90 3.61) | 4.90 | 17.20 (p90 29.03) | 32.39 |

Memory: idle anon 1.358 GiB, peak anon 1.781 GiB, anon growth 0.424 GiB; memory.current idle 7.808, peak 8.000, delta 0.192 GiB. Load before 3.45, max during 11.91; rustc max 0; wall 254 s; errors 0, retries 0

## Pass numbers (3 agents at once = the 3-copy batch)
| Pass number | Measured | Verdict |
|---|---|---|
| targeted median <= 5 s | 1.42 s (1 copy: 0.45 s); worst kind http-handler 3.44 s | PASS |
| targeted p90 <= 15 s | 3.61 s (1 copy: 0.95 s); max 4.90 s | PASS |
| all-except-browser median <= 30 s | 17.20 s (1 copy: 5.88 s); p90 29.03 s, max 32.39 s | PASS on the median; p90 is within 1 s of the bound and the max (shared-type, 32.4 s) is over it |
| peak memory of 3 agents <= 6 GiB | anon growth 0.42 GiB (peak anon 1.78 GiB absolute); memory.current delta 0.19 GiB (capped by the 8 GiB cgroup, page cache) | PASS |

## Per-package lines and test time
See [packages.md](first-slice-measure/packages.md). Total Go: 9,836 "production" lines (of which 1,760 are `internal/testkit/*`, counted as production because they are not `_test.go`; real production 8,076) and 6,969 test lines; 124 template lines. `go test -json -count=1 ./...`: 5.8 s wall, sum of package times 1.26 s.
Slowest by test time (all of it is under 0.12 s): bootstrap 0.116 (SQLite), guardrails 0.109 (reads the repo), scenarios/dashboard 0.094, scenarios/failure_display 0.092, adapters/storage/stories 0.092. Largest prod packages: guardrails 1,024, testkit/harness 883, application/prompt 518, application/views 511, http/server 438.

## Viability
- Windows build `GOOS=windows GOARCH=amd64 go build ./cmd/chronicler`: succeeds (no CGO), 23.4 MB (23,439,872 B); about 38 s uncached. `strings` finds `<title>Chronicler Engine`, `htmx` and `data-status="idle"` inside: index.html, assets and templates are embedded. Not run on Windows.
- Linux binary 23.3 MB, started from `/tmp/viab/` with only a copy of `data/` (41 MB, settings patched to the Mock provider; no call made; no .env present), `-addr 127.0.0.1:19443`, fresh `-db`: first 200 on `/changes` after 0.034 s (includes seeding the catalogue and creating the first Game); VmRSS after 5 s idle 22.3 MB (VmHWM the same); `/` returned 200, 17,565 B; SIGTERM exit 0.
- Cold build, empty GOCACHE (module cache warm): `go build ./cmd/chronicler` about 44 s (taken from two `date`/uptime stamps, 05:32:39 -> 05:33:23; cache 173 MB); `go vet ./... && go test ./...` 69.5 s (vet 51.8 s + test 17.7 s; cache 206 MB). Folders deleted.

## What makes a number doubtful
- Host not quiet during the later steps: load average was 3.4 at the start of the 3-copy batch (my own 1-copy batch just before) and 4-7 during the line-count, viability and cold-build steps (other agents' processes, no rustc); the 3-copy batch itself reached load 11.9. The 1-copy numbers ran at load 2.2-4.2. Both slots were free and rustc was 0 at each batch start and end. The cold-build times are probably a little high.
- Only 3 runs per kind (n=3 at 1 copy, n=9 at 3 copies), so p90 is the 2nd-largest of 12 / 4th-largest of 36 values.
- Targeted times are short because only the edited package recompiles and the test binary is tiny; the slice is 8 k production lines. Ticket 01's PocketBase package was 22 k lines in ONE package; this repo's largest package is 1,024 lines, so the numbers show the package-size design works, not that a grown codebase will stay here.
- The shared-type targeted command is a choice (ident has no tests). `go test ./internal/domain/ident` alone takes ~0.1 s and tests nothing.
- The marker is an init-written sink, not a different kind of edit than ticket 01's `var` (which the linker removed here). Edits touch no behaviour, so the tests all pass; a real edit that breaks a test costs the same compile.
- `all` after the shared-type or domain-type edit is the slowest (7.8 / 7.0 s at 1 copy, 24.8 / 21.6 s at 3 copies) because every package that imports `ident` or `world` rebuilds, relinks its test binary and re-runs; most of the time is linking test binaries (the SQLite driver is linked into several), not test execution (1.26 s total).
- The 3-copy memory is anon growth; `memory.current` sits at the 8 GiB container limit with page cache, as in ticket 01 (idle 7.8 GiB).
- Browser tests (10, 15.4 s with the slot) are not in `all` and not in these numbers.
