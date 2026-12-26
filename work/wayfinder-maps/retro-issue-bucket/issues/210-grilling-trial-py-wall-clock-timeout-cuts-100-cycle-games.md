# `scripts/trial.py` `DEFAULT_TIMEOUT = 3600` cuts 100-Cycle Novel Games short at 99 Cycles

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

`scripts/trial.py` stops a whole-Game run after a fixed 3,600 s wall-clock timeout and exposes no `timeout` field in `SETUP_FIELDS`, cutting Ticket 05's 100-Cycle Novel Game short at 99 of 100 Cycles. How should `trial.py` bound run time?

## Context

Source: `/retro` 2026-12-16 of the `prompt-evals-2` tickets 05–06 session (`5a1fdb8a`, Ticket 05 Phase 2 `a2327f77`).

- **Known:** Ticket 05's whole Novel second-Perspective Game stopped with `stop.reason: "timeout"` at `3,601` s with `99` of `100` Cycles complete (`414` LLM calls, `0` failed, `0` cut off).
- **Known:** `scripts/trial.py:56` sets `DEFAULT_TIMEOUT = 3600`, `scripts/trial.py:75-92` (`SETUP_FIELDS`) omits `timeout`, and `scripts/trial.py:872` enforces a fixed wall-clock cap per run rather than a stall/inactivity cap.

## Options

- **A.** Raise `DEFAULT_TIMEOUT` (for example to `7200` s) and allow `timeout` in `SETUP_FIELDS`.
- **B.** Pair a generous outer ceiling with a no-progress / per-cycle stall timeout so active 100-Cycle Games finish while hung runs still fail fast.
- **C.** Keep `3600` s as the default and only add `timeout` to `SETUP_FIELDS` for callers that need longer runs.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. `run` has a `--timeout` option, and `resume` now continues a stopped Game. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
