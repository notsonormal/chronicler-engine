# The card change writer on story A

Source: [Measure the card change writer on a stored story](../../issues/24-card-change-writer-measure.md). The design is the Answer of [ticket 07](../../issues/07-card-change.md). This folder holds the tool's notes, the recorded answers of the stub run, the tests, and the paid runs of 2026-12-05 ([below](#the-paid-runs-2026-12-05), files in [`runs/`](runs)).

Labels: **known** (measured or read), **inferred** (follows from known facts), **guessed** (no evidence).

## What the tool does

[`card_changes.py`](../card_changes.py) sits beside the memory test tool and uses its model client, its pack reader and its scene entry reader. It reads the minimal cards of ticket 10 from [`card_probe_cards.json`](../card_probe_cards.json) and the Persona card from `data/personas/`.

At each history cut of story A (`~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1`, cuts at #549, #569, #591, #615 and #638), a writer reads:

- the Messages that leave the history, at most one history space of them (16,000 tokens);
- the current cards of the five Characters and the Persona, with only the fields that can change: the role sentence at the head of `description`, `scenario`, `secrets` and the relationship lines;
- who took part in each scene.

It answers a list of changes. Each change names the card, the field (`role`, `scenario`, `secrets` or `relationship`), the passage it replaces word for word, the new text and the Message it comes from. A new relationship line names the person in `with` and gives an empty `replaces`.

Two candidates:

| Candidate | File | The call | Who took part |
|---|---|---|---|
| Separate | [`candidates/card_changes_separate.json`](../candidates/card_changes_separate.json) | Its own call at each cut | The stored scene entries of ticket 16, run 1 (`--scenes`, default [`scene-entries/memory/scene_entries-r1`](../scene-entries/memory/scene_entries-r1)) |
| Joint | [`candidates/card_changes_joint.json`](../candidates/card_changes_joint.json) | The scene entries call of ticket 16, its prompt word for word up to the answer, with the cards and the change rules added. It answers `{"entries": [...], "card_changes": [...]}` | The scene entries of the same answer |

The runner applies the changes of an answer in order to a copy of the current cards. These rules follow the design:

- **A refused change fails the answer.** The answer is refused when a passage is not in the current card. It is also refused when a change names a field that cannot change, a card outside the cast, or a Message outside the call. A second line toward the same person, or text added to a field other than a relationship line, is refused too. The refused try gets one more try with the same prompt. When both tries fail, the cards stay as they were and the Messages of the call go to the next cut.
- **A change from a scene the Character did not take part in is dropped.** It is listed in the report and does not fail the answer (the design does not say which; see the last section).
- **A joint answer is one answer.** A refused card change fails the scene entries of the same answer too.

## The commands of the paid runs

Run from the root of a checkout that holds `~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1`, or give its path with `--pack`. The tool reads `OPENCODE_GO_API_KEY` from the environment, or else from `.env` at the root of the checkout that holds the script. It never prints or stores the key. It sends `deepseek-v4.1-flash` on OpenCode Go, temperature 0 and `reasoning_effort: none`, as the memory test does.

```bash
T=work/wayfinder-maps/long-term-memory-and-state/assets
P=~/.local/share/chronicler-evidence/long-term-memory-and-state/lt15/new/trial-1
python3 $T/card_changes.py run $T/candidates/card_changes_separate.json --runs 3 --pack $P
python3 $T/card_changes.py run $T/candidates/card_changes_joint.json --runs 3 --pack $P
python3 $T/card_changes.py report tmp/ltm24/card_changes_separate-r{1,2,3} tmp/ltm24/card_changes_joint-r{1,2,3} --pack $P
python3 $T/memory_test.py scenes tmp/ltm24/card_changes_joint-r{1,2,3} --pack $P --markdown tmp/ltm24/joint-r1-entries.md
```

- The two `run` lines can run at the same time. Each run makes 5 calls one after the other, plus one for each failed try. Each run has its own OpenCode session.
- `run` writes `report.md` in each run folder. `report` writes them again and prints one row of counts for each run.
- The last line checks the scene entries of the joint call by the form checks of ticket 16. It writes the entries of run 1 as a readable file.
- A run that stopped starts again at the first cut it has not written. Add runs with `--first-run 4 --runs 1`. Write elsewhere with `--out`.
- `size` prints the prompt size of each call with no model call: `python3 $T/card_changes.py size <candidate> --pack $P`.

## The estimated tokens

The prompt sizes come from `size`, at the tool's 4.2 characters for each token. On the 15 stored scene-entry calls of ticket 16, this rule gives 23,720 to 23,808 prompt tokens per run against 23,489 to 23,564 measured, about 1 % over (known). The card block is 2,263 tokens at the start, and each added relationship line adds about 30 (known).

| Candidate | Prompt tokens per run (known) | Completion tokens per run | Tokens of 3 runs, no failed try | Each failed try adds |
|---|---|---|---|---|
| Separate | 35,732 (7,004 to 7,357 per call) | 500 to 2,500 (guessed: 0 to 5 changes of about 80 tokens per call) | about 109,000 to 114,000 | about 7,200 prompt tokens |
| Joint | 38,130 (7,348 to 7,839 per call) | 6,500 to 9,300 (inferred: the scene entries took 6,020 to 6,808 per run in ticket 16, plus the changes) | about 134,000 to 142,000 | about 7,700 prompt and 1,400 completion tokens |

- **What each costs beside the memory writer (inferred).** The memory writer alone took about 23,500 prompt tokens per run. The joint call adds about 14,600 per run to it. The separate call adds about 36,000, because each call carries the Messages again.
- **Failed tries.** The scene-entry calls of ticket 16 had none in 15 calls (known). A card change adds a new way to fail, a passage that is not word for word (guessed: some failed tries).
- **The cache.** The prompts of one run share their head up to the Messages: the system text, the cast and the cards until the first change. The provider may cache that part (guessed). The report shows the cached count.

## What each output file holds

Each run writes one folder, `tmp/ltm24/<candidate>-r<run>/`:

| File | What it holds |
|---|---|
| `cards-start.json` | The cards at the start of the story: the changeable fields of the five Characters and the Persona |
| `cut-<cut>.json` | The record of one call: the Message range, `failed` (the reason of the last failed try, or null), `tries`, the prompt and completion tokens of all tries, the last answer, `failed_tries` (each with its reason and its answer), `changes` (the applied changes, each with the field text before and after), `dropped` (each with its reason) and, for the joint candidate, `entries` (the scene entries) |
| `cards-<cut>.json` | The cards after the cut |
| `changes.json` | Every applied change of the run, in order: the version history of the cards in this Game |
| `cost.json` | The calls, the prompt, cached and completion tokens and the transport failures of the model client. Also the writer calls, the failed writer calls, the failed tries, the changes and the dropped changes |
| `report.md` | For the owner. A count line, then each cut's changes with the passage each replaces and the new text, and the source Message folded under it. Then the dropped changes and the failed tries, then the cards after the last cut. A changed field keeps the author's text folded under it. A changed relationship line names the author's line |

## The stub run

`--stub <answers.json>` replaces the model with recorded answers, so a run sends nothing and costs nothing. I wrote the answers by hand from the stored Messages of story A. The joint answers carry the scene entries of run 1 of ticket 16. Each file starts with an `about` that names the cases it holds:

- [`stub-answers-separate.json`](stub-answers-separate.json):
  - cut #549: a passage that is not in Carla's card, then a second try that applies, with one change dropped because Jezebel was absent;
  - cut #569: two failed tries, so its Messages go to cut #591;
  - cuts #591 and #638: changes that copy text that an earlier cut wrote.
- [`stub-answers-joint.json`](stub-answers-joint.json):
  - cut #549: a second line toward Gabriella, then a second try that applies;
  - cut #569: a change dropped because Lisette was absent;
  - cut #591: two failed tries (a scene entry with no `took_part`, then a Message outside the call), so its scene entries are lost and its Messages go to cut #615.

```bash
python3 $T/card_changes.py run $T/candidates/card_changes_separate.json --pack $P --out <folder> --stub $T/card-change-writer/stub-answers-separate.json
python3 $T/card_changes.py run $T/candidates/card_changes_joint.json --pack $P --out <folder> --stub $T/card-change-writer/stub-answers-joint.json
```

The stub counts tokens by the same 4.2 characters for each token. The prompt counts are a measure of the real prompts. The completion counts are the size of the hand-written answers only.

The tests run the parse, apply and two-try rules on small cards with recorded answers:

```bash
python3 -m unittest discover -s $T/card-change-writer
```

## What the tool could not express of the ticket 07 design

- **No text can be added to a field.** A change replaces a passage or adds a relationship line. So a card with no `secrets` (Carla, Lisette, Louise and the Persona) never gets one. A new goal can only replace a passage of an old one. The tool refuses an addition, as the design reads.
- **Julian's stale text is mostly out of reach.** The prep names "slightly overwhelmed by his sudden inheritance" as stale. It is in Julian's `personality`, which does not change. His `description` is a look with no role sentence. Only his `scenario` and new relationship lines can change.
- **The relationship text.** The design leaves `static` and `dynamic` to ticket 12 or the card structure build. The tool offers the author's `static` sentence, as the card probe's minimal card does. The two-word `dynamic` label that the prompt shows today is not offered.
- **A change from an absent Character's scene.** The design says a card changes only from a scene she took part in. It does not say whether such a change fails the answer or is dropped. The tool drops it and lists it.
- **A joint answer fails whole.** The failure rule names one call. In the joint call, a refused card change also loses the scene entries of the same Messages until the next cut. The design does not say whether the joint call keeps the entries when only the changes fail.
- **A passage found twice.** The design asks for the passage word for word, not for a passage found once. The tool replaces the first match.
- **Removal.** A change with an empty `text` removes its passage. The design speaks only of a replacement.
- **The Swipe pin, a person's edit and a revert.** A stored story has no Swipes and no person, so the tool records only the Message of each change.

## The paid runs (2026-12-05)

The owner allowed the runs on 2026-12-05. Two rounds ran, 3 runs of each candidate in each round, on `deepseek-v4.1-flash`:

- **Round 1:** `card_changes_separate` and `card_changes_joint` as above.
- **Round 2:** `card_changes_separate_v2` and `card_changes_joint_v2`. Each adds one rule: "A relationship line is a stance: in one or two sentences, how they feel about the person now and what they want from them … The story memory keeps the events behind it." The runner also changed: a passage found word for word in another changeable field of the same card now applies there, and the report names the field the writer gave (`placed` in `card_changes.py`). Round 1 had lost Louise's goal this way.

Each run folder in [`runs/`](runs) holds the files of the table above. `report.md` is the one to read.

### Counts (known)

| Run | Failed calls | Failed tries | Changes | Prompt tokens | Completion tokens |
|---|---|---|---|---|---|
| separate r1 | 1 | 2 | 4 | 41,442 | 685 |
| separate r2 | 0 | 0 | 1 | 34,234 | 111 |
| separate r3 | 0 | 0 | 3 | 34,415 | 367 |
| joint r1 | 0 | 0 | 0 | 36,229 | 6,770 |
| joint r2 | 0 | 0 | 3 | 36,834 | 6,386 |
| joint r3 | 0 | 0 | 3 | 36,733 | 6,630 |
| separate_v2 r1 | 0 | 0 | 4 | 34,627 | 527 |
| separate_v2 r2 | 0 | 0 | 5 | 34,655 | 649 |
| separate_v2 r3 | 0 | 1 | 2 | 41,471 | 359 |
| joint_v2 r1 | 0 | 0 | 4 | 37,300 | 6,259 |
| joint_v2 r2 | 0 | 0 | 5 | 37,179 | 6,642 |
| joint_v2 r3 | 0 | 0 | 5 | 37,138 | 6,849 |

The 12 runs took 442,257 prompt tokens and 42,235 completion tokens, about 484,000 in all. No transport call failed. The scene entries of the 6 joint runs pass every form check of ticket 16 (`memory_test.py scenes`): no gap, overlap, Message out of range or name outside the cast.

### What the writer changes (known)

- **Only lines toward Julian.** All 39 applied changes are relationship lines toward Julian, new or revised. No card starts with a line toward him. No run changed a role, a `scenario`, `secrets` or the Persona card.
- **Who gets a line.** Jezebel at the first cut in 11 of 12 runs, and Carla in 9 of 12. Gabriella got one in 5 of 6 joint runs and in none of the 6 separate runs. Louise got one in 4 of the 6 round 2 runs, and Lisette in 1 of 12.
- **The lines tell events.** Round 2's stance rule did not change this. Example, Jezebel (joint_v2 r3): "she has told him about the locksmith, Marguerite and Bernard's private log". Carla's line grows at each revision, because the writer appends a clause: 83 words by the last cut (joint_v2 r3), against a median of 46 for the last line of each Character toward Julian.
- **A secret moves into a line.** Gabriella's line in joint_v2 r3: "intends to charm and seduce him". It states her secret goal (`secrets`: "she plans to seduce {{user}}") in a field that is not secret.

### What it misses (known)

- **Louise's goal stays false.** "Louise doesn't know a lot about Julian, but she's eager to learn about their tastes" stays in her `scenario` in all 12 runs. In separate r1, the writer copied it word for word as a line toward Julian, and both tries failed, so the cards stayed. The runner now applies such a passage where it is. In 4 round 2 runs, Louise got a new line toward Julian beside the false goal, so her card says both.
- **Julian's card never changes.** His `scenario` still says he has arrived.

### Accuracy (inferred)

I read the Messages that the changes cite (#524 to #548, #590, #606 to #618), and each line agrees with them. "Begun to trust his judgment" at the first cut (Carla, joint r3) reads early. Whether a change is false is the owner's reading, as the ticket says.

### Failed tries (known)

- separate r1, cut #638: the Louise goal, named as a line toward Julian, twice.
- separate_v2 r3, cut #569: a passage copied with the prefix "Julian: " of the rendered line, so it was not in the line. The second try applied.

### Cost beside the memory writer (inferred)

The memory writer alone took about 23,500 prompt tokens per run of 5 cuts (ticket 16). The joint call took about 37,000 prompt and 6,600 completion tokens per run, about 14,000 prompt tokens more. The separate call took about 34,500 to 41,500 per run on top of the memory writer.

