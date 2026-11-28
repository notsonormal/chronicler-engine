# Browser tests wait on the real event, never a fixed sleep

Type: task
Status: open
Blocked by:

Source: the decision of [ticket 07 of the comparison-research map](07-decide-each-idea.md), batch 1 (owner, 2026-11-28). The idea comes from [the full list of candidate ideas](../assets/candidate-ideas.md). Id V-17 (VibeStack: "Wait for Studio to hear the specs on disk, not for 600 ms").

## What exists

The guardrail `tests/infrastructure/guardrails/test_hygiene.rs` already refuses a bare `sleep` in a test, but allows one with a comment that gives its reason. Five fixed sleeps remain in the browser tests at `aa715e6` (known):

- `tests/browser/stub/action_controls.rs:142` (200 ms) and `:458` (500 ms)
- `tests/browser/stub/htmx_events.rs:216` (300 ms)
- `tests/browser/stub/options.rs:64` (`SUBMIT_SETTLE`)
- `tests/browser/stub/screen.rs:415` (500 ms)

## The idea

Each fixed sleep becomes a wait on the event it stands for. Then decide whether the guardrail keeps its exception for a sleep with a reason.

## Also in

These records cover nearby ground. They do not decide this ticket.

- The closed [UI verification redesign](../../../_closed/ui-verification-redesign/map.md), which removed flaky waits from the browser tier.
