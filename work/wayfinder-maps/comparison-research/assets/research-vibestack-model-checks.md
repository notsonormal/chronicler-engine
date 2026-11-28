# Research pack: the model and property checks from the VibeStack comparison

Ticket: [`../issues/06-vibestack-model-checks.md`](../issues/06-vibestack-model-checks.md). Read on
2026-11-28. This pack checks four ideas of
`comparisons/chronicler-engine-vs-vibestack.md` against the code at HEAD. It gives a
recommendation for each idea, and no decision.

## Pins and marks

| Subject | Pin | Source of the pin |
|---|---|---|
| Chronicler Engine | `aa715e6f3f935dbb5abb44f0d022949d61009029`, committed 2026-11-28 11:08:32 UTC | `git rev-parse HEAD` |
| The vault `mrn-wiki` | `4c2376b1c6b52f8a91c3d17946a26ee6e6d35fe0` | `git -C /workspace/mrn-wiki rev-parse HEAD` |
| TLC and the JDK | `tla2tools.jar` 1.7.4, TLC 2.19, Temurin 25.0.5+8, through `mise` | `mise exec -- java -version`, `.agents/skills/verify-gate/mise.toml` |

- **Marks.** `known` means that a command counted it, a file says it, or a run showed it.
  `inferred` means that I reasoned from known facts. `guessed` means that I have no source.
- **Paths.** `C:<path>` is a file of this repo at the pin above. `V:<path>` is a file of the vault
  at its pin.
- **HEAD moved during the ticket (known).** `git rev-parse HEAD` answered
  `1fa05a1c5ef0c8f03658d89465c50857ea655530` at the start, and `aa715e6f` at 11:08:32. Every count
  below was measured after the move. Every cited path is identical at the two commits in the one
  place I checked it, which is the working tree against `aa715e6f` (`git diff --quiet HEAD -- <path>`
  answered the same for each). I did not diff `1fa05a1c` against `aa715e6f`.
- **Working tree (known).** `git status --porcelain` lists 8 entries: the deletion of `carla.json`,
  the three sibling tickets `03`, `04`, `05`, `map.md`, and three sibling packs. No file that this
  pack cites differs from HEAD. I checked each one with `git diff --quiet HEAD -- <path>`, and each
  answered the same.
- **The vault did not move (known).** `git -C /workspace/mrn-wiki fetch` printed nothing, and
  `origin/main` answered `4c2376b`. I pulled nothing and edited nothing.
- **The skill is unchanged since the page (known, by content).** The page read the model at
  `4baba0a`. The model grew: 691 lines then, 742 lines at HEAD (`wc -l`). The mutants went from 24
  to 25, and the action list from 34 names to 36 (`rg` on the action table of `SKILL.md`).

## What the page claimed, against HEAD

| Page claim (at `4baba0a`) | At HEAD `aa715e6f` | Command |
|---|---|---|
| The model is 691 lines, 34 actions | 742 lines, 36 action names in 26 table rows | `wc -l model/VerifyGate.tla`; `rg` on the action table |
| 7 small configs, about 35 s | 7 configs under `model/`, 5 more under `diagrams/`; `SKILL.md` still says "about 35 s" | `ls model/*.cfg`, `ls diagrams/*.cfg` |
| 24 mutants | 25 mutants | `rg -c '^\[\[mutant\]\]' model/mutants.toml` |
| `coverage.toml` hashes 51 functions | 53 functions in 5 files | `rg -c 'name = "' coverage.toml` |
| "That a Job always ends (actions.md I.1)" is left out | Still left out, in the same words | `SKILL.md`, "The model leaves out" |
| `scenarios.mjs` holds fixed paths | 10 scenarios | `rg -c 'title:' diagrams/scenarios.mjs` |
| Each rule quotes a spec scenario | 16 named rules as INVARIANTS (and `TypeOK`), 2 as PROPERTY | `model/VerifyGate.tla`, the rules section |
| TLC liveness is slower, and may need its own config | True for a large scope, and small here: measured below | my four runs |

The spec sentence: `C:docs/specs/actions.md` **I.1** reads "A Job always ends: the generation
status then reads Idle or an error, never a step." It sits under the heading **Properties**, not
under a scenario. The rule table of `SKILL.md` quotes one spec sentence for each rule, and no row
quotes the Properties list (known: read from the table). So a rule on I.1 would be the first rule of
the skill whose quoted sentence is a property rather than a scenario or a spec intro (inferred).

