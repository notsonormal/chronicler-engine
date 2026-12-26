# Keep TLA+ models aligned when adding side effects to `jobs.Engine`

Type: grilling (HITL)
Status: resolved
Blocked by: —

## Question

Should slice checklists for any change to `internal/application/jobs/` require an explicit check of every side effect against `models/d1/JobBusy.tla` (for example, `Edit` clearing `dock.Offered`) before running the full gate?

## Context

Source: Batch B retro (2026-12-21) after S7 (`bb092b4`) and S9 (`134b89b`).

- **known** In S7, `TestEngine/Rapid/TLC` caught a real trace-validation drift (`rapid-27` step 32): `jobs.Engine.Edit` cleared `dock.Offered` on the last Narration (`fable-audit 02` item 3) without emitting an observer step, causing a subsequent `Options -> Edit -> StartRun -> RunNext` trace to diverge from `JobBusy.tla`. Fixed in `c024686` (`EditClearDock`, `options.cfg` 433,024 distinct states, 0 errors).
- **known** Upcoming Batch C slices S11 (`Draft` Stop at each call) and S12 (`Autoplay` run hold between Jobs) exercise `jobs.Engine` transitions that `JobBusy.tla` models directly.

## Done when

1. Deciding whether to add a short guardrail/checklist note in Go `docs/design.md` or slice briefs so any new `jobs.Engine` mutation checks its observer action and TLA+ model step up front.

## Answer

Closed on 2026-12-23 (owner): already fixed or settled. The gate now checks traces whenever a traced package changes, and `AGENTS.md` names the script to run. A checklist would add nothing. Evidence: `~/.local/share/chronicler-evidence/retro-issue-bucket/retro-2026-12-22/findings/tickets-retro.md`.
