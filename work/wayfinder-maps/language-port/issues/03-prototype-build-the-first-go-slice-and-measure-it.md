# Prototype: build the first Go slice in the new repo and measure it

Type: prototype
Status: resolved

## Question

Does Go fit Chronicler's code? How does the first slice compare with the pass numbers? The answer feeds [the decision whether to port](04-grilling-decide-whether-to-port-to-go.md).

## Read first

1. [The map](../map.md): the pass numbers and the shape of the measurement are in its Notes.
2. [Decide the new repo and the first slice](02-grilling-decide-the-new-repo-and-the-first-slice.md), section Answer: the owner's decisions behind this brief.
3. [The first slice surface](../assets/first-slice-surface.md), at Rust commit `ca95bdb3`: the scenarios, the HTTP contract of the Game tab, the Job path, prompt assembly, the Death Flag data, and the risks. It cites the Rust code for each behaviour. When the Rust code and a spec disagree, the spec wins. Record each disagreement in the fit report.
4. [The quick outside check](01-task-install-go-and-run-the-quick-outside-check.md), section Answer: the Go install and the measurement scripts.
5. `CONTEXT.md` (copied to the new repo): use its words in code and docs.
6. `/workspace/chronicler-engine/CODING_STANDARDS.md`: follow its rules that are not about Rust, such as the rules for names, comments and tests.

## Ideal final result

The owner (2026-12-19): build the best Go version, as if time were unlimited. Aim for a 100× better result, not a quick port. Agent time is not a cost to him. Before each design choice, ask what the ideal result would be, then get as close to it as you can. For this slice, the ideal is:

- **An edit is tested in about a second.** Ticket 01 showed what sets Go's cost per edit: the size of the edited package and the speed of its tests. One edit in PocketBase's `core` package (22k production and 25k test lines) costs 11 s to compile and 18 s to test on a quiet host. So:
  - each package has one purpose and stays small;
  - the tests of `domain` and `application` run in memory with fakes, in milliseconds;
  - the tests that need SQLite, HTTP or a real clock live in their adapter packages, use `t.Parallel()`, and never sleep to wait for a state;
  - a test fails when a package grows past a line budget. Choose the budget, record it in `docs/design.md`, and say why.
- **No scenario is lost.** A Go test reads the in-scope spec files and fails when a scenario has no test that names it and no entry in the skip list with a reason. Its model is the Rust check `scripts/validate_feature_spec.py` and the tag rule "SCENARIO tags" in `tests/STRATEGY.md`: one tag per test, one test per scenario. Keep that tag form, so that the later slices can reuse the check.
- **The prompts are the same as Rust's, by proof.** After stage 5 compares them, the Rust prompts for a fixed Game state become fixture files, and a Go test compares against them.
- **One file runs the game.** The binary embeds `assets/`, and needs only a `data/` folder beside it.

If a choice in this brief stands in the way of a clearly better design, change it. Record the change and the reason in the fit report. The owner's decisions in ticket 02 stay fixed.

## What the slice does

The owner opens the dashboard and sees the Game tab of a Death Flag Game. He types an Action and sends it. The status line shows "Generating narration…", then "Quantifying…". The Narration appears in the story log. The sidebar shows the Room and the Characters present after the Quantifier.

- **Game start.** At its first start, the server makes a Death Flag Game in Novel mode with one of the World's Personas, as the Rust server does when no Game exists (`resolve_boot_game`, surface section 6). At a later start, it opens the saved Game. `POST /games` exists for the tests. The Games tab and its New Game form are not in the slice.
- **The turn.** One Job with two steps: the Narration, then the Quantifier and the game rules (movement, Characters present, encounters). The Game stays busy from the accept until both steps end. A second send during the Job gets 409. A failed step writes the failure line, as surface section 4 describes.
- **No streaming.** The model call waits for the full answer, as today (`"stream": false`). The unchanged dashboard JS shows a Narration only after it is saved.
- **Prompts.** The default Novel System preset and the Quantifier preset from `data/prompt_presets/`, with the blocks of surface section 5. Story memory, Options, Triggers and the lorebook add nothing for Death Flag, so they stay out.
- **The model.** The connection comes from `data/settings.json`, as today: OpenCode Go, `deepseek-v4.1-flash`, key in `OPENCODE_GO_API_KEY`, header `x-opencode-session`. The model is behind a port (a Go interface) in `application`. The tests use a fake model behind that port, never the network.
- **The screen.** Today's `assets/` files, unchanged: `index.html`, the dashboard JS, the CSS, htmx and Idiomorph. The Go server keeps the screen protocol of surface section 2: `/changes`, `/screen` with `<template data-part>` and the `X-Revision` and `X-Game` headers, a revision step on every commit and every busy-state change, and the two-line error bodies.
  - The Game tab's parts render as today: `story-log`, `status-display`, `send-control`, `header`, `failure-banner` and `visual-sidebar`.
  - The out-of-scope parts (`options-dock`, `more-actions-control`, `autoplay-start-control` and `autoplay-controls`) answer an empty template. `more-actions-control` may render a disabled button if the JS needs one.
  - An unknown part from another tab also answers an empty template, never 400 or 500. The reason: `sessionStorage` can restore another tab.
  - Story log rows leave out the controls of features that are not in the slice: Delete, Retrigger, Swipe, Rewrite, Edit and the Room menu.
  - Images are served from `/data/images/...`, as today.

