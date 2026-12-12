# Research: what AgNesse is, and how this repo could use it

Ticket: [01-research-agnesse](../issues/01-research-agnesse.md).
Chronicler commit read: `8d8edccdb4` (HEAD, 2026-12-11).
AgNesse commit read: `091a89c470236e942264fd1fd6b5a02a85834011` (2026-11-24), clone at `/tmp/research/agnesse/` (shallow, depth 50).

Every claim below carries one of **known**, **inferred** or **guessed**. A known claim cites a path at the commit above, or a URL with the date it was read.

## 1. What it is

### Purpose

**Known.** AgNesse is a Slim acceptance-test wiki for an agent. It is a cut-down fork of FitNesse: pages are files, a run returns JSON, and there is no test history. Source: `README.md@091a89c`, first paragraph and "Theory of operation". The wiki guide says the same thing in the wiki's own words: `AgNesseRoot/AgNesse/UserGuide.md@091a89c`.

**Known.** There is one test system, Slim. A page that defines `TEST_SYSTEM` is an error. There is no plugin loader and no authentication. `README.md@091a89c` §Slim, plus the deleted names in `config/removed-names.txt@091a89c` (149 lines, e.g. `fitnesse.reporting.history`, `Jsr223`, `nashorn`).

### The page format

**Known.** A page is a Markdown file with JSON front matter, in a folder tree under the wiki root. `AgNesseRoot/AgNesse/UserGuide.md` is the wiki page `AgNesse.UserGuide`. Front matter keys are `type` (`test`, `suite`, `static`, `test-adjunct`), `tags`, `help`, `prune`; an unknown key is an error. `README.md@091a89c` §Pages, §Front matter.

