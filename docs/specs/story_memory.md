# Feature Spec: Story Memory

Endpoints:
- `POST /action`
- `POST /swipe/new`
- `POST /message/:id/swipe/:index`
- `POST /history/delete`
- `POST /rewrite` and `POST /rewrite/use`
- `POST /connections/:id/edit`
- `GET /screen?parts=failure-banner`
- `GET /screen?parts=send-control`
- `GET /screen?parts=status-display`
- `GET /screen?parts=story-log`

The story memory is the first Message of the story and a list of memory entries. A memory entry records one scene of the Messages that leave the history space of the narrator call at a history cut. An entry holds the first and the last Message of its scene. It also holds the story time, the place, who took part, and what happened. The engine writes an entry once, and the entry never changes. The story log does not change.

Each narrator call shows the story memory before the history in a `<StoryMemory>` block. The block holds the first Message of the story word for word in `<Opening>`, and then the memory entries, oldest first, in `<MemoryEntries>`. A call shows a memory entry once the first Message of the entry has left its history. A story with no cut yet has no block.

A memory entry belongs to one Swipe. The Job that saves the Swipe writes its entries. A Draft Job also writes entries into the active Swipe of the Message it drafts. A Swipe made from a Draft starts with a copy of the entries of the Swipe it came from. The copy leaves out an entry that covers the Message itself.

A call shows the entries of the active Swipes of the Messages before its place. For a Retry, that is the Messages before the last Message. A Draft call also shows the entries of the active Swipe of the last Message that cover only the Messages before it.

Each writer call gets `<CharacterCards>` for every Character in the World, the cast names, the Messages that leave, the last memory entry written before, and any Scenario Start premise when Message 1 leaves. A cut over 4,000 tokens of Messages goes to several writer calls of at most 4,000 tokens each, one after the other.

The engine sets the last Message of each scene, so the entries of one call cover its Messages with no gap. A writer call that fails is tried once more with the same prompt. A call that fails twice adds nothing.

After a Job saves its text with no failure line, it writes ahead. It plans the history cut of the next narrator call, with the stand-in for a Player Input that is not known yet. It writes the memory entries of the Messages that this cut would drop and that no entry covers. It saves the entries of each writer call at once. The Game stays busy until the write ahead ends.

The writer before the narrator call then writes only what is still uncovered.

A scenario sees the memory entries of the active Swipes through the next Action. "The next Action shows X" means that the narrator's `<MemoryEntries>` of that Action holds X. A scenario that names the writer's previous entry means the entry in the `<PreviousEntry>` of the writer's prompt.

A stop at a story memory writer call of a Narration Job is a row of Scenario 4 in `dashboard.md`. Scenario 32 of `docs/specs/story_memory.md` covers a Draft Job's writer call.

## Scenarios

### The cut writes memory entries

#### Scenario 1: A cut writes a memory entry before the narrator call, and the narrator call shows it before the history

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a model that answers the story memory writer with one scene whose last Message the model names wrongly
When the client sends POST /action with command="look"
Then the story memory writer is called before the narrator
And its prompt holds the oldest Messages that leave the history
And the narrator's prompt holds a <StoryMemory> block before the first history entry
And the block holds the first Message of the story word for word in <Opening>
And the block holds the memory entry in <MemoryEntries>
And the narrator's prompt holds none of the other Messages that left
And the story log still holds every Message
And enough new Messages are added that the history is cut again
When the client sends POST /action with command="wait"
Then the writer's prompt holds the memory entry as the previous entry
And the previous entry covers the first Message to the last Message that the first writer call held
And the first Message in the writer's prompt is the first Message after the ones that the first writer call held
```

#### Scenario 2: An Action whose history space leaves out no uncovered Message shows the memory entries again with no writer call

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And a history space that keeps every Message after the covered ones, with room for the next Actions
When the client sends POST /action with command="wait"
Then the model receives no story memory writer call
And the narrator's prompt holds the same <StoryMemory> block
When the client sends POST /action with command="listen"
Then the narrator's prompt holds the same <StoryMemory> block again
```

