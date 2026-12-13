# Research: every capability of AgNesse, and where its solution is better

Ticket: [04-research-agnesse-capabilities](../issues/04-research-agnesse-capabilities.md).
Chronicler commit read: `b40e265bc2f75080013e69afee53a5a07d6bce38` (HEAD when this ticket ran, 2026-12-11).
AgNesse commit read: `091a89c470236e942264fd1fd6b5a02a85834011` (2026-11-24), clone at `/tmp/research/agnesse/` (shallow, depth 50), no tracked file of the clone changed.

This pack records facts and judgements, not decisions. The owner decides.

Every claim carries one of:

- **known**: a measured run, or a path read at the commit above.
- **inferred**: read from two or more sources that agree.
- **guessed**: my estimate, with the reason.

The rule of this ticket: "this repo already has X" is a fact, never a verdict. Each row therefore says which solution is better and by what measure. The cost is a separate column and a separate section, so it never decides the "better" column.

## 1. What was measured

The JDK was reused from ticket 01 (`/tmp/jdk/jdk-21.0.13.1+2`, Temurin 21.0.13.1+2) and the 12 MB standalone jar built from the clone at `091a89c`. The pages I wrote for the trials live in `/tmp/cap04-wiki/` (a fresh wiki root), and no page of the clone was edited.

| Measurement (AgNesse at `091a89c`) | Result |
|---|---|
| Its own user-guide suite, `-c AgNesse.SuiteAcceptanceTests.SuiteUserGuide?suite` | **20 pages, 503 right cells, 0 wrong, 0 exceptions, 28,642 ms**, all pass. The guide pages are the tests. |
| Its whole acceptance suite, `-c AgNesse.SuiteAcceptanceTests?suite` | **209 pages, 63,412 ms, 1,721 right, 6 wrong, 13 ignored, exit code 3**, 2 failed pages (`ClojureRace` needs `clojure`, `UnknownMethod` needs `go`), 207 pass. 129 Slim server launches. The 3 is 2 failed pages plus 1 stopped test system (see R22). |
| One test page, `-c <page>?test` | 172 ms (`SeqRace`), 311 ms (`PropFail`) in-run; about 0.4 s wall including the JVM start. |
| Three-page suite, `-c Root?suite` | 747 ms in-run, 1,095 ms wall, **exit code 2** (the failure count). |
| `--rerun-failures <file>` after that run | **745 ms for the 2 failed pages** (the file `.agnesse/last-failures.json` is written by every run). The flag takes a file argument; the README's wording ("points at that file") hides that. |
| MCP session over stdio in the same wiki | `initialize` OK (protocol `2025-06-18`), `list_pages` **81 ms**, `run` a 3-page suite **912 ms**, `get_results` **1 ms**, `run` with `rerunFailures` **518 ms**. |
| A failing property (drawn input `[-1]`, expectation inverted) | One failing cell: `actual "true"`, `expected "false"`. The trials cell reads `trial 1 of 20 drew [-1]; shrunk`, and the row shows the shrunk `[]` list. The seed `6455840145427287292` is shown and can be copied back into the seed cell. |
| A race, `sequence` with `threads 2..2` on a check-then-act seat fixture | One page, one failing cell: `trial 1 of 4 drew prefix [], t1 [book book], t2 [book book]; no serial order; saw t1 booked, t2 booked; shrunk`. Nothing else in the page fails; the table is unchanged. |
| What AgNesse needs to start Slim | `JAVA_HOME` set, or `java` on `PATH`. Without it every page fails with `SLiM server startup failed` and the run's `servers` entry has an empty command (measured: I forgot it once). |
| A page with no assertion (a `Comment` table only) | `status: empty`, `counts` all 0, **exit code 1**. The tool refuses a test page that asserts nothing. |
| A trailing empty expected cell in a decision table | a row `10 \| 2 \| ` (last cell empty) is a bad table: `Table has 3 header columns, but row 2 only has 2 columns`, `tableFailures: 1`, exit 1. A short row needs a trailing `#` comment column, which is the idiom its own baseline example uses. |

| Measurement (Chronicler at `b40e265`) | Result |
|---|---|
| `python build.py spec-coverage` | 0.36 s, `658 declared, 658 covered, 0 gap(s), 0 orphan(s), 0 untagged, 0 unwired, 0 surface mismatch(es), quarantine 67/67`. |
| `python build.py test-pattern "test_reset_clears_history_http" --test-target http` | 3.20 s for the step, `1 passed, 520 skipped`, warm target directory. |
| Cost of the same step after a Rust change | 53 s of compile in ticket 01 at `8d8edcc` (known, measured then, not re-measured here). |
| `docs/specs` | 32 files, 658 declared scenarios; 682 `SCENARIO:` tag lines under `tests/`; 30 files in `tests/http/`. |

## 2. The capability table

Measure words are used strictly: **readability** is how easily the owner reads and writes the thing; **same text** is whether a spec and its test are one text; **failure** is what a failure tells the reader; **loop** is the time from an edit to a result; **strength** is how much a passing run proves.

