# Fit report: the first Go slice of Chronicler

Repo `chronicler-engine-go`, commit `b986235`. Each claim is marked **[K]** known (measured or read in this run),
**[I]** inferred, or **[G]** guessed. Numbers come from [first-slice-results.md](first-slice-results.md), `docs/design.md` and
`docs/fit-notes.md` (all in the Go repo). The slice: 8,076 production lines, 1,760 testkit lines, 6,969 test lines,
124 template lines, 43 packages with test files [K].

## 1. What was easy and what was hard in Go

| Rust construct | Go answer | Verdict |
|---|---|---|
| `enum` / sum types (`MessageType`, failure kinds, `Maker`) | A named string or int type with constants, and a `switch`. Failure kinds are constructors in `domain/failure` that return one struct. | **Worse.** The compiler does not check that a `switch` names every case. A new kind compiles and falls through to a default. Rust's `enums.rs` guardrail asks for a doc on each variant; Go has no equivalent of the compiler error [K]. |
| `Result` and `?` | `error` return and `if err != nil`. Typed errors with `errors.As` (`*ports.ModelError`, `*job.NotAccepted`). | **Worse, about 3 lines per call.** Nothing forces the check: the review found unchecked `json.Unmarshal` results in a test [K]. |
| `Option<T>` / no null | Zero values, pointers, `(T, bool)`. | **Worse.** A nil pointer or a zero id is a valid value to the compiler. `ident.GameID` as its own type helped; it catches mixed-up ids, not missing ones [K]. |
| `askama` (checked at compile time) | `html/template` + `go:embed`. | **Easier to write, weaker.** A wrong field name fails at run time, so a template test runs every named template on a full and an empty fixture [K]. Templates are plain files: 124 lines, no Rust-style inline HTML [K]. A template edit rebuilds `render` through the embed, measured at 0.5 s [K]. |
| `rusqlite` (C library) | `modernc.org/sqlite`, pure Go, no C compiler. | **Easy to use, costly to link.** Cold build 39 s once; the binary is 23 MB [K]. Review found `Encode` panicking and a missing `defer tx.Rollback()`; both fixed [K]. |
| `axum` + tokio | `net/http` mux with Go 1.22 patterns, goroutines. | **Easy.** No router library. One surprise: `http.FileServer` served `..%2fa.png` as `a.png`, so `imageFiles` guards the path (visual_sidebar 4) [K]. |
| `pulldown-cmark` | `goldmark`, one package behind one function. | **Fine for the opening** (12 images load, story_log tests pass). Edge cases of smart quotes and hard breaks are **not** compared with Rust [K that they are untested]. |
| `tokio::time` + clock traits | `testing/synctest`. The 180 s call timeout runs in 0 s of real time. | **Better than Rust here** [K]. Limits: no `t.Parallel()` inside a bubble, and no real sockets, so bubble tests use `memstore` [K]. |
| `syn` walkers (guardrails) | `go/parser`, about 1,000 lines. | **Easy for imports and test hygiene** (section 4). |

Other things that were hard:
- **Concurrency is the real risk, and Go gives no help.** The first Job code held one global lock across store I/O,
  and a panic inside `Hold.do` never unlocked it. The `strong-reviewer` proved it with a probe (section 2) [K].
- **Linker surprise (measurement).** A plain exported `var X = "marker"` was removed by the linker; the test binary
  stayed identical and `go test` printed `(cached)`. The first 1-copy batch measured nothing and was discarded. An
  `init()` that writes the marker stays in the binary [K]. The lesson for the full port: a "cached" result after an
  edit is not proof that the edit was tested.

## 2. The busy state of the Job and the revision steps

- **Design [K]** (`docs/design.md` §7): `revision.Ledger` holds a server id and an atomic counter; `/changes`
  answers `{"server","revision"}`. A writer makes its change visible, then bumps. `/screen` reads the stamp first,
  then the data. `busy.Registry` is the only owner of busy state; `Hold` is the only mutator.