#### Scenario 3: A later cut gives the writer the last memory entry and only the Messages it does not cover

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And enough new Messages after it that the history is cut again
When the client sends POST /action with command="look"
Then the writer's prompt holds the last memory entry as the previous entry
And it holds only Messages newer than the ones that the memory entries cover
And the narrator's prompt holds the old memory entry and the new one in <MemoryEntries>, oldest first
```

#### Scenario 4: The story memory writer call asks for the Max output tokens of the Connection

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a Narration Connection whose Max output tokens is 700
When the client sends POST /action with command="look"
Then the story memory writer call carries an output token limit of 700 tokens
And the call names the Game
```

#### Scenario 5: A writer call under no Max output tokens asks for the default

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a Narration Connection with no Max output tokens, whose context window leaves room for the default
When the client sends POST /action with command="look"
Then the story memory writer call carries an output token limit of 32,768 tokens, the default Max output tokens
```

#### Scenario 6: One cut writes at most one history space of the Messages that left

```gherkin
Given a Game saved before the story memory existed, whose story passes the history space of its Connection many times over
When the client sends POST /action with command="look"
Then the writer's prompt holds the oldest Messages of the story
And it holds none of the newer Messages that left the history
And each writer call holds at most 4,000 tokens of Messages
And each writer call, with its output token limit, fits the context window of the Connection
When the client sends POST /action with command="wait"
Then the first Message in the writer's prompt is the first Message after the ones that the memory entries cover
```

### A cut of several writer calls

#### Scenario 7: A cut over the size of one writer call makes several writer calls, one after the other, before the narrator call

```gherkin
Given a Game whose cut leaves more than 4,000 tokens of Messages
When the client sends POST /action with command="look"
Then the model receives several story memory writer calls, one after the other, before the narrator call
And each writer call holds at most 4,000 tokens, or one Message
And the Messages of the calls follow each other with no gap
And the first writer call holds no previous entry
And each later writer call holds the last memory entry of the call before it as the previous entry
And the narrator's prompt holds the memory entries of every call, oldest first
```

#### Scenario 8: A failed call in a split keeps the entries of the earlier calls, and its Messages go to the next cut

```gherkin
Given a Game whose cut makes two writer calls
And a model whose first writer call answers, and whose later writer calls fail on both tries
When the client sends POST /action with command="look"
Then the Narration is saved
And the narrator's prompt holds the memory entry of the first call
And the failure banner names the story memory and says the earlier memory entries are kept
When the writer answers again and the client sends POST /action with command="wait"
Then the writer's prompt holds the memory entry of the first call as the previous entry
And the first Message in the writer's prompt is the first Message of the failed call
```

### A history that fits

#### Scenario 9: A history inside its space makes no writer call and shows no story memory

```gherkin
Given a Game whose story fits the history space of its Connection
When the client sends POST /action with command="look"
Then the model receives no story memory writer call
And the narrator's prompt holds no <StoryMemory> block
And the next Action shows no memory entry
```

### Failure and the second try

#### Scenario 10: A writer call that fails once is tried again with the same prompt

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a model whose first story memory writer try fails, and whose second try answers
When the client sends POST /action with command="look"
Then the model receives two story memory writer calls with the same prompt
And the narrator's prompt holds the memory entry of the second try
And the failure banner does not name the story memory
```

#### Scenario 11: A writer call that fails twice keeps the earlier memory entries, and its Messages go to the next cut

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And enough new Messages after it that the history is cut again
And a model whose story memory writer fails on both tries, before and after the narrator call
When the client sends POST /action with command="look"
Then the Narration is saved
And the narrator's prompt holds the earlier memory entry
And the failure banner names the story memory and says the earlier memory entries are kept
When the writer answers again and the client sends POST /action with command="wait"
Then the writer's prompt holds the earlier memory entry as the previous entry
And it holds the Messages that the failed call missed
```

#### Scenario 12: A writer answer that the output token limit cut off, on both tries, keeps the earlier memory entries

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And enough new Messages after it that the history is cut again
And a model that stops its story memory writer answer at the output token limit, on both tries, before and after the narrator call
When the client sends POST /action with command="look"
Then the Narration is saved
And the narrator's prompt holds the earlier memory entry
And the failure banner names the story memory and says the earlier memory entries are kept
And the next Action shows the earlier memory entry
```

