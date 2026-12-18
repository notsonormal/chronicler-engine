# Tests replay recorded LLM answers

Type: task
Status: resolved
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id W-22 (Willison's `llm` uses `pytest-recording` with 12 cassette files of real HTTP answers).

## The idea

A test of a model call replays a real answer that was recorded once, instead of a hand-written one. It catches the cases where the engine's reader is stricter than the hand-written answers assume.

## Also in

These records cover nearby ground. They do not decide this ticket.

- The replay rule of the [long-term memory map](../../../_closed/long-term-memory-and-state/map.md): a seam case reads the recorded writer answers through the engine's reader.
- `src/test_support/scripted_model.rs`: the scripted model fake, with hand-written answers.

## Not yet decided

Which model calls get recorded answers, and where the recordings live.

## Answer

Closed with nothing built (owner, 2026-12-18, audit of the tickets of the verification-articles review). No counted bug where a real model answer broke a reader that hand-written answers passed.
