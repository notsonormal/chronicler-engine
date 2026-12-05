# Nuance audit: pilot plan

Status: approved by the user with option 2 of the scope (plain `//` plus a sample of `///`), and run end to end. The user did not answer decisions 2 and 3 of section 11, so the run uses my recommendation for each: one site for the whole `STORED-DATA` class, and one `judge-opus` run for the agreement check.

## 1. Purpose

Find out whether a nuance audit gives findings that the user can act on. The pilot uses the comments in `src/` as its input, because a comment on our own code marks a place where the code left a reading open.

The pilot is a test of the method. It is not a clean-up. It changes no code, no comment, no rule and no skill.

## 2. Terms

**Nuance.** A place where the codebase supports more than one valid reading. The same agent, given the same task, can act in different ways there, and each way is defensible from what the codebase shows.

**Nuance site.** One such place, written down with its readings.

**Reading.** One way an agent can understand the place and act on it.

**Support.** What in the codebase makes a reading valid: an existing pattern, a rule, a doc, a name.

**Intended reading.** The reading the user wants. Only the user can supply it.

A nuance is not a surprise. A surprise has one correct answer that the reader misses. A nuance has several defensible answers.

## 3. Why comments

These three statements are inferred, not measured:

- A comment on our own code justifies the nuance, so nobody removes it.
- A comment works only for a reader of that line. An agent that copies the pattern from another file does not see it.
- A comment teaches the pattern "exception plus comment". The next agent can add its own exception with its own comment.

So a comment is a marker of a nuance site, and the number of comments about our own code is a measure of nuance. The source of the keep rule is the Cursor `comment-sicko` agent: a comment survives only when it is about something we cannot change.

## 4. Baseline (measured at commit `4baba0a4`, with uncommitted doc changes in the tree)

`src/` has 329 Rust files: 237 production files (24,120 lines) and 92 `*_tests.rs` unit-test files (23,051 lines).

All comment lines in `src/`, by kind:

| Kind | Production files | Unit-test files |
|---|---|---|
| Plain `//` on its own line | 207 | 235 |
| `///` doc comment | 1092 | 23 |
| `//!` file header | 480 | 59 |
| `//` at the end of a code line | 13 | 0 |
| `/* */` | 1 | 0 |
| **Total** | **1793** | **317** |

So the 207 plain lines are 12% of the comment lines in the production files. The largest kind is `///`, with 61%.

Detail of the production files:

| Item | Count |
|---|---|
| Plain `//` lines | 207 lines, 120 blocks, 38 of 237 files |
| Of these, `arch-lint: allow(no-unwrap-expect)` suppressions | 31 |
| `#[allow(...)]` and `#![allow(...)]` attributes | 24 |
| `///` doc lines | 1092 lines, about 660 blocks, about 289 blocks longer than one line |
| `//!` lines after line 2 of a file | 18 lines in 5 files. The other 462 are the two required header lines |

A block is a run of comment lines with no code line between them.

The counts move: 35 files in `src/` have uncommitted changes from other work, and the `///` count rose from 1078 to 1092 between two measurements in this session. Phase 0 fixes the counts in `inventory.tsv`.

The plain comments are not spread evenly. `src/adapters/driven/storage/utils/plumbing.rs` (schema migrations) has 52 of the 207 lines. `src/test_support/` has 36.

## 5. Scope

In scope:

- The 120 plain `//` comment blocks in `src/`, unit tests excluded.
- The 24 `allow` attributes, because a suppression is a declared exception to a rule.
- The 18 `//!` lines after line 2.
- The 13 `//` comments at the end of a code line, and the one `/* */` comment. They were added after the full count, because they are few.
- A random sample of 40 of the `///` doc blocks that are longer than one line (fixed seed, so the sample can be drawn again).

The audit reads a snapshot of `src/`, copied to `snapshot/` at the start of phase 0. Other work changes `src/` at the same time, and the snapshot keeps every cited line stable.

Out of scope for the pilot (section 11 has the decision about the `///` blocks):

- The `///` doc blocks outside the sample.
- `*_tests.rs` files and everything under `tests/`.
- JavaScript, CSS, HTML and Python.
- Nuance that has no comment, such as two parallel patterns. The comment method cannot see it.
- The rule docs (`AGENTS.md`, `CODING_STANDARDS.md`, `tests/STRATEGY.md`).

Not done in any phase: code changes, comment deletions, changes to `CODING_STANDARDS.md` or to the `chronicler-comment-fixer` and `nuance-becomes-slop` skills, commits.

## 6. Classes

Each block gets exactly one class. The test for each class is a question with a yes or no answer.

| Class | Test | Counts as nuance |
|---|---|---|
| `EXTERNAL` | Is the behaviour forced by something outside this repo that we cannot change (HTML forms, SQLite, a crate, a browser, a provider API)? | No |
| `STORED-DATA` | Is the behaviour forced by data that an older version of the engine already wrote (a schema migration)? | Open, see below |
| `MACHINE` | Does a guardrail or a script require this line (feature-spec tag, lint list in `lib.rs`)? | No |
| `SUPPRESSION` | Does the line switch off a lint or a guardrail for this place? | Yes |
| `OUR-CODE` | Does the line state a constraint, an exception or a reason that comes from our own code or design? | Yes |
| `RESTATES` | Does the line only repeat what the code or a name already says? | No. It is work for `chronicler-comment-fixer`, and the pilot only counts it |