- **What the review found [K]:**
  1. The lock was global and held across store I/O. A panic inside `Hold.do` never unlocked, so every Game hung.
  2. A failed Job's `Release` did not bump the revision. This was a real bug: the browser could miss the end of a failed Job.
  3. Six orders had no test (release bumps; failure line before release; `onCommit` after `COMMIT`; stamp before render; pending and saved rows in one read; late save after Stop).
  4. `Stop` and the Job's goroutine could race; finished Jobs stayed in `r.jobs`.
- **The fix [K]:** one lock for each Game, always released with `defer`. `Hold.End` writes the failure line **and**
  frees the Game in one hold, so "failure line first, release second" holds by construction. `Stop` cancels on the
  registry entry in the same step. Shutdown cancels running Jobs before it waits. Each order has a test in
  `internal/ordering` or the package tests. I ran a mutation that makes the test fail for P3, P6, P10 and P14 (P14 is
  caught by dashboard 24, not by the new ordering test). I did not re-run the P5 and P7 mutations after the final
  commits. The coordinator re-ran P3 and I1 and both were caught [K].
- **Reading** [I]: Rust's single-process model hid these races. Go's explicit locks make each ordering a visible
  decision, which is good for tests and bad for anyone who forgets one. The ordering tests are the price.

## 3. The screen protocol against the unchanged JS

- **Must match byte for byte [K]:** the header names `X-Revision`, `X-Game` and `X-Chronicler-Game`; the stamp form
  `server:revision`; the `/changes` JSON keys; the `<template data-part="…">` wrapper of `/screen`; the dashed
  server id (screen 8: `design.md` first said 32 hex characters; the spec wins); the 400 for an unknown part name,
  the empty template for the nine spec parts the slice lacks; and **the model prompt bytes**.
- **Matches by selector [I]:** the JS reads ids, classes, `data-*` and aria labels, not whole HTML. The templates were
  rebuilt from the surface doc and the JS, not copied from Askama output. The 10 browser tests pass against the
  unchanged JS [K]. A selector that no spec and no browser test names could still be wrong [G].
- **I did not compare the DOM** of both servers part by part. The stage 5 README records shots and prompts only [K].
- **Prompt proof [K]:** `internal/promptproof` rebuilds the Death Flag opening (Persona `leon_blackwood`, one
  Action) from the shipped `data/`, runs the whole Job against the mock, and compares `messages` and `max_tokens` with
  the recorded Rust requests, byte for byte, for the Narrator and the Quantifier. It passes, and a one-character
  mutation of the post-history text fails it. The self-check also found the same bytes with the real model.
  Covered: one Game, no lorebook, no memory, no card change, no Author's Note [K].

## 4. The guardrail tests

Go checks [K] (`internal/guardrails`, ~1,000 lines, self-tests with violating fixtures: about 45 import cases and about 20 hygiene cases):
- imports by layer with `go/parser`; stdlib I/O (`os`, `io/fs`, `net/...`, `syscall`, `database/...`) denied in
  `domain` and `application` by prefix; a third-party table; `sqlitedb` only from three stores and `bootstrap`;
- line budget (2,000 production and 3,000 test lines per package); no `time.Sleep`, `After`, `NewTimer`, `Tick` in
  tests and `testkit` outside `synctest.Test`; `t.Parallel()` first, per function; import aliases are resolved;
- the spec-coverage test, a port of the Rust SCENARIO rule (813 declared, 107 tagged, the rest skipped with a reason);
- the template test: every template parses and runs; part names equal the spec line.

What Rust's guardrails and compiler catch that Go's do not [K for the Rust side, I for the Go side]:
- No compiler check that a `switch` is exhaustive, and no per-variant doc rule (`enums.rs`).
- No nesting-depth rule (`nesting.rs`), no rule for where a free function may live (`free_fn.rs`,
  `inherent_impl.rs`), no async-boundary rule (`core_boundaries.rs`, irrelevant in Go), no storage-row rule (`storage_rows.rs`),
  no dashboard-copies check (`dashboard_copies.rs`), no `Form` field rule for the HTTP layer (`layers.rs`).
