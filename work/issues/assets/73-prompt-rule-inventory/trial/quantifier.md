# Quantifier trial: groups G2 and G3

Issue 73, step 2, Part A. The question: does removing the repeated and boosted lines (G2) or the numbered movement steps (G3) change how often the Quantifier is right?

Short answer (measured): no change that this trial can see. On 80 labelled cases, with 5 repeats per variant, every variant scores inside the spread of base. No variant produced an invalid answer.

## Method

- Model: OpenCode Go `deepseek-v4.1-flash`, the Connection `opencode-go-deepseek-v4.1-flash` of `data/settings.json`, `reasoning_effort: none`, `max_tokens` as stored (known: the raw requests show `reasoning_effort: "none"` and 0 reasoning tokens).
- Replay, not a live Game. Each case is a stored Quantifier request from an earlier trial pack. A temporary replay mode of the engine binary (`src/trial_replay.rs`) sends the request text through the engine's own `ChatCompletionsBackend`. It reads each answer with the engine's own `read_answer` in `quantifier/utils/parser.rs` (the same function the Quantifier uses).
- Variants are text edits of the rendered request, made by `~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/variants.py`. Each edit asserts that the base text appears exactly once.
  - base: the stored request.
  - G2: Q16 and Q18 deleted. Q17 kept as "Base your decision on what happens in `<LatestMessage>`, not on what the player attempted in `<RecentHistory>`." (no IMPORTANT, no ONLY).
  - G3: Q3 (the numbered steps) and Q4 (the arrows) deleted. The tie-break stays as a rule: "If it is unclear, the player has not moved."
  - G2+G3: both edits.
- Cases: 80 Quantifier calls on a Narration, taken from 15 earlier `redmist_julian` trial packs (`paths.txt` lists them). I chose them by a word scan for movement and for Characters who arrive, leave or follow, so the hard cases are over-sampled. One case per distinct Narration.
- Labels: I wrote each label (Characters present, and the Room the player is in after the Narration, or "stay", or "off the map") from the Narration and the Room data. I froze all 80 labels before the first variant call: `labels.jsonl`, hash in `labels.sha256`, time in `labels.frozen-at`. A case is ambiguous when two readings are defensible; the label then lists the other readings.
- Scoring:
  - Movement right: the Room the parsed answer puts the player in equals the label. A destination equal to the current Room counts as "stay". A destination that is not a map Room id counts as "off the map".
  - Characters exact: the parsed set of Character ids equals the label set.
  - Invalid answer: the parser marks the answer as low confidence (the answer `read_room_report` refuses). "Text-scan answers" are answers whose JSON failed and the parser fell back to its text scan.
  - Ambiguous cases count right when the answer matches any listed reading. They are scored apart.
- Runs: 4 variants × 80 cases × 5 repeats = 1,600 calls, in shuffled order, 4 in parallel. 0 failed calls.

## Labelled cases

| Kind | Cases |
|---|---|
| Clear, the player stays | 27 |
| Clear, the player moves to a map Room | 6 |
| Clear, the player moves off the map | 8 |
| Ambiguous (most of them: the player is in a town place and `<CurrentRoom>` still names an estate Room) | 39 |
| Total | 80 |

## Results

Mean over 5 repeats, with the lowest and highest repeat in brackets. Known (measured).

| Variant | Clear cases: movement right % | Clear cases: Characters exact % | Clear cases: both right % | Ambiguous: movement right % | Ambiguous: Characters exact % | Invalid answers |
|---|---|---|---|---|---|---|
| base | 80.0 (78.0-82.9) | 91.7 (87.8-95.1) | 73.7 | 91.3 (84.6-94.9) | 83.6 (82.1-87.2) | 0 of 400 |
| G2 | 79.5 (75.6-80.5) | 87.8 (85.4-92.7) | 71.2 | 92.3 (87.2-97.4) | 76.9 (69.2-87.2) | 0 of 400 |
| G3 | 79.0 (75.6-80.5) | 90.7 (87.8-95.1) | 71.7 | 90.8 (87.2-97.4) | 87.2 (79.5-94.9) | 0 of 400 |
| G2+G3 | 78.5 (75.6-80.5) | 89.8 (85.4-92.7) | 71.2 | 93.3 (89.7-97.4) | 82.6 (76.9-89.7) | 0 of 400 |

Clear cases split by what the player does (movement right %):

