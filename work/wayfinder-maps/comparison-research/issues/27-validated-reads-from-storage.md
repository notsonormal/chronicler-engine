# Data from storage enters only through a validating parser

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 3 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-40 (VibeStack: data from outside or from storage enters only through validating parsers, "never by trusting stored JSON", and the parser returns a fresh copy).

## The idea

Every read of stored JSON or of a data file goes through one parser that checks it and either returns a valid value or a clear error. Nothing reads stored data on trust.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Decide the runtime World validation, and the role of `validate_data.py` after it](../../invariant-audit/issues/02-grilling-runtime-world-validation.md).
- [Malformed input is refused](26-malformed-input-is-refused.md).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the open comparison-research tickets). A duplicate of invariant-audit ticket 02, which owns runtime World validation and the unknown-keys finding.