### The calls and the story moves that read the story memory

#### Scenario 13: The Impersonate call shows the story memory

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
When the client sends POST /action with command="/impersonate I wave"
Then the Impersonate call's prompt holds the memory entry in a <StoryMemory> block
```

#### Scenario 14: A Retry shows the memory entries of the Messages before the last Message

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And a second Action whose cut wrote a newer memory entry
When the client retries the last Narration with POST /swipe/new
Then the writer's prompt holds the memory entry of the first cut as the previous entry
And the narrator's prompt holds the memory entry of the first cut and the writer's new entry in <MemoryEntries>
And the narrator's prompt does not hold the newer memory entry of the second Action
```

#### Scenario 15: A swipe switch gives the memory entries of the chosen Swipe back

```gherkin
Given a Game whose last Narration has two Swipes, each with its own memory entry
When the client switches the last Narration back to its first Swipe
Then the next Action shows the memory entry of the first Swipe
And the next Action does not show the memory entry of the second Swipe
```

#### Scenario 16: A delete of the last Message gives the older memory entries back

```gherkin
Given a Game whose last Narration keeps a newer memory entry than the Message before it
When the client deletes the last Message with POST /history/delete
Then the next Action shows the older memory entry
And the next Action does not show the newer memory entry
```

#### Scenario 17: The event Narration call shows the story memory

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a Trigger on the Game's World for a Character that the Narration fires
When the client sends POST /action with command="look"
Then the Narration's cut writes a memory entry
And the event Narration call's prompt holds that memory entry in a <StoryMemory> block
```

### The write ahead

#### Scenario 18: A Narration before a cut writes the memory entries after its save, and the next Action narrates with no writer call

```gherkin
Given a Game whose story fits the history space of its Connection
And a model whose Narration brings the story so near the space that an Input as long as the stand-in passes it
When the client sends POST /action with command="look"
Then the calls of the Job are the narrator, the Quantifier, then the story memory writer
And the writer's prompt holds the oldest Messages of the story
When the client sends POST /action with an Input as long as the stand-in
Then the model receives no story memory writer call before the narrator call
And the narrator's prompt holds the memory entry in <MemoryEntries> and none of the Messages it covers
```

#### Scenario 19: During the write ahead, the story log names the write and Send is enabled while edits wait

The player waits for nothing during the write ahead, so Send renders enabled. The story log renders its story-changing controls disabled, so it offers no control that the busy Game refuses.

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model held at the story memory writer call after the Narration
When the client sends POST /action with command="look"
Then the story log shows the Narration
And the story log ends with .story-memory-line under the Narration, which says "Writing the story memory…"
And every Edit, Delete and Retry control of the story log carries the `disabled` attribute
And Send and More actions render enabled beside Stop without "Generating…" or a spinning icon
And the status display answers "Writing the story memory…"
And POST /swipe/new is refused with 409
When the writer answers
Then the Game is idle
And the story log holds no .story-memory-line
And no Edit, Delete or Retry control carries the `disabled` attribute
And Send renders enabled without #stop-btn
```

#### Scenario 20: An Input longer than the stand-in leaves the rest of the cut to the writer before the narrator call

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And its last Job wrote a memory entry ahead
When the client sends POST /action with an Input longer than the stand-in
Then the story memory writer is called before the narrator
And its prompt holds only the Messages that leave the history and that no memory entry covers
And its previous entry is the memory entry written ahead
```

#### Scenario 21: A memory entry whose Messages are all still in the history stays out of the narrator's prompt

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And its last Job wrote a memory entry ahead
And a history space widened with POST /connections/:id/edit so that the next Action keeps every Message
When the client sends POST /action with command="wait"
Then the narrator's prompt does not hold the memory entry
And the narrator's prompt holds no `<StoryMemory>` block
When the history space is narrowed back with POST /connections/:id/edit
And the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds the memory entry
```

