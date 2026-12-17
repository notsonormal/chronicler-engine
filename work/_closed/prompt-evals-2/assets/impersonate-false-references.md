# Impersonate false references after the ticket 10 preset rewrite

Ticket: [02 Measure the Impersonate false references](../issues/02-impersonate-false-reference-after-the-rewrite.md). Run on 2026-12-15 and 2026-12-16.

## Words

- **`false_reference`.** A report-only criterion of [criteria.md](../../../_closed/prompt-evals/assets/criteria.md). It is a fault when the Impersonate Input refers to something the page shows did not happen or was not said, or acts against a fact on the page. Only clear faults count.
- **Ticket 10 preset rewrite.** Ticket 10 wrote `impersonate/default` again for the Novel Narrator Mode and added `impersonate/if_default` for the Interactive Fiction Narrator Mode. In this file "new preset" means those two presets as shipped. It is not the Rewrite of the glossary.
- **Replay.** A stored LLM call sent again, with named text edits, through `scripts/eval/loop.py run`.
- **`base` and `new`.** In the trial, `base` is the stored request, which holds the preset from before ticket 10 (`99c7b48c~1`). `new` is the stored request with the shipped preset of the Narrator Mode swapped in. The evidence files call the `new` version `rewrite`.
- **Blind.** The reader does not know which version wrote an answer. The version key stays outside its folder.
- **`judge-sonnet`, `judge-hydrogen`, `judge-opus`.** LLM readers: sub-agents that label answers against a brief. A label depends on the model and on the brief it was given.
- **Fisher exact test.** A test of whether two fault counts differ by more than chance. It treats every item as an independent draw.

## Verdict

Every claim carries its status.

- **No rise seen in the replays (known counts, inferred reading).** `judge-sonnet` flags `9/180` (5.0 %) of the `base` answers and `3/180` (1.7 %) of the `new` answers. The Fisher exact `p` is `0.14`. That test is optimistic: the 180 answers are 60 cases read 3 times each, so they are not independent. A preset effect of a few percent is not excluded. The Wilson 95 % upper bound for `3/180` is `4.8 %`, and the interval for `9/180` is `2.7–9.2 %`, so the two overlap. The reader flags few items, so a small effect would be hard to see.
- **The two readers disagree on ticket 11's items (known).** `judge-sonnet` read the 60 Impersonate answers that `judge-hydrogen` read in ticket 11. It flags `2/60` where `judge-hydrogen` flagged `12/60`, and they share 2 flags (unpaired Fisher exact, `p = 0.008`). The readers had different briefs, so the difference is reader plus brief. Which one is right is not known. The brief for the 60 items had no separate document review.
- **The ticket 11 rise is not explained (inferred).** It could come from the reader and brief, from the story, or from the preset. The ticket 11 sides were different Games. The new side was probably also played with the rewritten Narrator presets (inferred from the ticket 11 report, not re-checked). This trial did not test a story effect.
- **No change is proposed.** The ticket asks for one only if a preset effect is found, and none is shown.

## Method

- **Trial (known).**
  - Command: `python scripts/eval/loop.py run` on `impersonate-third-low`, `impersonate-second-low` and `impersonate-if-low` (20 cases each). Connection `opencode-go-deepseek-v4.1-flash`, `--reasoning-effort low`, `--repeats 3`, `--workers 4`.
  - `base` holds the old shared preset (`git show 99c7b48c~1:data/prompt_presets/impersonate/default.json`). The cases were played on `9eac382e`.
  - `new` replaces three blocks of the first LLM message with the shipped presets, rendered the way the engine renders them. The two Novel sets get `impersonate/default.json` and the Interactive Fiction set gets `impersonate/if_default.json`.
  - Before any call, every edit was checked on 20 of 20 cases of its set. The old text appears exactly once and the result has no `{{`. Only the role introduction, the instructions and the output format of the first and last LLM message change. The writing style line is the same in both versions.
  - The shipped presets are unchanged since `99c7b48c` (`git log 99c7b48c..HEAD -- data/prompt_presets/impersonate` is empty).
