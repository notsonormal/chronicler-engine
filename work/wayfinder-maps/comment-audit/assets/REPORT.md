# Comment audit — November

This report sorts every code comment in the project into four categories: Tautology, Excuse, Stale and Decision Record. Part 1 was written before anyone read the repo's comment rules. Part 2 then compares the results with `CODING_STANDARDS.md` (`## Code comments`) and the `chronicler-comment-fixer` skill.

## Summary

- The project has **3,454 comment blocks** in scope. A block is a run of comment lines that belong together.
- Almost no comments are **Stale (2)** or **Excuse (2)**. The keyword sweep and the reference sweep found very little history narration, very few TODOs and very few broken references.
- **Tautology: 173 blocks (5 %).** Most of them come from rules that make a comment mandatory: the enum-variant doc guardrail, and function docstrings in the Python scripts. Field docs that restate a `serde` attribute make up most of the rest.
- **Decision Record: 840 blocks (24 %).** I checked a sample by hand, and the label is inflated: about one in three is really a contract doc or a tautology. A fair estimate of genuine decision records is **550–600**.
- **Other: 2,437 blocks (71 %).** These are mainly machine-checked tags (`SCENARIO` and `CASE`), the required module summaries, and test-intent prose. None of the four categories fits them.
- One theme does not fit the four categories cleanly: **legacy-compatibility comments**. About ten comments explain code that keeps old databases, old JSON keys or old World files working. `CODING_STANDARDS.md` says "Do not preserve backward compatibility unless the user asks for it". So these comments are either decisions you approved, or excuses that the standard forbids. See Part 2.

## Method

1. **Scope.** I took the tracked files under `src/`, `tests/`, `assets/` and `scripts/`, plus the root files (`build.py` and the `*.toml` files). The file types were `.rs`, `.py`, `.js`, `.css`, `.html`, `.toml` and `.sh`. I left out vendored or harness code: `.pi/` (the impeccable skill, pi extensions), the skill scripts in `.agents/skills/`, the HTML under `work/_closed/`, and `docs/external_applications/`.
2. **Extraction.** `extract.py` grouped comment lines into blocks. A block is a run of `//`, `///`, `//!`, `#` or `/* */` lines, a Python docstring, or a trailing `//` comment. The script found 3,473 blocks. I removed 19 false hits: one CSS selector line, and 18 `///` lines inside raw-string test fixtures of the guardrail tests. That leaves 3,454.
3. **Categorisation.** I split the blocks into 10 chunks of about 350. One subagent labelled each chunk, judging from the code alone, and was told not to read any comment rules. Every chunk passed an id-coverage check: every block has exactly one label. The first try on DeepSeek failed on every chunk with model errors, so the final labels come from GLM (6 chunks) and Qwen (4 chunks).
4. **Independent checks by me.** The subagents found almost no Stale or Excuse comments, and I did not trust that, so I ran two sweeps myself:
   - A keyword sweep for excuse words ("for now", TODO, hack, workaround, legacy, compat …) and history words ("previously", "renamed", "the old", "ticket" …). It matched 84 blocks, and I read each one.
   - A reference sweep. It checked that every backticked path in a comment exists, and that every backticked identifier still appears in the code. It flagged 27 references, and I read each one.

   These sweeps found both Stale comments. The subagents had labelled the Cargo.toml one as "verified, still valid".
5. **Calibration.** I read a random sample of 25 Decision Records and 15 contract docs by hand, then overrode 5 labels. The overrides are marked `[lead-reviewer override]` in the TSV.

**Files in this folder**

- `comment-audit.tsv`: one row per block with its file, lines, kind, category, subtype and a note.
- `final.json`: the same rows, plus the full comment text.
- `result-NN.tsv` and `notes-NN.md`: the raw labels and notes of each subagent.
- `heur-review.md` and `ref-check.tsv`: the inputs of my keyword sweep and reference sweep.
- `extract.py`: the block extractor. Re-run it to repeat the audit.