## The repo

- **Folder and name.** `/workspace/chronicler-engine-go/`, already cloned from the private GitHub repo `notsonormal/chronicler-engine-go`, with a `.gitignore` that lists `.env`. The Go module is `github.com/notsonormal/chronicler-engine-go`. Push `main` after each stage.
- **Copied from `chronicler-engine` at a recorded commit:** `docs/specs/`, `CONTEXT.md`, `VISION.md`, `PRODUCT.md`, `data/` and `assets/`. Copy only these. Leave out the skills, `work/`, the scripts and the docs.
- **`.env`.** The owner copies `.env` into the repo folder. Never read it. If it is missing at stage 5, the self-check stops and says so.
- **Layout.** Mirror the Rust layers. Packages under `internal/`:
  - `domain`: the model and the game rules, with no I/O;
  - `application`: the Job, the busy state, prompt assembly, the Quantifier, and the ports (Go interfaces) for storage and the model;
  - `adapters/http`, `adapters/storage` and `adapters/llm`;
  - `bootstrap`.

  `cmd/chronicler/main.go` starts the server. Split these layers into smaller packages where the ideal final result needs it.
- **Libraries.**
  - HTTP: the standard `net/http` with the method and path patterns of Go 1.22.
  - Templates: the standard `html/template`, embedded with `//go:embed`. This means no code-generation step. A test must parse and run every template, so a template error fails `go test`.
  - SQLite: `modernc.org/sqlite`, with no C compiler, and WAL mode as in `src/adapters/driven/storage/db.rs`.
  - Tests: the standard `testing` and `net/http/httptest`.
  - Add other libraries only when the standard library lacks the feature. Record each one with its reason.
- **The guardrail.** A Go test reads the imports of every package with `go/parser`. It fails when `domain` imports `application` or `adapters`, or when `application` imports `adapters`. It names the file and the import.
- **Agent setup.** A short `AGENTS.md` that holds:
  - what the repo is;
  - the layers;
  - the commands: `go vet ./...`, `go test ./...`, the targeted `go test ./internal/<pkg>`, and the browser tests;
  - how to run the server (`go run ./cmd/chronicler -addr 0.0.0.0:<port>`).

  It also copies the section "Usage limits" of `chronicler-engine/AGENTS.md`. The new repo's `.pi/settings.json` loads the same `agent-extensions` package as `chronicler-engine/.pi/settings.json`, with at least `rate-limit-wait` and `pi-inline-subagents`.

  There is no build script. Commit in the new repo as you go.
- **Copied data:** the Rust repo is not changed. Report a bug that you find in the copied specs in the fit report, and do not fix it in `chronicler-engine`.

## Tests

- **Server tests (Go).** The 81 group-(a) scenarios of surface section 1 that are not in a `browser_*.md` file. They are in `actions.md`, `failure_display.md`, `games.md`, `story_log.md`, `dashboard.md` and `screen.md`. Each test names its spec file and scenario number. A scenario that needs a feature outside the slice is recorded as skipped in the fit report, with the reason. Do not drop it silently.
- **Browser tests (TypeScript Playwright, Node 24).** In `tests/browser/`, against the Go server on a free port:
  - `browser_dashboard.md` 1, 9, 21, 54 and 56;
  - `browser_screen.md` 1, 13 and 30;
  - `browser_story_log.md` 15 and 18.

  Run them only while holding the browser slot of `/workspace/chronicler-engine/scripts/machine_slot.py` (its `hold` context manager), because Rust agents share Chromium memory on this host.
- The 67 group-(b) scenarios and the other 36 browser scenarios wait for later slices.

## Stages

The ticket runs overnight without the owner (owner, 2026-12-18). Each stage is one sub-agent run. Each stage ends with a commit in the new repo and a line in the progress log at the end of this ticket: the stage, the commit and what is left. A run that stops at a usage limit continues from the last line of the log.

