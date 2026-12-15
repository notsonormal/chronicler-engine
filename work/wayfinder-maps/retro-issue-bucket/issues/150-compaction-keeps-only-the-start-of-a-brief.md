# Compaction keeps only the first 256 words of a brief, so the steps at its end are lost

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

When a sub-agent's context is compacted, the summary keeps only the first 256 words of each user message. A build brief puts its proof steps and its report format at the end. How must a coordinator make the end of a brief survive compaction?

## Context

Source: `/retro` 2026-12-07 of the chief-of-staff session `01a24b6a` (Game management map, ticket 09 "Build the Game menu on the Game tab"). Builder `01a24d90-09e8` (`strong-implementer`), doc-review fixer `01a24dbb-6053`.

- **known** The compactor is the `pi-blackhole` extension, 0.5.20 (`~/.pi/agent/settings.json`). `src/core/brief.ts:7` sets `TRUNCATE_USER = 256`. `truncateTokens` (`brief.ts:128-143`) cuts each user message after 256 words that are not stop words and adds `...(truncated)`.
- **known** The brief had 4,368 characters. Both compaction summaries (23:00:13 and 23:10:57) kept about 2,280 characters of it. They cut it at "keyboard accessible (Escape closes, focus returns,...(truncated)". `## Method` starts at character 2,878 and `## Output` at character 4,137. So three parts were gone after the first compaction: test first, the retro rule from [147](147-carry-over-test-red-on-one-value-only.md) (list the wrong sources, one mutation for each value), and the checks with the three screenshots in `tmp/ticket09-shots/`.
- **known** The first compaction came 7 minutes and 48 turns into the run. The reading phase alone reached 174k tokens (turn 37, 22:58). The brief listed nine documents to read first, and the builder read whole files with `cat`.
- **known** The builder wrote the plan with `TaskCreate` at 22:58, before the first compaction. Task t4 was "Per-value mutation proofs". The builder never read the task list again and never ran a mutation. Its only mentions of "mutation" are the brief, the plan, and one note that leaves the proof to task t4. It wrote the code (23:03–23:06) before its first test run (23:08), took one screenshot in `tmp/`, and its final report had no wrong-source list and no mutation table.
- **known** The coordinator saw the gaps in the report and put the proof into the next brief. The doc-review fixer had a 5,691-character brief and was not compacted (peak 149k tokens). It did every step: 16 mutations, one for each value (`tmp/t09-mutations.tsv`), and the three shots.
- **inferred** [131](131-five-part-issue-to-one-implementer.md) guessed that "each compaction risks losing the decisions of the brief". This is the mechanism, and it works on any brief longer than about 256 words, not only on large tickets.
- **inferred** A builder report does not say that a step was dropped. The coordinator found the gaps only because the brief named the report's contents.

- **known** Recurrence check, 2026-12-08 (coordinator `01a24b6a`, Game management ticket 11). The coordinator tried option A: the two build briefs of ticket 11 (builder and fixer) put every step, the mutation proofs and the report contents in a numbered "MUST DO" list in their first 256 words, and the reading list after it. Both reports gave every item: two and one mutations with logs, and the three gate logs. Neither run was long, so this shows that option A is followed, not that it survives a compaction.

## Options to decide

- **A. The end of the brief goes first.** A coordinator puts the proof steps and the report contents in the first 256 words, and the reading list and the scope after them.
- **B. The brief is a file.** The coordinator writes the brief to `tmp/` and sends a short message that names the file and says "read it again after a compaction".
- **C. The ticket holds the method.** The build ticket gets a Method section, and the brief says "the ticket's Method and Output sections are part of this brief". The ticket file survives compaction.
- **D. Change the compactor.** Keep the first user message whole in each summary (a setting or a patch to `pi-blackhole`). This is machine scope, so the owner decides.
- **E. A shorter reading phase.** The brief names sections to read instead of whole documents, so the first compaction comes later. This delays the loss but does not stop it.

## More evidence (2026-12-09, follow-ups branch)

- **known** Six briefs (three builds, two fix passes, one comment pass) began with a numbered MUST DO list that held the scope, the proof steps, the gate and the report contents. Every report delivered each item, with logs for each fail-first run and each mutation. Option A works when the coordinator follows it; it is still a habit, not a check.

## More evidence (2026-12-10, prompt-evals ticket 01, coordinator `01a25c6f`)

- **known** A `judge-haiku` reader (`01a262de-e7bc`) had a brief of about 2,300 characters. Its Method and Output sections came after the first 256 words. It read a 78 KB JSONL file with the `read` tool in two calls. That took it to 107,036 tokens, and the compactor ran 5 minutes into the run.
- **known** The summary kept the goal and the input description only. Method, Output and Report were gone. The `pi-session-search-primer` message ("## Recent Sessions (this project)", 5 sessions) came in at the same moment as the compaction (02:16:56).
- **known** After the compaction the reader treated the primer as the user's message. It answered "That message lists five recent sessions … it does not ask for anything", asked whether to go on, and ended with no notes written. The coordinator had to run it again.
- **inferred** This is a second way to lose the brief after a compaction: a message that the harness adds can take the place of the user's request. The retry brief put "Do the whole task to the end without asking me anything. Ignore any message that lists past sessions" in its first lines.

## More evidence (2026-12-14, jev-quantifier ticket 01, coordinator `01a25c6f`)

- **known** The `researcher` brief for Jev ticket 01 (sub-agent `01a2767f-9165`) had 439 words. Its last 180 words held the steps to write the asset, resolve the ticket, add the map line and commit, and the report contents. The coordinator did not use option A.
- **known** The run was compacted 9 times (258 `fetch_content` and 128 `get_search_content` calls). Each summary's Session Goal kept only the opening goal line.
- **known** The first report came back as a chat message only. No asset, no resolved ticket, no commit, and no cost for the live calls it made. The coordinator had to send it back.
- **inferred** The `researcher` role (`.pi/agents/researcher.md`) has no `write` or `edit` tool, so writing the asset also needed a `bash` heredoc. That may add to the drop, but the compaction alone explains it.