**Confidence.** The block counts are *known*. The Stale and Excuse findings are *known*: I checked each one by hand. The size of the Decision Record category is *inferred* from a sample of 25, so treat the 550–600 estimate as ±15 %. The labels from different subagents are not fully consistent. For example, one chunk calls `/// The stored key is …` a Decision Record, and another chunk calls it Other.

---

# Part 1 — Categorisation

## Totals

| Category | Blocks | Share |
|---|---:|---:|
| Tautology | 173 | 5.0 % |
| Excuse | 2 | 0.1 % |
| Stale | 2 | 0.1 % |
| Decision Record | 840 | 24.3 % |
| Other: contract (behaviour doc, no decision) | 590 | 17.1 % |
| Other: `SCENARIO` spec tag | 583 | 16.9 % |
| Other: module summary (`//!` line 2, Python module docstring) | 477 | 13.8 % |
| Other: test-intent prose | 475 | 13.8 % |
| Other: `CASE` seam tag | 234 | 6.8 % |
| Other: directive (`[TRIVIAL_ENUM]`, `noqa`, …) | 78 | 2.3 % |
| **Total** | **3,454** | |

## By area

| Area | Tautology | Excuse | Stale | Decision Record | Other |
|---|---:|---:|---:|---:|---:|
| `src/adapters` | 11 | 0 | 0 | 106 | 313 |
| `src/application` | 4 | 0 | 0 | 81 | 315 |
| `src/domain` | 43 | 0 | 0 | 70 | 199 |
| `src/error.rs` | 8 | 0 | 0 | 24 | 1 |
| `src/test_support` | 11 | 0 | 0 | 37 | 39 |
| `src/` other | 0 | 0 | 0 | 14 | 24 |
| `tests/` | 45 | 2 | 1 | 187 | 1,225 |
| `scripts/` and `build.py` | 37 | 0 | 0 | 168 | 308 |
| `assets/` (JS, CSS, HTML) | 1 | 0 | 0 | 100 | 9 |
| root `*.toml` | 13 | 0 | 1 | 53 | 4 |

Two areas are clearly above the rest:

- **`src/domain` has the most tautologies.** They are mostly enum-variant docs and template-field docs.
- **`assets/` has the densest decision records.** About 90 % of its comments are real reasons: browser behaviour, htmx timing, and colour-blindness choices.

## Stale (2)

| Where | Comment | Why it is stale |
|---|---|---|
| `Cargo.toml:68` | "Integration test harness - temporary home for HTTP-observable tests while ticket 02 moves them to `tests/http/`. Once ticket 02/03 complete, this entry will be removed." | Ticket 02 is now `work/issues/pending/02-narrator-role-health-after-a-stop.md`, which is unrelated. The ticket this comment meant belongs to a closed map. The comment also sits above the `storage` test entry, not above an integration harness. It is an Excuse too: it promises a removal that never happened. |
| `tests/http/requires_migration/server_impl_wiring.rs:1` | "HTTP wiring tests for `server_impl.rs`" | There is no `server_impl.rs`. The file is now `src/adapters/driving/http/bootstrap/server.rs`. |

Some history wording that is **not** stale:

- Comments about "the old Game" or "a Message that is no longer the last one" use domain words for runtime state, not history of the code.
- Migration comments that say "the old column" describe code that still exists and still runs.

These comments narrate history, but harmlessly:

- `scripts/tests/test_generate_structure_index.py:65`: "The old three-level walk silently dropped depth-4 directories."
- `src/adapters/driven/storage/utils/plumbing_tests.rs:209`: "mirroring the old parse-time behavior".

Each one names a regression that its test pins. The wording is about the past, but the reason is current. They are borderline: you could rewrite each one as the present-tense rule.

## Excuse (2)

