# Grilling: how a World and a Game pick a prose style

Type: grilling
Status: open
Blocked by: [66](66-research-how-to-make-a-model-keep-a-prose-style.md), [68](68-task-try-prose-styles-on-the-pk-girl.md)

## Question

How does a World suggest a prose style, and how does a player pick, copy and edit one for a Game?

## Context

- **A World with its own System preset is the strongest candidate now (2026-12-24).** The owner proposed it: the System preset is not fixed, so The PK Girl may have its own. In a first test, a short prompt written for it, with a word limit, gave shorter sentences and more speech, which no added style instruction did. A narrator also copies its own earlier Narrations, so a style must be there from the first turn. See the last section of [the report](../assets/prose-styles-trial.md). Today a World cannot bring or suggest a System preset.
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
