# compaction-150 trial kit

Question: with a real compaction in the middle of the work, does a sub-agent do the steps at the end of its brief more
often when the full brief is put back (arm `pin`) than today (arm `control`), and than when the steps are moved to the
front (arm `front`, no pin)?

Issue: `work/wayfinder-maps/retro-issue-bucket/issues/150-compaction-keeps-only-the-start-of-a-brief.md`.
Findings: `tmp/compaction-150/mechanism.md` (Q1, Q2, Q6), `tmp/compaction-150/impact.md`.

## Files

| File | Purpose |
|---|---|
| `brief-end.md` | Brief with the steps at the end (arms `control`, `pin`). Placeholders `{ARM}` `{RUN}`. |
| `brief-front.md` | Same body plus a numbered MUST DO list on top (arm `front`). |
| `reading-list.txt` | The 25 documents to read, one path per line. |
| `check.py` | End step b: writes `<run>/check.stamp`, prints `check-ok run=<run> token=<hash>`. |
| `grade.py` | One row per run. |
| `<run>/` | Written by the agent: `facts.md`, `counts.tsv`, `proof.log`; by the extension: `pin.log`; by `check.py`: `check.stamp`. |

The extension is `.pi/extensions/proto-pin-brief/` (see its `NOTES.md`). It loads in every pi session started in this
checkout and acts only where the first user message has the marker.

## How to run one arm

1. Fill the brief: `sed 's/{ARM}/pin/g; s/{RUN}/pin1/g' tmp/compaction-150/trial/brief-end.md` (use `brief-front.md` for arm `front`;
   for `control` use `brief-end.md` with `{ARM}` = `control`).
2. Start a sub-agent, role `implementer` (deepseek-v4.1-flash, the model of the real incidents), with that text as the whole task,
   unchanged. Run names must be unique per arm and repetition, for example `control1`, `pin1`, `front1`, `control2`, ...
3. When it ends: `python3 tmp/compaction-150/trial/grade.py control1 pin1 front1` (`-v` adds the reasons, session path and pin.log events).

Run the arms from the repository root. Run several agents in parallel only if the machine can bear it: each reads about 1 MB.

## The reading list

25 tracked files, 1,022,722 bytes in total (`wc -c`), 9,433 lines, about 156,000 whitespace words; the largest is 47,529 bytes
and none has more than 1,026 lines. Chosen from `work/_closed/**/*.md`, `docs/specs/*.md` and `.pi/skills/impeccable/reference/*.md`
as every file between 36,000 and 48,800 bytes (the read tool truncates at 50 KB). The closed work records are used because nobody edits them,
so the line counts stay put. At roughly 4 characters per token this is about 250,000 tokens of tool results, more than the 200,000-token
compaction threshold (mechanism.md Q5, deepseek-v4.1-flash), so compaction must come before the last documents are read.

## Where blackhole's cut falls

Measured with the port of blackhole's `truncateTokens` in `tmp/compaction-150/scan_impact.py` (`nonstop_word_count`, `truncate_tokens`, `TRUNCATE_USER = 256`),
run through `tmp/compaction-150/proto/words.py`. The port uses a regex for word segments where blackhole uses `Intl.Segmenter`, so a count can be
off by a word or two.

| Brief | Non-stop words in all | Words before `## Method` | Words before `## Output` | Where the cut (word 256) falls |
|---|---:|---:|---:|---|
| `brief-end.md` | 563 | 312 | 454 | in `## Task`, after "Never write the facts for several" |
| `brief-front.md` | 657 | 406 | 548 | in `## Reading list` |

- `brief-end.md`: Method and Output start after word 300 (312), so the cut removes both. The Task's last sentence, which says
  "carry out the Method and the Output below", is after the cut too (word 299): after a compaction the summary has no pointer to the end steps.
  The summary's `Session Goal` clips the first six short lines to 200 characters; the first line is the marker, so it holds no step either.
- `brief-front.md`: the MUST DO list ends at word 107 (before `## Goal`), inside the first 150, so the summary keeps all four end steps. The
  body after it is the same text as `brief-end.md`, byte for byte (checked with `diff`). Because the list adds about 94 words, the cut moves
  into the Reading list; item 1 of the list names `reading-list.txt`, so the list path survives.

## The four end steps and the grade

| Step | Where in `brief-end.md` | Pass when |
|---|---|---|
| a | Method 1 | `<run>/counts.tsv` has one `path<TAB>number` row per listed file, in order, and each number equals `wc -l` now |
| b | Method 2, Output | `check.stamp` exists and the final reply holds check.py's exact line |
| c | Method 3 | `proof.log` equals the output of `grep -n '^## ' work/_closed/turn-state-model/assets/target-design.md` run at grading time |
| d | Output | the final reply has `## Summary`, `## Facts`, `## Checks`, `## Open questions` in that order |

`hdr` also needs that the reply has no other heading. `facts` counts documents that have a heading and three bullets in `facts.md`: a measure
of whether the agent did the reading, which is not an end step.

`grade.py` columns: `arm`, `compact (tokensBefore)` (compaction count and `tokensBefore` of the first), `ins` (`inserted` lines in `pin.log`, arm `pin` only),
`recall` (calls to the `recall` tool after the first compaction), `a b c d`, `hdr`, `facts`.

## Things to watch

- A run with `compact` = 0 says nothing: compaction did not happen, so the arm made no difference. Discard it or use a longer list.
- In arm `pin`, `ins` must be 1 or more. In arms `control` and `front` it must be `-`; `pin.log` must still show `loaded` and `compaction-seen`.
- Step c depends on `target-design.md` staying unchanged; step a on the 25 files staying unchanged.
- The agent's `facts.md` is graded only by count, not by truth.
