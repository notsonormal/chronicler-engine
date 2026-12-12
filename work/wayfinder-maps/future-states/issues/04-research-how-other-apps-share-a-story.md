# Research: how other apps let several people play one AI story

Type: research (AFK)
Status: resolved
Blocked by: —

## Question

How do other AI story and roleplay apps let several people play one story together, and what does each choose for turns, hosting, invites and logins?

## Context

- The owner's idea 6 in [the idea list](../assets/ideas.md). He finds multiplayer interesting because few apps have it (owner, 2026-12-12).
- Start from: AI Dungeon multiplayer, SillyTavern (its multi-user mode and group chats), Marinara Engine, NovelAI, Character.AI group chats, and Discord bots that run AI stories. Add others you find. Also look at what players say about each: forum and Reddit threads, with dates.
- For each app: who takes a turn and when, how a turn can be skipped, whether each person has their own character, how the model is told who said what, how a host invites people, whether accounts are needed, and what players say goes wrong.
- Use web search. Record the URL and the date for each claim.
- Do not recommend a design for Chronicler; ticket 05 decides. Do say which patterns recur.

## Output

`work/wayfinder-maps/future-states/assets/research-how-others-do-multiplayer.md`. Mark each claim known, inferred or guessed.

## Answer

Nine entries were read on 2026-12-12: AI Dungeon, Voyage, SillyTavern, Marinara Engine, NovelAI, Character.AI, Kindroid Rooms, five Discord bots, and Friends & Fables.
A group settles who acts with a timer (Party Lore, Quillroll, Voyage, Kindroid's wait), with a person who picks the next speaker (Kindroid Manual, SillyTavern Manual), or not at all (AI Dungeon, which has no order).
A skip is silence plus a clock, or an explicit pass (Marinara), or nothing at all (AI Dungeon).
The narrator learns who acts from a name in the text: a per-player Persona name, a swapped character card, or a Room bio in shared context. Every app shares one history, so more players means the story forgets sooner (known for AI Dungeon, inferred for the rest).
The failure that repeats in three of the apps is that the model merges the players, or writes for one of them. Several humans in one story is usually an add-on: SillyTavern needs a mod, Marinara's support is work in progress, NovelAI has none.

Output: [research-how-others-do-multiplayer.md](../assets/research-how-others-do-multiplayer.md)