| # | Capability | Overlaps with | Which is better, and why (by measure) | Evidence | Cost of taking it |
|---|---|---|---|---|---|
| R1 | A page is a Markdown file with JSON front matter (`type`: test, suite, static, test-adjunct; `tags`, `help`, `prune`) in a folder tree; git is the history, no test history is kept | `docs/specs/*.md` and `tests/` mirroring specs | **Repo (readability, one source per layer)**: a page tree needs a server, a page cache and a type system that a spec file does not. AgNesse is better only on "the owner edits a page in a browser and sees coloured cells", which nothing here asked for | known: `README.md@091a89c` §Pages, §Front matter; repo `docs/AGENTS.md` "Where a fact lives", 32 spec files | JVM, jar, a wiki root, fixtures; a second place where a behaviour is stated |
| R2 | Test-adjunct pages: `SetUp`, `TearDown`, `SuiteSetUp`, `SuiteTearDown`, `ScenarioLibrary`, with nearest-uncle inclusion and four override variables | Per-test construction: `TestAppBuilder`, `Storage::new_in_memory`, `tests/http/support/` | **Repo (strength)**: every tier-1 test builds its own App and its own SQLite `:memory:`, so the hazard AgNesse only states as a rule cannot happen. AgNesse's rule "every test page must pass on its own" is a convention with no check found | known: `tests/STRATEGY.md` tier table; AgNesse `README.md` §Test pages and test-adjunct pages | JVM path; a shared-state model this repo does not have |
| R3 | `include` block: a page runs the tables of another page | Nothing; nearest is a spec that cites another spec | **Repo by not having it (strength)**: includes couple tests. AgNesse uses it for the guide, which is R4 | known: `SuiteUserGuide/Include.md@091a89c` | JVM path |
| R4 | **The prose page that is also the test**: the guide page `include`s the guide pages, and those pages are members of the acceptance suite | `docs/diataxis/` + `docs/specs/` + `validate_docs.py` + generated `http_routes.md` | **AgNesse (same text, drift)**: its guide cannot drift from what runs, because the guide's text *is* the test text (measured: the 20 pages of the guide suite pass). This repo proves only that a declared scenario has *a* tagged test, so a spec paragraph can go stale while its tag still matches. Repo is better on readability (Gherkin prose beats table cells for a rule) and on coverage breadth | known: `AgNesseRoot/AgNesse/UserGuide.md` includes 15 suite pages; `UserGuideRenders.md` asserts the rendered guide contains that text; measured suite above. Repo: `scripts/validate_feature_spec.py` checks declaration↔tag only; `validate_docs.py` checks links, paths, routes and anchors | With the tool: high (whole AgNesse path). Without: medium, one `build.py` step that runs the fenced examples of one doc (no dependency) |
| R5 | Page commands: `define`/`${NAME}`, `path`, `contents`, `alias`, `scenarios` | Rust modules, constants, `use`, test support helpers | **Repo (strength)**: `alias` and `define` are string substitution with no types; a Rust helper or a `use` is checked at compile time. AgNesse is better only for a reader who cannot read Rust | known: `SuiteUserGuide/Define.md`, `Alias.md`, `Path.md`, `Contents.md`, `Scenarios.md` | JVM path |
| R6 | **Decision table**: columns call setters, `?`/`!` columns call getters, optional `reset`/`execute`, constructor arguments on the header row | A Rust `#[test]` with a case list; `proptest`; `measured_answers.json` replay | **Mixed.** On "the owner adds an example without Rust and without a rebuild": **AgNesse** (a row; measured 172 ms to re-run a page). On "the case uses domain types and the compiler checks it": **repo**. On "find the case you did not write": **repo** (`proptest`) | known: `README.md` §Decision; measured page runs; `src/domain/model/utils/game_rules_tests.rs`, `measured_answers.json` (25 captured answers) | With the tool: high. Without: low — a JSON case list read by a test, the `measured_answers.json` shape |
| R7 | Dynamic decision (`ddt:`): `set(column, value)` / `get(column)` instead of one method per column | Nothing; nearest is a map-driven test | **Repo (strength)**: the data keys this repo has (settings fields, world fields, JSON answer keys) are typed, so a string-keyed `set`/`get` adds parsing and loses compile checks | known: `README.md` §Dynamic decision | high with the tool |
| R8 | Baseline decision (`baseline:`): the first data row is the base, and an empty cell copies it | Nothing | **AgNesse (readability)**: a table of near-identical examples stays short, and that shape has no counterpart here. It is a formatting idea, not a check | known: `README.md` §Baseline decision | low as a data-file convention; no natural home today |
| R9 | Query, subset query, ordered query: a returned record set compared as a set, a subset, or in order; "out of order" has its own status | List assertions (`list_latest_llm_messages`), story-log order scenarios (`story_log.md`) | **Repo (strength, failure)**: its scenarios state order in prose and its failure names the rule, and the records are typed. AgNesse's ordered-query is the better *report* for a wide record set (each cell shows actual vs expected) | known: `README.md` §Query; `docs/specs/story_log.md`; measured failure shapes above | high with the tool |
| R10 | Script table: one actor, keywords `start`, `check`, `check not`, `ensure`, `reject`, `show`, `note`, `$x=` | Rust test bodies and helper calls | **Repo (strength)**: typed calls; a wrong method name is a compile error, not a red cell | known: `README.md` §Script | high with the tool |
| R11 | Scenario table: a reusable step fragment with `@parameter` inputs and `?` output parameters | Helper functions in `tests/http/support/` | **Repo (strength)**: a helper takes typed parameters and is checked. AgNesse is better for a reader who wants the step visible in the test text | known: `README.md` §Scenario; `SuiteUserGuide/Scenarios.md` | high with the tool |
| R12 | Table table (`table:`): the whole body goes to one `doTable` that returns per-cell results | Nothing | **Repo by not having it**: it exists so a fixture can render its own result. No need here | known: `README.md` §Table | high with the tool |
| R13 | `import`, `library`, `comment` tables | `use` declarations, comments | **Repo (strength)**: the compiler resolves names; a library table resolves at run time | known: `README.md` §Import, §Library, §Comment | high with the tool |
| R14 | **Property table**: a generator language (`int`, `string`, `money`, `decimal`, `one of` with weights, `all of` products, `list of` with `unique sorted`, `span`, `partition`, `monotonic` with `reset`, `record`, `pattern`, dates/times with DST boundaries, `string:adversarial`, `now`), 100 trials by default, a shown and replayable seed, shrinking to 32 accepted steps | `proptest = "1.6"` in 7 test files | **Repo (strength, loop) on the core**: typed in-process generation, composable strategies, integrated shrinking, no fixture layer, runs in nextest. **AgNesse (three measures)**: (a) *clock*: a `now` cell pins the time and the seed replays it; this repo calls `Utc::now()` at 17 production sites (20 clock reads with `Local::now` and `SystemTime::now`) and injects no clock, so no test can fix "now"; (b) *vocabulary*: `partition`, `span`, `monotonic … reset`, `money` and the DST-boundary draws are written and shrunk already, where a repo test must write the strategy; (c) *readability*: the property is a page the owner can edit | known: `Cargo.toml` `proptest`; `SuiteUserGuide/Property.md` in full; measured shrink above; `grep -rn "Utc::now" src` 17 sites, 20 with the other clock reads | With the tool: high. Without: (a) a clock port = medium change in `src/application/ports/`; (b) a strategy module = low; (c) n/a |
| R15 | **Sequence table**: draws command sequences over a model (`when`/`next`), checks invariants, shrinks the failing sequence (drops commands first, at most 64 choices, 32-step cap) | `proptest-state-machine` (not used), `tests/http/races.rs`, `VerifyGate.tla` | **AgNesse (strength of discovery)**: it draws sequences nobody wrote and shrinks a failure to the shortest one (measured: one page, one cell, 172 ms). **Repo (reproduction, stability)**: `ModelHold` pins the exact interleaving, deterministic in CI; AgNesse re-runs each candidate 3 times because a race may not show, so its check is probabilistic | known: `SuiteUserGuide/Sequence.md`; measured `SeqRace` failure; `tests/http/races.rs` `hold(Role::Narrator)` | high: a model, a command language, a fixture layer. The Rust half is `proptest-state-machine` (another map's decision) |
| R16 | **Sequence with `threads`**: prefix, then N branches run together on one fixture, then a search for a serial order that explains every return; real-time stamps; one `lanes` instruction on one connection | `tests/http/races.rs` only | **AgNesse (strength)**: it checks a *set* of interleavings against a serial-order model, so it can fail on an interleaving nobody wrote. The repo checks known interleavings one test at a time. **Repo (stability)**: a hold reproduces the race exactly; AgNesse's is a sample and may pass a buggy run | known: `README.md` §Sequence tables, `Sequence.md` §Concurrent sequences, measured `LastSeat` failure (`no serial order; saw t1 booked, t2 booked; shrunk`) | high: needs a Slim server that implements `lanes` **and** a fixture in the target language. The shipped Rust Slim server cannot call engine code |
| R17 | Slim symbols `$name`/`$name=`, `${NAME}` wiki variables, and `SECRET_` names shown as `*****` in the HTML | Rust locals; log masking in `src/bootstrap/wiring.rs` | **Mixed.** Locals: **repo** (typed, scoped). Masking: **AgNesse**, because a value marked secret is masked in *every* result by construction, while `LlmConnection` here derives `Debug` and holds `api_key`, so a failing `assert_eq!` can print a key | known: `README.md` §Slim symbols; `src/domain/model/settings.rs` `struct LlmConnection` (`#[derive(Debug…)]`, `api_key`); `src/bootstrap/wiring.rs` logs only "present"/"absent" | Masking: low (a redacting `Debug` or a wrapper type) |
| R18 | Comparisons in an expected cell: `=`, `!=`, `>`, `>=`, `<`, `<=`, `~=` (approximate), `3<_<5` ranges, `=~/regex/` | Rust comparisons, regex asserts, convergence helpers | **Repo (strength)**: an expression in a real language is checked, composed and read by tools. `~=` is a small idea; Rust can express it, and an approximate float compare is a decision a test should state | known: `README.md` §Comparisons | high with the tool |
| R19 | An empty expected cell is not an assertion; `#` cells and rows are comments; a fixture can ignore the rest of the script or the page; a page with no assertion is refused | `#[ignore]`, `--fail-fast`, `spec-coverage` | **Mixed.** On "a test that asserts nothing cannot pass": **AgNesse** (measured: a page with no assertion exits 1 with `status: empty`), while a tagged test with no assertion here still counts as coverage, and only the mutation run (never a gate) would show it. On "a reader can see which cells are asserted": **repo**, because a trailing empty expected cell is not a cell, so the row becomes a bad table and an empty cell mid-row is a silent no-op | known: `README.md` §Blank, ignored, and comment cells; measured empty page and trailing cell | High with the tool; the idea (a guardrail that a tagged test asserts something) is low and has no natural home in `spec-coverage` |
| R20 | A fixture that raises `StopTest` stops the page, keeps the results so far, runs `TearDown` and the rest of the suite, and marks the page `ignore` | `--fail-fast` (stops the run) | **Mixed.** AgNesse keeps a partial report and names the stopping point; the repo's `--fail-fast` stops the binary. Repo's failure list is complete in the default mode, which is the better default for a gate | known: `SuiteSlimTests/StopTest.md`; `build.py` `--fail-fast` help | high with the tool |
| R21 | Slim protocol `V0.5`; a page picks its server (`COMMAND_PATTERN`, `TEST_RUNNER`, `SLIM_PORT`, `SLIM_HOST`, `path`); shipped servers in Java, Go, Rust, TypeScript, Clojure and Python | Nothing: this repo's tests are in-process Rust | **Repo (strength)**: no protocol, no fixture layer. Crucially, AgNesse's *own* Rust Slim server is a simulation with hardcoded method names and a hand-written `Seat` model, so it cannot call engine code even in principle | known: `README.md` §Slim; `slim/rust/src/lib.rs` dispatch | high; a Rust Slim server that reflects is new work |
| R22 | CLI: `-c <page>?test`/`?suite`, `-b <file>`, exit code = failing pages plus a stopped test system, `--rerun-failures <file>`, plus `-p -d -r -f -v --listen -mcp` | `python build.py test-pattern`, exit 0/1, nextest's JUnit report | **Mixed.** `--rerun-failures` is a real gap here: there is no "run only the tests that failed last time" step (measured: 2 of 3 pages, 745 ms). The exit code is a count, not a bit. The repo is better on everything else: compile step, machine slot, tier counts, timings, and a log path that says what to do next | known: `src/agnesse/reporting/ExitCodeListener.java` (a page counts when it has a wrong cell, an exception or no assertion; a stopped test system adds one), measured exit codes 2 and 3, the jar's `Usage:` output; `build.py --help` | Low: a `build.py` step that reads the JUnit report and passes the names to `test-pattern` |
| R23 | Results JSON, `schemaVersion: 1`: per page `counts` and `durationMillis`, per block rows and cells with `actual`, `expected`, `status`, `error`, a `servers` transcript with exit codes and stderr, `failedPages`, `stoptest`; a schema check in its own build | nextest JUnit XML, `scripts/build_report.py`, `logs/build_history.txt` | **Repo (failure diagnostics)**: it adds the compile outcome, the tier counts, timings, the shared machine slot, and for the browser tier a screenshot, a DOM dump and engine log tails. AgNesse is better on *uniformity*: one small document per run, per cell, with no XML | known: `src/agnesse/results/results.schema.json`; measured documents; `integration_test_standards.md` §4 | High; JUnit already carries the per-test message |
| R24 | MCP server on stdio, three tools: `list_pages` (path, type, tags), `run` (page, suite, tags, excludeTags, rerunFailures → run id), `get_results` (run id → schema v1 document) | The agent loop today: `build.py` in the shell plus a log file | **AgNesse (contract)**: a bounded, typed tool interface beats "write a shell command, then find the log path on line 1". Measured: 81 ms, 912 ms, 1 ms. **Repo (information)**: a run carries the compile, the waits and the timings, which a tool result would hide | known: `src/agnesse/mcp/ToolCatalog.java`, `McpServer.java`, `WikiTools.java`; measured MCP session | Medium-high: a Rust MCP server plus its tests; no JVM needed |
| R25 | Browser wiki: Test and Suite buttons with coloured cells, the same run as `?test&format=json`, a page editor with a front-matter form, `search` and `searchProperties`, `movePage`/`renamePage`/`deletePage` with `refactorReferences=on`, a files responder | The HTMX dashboard (a game UI, not a test UI); `docs/diataxis` | **Repo**: the dashboard serves the player, and a test UI duplicating `build.py` would be a second view of the same log. The reference refactor is the one idea with no counterpart; nothing here needs it | known: `src/agnesse/responders/` (`editing`, `refactoring`, `search`, `files`), `SuiteUserGuide/JsonErrors.md`, `RenameSource.md` | High |
| R26 | Fixtures that let pages test the wiki itself: `page driver`, `page builder`, `response requester`, `mcp session`, `command run`, `sleep`, `page creator`, `pages run in suite` | `tests/test_utils` (`TestServer`, `StubServer`), and the browser tier, which starts the real server | **Repo (strength)**: in-process, typed, fast. AgNesse's shape is the only one of the two that drives its own CLI as a child process from inside a test, which is a genuine difference; here the browser tier already covers the shipped process | known: `src/agnesse/fixtures/` (24 files) and their use in the measured guide suite; `tests/test_utils/` | High |
| R27 | Suite selection by tag: `suiteFilter`, `excludeSuiteFilter`, `prune`, and `tags` searchable with `searchProperties` | `SCENARIO:` tags, `spec-coverage`, `test-pattern` by name | **AgNesse (strength of selection)**: "run every test that cites this spec" is two filters; here there is no such step, only a name pattern, and the tags are comments to nextest. The repo is better at *proving* the link (658/658 covered) | known: `README.md` §Suites, `SuiteUserGuide/FrontMatter.md`; `scripts/build.py test-pattern`; `scripts/validate_feature_spec.py` parses the tags | Low: a `build.py` step that maps a spec path to its tagged test names (the parser exists) |
| R28 | Its own build gates: JaCoCo line and branch floors that may rise but not fall, `verifyRemoved` over 149 removed names, `verifyNoIgnoredTests`, a results-schema check | `clippy`, arch-lint, guardrails, `spec-coverage`, coverage, mutation testing | **Repo (strength)**: architecture layers, source and test structure guardrails, spec coverage and mutation testing have no counterpart in AgNesse. AgNesse's coverage floor is the one idea here that is not a gate in this repo (coverage is "a diagnostic only") | known: `build.gradle@091a89c` (floors, tasks), `config/removed-names.txt` (149 lines); repo `build.py` steps, `tests/STRATEGY.md` §4 | n/a |
| R29 | Not a capability: the project itself — CPL 1.0 (FitNesse's licence), single author, one release, 2 weeks old at the read commit, 38 open issues, 2 environment-dependent failures in its own suite | — | **Repo (risk)**: a build it gates would depend on a 2-week-old single-author tool with a copyleft licence inherited from a 20-year-old project, on a JVM. This is a fact about the tool, not a verdict on any capability | known: `LICENSE.txt`, `CONTRIBUTING.md`, measured suite; the repository metadata (26 stars, 38 open issues, one release) is ticket 01's api.github.com read on 2026-12-11 | n/a |

## 3. Rows this repo lacks: what it would give, and whether the idea needs the JVM

Rows R1, R3, R7, R8, R12, R13, R21, R24, R25, R26, R27 are capabilities this repo has no counterpart for. None of them carries enough merit of its own to take: each would add a second way to write a test, a second result format, or a JVM. The gaps that do matter sit inside rows that overlap, and there are six of them.

**R4, a guide the suite proves.** What it gives: documentation that cannot go stale, because the text you read is the text that runs. In this repo the failure is concrete: nothing parses the Gherkin of a spec, and `spec-coverage` proves only that each declared scenario has a tagged test. So a spec paragraph can describe a behaviour that its tagged test no longer asserts, and the step still reports 658 of 658. Can it be taken without the tool? Yes, in the shape this repo already uses for a generated doc: `docs/diataxis/reference/http_routes.md` is generated from `router.rs`, and a gate step fails when it is stale. The same shape could run the examples of one page. There is nothing to run today: the Diátaxis docs hold 20 fenced blocks, 19 of them Mermaid diagrams and the twentieth an illustrative Rust fragment. So the first candidate is a new page of worked examples for one feature, not an existing doc.

**R14, the pinned clock.** What it gives: a test can fix "now" and replay it, which is what AgNesse's `now` row and seed do. In this repo, a game name is dated from `Utc::now()` (`src/domain/model/utils/game_name.rs`), a Message timestamp is `Utc::now()` (`src/domain/model/message.rs`), and the storage rows stamp `Utc::now()` in five adapter files, one of them twice. A test that needs the clock to be a particular instant cannot write it. Can it be taken without the tool? Yes: a clock port in `src/application/ports/`, wired in `bootstrap`, faked in test support. That is not AgNesse's invention, but its `now` cell is the evidence that a test language should own the clock.

**R14, the domain generator vocabulary.** What it gives: strategies that already exist and already shrink: `partition` (split a total into N non-negative parts), `span` (a start and a length), `monotonic … reset` (a meter that may drop and keeps its running total), `money` at a fixed scale, DST boundaries, and `string:adversarial` (quotes, injection, markup, a combining mark, a right-to-left mark, an emoji, a zero-width character). In this repo the natural homes are `HistoryCut` (a budget split), `TokenBudget` (a meter), and `sanitize_for_prompt` / `sanitize_prompt` (adversarial text, today a hand-listed set of edges). Can it be taken without the tool? Yes: a `proptest` strategy module, no new dependency.

**R17, secret masking.** What it gives: a value that never appears in a result. In this repo a failing `assert_eq!` on `LlmConnection` prints `api_key`, because the struct derives `Debug`. Can it be taken without the tool? Yes: a redacting `Debug`, low cost.

**R22 and R27, selection.** What it gives: run only last run's failures, and run only the tests that cite one spec. Both are `build.py` steps in Python, using the JUnit report and the tag parser that already exists. No JVM.

**R19, an empty test.** What it gives: a page that asserts nothing fails. Here a tagged test that asserts nothing still counts as coverage, and only the mutation run would show it. Can it be taken without the tool? Only as a guardrail over tagged test bodies, which is a guess that needs the owner's judgement.

## 4. Overlaps, head to head

Each block names the measures, then the winner.

### R4: executable documentation

| Measure | AgNesse | This repo |
|---|---|---|
| Who can read and write it | the owner or an agent, in a browser or an editor; tables are the syntax | the owner or an agent, in Markdown; a Rust test is the executable part |
| Is a spec and its test the same text | **yes, by construction** | no: prose plus a tag, proven only to pair |
| How a failure reads | the failing cell, red, with actual vs expected | the Rust assertion message, which states the rule, plus a backtrace and the JUnit entry |
| How strong the check is | each example runs; the guide's examples are the suite (503 cells) | 658 scenarios across 32 specs, each mapped to a tier-1 or browser test, 0 gaps |
| Breadth | 20 guide pages plus 189 other pages | every route and every browser surface |

Verdict: **AgNesse wins on "same text"** and that is the whole point of the capability. This repo wins on breadth and on a failure that states the rule. Recommendation in §6: take the *mechanism* (run the examples), not the tool.

### R14: properties

| Measure | AgNesse property table | `proptest` here |
|---|---|---|
| Expressiveness | a fixed cell language; cannot call Rust types | any Rust strategy, composed freely |
| The code under test | a fixture that speaks Slim strings | the function, in process |
| Shrinking | built in per generator; 32-step cap | built in; no cap; its own shrinking tree |
| Determinism | seed shown and replayable; `now` pinned and replayable | a failing case can be saved to a `proptest-regressions` file, but none exists here, and no test sets a seed (only `ProptestConfig::with_cases`); clock not controllable |
| Domain generators | ready: money, partition, span, monotonic, record, DST boundaries, adversarial strings | must be written; `proptest`'s own vocabulary is generic |
| Readability by the owner | high | needs Rust |

Verdict: **this repo wins on strength and loop; AgNesse wins on the pinned clock and on the domain vocabulary.** Take those two, not the table.

### R15 and R16: sequences and races

| Measure | AgNesse `sequence`/`threads` | `tests/http/races.rs` |
|---|---|---|
| What it explores | drawn command sequences, and for `threads`, a set of interleavings | the interleavings a person wrote |
| Determinism | seeded, but a race is re-run 3 times because it may not show | a `ModelHold` blocks the narrator at a chosen point; the same run every time |
| What a failure says | the drawn prefix and branches, the returns, and "no serial order"; shrunk | the assertion message, the state, and (browser tier) a screenshot, DOM and logs |
| Strength of the check | strong at finding an unknown bug, weak at proving its absence | strong at proving a known race is handled, silent about unknown ones |
| Cost of a false alarm | possible (a race that does not show) | none found in the repo's own runs |

Verdict: **AgNesse wins on discovery; this repo wins on reproduction.** Measured proof of the first: a one-line-per-thread seat race failed in 172 ms on a page I wrote; the repo has no test for a check-then-act reference implementation, because a hold cannot express "two branches".

### R17, R22, R24, R27: the smaller overlaps

- **R17 masking:** AgNesse wins (masking is part of the result format). This repo masks a key in one log line only.
- **R22 rerun-failures:** AgNesse wins (one flag, a file written by every run). This repo has `--fail-fast` and a JUnit report, but no step that reads the failures back.
- **R24 MCP:** AgNesse wins on the contract (measured 3 tools, 81/912/1 ms). This repo wins on what a result carries.
- **R19 an empty test:** AgNesse wins on "a test page that asserts nothing cannot pass" (measured: `status: empty`, exit 1). This repo's `spec-coverage` accepts a tagged test that asserts nothing, and only the mutation run would show it. This repo wins on the table's own readability.
- **R27 tag filters:** AgNesse wins on selection; this repo wins on proving the tag↔test link.

### Where this repo is simply better

R1, R2, R3, R5, R7, R9, R10, R11, R12, R13, R18, R21, R23, R25, R26, R28. The reason is the same in most of them: the repo's tests are typed Rust in the same process as the code, run by one gate that also compiles, lints, checks layers and measures coverage, with 0.36 s to prove the spec link and 3.2 s to re-run one HTTP test. AgNesse replaces all of that with a JVM, a fixture layer, and string dispatch. Its own Rust Slim server cannot reach engine code (known: `slim/rust/src/lib.rs`).

## 5. The cost of each switch or addition, apart from the comparison

Costs are guessed unless a measurement is named.

| Row | The switch or addition | Cost |
|---|---|---|
| R1–R3, R5–R13, R15, R16, R18–R21, R25, R26 | Adopt the page model or the table runner | A JDK 21 (198 MB download; 12 MB jar), a Gradle build (1m53s measured in ticket 01), a Slim server for the target language (none reflects into Rust), a fixture layer for every HTTP concern, and a wiki root kept in step with `tests/`. Every test would exist twice until the Rust test is deleted. **High.** |
| R4 with the tool | The guide becomes the suite | The same as above, plus the guide rewritten as pages. **High.** |
| R4 without the tool | A `build.py` step that executes the fenced examples of one doc | One Python script plus a marker convention in the doc, and the doc's examples must be runnable without a network. **Medium.** |
| R14 clock | A clock port | A trait in `src/application/ports/`, wiring in `bootstrap`, a fake in `src/test_support/`, and an edit at the 17 `Utc::now()` sites. Touches the architecture guardrails. **Medium.** |
| R14 vocabulary | A `proptest` strategy module | New strategies for partition, span, monotonic meter and adversarial text, plus tests. One file, no dependency. **Low-medium.** |
| R17 masking | A redacting `Debug` | One type change and a test. **Low.** |
| R22 rerun | A `build.py rerun-failed` step | Read the JUnit report, map test names to `test-pattern` arguments, handle the browser tier's separate slot. **Low-medium.** |
| R27 spec-tests | A `build.py spec-tests <spec>` step | Reuse the tag parser of `scripts/validate_feature_spec.py`, emit names for `test-pattern`. **Low.** |
| R24 MCP | A Rust MCP server over the build | An MCP server, 3 tools, tests, and a decision about what a "run" is (a step? a tier?). **Medium-high.** |
| R15/R16 | Model-based and concurrent sequence testing | A model, a command language, a fixture that can call the engine in several threads, and a decision on the state-machines map. **High.** |
| R8 | A baseline-style data file for near-identical cases | A convention only; no code. **Low.** |

Two costs never enter the "better" column: the JVM, and the licence. They are decision inputs, which is why R29 sits in the table as a fact.

## 6. Recommendation per row

Labelled as recommendations; the owner decides.

| Row | Recommendation | The smallest step, if taken |
|---|---|---|
| R1, R3, R5, R7, R12, R13, R21, R25, R26 | **Reject.** The repo's solution is better, or the capability serves a wiki this repo does not have. | — |
| R2, R9, R10, R11, R19, R23, R28 | **Reject.** The repo's solution is better on strength, or on a failure that names the rule. | — |
| R4 | **Take the mechanism, not the tool.** This is the strongest finding of the ticket: AgNesse's solution is better on "same text". | A `build.py` step that runs the fenced examples of one doc, starting with one page of worked examples for one feature. |
| R6 | **Defer.** Take it only if the owner wants examples as data. The repo already has the shape in `measured_answers.json`. | A JSON case list for one pure function, read by its test. |
| R8 | **Note only.** The baseline-shortening idea is good formatting with no home yet. | — |
| R14 | **Take two parts: the clock port and the domain strategies. Reject the table.** | (a) The clock port. (b) A `proptest` strategy module with partition, span, monotonic and adversarial text. |
| R15, R16 | **Defer to the state-machines map.** The discovery advantage is real (measured), but the price is a model and a fixture layer, and `proptest-state-machine` covers only the sequential half. Do not build a Slim server. | A decision on D1 of the overlap pack. |
| R17 | **Take the masking.** Small, and a real leak today. | A redacting `Debug` for `LlmConnection`. |
| R18, R20 | **Reject.** The repo's expression language and its `--fail-fast` cover it. | — |
| R19 | **Reject the table shape. Note the good part:** a page with no assertion fails. A guardrail that each tagged test asserts something would carry that idea, but `spec-coverage` has no view of a test body, and the mutation run already finds it. | A guardrail check on tagged tests, if ever. |
| R22 | **Take the rerun idea.** | A `build.py rerun-failed` step. |
| R24 | **Defer.** AgNesse's contract is better on its measure, but the gain is small beside a new server, and the log already carries more. | A Rust MCP server, if ever. |
| R27 | **Take the selection idea.** | A `build.py spec-tests <spec>` step. |
| R29 | **Reject as a dependency.** A fact for the owner, not a capability. | — |

No row recommends adopting AgNesse itself. Five small takes (R4's mechanism, R14's clock, R14's strategies, R17's masking, R22 and R27's selection) need no JVM, no new dependency except the existing `proptest`, and each is a step this repo's own conventions already support.

## 7. Questions for the owner

1. R4 is the capability where AgNesse's solution is most clearly better. Do you want documentation that cannot drift, even though this repo's doc rule says the code and the specs are the complete record? If yes, which page holds the first executable example?
2. Is a JVM in the build acceptable at all? `statechart-models` left this open and it decides every "with the tool" path.
3. Is a clock port in `src/application/ports/` worth 17 call-site edits, for deterministic time in tests? (R14)
4. Should `LlmConnection` mask its key in `Debug`? That is a test-output leak today. (R17)
5. Do you want a "run only the failures" and a "run the tests that cite this spec" step in `build.py`? (R22, R27)
6. Should the discovery result of R15/R16 (a sequence with threads found a seat race in 172 ms) go to [the next state machines](../../../_closed/state-machines-next/map.md) as evidence for D1, rather than to this map?
7. Of the five small takes, which, if any, become tickets on this map?

## Answer

AgNesse has 28 capabilities, across pages, 14 table types, a cell language, a runner, a result document, an MCP server and a browser wiki, plus one fact about the project itself. This repo's solution is better in full on 16 of the 28. AgNesse's solution is better in full on 2 (R4, a guide that is the suite; R8, the baseline table shape) and better on a named measure in 10 more (R6 examples as data, R14 the pinned clock and the domain generators, R15 and R16 sequence and race discovery, R17 secret masking, R19 refusing an empty test, R20 a partial report on stop, R22 rerun-failures, R24 the MCP contract, R27 tag selection).

The four measures where AgNesse is clearly ahead, each with the measurement: **a guide the suite proves** (the 20 pages of its guide suite pass as tests in 28.6 s, so the text you read is the text that runs, while this repo proves only that 658 scenarios each have a tagged test and nothing parses the Gherkin); **a pinned, replayable clock in a property** (this repo calls `Utc::now()` at 17 production sites and injects no clock); **a ready domain generator vocabulary** (`partition`, `span`, `monotonic … reset`, adversarial text) with shrinking already written; and **sequence-with-threads discovery** (a check-then-act seat race caught and shrunk in one page, 172 ms, where this repo has hand-written races only). Secret masking, `--rerun-failures` and tag filters are smaller wins on the same principle.

Adopting the tool is still not worth its cost: a JVM, a Slim server that cannot reflect into Rust, a fixture layer, and a second source of truth. Take the mechanisms without the tool: an executable-doc step, a clock port, a domain strategy module, a redacting `Debug`, and two small `build.py` selection steps.

## Sources

| Source | Read on | How it was read |
|---|---|---|
| `README.md@091a89c` (732 lines) | 2026-12-11 | in full |
| `AgNesseRoot/AgNesse/UserGuide.md` and `SuiteAcceptanceTests/SuiteUserGuide.md` plus its 20 pages (1,022 lines) | 2026-12-11 | in full: FrontMatter, Define, Include, Scenarios, Path, Contents, Alias, JavaSlim, Property (386 lines), Sequence (193), PythonSlim, CommandLine, Mcp, JsonErrors, RenameSource, UserGuideRenders |
| `src/agnesse/mcp/ToolCatalog.java`, `McpServer.java`, `WikiTools.java` | 2026-12-11 | tool schemas, dispatch, run id lifetime |
| `src/agnesse/results/results.schema.json` | 2026-12-11 | in full |
| `src/agnesse/fixtures/` (24 files), `src/agnesse/responders/` | 2026-12-11 | file lists, `ResponseRequester`, `McpSession`, `CommandRun` |
| `build.gradle`, `CONTRIBUTING.md`, `LICENSE.txt`, `.github/` | 2026-12-11 | toolchain, coverage floors, removed-name check |
| Its own suite and my trial pages (`/tmp/cap04-wiki/`), jar from `build/libs/` | 2026-12-11 | measured runs in §1 |
| Chronicler: `tests/STRATEGY.md`, `docs/AGENTS.md`, `docs/specs/actions.md`, `scripts/validate_feature_spec.py`, `scripts/validate_docs.py`, `build.py`, `Cargo.toml`, `src/domain/model/settings.rs`, `src/bootstrap/wiring.rs`, `src/test_support/`, `tests/http/races.rs`, `src/application/agents/memory/agent_tests.rs` + `measured_answers.json`, `docs/diataxis/reference/http_routes.md` | 2026-12-11 | the parts named in the table |
| Ticket 01 pack (`assets/research-agnesse.md`) | 2026-12-11 | facts only: JDK, jar size, Gradle time, its suite at 113,792 ms (I re-measured 63,412 ms warm); no verdict inherited |
