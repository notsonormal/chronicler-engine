# Decide what a card change of one Game holds and who writes it

Type: grilling
Status: resolved
Blocked by: 01, 10

## Question

Which parts of a Character card can change in one Game? Which call writes a change, and how often? How does the changed card reach a prompt?

## Context

- **Fixed at charting (map Notes, "Card changes").**
  - A card change applies to one Game, and is saved against the Character of that Game. The World card does not change.
  - A writer changes the card directly, with no approval. A person can view, edit and revert the change in the dashboard.
  - Each change records the Message and the Swipe that made it. A Retry, a swipe switch or a delete that removes that Swipe also removes the change. The list of changes is the version history of the card in that Game.
- **The card today (known, `src/domain/model/character.rs`).** The text fields are `description`, `personality`, `scenario`, `example_dialogue` and `summary`. A Character also has `relationships` (each with `static_text` and `dynamic`), `inventory` and `triggers`.
  - Nothing writes `relationships[].dynamic` during play. The prompt shows `dynamic` when it is set.
  - No prompt part reads `inventory`.
  - `summary` is the short entry of an absent Character in `<KnownCharacters>`.
- **ME (known, [how other tools keep long-term state](../../prompt-flexibility/assets/long-term-state.md), section 3).** The Card Evolution Auditor proposes durable changes every 8 Messages. It names what to ignore: a temporary mood, the place, clothes, and healed injuries. A person approves each change, with a check of the old text, a stale marker and a card version history. [Find how Marinara Engine keeps memory with its agents](01-marinara-memory.md), point 5, reads it in depth.
- **The link to memory (open).** The coordinator's draft at charting: a card change is a durable change to who a Character is (a relationship, a role or a trait), not an event. The owner did not confirm it. Is a card change the durable part of a Character memory, or a separate thing? If [Choose the memory candidates to try](05-memory-candidates.md) is resolved, read it first.
- **The Persona.** A Persona belongs to no World and plays many Games. Can its card change inside one Game too?
- **The card structure (owner, 2026-11-03).** [Decide the structure of a Character card and who knows each part](10-card-structure.md) decided the minimal form: the SillyTavern fields as written, and one new field `secrets` for what she hides. A card change says which field it changes, and it can change `secrets` too. Read the Answer of ticket 10 first.
- **The world facts and the Character memory (2026-11-14).** The memory gets two lists beside the scene entries: world facts (what is true) and the Character memory (what a Character carries). Each is a list of dated lines that never change ([Decide how the story memory keeps its size](15-story-memory-size.md), Answer). This ticket must draw the line between a card change and those two lists.
- **Round 1 answers (owner, 2026-12-05).** The questions and their facts are in [the grilling prep](../assets/07-card-change-grilling.md).
  - Q1: the card text changes. The writer replaces the passage that is no longer true. The author's text and every change stay in the version history. What a Character did, was told and learned stays a separate list, the Character memory.
  - Q2: the Persona card changes as a Character card does, in this Game only. The stored Persona stays as written for other Games.
  - Q3: a person's edit belongs to the Game. No Retry, swipe switch or delete removes it, and a later writer change can still change that part.
  - Q4: a card change holds who she is and where she stands: her role and situation, her goals, how she stands toward each person (the Persona included), and her secrets. Her look and her personality stay as the author wrote them. The watch list of the map stays out.
- **Round 2 answers (owner, 2026-12-05).** Q5: the card writer runs at the history cut, beside the memory writer. Q6: a card changes only from a scene she took part in.

## Output

A resolution with:

- the fields that can change;
- the writer, its trigger and its failure rule;
- how a change reaches the prompt: the whole changed card, or the World card plus a list of changes;
- whether the Persona card changes too;
- the facts that the build ticket needs.

## Answer

Decided by the owner in two rounds on 2026-12-05, each question as recommended. The questions, their facts and the design tree are in [the grilling prep](../assets/07-card-change-grilling.md). The points marked (crew) follow from the owner's answers, were shown to the owner on the cards, and were left as proposed.

- **What a card change is (owner, Q1).** The writer replaces the passage of a card that is no longer true. The model reads one card that is true now. The author's text and every change stay in the version history of the card in that Game. The rule that no memory text is rewritten from its own earlier version does not cover the card: a change replaces one passage, keeps the author's text, and names its Message.
- **What it holds (owner, Q4).** Who she is and where she stands: her role and situation, her goals, how she stands toward each person (the Persona included), and her secrets. Her look and her personality stay as the author wrote them. The watch list of the map stays out.
- **The fields (crew).** A change replaces one passage of the role sentence at the head of `description` (not the look after it), of `scenario`, of `secrets` or of a relationship line, or it adds a relationship line, for example toward the Persona. `name`, `personality`, `example_dialogue`, `triggers`, `inventory` and the images do not change.
- **The line to the memory lists.** A card change is a passage of her card that is now false, or that the author would write into her card if the story started now. What she did, was told and learned is her Character memory. What is true of the world is a world fact. Who learned a secret is a line in the learner's memory, not a change to the card of the Character who hides it ([the grilling prep](../assets/07-card-change-grilling.md), "The line between ...").
- **The Persona (owner, Q2).** The Persona card changes as a Character card does, in this Game only. The stored Persona stays as written for other Games.
- **The writer (owner, Q5).** It runs at the history cut, beside the memory writer, over the Messages that leave the history. So it runs in the write ahead of [21](21-write-the-story-memory-after-the-response.md), after the response. At the default size no card changes before about Cycle 160, and the narrator reads the Messages in the history until then.
- **Absent scenes (owner, Q6).** A card changes only from a scene she took part in. The memory entries of the same Messages name who took part (`took_part`).
- **The failure rule (crew).** A change names the passage it replaces, word for word. A change whose passage is not in the current card is a failed answer. It gets one more try through the shared two-try call, and then the card stays as it was. The Messages of a failed call go to the next cut, as for the memory entries.
- **How a change reaches the prompt (crew).** The prompt reads the whole current card of each Character in this Game: the World card with the changes of the active Swipes and the person's edits laid over it.
- **A person's edit (owner, Q3).** It belongs to the Game. No Retry, swipe switch or delete removes it, and a later writer change can still change that part. A revert restores the passage. A later change whose passage no longer matches shows as a conflict in the view (crew).
- **An edit of an older Message (crew).** In the first build it changes no card change, as for the memory entries ([19](19-memory-view.md), Answer).
- **Next.** [Measure the card change writer on a stored story](24-card-change-writer-measure.md) runs the writer over story A, for the owner's go or no-go and for whether the memory writer's call can write the card changes too. The build and the view of the card changes stay in the fog until it answers. The facts a build needs are in [the grilling prep](../assets/07-card-change-grilling.md), "The facts that the build ticket needs".

