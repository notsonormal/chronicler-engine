# Grilling: how a World and a Game pick a prose style

Type: grilling
Status: open
Blocked by: [66](66-research-how-to-make-a-model-keep-a-prose-style.md), [68](68-task-try-prose-styles-on-the-pk-girl.md)

## Question

How does a World suggest a prose style, and how does a player pick, copy and edit one for a Game?

## Context

- **New evidence that overrules the two points below (2026-12-24, not decided).** Styles do read differently when nothing else in the prompt asks for a style ([report](../assets/style-control-trial.md)). The World's Writing style box is the worst place of those tried: 16 of 75 answers kept the structure there, and 36 of 75 with a style that stands last as a form. So the recommendation is now:
  - **First:** take the few rules that show an effect ([ticket 77](77-task-which-parts-of-the-system-preset-do-anything.md)), and put a style after them as a built-in System preset. No engine change is needed. Nothing merges before there is a final result (the owner, 2026-12-24).
  - **Then:** split the preset in two, so that the shared rules exist once. The rules of a turn stay in the System preset. The style becomes a preset of its own, stands last in the prompt, and replaces today's output format and Response Length. A World suggests one, and a Game picks one.
- **Recommended now (2026-12-24, not decided): the World's Writing style sets the style and the length, and the System preset stays shared.** The owner asked whether a World needs its own System preset. A test says no: today's shared prompt carried a fast style of 85 words and a slow one of 195 words, both written in the World's Writing style. See the last section of [the report](../assets/prose-styles-trial.md). So:
  - **The World** says how its story reads: manner, pace and length.
  - **The shared System preset** says how a turn works: a command is an attempt, the narrator does not decide for the player, facts stay true. Its length rule becomes a default that a World replaces.
  - **The player** can still pick another System preset for his Game, and may set the length for one Game.
  - SillyTavern lets a card bring a whole system prompt that replaces the shared one, and `{{original}}` puts the shared one back in. A copy of the shared rules in each World would miss every later repair of them.
- **The trial of [ticket 68](68-task-try-prose-styles-on-the-pk-girl.md) speaks against a style picker for now (2026-12-24).** The styles did not read differently enough: a judge named the right one in 41 % of the answers. The length did change. So the first thing for a player to pick may be the length of a Narration for each Game. Today it is part of the System preset, so a player must copy the preset to change it. A World cannot suggest it.
- **What the owner wants (2026-12-24).** "B probably": a list of ready-made styles, picked for each Game as a preset is, which a player can copy and edit, and which the World suggests. He asked how it can work, and whether a World or a Game can set its writing rules now.
- **What is possible today (known, `main` at `dff81d66`).**

  | Place | What it sets | Why it is not enough |
  |---|---|---|
  | The Game's System preset (`PresetSelection`, `src/domain/model/game.rs`) | The whole narrator prompt. The player can copy and edit it, and pick it for one Game. | To change the style, he copies all the other rules too. There is one copy for each Narrator Mode. |
  | The World's Writing style (`WorldCard.writing_style`) | How the World sounds. It is added to the preset's Writing Style section. | It adds to the rules of the preset and replaces none. A player cannot pick another one for his Game. |
  | The World's global rules | Rules of the World, in the system prompt | The same, and they are not about prose. |
  | The Game's Author's Note | A lasting direction from the player | Free text, and no list to pick from. |
  | The preset's Response Length | The length | Only the length. |

  A World cannot suggest a System preset. A new Game takes the preset of its Narrator Mode (`GameSettingsDefaults::of_world`).

## Questions to settle

1. **The unit.** A new kind of preset that fills one place in the narrator prompt (recommended), or more fields on the System preset?
2. **What moves out of the System preset** into it. Ticket 68 lists the lines that fight with a style. Does Response Length move too?
3. **The World's suggestion,** and what happens when the World's Writing style and the picked style disagree.
4. **Which calls read it.** Impersonate, Options, the Draft and the event Narration, or the Narration only?
5. **The name.** It must differ from the World's Writing style, and match the words of SillyTavern and Marinara Engine where they have one (`VISION.md`). Then update `CONTEXT.md`.
6. **Rust or Go.** Every engine change on this map must be ported later ([go-port ticket 28](../../go-port/issues/28-build-catch-up-with-rust-changes-since-the-last-sync.md) stops at `8c4dbd92`). A picker could wait for the Go version.

## Not in scope

The choice of The PK Girl's own style. Ticket 68 answers it.

## Answer
