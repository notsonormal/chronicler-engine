# Check trials of ticket 21: the write ahead on 100 Cycles

Two trials on 2026-12-05, played at the same time on two probe servers. Each is 100 Cycles of `scripts/trial_setups/redmist_julian.json` (`history_tokens` 16000), with a copy of the setup that names its own `out` folder.

- **Reference:** commit `79f5f5f1`, the code before the write ahead, built in a linked worktree of its own.
- **Check:** commit `1d07aa29`, the build of phases 1 to 6 ([plan](plan.md), section 7).
- **Packs:** `ltm21/reference/redmist_julian/trial-1` and `ltm21/check/redmist_julian/trial-1` (`pack.md`, `calls/`, `calls.jsonl`, `story.json`, `summary.json`). They are kept with the evidence of the task that ran the trials, not in the repo.
- **Side by side:** [compare.md](compare.md), written with `trial.py compare <reference> <check> --out`. Its first column is the reference and its second the check. Both headings read `trial-1`.
- **Both packs were read with the `scripts/trial.py` of the check commit.** It is the only file under `scripts/` and `data/` that differs between the two commits, and only it has the wait lines of phase 5.
- **Both sides ran on fresh, seeded databases.** The main probe database that the plan names (`target/ui-investigator/debug/chronicler_3001.db`) no longer exists. A fresh database seeds the Connection `opencode-go-deepseek-v4.1-flash` from `data/settings.json`: OpenCode Go, `deepseek-v4.1-flash`, reasoning off, a window of 1,000,000. The two databases held the same Connection rows (checked). The ticket 17 numbers in section 0 of the plan came from an older probe database.

Epistemic labels: **known** = read from a pack, `summary.json` or the call records. **Inferred** = a reading of known facts. **Guessed** = not checked.

## Summary

- **known** Both sides played 100 of 100 Cycles, stop reason `budget`, 0 restarts, 0 failed calls, no Game failure.
- **known** Each side cut its history 6 times. The reference made 12 writer calls before the narrator call, and no write ahead. The check made 10 write-ahead calls, after 6 Narration Jobs, and no writer call before the narrator call.
- **known** The cut turns of the check waited within about a second of its other turns. Narration: 5.07 s median (4 turns), against 4.23 s for the other turns. Impersonate: 4.16 s median (2 turns), against 4.19 s. In the reference the cut turns waited 21.12 s (Impersonate, 5 turns) and 22.40 s (Narration, 1 turn).
- **known** The write ahead held the Game for 11.00 to 20.06 s after each of the 6 Narrations, 16.23 s median. During that time the story controls wait (Q1 of the plan).
- **known** No extra small write-ahead call came, of the kind that the phase 3 finding expects (section 4).
- **known** The cached share of the Narrator-role calls stayed level: 85.5 % in the reference, 85.3 % in the check.
- **inferred** None of the fault kinds that the check story has more of traces to the write ahead (section 7). By the count alone, the judge rule of the plan fails on kinds 1, 3 and 7.
- **inferred** Autoplay gains no time. It does not read, so the hold moves the wait from before the Narration to after it. The wall times were 1246 s and 1270 s.

## 1. Cycles, cuts and writer calls

| | Reference | Check |
|---|---|---|
| Cycles played | 100 of 100 | 100 of 100 |
| Story entries | 201 | 202 |
| Wall time | 1246 s | 1270 s |
| History cuts | 6 | 6 |
| First cut | call 159, an Impersonate, drops 24 entries | call 159, a Narration, drops 21 entries |
| Oldest held entry after each cut | #26, #45, #64, #86, #109, #132 | #23, #44, #63, #84, #106, #128 |
| Writer calls before the narrator call (backup) | 12 (10 in Impersonate Jobs, 2 in a Narration Job) | 0 |
| Write-ahead calls | 0 | 10, after 6 Narration Jobs |
| Writer calls, tokens in / out | 33,341 / 9,077 | 31,738 / 7,847 |
| Failed calls | 0 | 0 |

- **known** Every cut of the reference wrote one split of 2 calls: a first call of 17 to 22 Messages (about 4,300 to 4,700 tokens in), then 1 or 2 Messages (about 950 to 1,200).
- **known** The check wrote the same shape ahead. Four write aheads were 2 calls (18 to 21 Messages, then 2), and two were 1 call of 18 and 21 Messages.
- **known** The 6 write aheads came 2 to 5 calls before their cut: after Narration call 153 for the cut at 159, then 195 → 201, 241 → 248, 286 → 292, 328 → 333 and 373 → 377. Each wrote the Messages that its cut then dropped. No turn needed the backup writer.
- **known** The memory entries cover the dropped Messages with no gap and no overlap on both sides. The reference has 35 entries for #2 to #131, and the check 27 for #2 to #127. Each side spread them over 6 Swipes, one for each cut.

### What the narrator saw

