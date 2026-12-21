# Work stream: agent workflow review

Goal: compare how agents plan and build in this repo with Kun Chen's Infinitary and Matt Pocock's software factory, and change skills or work records only where a change survives the bitter lesson.

## Where the work lives

- One-off issue [90](../../issues/closed/90-chore-keep-the-wiki-as-history.md): keep this wiki as history and reshape `work/wiki/` into `work-streams/` and `reports/` (2026-12-14).
- External comparisons in the owner's personal research wiki (outside this repo): `~/wiki/comparisons/chronicler-engine-vs-infinitary.md`, `~/wiki/comparisons/chronicler-engine-vs-pocock-software-factory.md`, `~/wiki/concepts/agent-engineering-vocabulary.md`, and `~/wiki/concepts/software-factory.md`.
- Related reports: [Harness calibration, 2026-12](../reports/harness-calibration-2026-12.md), [Oversight check, 2026-12-12](../reports/oversight-check-2026-12-12.md), and [Audits](../reports/audits.md).

## Key context

- **Discovery and build stay in one map (owner, 2026-12-14):** a build ticket can be worked at once so later grilling sees the new state. If two maps ever block each other, merge them rather than adding a cross-map rule. Open `task` tickets that are builds keep their type.
- **Owner statements bind only the work where made (owner, 2026-12-14):** a statement is a decision for that work at that date; general rules belong in code, checks, or standing docs (`VISION.md`, `AGENTS.md`, `CODING_STANDARDS.md`, specs), not in wiki prose or a map-closing promotion step.
- **Process boundaries (2026-12-14):** whether a map is ready to close is a judgment call on reaching its Destination, not a missing rule; `scripts/validate_work_records.py` checks only the first word of `Type:`; and `scripts/eval/` tests engine prompts rather than coding-agent sessions.
- **Retro bucket re-audit (2026-12-15):** 81 open tickets were re-checked ([audit](../../wayfinder-maps/retro-issue-bucket/audit-2026-12-15.md)). The owner chose ten fix groups and closed 52 tickets. From then on a retro sorts each finding by its fix: a check, a script or a wrong-text fix becomes a `build` ticket, a judgement call a `grilling` ticket, and a vigilance rule or slip is not filed (`ffe4804d`). A commit on `main` that touches only `work/` needs no approval. The fixes merged in `d8b570d3`.
- **Sub-agents get the session tools (2026-12-17):** a retro of the issue 221 sessions found that no sub-agent role received `session_list`, `session_search` or `session_read`, although `reviewer` and `strong-reviewer` list them; `pi-inline-subagents` skipped `pi-session-search` in children. The owner approved the fix: as of `agent-extensions@v0.1.12` and `pi-session-search@36a6b23`, a sub-agent's session tools answer from the main session's index (pinned here in `f731b06a`).
- **Second opinion (owner, 2026-12-21):** `.agents/skills/second-opinion/` fans out 1 to 5 advisor sub-agents on a cheap model, each through one named thinking lens, for ideas the caller takes or leaves. The `second-opinion` role runs DeepSeek V4.1 Flash in `pi` and `flash` in Antigravity, with the reviewer's tools, including the sub-agent tool, by the owner's choice. The owner chose no word limit on advisor answers: the advisor's reasoning is already paid for. A test on the go-port records question showed that a 250-word limit cut real content (246–269 words against 819–920 without it; `d5f1089f`).
- **Still open:** light automation, such as scheduled retros or a run that starts when a build ticket becomes ready.