- Rust's `registry_tests.rs` proves that each rule is called by a detection test. Go has self-tests with violating
  fixtures but no registry check [K]. `staticcheck` and an exhaustiveness linter were not run in the gate [K].
- The Go rules read imports and call names, not types. A package alias like `import clock "time"` is handled; a
  function value passed through a variable (`f := time.Sleep; f(1)`) is only caught when `time.Sleep` is named in the file [I].
- The compiler is weaker on nil, unchecked errors, and shared state. Only `-race` finds some of that, and only on
  paths a test runs [K].

Rust has about 9,000 lines of guardrails (with their tests) [K]; the Go set is smaller and covers fewer rules [K].

## 5. Skipped and partial scenarios, and spec/code disagreements

Source: `docs/fit-notes.md` (Go repo).
- 813 scenarios declared; **107 tagged** = 97 server scenarios in `internal/scenarios` + 10 browser tests [K].
- All 81 of the surface doc's group (a) are tagged; 16 more are tagged because the slice had what they need [K].
- **16 are partial** (the claim is tested in part): screen 10, 12; actions 42; failure_display 8, 14, 19, 21, 22;
  dashboard 2, 19, 20; story_log 10, 22; changes 4; visual_sidebar 3, 4 [K]. The cause is mostly a part outside the
  slice (`settings`, `games`, the dock). So "group (a)" is not whole for those [K].
- **706 skipped with a reason**, grouped in `internal/guardrails/skips.go`: 206 are "outside the prototype" (the browser
  scenarios), the rest "later slice: X" (Autoplay 33, Retry and Swipes 38, Rewrite 44, Options 30, the Worlds tab 56,
  the Settings tab 48, story memory 43, presets 43, …) [K].
- **14 rows of spec/code disagreements**, `fit-notes.md` §2 [K]. The ones that matter:
  - actions 18: the spec says the history holds the typed Input; Rust saves it first. Go follows Rust's bytes.
  - actions 23, failure_display 15: an unreadable Game must refuse the request with 500; the first Go Job answered 200.
  - failure_display 6, 16: the spec says the line names the preset; Rust does not.
  - failure_display 14: the Examples describe Rust's re-reads between steps. Go reads once, so three rows have nothing to test [K]. This is a design difference the spec does not mark.
  - `screen.md` 9 against the brief: unknown part → 400, not empty (the spec wins).
  - visual_sidebar 4: the spec's path escapes (`%2e%2e`, backslash) fail in `http.FileServer`.
- **Production fixes the scenarios forced:** 10 items (fit-notes §4), including `admit` before the Job goroutine,
  one Swipe per Scenario, and `POST /games` (needed by games 1–3, 5, 7, 8, 36–43, 50–53) [K].
- **One departure from the brief:** `POST /status/reset-busy` (Stop) is in the slice; the Stop button and failure_display 22 need it [K].

## 6. A guess at the full port in Go lines, and how "all tests" scales

**Method [I].** Rust's slice path is 23,386 production lines (surface doc §7, known). The Go slice is 8,076 production
lines without `testkit`, or 9,836 with it. Ratios: 0.35 and 0.42. Rust's whole production code is about 38k [K, ticket
description: ~38k production and ~20k unit-test lines in `src/`, 58,884 lines in all].

| Scale | Go production lines (without testkit) |
|---|---|
| Low: ratio 0.35 on 38k | ~13k |
| Middle: 0.42 on 38k (counts testkit growth) | ~16k |
| High: ratio 0.5, because the other tabs, Autoplay, Triggers and the text check were left out of a slice that is lean by design | ~19k |

**Guess [G]: 13k–19k production lines, most likely about 16k. Tests: 25k–35k lines** (the 97 server scenarios cost
about 2,800 scenario lines, 29 lines each; about 600 server-side scenarios would be ~18k, plus unit tests), **and
1,000–1,500 template lines**. Packages: 80–100 [G].