`STORED-DATA` is a separate class for two reasons. It is probably large, because of `plumbing.rs`. And its status is itself unclear: `CODING_STANDARDS.md` says "Do not preserve backward compatibility unless the user asks for it", and the migrations preserve it. The pilot counts this class and reports the conflict as one nuance site. It does not write a site for each migration comment.

A block that fits no class goes on a list of its own. If that list is longer than about ten blocks, the classes are wrong, and the pilot stops and reports that.

## 7. Phases

### Phase 0: inventory

Write `scripts/inventory.py`. It lists every block in scope with an id, the file, the line range and the exact text. It writes `inventory.tsv`.

Done when: the block count of the script equals the count in section 4, or the difference is explained.

### Phase 1: classify

Read each block with the code around it. Give it one class and one sentence of reason. Write `classification.md`, one row per block.

Done when: every block in `inventory.tsv` has a row.

### Phase 2: write the nuance sites

For each `OUR-CODE` and `SUPPRESSION` block, find the nuance it points at. Several blocks can point at one site, for example the 31 `no-unwrap-expect` suppressions. Write `sites.md` with one entry per site:

- **Id and title.**
- **Markers**: the block ids that point at the site.
- **Readings**: two or more, each as "an agent can do X here".
- **Support**: for each reading, the file, rule or pattern that makes it valid.
- **Exposure**: how an agent meets the site. Is it one local line, or a pattern that agents copy into new code?
- **Candidate dispositions**: remove (change the code so one reading is left), enforce (a type or a guardrail), or state once (domain nuance that stays). Each one is a sketch of one or two sentences, not a design.
- **Intended reading**: empty. The user fills it.

A block that states a reason but leaves only one possible reading gets no site. It is recorded as "comment without nuance", and the count is a result of the pilot.

Done when: every `OUR-CODE` and `SUPPRESSION` block belongs to a site or is recorded as "comment without nuance".

### Phase 3: check the work

Two checks:

1. **Quotes.** `scripts/verify_quotes.py` confirms that every comment text cited in `classification.md` and `sites.md` is at the cited file and line. The metacognitive audit needed the same check.
2. **Agreement.** One cold agent (role `judge-opus`) gets section 6 and a random sample of 30 blocks, and classifies them with no sight of my classes. Write the disagreements to `agreement-check.md`. A disagreement is not only an error. It shows that the class definitions have more than one reading.

Done when: the quote check passes, and each disagreement is resolved or listed as open.

### Phase 4: report

Write `report.md`:

- The counts per class, next to the baseline.
- The sites, ranked by exposure. A copied pattern ranks above a single local line.
- The ten sites with the highest rank, each with a question for the user: which reading is intended?
- Patterns across sites, for example "a rule that lives in prose where a type could carry it".
- A verdict on the method: what share of comment blocks led to a real site, what the method missed, and what a second run would change.
- A recommendation for the next step (section 11, decision 4).

Done when: the user can answer the ten questions with no need to open `sites.md`.

## 8. Files

```
~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/
  PLAN.md               this file
  inventory.tsv         phase 0
  classification.md     phase 1
  sites.md              phase 2
  agreement-check.md    phase 3
  report.md             phase 4
  scripts/
    inventory.py        phase 0
    classify.py         phase 1: holds the class of each block, writes classification.md
    agreement.py        phase 3: draws the sample, compares the answers
    verify_quotes.py    phase 3
  pack.txt              each block with the code around it
  snapshot/             the copy of src/ that every line number refers to
  agreement-brief.md, agreement-sample.txt, agreement-answers.tsv
```

`tmp/` is git-ignored, so nothing here reaches a commit.

## 9. Who does the work

I do phases 0, 1, 2 and 4 in this session. The classification needs the definition that this conversation built, and a delegate would have to load it again. The only delegate is the cold agent of the agreement check, because it must not have my context.

## 10. Risks

- **The classes have nuance of their own.** The line between `EXTERNAL` and `OUR-CODE` can be unclear, for example for a constraint that comes from our own database schema. The agreement check measures this.
- **A reading that I invent.** I can write a second reading that no agent would in fact choose. The pilot cannot prove that a reading is live. Only the repeat-probe method can: give the same task to the same agent several times and compare the plans. The report marks each site as "inferred".
- **The finding list is too long.** Each site costs the user one decision. So the report asks about ten sites only.
- **The comments are a biased sample.** They show the nuance that someone noticed. The report says this next to every total.

## 11. Decisions for the user

1. **`///` doc blocks.** The pilot excludes all 660. I recommend adding a random sample of 40 of the 289 blocks that are longer than one line, to learn whether doc comments carry nuance at the same rate. This adds about a third to the reading work.
2. **`STORED-DATA`.** Is one site for the whole class right, or do you want a site per migration comment?
3. **The cold agent.** Is one `judge-opus` run for the agreement check acceptable, or do you want the pilot with no delegates?
4. **After the pilot.** The report recommends one of these: extend the comment method to `///` and the other languages, run repeat probes on the top sites, or change the keep rule in `CODING_STANDARDS.md` and `chronicler-comment-fixer` to "only what we cannot change". No choice is needed now.
