# Feature Spec: Browser Triggers

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Creating, editing, reordering, and deleting a Trigger in the editor of a World updates the tree and preview

```gherkin
Given the editor of the test World is open and the client selects its Triggers group
When the client activates New Trigger and types the name "Merchant Warning"
Then the key field fills with "merchant_warning"
When the client selects a Character, condition, Room, repeat state, and direction, and submits
Then the edit dialog closes and "Merchant Warning" appears in the tree and Triggers preview
When the client opens Edit for "Merchant Warning"
Then the key field is read-only
When the client sets the condition to "fewer than" 0 times and submits
Then the edit dialog stays open with an inline error and keeps the typed inputs
When the client changes the condition to "at least" 1 times and submits
Then the edit dialog closes and the preview shows the updated condition
When the client activates Move up on "Merchant Warning" in the Triggers preview
Then "Merchant Warning" moves before the previous Trigger and its Move up control becomes disabled at position 1
When the client selects "Merchant Warning" in the tree, activates Delete, and confirms
Then "Merchant Warning" leaves the tree and the preview falls back to the World
```

#### Scenario 2: Typing a Trigger name auto-fills the key until the author edits it

```gherkin
Given the New Trigger dialog is open
When the author types a name with accents
Then the key field strips accents and fills a lowercase underscore slug
When the author types a name starting with digits
Then the key field strips leading non-letters and stays empty when no letter follows
When the author types a name longer than 64 characters
Then the key field caps the slug at 64 characters without a trailing underscore
When the author edits the key field manually and then changes the name
Then the key field keeps the edited key
```

#### Scenario 3: Manual ready-event buttons appear near the input, disable while busy, fire back-to-back, follow room changes, and hide when switching to Normal

```gherkin
Given a Game in a World with two ready Events in the starting Room and an Event in another Room
When the player sets Events to "manual" in Game settings and saves
Then the Game tab shows one ready-event button for each ready Event in the starting Room, inside the action area above the Action input
When the player sends an Action whose narrator call is held
Then the ready-event buttons are disabled while the Game is busy
When the narrator answers and the Game becomes idle
Then the ready-event buttons are enabled again
When the player clicks the first ready-event button
Then the story log appends the event Narration with no Input, and only the second ready-event button remains
When the player clicks the second ready-event button
Then the story log appends the second event Narration back-to-back, and no ready-event buttons remain
When the player moves to the other Room where the third Event is ready
Then the third Event's button appears
When the player moves back to the starting Room
Then the third Event's button disappears
When the player moves back to the other Room and switches Events to "normal" in Game settings
Then the ready-event buttons disappear from the Game tab immediately
```

#### Scenario 4: A stale ready-event button press shows a refusal notice and updates the buttons

```gherkin
Given a Game with Events set to "manual" showing a ready-event button in the Game tab
When another request changes the last Message so the rendered button names an older Message
And the player clicks the stale ready-event button
Then the notice reports the refusal ("The last Message changed, so the event was not started.")
And the page refreshes the ready-event buttons for the new state
```