| Where | Comment | What it covers |
|---|---|---|
| `tests/infrastructure/guardrails/free_fn.rs:20` | "TODO: This is a grandfathered list of files. Do not any add any others to this list. The plan is to eventually get rid of them…" | An exemption list for a guardrail. **Two of its five entries no longer exist:** `application/generation/slot.rs` and `application/pipeline/spawn.rs`. So the excuse also hides stale data that nothing checks. |
| `tests/infrastructure/guardrails/style.rs:208` | "detected by checking if parent is ExprForLoop - hard without parent pointers … Simplistic: allow if ident is 'i', 'j', 'k', 'n'" | A guardrail that skips the real check (is this a for-loop header?) and allows a hard-coded list of names instead. |

The `Cargo.toml` comment above also counts as an Excuse.

**Excuse-adjacent.** These comments document a shortcut that was accepted on purpose, with a stated reason. I think they are fine as Decision Records:

- `scripts/build_slot.py:86`: "pid reuse is acceptable here", for an informational note.
- `tests/test_utils/htmx_settle.rs:11`: "playwright-rs 0.9.0 has no `wait_for_function`, so readiness is polled". This is a real limit of a dependency.

## Tautology (173)

Tautologies fall into a few clear patterns:

1. **Enum-variant docs: 42 blocks.** Each one restates the variant name in a sentence.
   - `src/domain/model/quantifier.rs:29` on `Entered`: "The Character was not among the Characters present and now is."
   - `src/adapters/driving/http/utils/answer_words.rs:19` on `GameChanged`: "The request named a Game that is no longer active."
   - The variants of `Maker`, `ReasoningEffort`, `Role` and `Step`.
2. **Python function docstrings in `scripts/`: 35 blocks.** Each one restates the function name ("Return the …", "Build the …").
3. **Field docs that restate an attribute.**
   - `/// The stored key is `npcs_in_area`.` above `#[serde(rename = "npcs_in_area")]`, in `scene_state.rs`, `trigger.rs` and `event_record.rs`.
   - `/// `{{user}}` — the player character's name.` on `pub user`, in `template.rs:12-18`.
4. **Tool config comments: 13 blocks.** These are in `clippy.toml`, `arch-lint.toml`, `.ruff.toml` and `rust-toolchain.toml`. One example from `clippy.toml` is "Cognitive complexity threshold" above the cognitive-complexity setting. Several of them also explain the setting as "Forces AI to …".
5. **Short `//!` module summaries.** These were not counted as Tautology, because the structure index needs them. But 206 of the 409 Rust summaries are 8 words or fewer and only restate the file path. Some examples:
   - "LLM request building" on `request.rs`
   - "Game storage operations" on `games.rs`
   - "Mock LLM provider for testing" on `mock.rs`

   Newer files have summaries that state a contract instead. One example is "The dock record reads: the offered set and the Options failure of one Game".

## Decision Record (840 labelled; about 550–600 genuine)

The genuine decision records are the most valuable comments in the repo, and many of them are very good:

- `src/application/games/active.rs:10`: the lock order (pointer mutex, then guard, then backend, then connection; never the guard first).
- `src/adapters/driving/http/utils/request_layers.rs:35`: why the Game check is a layer and not part of `CurrentGame`. Axum turns a rejected `Option<…>` into `None`, so the handler would answer 2xx with no Game.
- `src/application/agents/memory/prompt.rs:28`: the model writes about twice the words it is asked for, measured on five cuts, so the prompt asks for less.
- `src/application/prompting/assembler.rs:288`: why the overflow guard counts characters and not tokens.
- `src/adapters/driving/http/utils/handler_helpers.rs:35`: why storage-key ids have a uuid suffix (two creates in the same millisecond would collide).
- `src/application/connection_test_service.rs:1`: why the connection test must bypass `LlmCallRecorder`.
- `assets/dashboard-screen.js:69`: why the `htmx-request` class is not enough.
- `assets/styles.css:13`: red/green colour blindness drives the accent colours.

In the hand sample, about 8 of 25 were weaker than the label. They fall into two groups:

- **Contract docs mislabelled as decisions.**
  - `games.rs:273` "The preset libraries the posture picker lists, in [...]'s field order"
  - `prompt_preset.rs:135` "No-arg [`Self::allows`] form for askama templates"
  - `error.rs:40` "HTTP response carried a non-2xx status"