**Known.** A Slim table is a bare GitHub-flavoured Markdown table whose first header cell is the table type and fixture name, for example `| decision:Division | | |`. Commands that are not tables go in fenced ` ```agnesse ` blocks: `define`, `include`, `scenarios`, `path`, `contents`, `alias`. `README.md@091a89c` §Pages.

**Known.** A run assembles one document per page: `ScenarioLibrary`, `SuiteSetUp`, `SetUp`, the page and its `include` blocks, `TearDown`, `SuiteTearDown`. The page's own tables then become Slim instructions. `README.md@091a89c` §How a page runs, §Test pages and test-adjunct pages.

**Known.** The rule "every test page must pass on its own" is explicit: a page that only passes after a sibling ran is a mistake. Shared state goes in `SetUp`/`SuiteSetUp`, shared scenarios in `ScenarioLibrary`. `README.md@091a89c` §Every test page must pass on its own.

### Table types

**Known.** The registered types, all in `README.md@091a89c` §Table types and §Symbols and cell conventions:

| Type | Header | What it checks |
|---|---|---|
| decision | `decision:`/`dt:`/bare name | one row of setters, then getters; output columns end `?` or `!` |
| dynamic decision | `ddt:` | `set(column, value)` / `get(column)` for data-keyed columns |
| baseline decision | `baseline:` | first data row is the base; empty cells copy it |
| query, subset query, ordered query | `query:` etc. | a returned record set, as a set, a subset, or in order |
| script | `script` | a sequence of actions on one actor; keywords `start`, `check`, `ensure`, `reject`, `show`, `note`, `$name=` |
| scenario | `scenario` | a reusable script fragment, called by a later row |
| table | `table:` | the whole table body to one `doTable` method |
| import, library, comment | `import`, `library`, `comment` | support tables, not assertions |
| property | `property:` | one claim over generated inputs, counted as one assertion, with seed and shrinking |
| sequence | `sequence:` | one model over generated command sequences, with `when`/`next`, invariants, optional `threads` for a linearizability search |

**Known.** The property and sequence types are a generator language on the wiki side: `int`, `string`, `list of`, `one of`, `decimal`, `money`, `pattern`, `all of`, dates and times, `span`, `partition`, `monotonic`, `record`, with seed recall and shrinking. A sequence table's rows are ordinary strings, so the same table runs on every shipped Slim server. `README.md@091a89c` §Property tables, §Sequence tables.

### How a run works

**Known.** The protocol is `Slim -- V0.5`: a list of instructions out, a list of results back, each message a six-digit length, a colon and the bytes. Port `1` means stdin/stdout, any other port is a socket on `127.0.0.1`. `README.md@091a89c` §Slim, and `slim/rust/src/lib.rs@091a89c` (module doc, `read_message`, `drive`).

**Known.** The Slim process is chosen by wiki variables on the page or an ancestor: `COMMAND_PATTERN`, `TEST_RUNNER`, `SLIM_PORT`, `SLIM_HOST`, `SLIM_FLAGS`, and `path` blocks. A command-line flag does not override them. `README.md@091a89c` §How a page picks its server.

**Known.** AgNesse ships Slim servers in other languages, and they are used by its own suite: `slim/go`, `slim/rust`, `slim/ts`, `slim/clj`, plus `AgNesseRoot/files/agnesse/tiny_slim.py`. `AgNesseRoot/AgNesse/SuiteAcceptanceTests/SuiteSlimTests/UnknownMethod.md@091a89c` sets `COMMAND_PATTERN` to `python3 …/tiny_slim.py`, `go -C slim/go run .`, `cargo run --quiet --manifest-path slim/rust/Cargo.toml --` and `node --experimental-strip-types slim/ts/slim.ts`.

**Known and important for this repo.** The Rust Slim server is a *simulation*, not a reflective fixture host. It has no way to call arbitrary Rust code. `slim/rust/src/lib.rs@091a89c` dispatches a call on a hardcoded set of method names (`plain` → `plus`, `wide`, `scale`, `flag`, `hello`, `endIsAfterStart`, `kind`, `initial`, `day`, `shade`, `join`, `label`) and on a hand-written `Seat` model with fields `phase`, `seats`, `race`, `word`, `class_name`. Its `Cargo.toml` has one dependency (`regex`). It exists to satisfy the wiki's own acceptance pages, not to test a Rust program.

**Known.** AgNesse ships no fixture that calls an outside HTTP service. `src/agnesse/fixtures/` holds 24 fixtures, and `ResponseRequester.java@091a89c` builds a `MockRequest` against the wiki itself, not a socket client. A page can therefore drive the wiki, not an arbitrary web app, without new Java fixture code.

### CLI and MCP surface

**Known.** `-c Wiki.Path?test` or `?suite` runs one page or one suite and prints JSON, `-b file` writes it to a file, and the process exit code is the number of failing pages. With `-c` and no port, the run uses port 9123. `--rerun-failures` points at `.agnesse/last-failures.json` or at a results document. Source: `README.md@091a89c` §Command line.

**Known.** The results document has `"schemaVersion": 1`, a `run` object with `pages`, each page with `counts` (`right`, `wrong`, `ignored`, `exceptions`, `tableFailures`) and `blocks`, each block with rows and cells that carry `actual`, `expected`, `status` and `error`. Measured on a real run (see §4), and recorded outputs live in `checkpoint/phase7/*.json@091a89c`.

**Known.** `-mcp` speaks MCP on standard input and output, with three tools: `list_pages`, `run`, `get_results`. `run` takes a wiki path, optional `tags`, `excludeTags` and `rerunFailures`. A run's results are kept in that process until it exits. `README.md@091a89c` §MCP; `src/agnesse/mcp/ToolCatalog.java@091a89c`.

**Known.** The HTML result page and the JSON document come from the same run: `?test&format=json` and `?suite&format=json`. `README.md@091a89c` §Browser wiki.

### Maturity and runtime

**Known.** Licence: Common Public License 1.0, unchanged from FitNesse (`LICENSE.txt@091a89c`; `README.md` §Credit and license). GitHub reports `'license': {'spdx_id': 'NOASSERTION'}` for the repository (api.github.com/repos/unclebob/agnesse, read 2026-12-11).

**Known.** The GitHub API, read 2026-12-11, reports: created 2026-11-11, last push 2026-11-24, 26 stars, 2 forks, 38 open issues, one release (`20261120`, published 2026-11-21), not archived, 6,450 commits.

**Inferred.** Most of those 6,450 commits are FitNesse's own history, because the repository is a fork. The shallow clone (depth 50) shows a continuous cut-down campaign: commits named "Remove the unused PITest plugin", "Rename the SetUp fixture to StartTestAgNesse", `config/removed-names.txt` with "Phase 1 patterns are added in the commits that delete the names", and `checkpoint/phase7/`.

**Known.** Size: 556 Java/Groovy files under `src/`, 314 under `test/`, 4 under `buildSrc/`. 314 wiki pages: 222 `test`, 31 `suite`, 28 `test-adjunct`, 33 `static` (counted with `grep '"type"' AgNesseRoot --include=*.md`).

**Known.** Runtime: Java 21, from the Gradle toolchain in `build.gradle@091a89c` (`JavaLanguageVersion.of(21)`) and `README.md` §Build. The Gradle wrapper pins 9.9.1 (`gradle/wrapper/gradle-wrapper.properties@091a89c`). Measured sizes and times are in §4.

**Known.** The build has the quality gates of a maintained project, not a demo: JaCoCo with per-package line and branch floors that "may rise and must not fall", `verifyRemoved` over `config/removed-names.txt`, and `verifyNoIgnoredTests` (`build.gradle@091a89c`, lines 258-380).

**Guess.** Effort per month: one author (Robert commits directly to `master`, `CONTRIBUTING.md@091a89c`), one release in the 13 days the fork existed at this commit. A single-author tool at this age is a real risk for a build it gates.

## 2. How it could be used here

Four candidate uses. For each: what it adds or replaces, the cost, and fit with `VISION.md`.

`VISION.md@8d8edcc` says nothing about tests, so no candidate breaks the vision. The fit question is with the repo's own conventions: the spec-first test rule (`tests/STRATEGY.md`), `CONTEXT.md` vocabulary, and `AGENTS.md` "never bolt a feature on".

### A. `docs/specs/` scenarios become executable AgNesse pages

Sketch: each `docs/specs/<feature>.md` gains a sibling page whose tables call fixtures; running the page is running the scenario.

**What it replaces:** the Gherkin scenario text and, in part, `tests/http/`.
**Cost (inferred, from the sources above):**
- A JVM 21 in the build, plus a 12 MB jar, plus the Gradle build if we build it ourselves (§4). The `statechart-models` map already left "whether a JDK in the build is acceptable at all" open.
- A Slim server for Rust *or* Java fixtures, and fixtures that call the engine. No shipped server reflects into Rust code (§1), so this is new code either way.
- An HTTP-level fake LLM. Tier 1 fakes the LLM as an in-process port (`ScriptedModel`, `src/test_support/scripted_model.rs@8d8edcc`), not as a service. An external driver would need an OpenAI-compatible stub, which this repo does not have (only `src/adapters/driven/llm/transport/utils/client.rs` names `chat/completions`).

**Why it does not fit:** it makes a second source of truth. Today a scenario is prose plus at least one tagged test, and `spec-coverage` proves the pair (658 declared, 658 covered, 0.79 s — §4). An executable page would either replace the tag rule or drift from it. It also loses `ScriptedModel`'s strictness: a call the test did not script fails the test, a reply the test did not use fails the test, and `hold(Role::Narrator)` parks a Job mid-generation (`src/test_support/scripted_model.rs@8d8edcc`, `tests/http/races.rs@8d8edcc`). A Slim page cannot express a hold.

### B. An agent-written acceptance layer over the HTTP API

Sketch: an agent writes a page, runs `-c` or MCP `run`, reads the JSON, and iterates without touching Rust test code. That is AgNesse's stated purpose (a wiki "for an agent that writes pages and reads results").

**What it adds:** a second way to write a test, in a language the agent can edit as data rather than code, with results the agent can read as JSON.
**Cost (guessed, since nothing here measured it):** candidate A's cost, plus a way to start the real server with a scripted model. A fixture layer per HTTP concern (create a Game, POST an action, wait for idle, read a fragment) would be written in Rust or Java and kept in step with `tests/http/support/`. Timing and busy-state waits, which tier 1 does with `wait_settled`/`wait_idle`, would have to be rebuilt.
**Fit:** poor. It duplicates tier 1 in a weaker fake, and it adds a place where a spec could be bypassed. The repo already gives an agent a cheap loop instead: `python build.py test-pattern "<pattern>" --test-target http` (one test in 0.24 s after the build, §4), the log path on the first `Full build log:` line, and `python build.py spec-coverage` in 0.79 s.

### C. Borrow the table ideas only, with no adoption of the tool

Sketch: no JVM, no Slim server. Take two ideas:
1. **Decision and query tables as data for pure functions.** The repo's own candidate ground is `game_rules::apply` and `Encounters::check_condition` (`tests/STRATEGY.md` exception list), which already have `proptest` tests (`src/domain/model/utils/game_rules_tests.rs@8d8edcc`).
2. **A JSON run document that names each failing cell,** which the repo's nextest JUnit report also gives (`scripts/build_report.py`, `logs/build_history.txt`).

**What it replaces:** nothing.
**Cost:** near zero, and so is the gain, because both ideas are already here in some form: `proptest = "1.6"` in `Cargo.toml@8d8edcc`, used in 7 test files, and the JUnit report that `build.py` reads.
**Fit:** neutral. This is the honest "idea to borrow" answer, and the honest finding is that the borrow is empty.

### D. Take only the sequence-with-threads linearizability table

Sketch: no JVM in the build. Copy the *shape* of a `sequence` table with a `threads` row: draw a prefix, run N concurrent branches, and accept a result only if some serial order of the branches explains the returns, then shrink. `README.md@091a89c` §Sequence tables is the specification of that shape, and `slim/rust/tests/server.rs@091a89c` shows a server-side lanes instruction.

**What it adds:** a systematic check next to the hand-written race tests. Today the concurrency checks are hand-built: `tests/http/races.rs@8d8edcc` takes `model.hold(Role::Narrator)` and fires a second request, one test per known race.
**Cost (guessed):** a model, a command generator, a shrinker, and a way to run branches against the real engine. That is model-based testing of the busy registry and the Job loop, which the map already named as possible work (`state-machines-next` ticket 01 mentions `proptest-state-machine`).
**Fit:** the best of the four, but it is no longer AgNesse. It is a `proptest-state-machine` decision that the repo has not taken, and the earlier research ranked generated tests last ([02-tying-a-tla-model-to-code](../../../_closed/statechart-models/issues/02-research-tying-a-tla-model-to-code.md)) because it duplicates the tier it replaces.

## 3. Overlap with this repo

Each row is work that already covers ground AgNesse claims, so no one mistakes adoption for new coverage.

| Ground | Also in (this repo) |
|---|---|
| An executable spec with a numbered scenario per behaviour | `docs/specs/*.md`: 32 files, 658 declared scenarios in Gherkin prose (measured; `spec-coverage` reports 658 declared, 658 covered) |
| A proven link from each scenario to a test | 683 `SCENARIO:` tag lines under `tests/`; `scripts/validate_feature_spec.py`; the `spec-coverage` step in `build.py` (`tests/STRATEGY.md` §Spec scenarios, §SCENARIO tags) |
| A suite of acceptance tests over the HTTP surface | `tests/http/` (30 files, 521 tests in the `http` binary measured as "1 test across 1 binary (520 tests skipped)"), tiers in `tests/STRATEGY.md` |
| Browser-observed acceptance | `tests/browser/` (37 files, tiers 2 and 3). AgNesse has no browser surface at all (known: no browser fixture in `src/agnesse/fixtures/`) |
| A concurrency check on the same behaviour | `tests/http/races.rs` with `ScriptedModel::hold`; `ModelHold::wait_started`/`wait_taken`/`release` in `src/test_support/scripted_model.rs` |
| Property-based generation with shrinking and a seed | `proptest = "1.6"` in `Cargo.toml`, used in 7 files (for example `src/domain/model/utils/game_rules_tests.rs`, `src/domain/model/history_cut_tests.rs`) |
| A machine-readable result an agent can read | nextest's JUnit report and `scripts/build_report.py`; `logs/build_history.txt`; the `Full build log:` line in every `build.py` run |
| Choosing which tests to run on a change | `python build.py test-pattern "<pattern>" --test-target <name>`; `integration` (about 1-2 minutes per `build.py --help`); `browser` (about 4 minutes) |
| The history of tying tests to specs | [closed map `work/_closed/http-test-spec-mapping/`](../../../_closed/http-test-spec-mapping/map.md), and the spec-first rule in [Uncle Bob quality tools tickets 29-31](../../../_closed/unclebob-quality-tools/map.md) |
| Where a missing test shows | the mutation runs (`python build.py mutants start`, never a gate) — AgNesse has no mutation surface |

**Known gaps in that table.** AgNesse has no equivalent of the mutation run, no browser tier, and no architecture checks. This repo has no equivalent of AgNesse's in-wiki user guide that the suite proves (`README.md §User guide`: the guide pages are included from the suite, so guide and suite stay the same text). That last one is the one AgNesse idea this repo does not already have.

## 4. Optional trial

Run in `/tmp/research/agnesse/` at `091a89c`. Not wired into this repo, and no tracked file of this checkout was touched.

**Setup.** The host had no JVM (`java: command not found`, no `/usr/lib/jvm`), so I downloaded Temurin JDK `21.0.13.1+2` (198 MB, `api.adoptium.net`, 2026-12-11) into `/tmp/jdk/`. The Gradle wrapper then fetched Gradle 9.9.1 and the dependencies.

| Measurement | Result |
|---|---|
| `./gradlew --no-daemon standaloneJar` | BUILD SUCCESSFUL in **1m53s** (after the Gradle distribution and dependency downloads, which I did not time separately) |
| Standalone jar size | **12 MB** (`build/libs/agnesse-20261211-standalone.jar`); the plain jar is 2.1 MB |
| One page, `-c AgNesseSamples.DecisionDivision?test` | exit 0, **about 2 s** wall, JSON with 2 right cells and a logged Slim subprocess command |
| AgNesse's own acceptance suite, `-c AgNesse.SuiteAcceptanceTests?suite` | **113,792 ms** (`durationMillis`), 209 pages, **207 pass, 2 fail**, 1,721 right cells, 6 wrong cells, 13 ignored |
| The 2 failures | `SuiteSlimTests.ClojureRace` and `SuiteSlimTests.UnknownMethod` — both need a runtime this host lacks (`clojure`, `go`; `go version` → not found) |
| Cause of the `UnknownMethod` failure | **Known**: the failing cells are 2 of the rows of the second `script` block, which sets `COMMAND_PATTERN` to `go -C slim/go run .`. Re-running that page alone gave the same 2 cells, so it is deterministic here, not flaky |
| Cost of one JVM start per page | **Known**: the JSON's `servers` list shows AgNesse launching a JVM per page (`exitCode 143` on stop), each printing "Bootstrapping AgNesse…" |
| Ephemeral files | the run wrote `.agnesse/last-failures.json` in the clone (git-ignored); `git status --porcelain` stayed empty |

**For comparison, measured in this checkout at `8d8edccd` the same day:**

| Measurement | Result |
|---|---|
| `python build.py test-pattern "test_reset_clears_history_http" --test-target http` | exit 0; the test itself **0.239 s**, the step **56.49 s** of which 53 s was the compile; 124 s wall including a 66 s wait for the shared build slot |
| `python build.py spec-coverage` | exit 0, **0.79 s**, "658 declared, 658 covered, 0 gap(s), 0 orphan(s), 0 untagged, 0 unwired, 0 surface mismatch(es), quarantine 67/67" |

**Guessed.** AgNesse's own suite (114 s for 209 pages) is about the cost of this repo's whole `integration` tier (documented as "about 1-2 minutes"), and it covers one tool's own wiki, not a game engine.

## Recommendation

**Recommendation: reject the tool, and defer one borrowed idea. The owner decides.**

1. **Reject adoption (recommendation, from the evidence above).** AgNesse cannot reach this engine's behaviour without new code in the build: no Rust Slim server reflects into fixtures, no shipped fixture calls an outside HTTP service, and the tier-1 fake LLM is an in-process port that HTTP cannot reproduce. What is left is a second source of truth beside a spec-and-tag layer that costs 0.79 s to check and currently has 0 gaps.
2. **Do not add a JVM for this.** A JDK 21 plus a 12 MB jar plus a 1m53s Gradle build buys a 114 s suite with 2 environment-dependent pages at a 13-day-old, single-author commit. The `statechart-models` research already priced a JDK as a cost it would not pay by default.
3. **Borrow one idea, if any: the `sequence` table's shape** — prefix, concurrent branches, a serial-order search, then shrinking — as the specification for a `proptest-state-machine` check of the busy registry and the Job loop. That is a decision for the `state-machines-next` map, not an AgNesse ticket.
4. **The one thing AgNesse has that this repo does not**: a wiki guide that the suite proves, because the guide pages are included from the suite. If the owner wants the docs to be unable to drift from the tests, that is the idea worth a ticket; it does not need a JVM.

## Questions for the owner

1. Is a JVM in the build acceptable at all? `statechart-models` left this open and it decides this ticket on its own.
2. May a scenario have a second, executable form beside its `docs/specs/` prose, or must the spec stay prose with a `SCENARIO` tag and a Rust test (the spec-first rule)?
3. Would you pay for an HTTP-level fake LLM (an OpenAI-compatible stub server) so tests can run against a real engine process from outside Rust? It is the prerequisite of every "drive the API from a page" use, and this repo has none today.
4. Should the "guide the suite proves" idea, the `sequence`/threads idea, or neither become a ticket on this map?

## Sources

| Source | Read on | How it was read |
|---|---|---|
| `README.md@091a89c` (732 lines) | 2026-12-11 | in full |
| `CONTRIBUTING.md`, `agnesse.json`, `LICENSE.txt`, `settings.gradle`, `build.gradle` (`@091a89c`) | 2026-12-11 | relevant parts: toolchain, coverage floors, tasks, dependencies |
| `AgNesseRoot/AgNesse/UserGuide.md@091a89c` | 2026-12-11 | through the README's guide table and two included pages (`SuiteUserGuide/Mcp.md`, `SuiteSlimTests/UnknownMethod.md`) |
| `slim/rust/src/lib.rs@091a89c` (976 lines), `slim/rust/Cargo.toml`, `slim/rust/tests/server.rs` | 2026-12-11 | the dispatch of `make`/`call`/`callAndAssign`, the hardcoded method names, the `Seat` model |
| `src/agnesse/fixtures/` (24 files), `ResponseRequester.java`, `JsonBody.java` | 2026-12-11 | file list plus the two HTTP-shaped fixtures |
| `src/agnesse/mcp/ToolCatalog.java`, `WikiTools.java` | 2026-12-11 | tool names and the results lifetime |
| `.github/workflows/build-agnesse.yml@091a89c` | 2026-12-11 | in full |
| <https://api.github.com/repos/unclebob/agnesse> and `/releases`, `/commits` | 2026-12-11 | metadata, one release, 6,450 commits |
| Chronicler: `VISION.md`, `CONTEXT.md`, `AGENTS.md`, `tests/STRATEGY.md`, `tests/AGENTS.md`, `tests/http/reset.rs`, `tests/http/races.rs`, `src/test_support/scripted_model.rs`, `scripts/validate_feature_spec.py`, `build.py --help` (`@8d8edcc`) | 2026-12-11 | relevant parts |
| Chronicler maps: `unclebob-quality-tools/map.md`, `statechart-models/issues/02`, `statechart-models/issues/04`, `_closed/http-test-spec-mapping/map.md` | 2026-12-11 | relevant parts |
