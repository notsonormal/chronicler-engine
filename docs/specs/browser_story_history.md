# Feature Spec: Browser Story History

Endpoint: browser DOM.

The Story history tab (`story-history`) is a read-only view beside the Game tab. It renders the horizontal timeline scrubber above a single-column stream of 50-Message pages (`#1–#50`, `#51–#100`, and so on).

## Scenarios

#### Scenario 1: Opening Story history renders the timeline scrubber, Room state headers with coloured Character tags, Message cards, and no portraits or Lorebook strips

```gherkin
Given a Game with Messages across Rooms, a Character present, and an Event Narration
When the player opens the Story history tab
Then the timeline scrubber displays Room bands and Event Narration markers
And inline state headers show the Room name, Story start on the first Message, Added Room badges, and coloured Character tags without portrait images or redundant room or cast delta text
And Message cards render Player Input labels and read-only active Swipes with no per-Message Lorebook strips
```

#### Scenario 2: Paging forward and backward across more than 50 Messages updates the page status and scrubber bracket

```gherkin
Given a Game with more than 50 Messages
When the player opens the Story history tab
Then page 1 shows Messages #1–#50, Previous 50 is inert, and Next 50 is active
When the player clicks Next 50
Then page 2 loads with Messages #51–#N, Previous 50 is active, and Next 50 is inert
When the player clicks Previous 50
Then page 1 reloads with Messages #1–#50
```

#### Scenario 3: Clicking the timeline track, an Event Narration marker, or a Story memory marker jumps to that Message's page and scrolls to it

```gherkin
Given a Game spanning multiple pages with an Event Narration and a Story memory write on another page
When the player opens the Story history tab on page 1 and clicks the Event Narration marker
Then Story history loads that Message's page and scrolls to and highlights the target Message
When the player clicks a Story memory write marker
Then Story history loads that write's page and scrolls to and highlights the Story memory write card
When the player clicks a position along the timeline track
Then Story history loads the target Message's page and scrolls to that Message
```

#### Scenario 4: Expanding a Story memory write card shows its entries, Card changes, and History-cut drop-offs

```gherkin
Given a Game with a Story memory write that recorded Memory entries, a Card change, and a History cut
When the player opens the Story history tab
Then the Story memory write card starts collapsed
When the player expands the Story memory write card
Then it reveals the Memory entries added, Card changes written, Messages that left History space, and dropped Lore entries and Characters
And a subsequent screen reload keeps the card expanded
```

#### Scenario 5: The quiet History-space divider marks the first kept Message only when Messages left History space

```gherkin
Given a Game whose Messages fit inside the narrator's History space
When the player opens the Story history tab
Then no History-space divider is shown
When Messages exceed the narrator's History space
Then one quiet divider line appears right above the first Message that remains in History space
```

#### Scenario 6: Appending a new Message while reading an older page keeps the player on their current page

```gherkin
Given a Game with more than 50 Messages and the player reading page 1 with an expanded Story memory write card
When a new Message is appended to the Game and the screen reloads
Then Story history stays on page 1 showing Messages #1–#50
And the expanded Story memory write card stays open
```

#### Scenario 7: Switching the active Game resets history_page back to page 1

```gherkin
Given two Games where Game 1 has more than 50 Messages and the player is viewing page 2 of Game 1's Story history
When the tab switches to Game 2
Then `<html data-history-page>` resets and Story history opens Game 2 at page 1
```