1. **Skeleton.** First a short `docs/design.md` in the new repo: the packages, what each one tests and how fast, and how the design gets close to the ideal final result. The coordinator reads it before stage 2. Then the repo, the copied files, storage with WAL, the seeding of the data, the Game made at first start, and the screen protocol with every part. The guardrail test. Check: the dashboard loads and shows the Death Flag opening.
2. **The turn.** The Job with its two steps, the busy state, prompt assembly, the Quantifier, the game rules, the failure line, and the fake model.
3. **Server tests.** The 81 scenarios.
4. **Browser tests.** The 10 scenarios.
5. **Self-check against the real model.** The coordinator, not the implementer, drives the dashboard in Chrome and records the evidence (see Done when).
6. **Review.** A `strong-reviewer` checks the code against this brief and `CODING_STANDARDS.md`. One round of fixes follows.
7. **Measurement and viability**, on a quiet host.
8. **Results.** The result files and the Answer.

## Measurement

Use the scripts and protocol of ticket 01: unique edits, a warm cache, 3 runs, 1 copy and then 3 copies at once in three git worktrees of the new repo, memory sampled every 0.2 s as anon memory from `memory.stat` (not `memory.current`, which counts the file cache), and a noise check before each batch. Choose the four kinds of edit in the slice's own code:
- a small domain type;
- an HTTP handler;
- a template;
- a type that most packages use.

Time two commands per edit: the targeted `go test` of the edited package, and `go vet ./... && go test ./...`. Record the slice's production and test line counts with each table, because the cost grows with size. Also record each package's lines and test time (`go test -json`), and name the slowest packages. Keep the measurement under about 30 minutes. Ticket 01 took over an hour with 5 runs per edit, which was more than a check of this kind needs.

## Done when

- **The self-check.** The coordinator runs the server on a port in 19440–19449 on `0.0.0.0` and drives the dashboard in Chrome against the real model. It saves screenshots to `assets/first-slice-shots/` in this map, and records what each one shows:
  - the Death Flag opening, with its images;
  - the status line while busy, first on "Generating narration…" and then on "Quantifying…";
  - the saved Narration in the story log;
  - the sidebar after a move to another Room;
  - a second send during the Job, refused with a notice;
  - a failed model call (a wrong model name in a copy of the settings): the failure line, and the Action back in the input;
  - the same Game after a restart of the server.

  The check also reads a few Narrations: do they read like the Rust server's for the same Action? It compares the prompts that the Go and Rust servers send for the same Game state, from their records of model calls. Any difference other than the session ids is a finding.
- **Viability.** Record each result. None of them stops the ticket.
  - `GOOS=windows GOARCH=amd64 go build` gives one `.exe` with `assets/` embedded. Record its size. It cannot run here.
  - The Linux binary starts from another folder with only a `data/` folder beside it. Record the start time and the idle memory.
  - The time for a cold `go build` with an empty build cache (`GOCACHE` pointed at a new folder).
  The server is stopped after the check.
- `go vet ./...` and `go test ./...` pass, with the fake model. The 10 browser tests pass.
- `assets/first-slice-results.md` in this map holds:
  - the measurement table against the pass numbers, with the line counts;
  - pass or fail per pass number, with 1 copy and with 3 copies.
- `assets/first-slice-fit-report.md` in this map, short, covers:
  - what was easy and what was hard in Go;
  - the busy state of the Job and the revision steps;
  - the screen protocol against the unchanged JS: what had to match byte for byte;
  - the guardrail test;
  - the skipped scenarios and the spec and code disagreements;
  - a guess at the size of the full port in Go lines.
- The Answer of this ticket links both files, and gives the repo path and its commit.

## Not in scope

- No change to `chronicler-engine` except the two result files and this ticket's Answer.
- No Games tab, Settings tab or other tabs. No Swipes, Retry, Rewrite, Stop, Options, Triggers, story memory, Autoplay or text check. `POST /action/check` always starts the Job.
- No streaming, and no change to the dashboard JS or CSS.
- No Rust measurement.

## Failure modes to handle

- **A model call fails or times out (180 s, as today).** The Job ends, the failure line shows in the status line, and the Action goes back to the input (browser 54).
- **The Quantifier answer cannot be read.** The state keeps the earlier Characters present and Room, and the Role is marked degraded, as surface section 5 says.
- **A save fails.** The transaction rolls back, and the failure line says what was lost (surface section 4).
- **A busy-state change does not step the revision.** The screen never refreshes. A server test must catch this.

## Progress log