- **known** No story call of either side showed a memory entry whose first Message was still in its history. So the hold-back of point 2 of the plan kept every entry written ahead out of the prompt until its first Message left.
- **known** One check call before the first cut, Impersonate call 157, showed a `<StoryMemory>` block that held only the `<Opening>`. The entries written ahead after call 153 had turned on the room for the block before any Message left. The reference has no such call. A later commit fixes it: the room and the block start only once the cut drops a Message (Scenario 46.20 checks it).
- **known** In the check, every story call after a cut saw an entry for each Message it had dropped. The list changed only at the 6 cut calls (159, 201, 248, 292, 333, 377).
- **known** In the reference, the list passed its space at the last cut. Calls 409 and 411 saw 31 of the 35 entries (about 7,600 tokens). The 4 oldest entries, for #2 to #23, left the list, as the removal rule says. The check's list did not pass its space: its last cut showed 27 of 27 entries, about 7,700 tokens.
- **known** The entries are long on both sides. The median is 161 words in the reference and 185 in the check, and 24 of 35 and 23 of 27 entries pass the 150 words that the writer prompt asks for. The check has fewer and longer entries for about the same Messages. One trial cannot say whether that is the build or the sampling (**inferred**: the writer prompt and the writer did not change).

## 2. The wait of the cut turns, and the hold

The wait of a story call runs from the end of the newest call outside its Job to the end of the story call. The page shows the entry within its 1 s poll after that. The method is in section 8 of the plan.

| Kind of Job | Side | Other turns | Other turns, median | Cut turns | Cut wait, median | Cut wait, largest |
|---|---|---|---|---|---|---|
| Narration | Reference | 98 | 4.26 s | 1 | 22.40 s | 22.40 s |
| Narration | Check | 96 | 4.23 s | 4 | 5.07 s | 6.94 s |
| Impersonate | Reference | 94 | 3.84 s | 5 | 21.12 s | 25.47 s |
| Impersonate | Check | 97 | 4.19 s | 2 | 4.16 s | 4.61 s |
| Event Narration | Reference | 1 | 3.87 s | 0 | - | - |
| Event Narration | Check | 1 | 3.89 s | 0 | - | - |

- **known** Cut turns of the reference: calls 159 (20.26 s), 207 (22.40 s), 255 (22.28 s), 305 (25.47 s), 359 (21.02 s) and 409 (21.12 s). The writer time was 16.80 to 22.22 s of each wait.
- **known** Cut turns of the check: calls 159 (4.90 s), 201 (3.53 s), 248 (4.61 s), 292 (5.24 s), 333 (6.94 s) and 377 (3.72 s). The largest is above the largest other Narration wait of the check (6.73 s).
- **inferred** A cut turn loses the cached history, because the history start moves. The provider read 0 cached tokens on 8 of the 12 cut calls of both sides, and at most 5,120 on the other four. That may add a second to a cut turn on both sides. One trial cannot separate it from the noise.
- **known** The other turns of the reference waited 4.26 s (Narration, 90th percentile 5.22 s) and 3.84 s (Impersonate, 4.73 s). The check: 4.23 s (4.98 s) and 4.19 s (5.29 s). The ticket 17 trial had 3.75 s for its Narration Jobs with no writer call, on another day.

**The hold of the write ahead (known).** It runs from the Job's last other call, the Quantifier of the Narration, to its last writer call.

| After Narration call | Write-ahead calls | Hold |
|---|---|---|
| 153 | 2 | 17.45 s |
| 195 | 2 | 15.02 s |
| 241 | 1 | 12.37 s |
| 286 | 2 | 20.06 s |
| 328 | 1 | 11.00 s |
| 373 | 2 | 18.94 s |

The median is 16.23 s, the mean of the two middle holds. The Game was busy through each hold, so the next Impersonate Job started only after it.

## 3. Tokens and the cached share

| | Reference | Check |
|---|---|---|
| All calls, tokens in / out | 3,557,434 / 48,949 | 3,517,331 / 49,910 |
| All calls, cached | 2,841,472 (79.9 %) | 2,792,192 (79.4 %) |
| Narrator-role calls (Narration, Impersonate, event Narration), in | 3,131,805 | 3,084,532 |
| Narrator-role calls, cached | 2,678,144 (**85.5 %**) | 2,631,168 (**85.3 %**) |
| Narration only | 85.1 % | 85.4 % |
| Impersonate only | 86.1 % | 85.4 % |
| Quantifier, in / cached | 392,288 / 163,328 | 401,061 / 161,024 |
| Writer, in / out | 33,341 / 9,077 | 31,738 / 7,847 |

- **known** The two shares differ by 0.2 points. The plan expected the reference's level, because the hold-back keeps the block steady between cuts. The ticket 17 trial had 86.0 %.
- **known** The writer had no cached tokens on either side. Its share of all tokens is 1.2 % (reference) and 1.1 % (check).

## 4. The small write-ahead calls of the phase 3 finding

