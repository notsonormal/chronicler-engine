# Task: check Options with the narrator's text

Type: task (AFK)
Status: resolved
Blocked by: —

## Question

Decision 30 of [ticket 21](21-grilling-how-a-story-moves-on.md) gives every call that reads the story the same text as the narrator. That text is the Character cards, the Persona, the lore, the story memory and the history. Today Options read the cards and the lore, but only the last 4 entries of the history and no story memory.

[Ticket 24](24-task-check-split-parts-and-the-full-story-on-stored-runs.md) measured this text for two calls. It helped the Objective call, and it made the Quantifier worse at the Characters present. It did not measure Options, because no stored run of The PK Girl asked for Options.

This check measures whether Options get better or worse with the narrator's text, so that the owner can decide decision 30 for Options. The owner asked for it on 2026-12-19, to be done later.

## Context

- **The Options prompt today,** as read on 2026-12-19. Check it against `src/application/agents/options/` first. The system message holds the Options preset and the World's global rules. The user message holds the Character cards, the Persona card, the World lore, the loaded lore, the current Room, the names of the Characters present, the last 4 history entries, the author's note, the Objective direction and the Trigger direction.
- **Stored Options calls.** None in The PK Girl runs: the blind players never ask for Options, and the World sets `options_always_on` to false. Other runs hold them:
  - `~/.local/share/chronicler-evidence/prompt-evals-2/p2-ticket-03/runs/if/{trial-1,game-2}/calls.jsonl` and `.../runs/novel/{trial-1,game-3}/calls.jsonl`, 66 to 101 Options calls each.
  - `~/.local/share/chronicler-evidence/issues/78/autoplay/*/trial-1/calls.jsonl`, 26 to 62 each.
- **Tools that exist.**
  - The case sets `options-if-low`, `options-second-low` and `options-third-low` in `scripts/eval/cases/`, about 9 cases each, with no frozen labels.
  - The Options judges in `scripts/eval/rubrics/`: `options_false_reference`, `options_not_distinct`, `options_off_genre`, `options_writes_outcome` and `options_wrong_voice`.
  - `scripts/eval/full_story.py` from ticket 24, on `new-worlds/integration`, which builds the narrator's text for a Narration from the stored narrator call that wrote it. An Options call comes after a Narration, so the same rule should find its text (inferred).

## Open points for the plan

The plan is written when the ticket is picked up, and it then gets the self-review that `AGENTS.md` names.

1. **What "better" means.** The judges above each find one fault. The narrator's text should mostly help an Option fit older parts of the story. Check whether `options_false_reference` catches an Option that contradicts the older story, or whether a new judge is needed.
2. **Which runs.** The stored Options calls come from other Worlds. Options of The PK Girl need a paid run with Options on. Paid runs of The PK Girl wait for ticket 21 (owner, 2026-12-19).
3. **One outside check.** A reader sees the Options of both versions for the same moment, without knowing which version made which, and reads the story up to that moment.
4. **The cost.** Guessed to be under $0.20 for the stored calls. The owner sets the cap when the plan is written.

## Not in scope

- Changes to engine code or to World data.
- The Quantifier and the Objective call, which ticket 24 measured.

## Answer

Closed without a check (owner, 2026-12-20, [ticket 21](21-grilling-how-a-story-moves-on.md) decision 45). The owner played The PK Girl with Options on, and two sets of Options ran ahead of the story. By decision 38, Options get what the narrator gets unless a written reason removes a part, and no such reason is known. [Ticket 27](27-build-options-read-the-narrators-story.md) builds it, and [ticket 31](31-task-the-demo-check.md) checks it in play.
