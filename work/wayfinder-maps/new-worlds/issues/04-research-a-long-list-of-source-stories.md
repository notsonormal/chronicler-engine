# Research: a long list of source stories that fit the owner's taste

Type: research (AFK)
Status: resolved
Blocked by: 02

## Question

Which existing stories, and which parts of them, could become Worlds the owner wants to play? Describe each candidate in plain facts, so the owner can pick by taste. Do not score or rank them.

## Context

- Read [the map](../map.md) first: its Notes on the owner's taste, cast size and several Scenarios per World. Read the Answer in [Agree the checklist for a World that works](02-grilling-agree-the-world-checklist.md): there is no checklist, and the owner picks.
- **Where to look.** The games, interactive fiction and books the map names, and the owner's Goodreads export at `~/.local/share/chronicler-evidence/new-worlds/goodreads_library_export.csv` (the books rated 4 or 5 first). The export is personal data: quote titles and ratings from it, and do not copy the file into the repo.
- **Any kind of story.** Intrigue, a mystery in a closed place, adventure, slice of life, a story with a companion who follows the Persona. A story needs no pressure, no opponent and no agenda for each Character.
- **A whole story or a part of it.** A long series has a large cast and a plot built around its own hero. A part of it (one place and period), or only a premise as Heroes of Myth or CONSORTIUM would give, may adapt more easily. This is a guess: list a whole story too when it fits.
- **For each candidate, give these facts:**
  - the source, and the part of it;
  - what kind of story it is;
  - the premise in two sentences;
  - who the Persona could be: a newcomer, a named Character of the source, or anyone;
  - the cast, and who tends to share a scene;
  - the main places and the period;
  - two or three possible starting points for Scenarios, where the story has them;
  - what drives events, if anything does;
  - what the story loses without puzzles, if it has puzzles;
  - how well a model is likely to know it (guessed, unless tested).
- **Aim for 10 to 15 candidates** across several kinds of story and several kinds of source: books, games and interactive fiction.
- **Scope limits.** No change to code or data. Do not write a World, Scenario text or Character files. No model calls.

## Output

`assets/research-a-long-list-of-source-stories.md`:

- A summary that groups the candidates by kind, with no ranking.
- One section for each candidate, with the facts above.
- A table of all candidates: kind, cast size, places, starting points and how well a model is likely to know it.
- Open questions for the owner.

## Answer

Fourteen candidates, described in facts with no ranking, read on 2026-12-16. Each premise, setting and main cast was checked against at least one page (Steam, Wikipedia, IFWiki); The PK Girl was also checked against its decoded text. How well a model knows each source is a guess: no model was tested.

- **Court and political intrigue:** A Game of Thrones (King's Landing under Ned as Hand), Shōgun (Blackthorne at Toranaga's court), Dune (the Atreides household in Arrakeen), Varicella (a palace and a schemer), Heroes of Myth (a faked prophecy).
- **A mystery in a closed place:** Disco Elysium (Martinaise), CONSORTIUM (one airship), Varicella.
- **Companions who follow the Persona:** The Wheel of Time (The Eye of the World, from Emond's Field onto the road), Dragonlance (Dragons of Autumn Twilight), Dragon Age: Origins (the party after Ostagar), The PK Girl.
- **Slice of life and everyday work:** The Name of the Wind (the University), Going Postal (the Post Office), Guards! Guards! (the Night Watch).
- **Facts to weigh, not verdicts.** Casts run from about 8 to over 40 named Characters. Four sources give the Persona a fixed role (Disco Elysium, CONSORTIUM, Heroes of Myth, Varicella). Three rest on a known death a Persona could change (Ned Stark, Mariko, Leto). Only The PK Girl has its full text in the evidence folder; the small sources (CONSORTIUM, Heroes of Myth, The PK Girl) are likely thin in a model's memory.
- **Not covered:** Baldur's Gate, Divinity: Original Sin, and several 5-star books (Mistborn, Magician, the Elenium, Daughter of the Empire). The CONSORTIUM crew list and the Heroes of Myth court names could not be fetched.

The coordinator read the summary, the first four candidates, the table and the open questions, and checked the eight Goodreads ratings the pack names against the export.

[the pack](../assets/research-a-long-list-of-source-stories.md)