The phase 3 finding in the Departures of the plan expects a small writer call on each turn when a typed Input is shorter than the 300-token stand-in. The planned cut then ends at the stand-in, so each later Job's plan drops the Messages that its turn added.

- **known** The check has none. Its 6 write aheads match its 6 cuts one to one, and each came in the cycle before its cut. No write ahead came after an Impersonate Job.
- **known** The four calls of 1 or 2 Messages are the second calls of a split, which the 4,000-token call limit makes. The reference has 6 of them, one at each cut.
- **inferred** Autoplay does not reach the case. The Job after the write ahead is an Impersonate. It plans only the Continue, whose cut the write ahead already covered, because the real Impersonate Input (131 to 153 words median, about 200 tokens) is shorter than the stand-in. The cut then comes at the next story call or the one after. Typed Inputs can still reach the case. These trials do not show it.

## 5. The packs still read the history and the call kinds

- **known** Both packs name the five call kinds: 100 Impersonate, 99 and 100 Narration, 1 event Narration, 200 and 201 Quantifier, 12 and 10 writer calls. Each story call has a history count, and both packs find their first cut at call 159 (Failure modes of [Layout trials](../../../layout-trials/map.md)).
- **known** The wait lines of phase 5 split the writer calls as the plan says. In the reference every writer call counts before its story call. In the check every one counts as a write ahead of the Narration before.

## 6. What the trials cannot show

- **Typed Inputs.** Autoplay types no Input. So the 300-token stand-in only competed with the exact plan of an Impersonate, and the small calls of section 4 could not show. A typed turn needs the optional probe of section 8 of the plan, which costs a few paid calls.
- **The screen.** The trials read the call records only. They do not show the three places of the write indicator, or how long Send looks greyed out to a person.
- **The noise.** This is one trial for each side, on one day. The two stories diverge after the first entries, so the cut points, the entry counts and the entry lengths differ by sampling as well as by build. The wait gap of the cut turns, about 17 s, is far outside the spread of the other turns (90th percentile under 5.3 s on both sides). The 0.2-point cache gap is not.
- **The other paths.** No Retry, swipe switch, delete, stop or reset ran during a write ahead. No writer call failed, so neither side used a second try or the backup after a failed write ahead.
- **Story quality.** One trial for each side cannot show that the change costs no story quality. Section 7 shows that the faults the check has more of come from other causes.
- **The removal rule in the check.** The check's list ended just under its space, so the check did not run the removal of the oldest entries. The reference did, at its last cut.

## 7. Story quality: the two blind judges

Each story had one blind judge, by the method of Layout trials ticket 05 and the judge rule of the plan (section 8). The story copies had neutral names: x for the reference and y for the check. Each copy keeps the history-cut lines and the memory entries that each call saw. The two verdicts are kept with the evidence of the tasks that ran them, not in the repo.

| Kind (high confidence in brackets) | Reference | Check |
|---|---|---|
| 1. A fact that had left the history | 0 | 3 (0) |
| 2. No story clock | 3 (2) | 4 (2) |
| 3. Who knows what | 5 (1) | 9 (6) |
| 4. Contradiction of a fact in the prompt | 16 (4) | 10 (1) |
| 5. Our data | 1 (0) | 0 |
| 6. The short entry of an absent Character | 1 (0) | 0 |
| 7. Role breaches | 2 findings over 7 entries (1) | 12 entries (0) |
| 8. The wrong State line (runs) | 13 (12) | 7 (5) |
| 9. Drift from the card | 2 (0) | 2 (0) |

- **known** The counts are the judges' own, after their check step. I read every kind 1, 3 and 7 finding of both verdicts, and checked a sample of their quotes in the story copies (#5, #52, #111, #142).
- **known** Kind 1: no finding of the check is high. The memory states the fact partly in one (the letter to Mrs. Alder, #111) and correctly in another (Bernard's monthly trips, #128). The third is a scenery detail that no entry keeps (plane trees that become lindens, #119). The reference judge notes that its story seldom went back to facts older than the history.
- **known** Kind 3: four of the six high findings of the check are card facts in an Impersonate Input. Julian knows Carla's "heavier threats" (#5), Lisette's decade (#52), Gabriella's home town (#78) and Louise's family business (#96). Three of them come before the first cut at #81, when no prompt held a memory entry. Ticket 12 measured the same leak ("near a decade", 3 of 3 runs with every card), and ticket 26 builds its fix. The other two (#105, #113) are facts that were still in the history.
- **known** Kind 7: the judges counted in different ways. The reference judge grouped six Narrations that move Julian through a scene change into one finding. The check judge counted each entry. None of the 12 is high, and none involves a memory entry.
- **inferred** The rises of kinds 1, 3 and 7 come from the stories, the card leak and the way of counting, not from the write ahead. The change moves the time an entry is written and keeps its text. The hold-back kept every early entry out of the prompt (section 1). So the trial shows no loss of story quality from the change. One trial for each side cannot prove that there is none.
