# Research pack: catching spec drift under a rule (VibeStack, idea 1)

Ticket: [`../issues/05-vibestack-spec-drift.md`](../issues/05-vibestack-spec-drift.md). Read on 2026-11-28.
This pack gives the evidence and a recommendation. The owner decides.

## Pins, and how to read the marks

| Subject | Pin | Source of the pin |
|---|---|---|
| Vault | commit `4c2376b1c6b52f8a91c3d17946a26ee6e6d35fe0`. `git -C /workspace/mrn-wiki fetch` moved nothing: `origin/main` stayed at this commit, so the clone was current and no pull was needed. | `git rev-parse HEAD` and `git rev-parse origin/main` after the fetch |
| Vault pages read | `comparisons/chronicler-engine-vs-vibestack.md`, `entities/vibestack.md`, `raw/research-sessions/2026-11-28-vibestack/SPEC.md` ("Review", lines 454 to 478) | `git ls-tree` and `rg` at the pin |
| Chronicler Engine | commit `1fa05a1c5ef0c8f03658d89465c50857ea655530` | `git rev-parse HEAD` |
| Chronicler working tree | two entries only: `carla.json` deleted, and one sibling researcher's untracked pack. **No file that this pack cites differs from HEAD** (checked one path at a time with `git diff --quiet HEAD -- <path>`). | `git status --porcelain` |

- **Marks.** `known` means a command counted it, or a file says it, at the pin named above. `inferred` means I reasoned from known facts. `guessed` means I have no source and no measurement.
- **Nothing was run (known).** No `build.py`, no `check.py`, no TLC, no `mise`; the brief forbade the build slot. Every count below comes from reading files at HEAD with `rg` and short Python scripts. No cost in this pack is measured: each one is `guessed` unless it says otherwise.
- **The vault is read-only here (known).** Nothing in `/workspace/mrn-wiki` was edited, pulled or written.

## What VibeStack actually does, at the vault pin

The page says VibeStack "fingerprints each rule's prose, its formal half and the definitions it uses". The vault holds the exact rule, so the page is accurate and slightly incomplete (known, `raw/research-sessions/2026-11-28-vibestack/SPEC.md`, "Review", and `entities/vibestack.md` line 67):

| What | Fingerprint of |
|---|---|
| document | title, introduction and links before the first story, whitespace collapsed |
| story | its text, whitespace collapsed |
| rule | 1. its prose, whitespace collapsed 2. its Quint 3. the Quint of every rule it relies on |
| contract | its `//@` lines and the declarations they belong to |

Four details decide what a Chronicler copy would be:

- **A rule's prose is in the same file as its formal half (known).** A rule is one `###` heading in `spec/<file>.md` with a `quint` block underneath. So the fingerprint covers a span of *its own* file. In Chronicler the rule prose lives in a TLA+ comment and the sentence lives in `docs/specs/`. A copy must therefore resolve a pointer into a second file.
- **The dependency edge is transitive, across imports (known).** Editing a definition that rule C holds lists A and B as `model changed through Status (…C)`. The Chronicler analogue of "a definition a rule relies on" is the Rust function that `coverage.toml` already hashes, not another spec sentence. So this edge has no spec-side twin. What it does have is sharing: one scenario quoted by three rules (below).
- **A renamed heading is one rule removed and one rule new (known).** A move or a renumber is not a silent pass in VibeStack; it is a visible pair. A Chronicler copy must say what it does on a renumber, and that is the weakest joint of the design (below).
- **`pnpm accept` records and `review` lists; the human is the gate (known).** The record lives in a versioned `spec/lock.json`, not in the spec, and the agent may not edit it.

## The claim check against HEAD

