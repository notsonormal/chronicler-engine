# The compaction method: pi-blackhole kept after a three-way trial

On 2026-12-03 the owner kept pi-blackhole as the compaction method of pi. An offline trial on 10 real compactions scored blackhole 71 %, pi's default compaction 53 % and pi-vcc 28 %. A live two-week A/B test was dropped as unnecessary. The claims are about pi 1.5.0, pi-blackhole 0.5.17 and pi-vcc 0.12.1. The study files were deleted on 2026-12-05, so the main numbers are kept here.

Look at this again after a blackhole, pi-vcc or pi release that changes the summary or the memory workers, when a harness gets smarter native compaction, or on signs of lost context after a compaction.

## The trial (2026-12-03)

Ten main-session compactions were replayed: five 1st compactions and five later ones, up to the 7th. All methods kept the same recent messages. Opus answered fact questions from each context with no tools, and Opus graded the answers blind, in two passes that agreed 91 % of the time.

| Context | Main questions (74, by DeepSeek) | Check questions (23, by Opus) |
|---|---|---|
| blackhole | 71 % | 83 % |
| pi default | 53 % | 61 % |
| pi-vcc | 28 % | 20 % |
| no summary | 13 % | 7 % |

- Blackhole beat pi's default on 33 questions and lost on 10 (sign test p = 0.001). The gap grew at later compactions.
- Pi's default summary (about 3K tokens) kept the topic but lost numbers, paths and reasons. Blackhole's summary was about 21K tokens.
- Blackhole was not wrong more often: 9 wrong answers, against 7.5 for pi's default.
- Pi-vcc depends on the agent calling `vcc_recall`, and agents rarely did (16 calls in the 10 turns after 135 compactions).
- Limits: only 10 points, no tools for any method, every method used blackhole's cut, and the main question writer was the model that writes blackhole's memory.

## The 60-day scan (2026-10-04 to 2026-12-03)

- 67 of 536 main sessions compacted. Of the 122 compactions two judges could assess, 114 (93 %) continued with no sign of lost context.
- 65 % of the memory workers' input went to sessions that never compacted, because blackhole did not detect this repo's subagents. The memory workers cost roughly $30–70 over the 60 days.
- Recommended on 2026-12-03 and not done: a subagent marker so blackhole skips subagent sessions, and `/blackhole cleanup` for about 1,700 leftover files in `~/.pi/agent/pi-blackhole/`. The marker fix named the `delegate` extension. On 2026-12-03, `0aebe1a9` replaced `delegate` with pi-inline-subagents, so that fix no longer applies as written (superseded).
