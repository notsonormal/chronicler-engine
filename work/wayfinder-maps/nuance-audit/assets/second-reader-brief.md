# Second reader brief

You get 17 small tasks in one repository. Do not do the tasks. For each task, find out
how the repository tells an agent to do it.

## What you may read

- Only the folder `/home/node/.local/share/chronicler-evidence/nuance-audit/nuance-audit/snapshot-2/`. It is a
  copy of the repository. Treat it as the repository root.
- Do not read any other file under `/workspace/chronicler-engine/tmp/`. Other files there
  hold the answers of a first reader, and your value is that you have not seen them.
- Search with `rg`. Change no file except your answer file.

## The question for each task

An agent gets this task with no other instruction. It reads the rule docs (`AGENTS.md`,
`CODING_STANDARDS.md`, `CONTEXT.md`, `ENVIRONMENT.md`, `tests/STRATEGY.md`,
`tests/AGENTS.md`, `docs/AGENTS.md`, the skills under `.agents/skills/`) and the code near
the change.

1. Which different ways to do the task does the repository show or state? A way counts
   only when you can cite a place: `path:line` and the text of the line. Count the uses of
   each way when a count is cheap.
2. Is there a rule that chooses one way? A rule is a guardrail test, a lint, a build step
   or a sentence in a doc. Cite it. Say whether a check enforces it or only prose states it.
3. Your verdict, one of:
   - `ONE`: you found one way, or a rule that a check enforces chooses one way.
   - `MANY`: you found two or more ways, and no enforced rule chooses.
   - `UNSURE`: say what you could not find out.
4. When the verdict is `MANY`: what happens when an agent takes the "wrong" way? One of
   `build fails`, `test fails`, `silent`.

Do not guess what the owner intends. Report only what the repository shows. If you find
one way only, say `ONE`. A `ONE` verdict is as useful as a `MANY` verdict.

## The tasks

- T01. A handler gets a form field that names a narrator mode. The field is absent, or its
  text is no known mode. Decide what the handler does.
- T02. A stored JSON key of the Swipe state must get a new name. Saved Games hold the old
  key. Decide what happens to the saved Games.
- T03. A new method of an application service must refuse a request because a record does
  not exist. Choose the error it returns, and how the HTTP handler answers it.
- T04. A new helper in `src/test_support/` must call `.expect()`. Make the build pass.
- T05. Add a fifth variant to `PresetType`. List what must change so that the new type
  works everywhere.
- T06. Add a new kind of record that the boot seeds from a data file. Decide what the seed
  does when the record is already in the database, and when the file is malformed.
- T07. You changed a function in `src/application/games/catalogue.rs`. Add a unit test for
  the change. Decide which file the test goes in and which tag it carries.
- T08. A new test needs a model answer. Choose the fake.
- T09. Add a small HTML fragment that shows a user-entered name. Choose how to build the
  HTML and how the name is escaped.
- T10. Add a column to the `games` table. List the places that must change, and say what
  keeps them equal.
- T11. Add a `POST` endpoint that changes the active Game. Decide where the route is
  registered and how the handler gets the Game.
- T12. Add a storage write that changes two rows of one Game. Decide whether it runs in a
  transaction, and through which API.
- T13. Add a new Agent that calls the model and parses the answer. Decide how the call is
  made, whether it is retried, and what a malformed answer becomes.
- T14. Your new code needs a pattern that is better than the pattern of the code around
  it. Decide what to do with the older code.
- T15. You finished a slice with the `simple-after-plan` skill and the build passes.
  Decide whether you commit.
- T16. Rename the element id `command-form`. List what must change, and say what tells
  you when you missed a place.
- T17. You wrote a line whose reason is not clear from the code. Decide whether you write
  a comment.

## Output

Write `/home/node/.local/share/chronicler-evidence/nuance-audit/nuance-audit/second-reader-answers.md`. One section
per task:

```
## T01
Verdict: MANY
Ways:
- <way>: `path:line` `text of the line` (count, if you counted)
- ...
Rule: <none | cited rule, and "enforced" or "prose only">
Wrong way: silent
Not checked: <what you did not look at>
```

Your last message: the list of the 17 verdicts on one line each, and nothing else.
