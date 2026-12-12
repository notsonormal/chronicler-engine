# Changes to the Story Memory spec for the Rewrite

Ticket 02 applies these changes to `docs/specs/story_memory.md`, with the tests that cover them. The words Rewrite and Draft are defined in the Notes of [the map](../../map.md).

## The decision

The open point: a Draft is written in one Job and becomes a Swipe in a later Job. Which memory entries does that Swipe hold?

**Decision: the use copies the entries of the Swipe that it came from, and a Draft Job writes the entries that its own call needs.**

- **The copy.** The Swipe made from a Draft gets a copy of the memory entries of the Swipe it came from. It copies each entry whose Messages all come before the Message. The copy lands in the transaction of the text save.
- **The writer of a Draft Job.** A Draft call shows the story memory as a Narration call does. When its cut drops Messages that no shown entry covers, the story memory writer runs before the Draft call. It saves each call's entries at once on the active Swipe of the Message. The write ahead saves on a Swipe that is already saved in the same way.

The reasons:

- An entry of the old Swipe covers Messages before the Message, and a Draft does not change their text. A Retry writes those entries again only because its own narrator call cuts the history (`src/application/pipeline/job.rs:281-320`). A use makes no narrator call, so a copy gives the same entries with no model call.
- An entry records its first and last Message (`src/adapters/driven/storage/utils/plumbing.rs:976-988`). So the copy can leave out an entry that covers the Message itself, which tells the old text.
- The Job that uses a Draft writes ahead after its save (`src/application/pipeline/job.rs:204-206`). That write covers any Message that the copy leaves uncovered.
- The write ahead already saves entries on a Swipe that is saved before the call (`src/application/pipeline/job.rs:422-424`). A Draft Job uses the same path, so its entries stay with no gap if a Stop ends the Job.
- The other choice runs the writer in the Job that uses the Draft. It is rejected because the owner accepts the Quantifier as a short wait before the next Action (the map). A writer run can add several calls of 4,000 tokens to that wait. With the copy, the write ahead finds the Messages before the Message covered.

## The changed rule

This paragraph replaces the paragraph that starts "A memory entry belongs to the Swipe whose Job wrote it" in the intro of `docs/specs/story_memory.md`:

> A memory entry belongs to one Swipe. The Job that saves the Swipe writes its entries, and so does a Draft Job on its Message. A Swipe made from a Draft starts with a copy of the entries of the Swipe it came from. The copy leaves out an entry that covers the Message itself. A call shows the entries of the active Swipes of the Messages before its place. For a Retry, that is the Messages before the last Message. A Draft call also shows the entries of the active Swipe of its Message that cover only the Messages before it.

The glossary entry **Memory entry** in `CONTEXT.md` says "it belongs to the Swipe whose Job wrote it". Ticket 02 rewords it to "it belongs to one Swipe".

## New scenarios

#### Scenario 46.27: A Draft call shows the memory entries that a Retry shows, and the entries of the Message's own Swipe

```gherkin
Given a Game whose last Narration keeps a memory entry from a cut
And an older memory entry on the Narration before it
When the client POST /rewrite for the last Narration with request="Shorter"
Then the Draft call's prompt holds a <StoryMemory> block before the first history entry
And the block holds the older memory entry and the memory entry of the last Narration, oldest first
And the model receives no story memory writer call
```

#### Scenario 46.28: A Draft Job whose cut drops uncovered Messages writes their entries first, and the next Action shows them

```gherkin
Given a Game whose last Narration keeps no memory entry
And a history space that the Draft prompt passes, so its cut drops Messages that no memory entry covers
When the client POST /rewrite for the last Narration with request="Shorter"
Then the story memory writer is called before the Draft call
And the Draft call's prompt holds the new memory entry in <MemoryEntries>
And the last Narration still has 1 Swipe
When the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds that memory entry
And the model receives no story memory writer call for those Messages
```

#### Scenario 46.29: A Swipe made from a Draft shows the entries of the Swipe it came from, with no writer call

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

#### Scenario 46.30: A Swipe made from a Draft leaves out an entry that covers the Message itself, and its write ahead writes it again

```gherkin
Given a Game whose last Narration keeps a memory entry, written ahead, that covers the Narration itself
And a chat on that Narration that holds the Draft "Draft one."
When the client POST /rewrite/use with "Draft one."
Then after the Quantifier, the story memory writer writes ahead
And the writer's prompt holds "Draft one." and not the text of the first Swipe
When the client switches the last Narration back to its first Swipe
And the client sends POST /action with an Input shorter than the stand-in
Then the narrator's prompt holds the memory entry of the first Swipe
```

#### Scenario 46.31: A Stop during the writer of a Draft Job keeps the entries of the calls before it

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
