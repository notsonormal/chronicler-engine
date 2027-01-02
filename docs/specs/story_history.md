# Feature Spec: Story History

Endpoints:
- `GET /screen?parts=story-history`
- `GET /screen?parts=story-history&history_page=<n>`

## Scenarios

#### Scenario 1: Page 1 shows timeline bands, markers, initial state header, and active Swipe text

```gherkin
Given a Game with an opening Narration, an Input, an Event Narration, and a Narration
When the reader loads Story history for page 1
Then the response returns page 1 of 1 with the Messages #1 to #4
And the timeline holds the Room bands and the Event Narration marker in story order
And entry 1 carries the initial Room and Characters-present state header
And each entry carries its kind label (such as Player Input) and active Swipe text, with no portrait URLs in state headers or in prose Narrations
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
Then no entry carries the History-space divider
When more Messages are added so the narrator's cut drops older Messages
Then the History-space divider stands on the first Message that the narrator's cut rule keeps
And no other entry carries it
When the Game's narrator preset, Connection, or Room is missing
Then Story history still loads, and no entry carries the History-space divider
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
When the reader loads every page from 1 to the last page
Then every Message of the Game appears on exactly one page in ascending story order
And each multi-Swipe entry shows only its active Swipe text and active Swipe state
```

#### Scenario 8: HTTP screen loads of story-history support paging, per-tab Game scoping, History-space divider, and coloured tags without header portraits or Lorebook strips

```gherkin
Given two Games G1 and G2 where G1 exceeds History space and has a Character with a portrait image and a Memory write with a History cut
When the client requests GET /screen?parts=story-history&history_page=1 with X-Chronicler-Game G1
Then the response status is 200 and the markup renders the timeline scrubber, coloured Character tags without portrait images, no per-Message Lorebook strips, the History-space divider, and a collapsed Story memory write card
When the client requests GET /screen?parts=story-history&history_page=1 with X-Chronicler-Game G2 where G2 fits inside History space
Then the response renders G2's Messages with no History-space divider
```

#### Scenario 9: Loading Story history on a long story never reads the whole story and places the exact History-space divider

```gherkin
Given a Game with more than 100 Messages exceeding History space
When a storage read of the whole story fails
And the client requests GET /screen?parts=story-history&history_page=1
Then the response status is 200, so no read of the whole story ran
And the History-space divider stands on the first Message that the next narrator prompt keeps when it is built from the whole story, with the Stand-in for the next step after a Narration
```