- **Answers (known).** 360 answers (3 sets × 20 cases × 2 versions × 3 repeats), 0 failed, 0 invalid, `finish_reason` `stop` on all. Median words, `base` / `new`: third `149.5 / 156.5`, second `133.5 / 144.0`, Interactive Fiction `143.5 / 45.0` (the short Impersonate Input, as intended).
- **Reading (known).**
  - `judge-sonnet` (`anthropic/claude-sonnet-5-5`, thinking `high`) read all 360 answers blind, in 30 chunks of 12. A chunk holds two cases of one set, with the 6 answers of each case (2 versions × 3 repeats) shuffled under opaque ids `I001`–`I360`. The key is `blind-key.json`, outside the reader's folder.
  - It scored `false_reference` only. The page it read is what the writer saw: the Story memory, the Messages of the stored request, and the scene.
  - The brief got a document review before the reading (a reviewer sub-agent: 4 blocking and 10 minor points, all applied). The review text is `brief-document-review.md`.
- **Verification (known).** A script checked every flagged `quote` and `earlier_quote` against the answer and the case file: `12/12` verified.
- **Reader check (known).** Six more chunks of 10 hold the 60 Impersonate answers of ticket 11 (30 reference, 30 new), read by the same `judge-sonnet`. Its brief is the reviewed brief with the Story memory and scene parts removed and a per-item `history_length`, to match the whole-story histories that `judge-hydrogen` had. It had no separate document review. Its 2 flags verified `2/2`.

## Rates (`false_reference`, `judge-sonnet`)

Items flagged out of items read. Repeats are the three replays r1, r2, r3 (20 items per set and repeat).

| Set | `base` | `base` repeats | `new` | `new` repeats |
|---|---|---|---|---|
| Novel third | `1/60` (1.7 %) | `0/20, 1/20, 0/20` | `1/60` (1.7 %) | `1/20, 0/20, 0/20` |
| Novel second | `4/60` (6.7 %) | `1/20, 1/20, 2/20` | `1/60` (1.7 %) | `0/20, 1/20, 0/20` |
| Interactive Fiction | `4/60` (6.7 %) | `3/20, 0/20, 1/20` | `1/60` (1.7 %) | `0/20, 1/20, 0/20` |
| All three | `9/180` (5.0 %) | `4/60, 2/60, 3/60` (3.3–6.7 %) | `3/180` (1.7 %) | `1/60, 2/60, 0/60` (0.0–3.3 %) |

The repeat spread (3.3–6.7 % against 0.0–3.3 %) is about as large as the gap between the versions. The table shows no rise. It does not show a clear fall either, because the gap is at most 3 items per cell. Novel alone (third plus second): `5/120` against `2/120`.

### The two readings of ticket 11's items

| Items of ticket 11 | `judge-hydrogen` | `judge-sonnet` | both |
|---|---|---|---|
| Reference (third / second / Interactive Fiction) | `3/30` (0 / 2 / 1) | `1/30` (0 / 1 / 0) | 1 |
| New (third / second / Interactive Fiction) | `9/30` (3 / 3 / 3) | `1/30` (0 / 1 / 0) | 1 |

### The earlier Opus reading

Ticket 10's blind `judge-opus` reading used 10 of the 20 cases of each set, repeat 1 only. It found `5/30` against `5/30` (16.7 % both). `judge-sonnet` finds 5.0 % against 1.7 % on all 20 cases and 3 repeats. Both show no rise, at different rates. Opus, hydrogen and sonnet each used a different brief, so a difference between them is reader plus brief (known). I did not separate the two.

### A contradiction with ticket 11's report

