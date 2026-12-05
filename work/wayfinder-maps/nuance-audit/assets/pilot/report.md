# Nuance audit of the comments in `src/`: report of the pilot

## 1. Result in short

The pilot read 202 comment blocks of the production files in `src/` and found **23 nuance sites**. A nuance site is a place where the codebase supports more than one reading, so the same agent can act in different ways. Section 5 asks you ten questions, one for each of the ten sites that I rank highest. Your answers are the intended readings, which only you can give.

The main points:

- **The method finds sites.** 144 of the 202 blocks (71%) point at one of the 23 sites. Only 9 blocks repeat the code, which is the kind that `chronicler-comment-fixer` removes today.
- **Three sites hold most of the comment text.** The suppression of `.expect()` (S01), old stored data (S05) and JSON columns (S21) have 85 of the 144 blocks. S01 and S05 have 84 of the 207 plain comment lines. A decision on these two removes about 40% of the plain comments.
- **Every reading is inferred, and half of them have no second reader behind them.** A second agent classified 30 blocks with no sight of my work. It agreed on the class for 26. For the blocks of my sites, it saw more than one possible action for 10 of 20. So 5 sites have support from a second reader, and 7 sampled sites do not (section 7).
- **The pilot changed nothing.** It wrote files under `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/` only. No code, comment, rule or skill changed.

Words I use in this report:

- **Block:** one comment of one or more lines, or one `allow` attribute.
- **Reading:** one way to understand what the code wants at a place, which leads to one action.
- **Marker:** a block that points at a site.
- **Known, inferred, guess:** known means that I measured it or a script checks it. Inferred means that I read the code and concluded it. Guess means that I have no evidence.

## 2. What the pilot covered

The pilot ran on a copy of `src/`, taken at commit `4baba0a4` with 89 uncommitted files under `src/` from other work (`snapshot/META.txt`). Every line number in this report is a line of that copy.

| Kind of comment | In the production files | In the pilot |
|---|---|---|
| Plain `//` on its own line | 207 lines, 120 blocks | All |
| `///` doc comment | 1101 lines, 667 blocks | 40 blocks (103 lines), a random sample of the 295 blocks that are longer than one line |
| `//!` file header | 480 lines | The 18 lines after line 2 of a file, in 5 blocks |
| `//` at the end of a code line | 13 lines | All |
| `allow` attribute | 24 | All |

So the pilot read 365 lines in 202 blocks, in 70 of the 237 production files.

Not covered (known): the other 627 doc blocks, the 92 unit-test files, the integration tests, the Python scripts, the templates, and the rule docs.

## 3. Counts for each class

`PLAN.md` section 6 defines the classes. `classification.md` has one row for each block.

| Class | Meaning | Blocks | Lines | Counts as nuance |
|---|---|---|---|---|
| `EXTERNAL` | Forced by something outside the repository | 4 | 11 | No |
| `STORED-DATA` | Forced by data that an older version wrote | 20 | 52 | Open: it is site S05 |
| `MACHINE` | A guardrail or a script needs the line | 11 | 13 | No |
| `SUPPRESSION` | Switches a lint or a guardrail off at this place | 60 | 64 | Yes |
| `OUR-CODE` | A constraint or an exception of our own design | 98 | 208 | Yes |
| `RESTATES` | Repeats the code | 9 | 17 | No |
| **Total** | | **202** | **365** | |

Within the classes that count as nuance, each block has one of three values:

- **A site (144 blocks).** The block is a marker of one of the 23 sites.
- **One action (27 blocks).** The block gives a reason, and I found no second reading. Example: a comment that says why a lock is taken before a read.
- **A rule that only the comment holds (7 blocks).** I found no second reading, and no type, test or lint for the rule.

What the counts say:

- **158 of 202 blocks (78%) are a constraint of our own design or a suppression.** The keep rule of `CODING_STANDARDS.md` allows all of them, because it allows a comment for "a hidden constraint or behaviour that would surprise a reader". The rule of the Cursor `comment-sicko` agent keeps only the 4 `EXTERNAL` blocks and the 11 `MACHINE` blocks.
- **Only 4 blocks are about something we cannot change.** I expected more. A guess before the pilot was that many comments explain a library or a protocol.
- **The doc sample has the same rate as the plain comments.** 20 of the 40 doc blocks (50%) point at a site, against 84 of the 120 plain blocks (70%). Without the 33 plain blocks of S01, the plain rate is 51 of 87 (59%).

## 4. The 23 sites, by rank

The rank is my judgement, from two things: how many places already show the pattern, so that an agent copies it, and whether a wrong choice is silent. The column "Second reader" is the result of the agreement check for the sampled blocks of the site.

