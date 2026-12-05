# Coding Standards

These are the rules that need judgement. The gate checks the mechanical rules. Examples are the DOC anchors, the checkbox fields of HTTP forms, the task references in `src/` comments, the layers and the doc format.

## Implementation

Do not keep backward compatibility unless the user asks for it.

Name symbols with verbose domain words that map 1-to-1 to the concepts in `CONTEXT.md` and `docs/`.

An HTTP form struct must accept a partial urlencoded body. Give `#[serde(default)]` to each field that a request can leave out. The gate checks this for `bool` fields only.

## Code comments

Never write a comment that says what the code does. If the code is not clear, rename the symbols. A comment explains why, and only when the reason is not obvious: a hidden constraint, or behaviour that would surprise a reader.

## Code reviews

Do not compile, build or test during a code review, unless the review asks for it (for example `test-police`). Give changes that the author can act on, not vague architectural critique.

## Tests

Read `tests/STRATEGY.md` before you place or write a test. Integration-test patterns are in `docs/diataxis/reference/coding_standards/integration_test_standards.md`, and the seam recipes are in `tests/AGENTS.md`.

A tautological test is harmful: a test must be able to fail when the behaviour breaks.

## Docs

Read `docs/AGENTS.md` before you write or review a doc.
