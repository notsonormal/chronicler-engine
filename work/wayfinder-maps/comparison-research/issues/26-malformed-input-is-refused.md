# Malformed input is refused and changes nothing

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 3 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-11 (VibeStack: feed the app an unknown event type, `1.5`, `2^53`, missing or extra fields; it must refuse each and change nothing).

## The idea

Tests send malformed input to the routes and malformed model answers to the parsers: wrong types, out-of-range numbers, missing and extra fields, multi-byte text at a cut point. Each is refused with a clear answer, and no stored state changes.

## Also in

These records cover nearby ground. They do not decide this ticket.

- [Cut provider text by characters, not by bytes](../../invariant-audit/issues/06-task-cut-provider-text-by-characters.md): a byte slice panics on a multi-byte character.
- [Validated reads from storage](27-validated-reads-from-storage.md).

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). About 8 input bugs since 2026-10-19, each fixed when found, none found by generated input. The byte-cut panics are gone, and the parsers of model answers are lenient by design.