#### Scenario 22: A Retry hides the memory entries that the Job of the retried Narration wrote ahead, and its own Job writes ahead again

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And its last Job wrote a memory entry ahead
When the client retries the last Narration with POST /swipe/new
Then the narrator's prompt does not hold that memory entry
And after the new Narration, the story memory writer writes ahead for the same Messages
When the client switches the last Narration back to its first Swipe
And the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds the memory entry of the first Swipe
And it does not hold the memory entry of the second Swipe
```

#### Scenario 23: A writer call after the Narration that fails on both tries keeps the Narration, and its Messages go to the next Action

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model whose story memory writer call after the Narration fails on both tries
When the client sends POST /action with command="look"
Then the Narration is saved
And the Game is idle
And the failure banner names the story memory
When the writer answers again and the client sends POST /action with an Input shorter than the stand-in
Then the story memory writer is called before the narrator
And its prompt starts at the first Message of the failed call
```

#### Scenario 24: The Job of an Impersonate writes ahead for the Narration that answers its Input

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model whose Persona Input passes the history space once it is in the history
When the client sends POST /action with command="/impersonate"
Then the calls of the Job are the narrator, the Quantifier, then the story memory writer
When the client sends POST /action with an empty command
Then the model receives no story memory writer call before the narrator call
And the narrator's prompt holds the memory entry in <MemoryEntries>
```

#### Scenario 25: A Job that ends with a failure line writes nothing ahead

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`, with a Trigger on its World for a Character that the Narration fires
And a model whose event Narration call fails
When the client sends POST /action with command="look"
Then the status display answers with the failure line of the event Narration
And the model receives no story memory writer call after the narrator call
```

#### Scenario 26: A failed save of the entries written ahead keeps the Narration and shows no failure line

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a store whose save of memory entries fails
When the client sends POST /action with command="look"
Then the model receives a story memory writer call after the narrator call
And the Narration is saved
And the Game is idle
And the failure banner is empty
When the save works again and the client sends POST /action with an Input shorter than the stand-in
Then the story memory writer is called before the narrator
And its prompt starts at the first Message of the call whose entries failed to save
```

### The images of the opening Narration

#### Scenario 27: The story memory writer and the `<Opening>` read the opening Narration without its image lines

```gherkin
Given a cut story whose opening Narration holds an image line between two paragraphs
When the client sends POST /action with command="look"
Then the story memory writer's prompt holds both paragraphs of the opening Narration and no image line
And the narrator's <Opening> holds both paragraphs and no image line
```

### Drafts and the use of a Draft

#### Scenario 28: A Draft call shows the memory entries that a Retry shows, and the entries of the Message's own Swipe

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And an older memory entry on the Narration before it
When the client POST /rewrite for the last Narration with request="Shorter"
Then the Draft call's prompt holds a <StoryMemory> block before the first history entry
And the block holds the older memory entry and the memory entry of the last Narration, oldest first
And the model receives no story memory writer call
```

#### Scenario 29: A Draft Job whose cut drops uncovered Messages writes their entries first, and the next Action shows them

```gherkin
Given a Game whose last Narration keeps no memory entry
And a history space that the history of the Draft prompt exceeds, so its cut drops Messages that no memory entry covers
When the client POST /rewrite for the last Narration with request="Shorter"
Then the story memory writer is called before the Draft call
And the Draft call's prompt holds the new memory entry in <MemoryEntries>
And the last Narration still has 1 Swipe
When the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds that memory entry
And the model receives no story memory writer call for those Messages
```

#### Scenario 30: A Swipe made from a Draft shows the entries of the Swipe it came from, with no writer call

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut, which covers Messages before it
And a history space that keeps every Message after the covered ones, with room for the next Actions
And a chat on that Narration that holds a Draft
When the client POST /rewrite/use with that Draft
Then the Job makes a Quantifier call and no story memory writer call
When the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds the memory entry of the first Swipe in <MemoryEntries>
And the model receives no story memory writer call before the narrator call
```

