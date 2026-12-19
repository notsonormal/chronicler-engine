# Quick outside check: Go and TypeScript projects on `minipc`

Measured on `minipc` (`ai-dev` container, 3-CPU quota, 8 GiB) on 2026-12-18/19.
Each number is **known** (measured in this run, or read directly from a recorded file) unless
marked **inferred** or **guessed**. Wall times are seconds. Memory is GiB (1024³ bytes).
Raw JSON batches and logs are under `/tmp/qc/` on `minipc`; `quick_check.py` re-creates them.

## Tool versions (known)

| Tool | Version | Install |
|---|---|---|
| Go | `go1.27.5 linux/amd64` | official tarball into `~/.local/go`; sha256 checked against `https://go.dev/dl/?mode=json` read 2026-12-18 |
| Node | `v24.23.0` | already installed at `/usr/local/bin/node` |
| npm | `11.21.3` | already installed |
| corepack | `0.36.0` | already installed |
| pnpm | `11.28.9` | `corepack enable --install-directory ~/.local/bin pnpm`, resolving Karakeep's `packageManager: pnpm@11.28.9` |
| TypeScript (Karakeep) | `7.0.2` | installed by Karakeep's lockfile (`^7.0.2`); the project already uses TypeScript 7, so the separate TypeScript 7 timing in step 5 is not applicable |
| Git / Python | `2.47.3` / `3.13.5` | already installed |

Go was installed with:

```bash
mkdir -p ~/.local/src && cd ~/.local/src
curl -fL --retry 3 -o go1.27.5.linux-amd64.tar.gz https://go.dev/dl/go1.27.5.linux-amd64.tar.gz
echo "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91  go1.27.5.linux-amd64.tar.gz" | sha256sum -c -
tar -C ~/.local -xzf go1.27.5.linux-amd64.tar.gz
corepack enable --install-directory ~/.local/bin pnpm
cd /tmp/research/karakeep && pnpm --version   # 11.28.9
```

`PATH` was set per command (`~/.local/go/bin`, `~/.local/bin`); no shell rc file was edited.
The same commands are in `assets/quick-check/install_tools.sh`. No `sudo`, no Bun.

## Projects and scope (known)

| Project | URL | Commit | Production / test lines | Measured scope |
|---|---|---|---|---|
| PocketBase | https://github.com/pocketbase/pocketbase | `7f2773ec234b62d0b80ca47c508397cb3d0da3ea` (2026-10-26) | 59,415 prod / 69,693 test Go lines (from `assets/comparable-codebases.md`, same commit) | Whole module; `go test ./...` and matching package tests |
| Karakeep | https://github.com/karakeep-app/karakeep | `27bf814dad41e572550b4d0deb9aaaab37f6d0d6` (2026-12-14) | 151,433 prod / 43,107 test TS lines whole repo (from `assets/comparable-codebases.md`, same commit); `@karakeep/trpc` 33,958 lines (from local count) | Server-side `@karakeep/trpc` and its workspace dependencies `@karakeep/db`, `@karakeep/shared`, `@karakeep/shared-server`, `@karakeep/plugins`; Next.js `apps/web` client build, mobile app and e2e left out |

Three copies exist for each project: the clone in `/tmp/research/<name>/` and two worktrees
`/tmp/research/<name>-wt1/`, `/tmp/research/<name>-wt2/` at the same commit. Dependencies were
downloaded and tests run once untimed in every copy; all passed before measurement. All dependencies
were installed with `pnpm install` (Karakeep; `PUPPETEER_SKIP_DOWNLOAD=true`,
`PLAYWRIGHT_SKIP_BROWSER_DOWNLOAD=true`), and each copy had its own `node_modules`. Go's module and
build caches were warm and were not cleared between batches.

## The four edits (known)

Every edit is one line, compiles, and gets a unique marker text per copy, per run and per attempt
(`qc-<batch>-c<copy>-r<run>-a<attempt>-...`), so no compile or test result can be reused across runs
or copies. After each timed pair the file is restored byte for byte and checked with
`git diff --exit-code`.

