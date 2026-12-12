# Research: where AgNesse and Tear overlap, with each other and with this repo

Ticket: [03-research-overlap](../issues/03-research-overlap.md).
Chronicler commit read: `8d8edccdb4befe00b42f1cd4cc50c3f33f3b7f72` (HEAD, 2026-12-11).
Packs read: [research-agnesse.md](research-agnesse.md) (`agnesse@091a89c470236e942264fd1fd6b5a02a85834011`), [research-tear.md](research-tear.md) (`tear@0ec1fd441f5b0ab795ccaf195c20804da3d31a1a`). Both clone commits confirmed by `git rev-parse HEAD` in `/tmp/research/agnesse/` and `/tmp/research/tear/`.

This pack is short on purpose. It judges nothing new about either tool: it compares the two packs, and the checks below only test the claims that this comparison rests on. Each claim is **known**, **inferred** or **guessed**.

## 1. Are the two model layers the same idea?

**No (known).** They share the input shape, a generated sequence of actions over a small state, and they share shrinking. They differ in the oracle.

| Shape | Generated sequences | Oracle | Concurrency | Linearizability search | Shrinking | Replay identity |
|---|---|---|---|---|---|---|
| AgNesse `sequence` table, no `threads` | commands drawn by `when`/`next`, 1..32 steps, 100 trials | a **reference model** written in the table (`state`, `next`), plus invariants queried against the fixture | none | no | drops commands, shortest first, then arguments; `shrink cap` after 32 | a seed that the page does not write back |
| AgNesse `sequence` with `threads` | one serial prefix (0..32) then one branch per lane, 2..32 lanes | the same reference model | one Slim `lanes` instruction, one thread per lane on the server | **yes**: keeps every row whose checks match the fixture, then looks for a serial order that explains every return, stops after 4096 states | threads, then prefix, then commands, then arguments; each candidate runs 3 times because a race may not show | a seed, not written back |
| Tear Layer 1 (a host test) | steps and choices drawn against the real app over a wire protocol | **no reference model** ("never a shadow model"); assertions and `check` invariants read at quiet | `concurrency: N` and a host `round`; actions started together | **no, by design**: "tear does not search for a sequential order of the step's actions that explains the replies", and calls that outcome "weaker" | step-framed, better on the one measured case | `tpbt1_…` token, replays on any machine |
| Tear Layer 2 (`tear-pbt`) | none: one input per case | a pure property | none | no | yes | `tpbt1_` token |
| `proptest-state-machine` 0.9.0 | a `Sequential` strategy over a `ReferenceStateMachine` | a **reference model**: `preconditions`, `apply`, post-conditions, invariants | **none**: "currently, only sequential strategy is supported, but a concurrent strategy is planned" | no | `Shrink::InitialState`, `DeleteTransition`, `Transition` | a proptest seed and its regression file, no portable token |

Sources: AgNesse `README.md@091a89c` §Sequence tables (lines 582-624, read in full). Tear `PRINCIPLES.md@0ec1fd4` §1-2, `web/book/src/content/docs/mbt/concurrency.mdx@0ec1fd4:89-100`, `mbt/hosts.mdx` (concurrency, rounds), `mbt/overview.mdx:147`. `proptest-state-machine` README and the Proptest book's "State machine testing" chapter, read at docs.rs and proptest-rs.github.io on 2026-12-11 (version 0.9.0).

**Known, and the point of the table.** The four shapes are three different ideas:

1. **A reference model over sequential commands** (AgNesse's `sequence`, `proptest-state-machine`). This is where the two tools agree exactly, and where `proptest-state-machine` is the direct Rust substitute for the table.
2. **A reference model with concurrent branches and a serial-order search** (AgNesse's `threads` row). No Rust tool in either pack does this. `proptest-state-machine` plans it and does not have it; Tear refuses it on purpose.
3. **The real app with no reference model, invariants at quiet, and a replay token** (Tear's Layer 1). The concurrency is a round of actions started together, and a race is reproduced from a token, not from an order search.

**Inferred.** So `proptest-state-machine` covers the sequential half of both packs and neither concurrent half. A `proptest-state-machine` test of this repo's gate would be the AgNesse shape (a hand-written reference model plus sequential commands); a Tear host test of the same gate would be the Tear shape (invariants over the real writer, concurrency as rounds). Choosing between them changes the oracle, not only the tool.

**Guessed.** The serial-order search in AgNesse's `threads` row is the one thing in either pack with no substitute here. It is also the most expensive to rebuild: `max 4096 states`, three runs per candidate, and a state set kept per row.

## 2. The candidate uses against the test layers

Nine rows: four candidates from each pack, plus the one idea that pack 01 recommends on its own. The tiers are the rows of `tests/STRATEGY.md`.

| # | Candidate use | Serves this layer | Also in this repo | Overlaps with the other pack | The pack's own label |
|---|---|---|---|---|---|
| A1 | `docs/specs/` scenarios as executable AgNesse pages (01 §2A) | `docs/specs/` plus tier 1 (`tests/http/`) | 658 declared scenarios, 683 `SCENARIO` tags, `spec-coverage` 0.79 s with 0 gaps; `ScriptedModel` is stricter than a page | T3 needs the same missing part: a real engine process driven from outside Rust | reject |
| A2 | agent-written acceptance pages over the HTTP API (01 §2B) | tier 1 | the agent loop is already cheap: `test-pattern` (0.24 s for one test after the build), `spec-coverage`, the JUnit report | as A1 | reject |
| A3 | borrow decision and query tables as data for pure functions (01 §2C) | unit (`src/**/*_tests.rs`) | `proptest = "1.6"` in 7 test files | T1: the same ground, one dependency away | near-zero gain |
| A4 | the `sequence`-with-`threads` shape: prefix, concurrent branches, serial-order search, shrink (01 §2D) | a code-level check of `GameWriter`, beside `VerifyGate.tla`; the closest tier today is tier 1 (`tests/http/races.rs`) | `verify-gate` (design, TLC), 11 race tests with `ModelHold` and `Barrier` | **T2 and T3: the same ground, a different oracle** | best of the four, but it is a `proptest-state-machine` decision |
| A5 | a user guide that the suite proves, because the guide pages are included from the suite (01 Recommendation 4) | no test tier: the docs | `spec-coverage` links a scenario to its tag only; no check holds `docs/diataxis/` to a test | none | the one idea this repo lacks |
| T1 | `tear-pbt` beside or instead of `proptest` (02 §2A) | unit | `proptest` in the same 7 files; trial measured on `HistoryCut` | A3: the same ground | defer; the only cheap use |
| T2 | a Rust-host model test of the gate's `GameWriter` (02 §2B) | the gate, beside `VerifyGate.tla`; closest tier 1 | `verify-gate` rules, `tests/http/races.rs`, the gate sentences of `docs/specs/` | A4: the same ground | defer |
| T3 | the client-visible races B1 and B12, or the HTTP surface, through a host (02 §2C) | tier 1 | `tests/http/races.rs` already holds the Narrator and releases two requests on a `Barrier` | A1 and A2: same prerequisite, an HTTP fake LLM | defer |
| T4 | dashboard machines G1-G15 through Tear's browser host (02 §2D) | tiers 2 and 3 (`tests/browser/`) | 37 browser files with `playwright-rs`; `state-machines-next` ticket 05 gives 14 model-based tests and 8 TLA+ models here | none: AgNesse has no browser surface | defer; comes back with a JS runner |

Supporting checks: `tests/STRATEGY.md` (the tier table, the spec-first rule), `src` and `tests` at `8d8edccd` (`rg -l proptest`, `rg -c "#\[tokio::test\]" tests/http/races.rs` = 11), `.agents/skills/verify-gate/SKILL.md`, `work/wayfinder-maps/state-machines-next/map.md` (Decisions so far: B2 and B4 get model-based tests; B1 and B12 extend `VerifyGate.tla`; ticket 05 for G1-G15). **Known.**

**Inferred, and the answer to the ticket's second question.** Not one of the nine rows adds a test tier. Each lands on a layer that already has a representative: the unit tier through `proptest`, tier 1 through `tests/http/races.rs`, tiers 2 and 3 through Playwright, and the design through `verify-gate`. So no candidate earns its place by covering a surface that nothing covers; each one has to earn it by finding a bug the existing representative misses.

## 3. What the two packs share, and what stands alone

1. **One property-layer decision, not two (A3 and T1, known).** Both packs arrive at "generated inputs for pure functions", which `proptest` already does in 7 files. Pack 01 calls its own version empty; pack 02 measured that Tear's version shrinks better (6 elements against 12) and replays from a token. One decision covers both rows.
2. **One sequence-test decision, not three (A4, T2, T3; known for the ground, inferred for the savings).** All three put generated action sequences over the gate or the busy registry. They differ in the oracle (§1) and in the package. Whatever the owner picks, the content is another statement of the gate's rules, in a place beside `VerifyGate.tla` and the gate sentences of `docs/specs/`. Pack 02 says this; pack 01 says the same of its `threads` shape.
3. **One missing prerequisite, two candidate families (A1, A2, T3; known from both packs).** Driving the real engine from outside Rust needs a stand-in LLM at the HTTP boundary, and this repo has none: tier 1 fakes the LLM as an in-process port (`ScriptedModel`), and `response.rs` is the only place that names `chat/completions`. If the owner will not pay for that stub, both families close together.
4. **Two rows stand alone.** A5 (a guide the suite proves) is a docs idea with no build cost. T4 (a browser host) is the only row about the dashboard, and its blocker is a JS test runner that this repo does not have (`package.json` holds no runner; the browser tier is Rust with Playwright).
5. **Nothing in the two packs contradicts the earlier decisions.** The `statechart-models` research ranked generated tests last, ticket 04 there rejected a test generator and TLC trace validation, and `state-machines-next` gave B2 and B4 the "model-based test" disposition. Rows A4, T2 and T3 all land on that same disposition, so the tool choice belongs to that map, not to this one.

## 4. The nine owner questions, folded into six

| Question, as the pack words it | Pack | Folds into | Why |
|---|---|---|---|
| 1. Is a JVM in the build acceptable at all? | 01 Q1 | D6 | It is the build cost of one candidate family, A1 and A2. |
| 2. May a scenario have a second, executable form? | 01 Q2 | D6 | Same family: without a JVM and a Slim server it cannot run. |
| 3. Would you pay for an HTTP-level fake LLM? | 01 Q3 | D6 | It is the prerequisite of 1 and 2, not a separate answer. |
| 4. Guide, `sequence`/threads, or neither, as a ticket? | 01 Q4 | D2 and D1 | It asks one answer for two decisions with different costs: the guide needs nothing, the threads shape needs a tool choice. |
| 1. Is a Git dependency outside crates.io acceptable? | 02 Q1 | D4 | A build policy, and it outlives Tear. |
| 2. Is a second test runner acceptable? | 02 Q2 | D5 | A build policy; it gates T2, T3 and T4, not T1. |
| 3. Pick the model-based test tool now, or wait? | 02 Q3 | D1 | The same decision as 4; the timing is part of it. |
| 4. Is a code-level sequence test of the gate worth funding? | 02 Q4 | D1 | The ground question. Q3 only asks which tool if the answer is yes. |
| 5. Are `tpbt1_` tokens and smaller counterexamples worth replacing `proptest`? | 02 Q5 | D3 | A separate decision, and it needs D4 first. |

**The six decisions that remain. (Inferred: the fold is this pack's recommendation, and the owner may keep any question open.)**

- **D1. The code-level sequence test of the gate.** Fund it or not; if yes, with a hand-written `proptest-state-machine` test or a Tear host. The packs agree on the ground: `verify-gate` checks the design, `tests/http/races.rs` checks the races a client sees, and this would be a third statement of the same rules. Recommendation in both packs: defer, and let `state-machines-next` carry it, where B2 and B4 already have the "model-based test" disposition.
- **D2. A user guide the suite proves.** One ticket, no build cost. Pack 01's recommendation: yes.
- **D3. `tear-pbt` beside or instead of `proptest`.** Pack 02's recommendation: defer, and take one module (`HistoryCut`) only if the owner wants the tokens. The trigger to revisit is crates.io.
- **D4. A dependency outside crates.io, with a fetch step outside the offline gate.** This is the general policy behind D3 and any Tear host.
- **D5. A second test runner** (`tear` CLI, and Bun plus Chromium for the browser host).
- **D6. An executable second form of a spec**, with a JVM, a Slim server for Rust fixtures and an HTTP fake LLM. Pack 01's recommendation: no.

## 5. Recommended order for the owner's decisions

**Recommendation, labelled as one.** Order by how much each answer closes, then by dependency.

1. **D1 first.** It is the hinge: a "no" closes AgNesse's `sequence`/threads idea and Tear's two model-test candidates at once, and it answers 5 of the 9 pack questions. Hand it to `state-machines-next`, which already owns the "model-based test" disposition and the rule that chooses it.
2. **D6 second.** It closes A1 and A2, and the outside-Rust half of T3. Its answer is already implied by the spec-first rule and the earlier rejections, so it is cheap to give, and it is expensive only if it is "yes".
3. **D2 any time.** It is independent of every other answer. **Inferred:** its cost is one ticket that edits docs and a test, and no build change. Take it first if the owner wants something to start now.
4. **D4, then D3, then D5.** These are build policy. D4 comes before D3 because nothing from Tear can enter the build without it, and D5 comes last because it matters only if D1 or D3 picks a Tear host or a browser test.

**Known.** Three of the six have a named trigger that would change the answer: Tear reaching crates.io (D3), a Tokio task hook in Tear (D1, which its roadmap lists as not planned), and a JS test runner for the dashboard (T4, and D5's browser half).

## Sources

| Source | Read on | How it was read |
|---|---|---|
| `work/wayfinder-maps/agnesse-and-tear/assets/research-agnesse.md`, `research-tear.md` | 2026-12-11 | in full |
| `work/wayfinder-maps/agnesse-and-tear/map.md`, `issues/01`, `issues/02` | 2026-12-11 | in full |
| `/tmp/research/agnesse/README.md@091a89c` §Sequence tables (582-624), §Property tables (570-580) | 2026-12-11 | the two sections in full |
| `/tmp/research/agnesse/AgNesseRoot/AgNesse/UserGuide.md@091a89c`, `src/agnesse/fixtures/ResponseRequester.java@091a89c` | 2026-12-11 | the `include` list, and the socket client |
| `/tmp/research/tear/PRINCIPLES.md@0ec1fd4`, `web/book/src/content/docs/mbt/concurrency.mdx`, `mbt/hosts.mdx`, `start/choosing-a-layer.mdx`, `mbt/overview.mdx`, `crates/tear-host/src/test.rs` (`parallel_round`) | 2026-12-11 | the sections named, plus `rg -n "lineariz" -i` |
| `proptest-state-machine` 0.9.0 README and the Proptest book "State machine testing" chapter, docs.rs and proptest-rs.github.io | 2026-12-11 | the sequential/concurrent statement and the shrink types |
| Chronicler `tests/STRATEGY.md`, `tests/http/races.rs`, `Cargo.toml`, `package.json`, `.agents/skills/verify-gate/SKILL.md`, `work/wayfinder-maps/state-machines-next/map.md` (`@8d8edccd`) | 2026-12-11 | the parts named, `rg -l proptest src tests` (7 files), `rg -c "#\[tokio::test\]" tests/http/races.rs` (11) |