#### Scenario 31: A Swipe made from a Draft leaves out an entry that covers the Message itself, and its write ahead writes it again

```gherkin
Given a Game whose last Narration keeps a memory entry, written ahead, that covers the Narration itself
And a chat on that Narration that holds a Draft as long as the Narration
When the client POST /rewrite/use with that Draft
Then after the Quantifier, the story memory writer writes ahead
And the writer's prompt holds the Draft and not the text of the first Swipe
When the client switches the last Narration back to its first Swipe
And the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds the memory entry of the first Swipe
```

#### Scenario 32: A Stop during the writer of a Draft Job keeps the entries of the calls before it

```gherkin
Given a Game whose Draft prompt cut makes two writer calls
And a model held at the second writer call
And the status display answers "Writing the story memory…"
When the client POST /status/reset-busy
And the held writer answer arrives after the stop
Then the last Narration still has 1 Swipe
And the next Action shows the memory entry of the first writer call
And the panel shows the request with no Draft under it
```

#### Scenario 33: A second Action accepted during the write ahead lets the in-flight memory entry land on its saved Swipe

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model held at the story memory writer call after the first Action's Narration
When the client sends a second POST /action with command="listen" whose narrator call is held
Then the second POST /action answers 200
When the story memory writer answers before the second narrator call finishes
And the second Job finishes
Then the next Action shows the write-ahead memory entry written on the first Action's saved Swipe
```

#### Scenario 34: An overlapping delayed write ahead skips memory entries that a second Job already saved

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model held at the first Action's write-ahead story memory writer call
When the client sends a second Action that saves its before-narration memory entries covering the same cut
And the delayed write-ahead writer call of the first Action answers after the second Job saved them
Then the third Action's narrator prompt holds the memory entry once with no duplicate entry
```

#### Scenario 35: A history cut rebuilds post-cut `<LoadedLore>` while Story memory writer reads all World Characters

```gherkin
Given a cut story whose World has an always-on Character, an Opening-matched keyed Character, a memory-unlocked keyed Lore entry, and an unloaded keyed Character
When the client sends POST /action with command="look"
And the Game is no longer busy
Then the Story memory writer prompt holds every World Character card unfiltered
And the narrator prompt holds a post-cut <LoadedLore> block after <StoryMemory> with the Opening and memory-unlocked entries
And the narrator prompt omits keyed entries neither matched in the cut prefix nor named in kept Messages
```

### Card changes

#### Scenario 36: A history cut writes card changes in the joint call and overlays them onto the author's card

```gherkin
Given a Game whose World has a Character and a Persona
When an Action pushes the story past a history cut and the story memory writer returns a memory entry and a card change
Then the narrator's prompt renders the Character's updated field in <CharacterCards>
And the stored World Character and Persona remain unchanged
```

#### Scenario 37: A card change written ahead of a cut waits until its source Message leaves history

```gherkin
Given a Game near a history cut
When an Action triggers write-ahead and the writer returns a memory entry and a Persona scenario change from a kept Message
Then a shorter Action keeps that Message in history and shows the author's scenario in Narration and Impersonate
When a longer Action drops that Message from history
Then the narrator's prompt and Impersonate show the updated Persona scenario
```

#### Scenario 38: A Persona relationship change reaches Narration, Impersonate, and Options

```gherkin
Given a Game whose cut wrote a relationship line on the Persona toward a Character
When the client sends an Action, an Impersonate request, and an Options request
Then each call's prompt renders that relationship line inside <Persona>
And the shared Persona card in storage still holds no relationships
```

#### Scenario 39: A Retry, Swipe switch, and Message delete follow the Swipe that wrote each card change

```gherkin
Given a Game after two cuts whose second cut wrote a card change on the last Message's first Swipe
When the client sends a Retry on the last Message with a replacement card change
Then the narrator's prompt shows the replacement card change and not the first Swipe's change
When the client switches the last Message back to its first Swipe and triggers the next Action
Then the narrator's prompt restores the first Swipe's card change
When the client deletes the last Message
Then its card changes vanish while the first cut's changes remain
```