- **Restatements of an attribute.**
  - `scene_state.rs:9` and `trigger.rs:51` "The stored key is …". I overrode these two to Tautology.

## Other (2,437)

| Subtype | What it is | Judgement |
|---|---|---|
| `SCENARIO` tags (583) and `CASE` tags (234) | Machine-checked links from a test to a spec scenario or seam case | Not prose. These are not the problem. |
| Module summaries (477) | Required by the generator and the guardrails | Half are path restatements. See Tautology pattern 5. |
| Test-intent (475) | Why a test waits, polls, reloads or sets up a fixture | Mostly honest and useful, and they cluster in the browser tests. Some are decision records in disguise (htmx settle races). |
| Contract (590) | What a function or variant does or returns, beyond its signature | Mostly fine. The line between "contract" and "tautology" is where the subagents disagreed most. |
| Directives (78) | `[TRIVIAL_ENUM]`, `noqa`, … | Neutral. |

## A theme across categories: legacy compatibility

About ten comments explain code that keeps old data readable. The subagents labelled them Decision Record, and they are well written:

- `src/adapters/driven/storage/presets.rs:65`: "The check is a scan, not a `UNIQUE` constraint, so a legacy database that already holds duplicates still opens."
- `src/domain/model/settings.rs:318`: "a legacy row storing the inconsistent pair … still reads false".
- `src/domain/model/scenario.rs:17`: "The World files key them `characters`; older ones use `npcs`" (the `#[serde(alias = "npcs")]`).
- `src/domain/model/llm_message.rs:25`: "A row from before `raw_request_json` holds two columns in its place".
- `src/application/agents/quantifier/utils/parser.rs:13`: "An edited prompt preset can ask for `npcs_in_room`."
- `src/adapters/driven/storage/utils/plumbing.rs:390,768`: the migration defaults that keep old rows unchanged.
- `tests/storage/story_storage.rs:984,1020`: the `CASE story-swipe-state-old-keys` tests pin the old keys.

Read on their own, these comments are good decision records. Whether they are Excuses depends on Part 2.

---

# Part 2 — Cross-reference with the existing rules and skill

The sources I read only after Part 1 was done:

- `CODING_STANDARDS.md`, `## Code comments` and `## Implementation`.
- `.agents/skills/chronicler-comment-fixer/SKILL.md` and its `comment_finder.py`.
- The guardrail `check_enum_variant_docs` in `tests/infrastructure/guardrails/enums.rs`.

## Where the codebase follows the rules (agree)

- **"Never paraphrase the code; explain the WHY."** Mostly followed. About 5 % of blocks are Tautology, and the main source of tautologies is a rule that forces a comment (next section).
- **"Never reference the task."** Mostly followed. Ticket and plan references are almost gone. The two exceptions are `Cargo.toml:68` (ticket 02/03) and the `TODO` in `free_fn.rs:20`. Both are exactly what the rule forbids, and both have rotted, as the rule predicts.
- **Machine-enforced carve-outs.** `SCENARIO` tags, `CASE` tags, DOC anchors and module summaries are present and consistent, as the skill's carve-out list expects.

## Where the rules produce the problems they forbid

1. **The enum-variant guardrail produces the biggest single group of tautologies.** `check_enum_variant_docs` requires a `///` on every variant unless the enum carries `[TRIVIAL_ENUM]`. The skill says the semantic form is required and the restating form is slop. A guardrail cannot check that difference, so authors write a sentence that restates the name. That is where the 42 variant tautologies come from. The rule makes a comment mandatory where the code (a well-named variant) already says enough.
   - *Recommendation:* make `[TRIVIAL_ENUM]` the normal choice for enums whose variant names say enough, or drop the rule and let review judge. Today the guardrail and the KEEP test pull in opposite directions.