### PocketBase (`7f2773e`)

| Kind | File | Change |
|---|---|---|
| small domain type | `core/field_text.go` | append `var QuickCheckDomainMarker = "<marker>"` (the `TextField` domain type file) |
| HTTP handler | `apis/settings.go` | append `var QuickCheckHandlerMarker = "<marker>"` |
| template / view | `mails/templates/layout.go` | insert `<!-- <marker> -->` after `<head>` in the embedded HTML mail layout (PocketBase has no server-rendered app pages; its only templates are mail templates) |
| type most packages use | `tools/types/types.go` | append `var QuickCheckSharedTypeMarker = "<marker>"` (package imported by 103 files) |

PocketBase targeted commands: `go test ./core`, `go test ./apis`, `go test ./mails`,
`go test ./tools/types`; all-tests: `go test ./...`. No `-count=1`.

*Deviation note (Go edit form):* an unused `const` (even exported) was stripped from the compiled
archive and `go test` answered `(cached)` for different unique constant values in a probe, so the
unique text did not force a new test run. Package-level `var` markers change the compiled package
and force the intended cache miss. This keeps the ticket's uniqueness rule; it does not change the
project's code or tests beyond the one-line marker.

### Karakeep (`27bf814`)

| Kind | File | Change |
|---|---|---|
| small domain type | `packages/trpc/models/tags.ts` | append `export const quickCheckDomainMarker = "<marker>";` (`Tag` model) |
| HTTP handler | `packages/trpc/routers/tags.ts` | append `export const quickCheckHandlerMarker = "<marker>";` (tRPC tags router handlers) |
| template / view | `packages/trpc/email.ts` | insert `<!-- <marker> -->` in the `buildProblemReportEmail` inline HTML template (Karakeep's SSR pages are in the Next.js `apps/web` app, left out of scope; this is its server-side HTML mail template) |
| type most packages use | `packages/shared/types/bookmarks.ts` | append `export const quickCheckSharedTypeMarker = "<marker>";` (`ZBookmark` / `BookmarkTypes`) |

Karakeep targeted commands (edited package's type check, then its matching test file):

- domain-type and http-handler: `pnpm --filter @karakeep/trpc typecheck` then
  `pnpm --filter @karakeep/trpc exec vitest run routers/tags.test.ts`;
- template-view: `pnpm --filter @karakeep/trpc typecheck` then
  `pnpm --filter @karakeep/trpc exec vitest run routers/problemReports.test.ts`;
- shared-type: `pnpm --filter @karakeep/shared typecheck` then
  `pnpm --filter @karakeep/shared exec vitest run import-export/exporters.test.ts`.

Karakeep all-tests command (run sequentially inside one timed command): `tsc --noEmit` through
`pnpm --filter <pkg> typecheck` for `@karakeep/trpc`, `@karakeep/db`, `@karakeep/shared`,
`@karakeep/shared-server`, `@karakeep/plugins`, then `pnpm --filter <pkg> exec vitest run` for
`@karakeep/trpc`, `@karakeep/shared`, `@karakeep/shared-server`.

*Deviation notes (Karakeep scope):* `@karakeep/db` has no test script. `@karakeep/plugins` tests
were not run: its Vitest global setup fails offline with exit status 127 (missing external
service/CLI), and Karakeep's own CI skips plugins tests (“The plugins tests aren't run”). Its type
check is still included. TypeScript 7 is already the installed version, so there is no TS 5/6 vs 7
comparison.

## Results (known)

Each table row is kind × command × load. `n` is the number of successful timed runs: 5 per kind per
copy (so n=5 at 1 copy, n=15 across 3 copies; Karakeep was cut to 2 runs per kind, n=2). Median and
maximum are wall seconds of the whole command (targeted = type check + matching test file in TS).
Peak memory columns repeat the batch value for that load. `mem Δ` is peak minus idle
`/sys/fs/cgroup/memory.current`; `anon Δ` is peak minus idle `anon` in `memory.stat`.

### PocketBase

| Edit kind | Command | Load (copies) | n | Median (s) | Max (s) | mem Δ (GiB) | anon Δ (GiB) |
|---|---|---:|---:|---:|---:|---:|---:|
| domain-type | targeted | 1 | 5 | 31.44 | 33.60 | 1.295 | see memory note¹ |
| domain-type | all | 1 | 5 | 30.01 | 31.22 | 1.295 | see memory note¹ |
| http-handler | targeted | 1 | 5 | 10.12 | 36.86 | 1.295 | see memory note¹ |
| http-handler | all | 1 | 5 | 31.04 | 49.59 | 1.295 | see memory note¹ |
| template-view | targeted | 1 | 5 | 4.93 | 5.33 | 1.295 | see memory note¹ |
| template-view | all | 1 | 5 | 55.98 | 57.37 | 1.295 | see memory note¹ |
| shared-type | targeted | 1 | 5 | 0.50 | 0.55 | 1.295 | see memory note¹ |
| shared-type | all | 1 | 5 | 52.17 | 91.69 | 1.295 | see memory note¹ |
| domain-type | targeted | 3 | 15 | 81.45 | 99.64 | 0.514 | 1.470 |
| domain-type | all | 3 | 15 | 72.81 | 91.69 | 0.514 | 1.470 |
| http-handler | targeted | 3 | 15 | 34.91 | 45.30 | 0.514 | 1.470 |
| http-handler | all | 3 | 15 | 93.46 | 122.14 | 0.514 | 1.470 |
| template-view | targeted | 3 | 15 | 14.96 | 21.84 | 0.514 | 1.470 |
| template-view | all | 3 | 15 | 164.80 | 181.83 | 0.514 | 1.470 |
| shared-type | targeted | 3 | 15 | 2.20 | 3.01 | 0.514 | 1.470 |
| shared-type | all | 3 | 15 | 141.21 | 172.77 | 0.514 | 1.470 |

Overall across kinds (known): 1 copy targeted median 7.68 s, max 36.86 s; all median 50.41 s,
max 91.69 s. 3 copies targeted median 21.62 s, p90 83.55 s, max 99.64 s; all median 106.46 s,
p90 168.81 s, max 181.83 s.

Batch memory facts (known): 1-copy idle `memory.current` 6.705 GiB, peak 8.000 GiB (the 8 GiB
cgroup maximum), Δ 1.295 GiB. 3-copy idle 7.486 GiB, peak 8.000 GiB (cgroup maximum), Δ 0.514 GiB;
`anon` idle 1.332 GiB, peak 2.802 GiB, Δ 1.470 GiB.

¹ The 1-copy PocketBase batch was run before `memory.stat` anon sampling was added. Per the
coordinator's instruction it was not rerun; use the 3-copy batch's anon figure (peak anon
2.802 GiB, anon growth 1.470 GiB) as the anon reading for PocketBase. The `memory.current` peak hit
the 8 GiB cgroup maximum in every batch, so `mem Δ` is limited by page-cache reclaim and is not a
clean working-set number (the anon growth is the better process-memory reading).

### Karakeep

| Edit kind | Command | Load (copies) | n | Median (s) | Max (s) | mem Δ (GiB) | anon Δ (GiB) |
|---|---|---:|---:|---:|---:|---:|---:|
| domain-type | targeted | 1 | 2 | 15.19 | 15.70 | 1.073 | 1.291 |
| domain-type | all | 1 | 2 | 87.71 | 87.73 | 1.073 | 1.291 |
| http-handler | targeted | 1 | 2 | 13.99 | 14.03 | 1.073 | 1.291 |
| http-handler | all | 1 | 2 | 85.27 | 85.63 | 1.073 | 1.291 |
| template-view | targeted | 1 | 2 | 12.56 | 12.95 | 1.073 | 1.291 |
| template-view | all | 1 | 2 | 84.12 | 84.35 | 1.073 | 1.291 |
| shared-type | targeted | 1 | 2 | 3.94 | 4.02 | 1.073 | 1.291 |
| shared-type | all | 1 | 2 | 92.23 | 92.45 | 1.073 | 1.291 |

Overall across kinds (known): 1 copy targeted median 13.45 s, max 15.70 s, p90 14.69 s; all median
86.66 s, p90 92.00 s, max 92.45 s. Batch memory (known): idle `memory.current` 6.927 GiB, peak
8.000 GiB (cgroup maximum), Δ 1.073 GiB; `anon` idle 1.535 GiB, peak 2.825 GiB, Δ 1.291 GiB.
No 3-copy Karakeep batch was run (see deviations), so only 1-copy memory is known.

## Pass or fail against the map's pass numbers

The map's pass numbers apply to 3 agents at once. Readings here are **known** from the 3-copy batch
where one ran; marked **inferred** where only 1 copy ran.

| Pass number | PocketBase, 3 copies | Karakeep, 1 copy only (3-copy cut) |
|---|---|---|
| One targeted test after an edit: median ≤ 5 s | **FAIL**, median 21.62 s overall (shared-type 2.20 s passes; template-view 14.96 s, http-handler 34.91 s, domain-type 81.45 s fail) | **FAIL at 1 copy**, median 13.45 s overall (even the fastest kind, shared-type 3.94 s, is the only one under 5 s; domain-type 15.19 s, http-handler 13.99 s, template-view 12.56 s fail). 3-copy value not measured. |
| One targeted test after an edit: p90 ≤ 15 s | **FAIL**, p90 83.55 s overall | **FAIL at 1 copy**, p90 14.69 s (two runs per kind, nearest-rank; max 15.70 s). 3-copy value not measured. |
| All tests except browser after an edit: median ≤ 30 s | **FAIL**, median 106.46 s overall; even the fastest kind (domain-type all) has median 72.81 s | **FAIL at 1 copy**, median 86.66 s overall; every kind's median is 84.12–92.23 s. 3-copy would not be lower on the same 3-CPU quota (**inferred**). |
| Peak memory of 3 agents together ≤ 6 GiB | **PASS** by the measured deltas: anon growth 1.470 GiB (peak anon absolute 2.802 GiB); `memory.current` Δ 0.514 GiB, capped by the 8 GiB container max | Not measured at 3 copies; 1-copy anon growth 1.291 GiB (peak anon absolute 2.825 GiB). 3-copy memory is unknown; likely under 6 GiB only if three copies stay near 3× the 1-copy anon growth (~3.9 GiB plus baseline), which is **guessed**, not measured. |

## Deviations from the ticket

- **Cut by the coordinator for time, 2026-12-19:** Karakeep was run with 1 copy only and `--runs 2`
  (not 5); no Karakeep 3-copy batch; no repeat batch (step 9) for either project. Nothing was
  changed in the projects to speed them up.
- **PocketBase 3-copy attempts:** attempt `pb-load3` was aborted when copy 2 failed the
  timing-sensitive `TestNotifyWatcher_CollectionsUpdate` under load; copies 1 and 3 were left with
  an edit line when that process was killed. Attempt `pb-load3b` was invalid because the script
  captured that leftover line as the baseline (the restore check failed); the copies were restored
  with `git restore` and `pb-load3c` is the valid complete 3-copy batch reported here.
- **Flaky PocketBase tests in `pb-load3c`:** 4 of 64 all-tests attempts failed under 3-copy load:
  `TestNotifyWatcher_CollectionsUpdate` 3 times and `TestNotifyWatcher_SettingsUpdate` once (both
  in `core/notify_watcher_test.go`; they also failed in the aborted attempt). Failed attempts were
  retried with fresh unique edits (up to 3 attempts per edit instance) and their times are not in
  the table; the 60 successful results are in the table. This is recorded, not hidden; no test was
  skipped or edited. It does mean PocketBase's three-copy test suite had timing flakes under CPU
  contention.
- **Karakeep plugins tests:** not run because their Vitest global setup needs an external service
  command (exit status 127) and Karakeep CI skips them; plugin type checking is included.
- **Karakeep template/view edit** is the inline HTML mail template in `packages/trpc/email.ts`
  because the SSR views are in the Next.js web app, which the ticket's monorepo rule excludes.
- **PocketBase 1-copy anon memory** not sampled; per coordinator, the 3-copy anon figure is used
  and the 1-copy batch was not rerun.
- **Go edit marker:** package-level `var` rather than unused `const`, because Go stripped the const
  and served `(cached)` across different unique marker text (see edit notes).

## Noise and other things that make the numbers doubtful

- **Slots:** `python scripts/machine_slot.py --status` reported both slots free before every batch.
  `pgrep -c rustc` was 0 before and after every accepted batch and 0 in all samples taken during
  them; no cargo build was seen overlapping an accepted batch. (One probe run saw a transient
  `rustc` count of 1 and was not used for results.)
- **Host load:** load average (from the container's view) before → after / maximum during:
  PocketBase 1-copy 1.73 → 5.61 / 7.97; PocketBase 3-copy 3.16 → 7.20 / 18.09; Karakeep 1-copy
  1.01 → 2.66 / 3.56. The three-copy load is mostly our own 3 concurrent Go test/compile runs on a
  3-CPU quota; the host is also shared, so single-copy numbers still vary (for example PocketBase
  http-handler targeted had 36.86 s on run 1 and 10.0–10.3 s on later runs). Treat gaps under 10 %
  as noise.
- **Memory reading is capped:** the container's `memory.current` was already 6.7–8.0 GiB from page
  cache and hit the 8 GiB `memory.max` in every batch, so `peak - idle` on `memory.current` is
  limited by reclaim and understates working-set growth. The `memory.stat` `anon` delta is the more
  reliable process-memory signal, but it excludes page cache generated by builds.
- **Cross-command cache warming:** within one edit instance the targeted command ran first and the
  all-tests command second on the same edited text, so all-tests benefits from the targeted
  command's compiled package/caches (Go test cache and TS incremental `tsbuildinfo`). This is the
  literal “time two commands per edit” protocol; if independent cold-after-edit numbers are wanted,
  each command would need its own fresh edit.
- **Karakeep scope is not the whole monorepo:** its numbers measure `@karakeep/trpc` plus five
  workspace packages, not the Next.js client build, mobile or e2e. TypeScript 7.0.2 is used as the
  project ships it.
- **PocketBase has no server-rendered app HTML;** its template edit is a mail template, and the
  `tests` helper package links much of the module, so edits invalidate a wide slice of Go's test
  cache.

## Summary

1. PocketBase (59k prod + 70k test Go lines, 3 copies) does **not** meet the pass numbers on
   `minipc`: targeted median 21.62 s (pass target ≤ 5 s), p90 83.55 s, all-tests median 106.46 s
   (target ≤ 30 s); only the common shared-type edit's targeted test is fast (2.20 s median).
2. PocketBase's 3-copy memory passes the 6 GiB target by the measured deltas (anon growth 1.470 GiB,
   peak anon 2.802 GiB), but `memory.current` hit the 8 GiB cap, so only the anon figure is
   trustworthy.
3. Karakeep (1 copy, 2 runs due to the coordinator's time cut) also misses both timing targets at 1
   copy alone: targeted median 13.45 s, all-tests median 86.66 s; its 3-copy numbers were not
   measured.
4. PocketBase's test suite has timing-sensitive `TestNotifyWatcher_*` flakes under 3-copy CPU load
   (4 of 64 all-tests attempts retried with fresh edits); that is part of the measured picture.
5. These are quick outside checks of other projects, not a verdict on a Go port; the map's next
   slice (the first Go slice in the new repo) is the real measurement.