| Rank | Site | The choice an agent has | Markers | Second reader |
|---|---|---|---|---|
| 1 | S01 | A new `.expect()`: which of five suppression forms | 52 | More than one action (6 of 7 blocks) |
| 2 | S05 | A change to stored data: migrate, delete, keep the old key readable, or do nothing | 20 | Not asked (class `STORED-DATA`) |
| 3 | S12 | A request value that is absent or invalid: use a default, or refuse | 1 | Not in the sample |
| 4 | S16 | A refusal: `EngineError::Validation` or `ApplicationError` | 1 | Not in the sample |
| 5 | S08 | Two places that must stay equal by hand, such as a column list and its values | 8 | One action (1 block) |
| 6 | S07 | New HTML: template, builder function, or `format!` | 2 | Not in the sample |
| 7 | S03 | A new route for the active Game: inside the checked group, or outside | 1 | Not in the sample |
| 8 | S06 | A checkbox that is absent from a form: false, the default, or the stored value | 3 | One action (1 block) |
| 9 | S09 | A seed file against the database: who wins, and what a bad file does | 4 | Not in the sample |
| 10 | S21 | A JSON column: how the field shows its type, and where it is parsed | 13 | One action (2 blocks) |
| 11 | S04 | A new provider call: through the recorder, or direct | 2 | More than one action |
| 12 | S22 | A test hook: in the production code, under `cfg(test)`, or through a port | 6 | One action (1 block) |
| 13 | S11 | An order of two steps that only a comment holds | 8 | Not in the sample |
| 14 | S02 | A fixture write that fails: ignore it, or panic | 2 | More than one action (1 of 2 blocks) |
| 15 | S17 | A test: which LLM fake, and which way to make a Game | 2 | More than one action |
| 16 | S10 | A check: once where the data enters, or again at each use | 2 | Not in the sample |
| 17 | S13 | A preset id that points at nothing: prevented, or handled | 3 | Not in the sample |
| 18 | S15 | A retry loop: which of two forms to copy | 1 | One action (1 block) |
| 19 | S23 | Code under a lock: call storage, or not | 4 | One action (1 block) |
| 20 | S20 | Other local suppressions, such as `[TRIVIAL_ENUM]` | 6 | More than one action |
| 21 | S18 | A match arm that cannot run: return a value, or `unreachable!()` | 1 | One action (1 block) |
| 22 | S14 | "Scenario": the glossary term, or the field of a Character card | 1 | Not in the sample |
| 23 | S19 | An arch-lint marker that no tool reads | 1 | Not in the sample |

`sites.md` has each site in full: the readings, the quotes that support each reading, the exposure, and candidate dispositions.

## 5. Ten questions

Each question gives the choice, the evidence in short, and the options. An answer can be one letter. An answer can also be "none of these", with the reading you intend.

### Q1 (S01). How does new code switch off the `.expect()` rule?

Clippy and arch-lint both forbid `.expect()`. The code switches the rule off in five ways. 30 comment lines in `src/test_support/` exist only for this:

> `src/test_support/context.rs:38` // arch-lint: allow(no-unwrap-expect) reason="test setup fixture panics on storage failure"

Two other files in the same folder have no such line, because arch-lint skips a file whose name starts with `test_`. The root cause is that `src/test_support/` is production code for both tools.

- A. One exemption for all of `src/test_support/`, in the tool configuration. The 30 lines and the 14 `allow` attributes in that folder go.
- B. Keep a suppression at each call, in one form. Say which form.
- C. No `.expect()` in `src/test_support/`: a fixture returns an error.

For the production files outside `src/test_support/` (three files): is an attribute on a small helper function, with a doc comment that gives the reason, the form you want?

### Q2 (S05). What does "no backward compatibility" mean for the database?

The rule:

> `CODING_STANDARDS.md:5` Do not preserve backward compatibility unless the user asks for it.

The code: 25 migration steps in `plumbing.rs`, of which 23 keep the old rows and 2 delete all Games. This file has 52 of the 207 plain comment lines. The domain model also keeps old stored keys readable:

> `src/domain/model/state/swipe_state.rs:22` #[serde(rename = "npc_encounter_log")]

- A. Old databases matter. Each schema change gets a migration that keeps the data. Then the rule needs an exception for stored data.
- B. Only some data matters, for example settings, presets and Worlds. A schema change deletes the Games.
- C. Old databases do not matter. The migrations can be replaced by the current schema, and the old keys can go.

### Q3 (S12). A request value does not parse. Default, or refuse?

Both are in one handler, three lines apart:

> `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:278` let mode = NarratorMode::parse_or_default(query.mode.as_deref().unwrap_or("novel"));
> `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:281` // Answer `400` before any write so a rejected activation leaves settings

