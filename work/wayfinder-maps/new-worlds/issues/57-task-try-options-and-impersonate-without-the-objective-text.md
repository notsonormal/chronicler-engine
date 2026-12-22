# Task: try Options and Impersonate without the Objective text

Type: task (AFK trial, then the owner decides)
Status: open
Blocked by: —

## Question

Do Options and Impersonate leak less when their prompts hold no Objective text? What do they lose?

## Context

- **Origin (owner, 2026-12-22).** Leaks go on after several rounds of framing. He wants this idea tried: take the Objective parts out of what Options and Impersonate read, also where they sit inside the message history.
- **It reopens a rule, and does not change it yet.** Decision 53 ([map, Out of scope](../map.md)) says that no call loses context to stop a leak, because a leak in Options can show a fault in the prompts of the narrator. The owner still thinks that a leak points to such a fault. The rule stays until he decides here.
- **Why these two calls differ from a Narration (owner).** A Narration may tell the player something new. An Option or an Impersonate speaks for the player, so a leak there gives {{user}} knowledge that he cannot have.
- **What they read today (known, stored calls of Round 2 and of the day 2 trial).**

  | Block | Options | Impersonate |
  |---|---|---|
  | `<Objective>`, the direction | yes | no |
  | `<Nudge>` | yes | no |
  | `<ObjectiveStarted>`, with the background text (`material`) | yes, inside the history | yes, inside the history |
  | `<ObjectiveEnded>` | yes, inside the history | yes, inside the history |

- **This cannot stop every leak (known, [Round-2 report](../assets/new-design-playtest-report-round-2.md)).** Some leaks come from other blocks. "East exit" came from the Room text in `<GameState>`. Others came from `<LoadedLore>`, and the PK leaks probably came from the Character cards (inferred).
- **Related.** [Ticket 43](43-grilling-stop-options-and-impersonate-leaks-without-hiding-context.md) looks for a fix that keeps the full context.

## The trial

1. Take the 44 shown Option sets of `~/.local/share/chronicler-evidence/new-worlds/design-round-2/s1/socialiser/trial-1/`. Its `story-review.md`, heading 11, labels each set. 16 have a major fault.
2. Take the 40 Impersonate calls of `~/.local/share/chronicler-evidence/new-worlds/day-2-scenes/autoplay-1/trial-1/`. Nobody has labelled them, so label the leaks of the stored answers first.
3. Replay each call in two versions, 3 times each: as stored, and without the four blocks above. Use `opencode-go-deepseek-v4.1-flash`, the model of the stored calls.
4. A reader who does not know which version he reads marks each answer: clean, leak, or contradiction. For each leak he names the block that it came from. He also marks an answer that is dull or ignores what is going on.

`scripts/eval/loop.py run` replays stored calls with named text edits, and its case sets know the kinds `options` and `impersonate`. The blocks differ in each call, so check first whether an edit can remove a whole block. If not, add that edit to `scripts/eval/versions.py`.

Cost: cap `$0.50`. About 500 calls (guess: `$0.30`).

## What the owner needs to decide

- The leaks of each version, and the source block of each leak that is left.
- Whether the Options got worse: less varied, or no longer about the story.
- Six example sets side by side.

## If he says yes

File a build ticket. The change is small: `PromptAssembler` in `src/application/prompting/assembler.rs` already drops the direction and the Nudges for Impersonate, and `ObjectiveStreamPlacer` places the blocks in the history. The specs `objectives.md` and `triggers.md` change too, and so does the rule on the map. To keep the early warning that decision 53 wants, a trial can still ask for Options with the full context.

## Not in scope

- Taking out lore, Character cards or the Room text. The source blocks of the leaks that are left show whether that question comes next.
- Hiding anything from a Narration.

## Failure modes

- **The model answers differently each time.** That is why each call runs 3 times. A small difference proves nothing.
- **An Impersonate that no longer knows the plot moves the story less.** Autoplay Games use Impersonate, so their results can change. Note it if he says yes.
