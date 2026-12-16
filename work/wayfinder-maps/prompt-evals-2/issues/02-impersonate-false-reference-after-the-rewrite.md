# Measure the Impersonate false references

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

Did the ticket 10 rewrite of `impersonate/default` raise the rate at which Impersonate writes a false reference to an earlier Message, or is the rise from 3 of 30 to 9 of 30 noise?

## Context

- **Known.** The blind `judge-hydrogen` reading of ticket 11 found `false_reference` in 3 of 30 reference Inputs and 9 of 30 rewritten ones: Novel third `1 → 4` of 10, Novel second `1 → 4` of 10, Interactive Fiction `1 → 1` of 10. Each Game was played once, so the 10 per setup come from one story ([whole-game-check.md](../../../_closed/prompt-evals/assets/whole-game-check.md#impersonate-30-reference-vs-30-rewrite)).
- **Known.** The ticket 10 reading, a blind `judge-opus` reading of replayed answers on the six `-low` sets, found 5 of 30 against 5 of 30 ([preset-rewrite.md](../../../_closed/prompt-evals/assets/preset-rewrite.md#impersonate-30-base-vs-30-rewrite)). Both of its sides read the same stored histories.
- **Known.** The 9 rewrite items were read by hand in ticket 11: genuine detail slips against earlier Messages (a misquoted witness name, "already answered" for a point not answered, a misstated note), not hallucinations of the judge. None traced to a new instruction of ticket 10.
- **Inferred.** The two readings used different readers and different histories, and `judge-hydrogen` found continuity faults that Opus missed in its calibration ([Harness calibration, 2026-12](../../../wiki/reports/harness-calibration-2026-12.md)). So the difference between the 3 → 9 and the 5 → 5 may be the reader or the story and not the preset. Not tested.
- **Inferred.** A single story per setup is a small sample: 3 of 30 against 9 of 30 is a difference of 6 items, and the owner asked for a targeted trial before any change.
- **Known.** Before ticket 10, one `impersonate/default` served both Modes (`99c7b48c~1`). Ticket 10 rewrote it for Novel and added `impersonate_if_default` for Interactive Fiction, so the Interactive Fiction `base` is the old shared preset.
- **Evidence (copies, 2026-12-15).** `~/.local/share/chronicler-evidence/prompt-evals-2/ticket-11/blind-hydrogen/` (`labels.jsonl`, `unblinded.json`) with `.../ticket-11/blind-key.json`, `.../ticket-10/blind-opus/` with `.../ticket-10/blind-opus-key.json`, and the packs in `.../ticket-11/runs/` and `.../ticket-08/autoplay-p2/`.

## Done when

- A trial replays `impersonate-third-low` and `impersonate-second-low` (and `impersonate-if-low`) with the preset before ticket 10 (`99c7b48c~1`) and the shipped preset of each Mode, at 3 repeats, through `scripts/eval/loop.py`.
- One reader, `judge-sonnet`, reads both versions blind in the same chunks, with the version key held outside its folder, and each flagged quote is verified against the history. The brief gets a document review before the reading.
- The answer gives the `false_reference` rate of each version with its repeat spread, and says whether the rise is noise, a reader effect or a preset effect. If it is a preset effect, it names the cause from the faults read and proposes one change, which this ticket does not ship.
- The findings are in `../assets/` and linked here.

## Answer

Full findings: [impersonate-false-references.md](../assets/impersonate-false-references.md).

- **Not a preset effect (inferred).** Replaying `impersonate-{third,second,if}-low` at 3 repeats with the old shared preset (`99c7b48c~1`) and the shipped preset of each Mode, one blind reader (`judge-sonnet`) finds `false_reference` in `9/180` old-preset answers (5.0 %, repeats 3.3–6.7 %) and `3/180` rewrite answers (1.7 %, repeats 0.0–3.3 %): not a rise (Fisher `p = 0.14`).
- **Per set, old → rewrite.** Novel third `1/60 → 1/60`, Novel second `4/60 → 1/60`, Interactive Fiction `4/60 → 1/60`. The repeat spread is as large as the differences.
- **A reader effect explains the ticket 11 rise (inferred).** The same `judge-sonnet` read the 60 Impersonate answers of ticket 11 and flagged `1/30` reference and `1/30` rewrite, where `judge-hydrogen` flagged `3/30` and `9/30`; it shares 2 of hydrogen's 12 flags and adds none. The ticket 11 sides were also different Games, so a story effect remains (guessed, not tested).
- **No cause found in the faults read.** All 12 flagged faults verify against the page (wrong detail, wrong time span, wrong speaker), and none depends on a sentence that ticket 10 added. No change is proposed.
- **Open.** Which of the two readers is right on the 10 items they split is not known; Interactive Fiction rewrite answers are 45 words against 143, which makes that set's version visible to the reader and gives it fewer claims. Cost `$0.3127` of `usage.opencode.list_cost`.
