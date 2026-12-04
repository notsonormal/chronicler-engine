# The compaction method: pi-blackhole kept after a three-way trial

On 2026-12-03 the owner asked whether pi-blackhole is still worth using for compaction, now that harness compaction (for example Claude Code's) has improved. Two studies answered it that day. Both are in `tmp/compact-report-nov/`:

- [`report.md`](../../tmp/compact-report-nov/report.md): a scan of 60 days of sessions (2026-10-04 to 2026-12-03).
- [`trial/REPORT.md`](../../tmp/compact-report-nov/trial/REPORT.md) and [`trial/analysis.md`](../../tmp/compact-report-nov/trial/analysis.md): an offline trial that compared three compaction methods.

`tmp/` is git-ignored, and `build.py` deletes files under it that are older than 30 days. So the main numbers are written out below.

All claims are about pi 1.5.0, pi-blackhole 0.5.17 (0.5.20 was the newest release on 2026-12-03) and pi-vcc 0.12.1.

## The setup on 2026-12-03

- Pi-blackhole is pi-vcc's compactor plus pi-observational-memory. Compaction makes no model call. Three background memory workers (observer, reflector, dropper) write notes on `opencode-go/deepseek-v4.1-flash`. Compaction fires near 200K tokens.
- Blackhole puts no memory into the context between compactions. The worker notes are stored as `custom` entries, which pi does not send to the model. They enter the context only at compaction, as the Observations and Reflections part of the summary. This was checked in `src/hooks/compaction-context.ts` and in the session files.

## Findings of the 60-day scan (2026-12-03)

- Compaction was rare. Only 67 of 536 main sessions (12.5%) compacted, 135 times in total. Blackhole did 199 of the 200 compactions in the window, so the scan had no other method to compare against.
- Continuity held. Two judge subagents read a before-and-after extract of every main compaction. Of the 122 cases they could judge, 114 (93%) continued with no sign of lost context. They found 2 hiccups and no lost threads.
- The summary is large. The median context after a compaction was about 90K tokens, rising to about 108K by the 6th compaction. The median summary was about 20K tokens, and the memory sections were about 82% of it.
- Memory work is wasted. 65% of the worker input went to sessions that never compacted. Blackhole does not detect this repo's delegate subagents, because `.pi/extensions/delegate` sets none of the markers in its `subagent-detector.ts`. Two one-line fixes were proposed, and neither was applied on 2026-12-03:
  - add `PI_SUBAGENT_CHILD=1` to the child launch in `.pi/extensions/delegate/lib.ts`;
  - or set `PI_BLACKHOLE_SUBAGENT_MARKERS=PI_DELEGATE_JOB`.
- Cost is small. The workers cost roughly $30–70 over 60 days at list price. That is about 1–2.5% of session spend, and it is billed to the OpenCode Go plan.

## The trial (2026-12-03)

The owner pointed out that the scan shows only that blackhole works, not that it is better than pi's default compaction or pi-vcc. So 10 real main-session compactions were replayed offline: five 1st compactions and five later ones, up to the 7th. All methods used the same cut, so they kept the same recent messages. Four contexts were built at each point:

- **blackhole:** the stored summary;
- **pi default:** pi's own prompts run on Opus, each summary chained on the one before;
- **pi-vcc:** pi-vcc's `compileRanked`, chained the same way;
- **none:** the kept messages only.

The questions asked for facts that the later work needed. Opus answered from each context with no tools. Then Opus graded the answers without knowing which method wrote them, in two passes that agreed 91% of the time. Opus also wrote a second set of questions for 3 of the points, as a check on the DeepSeek-written set.

| Context | Main questions (74) | Check questions by Opus (23) |
|---|---|---|
| blackhole | 71% | 83% |
| pi default | 53% | 61% |
| pi-vcc | 28% | 20% |
| none | 13% | 7% |

- Blackhole beat pi's default on 33 questions and lost on 10 (sign test p = 0.001). The gap grew at later compactions: 60% against 45% at the 1st, and 83% against 60% at the 2nd to 7th.
- Pi's default mostly gave partly right answers. Its about 3K-token summary keeps the topic but loses numbers, paths and reasons.
- Blackhole was not wrong more often: it had 9 wrong answers, against 7.5 for pi's default.
- Pi-vcc's summary holds the files and commits, the user's 15 newest messages and a short compressed tail with no tool results. It scored 13% on findings, against 46% for pi's default and 69% for blackhole. It depends on the agent calling `vcc_recall`. The scan counted only 16 recall calls in the 10 turns after 135 compactions.
- Blackhole's summary had a median of about 21K tokens, against about 2.5–3K for the others. Pi's default costs one Opus call per compaction (median $0.53), and the user waits for it.
- Limits: only 10 points; no tools for any method; every method used blackhole's cut; the main question writer was DeepSeek, the same model that writes blackhole's memory (the Opus check set kept the same order).

## Decision

On 2026-12-03, the recommendation was to keep pi-blackhole. A live two-week A/B test was dropped as unnecessary. The subagent-detection fix and `/blackhole cleanup` (about 1,700 leftover files in `~/.pi/agent/pi-blackhole/`) were recommended and not yet done.

## When to revisit

- A new blackhole, pi-vcc or pi release that changes the summary or the memory workers.
- A harness with smarter native compaction.
- Signs of lost context after compaction.

The trial can be run again with the scripts in `tmp/compact-report-nov/trial/`, in this order: `build.mts`, `pidefault.py`, `answer.py`, `grade.py`, `analyze.py`. They live under `tmp/`, so they are deleted with it.
