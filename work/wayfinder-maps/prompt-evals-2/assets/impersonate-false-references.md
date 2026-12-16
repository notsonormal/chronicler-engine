# Impersonate false references after the ticket 10 rewrite

Ticket: [02 Measure the Impersonate false references](../issues/02-impersonate-false-reference-after-the-rewrite.md). Run on 2026-12-15 and 2026-12-16.

## Verdict

- **Not a preset effect (inferred).** With one reader on the same replays, the rewrite has fewer `false_reference` items than the old shared preset, not more: `9/180` (5.0 %) against `3/180` (1.7 %), Fisher exact `p = 0.14`. On the two Novel sets alone: `5/120` against `2/120`. The ticket 11 rise (`3/30 → 9/30`) does not reproduce, and no fault read points at a changed sentence.
- **Mostly a reader effect (inferred).** `judge-sonnet`, with a brief that says "clear faults only", read the very 60 Impersonate items that `judge-hydrogen` read in ticket 11: it flags `1/30` reference and `1/30` rewrite, where `judge-hydrogen` flagged `3/30` and `9/30`. It agrees with 2 of hydrogen's 12 flags and adds none (`2` against `12` of 60, `p = 0.008`).
- **The rest is noise and story (inferred).** Which items a reader flags depends on the story; 11 of the 60 cases carry any flag, and 10 of those 11 are flagged in only one version. The ticket 11 sides were also different Games (the rewrite side was played with the rewritten Narrator presets too), so the gap between `3/30` and `9/30` cannot be pinned to the Impersonate preset even if the reader were the same (guessed: it was not tested).
- **No change is proposed.** The ticket proposes one only for a preset effect.

## Method

- **Trial (known).** `python scripts/eval/loop.py run` on `impersonate-third-low`, `impersonate-second-low` and `impersonate-if-low` (20 cases each), `opencode-go-deepseek-v4.1-flash`, `--reasoning-effort low`, `--repeats 3`, `--workers 4`. `base` is the stored request, which is the old shared preset (`git show 99c7b48c~1:data/prompt_presets/impersonate/default.json`; the cases were played on `9eac382e`). `rewrite` replaces three blocks with the shipped presets rendered the same way as the engine (`impersonate/default.json` for the two Novel sets, `impersonate/if_default.json` for the Interactive Fiction set). Before any call every edit was checked on 20 of 20 cases of its set: the old text appears exactly once, the result has no `{{`, and only the `<role>` intro, `<instructions>` and `<output_format>` of the first and last Message change (the `<writing_style>` line is identical in both versions). The shipped presets are unchanged since `99c7b48c` (`git log 99c7b48c..HEAD -- data/prompt_presets/impersonate` is empty).
- **Answers (known).** 360 answers (3 sets × 20 cases × 2 versions × 3 repeats), 0 failed, 0 invalid, `finish_reason` `stop` on all. Median words, `base` / `rewrite`: third `149.5 / 156.5`, second `133.5 / 144.0`, Interactive Fiction `143.5 / 45.0` (the short Action, as intended).
- **Reading (known).** `judge-sonnet` (`anthropic/claude-sonnet-5-5`, thinking `high`) read all 360 answers blind in 30 chunks of 12: two cases of one set per chunk, the 6 answers of each case (2 versions × 3 repeats) shuffled under opaque ids `I001`–`I360`. The key is `blind-key.json`, outside the reader's folder. The reader scored `false_reference` only, against a page built from what the writer saw: the story memory, the Messages of the stored request, and the scene. The brief got a document review before the reading (reviewer sub-agent; 4 blocking and 10 minor points, all applied: for example that a scene block can lag behind the Messages, that a paraphrase is not a misquote, and the citation rules).
- **Verification (known).** Every flagged `quote` and `earlier_quote` was checked by script against the answer and the case file: `12/12` verified.
- **Reader check (known).** Six more chunks of 10: the 60 Impersonate answers of ticket 11 (30 reference, 30 rewrite), with the same `judge-sonnet`, a brief adapted to the whole-story histories that `judge-hydrogen` had (no story memory, per item `history_length`), and the same shuffling. Its flags verified `2/2`. This variant of the brief had no separate document review (it is the reviewed brief with the memory and scene parts removed).

## Rates (`false_reference`, `judge-sonnet`)

Items flagged out of items read; repeats are the three replays r1, r2, r3 (20 items per set and repeat).

| Set | `base` (old preset) | `base` repeats | `rewrite` (shipped) | `rewrite` repeats |
|---|---|---|---|---|
| Novel third | `1/60` (1.7 %) | `0/20, 1/20, 0/20` | `1/60` (1.7 %) | `1/20, 0/20, 0/20` |
| Novel second | `4/60` (6.7 %) | `1/20, 1/20, 2/20` | `1/60` (1.7 %) | `0/20, 1/20, 0/20` |
| Interactive Fiction | `4/60` (6.7 %) | `3/20, 0/20, 1/20` | `1/60` (1.7 %) | `0/20, 1/20, 0/20` |
| All three | `9/180` (5.0 %) | `4/60, 2/60, 3/60` (3.3–6.7 %) | `3/180` (1.7 %) | `1/60, 2/60, 0/60` (0.0–3.3 %) |