2. **Module summaries.** `CODING_STANDARDS.md` requires line 2 on every `src/` file, and the skill keeps it as a carve-out. Half of them restate the path, which is what the KEEP test forbids anywhere else. The generator needs a line, but nothing requires the line to say anything.
   - *Recommendation:* allow the short form only for a `mod.rs`. Otherwise ask for a contract sentence, in the style of the newer files.
3. **Python docstrings.** `check_python_docstrings.py` only requires *module* docstrings. The 35 tautological *function* docstrings are a habit, not a requirement. Per the KEEP test, they should go.

## Gaps in the comment-fixer skill

1. **It does not scan TOML.** `comment_finder.py` covers `.rs`, `.py`, `.js`, `.html` and `.css`. The only stale ticket reference in the repo (`Cargo.toml:68`) and 13 config tautologies (`clippy.toml`, `arch-lint.toml`) are in `.toml` files, so no run of the skill can find them.
2. **Its change-word list catches the wrong things.** The list is `renamed`, `became`, `stays`, `no longer`, `used to` and `was changed`.
   - **False hits.** In this domain, "no longer" usually describes runtime state ("a Message that is no longer the last one", "a Game that is no longer active"). That wording appears in about 20 contract docs and tests, and none of them is history.
   - **Missed words.** The list misses `old`, `legacy`, `ticket`, `TODO`, `previously`, `temporary` and `eventually`. Those words found the real Stale and Excuse comments in this audit.
3. **Nothing finds stale references.** Both Stale findings and the stale `free_fn.rs` exemption entries were found by checking that each backticked path or identifier still exists. The skill has no such step. A small check could do this mechanically, either in `comment_finder.py` or as a guardrail like the existing `STALE_WORK_PATH` check: every backticked `src/…` or `*.rs` path in a comment must exist. The method is in `ref-check.tsv`.
4. **The KEEP test is stricter than my categories, and I agree with it.** Under KEEP part 2 ("not carried by the code"), these comments would be deleted:
   - the "stored key is …" docs (the `serde` attribute carries the fact)
   - the template-field docs
   - several labelled Decision Records (contract restatements)

   My Decision Record count is a ceiling for what the skill would keep, not a floor.

## A conflict between the standard and the code: backward compatibility

`CODING_STANDARDS.md` opens with: "Do not preserve backward compatibility unless the user asks for it." The ten legacy-compatibility comments in Part 1 each explain code that does exactly that: duplicate-tolerant scans, serde aliases for `npcs` and `npcs_in_room`, and fallbacks for old rows. The comment rules do not cover this case, and the skill's KEEP test would *keep* these comments, because each one names a hidden constraint.

I don't know which of these you approved. There are two cases:

- **You asked for the compatibility.** Then each comment is a correct Decision Record, and the comment should say that this is a choice, so the next agent does not "fix" it.
- **You did not ask for it.** Then these are Excuses in the sense of this audit: a well-worded comment that makes a standards breach look deliberate. The fix is to remove the compatibility code, not the comment. Reshape flags would apply here.

**Suggested next step:** one decision per item, recorded in the code or in `CONTEXT.md`. The candidates are:

- the `presets.rs` scan instead of `UNIQUE`
- `settings.rs` normalisation of legacy rows
- the `scenario.rs` `npcs` alias
- the `parser.rs` `npcs_in_room` alias
- the `llm_message.rs` pre-`raw_request_json` rows
- the old Swipe-state keys
- the `requires_migration/` quarantine (already tracked as `work/issues/pending/20-drain-requires-migration-quarantine.md`)

## Actions, in order of value

1. Fix the two Stale comments, and delete the two dead entries in `PATH_EXEMPT_PATHS`. These are small and known.
2. Decide the legacy-compatibility question above.
3. Add `.toml` to `comment_finder.py`, and change its change-word list: add `old`, `legacy`, `ticket`, `TODO` and `temporary`, and drop `no longer`.
4. Add a stale-reference check for backticked paths in comments.
5. Revisit the enum-variant guardrail and the rule for module-summary content, because they are the two main sources of required tautologies.
6. Then run `chronicler-comment-fixer --all`, which would remove most of the 173 tautologies and the weaker Decision Records.
