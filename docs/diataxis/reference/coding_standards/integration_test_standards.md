---
diataxis: reference
title: Integration Test Standards
---

Integration tests live under `tests/`, split into binaries by fixture weight.
`tests/STRATEGY.md` holds the tiers, the rules for where a test goes and the
UI placement rule. Each pattern below names an exemplar: read the exemplar for
the current API shape. This doc keeps only the rules that an exemplar cannot
state, and the rules of the browser tiers.

## Pattern 1 — SQLite `:memory:` app through `TestAppBuilder`

**Purpose.** Test an application collaborator through the production wiring.
`TestAppBuilder` (`src/test_support/test_app_builder.rs`) opens the production
SQLite backend on `:memory:`, so records persist through transactions as they do
in production.

- Read state through `state.game_view_query`. Take the Game through
  `test_support::active_game_of(&state)`.
- Injected `JobDeps` are rebound to the builder's storage. Pass the same
  shared `Storage` through `.storage(...)` when the test changes storage that the
  Job reads.
- A test that seeds its own storage and skips the builder's seeding names the
  active Game: `.skip_seeding(true).active_game(game_id)`.
- Start a Job through a request on the builder's router. Call a collaborator
  directly only for a method that no request flows through, such as the
  lifecycle of `GameCatalogue`, the writes of `GameWriter` and the reads of
  `GameViewQuery`.

**Exemplars.** `tests/http/retrigger.rs`, `tests/http/games_create.rs`.

## Pattern 2 — Real `TestServer` process

**Purpose.** Spawn the `chronicler_engine` binary on a file-locked port, drive
it through Playwright or HTTP, and tear it down at test exit. This is the only
end-to-end process shape. A tier-3 test is an `async fn check_*(page, port)`.
A `run_*` helper of the module passes it to `FullStackRunner::run`
(`tests/browser/support.rs`), and a balanced batch test in
`tests/browser/runners.rs` calls those helpers, so a batch shares one Chromium.
Each check starts its own `TestServer` and opens its own page. An engine is
never shared between checks: Settings, Connections, role health and Autoplay
runs are engine-wide.

- Poll real conditions with the helpers in `tests/test_utils/wait.rs`. Never use
  a fixed `sleep`.
- `TestServer::Drop` kills the child, releases the port lock and deletes the DB
  file, so a test does no manual teardown.
- The browser tests need Node 18+ and `npx playwright install chromium`.

**Exemplars.** `tests/browser/*.rs`. `tests/llm/flow_llm_tests.rs` drives
`TestServer` and Chromium without `FullStackRunner`.

## Pattern 3 — Storage-direct round-trip

**Purpose.** Exercise a `Storage` method against a real SQLite backend, with no
`Job` and no application collaborator. `create_test_storage(game_id)`
(`tests/helpers/fixtures.rs`) pre-seeds the games row so FK-bearing tables
accept inserts. A case that needs no seeded row uses
`test_support::empty_sqlite_storage()`.

**Exemplar.** `tests/storage/*.rs`.

## Pattern 4 — HTTP one-shot

**Purpose.** Dispatch one `Request` against a `TestAppBuilder` router through
`tower::ServiceExt::oneshot`. There is no listening port. This is the dominant
HTTP test shape.

**Exemplars.** `tests/http/settings.rs`, `tests/http/games_create.rs`.

## Pattern 5 — Failure injection through storage overrides

**Purpose.** Test that a storage failure propagates through the layer above it.
`Storage::with_failure` fails one method. `Storage::with_test_failures()` gives a
handle that sets and clears a failure in the middle of a test.
`TestOverride::internal` models an unexpected runtime error and
`TestOverride::config` models an input-validation failure. The two map to
different `EngineError` arms.

**Exemplars.** `tests/http/settings.rs`, `tests/http/games_settings.rs`.

## Pattern 6 — Bootstrap `run(Args)`

**Purpose.** Exercise the production `bootstrap::run(Args)` entry point and
observe the SQLite file that it opens. This is the only tier that reaches the
CLI startup path.

`run` opens the database that `Args.db` names. Give each test
its own temporary folder (`args_with_own_db`). A shared file makes two runs create
the base schema at once ("table games already exists"), and the journal files of
concurrent runs give a transient "disk I/O error".

**Exemplar.** `tests/bootstrap/run_branches.rs`.

## Pattern 7 — Guardrail walker self-tests

**Purpose.** Test a guardrail walker (a `check_*` function) with paired cases. One source string
violates the rule, and the case states the violation count and message fragment.
One source string does not violate the rule, and the case states an empty set. The rules and their self-tests live in
`tests/infrastructure/guardrails/`.

**Exemplars.** `structure_tests.rs`, `free_fn_tests.rs`.

## Browser tests

`tests/STRATEGY.md` places a UI test at tier 1, 2 or 3. These sections hold
worked examples of its questions and the rules of the two browser tiers.

### Worked examples of the placement questions

| Question asked | Answer | Tier | Example |
|---|---|---|---|
| Is the outcome a domain outcome? | yes | 1 | A GET of `/fragment/games/{id}/settings` asserts that the stored Game settings render selected (games.md 20.37). |
| Would a fake server change the behaviour? | no | 2 | The palette is a document-level `input` listener on the shipped shell. This test needs only the shell, `assets/index.html` (browser_slash_menu.md 31.1). |
| Would a fake server change the behaviour? | no | 2 | `showEditForm` and `cancelEdit` are client JS acting on the canned entry's structural elements (browser_story_log.md 30.2). |
| Would a fake server change the behaviour? | yes | 3 | The select's `change` must reach the server, and a reload must show the persisted tense (browser_worlds.md 29.2). |
| Would a fake server change the behaviour? | yes | 3 | The chain's result is real stored preset state (browser_prompt_presets.md 28.1). |