With the first line, a request with a misspelled mode activates the preset for Novel mode. `parse_or_default` has 16 uses in 5 files.

- A. Refuse. A value that does not parse gets a `400`.
- B. Default. A value that does not parse becomes the default, with no message.
- C. It depends on the value. Say what decides.

### Q4 (S16). Which error type does an application service return for a refusal?

`ApplicationError::validation(` has 28 uses in 9 files. `EngineError::Validation(` has 12 uses in 6 files. The HTTP layer converts an `ApplicationError` back to an `EngineError` at 15 places.

- A. `ApplicationError` everywhere in `src/application/`.
- B. `EngineError` where a storage closure makes the refusal, as the settings service does now.
- C. One error type for the whole engine.

### Q5 (S08). How does storage code read a row and bind its values?

Reading a row by position (`row.get(0)`) has 117 uses in 14 files. Reading by column name has 13 uses in 1 file. With positions, the order of a column list and the order of the values must stay equal by hand, and four comments say so:

> `src/adapters/driven/storage/worlds.rs:196` // `params!` below binds the shared columns first, then `now`.

- A. By name everywhere. The order rule and its comments go.
- B. By position everywhere, with a guardrail or a test for the order.
- C. Leave both.

### Q6 (S07). How is a new piece of HTML made?

Three ways are in use: 24 Askama templates, builder functions that return a `String`, and `format!` in a handler file:

