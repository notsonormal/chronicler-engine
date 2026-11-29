# Browser tests wait on the real event, never a fixed sleep

Type: task
Status: resolved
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

## Answer

On 2026-11-29 the owner closed this ticket with no code change. All five fixed sleeps are absence checks: each one proves that something does not happen, so there is no real event to wait on. Two of them (`options.rs:64` and `action_controls.rs:458`) could use a barrier, such as a follow-up request or a count of `htmx:beforeRequest` events in the page. The gain is small: the five sleeps cost about 2 s of a browser run of about 255 s, and a sleep that is too short makes a test pass when it should fail, not fail at random. The guardrail in `tests/infrastructure/guardrails/test_hygiene.rs` keeps its exception for a sleep with a comment that gives its reason.