## Item 1 — a liveness rule that a Job always ends

### The claim check

- **The gap is still there (known).** `C:.agents/skills/verify-gate/SKILL.md` lists "That a Job
  always ends (actions.md I.1). TLC checks that no state is stuck, but no rule checks that each Job
  reaches its end." No `PROPERTY` of the model states it. The two existing `PROPERTY` rules are
  `StopLeavesIdle` and `SwipeClearsFailures`, and both are `[]` of an action implication, not
  liveness.
- **The tool carries it (known).** TLC 2.19 checks temporal properties natively, and my runs used
  `~>`. The page's own guidance is Vibestack's: declare fair only the system's own steps, and mark
  a model call weakly fair at most.
- **The check needs three things that the model does not have (known, from the runs below).**

### The shape of the check

The property is one line, on a helper that already exists:

```tla
Live(j) == job[j].pc \notin {"idle", "done"}        \* VerifyGate.tla, already there
JobEnds == \A j \in JobIds : Live(j) ~> job[j].pc = "done"
```

The work is the fairness clause under it, and two model facts stop it from holding:

1. **The writer-call loop is unbounded in the model (known, from the counterexample).** A cut Job
   can take `TheMemoryWriterAnswers(j, TRUE)` to `memnext`, and `TheNextMemoryCallStarts` takes it
   back to `memory`. TLC reported exactly that cycle ("Back to state 10"). The code bounds the loop:
   `C:src/domain/model/history_cut.rs:82` walks the calls over a finite `range` and stops at
   `range.end`. So liveness needs a bound on `more` in the model, or it reports a model gap. The
   `SKILL.md` action table already mentions "a cut can need several writer calls", and the model
   keeps no count.
2. **A Job cut during a model call ends only when the call answers (known, from the
   counterexample).** With no fairness on the answer, the second run stopped at `cut = {1}` with
   `job[1].pc = "call"`, and the state stuttered forever. The Job's next step is the answer, and the
   answer is the environment's step. So the rule needs the promise that the call answers. In the
   code that promise is the HTTP timeout: `C:src/adapters/driven/llm/transport/utils/client.rs:26`
   sets 180 s. The promise is about the LLM, not about the gate.
3. **Fairness must be given per action family (known, from the third counterexample).** My first
   clause was `WF_vars(EngineStep)`, a disjunction of every engine step. TLC produced a cycle
   between two states in which neither Job moved, while unrelated engine steps fired. Weak fairness
   of a disjunction does not force any one disjunct. The honest clause names each step, or each
   family of steps, the way the two existing `PROPERTY` rules already read a named action.

### The cost, measured

I copied the model and two configs under `C:tmp/cr06/` and ran TLC 2.19 with `-Xmx2g` and
`-workers 1`. The skill folder is untouched.

| Run | Scope | Property | Result | Wall time | Peak memory |
|---|---|---|---|---|---|
| `runs-fair` | the `runs` config (859 distinct states) | `JobEnds`, `WF(EngineStep)`, `SF(CallAnswers)` | violation: the writer-call loop | 5.0 s | 246 MiB |
| `runs-engine-only` | the same | `JobEnds`, `WF(EngineStep)` only | violation: a cut Job stays at `call` | 4.6 s | 231 MiB |
| `jobs-fair` | the `jobs` config (113,876 distinct states) | `JobEnds`, as `runs-fair` | violation at 2,662 states, so the run stopped early | 4.8 s | 264 MiB |

- **Inside the memory note (known).** `SKILL.md` says one TLC run takes up to 2 GiB, and
  `check.py` passes `-Xmx2g`. The three runs peaked at 264 MiB or less. `C:ENVIRONMENT.md:10` says
  the host has 8 GiB, and `free -g` showed 13 GiB with 6 GiB available (known, measured now).
