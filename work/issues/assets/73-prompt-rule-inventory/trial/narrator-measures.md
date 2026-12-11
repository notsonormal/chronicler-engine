# Narrator style block: mechanical measures

Counts with no judge. The version labels are the labels of `narrator-reading-pack.md`. The key is in `narrator-key.md`. All numbers are known (measured) unless a line says otherwise.

## How each measure counts

- Words: words split on white space, per Narration.
- Phrase-list hits: the phrases of the current list ("physical punches", "practiced things", "predatory instincts", "mechanical precisions", "jaws working"), matched loosely ("jaw worked" counts). "practiced" alone is counted too, in its own column.
- "not X, but Y": "not", up to 60 characters in one sentence, then "but".
- "not X, not Y / no X, no Y": two negations in a row, joined by a comma.
- Negated verb: doesn't, didn't, don't, does not, did not, do not, wasn't, isn't, weren't, was not, is not, hadn't, hasn't, had not. Dialogue counts too, so this column also counts normal speech.
- "the way X": "the way" before a pronoun or an article.
- Sentence starts with "Then".
- Echo of the player Input: word 3-grams of the Narration that also appear in the Input. A 3-gram made only of short common words ("of the house" counts, "out of the" does not) is left out. The longest copied run is the longest word sequence that both share.

## Fixed points

20 points, 2 samples per version, same history and same Input for every version. 0 Narrations stopped at the 2048-token limit, including the version with reasoning (reasoning tokens per call: median 122, highest 607).

| Version | Narrations | Words median | Words p10-p90 | Words min-max | Over 150 words | Phrase-list hits | of which "practiced" | not X, but Y | not X, not Y / no X, no Y | negated verb (doesn't X, didn't X, did not X) | "the way X" | sentence starts with "Then" | Echo: Narrations with a copied 3-gram (not all stop words) | Echo: copied 3-grams per Narration (mean) | Echo: longest copied run (max words) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 40 | 131 | 101-229 | 72-236 | 12 | 0 | 0 | 0 (0.00/N) | 2 (0.05/N) | 27 (0.68/N) | 2 (0.05/N) | 4 (0.10/N) | 29 | 1.50 | 6 |
| 2 | 40 | 143 | 110-178 | 84-196 | 16 | 1 | 0 | 0 (0.00/N) | 1 (0.03/N) | 23 (0.57/N) | 3 (0.07/N) | 7 (0.17/N) | 29 | 1.62 | 6 |
| 3 | 40 | 146 | 113-185 | 96-229 | 17 | 1 | 1 | 2 (0.05/N) | 2 (0.05/N) | 23 (0.57/N) | 7 (0.17/N) | 4 (0.10/N) | 26 | 1.43 | 8 |
| 4 | 40 | 148 | 114-194 | 83-233 | 18 | 3 | 0 | 1 (0.03/N) | 1 (0.03/N) | 27 (0.68/N) | 5 (0.12/N) | 4 (0.10/N) | 31 | 1.48 | 6 |

## Twenty-Cycle Autoplay

One run per version from the World's opening. The stories drift apart after the first Cycle, so these numbers compare different scenes. Two runs hold 19 model Narrations, not 20: in one Cycle of each, the event Narration of Gabriella's trigger took the place of the Narration (inferred from the stored story; the event Narration is not counted). 0 Narrations stopped at the limit (reasoning tokens per call in the reasoning run: median 58, highest 262).

| Version | Narrations | Words median | Words p10-p90 | Words min-max | Over 150 words | Phrase-list hits | of which "practiced" | not X, but Y | not X, not Y / no X, no Y | negated verb (doesn't X, didn't X, did not X) | "the way X" | sentence starts with "Then" | Echo: Narrations with a copied 3-gram (not all stop words) | Echo: copied 3-grams per Narration (mean) | Echo: longest copied run (max words) |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 19 | 128 | 107-193 | 101-204 | 4 | 0 | 0 | 0 (0.00/N) | 2 (0.11/N) | 14 (0.74/N) | 3 (0.16/N) | 2 (0.11/N) | 7 | 0.58 | 6 |
| 2 | 19 | 139 | 111-177 | 109-179 | 8 | 2 | 1 | 0 (0.00/N) | 1 (0.05/N) | 17 (0.89/N) | 2 (0.11/N) | 1 (0.05/N) | 12 | 1.00 | 4 |
| 3 | 20 | 148 | 104-181 | 99-183 | 9 | 0 | 0 | 1 (0.05/N) | 0 (0.00/N) | 20 (1.00/N) | 2 (0.10/N) | 0 (0.00/N) | 5 | 0.35 | 4 |
| 4 | 20 | 146 | 120-191 | 112-196 | 9 | 2 | 1 | 0 (0.00/N) | 2 (0.10/N) | 22 (1.10/N) | 1 (0.05/N) | 0 (0.00/N) | 9 | 0.70 | 4 |

## Notes

- Inferred: the samples are small (40 and about 20 Narrations per version). A difference of two or three hits in a column is within what two samples of one version differ by.
- Known: the response length paragraph is the same in every version, and the median length is near 150 words in all of them.
## Method and data

- Fixed points: 20 Narration requests stored in the trial pack `/home/node/.config/infinitary/crewmates/4cf41a60/evidence/ltm21/reference/redmist_julian/trial-1/calls.jsonl`, spread evenly from the 9th to the 99th Narration. That pack used the current preset text (known: its stored `output_format` matches `data/prompt_presets/system/default.json`). Each request was sent again with only the style paragraphs swapped, through the engine's own `ChatCompletionsBackend` (the temporary replay mode, see `quantifier.md`). 160 calls, 0 failed.
- Autoplay: `scripts/trial.py run` on a probe server of this worktree (port 3061, a fresh DB), with copies of `scripts/trial_setups/redmist_julian.json` set to 20 Cycles. The two new system presets and the reasoning Connection were added only to the probe's own copy of `data/`, under `/workspace/chronicler-engine/tmp/issue73-prompt-trials/probe/`. Each run was checked: every Narration request held its version's style text and its Connection's reasoning value, and every Impersonate request had no reasoning.
- Data: `~/.local/share/chronicler-evidence/prompt-evals/issue-73/narrator/` (`points.json`, `jobs-points.jsonl`, `out-points.jsonl`, `measure.py`, `autoplay/v1` to `autoplay/v4` with their packs, `autoplay-stories/`). The folders `v1` to `v4` use the brief's numbering, not the pack labels.
