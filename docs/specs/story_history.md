# Feature Spec: Story History

Story history is a read-only view of a Game's entire story from its opening Narration to the last Message, organized into 50-Message pages anchored from Message `#1`.

## Overview

The view model builds from `StoryOutline`, windowed `StoryWindow` reads, and stored Memory and Cut records without loading every Swipe text of a long story:

- An **outline read** (`StoryOutline`) returns every Message's `ID`, `Kind`, `ActiveSwipeIndex`, active `EventRecord`, and active `SwipeState` in story order, without reading `Swipe.Text`.
- A **paged range read** (`StoryWindow` with `FromID` at the page's first Message and `Limit: 50`) loads the 50 Messages for the requested 1-indexed page, and `HistoryStartMessageID` pages backward from the tail (plus the opening Message when earlier Messages exist) using `StoryWindow` instead of calling `Story`.
- **Stored Memory and Cut records** (`MemoryEntries`, `CardChanges`, `HistoryCuts`) supply inline Story memory write and History-cut details.

A single quiet divider marks the first Message that still sits in the narrator's current **History space**, computed using the narrator's own cut rule (`prompt.ReserveCut`). When the entire story fits in History space, or when the narrator's preset, Connection, or Room is missing, no divider is shown.

Story memory writes attach inline at their `OwningMessageID` with Memory entries added, Card changes written, and, when a stored History-cut record (`history_cuts`) exists, the range of Messages that left History space and the keyed Lore entries and Characters that dropped out on that cut. Story history does not display per-Message Lorebook strips or Character portrait URLs; Characters present use deterministic coloured tags.

## Failure modes

- **Deleted World Room:** the Swipe holds only the stored Room key, so Story history shows that key. An added Room keeps its stored name. No Messages are dropped.
- **Deleted Character:** the Swipe holds only the Character id, so Story history shows that id with its coloured tag. No Messages are dropped.
- **Failed Quantifier:** Story history displays the stored `SwipeState` as saved, without guessing.
- **Pre-record Game without `history_cuts` rows:** Story history shows the Memory entries and Card changes at `OwningMessageID` and omits drop-off details without guessing.
- **New Message appended while reading an older page:** because pages are 1-indexed from `#1`, appending a Message never shifts an earlier page.

## Scenarios

#### Scenario 1: Page 1 shows timeline bands, markers, initial state header, and active Swipe text

```gherkin
Given a Game with an opening Narration, an Input, an Event Narration, and a Narration
When the reader loads Story history for page 1
Then the response returns page 1 of 1 with FirstIndex 1 and LastIndex 4
And the timeline holds the Room bands and the Event Narration marker in story order
And entry 1 carries the initial Room and Characters-present state header
And each entry carries its active Swipe text with no portrait URLs
```

#### Scenario 2: Multi-page stories paginate from Message 1, stay stable on append, and check state headers across page boundaries

```gherkin
Given a Game with 55 Messages where Message 51 enters a new Room with a Character
When the reader loads Story history for page 1
Then page 1 holds Messages 1 through 50 of 55
When a new Message 56 is appended to the Game
And the reader loads Story history for page 1 again
Then page 1 still holds Messages 1 through 50
When the reader loads Story history for page 2
Then page 2 holds Messages 51 through 56
And entry 51 carries an inline state header for the Room and Character change across the page boundary
```

#### Scenario 3: A Story memory write persists a History-cut record and displays dropped keyed items inside the write card

```gherkin
Given a Game whose story exceeds the narrator's History space
And a keyed Lore entry and keyed Character mentioned only in early Messages that leave History space
When a Job runs and commits a Story memory write at Message N
Then storage holds a History-cut record owned by Message N with the leaving Message range and the dropped Lore entry and Character
And Story history attaches the Story memory write card at Message N with the Memory entry, Card changes, left range, and dropped Lore and Character items
And regular Messages carry no per-Message Lorebook strips
```

#### Scenario 4: A Game predating History-cut records shows Memory entries and Card changes without drop-off guesses

```gherkin
Given a Game with Memory entries and a Card change owned by a Message and no History-cut record
When the reader loads Story history for the page holding that Message
Then the Message carries its Story memory write card with its Memory entries and Card changes
And the card's History-cut drop-off details are omitted
```

#### Scenario 5: The History-space divider marks the first kept Message and stays absent when uncut or unconfigured

```gherkin
Given a Game whose story fits inside the narrator's History space
When the reader loads Story history
Then HistoryStartMessageID is nil and no entry is marked as starting History space
When more Messages are added so the narrator's cut drops older Messages
Then HistoryStartMessageID matches the first kept Message computed by the narrator's cut rule
And exactly that entry is marked as starting History space
When the Game's narrator preset or Connection is missing
Then Story history still succeeds with HistoryStartMessageID nil
```

#### Scenario 6: Deleted World Rooms, deleted Characters, and failed Quantifier states never drop Messages

```gherkin
Given a Game with Messages in a deleted World Room, an added Room, a deleted Character, and a repeated Quantifier fallback state
When the reader loads Story history
Then every Message is present in order
And the deleted World Room displays its stored Room key while the added Room keeps its name
And the deleted Character displays its stored id with a coloured tag and no portrait URL
And the failed Quantifier Message displays its stored state without error
```

#### Scenario 7: Every Message appears on exactly one 50-Message page across Event Narrations, Story memory writes, and multiple Swipes

```gherkin
Given a Game with Event Narrations, Story memory writes, and Messages with multiple Swipes spanning more than one page
When the reader loads every page from 1 to TotalPages
Then every Message of the Game appears on exactly one page in ascending story order
And each multi-Swipe entry shows only its active Swipe text and active Swipe state
```

#### Scenario 8: HTTP screen loads of story-history support paging, per-tab Game scoping, History-space divider, and coloured tags without portraits or Lorebook strips

```gherkin
Given two Games G1 and G2 where G1 exceeds History space and has a Character with a portrait image and a Memory write with a History cut
When the client requests GET /screen?parts=story-history&history_page=1 with X-Chronicler-Game G1
Then the response status is 200 and the markup renders the timeline scrubber, coloured Character tags without portrait images, no per-Message Lorebook strips, the History-space divider, and a collapsed Story memory write card
When the client requests GET /screen?parts=story-history&history_page=1 with X-Chronicler-Game G2 where G2 fits inside History space
Then the response renders G2's Messages with no History-space divider
```

#### Scenario 9: Loading Story history on a long story never calls Store.Story and computes the exact History-space divider

```gherkin
Given a Game with more than 100 Messages exceeding History space
When Store.Story is configured to fail if called
And the client requests GET /screen?parts=story-history&history_page=1
Then the response status is 200 without calling Store.Story
And HistoryStartMessageID matches prompt.ReserveCut on the full story
```