> `src/adapters/driving/http/layout/handlers/action_controls.rs:38` format!(

Askama escapes by default, and `format!` does not.

- A. Templates only.
- B. Templates for a part of the page, and `format!` for a single small control.
- C. Leave all three.

### Q7 (S03). Must every handler that takes the active Game be in the checked group?

`game_bound_routes` has 11 routes, and one layer checks the Game header for them. Two handlers take the active Game and are outside the group:

> `src/adapters/driving/http/builders/router.rs:69` .route("/debug/state", get(debug::handlers::debug_state_handler))
> `src/adapters/driving/http/builders/router.rs:74` .route("/changes", get(layout::handlers::changes_handler))

Nothing fails when a new route is outside the group. Such a route can act on a Game that the page did not show.

- A. Yes, every one. The two routes move, and a guardrail checks it.
- B. Only a handler that writes. A handler that reads can be outside.
- C. The two routes are exceptions for a reason. Say the reason.

### Q8 (S06). What does an absent checkbox mean?

A browser sends a checkbox only when it is checked. The code has three meanings for an absent one: false (the World form), "use the default" (create a preset), and "keep the stored value" (update a preset).

> `src/adapters/driving/http/prompt_presets/handlers/prompt_presets.rs:205` // ignored. Both-false = flags absent — urlencoded checkboxes cannot

With the last two, a user who unchecks both mode boxes of a preset gets both modes back.

- A. Absent always means false. A form that does not offer a flag must say so in another way.
- B. Leave the three meanings.

### Q9 (S09). Does a seed file replace a record that the database has?

Today: a World seed replaces the record. A Character seed, a Persona seed and the settings seed do not. A preset seed replaces it only when the stored preset has no text. A malformed settings file stops the boot, and a malformed World or preset file gives a warning.

> `src/adapters/driven/storage/settings.rs:118` /// Insert the settings row only when it is absent — the boot seed, so after

- A. The database wins for every kind. A seed is written only when the record is absent.
- B. The seed wins for every kind. `data/` is the source of truth, and a dashboard edit of seeded data does not survive a boot.
- C. It differs by kind on purpose. Say which kind is which.

And: does a malformed seed file stop the boot for every kind?

### Q10 (S21). How does a storage model show that a `String` field holds JSON?

13 fields use a comment at the end of the line. 5 fields use the suffix `_json`. The parse is in three kinds of file.

> `src/adapters/driven/storage/models/character.rs:20` pub inventory: String,     // JSON: Vec<String>

- A. A wrapper type, so the field type gives the real type. The comments go.
- B. The suffix `_json`, with no comment.
- C. The comment, as most fields have now.

## 6. Patterns across the sites

These are inferred. Each is a root cause that several sites share.

1. **Two forms of the same job, with no rule that chooses.** S01, S07, S08, S12, S15, S16, S17, S18 and S21. This is the largest group. The comment is often the place where the author defends the form that is in the minority.
2. **A rule that prose holds, where a type or a guardrail can hold it.** S03, S04, S11 and S23, and the 7 blocks with the value "rule". For each, the comment has one reading. The risk is an agent that never reads that line.
3. **A written rule that the code does not follow.** S05 (backward compatibility), S17 (which LLM fake a test uses), and S20 (the header rule against `src/lib.rs`). An agent that reads the rule and an agent that reads the code act in different ways.
4. **`src/test_support/` is production code for the tools.** It causes S01 and S02, and is part of S22. 55 of the 202 blocks are in that folder, and 46 of them are markers of S01 or S02.
5. **A suppression is cheaper than a fix.** S01, S02 and S20. For each suppressed rule, the code shows no case where someone changed the code to pass the rule instead.

Found on the way, with no comment as a marker, so they are not sites of this pilot (known counts, inferred as nuance):

- An id has three shapes: the `GameId` type (167 uses in 29 files), a raw `u64` parameter (26 in 11 files), and a raw `i64` parameter (27 in 18 files).
- "Not set" has two shapes: an `Option`, and an empty string.
- `CODING_STANDARDS.md:13` says that every file in `src/` has a `//!` header. `src/lib.rs` and `src/main.rs` do not, and the guardrail exempts them.

## 7. Verdict on the method

**What worked (known).**

- A comment is a good entry point. Each of the 23 sites has a comment or an `allow` attribute as its marker.
- The class tests are usable by a second reader: 26 of 30 the same. The second agent named four tests that it found unclear, and three of the four differences are at blocks that it listed as hard.
- The quote check is cheap and it found an error of mine: a marker count that was wrong. `scripts/verify_quotes.py` checks the 202 blocks against the copy of `src/`, every quote of `sites.md` and of this file, and the marker list of each site.

**What did not work.**

- **The comment starts the search, and it is not the evidence.** For S07, S08, S12, S16 and S21, one or two comments led to the site, and the evidence is a count of call sites. A search for two forms of the same job finds these sites with no comment.
- **The site claims are weaker than the class claims.** The second agent saw one possible action for 10 of the 20 site blocks in its sample. In those sites, the second reading is in another file. The agent opened other files for some blocks, and I do not know whether it searched at these. So I cannot tell "one, as far as the agent looked" from "my second reading is not live". `agreement-check.md` has the detail.
- **Classifying each block of a large family one by one was waste.** The 30 arch-lint lines, the 19 migration comments and the 13 JSON comments are three decisions, and I made 62.
- **The values "one action" and "a rule that only the comment holds" are hard to tell apart.** The difference is whether a test exists, and I did not check the tests for each.

**What the method missed (known by construction).**

- Nuance with no comment. Section 6 has three examples that I met by chance.
- The 627 doc blocks outside the sample. Three sites (S03, S07, S15) have only doc blocks as markers, so the sample of 40 found three sites that the plain comments do not show. More are likely in the rest (a guess).
- Whether an agent in fact diverges. The pilot ran no repeat probe.

**What a second run would change.**

1. Group the blocks into families first, and classify a family once.
2. Give the second agent a task for each site, not a comment. For example: "add a checkbox to a new form, and give the plan only". Run it three times and compare the plans. This is the repeat probe, and it is the only test of a reading.
3. Merge the values "one action" and "rule".

## 8. Recommended next step

`PLAN.md` section 11, decision 4, has three options. I recommend them in this order:

1. **Answer the ten questions, then act on Q1 and Q2 first.** Each of the two is one decision that removes a large share of the comments and one source of copied patterns. Neither needs more audit work. This is the remedy that the thesis asks for: change the codebase, and add no prose.
2. **Run repeat probes on the sites that have no second reader**, before any work on them: S03, S06, S08, S12 and S16. A probe costs three short agent runs for each site. A site where the three plans are the same is not a nuance site, whatever the code shows.
3. **Change the keep rule after that**, in `CODING_STANDARDS.md` and in `chronicler-comment-fixer`: a comment stays only when it is about something the repository cannot change. If the rule changes first, 158 blocks fail it at once, with no decision behind them about what replaces each one.

I do not recommend extending the comment method to all 667 doc blocks now. The pilot shows that the high-rank sites come from a pattern that repeats, and a search for repeated patterns finds them at a lower cost.

## 9. Files

All under `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/`, outside the checkout.

| File | Content |
|---|---|
| `PLAN.md` | The plan, with the terms and the class tests |
| `report.md` | This file |
| `sites.md` | The 23 sites in full |
| `classification.md` | One row for each of the 202 blocks |
| `agreement-check.md` | The result of the second agent |
| `inventory.tsv`, `pack.txt` | The blocks, and each block with the code around it |
| `snapshot/` | The copy of `src/` that every line number refers to |
| `scripts/` | `inventory.py`, `classify.py`, `agreement.py`, `verify_quotes.py` |
| `agreement-brief.md`, `agreement-sample.txt`, `agreement-answers.tsv` | The input and the output of the second agent |