| Variant | Stays (27) | Moves to a map Room (6) | Moves off the map (8) |
|---|---|---|---|
| base | 100.0 | 90.0 | 5.0 |
| G2 | 99.3 | 96.7 | 0.0 |
| G3 | 98.5 | 90.0 | 5.0 |
| G2+G3 | 99.3 | 86.7 | 2.5 |

No text-scan answers in any variant. The full tables, with the spread per repeat for every slice, are in `~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/results.md`.

Per case (majority of 5 repeats right, compared with base): G2 changes the movement result on 1 case and the Characters result on 5; G3 on 1 and 5; G2+G3 on 2 and 8. Changes go both ways.

## What the numbers say

- Known: no variant makes the answer shape worse. All 1,600 answers parse as JSON, and none is refused.
- Known: the differences between variants are smaller than the spread between repeats of one variant, in every slice. 
- Inferred: G2's Characters score on the ambiguous cases is the lowest (76.9 against 83.6), but its spread (69.2-87.2) overlaps base. With 39 cases I can not tell this from noise. I don't know whether it is real.
- Known: the one large failure is the same in every variant. When the Narration moves the player to a place that is not on the map, the Quantifier names the nearest map Room (or stays) in 95 % or more of the answers. No prompt line of G2 or G3 touches this; the answer shape has no way to say "off the map". This is outside the scope of this trial. (Correction, 2026-12-10: the reason is wrong. The answer can carry any destination name, and the engine makes a new Room for a name that is not a map Room id; see [Decide what the engine does when the story leaves the map](../../../wayfinder-maps/prompt-evals/issues/04-moves-off-the-map.md).)

## Rendered-prompt diffs

Case c01, unified diff of each variant against base. The full rendered prompts are in `~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/rendered/`.

```diff
### G2
@@ -106,10 +106,4 @@
 The girl's eyes went past her to Julian and stayed there, wary.
 </LatestMessage>
 
-Based on the context above, determine:
-- Which Characters are present in the current room
-- Whether the player actually entered, left, or remained in place
-
-IMPORTANT: Base your decision ONLY on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.
-
-Respond ONLY with the JSON format specified in the system instructions.
+Base your decision on what happens in <LatestMessage>, not on what the player attempted in <RecentHistory>.
### G3
@@ -6,20 +6,13 @@
 <instructions>
     Your task is to determine which Characters are present in the current room and whether the player actually moved to a new location.
 
-    How to determine movement:
-    1. Read <CurrentRoom> — this is where the player is right now.
-    2. Read <LatestMessage> — this is what just happened.
-    3. Ask: does the narration describe the player being in a different place than <CurrentRoom>?
-       - If YES → movement occurred. Set type to "entering" and destination to the new room.
-       - If NO → no movement. Set type to null.
-       - If unclear → assume no movement. Set type to null.
-
     Rules:
     - Only include Characters that would logically be in the room based on context.
     - Characters from the previous room may have followed the player.
     - Use the exact Character IDs provided in the <available_character_ids> list.
     - If the player is blocked, stopped, prevented, or fails to move in <LatestMessage>, they have NOT moved.
     - A Character interposing, blocking a path, or saying "you can't go" means the player remains.
+    - If it is unclear, the player has not moved.
     - If no Characters are present, return an empty array: {"characters_present": []}
     - If no movement detected, set type to null: {"movement": {"type": null}}
```

G2+G3 is the union of both hunks (see `rendered/diffs.txt`).

## Limits

- The stored requests come from engine builds of the earlier trials, not from `16a73ea7`. The G2 and G3 lines are the same text in `prompt.rs` today (known: each edit matched once in all 80 requests). Other parts of the prompt may differ slightly from today's render (inferred). This is the same for all variants.
- I wrote the labels alone; there is no second labeller. The off-the-map label is a judgement about places the map does not hold.
- 6 clear on-map moves is a small group. One wrong answer moves its score by about 3 points per repeat.
- One model, one World, one Connection setting. The result holds for these only.

## Data

All under `~/.local/share/chronicler-evidence/prompt-evals/issue-73/quantifier/`: `cases.jsonl` (the stored requests), `labels.jsonl`, `variants.py`, `make_jobs.py`, `jobs-r123.jsonl` and `jobs-r45.jsonl`, `out-r123.jsonl` and `out-r45.jsonl` (raw request, raw response and parsed reading per call), `score.py`, `scored.json`, `results.md`, `rendered/`.