| # | Claim of the page | Result at HEAD | Evidence |
|---|---|---|---|
| 1 | "`verify-gate` hashes the *code* side only" | **Still there** | `.agents/skills/verify-gate/coverage.toml` lists 53 Rust functions and no text of any spec. `scripts/verify_coverage.py` reads only Rust (`_source_functions`). |
| 2 | "each rule *quotes* a `docs/specs/` sentence in a comment" | **Still there, with a shape caveat** | 17 rules, 28 quoted fragments, 20 distinct scenarios. Six of the 28 are not literal substrings, and one cites a doc instead of a spec (next section). |
| 3 | "If someone edits the `docs/specs/` sentence a TLA+ rule quotes, nothing warns" | **Still there** | No checker reads the quotes: `rg "docs/specs" .agents/skills/verify-gate/check.py` gives nothing, `scripts/verify_coverage.py` has no markdown path, and `scripts/validate_docs.py` checks anchors, not quoted text. |
| 4 | "(say `dashboard.md` 39.5)" | **Still a fair example** | `dashboard.md` 39.5 holds "the story log holds no Narration of the stopped Job", quoted by `StoppedJobWritesNothing` and by `NextJobKeepsHolder`. |
| 5 | "`scripts/verify_coverage.py` already does hash-and-record for functions" | **Still there** | Subcommands `check` and `record`; `build.py:1519` calls `warning_lines`; the docstring at `build.py:49-56` says the warning "never fails the build". |
| 6 | "691 lines, 34 named actions ... 51 Rust functions" (read at `4baba0a`) | **Changed** | At HEAD the model is 742 lines with 43 top-level action definitions, and `coverage.toml` lists 53 functions. At `4baba0a` the same files give 691 lines, 39 `Name(` definitions and 51 functions, so the page's action count was already low. |
| 7 | "Ticket 04: 'No validator.'" (the idea is new) | **Changed: the idea is not new** | [`work/wayfinder-maps/retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md`](../../retro-issue-bucket/issues/105-rule-quote-drifts-from-the-spec.md) is an open grilling ticket (HITL, `Blocked by: —`) that asks the same question, with options A (warn), B (fail the gate), C (review only). |
| 8 | Nothing said the drift had happened | **Changed: it has, twice** | 41.27 drifted on 2026-11-08 and only a document review found it (ticket 105). A second instance is live at HEAD (next section). |

So the gap has not closed. Nothing in the last 17 days narrowed it, and one more instance of the same failure has appeared.

## The live drift, found while counting

The quote above `RunEndReasons` reads, across two comment lines (known, `VerifyGate.tla:692-694`):

```
\* autoplay.md intro: "A run ends for one of these reasons: ... A failed Options run
\* and a fallback of the Quantifier do not stop it." story_memory.md 46.5: "And a model
\* whose story memory writer call fails ... Then the Narration is saved"
```

At HEAD, `docs/specs/story_memory.md` 46.5 says "And a model whose story memory writer **fails on both tries**". The phrase "writer call fails" is gone. The rule's meaning still holds, so the drift harmed nothing yet. But nothing reported it, and a reader of the rule now reads a sentence that the spec no longer says (known: `rg -F "story memory writer call fails" docs/specs/` gives nothing; `git diff --quiet HEAD -- docs/specs/story_memory.md` is clean, so this is committed drift, not a working-tree edit).

## The count of quoted sentences

All known, counted over `VerifyGate.tla` at HEAD:

| Measure | Count |
|---|---|
| Rules (INVARIANTS + PROPERTY, `TypeOK` excluded) | 17 |
| Quoted fragments in the rule comments (TLA string constants excluded) | 28 |
| Distinct scenarios quoted, by file and number | 20 |
| Files quoted | 10: 9 under `docs/specs/`, plus `docs/diataxis/reference/storage.md` |
| Fragments that are exact substrings of their cited scenario, whitespace collapsed | 22 of 28 |
| Fragments that elide with `...` | 5 (`BusyRefusesStory`, `RunEndReasons` twice, `RunFailureLineStays`, `StopLeavesIdle`) |
| Fragments split across two comment lines, so a `\*` sits inside the sentence | 7 |
| Fragments that contain a double quote inside their own quotes | 1 (`StopLeavesIdle`: `"reset"`) |
| Rules with no scenario number at all | 2 (`BudgetBound` quotes the `autoplay.md` introduction; `ActiveExists` quotes a reference doc) |
| Scenario headings in `docs/specs/` at HEAD, in 32 files | 590 |

Two consequences follow, and both are `known` because a script showed them:

- **The quotes are not a machine format today.** They were written for a reader. A parser must handle `...`, a sentence split over two `\*` lines, an inner `"`, and a citation with no number. Ticket 105's known line, "the quotes have one form: `\* <file>.md <number>: "<text>"`", does not hold at HEAD.
- **A text search costs one warning, and it is a true one.** I split each fragment on `...`, removed the `\*` markers, collapsed whitespace, and asked whether every part occurs in a file the rule cites. 27 of 28 fragments pass; the one failure is the `story_memory.md` 46.5 drift above. So the check is not noisy at the moment it is added: it reports exactly the drift that is there.

## The design space, and what each shape costs