**How "all tests" scales.** Measured, 3 copies: median 17.2 s, p90 29.0 s, max 32.4 s, on the 8k-line slice [K].
Execution is 1.26 s in total, so the rest is building, linking and `go vet` [K that execution is 1.26 s; I that linking
dominates, since no profile of the link steps was taken]. An edit to `ident` or `world` rebuilds and relinks every
dependent test binary, so the cost grows with the **number of test binaries**, not with lines [I].
- At 1 copy a change to `ident` costs 7.8 s for about 35 dependent binaries, so ~0.2 s per binary [I]. At 3 copies
  on 3 CPUs it is about 3x that [K, 24.8 s].
- If the package count doubles, a shared-type edit at 3 copies reaches ~50 s and the median ~30 s. **Guess [G]:
  the pass number (median ≤ 30 s) holds up to about 1.6x the present size and fails near 2x.**

**Checkpoints [I]** (25 / 50 / 75 % of the 16k: ~4k / 8k / 12k production lines). At each, run the stage 7 protocol
(same four edits, 3 runs, 1 and 3 copies) and record: the 3-copy "all" median and p90, the number of test binaries,
and the binaries that link SQLite.
- 25 %: expect a 3-copy median of ~20 s. If it is above 25 s, start the levers now.
- 50 %: stop and cut if the 3-copy median is above 25 s or the shared-type max above 40 s.
- 75 %: the median must be under 30 s with the levers already in place, or the port does not meet the pass number.

**Levers that keep it under 30 s [I unless noted]:**
1. Few SQLite-linking test binaries: today 4 test binaries link it (`catalogue`, `sqlitedb`, `stories`, `bootstrap`) [K]. Keep
   the 600 scenarios on `memstore`, and the `storecontract` suite as the only proof of SQLite.
2. Keep `ident`, `world`, `story` and `ports` tiny and stable. Every line that leaves them is outside the rebuild fan-out.
3. Fewer, larger scenario test binaries (8 today) when the line budget allows, so one link serves more tests. The 3,000-line budget forces a split; moving to a shared test main costs the isolation [G].
4. A "test what changed" step: `go list -deps` selects the dependents of the edit; the full `./...` runs once before the commit [G].
5. `-vet=off` in the repeated run (vet runs once in the gate) and `-ldflags=-s -w` for test binaries (smaller link) [G, not measured].
6. Keep fakes and the harness out of the dependency path of domain tests (done: guardrail forbids it) [K].

## 7. What the slice did not test, and the full port must still prove

- **Text check** (harper-core in Rust): no Go equivalent exists in the slice. Which library, what language models, or an
  external call, is open [K that it is untested; G on the answer]. `POST /action/check` runs the Action in every mode.
- **The other tabs:** Games list, Settings, Prompt presets, Worlds, LLM messages: 9 of the 16 parts answer an empty
  template [K]. Their forms, saves and the `--seed-dir` routes are not built.
- **Autoplay, Triggers and Retrigger, Rewrite, Retry and Swipes, Impersonate, Options and the dock, story memory, the
  keyed Lorebook, Interactive Fiction mode, card changes, Room change by the player** [K, all on the skip list].
- **Prompt parity beyond one Game:** lorebook, memory, Author's Note, history cut when the budget overflows, the
  token estimate on long stories, Interactive Fiction presets [K].
- **Streaming:** not built (the brief puts it out of scope) [K].
- **A Rust database read by Go:** the schema keeps the Rust names, but no Rust file was opened [K].
- **Markdown parity** (`goldmark` against `pulldown-cmark`) on stories longer than the opening [K].
- **The DOM of both servers** compared part by part [K that it was not done].
- **Windows:** the `.exe` builds (23.4 MB, assets embedded) but was never run; paths, `.env` loading, SQLite file
  locking and the `data/` folder next to the binary are untested there [K].
- **Real-model behaviour over long play:** two Narrations in the self-check; no long session, no timeout or rate-limit
  path against the real provider other than a wrong model name [K].
- **Memory with a real story:** 22 MB RSS idle and a first 200 after 0.034 s are for the first Game only [K].
