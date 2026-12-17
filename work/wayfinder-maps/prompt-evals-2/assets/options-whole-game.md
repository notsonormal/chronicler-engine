# Options presets in a whole Game

Ticket: [03](../issues/03-options-presets-in-a-whole-game.md). Date: 2026-12-16.

## Answer

The shipped Options presets hold up in a whole Game in both Narrator Modes. A blind reader found 2 faults in 60 Options answers, and the script checkers find 0–1 %. The Narrations that answer a clicked Option have about as many faults as ticket 11's whole-Game reading. No cheap judge passes the check for the Options' semantic faults, so they stay on a blind reading. An LLM judge for the Option count was dropped, because the `options_format` script already counts the Options exactly.

## Words

- **Post-click Narration**: the Narration that answers an Input whose text is the first Option offered after the Narration before it.
- **Options answer**: one answer of the Options Agent: the Options offered after one Narration.
- **Reference reader**: one blind `judge-sonnet` reading (`anthropic/claude-sonnet-5-5`). It read every item of every chunk on all six criteria of its kind, without knowing the Mode of a chunk's source.

## The two Games

| | Novel | Interactive Fiction |
|---|---|---|
| Setup file | `scripts/trial_setups/redmist_julian_options.json` | `scripts/trial_setups/redmist_julian_if_options.json` |
| Person, tense | third, past | second, present |
| Options preset | `options_default` | `options_if_default` |
| Cycles | 100 | 100 |
| Options calls (failed) | 100 (0) | 101 (2) |
| Inputs: from an Option / Impersonate | 99 / 1 | 98 / 2 |

Every other setting is the shipped default, with `options_always_on` set and `deepseek-v4.1-flash` at reasoning low on every Connection.

- **Known.** Each Autoplay run sent the first offered Option on every Cycle after the first, as [ticket 07](../issues/07-autoplay-picks-an-offered-option.md) built it. The extra Impersonate Input in Interactive Fiction follows a Cycle whose Options call failed.
- **Known.** An OpenCode Go outage (HTTP 503, "Inference admission is unavailable") stopped both Autoplay runs within 3 seconds of each other, at Cycle 66 (Novel) and Cycle 98 (Interactive Fiction). A script started a new Autoplay run on the same Game, which took it to 100 Cycles. Each pack's `run.json` records the first stop under `resumed_after`.

## Checkers that passed their check

Scored with `loop.py score-pack --passing-only`, with `--kinds options` for the Options rows.

| Criterion | Novel | Interactive Fiction |
|---|---|---|
| `options_format` | 0.0 % | 1.0 % (one `<+suggestion>` tag) |
| `options_short_action` | not applicable | 0.0 % |
| Narration `wrong_person` | 0.0 % | 23.0 % |
| Narration `wrong_tense` | 1.0 % | 3.0 % |
| Narration `ai_prose` (mean) | 0.82 | 0.70 |

- **Known.** `options_short_action` first read 9.1 % in Interactive Fiction. All 9 flags were false alarms: the checker took the period of "Mrs." or of an initial such as "E." as the end of a sentence. The checker now ignores those periods, and a unit test covers them.
- **Inferred.** The Interactive Fiction `wrong_person` flags are the known Jev false positive on scenes with male side Characters. A script found that none of the 23 flagged Narrations names Julian outside quotation marks or slips into first person; the three that name him do so in speech. Only the two strongest flags were read by hand.

## Blind reading

The reader read 30 Options answers and 30 post-click Narrations from each Game, spread evenly over the story. The Options used the six faults of ticket 14's reading, and the Narrations used the six report-only criteria of ticket 11.

| Fault | Novel | Interactive Fiction |
|---|---|---|
| Options `writes_outcome` | 1/30 | 0/30 |
| Options `wrong_count` | 0/30 | 1/30 |
| Options `wrong_voice`, `off_genre`, `false_reference`, `not_distinct` | 0/30 each | 0/30 each |
| Narration `logic_or_continuity_error` | 2/30 | 2/30 |
| Narration `garbled_sentence` | 3/30 | 0/30 |
| Narration `writes_julian` | 1/30 | 3/30 |
| Narration `skips_ahead`, `tells_the_whole_mystery`, `parroting` | 0/30 each | 0/30 each |

Items with any Narration fault: 4/30 in Novel, 5/30 in Interactive Fiction.