### Layout-only checks

A check that asserts only computed style, size or position goes in
`tests/browser/stub/layout.rs`. It has no spec scenario. Most checks measure
the fragments of the stub server. A few build their own markup with client-side
JS. **Check:** review-only.

### The upkeep of the stub tier

The stub server renders some fragments through the real Askama templates. It
serves the rest from `tests/test_utils/stub_fixtures/`. A canned fragment can
drift from its template, and regenerating it is the upkeep of this tier. The
fixture keeps the structural elements that the shipped client JS addresses.
So a change to only one side fails the stub-tier test on a missing element.

A stub-tier test asserts the behaviour of the client. A test that asserts the
content of a canned fragment belongs a tier higher. **Check:** review-only.

### Readiness gates

In a tier-3 test, interact through the htmx-settle helpers in
`tests/test_utils/htmx_settle.rs`, or their wrappers in
`tests/test_utils/browser.rs`. **Check:** `guardrails`.
`check_browser_interactions_use_htmx_settle` fails a raw interaction call in a
`tests/browser/` file outside `stub/`. A line that ends in
`// settle-guard-exempt: <why>` is exempt.

At every tier, wait on an htmx-settle helper or a DOM condition. The page
asks `GET /changes` every second, so `networkidle` never settles.
**Check:** review-only.

### Convergence check

Every stub check and every tier-3 check ends with the convergence check
(`assert_screen_converged`, `tests/test_utils/convergence.rs`).
`StubRunner::run` and `FullStackRunner::run` run it after the check, before the
page is reset or closes. The check waits until the page is quiet. Then it compares each visible
part with a fresh `GET /screen?parts=<name>`, and it fails with the part, the route
and a short diff. It also checks that each part of a closed tab is empty, and
that each part element has the attributes of the shell. Three things are exempt from the attribute check: the focus fallback, the
story-log edit lock, and the Rewrite panel's `hidden` and
`data-rewrite-message` attributes.

The comparison drops what a load keeps or skips by design: the attributes that
`data-keep` names, the htmx classes, and the story-log
entry in edit (`data-editing`).

`StubRunner::run_without_convergence` is only for a check that leaves the page
unable to match a fresh render on purpose, for example with a stopped server.
That check gives the reason. **Check:** review-only.

## Cross-cutting rules

### 1 — Port locks under `/tmp`

`get_available_port(min, max)` (`tests/test_utils/server.rs`) claims a port in
3010–3050 with a lock file under `/tmp/chronicler_test_ports/`. The lock
directory stays under `/tmp`, not `target/`, so that a concurrent `cargo build`
cannot see stale locks. A test that binds an OS-assigned port (`127.0.0.1:0`)
stays out of the range.

### 2 — Mock connections go in before the engine starts

`TestServer::new_with_mock` writes the Settings row into the new database file
before it starts the engine. The row holds the Settings of `data/settings.json`
and a Mock connection. The Mock connection is the narrator and the quantifier.
The engine seeds Settings only when no row exists, so it keeps that row.

Seed before the start, and never while the engine runs. The engine holds the
file for its lifetime, and a second writer would collide with it. A test that
needs a connection during the run adds it through `/connections/add`, as
`inject_silent_narrator` does. Use `TestServer::new` when the test needs real
env-var configuration.

### 3 — Debug a browser test

`HEADED=1 SLOW_MO=500 python build.py test-pattern <name>` runs one browser test
in a visible window. Both variables default off.

### 4 — Failure diagnostics

`capture_failure_state` writes a screenshot to `tmp/screenshots/` and a DOM dump
and engine log tails to `tmp/test_diagnostics/`. A wait helper that asserts a
terminal condition captures and then panics. Never catch that panic: a returned
`Err` suppresses the dump. A polling helper that returns a value does not
capture. `tests/test_utils/wait.rs` holds the list.

### 5 — The scripted model

A tier-1 test scripts every model call its Job makes. `ScriptedModel`
(`src/test_support/scripted_model.rs`) is a strict, holdable `LlmProvider`.
Entries are keyed by role, so a test does not depend on the order in which the
roles interleave. The app wiring runs the production Agents on the script, so a
tier-1 Job runs the real Quantifier and the real Options agent.

- A call that the test did not script fails the test.
- A scripted entry that no call used fails the test when the fake drops. Mark an
  entry that a stop or a cancel can skip with `.optional()`. No switch relaxes
  the whole script.
- `ScriptedModel::hold(role)` keeps the next call of that role until
  `release()`. This is how a test makes a Game busy with a real Job
  (`tests/http/races.rs`).

`MockBackend` is the lenient runtime provider that dev runs and most browser
tests use. Browser tests that must hold a call, fail it, or script an exact
Draft or Quantifier report wire `FakeModel` (`tests/test_utils/fake_model.rs`)
as a Connection through `/connections/add`.

### 6 — Real-LLM tests

The tests in `tests/llm/` are `#[ignore]`d and also return early when the key
of their provider is not set: `OPENROUTER_API_KEY` or `OPENCODE_GO_API_KEY`.
`python build.py --llm-only` runs them. CI does not run them, so run
`--llm-only` once with both keys after a change to
`src/application/prompting/`, `src/adapters/driven/llm/` or LLM-parsing code.

### 7 — XSS regression

A test of a renderer that puts user data into HTML keeps its escaping
assertion. Do not delete an XSS assertion with no replacement. Do not move it
out of the scenario or the unit test that sees it.

## Document References

- `tests/STRATEGY.md` — the tiers, the unit-test rules, and the placement rule.
