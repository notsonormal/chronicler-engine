# Every writing and reviewing role runs on the Anthropic plan and stalls at its 5-hour limit

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Must the `implementer`, `strong-implementer` and `reviewer` roles have a model from another provider that is used when the 5-hour window is above pace?

## Context

Source: `/retro` 2026-11-13, the long-term-memory-and-state session `01a1cc56` (base story memory, ticket 14, and its `/simple-after-plan` pass).

- **known** A comment pass and a document review started at 99 % of the window stood still from 22:53 to 23:51 on 2026-11-11. On 2026-11-12 the coordinator got a 429 at 20:50 and went on at 23:51.
- **known** `.pi/agents/implementer.md:3-5` names the same model as `model` and `spare_model`, so the spare-capacity rule has no effect; `reviewer` and `strong-implementer` name only Anthropic models.

## Options to decide

- **A.** Give each of these roles a non-Anthropic `spare_model`.
- **B.** The start message of a delegate gives the reset time, and the lead waits or picks another role.
- **C.** Nothing.

## Recurrence (2026-11-30, unclebob ticket 22, implementer session `7634d3a3`)

- **known** The `strong-implementer` run took 142.7 minutes of wall time. 129.6 of them (91 %) were one stop at the Anthropic limit, from 00:01:22 to 02:11:00. The work itself took about 13 minutes: 5.4 minutes of builds and 7.7 minutes of turns.

## Recurrence (2026-12-06, Game management map, coordinator `01a24b6a`)

- **known** Two stops at the Anthropic limit, about 3 hours 20 minutes of wall time in total:
  - 15:25 to 17:01 (96 minutes): the ticket 07 builder (`01a24bef-f8fb`, `strong-implementer`, Opus) and the ticket 04 prototype (`01a24bef-f926`, `implementer`, Sonnet), which ran at the same time. The prototype's work took about 6 minutes before the stop and 2 minutes after it.
  - 20:17 to 22:01 (103 minutes): the ticket 08 code-review fixer (`01a24cf2-7937`, `implementer`, Sonnet). Its work took about 19 minutes.
- **known** Each session shows four 429 `rate_limit_error` replies, then a `rate-limit-wait` message when the window reset.
- **inferred** This is the largest time cost of the effort. The build, review and fix work of tickets 07 and 08 took less time than the two stops.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The `implementer`, `researcher` and `scout` roles now run on other providers. What is left (reviewers and `strong-*`) is the question of 220. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
