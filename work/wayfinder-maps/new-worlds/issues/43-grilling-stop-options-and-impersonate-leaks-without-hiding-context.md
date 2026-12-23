# Grilling: stop Options and Impersonate leaks without hiding context

Type: grilling
Status: open
Blocked by: [47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md)

## Question

Why do Options on `deepseek-v4.1-flash` still leak unintroduced places, names, and secret PK powers after [ticket 39](39-build-quantifier-and-options-knowledge-boundaries.md)? How do we fix this through prompt framing or model choice without hiding context?

## Context

- **Standing rule (decision 53, [map Out of scope](../map.md)).** Never hide or strip World, Character, lore, Objective, or Nudge context from Options or Impersonate to stop leaks. Keep full context in Options so its three short suggestions remain an early canary for framing flaws that long Narration prose can hide.
- **Round-2 evidence (known, [Round-2 report](../assets/new-design-playtest-report-round-2.md) and [HTML overview](../assets/pk-girl-round2-overview.html)).**
  - In `S1 Socialiser` (`44` Option sets on `opencode-go-deepseek-v4.1-flash`), `19/44` sets were strictly clean, `9/44` had minor slips, and `16/44` had major leaks.
  - `Heavenly 21` and `Gene` stayed clean, proving the boundary rule helped on some names.
  - Remaining major leaks included **2 pre-reveal PK sets** (Cycles 29 and 30, causing an early dumpster PK confession at `#63`), **11 sets leaking `<GameState>`, `<LoadedLore>`, or `<ObjectiveStarted>` details** (`east exit`, `Langston Bridge`, `landing pad`, `Samson`, `hatchway`, `manhole`, `researching complex`, `Monika's house`), and **3 scene contradictions** (Cycles 33, 38, and 45).
- **Another way is on trial (owner, 2026-12-22).** [Ticket 57](57-task-try-options-and-impersonate-without-the-objective-text.md) takes the Objective text out of both calls. Read its result first if it is there.
- **Related work.** [Ticket 47](47-build-the-pk-girl-pk-powers-secrets-and-reveal.md) moves PK powers into Character `secrets` with explicit pre-reveal restraint for Laurie, which should reduce the PK-specific leaks.

- **Ethan's public `scenario` names PK and a future event (review of the new-worlds batch, 2026-12-21).** `data/characters/the_pk_girl/ethan.json` says "The man with PK powers beats him and takes Laurie". Ethan is a keyed card that loads on Day 2, before Laurie is taken and while PK may still be hidden. Decision 53 keeps the text in the prompt. The question is whether it belongs in `secrets`.

## Questions to settle

1. **Model floor vs. prompt framing:** Replay the `16` leaking Round-2 `S1 Socialiser` Options prompts against `opencode-go-glm-5.3-flash` and one stronger frontier model to separate model-following weakness from prompt structure flaws.
2. **Structural framing of reference blocks:** Does clearer XML separation or framing between "what has happened in prose" and "narrator reference blocks" (`<WorldLore>`, `<LoadedLore>`, `<ObjectiveStarted>`, `<GameState>`) reduce leaks across all calls without adding bloated rule lists (respecting `/consider-the-bitter-lesson`)?
3. **Impersonate verification:** Check whether Impersonate shows the same leak rate on those exact states.

Use `/grilling` and `/lplan`. Words are from `CONTEXT.md`.

## Output

The chosen framing or model direction under `## Answer`, backed by replay evidence on the stored Round-2 Options prompts, and any build ticket it calls for.
