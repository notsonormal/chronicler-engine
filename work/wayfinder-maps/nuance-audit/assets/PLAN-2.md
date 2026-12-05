# Nuance audit of everything: plan

Status: approved by the user, with two changes: the report gives every site in full, in order of priority, with no limit; and six delegates are allowed. The user did not answer decision 3 of section 9, so the ten questions of the pilot stay open and are merged into the new list.

This plan replaces the scope of `PLAN.md`. `PLAN.md` was the pilot on comments, and it is complete. Its terms (section 2) and its site record (section 7, phase 2) still apply.

## 1. Purpose

Find the nuance sites of the whole repository, not only the ones that a comment points at. A nuance site is a place where the codebase supports more than one reading, so the same agent can act in different ways.

The audit is breadth first: it searches everything once and gives a list of sites with light evidence for each. It does not test whether an agent in fact diverges at a site. That is the depth step, and it comes after the user has seen the list (section 8).

The audit changes no code, doc, rule or skill. It writes files under `~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/` only.

## 2. Scope

| Area | Size (measured) |
|---|---|
| `src/` production files | 237 files |
| `src/` unit-test files and `tests/` | 92 and 138 files |
| `scripts/` | 56 Python files |
| Templates and page scripts | 6 HTML files, 11 JavaScript files |
| `data/` | 25 JSON files |
| Root rule docs: `AGENTS.md`, `CONTEXT.md`, `CODING_STANDARDS.md`, `ENVIRONMENT.md`, `tests/AGENTS.md`, `tests/STRATEGY.md`, `docs/AGENTS.md`, `docs/agents/` | 1535 lines |
| Skills under `.agents/skills/` | 42 skills, about 3800 lines |
| `docs/specs/` and `docs/diataxis/` | 32 specs, 73 docs in total |

Out of scope:

- `.pi/skills/impeccable/` (5547 lines). It is a third-party skill, so the repository does not own its text.
- `work/` records, `logs/`, `tmp/`, `target/`.
- `docs/specs/` and `docs/diataxis/` as a search area of their own. The audit reads a doc only when a search needs it, for example to check a rule against the code. A full audit of 73 docs for conflicts between docs is a separate job (`chronicler-docs-hygiene` covers part of it).

## 3. The searches

Each search looks for one source of nuance. Each gives candidate sites.

| # | Search | Method | Where |
|---|---|---|---|
| 1 | Two forms of the same job | Make a list of the jobs an agent does often (section 4). For each job, find every form the code uses, and count the uses of each | `src/`, `tests/`, `scripts/`, templates |
| 2 | A written rule that the code does not follow | Extract each rule of the root rule docs as one line. For each rule, look for a guardrail that enforces it, and for code that breaks it | Root rule docs against the code |
| 3 | Two rules that pull in different directions | Compare the extracted rules of search 2 with each other and with the skills | Root rule docs and skills |
| 4 | A judgement word with no test | Search the rule docs and skills for words such as "substantial", "cleanly", "when it matters", "trivial", "small". Keep the ones where the choice changes what an agent does | Root rule docs and skills |
| 5 | One concept with two names, or one name for two concepts | Check each term of `CONTEXT.md` against the symbol names in `src/` and the words in the templates and the rule docs | `CONTEXT.md` against everything |
| 6 | An unfinished migration | Search for the old way and the new way both present: words such as "legacy", "old", "deprecated", "for now", "temporary"; two APIs for one job where one has few callers | `src/`, `tests/`, `scripts/` |
| 7 | Two skills for the same job | List the skills by trigger. Find skills whose descriptions overlap, so that the choice of skill is open | `.agents/skills/` |

Search 7 is new. The skill list has clear candidates: `grilling`, `grill-me` and `grill-with-docs`; three after-plan skills; `code-review`, `thermo-nuclear-code-quality-review` and `antipattern-checker`.

Not a search in this pass:

- **Session mining** for corrections of the kind "valid, but not what I meant". It is depth work. The method of `work/wayfinder-maps/metacognitive-audit/` can be reused.
- **Repeat probes.** Depth work too.

## 4. The job list of search 1

Search 1 is the largest, so its input is fixed here. The pilot showed that this source gave the most sites.

Storage and data:
- Add a column or a stored field; read a row; bind values
- Change a stored form (migration)
- Seed a kind of record
- Write inside a transaction

HTTP:
- Add a route; get the active Game in a handler
- Parse a form or a query value; handle a value that is absent or invalid
- Build HTML; answer an HTMX request; answer a failure
- Name an element id that a template and a handler share

