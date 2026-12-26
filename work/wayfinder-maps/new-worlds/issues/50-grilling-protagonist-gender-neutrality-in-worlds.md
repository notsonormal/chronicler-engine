# Grilling: protagonist gender neutrality in Worlds and The PK Girl

Type: grilling
Status: open
Blocked by: —

## Question

What principle should Chronicler Worlds follow for protagonist gender when adapting a source story with a gendered protagonist, and should *The PK Girl* be made gender-neutral for `{{user}}`?

## Context

- **Origin (owner, 2026-12-21).** While checking whether a female Persona feels natural in *The PK Girl*, the owner asked to open a grilling ticket to work out the underlying principle before making any edits.
- **Prior decisions (known).**
  - [Ticket 02](02-grilling-agree-the-world-checklist.md) established that `"the Persona can be anyone"`.
  - [Ticket 07](07-grilling-the-shape-of-the-pk-girl-world.md) kept one World Persona modeled on the source's male protagonist (`data/personas/the_pk_girl/jake_calloway.json`, named in [ticket 11](11-build-write-the-pk-girl-world.md)) while expecting free Personas to work, kept all eight female romance routes, and preserved verbatim source lines.
  - By contrast, `data/personas/death_flag/` ships both a male and a female World Persona (`leon_blackwood.json` and `lenore_blackwood.json`).
- **Audit of *The PK Girl* (known, `chronicler-engine@5dfb73fd`).**
  - **Already gender-neutral:** all 16 Objectives (`data/worlds/the_pk_girl/objectives.json`), all 39 Rooms (`data/worlds/the_pk_girl/map.json`), all 3 Scenario opening texts, `story_frame`, `writing_style`, and `ethan.json` and `octal.json`. No plot beat structurally requires a male protagonist.
  - **Hard-coded male references to `{{user}}` (12–13 files):**
    - `data/worlds/the_pk_girl/world.json`: 3 spots (`description`, `global_rules`, and Scenario 1 `description`).
    - `data/worlds/the_pk_girl/triggers.json`: 16 of 29 Triggers (53 pronoun/noun spots across Event prompts and Nudges, including Katryn's `"NO!! I love HIM!!"`).
    - `data/worlds/the_pk_girl/lorebook.json`: 5 entries with male pronouns or `"son"` for `{{user}}`, plus 2 Dustin entries (`"tends to call men 'Chief'"` and `"No woman ever could"`).
    - `data/characters/the_pk_girl/`: 9 of 12 Character cards use `he`/`him`/`his` for `{{user}}` (`laurie.json`, `cassie.json`, `monika.json`, `saffy.json`, `aileen.json`, `katryn.json`, `bengte.json`, `josie.json`, `jerrick.json`), plus `dustin.json` for his `"Chief"` and woman-distrusting framing.
  - **Framing and voice clashes beyond pronouns:** Monika's LDS background and goal to `"find a husband, someday"` / `"met *him*"`; Josie's `"Boyfriend!"` and Jerrick's `"boyfriends"`; Katryn's `"wants a man"` / `"both men"` / `"I love HIM!!"`; Cassie's `"great big brother"`; Bengte's `"never had a serious boyfriend"`; and Dustin's guy-to-guy banter about women.

## Questions to settle

1. **Standing principle for Worlds:** Should Worlds authored for Chronicler stay gender-neutral for `{{user}}` in World settings, Triggers, Lorebook entries, and Character cards so any Persona works, or may a World lock to a source protagonist's gender (and signal that to the player)?
2. **Romance and Character orientation:** In a gender-neutral World, should romanceable Characters become gender-agnostic (rewriting `"husband"`, `"boyfriend"`, `"wants a man"`), keep their source orientation (making some routes friendship-only for another Persona), or instruct the narrator to adapt terms to the Persona?
3. **Verbatim source quotes and Character voice:** How far should an adaptation change verbatim source dialogue (`"I love HIM!!"`, `"great big brother"`, `"Can't help you there, son."`, Dustin's `"Chief"` and cynicism toward women) to fit any Persona versus keeping source text intact?
4. **World Personas:** Should a gender-neutral World ship paired male and female World Personas (like *Death Flag*), a gender-neutral Persona, or one source-inspired Persona while keeping the World files neutral for free Personas?
5. **Application to *The PK Girl*:** Which changes, if any, belong in a follow-on build ticket for *The PK Girl*, and should the chosen principle be recorded in [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md)?

Use `/grilling` and `/domain-modeling`. Words are from `CONTEXT.md`.

## Output

The chosen principle under `## Answer`, any update to [notes-for-writing-a-world.md](../assets/notes-for-writing-a-world.md), and any follow-on build ticket it asks for.