| # | Shape | What warns | Where the record lives | Cost (`guessed` unless marked) |
|---|---|---|---|---|
| 1 | **Text search.** Each quoted fragment is recorded as text with the file it must appear in. `check` searches. | "the quote of rule X is no longer in `docs/specs/<file>`". The scenario number is not read. | a new `spec_quotes.toml` beside `coverage.toml`, or a new table in it | about 40 to 60 lines of Python in `scripts/verify_coverage.py`, one `record` verb reused, about 25 lines of `verify-gate/SKILL.md`, 28 entries, 2 or 3 cases in `scripts/tests/test_verify_coverage.py` (that file exists, known). No new tool, no JDK, no Rust rebuild. |
| 2 | **Scenario-block hash.** Each rule records file, number and a hash of the heading plus gherkin block. The existing hash path is reused as is. | "the spec moved under rules X and Y (`dashboard.md` 39.5)" | `coverage.toml` or a new file | about 80 to 100 lines: a resolver from `file.md 39.5` to its block, plus the record rewrite. 20 entries. Two rules (`BudgetBound`, `ActiveExists`) still need a different anchor, so it covers 15 of 17 rules without extra work. |
| 3 | **Rewrite the quotes to a fixed grammar, then hash each.** One line, no `...`, no inner quotes. | the exact sentence | `coverage.toml` or a new file | the Python is the cheapest of the three; the model edit is 28 quote rewrites across 17 rules, plus a rule in `SKILL.md` that says how to write a quote. It also makes `SKILL.md`'s rule table stale in the same edit. |
| 4 | **Warn, or fail the build.** | — | — | Warn: matches ticket 04 Q5 ("the owner chose a warning") and `build.py`'s "It never fails the build" (`build.py:56`). Fail: a doc edit blocks every other agent on the host, and the map already treats a warning as the settled shape for the code side. |
| 5 | **In `check.py` or in `verify_coverage.py`.** | — | — | `verify_coverage.py` needs no JDK, already runs in every `build.py` epilogue, and already has `check`/`record` and Python tests. `check.py` gets TLC through `mise` and takes about 35 s. Ticket 105 offers either; the second is the cheaper home. |

What each shape does on a change that is not a reworded sentence (all `inferred` from the shapes themselves):

| Change | Shape 1 | Shape 2 | Shape 3 |
|---|---|---|---|
| Scenario 39.5 renumbered to 39.55 | silent pass (the text is still in the file) | warning: the block is not found | warning: the quoted sentence is not found |
| Quoted sentence moved to another scenario | silent pass | warning, if the old block no longer holds it | warning |
| A gherkin line added to the block, quoted sentence untouched | silent pass | warning (false alarm) | silent pass |
| A word changed in the quoted sentence | warning | warning | warning |
| Spec file renamed | warning: the file is not found | warning | warning |

Shape 1 is the only one whose warning means what it says, and the only one that survives a renumber. Its price is that it does not check the pairing: a rule could quote a sentence from the wrong scenario and nothing notices. That is the same trade the page makes when it calls the idea "narrower", and it is the point the next section tests.

## How the idea stands against ticket 04 of the statechart map

Ticket 04 rejected, in its Answer, "Rule ids in doc sentences (D), and a validator that pairs invariants with scenario ids (E)", and its fog table settles "Where a rule pairs: A gate scenario of `docs/specs/`, quoted in the rule. **No validator.**" The page argues that the drift check is narrower and therefore outside that rejection.

**Where I agree with the page.** E is a coverage validator: it would assert that every invariant has a scenario and every scenario an invariant, and it would fail on a *missing* mapping. It needs the mapping to be complete and it needs something in the doc or in the model that names the other side. The drift check asserts no coverage. A rule that quotes nothing warns nothing, and no doc names a rule. Both of ticket 04's rejected rows stay rejected under shape 1.

**Where I disagree, in part.** Ticket 04's fog line says "No validator" without distinguishing drift from pairing, and it was written before this idea existed. Under its plain words, any automated check of the rule-to-spec tie is closed. So the honest reading is that shape 1 wants a *reopening*, not an exemption. Two facts make the reopening cheap to argue: it never fails the build, and it adds nothing to a doc. Ticket 04's own Q5 chose a warning for the *code* side of the same hub, and its Answer says the maintain pass is what answers the warning. A spec-side warning of the same shape is the other half of that decision, not a reversal of it.

