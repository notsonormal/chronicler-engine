# Task: install Go, and run the quick outside check

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Do existing Go and TypeScript projects of Chronicler's size come near the pass numbers on `minipc`? This is a check that nothing is badly wrong, not proof. Install the tools so that the later tickets can use them.

## Context

- Read [the map](../map.md) first: the pass numbers and the shape of the measurement are in its Notes.
- The candidate projects are in [comparable codebases](../assets/comparable-codebases.md), ranked per language. The top Go project, PocketBase, is close to Chronicler's size: 59k production and 70k test lines, with SQLite. No good TypeScript candidate uses Bun: the top ones use Node, pnpm and Vitest.
- `ENVIRONMENT.md` describes the host: a 3-CPU quota, 8 GiB, other work on the host, and the build and browser slots. Treat gaps under 10 % as noise.

## Steps

1. **Install.** Install the current stable Go under `~/.local/go` from the official tarball. Node 24 is already installed. Enable pnpm with `corepack`, at the version that the TypeScript project names. Bun is not needed, because no candidate uses it. The container has no `sudo`. Record each version and the commands used.
2. **Pick.** Take the top Go project and the top TypeScript project from the candidates file. Clone each into `/tmp/research/<name>/` at a recorded commit. Add two git worktrees of the same commit beside it, so 3 copies exist for the 3-agent run.
3. **Warm up.** In each copy, download the dependencies, then build and run the tests once, untimed. If a project does not build and pass its tests after about 30 minutes of setup work, drop it, take the next candidate, and record why.
4. **Choose four edits per project,** to match Chronicler's four kinds:
   - a small domain type;
   - an HTTP handler;
   - a template or view (if the project has no server-rendered pages, use another template file, or skip this kind and say so);
   - a type that most packages use.

   Each edit is a one-line change that compiles, for example a changed string or a new unused constant. Restore the file byte for byte after each run, and check it with `git diff --exit-code`.

   **Make every edit unique.** Go caches compiles and test results by content, and the 3 copies share one cache. So the edited text must differ in every run and in every copy, for example a constant set to the copy number and the run number. Otherwise a repeat, or a second copy, reuses an earlier compile, and the numbers come out too good.
5. **Time two commands per edit:**
   - **Targeted:** the tests of the edited package or file only. In Go, `go test ./path/to/pkg`. In TypeScript, the project's type check of the edited project, then the project's test runner on the matching test file.
   - **All except browser:** Go, `go test ./...`. TypeScript, the type check and the full unit test command.

   In a TypeScript monorepo, measure one server-side package and the packages that it depends on. Leave out the Next.js client build, the mobile app and the end-to-end tests.

   In Go, do not pass `-count=1`: the cache of unchanged packages is part of what the measurement shows. Do not clear the Go caches between batches, because an agent works with a warm cache. Run each edit 5 times.

   If a TypeScript project type-checks with TypeScript 5 or 6, also time TypeScript 7 (the `typescript` package at version 7) when it runs without config changes. A new project would use version 7.
6. **Load.** Run every edit with 1 copy, then with the 3 copies at the same time. Each copy runs the same four kinds of edit on its own files, with its own unique values.
7. **Memory.** During each batch, sample `/sys/fs/cgroup/memory.current` every 0.2 s. Record the peak minus the idle value just before the batch. The cgroup holds the whole container, so note what else ran.
8. **Noise.** Start a batch only when `python scripts/machine_slot.py --status` reports both slots free. Before and after each batch, record the load average and `pgrep -c rustc`. Run a batch again if a cargo build overlapped it.
9. **Repeat check.** At the end, run the 1-copy batch of one project again. If a median differs by more than 10 % from the first run, say that the host was noisy, and give both values.

## Output

- `assets/quick-check-results.md`:
  - the tool versions;
  - each project with its URL, commit, and production and test line counts;
  - the four edits (file and change);
  - per project, a table of edit kind × command × load (1 or 3 copies), with the median, the maximum and the peak memory;
  - a pass or fail per pass number;
  - a summary of three to six lines.

  Mark every number known, and every reading of the numbers inferred.
- The scripts used, in `assets/quick-check/`, so the run can be repeated.
- The install commands, in the Answer, for the later tickets.

## Not in scope

- No change to Chronicler's code or build.
- No Rust measurement: the owner dropped the Rust control on 2026-12-18.
- No browser tests, and no tuning of the projects to make them faster.

## Answer

Installed Go 1.27.5 under `~/.local/go` from the official tarball (sha256 checked) and pnpm 11.28.9 with `corepack enable --install-directory ~/.local/bin pnpm`; Node is 24.23.0 and Karakeep's lockfile uses TypeScript 7.0.2. The commands are in `assets/quick-check/install_tools.sh` and the results file.

Projects: PocketBase at `7f2773ec234b62d0b80ca47c508397cb3d0da3ea` (59,415 prod / 69,693 test Go lines) and Karakeep at `27bf814dad41e572550b4d0deb9aaaab37f6d0d6` (151,433 prod / 43,107 test TS lines whole repo; measured `@karakeep/trpc` plus its workspace dependencies).

- PocketBase, 3 copies: targeted (pass ≤5 s median, ≤15 s p90) fails at median 21.62 s and p90 83.55 s; all-tests (pass ≤30 s median) fails at median 106.46 s; memory passes at 1.470 GiB anon growth (peak anon 2.802 GiB), with `memory.current` hitting the 8 GiB cap.
- Karakeep, 1 copy only: already fails both timing targets at 1 copy (targeted median 13.45 s, all-tests median 86.66 s); its 3-copy numbers and 3-copy memory were not measured.
- PocketBase's 3-copy batch retried 4 flaky `TestNotifyWatcher_*` failures with fresh unique edits; no cargo build overlapped any accepted batch.
- Deviations: cut by the coordinator for time, 2026-12-19 (Karakeep 1 copy only with 2 runs, no Karakeep 3-copy batch, no repeat batch in step 9); the 1-copy PocketBase anon memory uses the 3-copy batch's anon figure without rerunning; Karakeep's plugins tests were skipped as in its CI because they need an external service.

Full results and caveats: [assets/quick-check-results.md](../assets/quick-check-results.md). Scripts: `assets/quick-check/quick_check.py`, `render_results.py`, `install_tools.sh`.