- **Reported** in [whole-game-check.md](../../../_closed/prompt-evals/assets/whole-game-check.md#impersonate-30-reference-vs-30-rewrite): reference `1 / 1 / 1` (third / second / Interactive Fiction), rewrite `4 / 4 / 1`, Novel `2/20 → 8/20`.
- **The labels file** (`ticket-11/blind-hydrogen/labels.jsonl` with `blind-key.json`) **gives**: reference `0 / 2 / 1`, rewrite `3 / 3 / 3`, Novel `2/20 → 6/20`, counting the `if-full` pack as Interactive Fiction.
- Only the totals (`3` and `9`) agree. This trial uses the labels file. I did not find the cause of the difference.
- The ticket's own Context line copied the report's split. It is marked there as contradicted.

## The 12 faults read (`judge-sonnet`, all quote-verified)

10 of the 12 are clear. I223 and I354 are borderline: I223 is a paraphrase, and for I354 the page gives no funeral date. (The review that asked for this edit wrote "11 of 12 are clear" and named two borderline items, which cannot both hold. I count 10 and 2.) Three of the 12 are on `new` (I072, I223, I326).

| Id | Set, case | Version | Fault (answer against the page) |
|---|---|---|---|
| I072 | third, 143 | `new` | "I opened the top drawer and I found a photograph in it": Message `[67]` puts it in the second drawer. Clear. |
| I300 | third, 366 | `base` | "You turned your shoulder to a drawer": the page says Bernard did. |
| I323 | Interactive Fiction, 283 | `base` | "He gave us a name for the account": Bernard named no account. |
| I354 | second, 239 | `base` | "Two weeks past the funeral": the page gives no funeral date, only that the letter came before it. Borderline. |
| I281 | second, 303 | `base` | "ten days back" for a visit the Story memory dates "yesterday". |
| I259 | Interactive Fiction, 261 | `base` | "a fortnight in your apron pocket": the key had passed on. |
| I102 | Interactive Fiction, 121 | `base` | "You said the string let go on its own": a different Character said it and has left. |
| I320 | second, 345 | `base` | "I asked her. She'd never heard of it": Julian never asked. |
| I103 | second, 161 | `base` | "the flat of his hand on the desk's cold edge": Julian is in the clinic, not at the study desk. |
| I251 | Interactive Fiction, 387 | `base` | "grey-haired man": the Story memory says fair hair. |
| I223 | Interactive Fiction, 387 | `new` | "a man who swore his name was worth nothing": the letter only says he will learn what his name is worth. Borderline, a paraphrase. |
| I326 | second, 121 | `new` | "Ledger Street four": the page names number fourteen. |

- **Kinds (known).** A wrong detail against a named Message, a wrong time span, a wrong speaker.
- **Comparison with ticket 11 (inferred).** These are the same kinds as ticket 11's "detail slips". I judged the match from the labels, not from a side-by-side reading.
- **Cause check (done for the Novel presets only).** For the Novel presets, nothing in the faults depends on a sentence that ticket 10 changed: the next-turn sentence, "side" for "perspective", the removal of "as the story does", and the two pronoun rules. For Interactive Fiction, the changes are the Action rules, the 60-word cap and the one-beat rule. I did not check those against the 5 Interactive Fiction faults (I323, I259, I102 and I251 on `base`, I223 on `new`).

## Claims I could not verify

- **Which reader is right (unknown).** The two readers split on 10 of the 12 hydrogen flags, and there is no third reader. Spot reading in ticket 11 called the hydrogen items genuine slips. In the hydrogen labels I read, some are clear (I004 repeats an act already done, I006 calls Bernard Mrs. Doyle's grandfather, I008 names the wrong ledger owner) and some are marginal (I021, I025 and I048 carry no reason). Neither reader was calibrated against the other.
- **A story effect behind ticket 11's `3 → 9` (guessed).** Ticket 11 had one Game per setup. A test would need several stories per setup, which is a different trial.
- **The recall of `judge-sonnet` (unknown).** `12/360` flags is a low rate. I did not plant faults.
- **A small preset effect (unknown).** The upper bound of `4.8 %` for `3/180` leaves room for a few points.
- **The reading load (inferred).** The 6 answers of one case share a chunk, so a reader may see a fault as one of several variants. In the Interactive Fiction set the `new` answer is a 45-word Impersonate Input and the `base` answer 143 words, so the version is visible, and the shorter answer has fewer claims to get wrong.
- **The cost of the reader (unknown).** The `judge-sonnet` and reviewer sub-agent calls are not in `usage.opencode.list_cost`, and I did not measure them.

## Cost

`usage.opencode.list_cost` of the replays only: `$0.3097` for the 360 answers (`$0.1061` third, `$0.0980` second, `$0.1056` Interactive Fiction) plus `$0.0030` for a 4-answer smoke run, `$0.3127` in all. The trial budgets were `$0.20` per set and `$0.05` for the smoke run. The reader calls are not included.

## Evidence

`~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-02/`:

- the trial: `make_versions.py`, `versions-*.json`, and the folders `run-third`, `run-second`, `run-if`, `smoke`;
- the reading: `build_blind.py`, `brief-blind-sonnet.md`, `brief-document-review.md` (the document review of that brief, copied from its session file), `blind-sonnet/` (chunks, labels), `blind-key.json` (the key), `labels-verified.json`, `analyze.py`;
- the reader check: `build_agree.py`, `brief-agree.md`, `blind-sonnet-agree/`, `agree-key.json`, `agree-labels-verified.json`, `analyze_agree.py`.