**The part the page overstates.** Ticket 04 was decided with "each gate scenario sentence becomes a rule, quoted, not written after a read of the code" in hand, so the quote is a load-bearing part of the method, not decoration. A quote that silently drifts is a defect in the method that ticket 04 already adopted, which is an argument for the check, not against it.

## Wider places that quote a spec sentence (reported, not designed)

- **`// [docs/specs/<file>] SCENARIO: N.M` tags.** 611 of them at HEAD. `scripts/validate_feature_spec.py` checks the pair in both directions by number, so a renumber or a deleted scenario fails the gate. The *text* of the scenario is not tied to the test: a reworded scenario passes every tier. The same text search would cover it, but the entry count is 611, not 28, and most tests quote nothing today (known: the tag has no text field).
- **`diagrams/scenarios.mjs`.** Ten entries carry a `spec: "<file> N.M"` fact beside the rule they show. They inherit the same drift, and shape 2's resolver would serve them too (known, `rg -c "spec:" ...` gives 10).
- **Invariant sentences in `docs/diataxis/reference/`.** `ActiveExists` quotes `docs/diataxis/reference/storage.md:26`. `scripts/validate_docs.py` already has `DOC` anchors, but for paths, not for quoted text (known: `DOC_ANCHOR_LINE` in that script).
- **The reverse direction is already closed.** No Diátaxis page cites a scenario number (known: `rg -n "\b[0-9]{2}\.[0-9]{1,2}\b" docs/diataxis -l` gives no file), which is what `SKILL.md` claims. So the one-way rule of ticket 04 ("rule ids never go into a doc") is intact and nothing in this idea changes it.

## The base rate

- 22 of the last 106 commits touch `docs/specs/` (known, `git log --since=2026-10-29`), and two of those edits landed on a sentence a rule quotes: 41.27 on 2026-11-08, and 46.5 at some point before HEAD (known: the two drift instances; the second commit was not traced).
- The maintain pass reads `git diff <sync_commit>` over the Rust only (`SKILL.md`, "Update the model after a code change"), so a spec-only edit has no trigger at all today. `SKILL.md`'s "When to use it" lists "A change alters a gate scenario in `docs/specs/`" as a manual trigger that a person has to notice (known).

## Recommendation

**Adopt, in the narrowest form, and through the ticket that already asks the question** — labelled as a recommendation, for the owner.

1. **Adopt shape 1: a text search of each quoted fragment, as a warning, recorded by `record`.** It reports one true warning on the day it lands, it needs no new toolchain, it survives a renumber, and it keeps ticket 04's two rejected rows rejected.
2. **Reject shape 2 as the first step.** Its warning fires on any edit to a block, and blocks are 8 to 27 lines long, so "spec moved under rule X" would often mean "a line was added next to the sentence".
3. **Reject shape 3** unless a rule's quote is also wanted for a machine reader for another reason. 28 lockstep rewrites buy precision that shape 1 nearly reaches.
4. **Put it in `scripts/verify_coverage.py`,** as a second record kind beside the function hashes, so that `build.py` keeps one warning block and one `record` verb. Not in `check.py`, which needs the JDK.
5. **Answer ticket 105 first.** It is the same question with the same three options, filed from a retro and still open. This map's decision ticket can then decide the map's half: whether the narrower form needs ticket 04 reopened.

## Questions for the owner

1. Does ticket 105's option A (warn) settle this idea, so that no second decision is needed?
2. Is a warning that does not read the scenario number enough, or does the pairing itself have to be checked?
3. If a quoted sentence is reworded on purpose, who accepts it: the agent that made the edit, as with `record`, or the person at the commit?
4. Should the check cover all 17 rules at the start, or only the rules that quote an exact substring today?
5. Do the two rules with no scenario number (`BudgetBound`, `ActiveExists`) get an anchor, or stay uncovered?
6. Does the spec side of the hub belong in the same `build.py` warning line as the code side, or in its own line?
7. Should the same check later cover the 611 `SCENARIO` tags, or is the number-only tie there enough?

## What I did not do

- Did not run `check.py`, TLC, `mise` or `python build.py`; did not measure how long a spec-quote check takes inside the epilogue. The guess is milliseconds, because it reads 10 markdown files.
- Did not write the check, a test or a `spec_quotes.toml`.
- Did not edit any source file, config, skill, `AGENTS.md` or `map.md`, and did not commit.
- Did not pull or edit the vault, and did not read VibeStack itself: the VibeStack facts here come from the vault at `4c2376b`, not from the repo.
- Did not trace the commit that changed `story_memory.md` 46.5.
