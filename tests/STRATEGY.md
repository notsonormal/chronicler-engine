# Test strategy

This file holds the rules for placing a test and for writing a spec scenario.
Each rule ends with its **Check**: the `build.py` step that fails when the rule
breaks, or **review-only** when no step checks it.

## The tiers

**What a tier fakes** defines it. Each directory under `tests/` has one row,
and a subfolder without its own row takes the tier of its parent. The bold
rows are the tiers. The other rows are support code, or checks outside the
tier model.

| Directory | Tier | Faked | Real | Holds |
|---|---|---|---|---|
| `src/**/*_tests.rs` | **Unit** | the LLM port (`ScriptedModel`, or `MockBackend` in older files) | every module inside the program, SQLite `:memory:` `Storage` | the tests of what no spec test checks in the module beside it, and of the [exception functions](#unit-test-exceptions) ([where a test goes](#where-a-test-goes)) |
| `tests/http/` | **HTTP E2E (tier 1)** | LLM (`ScriptedModel`, one script entry per call) | axum router, SQLite `:memory:` storage | spec scenarios, asserted on [what tier 1 reads](#what-tier-1-reads) |
| `tests/http/support/` | support for tier 1 | — | — | request builders, seeding fixtures, HTML assertions, app wiring |
| `tests/browser/stub/` | **Stub browser (tier 2)** | the whole engine | stub server (real shell, real or canned fragments) + browser, one page per batch | client-side behaviour of the shipped JS |
| `tests/browser/` | **Full-stack browser (tier 3)** | LLM | browser + engine server | the full-stack hop: a client request whose effect is server state |
| `tests/storage/` | **Driven-adapter** | nothing | SQLite | the storage adapter facts that no spec test checks, such as a stored format or a refused write |
| `tests/bootstrap/` | bootstrap smoke | nothing | `bootstrap::run()` | startup branches that no spec test checks |
| `tests/data/` | test fixtures | — | JSON data files and test images | the test World, its Characters, the test Persona and the test images that a `--seed-dir tests/data` run seeds and serves |
| `tests/llm/` | real provider | nothing | an LLM provider | provider flows, `#[ignore]`d and run with `--llm-only` |
| `tests/infrastructure/` | architecture | — | source tree | `arch-lint.toml` layer rules |
| `tests/infrastructure/guardrails/` | guardrails | — | source tree | source and test structure rules |
| `tests/helpers/` | support for driven-adapter | — | — | storage fixtures shared by the `storage` binary |
| `tests/test_utils/` | support for the `http`, `browser`, `storage`, `bootstrap` and `llm` binaries | — | — | server, browser, htmx-settle, convergence and wait helpers, and the stub server |
| `tests/test_utils/stub_server/` | support for tier 2 | — | — | the handles that a test reads and moves on a running stub server |
| `tests/test_utils/stub_fixtures/` | support for tier 2 | — | — | canned fragments the stub server serves |

The directory sets the tier, not the test attribute. A `#[tokio::test]` in
`src/` is a unit test. **Check:** review-only.

## Where a test goes

1. **A behaviour that a player can see gets a spec test**, with its
   `SCENARIO` tag. The scenario lives in `docs/specs/`, and a test covers it
   at the tier that sees it. **Check:** `spec-coverage` checks that each
   declared scenario has a test. That a behaviour has a scenario is
   review-only.
2. **Spec tests are the main layer.** Write or keep a unit, driven-adapter
   or bootstrap smoke test for one of three things, and for nothing else:
   - a mutant that no spec test catches.
   - a fact that mutants cannot change and no spec test asserts, such as a
     stored format, a serde attribute or a data file.
   - the edge inputs of a function in
     [the exception list](#unit-test-exceptions).

   These cases are for code that the program runs. A function that no
   production code calls is dead code: delete it together with its tests.
   A test seam is the exception. A seam is a function that a test calls to
   set up or to read what it tests, for example `Storage::new_in_memory`.
   A seam carries `#[cfg(feature = "testing")]` or
   `#[cfg(any(test, feature = "testing"))]`, so a search for dead code can
   skip it.

   **Check:** review-only.
3. **A unit test lives beside its module.** It goes in the
   `<module>_tests.rs` file beside its module, in any folder. It calls the
   module's public interface. It replaces only the LLM port (`ScriptedModel`,
   or `MockBackend` in older files). Every module inside the program is real.
   **Check:** `test-structure` checks the file beside the module and its
   registration. The interface and the fakes are review-only.
4. **The mutation run shows where a test is missing.** Run it with
   `python build.py mutants start`. Each surviving mutant gets a test at the
   lowest level that catches it, or an `[[accepted]]` entry with its reason.
   **Check:** review-only. The mutation run is never a gate.

The coverage percentage is a diagnostic only. **Check:** review-only.

### Unit-test exceptions

These functions keep unit tests of their edge inputs, even when spec tests
catch every mutant in them. For the parsers of model answers, an agent test
that catches a mutant in a parser also stays. This holds even when a spec
test catches that mutant too.

| Function or type | Why no scenario reaches its edges |
|---|---|
| `HistoryCut::of` and `drop_until_fits` (`src/domain/model/history_cut.rs`) | The cut works on blocks of token counts. Scenarios play short stories, so the block edges and the three-quarters bound need long or random histories. |
| `PromptAssembler::reserve_cut` and `TokenBudget` (`src/application/prompting/assembler.rs`, `src/application/prompting/token_budget.rs`) | The history space and the overflow guard act only on a history near the input limit, for example 900 Messages. |
| `game_rules::apply` (`src/domain/model/utils/game_rules.rs`) and the Trigger check it calls, `Encounters::check_condition` (`src/domain/model/trigger.rs`) | Movement, the Characters present and the Triggers must stay consistent over long random sequences of steps, which no scenario plays. |
| `sanitize_for_prompt` (`src/application/prompting/builders/sections.rs`) | It replaces each `{{…}}` block in player text with `[FILTERED]`. Its edges are empty, nested and unbalanced blocks, which no scenario sends. |
| `sanitize_prompt` (`src/application/prompting/sanitize.rs`) | It takes each Markdown image out of the prompt, with the blank lines after it. No scenario sends its edges. They are an image inside a tag or a line of words, and text that only looks like an image. |
| `markdown_to_html` (`src/adapters/driving/http/utils/view_models.rs`) | It shows an image only when the caller says the text is of the author. It shows a link only to an `http://` or `https://` address. Its edges are the many forms of an image address, such as a local path, a remote address or a path with `..`. Its link edges are `javascript:` in any case, `data:`, a space before the address, a relative path and an autolink. No scenario sends them all. |
| `markdown_to_inline_html` (`src/adapters/driving/http/utils/view_models.rs`) | It gives the text of an Option as one line for a button. Its edges are blocks (headings, lists, quotes and paragraphs) that become one space, and hard breaks. Others are a link that keeps its words, an image that leaves nothing, raw HTML that shows as text, and the `<q>` tags of curly quotes. No scenario sends them all. |
| `DraftChanges::between` (`src/adapters/driving/http/rewrite/word_changes.rs`) | It marks the cut and added words of a Draft. Its edges include empty texts, a changed line break, cut trailing words, and a cut paragraph end before its replacement. No scenario sends them all. |
| `failure_body_head` (`src/adapters/driven/llm/transport/utils/response.rs`) | It cuts the body of a failed answer at a byte limit, on a character boundary. No scenario sends a long body with a multi-byte character at the limit. |
| `parse_chat_response` (`src/adapters/driven/llm/transport/utils/response.rs`) | It reads the body of a chat-completions answer. Its edges include an error inside a 200 body, a missing choice or message, and malformed JSON. Others are a reasoning-only answer and an answer cut at the length limit. A real provider sends these shapes, and `ScriptedModel` in the spec tests never does. |
| The parsers of model answers: `parse_options` and `read_options` (`src/application/agents/options/utils/parser.rs`), `read_room_report` and the functions it calls (`src/application/agents/quantifier/utils/parser.rs`), `MemoryEntriesAnswer::read` (`src/application/agents/memory/parser.rs`) | A real model answers in untidy shapes. `ScriptedModel` in the spec tests sends only clean answers. |

## What tier 1 reads

A tier-1 test reads the HTTP response or a read that the application offers,
and never reads storage directly. It may also read what a model call carried,
from `ScriptedModel::calls()`, and it may seed or wait through `Storage`.
**Check:** review-only.

## Spec scenarios

Specs (`docs/specs/`) state what the engine does. An HTTP-observed scenario
maps to a tier-1 test. A DOM-observed scenario (`browser_*.md`) maps to a
tier-2 or tier-3 test. Behaviour that a spec omits gets no end-to-end coverage.
`docs/AGENTS.md` "Where a fact lives" sets what a spec holds and what a
Diátaxis doc holds.

**Spec vocabulary.** A Given or Then names a domain thing with a `CONTEXT.md`
term. It names a client-seen thing as a response value or a DOM `id` or `class`
that the frontend or a browser test selects on. Plain English is fine when its
nouns are glossary terms. When you edit a spec file, reword its scenarios that
name a Rust identifier, a field path, or a module. **Check:** review-only.

**Shared rules.** A route's spec covers the responses that are specific to its
route. These are each success shape, and each refusal or error status that only
this route gives. A response that a shared mechanism gives to many routes is
stated once, not once per route. Such responses are the busy `409`, the stale
Game `409`, the stale or deleted last Message `409`, and the no active Game
`400`. They also cover a bad message `400` or `422`, missing-record
`400`/`404`, `415`, `403`, storage-failure `500`, and a failed part `500`. The
spec that owns a shared mechanism states it as a Property. For request answers, that spec is
`screen.md`. One sweep scenario checks the Property. A sweep that claims every
route checks its table against the router, as
Scenarios 45.1, 45.3, 45.4, and 45.29 of `docs/specs/screen.md` do. A route
that the table omits then fails the test. **Check:** `integration` fails when the route table of such a sweep
differs from the router. That a route's spec leaves out the shared responses is
review-only.

For client failure reporting (`reportAnswer`), Scenario 16.73 of `docs/specs/browser_dashboard.md` owns the sweep.
Scenario 44.17 of `docs/specs/browser_screen.md` states the shared rule for keeping a dialog open on error.
Scenario 16.34 of `docs/specs/browser_dashboard.md` states the rule for htmx errors keeping the clicked row untouched.

Feature specs for individual controls state only effects beyond reporting the error. Examples are unlocking the story log, keeping a button enabled, clearing a pending line, or keeping a draft or preview open.
They do not repeat where or how the client shows the error. **Check:** review-only.

**Granularity.** A scenario states one "when X, then Y" rule that the client
observes. A new scenario needs a different response, a different state change
or a different client effect. Another input that follows the same rule extends
the existing test (another pass of its loop) or gets no end-to-end test. A
mutant that only one input catches is no reason for a new scenario.
**Check:** review-only.

**Removing a scenario.** Remove a scenario when a sweep covers it, when
another scenario states the same rule, or when it asserts markup or content
instead of behaviour. Delete its test in the same commit. Never reuse its
number. **Check:** `spec-coverage` fails on a test that cites a removed
scenario. That a number is never reused is review-only.

## The UI placement rule

To place a new UI test, ask these questions in order.

1. **Is the outcome a domain outcome?** If yes, use tier 1. A rendered
   fragment, a response body, a status code, a header, and state that a read
   of the application returns are domain outcomes. The delivered content is a
   domain outcome. The htmx swap that delivers it is not.
2. **Would a fake server change the behaviour?** If no, use tier 2,
   `tests/browser/stub/`. Pure client behaviour goes here: the slash menu,
   edit-mode activation, the notice, and DOM layout.
3. Otherwise, use **tier 3**, `tests/browser/<feature>.rs`. The point of the
   test is the full-stack hop: a click or a `change` whose effect is real
   server-side state, read back through a reload.

**Check:** review-only.

**If two tiers fit, use the lower one.** **Check:** review-only.

**Layout-only checks.** A check that asserts only computed style, size or
position goes in `tests/browser/stub/layout.rs`. It has no spec scenario.
**Check:** review-only.

**Stub-tier shape.** A tier-2 test is an `async fn check_*(page, stub)` that a
module's `run_checks` helper passes to `StubRunner::run`. Balanced
`run_stub_batch_*` tests in `tests/browser/stub/runners.rs` call those helpers,
so each batch shares one Chromium across modules. Each check gets its own
`StubServer`. The checks of a batch share one page. Before each check, the
runner points the page at that check's `StubServer`. A check that adds a
page-level listener or route gets a fresh page, because the reset between
checks does not remove it. `StubRunner::run_accepting_delete_confirmation`
gives such a check its own page. Add a method of the same shape for another
listener. Rebalance or split a batch when it becomes the longest browser test
by a wide margin.

**Check:** `spec-coverage` fails on a `check_*` function that no other line of
its file names. `clippy` fails on a module whose `run_checks` no batch in
`tests/browser/stub/runners.rs` calls, because the dead-code lint reports the
unused function. The balance of the batches is review-only.

**Full-stack shape.** A tier-3 test is an `async fn check_*(page, port)` that a
module's `run_*` helper passes to `FullStackRunner::run`. Balanced
`run_full_stack_batch_*` tests in `tests/browser/runners.rs` call those helpers,
so each batch shares one Chromium. Each check gets its own `TestServer` and
page, because Settings, Connections, role health and Autoplay runs are
engine-wide.

**Check:** `spec-coverage` fails on a `check_*` function that no other line of
its file names. The balance of the batches is review-only.

`docs/diataxis/reference/coding_standards/integration_test_standards.md`
holds worked examples and the browser-tier patterns.

## SCENARIO tags

`SCENARIO:` tags (format: `// [spec-path] SCENARIO: N.M`) go on tests in
`tests/http/` and `tests/browser/`. A test at another tier names its behaviour
in its function name.

**Per-surface specs.** DOM-observed scenarios live in
`docs/specs/browser_<feature>.md`, and HTTP-observed scenarios stay in
`<feature>.md`. Each scenario has one observation surface and one spec file.
The tag of a browser test goes above its `check_*` function, in both browser
tiers. A `run_*` test carries no tag. Test files mirror the specs:
`tests/browser/<feature>.rs` covers `docs/specs/browser_<feature>.md`, and
`tests/browser/stub/<feature>.rs` covers that spec's stub-tier scenarios.
Dashboard-chrome scenarios that no feature panel owns live in
`docs/specs/browser_dashboard.md`.

**One scenario, one test.** A scenario has exactly one tagged test, and a test
carries exactly one tag. When two tests cover one scenario, count the rules
they check. For one rule, merge the two tests into one test, as a loop of
passes or as steps in a row. For two rules, split the scenario into two
scenarios, and give each test the tag of its own scenario. **Check:**
`spec-coverage` fails when a scenario has more than one tagged test, or when a
test has more than one tag.

**Numbering.** A scenario number is `N.M`, and it is unique inside its spec
file, not across the specs. A new scenario takes the next free `M` under the
highest `N` of its file. Never change a number to make room for a new
scenario. **Check:** `spec-coverage` fails when a spec file declares one
number twice.

**References.** A mention of a scenario in `tests/` or `docs/specs/` names the
spec file of that scenario on the same line, as in
"Scenario 45.4 of `docs/specs/screen.md`". A spec heading is the declaration,
so it names no file. **Check:** `spec-coverage` fails on a line that holds the
word `Scenario` or `Scenarios`, in any letter case, directly before an `N.M`
number. It also fails when that line holds the name of no spec file. A bare
number and a line that names the wrong spec file are review-only.

**Check:** `spec-coverage` (`scripts/validate_feature_spec.py`) fails when:

- a declared spec scenario has no covering test, or a tag cites an undeclared
  scenario.
- a `browser_*.md` spec is tagged from outside `tests/browser/`, or another
  spec is tagged from `tests/browser/`.
- a test under `tests/http/` or `tests/browser/` has no tag and no declared
  exemption. The script lists each exemption with its reason.

Two stub-tier files carry no tag. `TAG_EXEMPT_FILES` lists them:

- `layout.rs` holds the layout-only checks. They have no spec scenario and no
  HTTP surface.
- `htmx_events.rs` holds the probes of the vendored htmx event contract. They
  pin the library that the page relies on, not a scenario.
