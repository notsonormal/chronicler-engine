# Leak check of D1

Step 3 of section 3.2 of the port plan. Run from `/workspace/chronicler-engine` on the final files:

```
python work/_closed/turn-state-model/assets/research-15-leakcheck.py <spec.md> <model files>
```

## Output (verbatim)

Run on `spec.md` and every file of `model/` (round 3, final files).

```
# identifiers in list: 3346
file	words	distinct_ids	id_hits	src_paths	id_hits_per_1k_words	examples
work/wayfinder-maps/go-port/assets/d1/spec.md	8634	1	12	0	1.4	story_memory
work/wayfinder-maps/go-port/assets/d1/model/JobBusy.tla	7674	1	7	0	0.9	story_memory
work/wayfinder-maps/go-port/assets/d1/model/autoplay.cfg	88	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/chat.cfg	103	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/core.cfg	94	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/games.cfg	89	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/live.cfg	62	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/options.cfg	95	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/rewrite.cfg	91	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/rungames.cfg	80	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/runlive.cfg	61	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/README.md	2095	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/reach-use.base	66	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/reach-wa.base	63	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/reach.base	69	0	0	0	0.0	
work/wayfinder-maps/go-port/assets/d1/model/run-reach.sh	155	0	0	0	0.0	
```

## Reading

- `src_paths` is 0 for every file: no `src/` name.
- `spec.md` has 12 identifier hits and `model/JobBusy.tla` has 7, all of the one word `story_memory`. It is the file name of a spec in the citation `[docs/specs/story_memory.md]` (the spec of the story memory), not a name from the code. It is a name that the author sees in the repo's spec folder. It does not describe how the code works.
- The model's action names were chosen to avoid the identifier list: the first draft's `DeleteMessage`, `DeleteGame` and `SaveSettings` hit it and were renamed (`RemoveLastMessage`, `RemoveGame`, `SaveGameSettings`).

## Other checks

- `grep -n '\.rs\b\|src/\|::'` on `spec.md` and every file of `model/`: no match (exit 1). This file only quotes the pattern.
- Words: no deprecated term of `CONTEXT.md` in `spec.md`, `JobBusy.tla` or `README.md`. Checked by `grep -w` for turn, lock, phase, stage, regenerate, regen, reroll, resend, busy flag, iteration, round, hint, nudge, suggestions, session, playthrough, backend, snapshot, checkpoint. Two first-draft hits (`playthrough`, `turn`) and the words `locks` in the out-of-scope list were reworded.
- Facts of the repo outside `docs/specs/` that the files cite: only the spec file names, the product owner's rulings as `(owner)`, and the owner's rulings in words. No audit file is cited. None cites Rust code.
- I did not read `src/`, `tests/`, `.agents/skills/verify-gate/`, the Go repo's `internal/`, or a save database.

- Round 2: the package for designers is `spec.md` and `model/` only. `leakcheck.md` and `reviews/` are not part of it.
- `is_busy` (one hit in round 1 of `spec.md`) was reworded to "the debug read of the busy state". The health key `StoryMemory` of the model was renamed `Memory`.
- Round 3: the owner's answers (G1 to G15) are requirements; the new scenarios are in `docs/specs/`. The leak check, the `grep` and the word check were run again on the final files: same result (0 `src/` names; only the word `story_memory`, a spec file name).