#### Scenario 40: A Swipe made from a Draft preserves card changes before the rewritten Message and drops changes from the rewritten Message's scene

```gherkin
Given a Game whose last Narration holds write-ahead card changes in both an earlier scene and the scene covering the Narration itself
When the client drafts a rewrite and clicks Use Draft
Then the new Swipe keeps only the earlier scene's card change
And its write-ahead re-runs the writer with the Draft text for the last scene
```

#### Scenario 41: A split cut chains first-call card changes into the second writer call

```gherkin
Given a story whose cut drops more Messages than one writer call holds
When the first writer call returns a scenario change on a Character
Then the second writer call's <CharacterCards> and <Cards> blocks already show the text written by the first call
```

#### Scenario 42: A try-2 card-change refusal keeps valid memory entries, and an absent Character's change drops cleanly

```gherkin
Given a Game at a history cut where the writer answers valid memory entries and an absent Character card change
When an Action runs that cut
Then the writer runs once, drops the absent Character's change, and saves the memory entry
Given a Game at a history cut where both tries of the writer return valid memory entries with an invalid card change
When an Action runs that cut
Then the writer tries twice, records the refusal on the second try, keeps the memory entries, and leaves the cards unchanged
```

#### Scenario 43: A delayed write ahead skips card changes beside saved entries, and an author card edit stays safe

```gherkin
Given a Game with a held write-ahead writer call whose cut is already saved by a second Action
When the held write-ahead answer arrives late with a card change
Then the next Action renders the card change once without applying duplicates
Given an author edit to the World Character removes text referenced by an earlier stored card change
When the next Action builds the prompt
Then the stale card change is skipped and later valid card changes still apply
```

#### Scenario 44: An Impersonate Job holds Send during its write ahead

An Impersonate Job saves an Input and no Narration. Only a saved Narration frees Send, so the write ahead of an Impersonate Job holds Send, unlike the write ahead of an Action (Scenario 19 of `story_memory.md`).

```gherkin
Given the Game of Scenario 18 of `docs/specs/story_memory.md`
And a model whose Persona Input passes the history space once it is in the history
And the model is held at the story memory writer call
When the client sends POST /action with command="/impersonate"
And the Job is at its writer call
And the client sends POST /action with command="look"
Then the response status is "409 Conflict" and the body holds "Still thinking"
And the status display answers "Writing the story memory…"
When the writer answers and the Job ends
And the client sends POST /action with command="look"
Then the Action is accepted
```

#### Scenario 45: The story memory writer call turns reasoning off

```gherkin
Given a Game whose story is longer than the history space of its Connection
And a Narration Connection whose reasoning effort is "low" and whose Max output tokens is 700
When the client sends POST /action with command="look"
Then the story memory writer call has reasoning turned off
And the story memory writer call carries an output token limit of 700 tokens
And the narrator call carries reasoning effort "low"
```

### The entries that a new Game starts with

#### Scenario 46: A new Game starts with the keyed entries that its start names

```gherkin
Given a World whose Scenario has a keyed Character present, an opening text that names a keyed Lore entry, and a starting Objective whose direction names another keyed Lore entry
And the World holds a keyed Character and a keyed Lore entry that the start does not name
When the client starts a Game on that Scenario
And the client POST /action with command="look"
Then the narrator's prompt holds a <LoadedLore> block with the card of the present Character and both named Lore entries
And the narrator's prompt holds neither of the entries that the start does not name
```

#### Scenario 47: The first memory cut passes the Scenario's Start premise to the writer and keeps keyed entries named only in Start premise across the cut

```gherkin
Given a World whose default Scenario carries a Start premise naming a keyed Character and a keyed Lore entry that neither the opening text nor later Messages name
When a Game on that World plays past a history cut
Then the Story memory writer prompt for the cut that includes Message 1 holds the <StartPremise> block inside <Messages>
And the post-cut narrator prompt still holds <StartPremise> before <StoryMemory> and keeps that keyed Character card and keyed Lore entry in post-cut <LoadedLore>
```