<!-- one line per stage: date, stage, new-repo commit, what is left -->
- 2026-12-19, stage 1 (skeleton) done: chronicler-engine-go `ec97ab9`. 4.7k production and 2.2k test Go lines; `go test -count=1 ./...` 2.5 s, slowest package 0.08 s; 6 of 81 server scenarios tagged. Left: stages 2–8.
- 2026-12-19, stage 2 (the turn) done: chronicler-engine-go `7b8a8a5`. 7.8k production and 3.8k test Go lines; `go test -count=1 ./...` 4.0 s, slowest package 0.14 s; checked with the mock model over curl. Left: stages 3–8.
- 2026-12-19, stage 3 (server tests) done: chronicler-engine-go `542a36b`. All 81 scenarios tagged, 16 more as a bonus; 15 test only part of their claim (`docs/fit-notes.md`). Also built `POST /games` and the New Game form, which 24 games scenarios need. `go test -count=1 ./...` 5.2 s. Left: stages 4–8.
- 2026-12-19, stage 4 (browser tests) done: chronicler-engine-go `8ff6eac`. The 10 browser scenarios pass in two runs in a row, 12 s each, with Playwright's pinned headless Chromium, run while holding the browser slot. Left: stages 5–8.
- 2026-12-19, stage 5 (self-check) done: chronicler-engine-go `4e4d00c` (adds loading `.env`, as Rust's `dotenv` does). The turn, the busy states, the refused second send, a Room move, a failed model call and a restart all work against the real model ([shots](../assets/first-slice-shots/README.md)). The Narrator prompt is the same as Rust's byte for byte. One finding: the story log shows controls outside the slice. Left: stages 6–8.
- 2026-12-19, stage 6 (review) done: chronicler-engine-go `b986235`. A strong reviewer found 5 important and 8 minor issues, and no critical one. The worst was a panic inside a store write that locked every Game. All are fixed in one round, the out-of-scope story log controls are gone, and the Go prompts are now tested byte for byte against the recorded Rust requests. The coordinator re-ran two mutations: both fail the tests. `go test -count=1 ./...` 6.1 s. Left: stages 7–8.
- 2026-12-19, stage 7 (measurement and viability) done: no new commit. All four pass numbers pass at 3 copies ([results](../assets/first-slice-results.md)). Left: stage 8.
- 2026-12-19, stage 8 (results) done: the result files and the Answer below.

## Answer

**Go fits, and the slice passes all four pass numbers on `minipc` with 3 copies at once.** The repo is `/workspace/chronicler-engine-go` (`notsonormal/chronicler-engine-go`), commit `b986235`. Results: [first-slice-results.md](../assets/first-slice-results.md). Fit report: [first-slice-fit-report.md](../assets/first-slice-fit-report.md). Self-check: [first-slice-shots/README.md](../assets/first-slice-shots/README.md).

| Pass number (3 agents at once) | Go slice | Rust today (median, alone) |
|---|---|---|
| One targeted test after an edit: median ≤ 5 s | 1.4 s (1 copy: 0.45 s) | 28.6 s |
| Same, p90 ≤ 15 s | 3.6 s | 168 s |
| All tests except browser after an edit: median ≤ 30 s | 17.2 s (1 copy: 5.9 s); p90 29.0 s, max 32.4 s | full gate 372 s |
| Peak memory of the 3 agents ≤ 6 GiB | 0.42 GiB anon growth | about 2 GB for one build |

Known (measured):
- The slice does one Death Flag turn in Novel mode, Narration then Quantifier, with today's Game tab and its unchanged JS. It has 8.1k production and 7.0k test Go lines in about 40 small packages; the largest production package holds 1,024 lines.
- 97 server scenarios (all 81 asked for, plus 16) and 10 browser scenarios pass. All tests run in 6 s without the cache; the race detector passes.
- Against the real model, the Narrator and Quantifier requests equal Rust's byte for byte for the same Game. A test now holds the recorded Rust requests.
- The Windows `.exe` builds at 23 MB with the assets embedded. The Linux binary answers 34 ms after start and uses 22 MB of memory idle. A build with an empty cache takes about 44 s.
- The review found a global lock held across store writes, so a panic hung every Game, and a failed Job that did not step the revision. Both are fixed, with tests that fail on the old code.

Inferred and guessed (the risks for ticket 04):
- **"All tests" grows with the number of test binaries.** Running the tests takes 1.3 s; the rest is building and linking. An edit to a type that every package uses already costs 24.8 s at 3 copies, and its slowest run was 32.4 s. The full port is likely about twice the slice (13k–19k production lines, guessed), and the fit report guesses that the 30 s median fails near twice the present size unless the levers in its section 6 hold. So the checkpoints at 25, 50 and 75 % matter most for this number.
- **Go's compiler checks less.** It has no exhaustive `switch`, no `Option`, and no forced error check; the race and ordering bugs above were found by review, not by the compiler. Tests and guardrails carry more of the load.
- **Not proven yet:** the text check (Harper has no Go form), the other tabs, Autoplay, Triggers, story memory, prompt parity on longer stories, and a run on Windows.