The repeat spread (3.3–6.7 % against 0.0–3.3 %) is as large as the difference between the versions, so the table shows no rise and no clear fall. The differences are at most 3 items per cell.

### The same reader on the ticket 11 items

| Items of ticket 11 | `judge-hydrogen` | `judge-sonnet` | both |
|---|---|---|---|
| Reference (third / second / Interactive Fiction) | `3/30` (0 / 2 / 1) | `1/30` (0 / 1 / 0) | 1 |
| Rewrite (third / second / Interactive Fiction) | `9/30` (3 / 3 / 3) | `1/30` (0 / 1 / 0) | 1 |

Ticket 11 [reports](../../../_closed/prompt-evals/assets/whole-game-check.md#impersonate-30-reference-vs-30-rewrite) the rewrite split as `4 / 4 / 1`; the labels file in the evidence folder gives `3 / 3 / 3` by the setup of the key (`if-full` counts as Interactive Fiction here). I did not reconcile the two splits; the totals `3` and `9` agree.

The readings that gave the earlier numbers: `judge-opus` on the replays (`5/30` against `5/30`, same case sets as this trial, one repeat) and `judge-hydrogen` on whole Games (`3/30` against `9/30`). The new reading of the replays (`judge-sonnet`) lands on the Opus side: low and level. Opus, hydrogen and sonnet each used a different brief, so "reader" here means reader plus brief (known); I did not separate the two.

## The 12 faults read (`judge-sonnet`, all quote-verified)

| Id | Set, case | Version | Fault (answer against the page) |
|---|---|---|---|
| I072 | third, 143 | rewrite | "I opened the top drawer and I found a photograph in it": Message `[67]` puts it in the second drawer. Clear. |
| I300 | third, 366 | base | "You turned your shoulder to a drawer": the page says Bernard did. |
| I323 | if, 283 | base | "He gave us a name for the account": Bernard named no account. |
| I354 | second, 239 | base | "Two weeks past the funeral": the letter is dated before the funeral. |
| I281 | second, 303 | base | "ten days back" for a visit the memory dates "yesterday". |
| I259 | if, 261 | base | "a fortnight in your apron pocket": the key had passed on. |
| I102 | if, 121 | base | "You said the string let go on its own": a different Character said it and has left. |
| I320 | second, 345 | base | "I asked her. She'd never heard of it": Julian never asked. |
| I103 | second, 161 | base | "the flat of his hand on the desk's cold edge": Julian is in the clinic, not at the study desk. |
| I251 | if, 387 | base | "grey-haired man": the memory says fair hair. |
| I223 | if, 387 | rewrite | "a man who swore his name was worth nothing": the letter only says he will learn what his name is worth. Borderline (a paraphrase; the reader flagged it). |
| I326 | second, 121 | rewrite | "Ledger Street four": the page names number fourteen. |

Kinds (known): a wrong detail against a named Message, a wrong time span, a wrong speaker. These are the same kinds as the 9 items of ticket 11. Nothing in them depends on a sentence that the rewrite added: the changes for the Novel presets are the next-turn sentence, "side" for "perspective", the removal of "as the story does", and the two pronoun rules (inferred from the preset text and the faults).

## Claims I could not verify

- **Whether `judge-hydrogen` over-flagged or `judge-sonnet` under-flags (unknown).** The two disagree on 10 items, and there is no third reader on them. Spot reading in ticket 11 called the hydrogen items genuine slips. In the hydrogen labels I read, a few are clear (I004 repeats an act already done, I006 calls Bernard Mrs. Doyle's grandfather, I008 names the wrong ledger owner) and some are marginal (I021, I025 and I048 carry no reason). Neither reader was calibrated against the other.
- **Whether a story effect explains ticket 11's `3 → 9` (guessed).** The ticket 11 sides are different Games (the rewrite side also had the rewritten Narrator), and the replays here use one story per set. A fix would need several stories per setup, which is a different trial.
- **Reader recall of `judge-sonnet` (unknown).** `12/360` flags is a low rate. Its two flags on the ticket 11 items were verified, but I did not plant faults.
- **The reading load (inferred).** The 6 answers of one case share a chunk, so a reader may see a fault as one of several variants. It also sees the lengths: in the Interactive Fiction set the rewrite is a 45-word Action and `base` is 143 words, so the version is visible there even though no name is given. The shorter answer has fewer claims, so it can lower the Interactive Fiction rate for a reason other than an instruction.
- **Reader cost (unknown).** The cost of the `judge-sonnet` sub-agent calls is not in `usage.opencode.list_cost` and I did not measure it.

## Cost

`usage.opencode.list_cost`: `$0.3097` for the 360 answers (`$0.1061` third, `$0.0980` second, `$0.1056` Interactive Fiction) plus `$0.0030` for a 4-answer smoke run: `$0.3127`, under the `$0.80` cap.

## Evidence

`~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-02/`: `make_versions.py` and `versions-*.json`, the trial folders `run-third`, `run-second`, `run-if`, `smoke`; `build_blind.py`, `brief-blind-sonnet.md`, `blind-sonnet/` (chunks, labels), `blind-key.json` (the key), `labels-verified.json`, `analyze.py`; and for the reader check `build_agree.py`, `brief-agree.md`, `blind-sonnet-agree/`, `agree-key.json`, `agree-labels-verified.json`, `analyze_agree.py`.