Application:
- Return a refusal or an error; convert an error between layers
- Call a model; retry a call; parse a model answer
- Add an Agent; add a preset type
- Pass an id between steps; represent "not set"
- Log; read configuration or an environment variable

Tests:
- Choose a tier for a new test; choose an LLM fake; make a Game; assert on HTML
- Add a fixture; inject a failure; wait for a Job

Scripts and build:
- Add a validator script; add a `build.py` step; write a generated doc
- Add a guardrail (clippy, arch-lint or a walker)

Lints:
- Switch a rule off at one place

If a search finds a job that is not in this list, the job is added and the report says so.

## 5. Phases

### Phase 0: snapshot

Take a new copy of the areas in scope, as the pilot did for `src/`. Other work edits the tree, so every line number in the audit refers to the copy. The pilot's `inventory.py` is extended to copy the other areas. The copy gets fresh modification times, because `build.py` deletes files under `tmp/` that are older than 30 days.

### Phase 1: run the searches

Each search writes its candidates to one file, `candidates/<search>.md`. A candidate has a one-line statement of the choice, the forms or readings, and one cited place for each.

Who does the work:

- Searches 2, 3, 4, 5 and 7 read prose. I do them in this session, because they need the definition of nuance that this conversation built.
- Search 1 is split by the five groups of section 4. Each group goes to one `scout`, with a brief that gives the definition, the job list, the output form, and the rule "a form counts only with a cited place and a count". I then check each returned candidate against the copy.
- Search 6 goes to one `scout`.

That is six delegates. Each brief is strict about scope and asks for cited places, not for a summary.

### Phase 2: merge

Merge the candidates into sites. Two candidates that have the same root cause become one site. The 23 sites of the pilot enter here as candidates, so the result is one list.

Drop a candidate when it has only one form with real use, or when a guardrail already forces one reading.

### Phase 3: rank and cut

Rank the sites by two things, as in the pilot: how many places show the pattern, and whether a wrong choice is silent.

The report gives every site in full, in order of priority. There is no limit and no appendix. The priority has three levels (high, medium, low), and the report says for each site why it has its level.

### Phase 4: check

- The quote check of the pilot (`verify_quotes.py`), extended to the new areas.
- One second reader (`judge-opus`), with a different task than in the pilot. The pilot showed that "classify this comment" does not test a site. The second reader gets the top 15 sites as tasks with no readings shown, for example "you must add a checkbox to a new form: which ways does the codebase show?". It answers with the forms it finds. A site holds when the second reader finds two or more of my forms by itself.

This is not a repeat probe. It tests whether a second reader can find the forms, not whether an agent chooses different ones on different runs.

### Phase 5: report

`report-2.md`:

- Every site in full, in order of priority, each with its source search and a question for the user about the intended reading. The ten questions of the pilot are merged in.
- Counts for each search: candidates found, sites kept.
- Root causes that several sites share.
- What the audit did not cover.
- A recommendation for the depth step.

## 6. Files

```
~/.local/share/chronicler-evidence/nuance-audit/nuance-audit/
  PLAN.md, report.md, sites.md, ...   the pilot, unchanged
  PLAN-2.md                           this file
  snapshot-2/                         phase 0
  rules.md                            the extracted rules of search 2
  candidates/<search>.md              phase 1
  sites-2.md                          phases 2 and 3
  second-reader.md                    phase 4
  report-2.md                         phase 5
  scripts/
```

## 7. Risks

- **The list is too long.** Breadth gives many candidates, and the user asked for all of them in full. The merge by root cause and the order of priority control this: the user can stop reading at any point and has seen the most important sites.
- **A form that is not a choice.** Two forms can exist for a good reason that the code makes clear. A scout cannot always tell. I check every candidate of a scout before it becomes a site.
- **Every reading stays inferred.** Breadth first means no repeat probes. The second reader of phase 4 reduces the risk and does not remove it.
- **Rules about agent behaviour are hard to check against code.** A rule such as "delegate only a substantial task" has no code to compare with. Search 4 lists such rules, and the report marks them as "no evidence of divergence, only a judgement word".
- **The skills pull against the thesis.** Some findings will say "this rule is unclear". The remedy the thesis prefers is a change to the codebase or a guardrail, not more prose. So the candidate dispositions of a doc site name "delete the rule" as an option each time.

## 8. After this audit

The depth step, which is not part of this plan: repeat probes on the top sites (the same small task, three runs, compare the plans), and session mining for corrections.

## 9. Decisions for the user

1. **The limit of 30 sites.** Answered: no limit, everything in full, in order of priority.
2. **Six scout delegates.** Answered: allowed.
3. **The ten open questions of the pilot.** I recommend that you do not answer them yet. The new list merges them, and some will change rank.