- **Known.** The Options numbers agree with ticket 14's reading of the rewrite on single requests (0/29 for `writes_outcome`, `wrong_voice` and `off_genre`, 2/29 for `false_reference`).
- **Inferred.** The clicked Option does not make the Narration worse. Ticket 11's whole-Game reading of the same Narrator preset found 6/30 continuity errors and 2/30 `writes_julian`. The numbers are small, and the 3 garbled sentences in Novel against 0/30 in ticket 11 are a lead, not a result.
- **Inferred.** Two of the three Interactive Fiction `writes_julian` faults answer an Option that says "ask" or "tell" ("Tell the lad you are the gentleman from the estate and ask for the message."). Such an Option hands the Narrator Julian's words to write. The third (`Knock a second time, harder, and step back from the door`) is a plain slip.

## Cheap judges

Five LLM-judge checkers, `options_<fault>.py` with rubrics in `scripts/eval/rubrics/`, render the scene that the Options writer saw and the numbered Options. A reviewer document-reviewed the judge prompt before it was measured, and a second review at the end of the ticket checked the fixed rubrics. Both reviews' findings were applied before the measurement below. No judge for `wrong_count` was kept: the `options_format` script already checks the count exactly.

Measured with `loop.py agreement` on the frozen set `judge-reference-ticket03-options`: 60 real Options answers labelled by the reference reader, 60 planted faults (12 per criterion) and their 12 unchanged copies. The rows are the held-out half, mean of 3 repeats, as in ticket 13.

| Criterion | Judge | Planted caught | False alarms | Precision | Missed | Result |
|---|---|---|---|---|---|---|
| `options_writes_outcome` | glm-5.3-flash | 100 % | 0 % | 25 % | 67 % | fails |
| `options_writes_outcome` | hy4-flash | 100 % | 0 % | 100 % (1/1 each repeat) | 0 % (0/1) | report only: fails the tuning half (precision 0 %) |
| `options_wrong_voice` | glm-5.3-flash | 100 % | 0 % | no flag | no labelled fault | not shown |
| `options_wrong_voice` | hy4-flash | 100 % | 0 % | 0 % (0/1 in one repeat) | no labelled fault | fails |
| `options_off_genre` | glm-5.3-flash | 100 % | 0 % | no flag | no labelled fault | not shown |
| `options_off_genre` | hy4-flash | 100 % | 0 % | no flag | no labelled fault | not shown |
| `options_false_reference` | glm-5.3-flash | 100 % | 17 % | 0 % | no labelled fault | fails |
| `options_false_reference` | hy4-flash | 100 % | 6 % | 0 % | no labelled fault | fails |
| `options_not_distinct` | glm-5.3-flash | 100 % | 6 % | 0 % | no labelled fault | fails |
| `options_not_distinct` | hy4-flash | 100 % | 0 % | 0 % | no labelled fault | fails |

- **Known.** Both judges catch nearly every planted fault. They fail on real answers, where the reference reader found only 2 faults in 60. So almost every flag on a real answer counts against precision.
- **Known.** "No flag" means precision cannot be computed, and "no labelled fault" means misses cannot be. "Not shown" means the check cannot show the judge wrong in either way. It is not a pass.
- **Known.** `hy4-flash` on `writes_outcome` passes the held-out half on a single real fault and fails the tuning half. Ticket 13 kept `tells_the_whole_mystery` report-only for the same pattern, so this one stays report-only too.
- **Inferred.** Many of the judges' real flags are borderline staging details that the rubric's exemptions allow, but a few are arguable either way. For example, one Option ends "as Carla fell in beside him", a small action of another Character. A second reader would be needed to settle them. That would not change the answer, because the real faults are too rare to measure precision on.
- **Known.** An earlier measurement showed the planted scenes with the Options writer's closing line, which the real scenes lack. With the line removed, the planted catch rates stayed at 100 % on the held-out half (83 % for `hy4-flash` on `off_genre` in the tuning half). That earlier run is kept under `agreement-v1/`.

## Evidence

Under `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-03/`:

- `runs/novel/game-3/`, `runs/if/game-2/`: the two packs. `runs/*/overwritten-stray-trial-1/` holds a short run started by mistake, kept but not used.
- `scores/{novel,if,novel-options,if-options}/`: score-pack results. `scores/if-options-before-abbreviation-fix/` is the 9.1 % run.
- `blind-reader/`: the reader's brief, chunks, scenes, texts and labels.
- `blind-key.json`: maps each item of the blind reading to its pack and call.
- `planted/`: the planted set and `build_planted.py`.
- `agreement/<judge>-<criterion>/`: the agreement runs above. `agreement-v1/` holds the earlier runs, made on planted scenes that kept the closing line and with the `wrong_count` judge. Two of the earliest runs are under `~/.local/share/chronicler-evidence/prompt-evals/t03-glm-5.3-flash` and `t03-hy4-flash`.
- `scripts/resume_game.py`, `scripts/build_blind_reader.py`: the scripts that continued the Games and built the reading.