- **Why it is cheap (known).** The liveness pass ran over 5,154 product states for the `runs` scope,
  against 859 reachable states ("Checking 6 branches of temporal properties ... 5154 total distinct
  states"). One branch exists per Job of the scope. That is a small multiple of the invariant run.
- **The cost is not the time. It is the model repair (inferred).** A bound on the writer calls and a
  per-action fairness clause are edits to `VerifyGate.tla`. Each one changes a file that
  `coverage.toml` and the diagrams hash, so `check.py` regenerates the diagram pages.

### The earlier decisions it touches

- **Ticket 04 kept the skill and rejected TLC only in the build (known).** Its Answer rejects "Trace
  validation with TLC in the build (G)" and keeps `verify-gate`, run by an agent. A `PROPERTY` line
  in the existing configs is inside the kept role, not inside the rejected one.
- **Ticket 09 rules that a gap no request can observe has the model as its home (known).** Its
  Answer: "An order that no request can observe has the TLA+ model as its home." A liveness rule is
  such a fact. So the standing decisions do not block it.
- **Ticket 04 rejected a validator and rule ids, not properties (known).** Nothing there speaks to
  a `~>` property.

### Recommendation (mine, not the owner's)

**Defer.** The rule is one line and the check is cheap, but it does not hold today for reasons that
are model work, not config work: an unbounded writer-call loop, a fairness clause per step, and an
assumption that the LLM answers. A liveness rule that rests on an assumption about the LLM proves
little about the gate. If the owner wants it, it should be its own ticket with the three repairs,
and one new config that holds the property, run by `check.py` like the others.

## Item 2 — witness goals

### The claim check

- **The fixed paths are still there (known).** `C:.agents/skills/verify-gate/diagrams/scenarios.mjs`
  holds 10 named orders, each with the rule it shows and the spec scenario it names.
- **The page understates what they prove (known).** `check.py` forces TLC to take exactly the steps
  of a scenario and checks **every INVARIANT** of `diagrams/scenarios.cfg` in **every state** of the
  path (`check.py`, `_sequence_pages`; `SKILL.md`, "The diagrams"). So a scenario is a witness that
  the order is reachable *and* a safety check along it.
- **The skill already fails when a witness dies (known).** `SKILL.md` step 6 of "Update the model
  after a code change" says "A scenario of `diagrams/scenarios.mjs` that the new model does not
  allow stops the diagrams." That is the page's `sometimes` goal for those 10 orders, in effect.
- **`-coverage` works, with a caveat (known, measured).** I ran TLC with `-coverage 1` on a copy of
  the `delete-race` config: 2.0 s, 123 MiB, no error. The output prints a count for each expression
  of each action. An action that is never taken shows `0:0`, for example `YouStartAJob` in a config
  whose `MaxJobs` is `0`.

### The shape of the check

Two different checks, and the page merges them:

- **A guard that never allows its action.** This is `-coverage 1`, added to one `check.py` run.
  The caveat is that the count needs a human read against the config's own bounds: a `0` for an
  action the config leaves out is expected, and a `0` for an action the config includes is the
  signal. A script cannot tell the two apart without a table of which action belongs to which
  config (inferred).
- **A good state that must be reachable.** This is a `<>` property, for example
  `\A g \in AllGames : <>(holder[g].kind = "none")`. It is liveness, so it needs the same fairness
  work as Item 1. The model has none today.

### The cost

- The `-coverage` run is cheap and measured: 2 s and 123 MiB on the smallest config. The whole set
  of 7 configs would add a fraction of the current 35 s (guessed).
- A read of the coverage output inside `check.py` is a few dozen lines of Python (guessed).
- The reachability goals cost what Item 1 costs, because they are the same machinery.

### What neither a mutant nor a scenario covers today (known)

- A rule that can still fail but whose *good* path has gone. A mutant fires only when a rule breaks.
- An action whose guard has become impossible inside its own config. Nothing reads that now.
- A good state that no named scenario passes through. The 10 scenarios are orders, not goals.

### The earlier decisions it touches

Ticket 09 puts the order of steps between concurrent parts in the model (known). A reachability
goal is a model fact of that kind. Ticket 04 rejects a validator (known), and a coverage read is
not a validator: it reports counts and enforces nothing.

### Recommendation (mine, not the owner's)

**Adopt the cheap half, and defer the rest.** A `-coverage` report in `check.py`, read by the agent
that runs the skill, catches the dead-guard case for a few dozen lines and no new toolchain. The
reachability goals should wait for the decision on Item 1, because they are the same property layer.

## Item 3 — a driver protocol as the seam for trace tests

### The claim check

- **The earlier rejection stands (known).** `C:work/wayfinder-maps/statechart-models/issues/04-decide-the-role-of-the-statechart-skill.md`
  rejects "A test generator only (F)" and "Trace validation with TLC in the build (G)" in its
  Answer. Nothing has reopened them.
- **The trigger is met by the letter (known).** Ticket 02's Answer says "the TLA+ model grows past
  about 20 transitions or one page". The model has 36 actions and 742 lines. So the condition for
  moving generated tests up the ranking holds.
- **Ticket 02 ranked the driver last for a reason that holds (known).** Its Answer: generated tests
  "need a step interpreter and a generator", and they "duplicate tier 1". VibeStack does not remove
  the interpreter. Its `driver:` script **is** the interpreter (known: `V:raw/research-sessions/2026-11-28-vibestack/SPEC.md:542`).
- **The seam is not `BusyRegistry` (known).** `C:src/application/generation/gate.rs:177` declares
  `fn hold` as private. The public surface of the gate is `GameWriter` (accept, stop, edit,
  switch_swipe, delete_last, create, replace, delete, save_config, busy), and a Job starts through
  `C:src/application/pipeline/job.rs:88`. The library exposes all of it: `C:src/lib.rs` has
  `pub mod application`.
- **The `{state}` half needs a projection that does not exist (known).** The model's state is
  `holder`, `failLine`, `optFail`, `exists`, `active` and the ghosts. `C:src/application/debug/dto.rs`
  carries the generation status and the step, and no holder, failure line or Options failure. So a
  `{state}` line needs a projection of code state onto model variables. That projection is a second
  place where the model can drift from the code.

### The shape of the check

A bin target that reads one JSON line and writes one JSON line, over `GameWriter`, `Job::start`,
`Storage` and the holdable fake `C:src/test_support/scripted_model.rs:251` (`hold(role)`). The
`{state}` line comes from the read seams that already exist: `GET /debug/state`, and the screen
fragments for the failure line and the Options failure.

### The cost

- The binary, the projection and a generator of paths: one ticket at least (guessed). The
  projection is the part that needs the most care (inferred).
- Tier 1 already exercises these orders through the real router: `C:tests/http/races.rs` holds 11
  `#[tokio::test]`s (known, counted). So the driver adds a second way to reach the same behaviour.

### The earlier decisions it touches

Ticket 04's rejection is the standing decision, and only the owner reopens it (known, per the map).
The page itself says this is "a question for the owner to reopen, not a recommendation".

### Recommendation (mine, not the owner's)

**Reject.** The trigger's letter is met, but its purpose is not: the driver needs a state projection
that is a third description of the code, next to the model and the tests. The skill already has the
cheap version of the loop the page wants: `check.py` writes the shortest path to a break, and
`SKILL.md` ("Read a break") asks the agent to replay that path as a tier-1 test through a real
route. That is the driver, with a person in the loop and no new artifact.

## Item 4 — property tests for the pure domain functions

### The claim check

- **`proptest` is a dev-dependency and is used in exactly one file (known).** `C:Cargo.toml:49` has
  `proptest = "1.6"`. `rg -l 'use proptest' --glob '*.rs' src tests` answers one path:
  `C:src/domain/model/utils/game_rules_tests.rs`. It holds one `proptest!` block and 7 `prop_`
  tests. The repo has 26 unit-test files under `src/domain/model/` (known, counted).
- **So the page's "I didn't check how widely the repo uses it" is answered: once (known).**
- **The placement rule (known).** `C:tests/STRATEGY.md`, "The one rule": a unit test lives in a seam
  contract, in a pure function of `src/domain/model/`, or in a file on the legacy list.
  `proptest!` counts as a test marker for that guardrail
  (`C:tests/infrastructure/guardrails/unit_test_allowlist.rs:99`).

### The shape of the check

| Function | Path | One natural property |
|---|---|---|
| `HistoryCut::writer_calls` | `C:src/domain/model/history_cut.rs:82` | the calls cover `range` with no gap and no overlap, and each call is non-empty |
| `HistoryCut::blocks` | `C:src/domain/model/history_cut.rs:108` | the blocks cover `0..kept_from` with no gap |
| `SavedGamesPage::clamp_page` | `C:src/domain/model/saved_games_page.rs:22` | the answer lies in `1..=page_count_of(total)`, and clamping twice equals clamping once |
| `Template::render` | `C:src/domain/model/template.rs:58` | the rendered text holds no placeholder that a caller supplied |
| `Budget::parse` | `C:src/application/autoplay/budget.rs:16` | an accepted value is in `1..=Budget::MAX`, and an accepted value has no other effect |

The first two properties are already written in the doc comments of the functions (known, read from
the file). So a property test states what the doc claims, and it fails when the code and the doc
part.

### The cost

- The compile cost is already paid: `proptest` is compiled for the lib unit tests today (known: the
  one file uses it).
- Each property is one `proptest!` block with 256 cases by default. The tier that runs it is the lib
  unit test binary, which `build.py integration` already runs (guessed: the default case count is
  `proptest`'s).

### The placement limits

- The first four rows are in `domain/model/` and fit the rule with no new permission (known).
- `Budget::parse` does not fit today. `src/application/autoplay/` is not a box, and it has no entry
  on the legacy list (known). A property on it needs either a move of the type into `domain/` or a
  tier-1 test through `POST /autoplay`.

### The earlier decisions it touches

None. No map has a decision about `proptest`.

### Recommendation (mine, not the owner's)

**Adopt for `HistoryCut` only.** Its doc comments already state two properties, and a property test
is the cheapest way to keep the doc and the code together. **Defer** the other rows: `clamp_page`,
`Template::render` and `Budget::parse` each have one clear property, but none has a measured defect
behind it, and `Budget` has no allowed home.

## Questions for the owner

1. **Is an assumption about the LLM allowed in a property of the gate?** Item 1 holds only if the
   model call answers. That is a promise from outside the gate.
2. **Does a property that needs a model repair go in the skill, or in a one-off audit?** Ticket 09
   puts a fact that no request observes in the model. The model repair for Item 1 is the same kind
   of work, and it is not free.
3. **Is a coverage report a check or a note?** Ticket 04 chose a warning over a failing check for
   drift (`Q5`). A `-coverage` read has the same choice.
4. **Should the writer-call bound go into the model regardless?** The model permits an unbounded
   loop that the code cannot take. That is a fidelity gap, separate from liveness.
5. **Is `Budget` in the right layer?** It is a pure function of a string with a bound, in
   `application/`, where the test rule gives it no home.

## Not checked

- I ran TLC four times, on copies under `tmp/cr06/`. I did not run `check.py`, `--mutants` or
  `--diagrams`, so the skill's stated costs of 35 s, 25 s and 90 s are its own numbers.
- I never reached a passing liveness run. So whether a repaired model holds `JobEnds` is unknown.
- I did not read the TLC manual for the exact meaning of the `taken:true` pair that `-coverage`
  prints. I read the pair from the output of my own run.
- I did not open `scripts/run.ts` of `/statechart`, so how a scenario is forced step by step is
  known from `check.py` and `SKILL.md` only.
- I did not try a VibeStack `driver:` script.
- The `build.py` costs are from `logs/build_history.txt` (a full gate near 350 s, `clippy` near
  24 s at 2026-11-23), not from a run of mine.

## Sources

Chronicler Engine, commit `aa715e6f` (2026-11-28):

- `C:.agents/skills/verify-gate/SKILL.md`, `check.py`, `mise.toml`, `coverage.toml`,
  `model/VerifyGate.tla`, `model/*.cfg` (counts), `model/mutants.toml` (counts),
  `diagrams/scenarios.mjs`, `diagrams/scenarios.cfg`
- `C:docs/specs/actions.md` (the Properties list, I.1 to I.4)
- `C:src/domain/model/history_cut.rs`, `saved_games_page.rs`, `template.rs`,
  `utils/game_rules_tests.rs` (the one `proptest!` block)
- `C:src/application/autoplay/budget.rs`, `generation/gate.rs`,
  `pipeline/job.rs`, `debug/dto.rs`, `src/lib.rs`
- `C:src/adapters/driven/llm/transport/utils/client.rs` (the 180 s timeout)
- `C:src/test_support/scripted_model.rs` (the holdable fake)
- `C:Cargo.toml`, `tests/STRATEGY.md`, `tests/http/races.rs`,
  `tests/infrastructure/guardrails/unit_test_allowlist.rs`, `ENVIRONMENT.md`
- `C:work/wayfinder-maps/statechart-models/issues/02-research-tying-a-tla-model-to-code.md`,
  `04-decide-the-role-of-the-statechart-skill.md`, `09-decide-the-gaps-and-the-verify-skill.md`
- `C:logs/build_history.txt`

The vault, commit `4c2376b` (2026-11-28):

- `V:comparisons/chronicler-engine-vs-vibestack.md` (all)
- `V:concepts/formal-verification-with-agents.md` (all, 42 lines; it holds nothing on fairness or
  liveness)
- `V:raw/research-sessions/2026-11-28-vibestack/SPEC.md` (the Conformance section, lines 530 to 590;
  `sometimes` by `rg`)

The runs: `C:tmp/cr06/run.py` (the runner), `runs-fair.cfg`, `runs-engine-only.cfg`,
`jobs-fair.cfg`, `delete-race.cfg`, and their `.out` files.
