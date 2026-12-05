# Build the card changes

Type: task (AFK)
Status: open
Blocked by: 24, 26

## Question

Build the card changes of one Game: the writer inside the memory writer's call at the history cut, their storage against the Character and the Swipe of that Game, and their read into the prompt.

## Context

- **The design** ([Decide what a card change of one Game holds and who writes it](07-card-change.md), Answer). A change replaces a passage that is no longer true, or adds a relationship line. It holds role, situation, goals, relationship lines (the Persona included) and secrets, only from a scene she took part in. The author's text and every change stay in the version history of the card in that Game. A person's edit belongs to the Game.
- **The measurement and the owner's go** ([Measure the card change writer on a stored story](24-card-change-writer-measure.md), Answer). The joint call, its faults, the facts the build needs beyond ticket 07, and the hold-back rule for a change.
- **The card form** ([Build the card structure and the view of each call](26-build-card-structure.md)). It fixes the fields a change can replace, the `secrets` field and where the cards sit in each call. This build waits for it.
- **The write ahead** ([Write the story memory after the response](21-write-the-story-memory-after-the-response.md), Answer). The memory writer runs after the response, and an entry shows once its first Message has left the history.
- **The tool.** [`card_changes.py`](../assets/card_changes.py) and its tests in [`card-change-writer/`](../assets/card-change-writer) hold the apply rules and the two-try rule as measured.
- **The view.** The view of the card changes in the dashboard is a separate prototype, with `/impeccable`.

## Output

The build, test first, with its check trial that reads the cards after each cut.
