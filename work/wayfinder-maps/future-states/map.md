# Map: Future states of Chronicler Engine

Labels: wayfinder:map
Status: open

## Destination

None that ends the map. This is a standing map (owner, 2026-12-12): it keeps every idea about where Chronicler Engine could go, and it finds out which of them the owner wants. One pass through the map ends when a direction that the owner picked has a clear next step: a one-off issue for a small build, a map of its own for a large effort, or a dated line in [the idea list](assets/ideas.md) for an idea set aside. The map closes only when the owner retires it.

## Notes

- **Origin.** [Explore future states of Chronicler Engine](../../issues/closed/79-task-explore-future-states-of-chronicler-engine.md) (issue 79) made the sources of this map on 2026-12-12. The owner moved them here so that they outlive the issue (owner, 2026-12-12).
- **The sources.** All are in `assets/`:
  - [ideas.md](assets/ideas.md): the index. The owner's own ideas, with where each one stands, and the pointers into the other files. Start here.
  - [futures.md](assets/futures.md): the reading guide to the two reports. Twelve futures in one table, the 13 ideas both reports reached, five directions, and 12 questions.
  - [futures-fable.md](assets/futures-fable.md) (144 options) and [futures-opus.md](assets/futures-opus.md) (102 options): the two reports, written independently.
  - [owner-ideas.md](assets/owner-ideas.md): the owner's product ideas from his messages from 2026-08-11 to 2026-12-12, and from git before that, with the deleted roadmap of 2026-04.
  - [explorer-brief.md](assets/explorer-brief.md): the brief both explorers worked from, for a later run.
- **Keep the ideas; do not collapse them (owner, 2026-12-12).** The ideas are a store to come back to, not a shortlist. An idea that no ticket touches stays in the store. It is not dropped. An idea leaves the store only with a dated line in [ideas.md](assets/ideas.md) that says why.
- **The five differences of `VISION.md` are not limits (owner, 2026-12-12).** They were chosen on purpose, but they describe where the engine is now, not an end goal. A ticket may propose to drop one. A change to `VISION.md` goes through `/vision`.
- **Overlap is information, not a decision.** The rule of [the comparison-research map](../comparison-research/map.md) holds here: an idea that other work also covers lists that work as "also in", and is decided on its own merit.
- **Try a cheap version before a large build.** Both reports reached this independently: a small new World or a short Autoplay run is the cheapest test of a future. A ticket for a large future asks first what such a trial would be.
- **Small and large ideas are decided apart from direction.** A small idea that is useful to the owner as a player may be built without being "the direction". A large idea that the owner wants may start at once with a trial (owner, 2026-12-12).
- **Product only.** How the repo is built and tested is out of scope.
- **Evidence.** `~/.local/share/chronicler-evidence/future-states/`: the owner's messages by month and the scout's notes, so that no later ticket reads the 1.6 GB of session logs again.
- **Web search.** Sub-agents can search the web since `agent-extensions` v0.1.9 (2026-12-12). The two reports could not, so their notes on other apps are a sample, not a survey.
- **Skills.** `/research` for research tickets, `/grilling` and `/domain-modeling` for grilling tickets, `/vision` for a change to `VISION.md`.

## Decisions so far

## Not yet specified

- **Every idea in [ideas.md](assets/ideas.md) that has no ticket.** That list is the fog of this map. An idea graduates to a ticket when the owner turns to it.
- **The player's seat.** The player as the narrator, or as a god who moves the Characters only indirectly (the owner's ideas 1 and 2). The question of what a mode is (tickets 06 and 07) may make this sharp.
- **Work on the whole story as text.** An agent that reviews the whole story and offers changes as a diff, or a conversation about the story with an agent that has a personality (the owner's idea 4). The rewrite of one Message (tickets 01 and 02) comes first.
- **Forks.** Whether a fork is a new Game or a branch inside one Game (the owner's idea 5).
- **When the owner comes back to the idea list.** Not decided.

## Out of scope

- How the repo is built and tested.
