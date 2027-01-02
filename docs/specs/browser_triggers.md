# Feature Spec: Browser Triggers

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Making an Event, giving it conditions, moving it and deleting it

```gherkin
Given the editor of the test World is open and the client opens its Events and Nudges
When the client activates + Event, types the name "Merchant Warning" and its text, and adds it
Then the page of the Event shows, says that it comes at once, and the list of parts holds it
When the client opens "Place condition" and chooses nothing
Then nothing is saved
When the client chooses a Room and then adds a meeting condition for a Character
Then the page says in one sentence when the Event comes
When the client activates Move up on its page
Then "Merchant Warning" moves before the Event above it
When the client activates Delete on its page and confirms
Then "Merchant Warning" leaves the list of parts and the World settings show
```

#### Scenario 2: Manual ready-event buttons appear near the input, disable while busy, fire back-to-back, follow room changes, and hide when switching to Normal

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

#### Scenario 3: A stale ready-event button press shows a refusal notice and updates the buttons

```gherkin
Given a Game with Events set to "manual" showing a ready-event button in the Game tab
When another request changes the last Message so the rendered button names an older Message
And the player clicks the stale ready-event button
Then the notice reports the refusal ("The last Message changed, so the event was not started.")
And the page refreshes the ready-event buttons for the new state
```

#### Scenario 4: The box "Ends the Objective" of an Event keeps its tick

```gherkin
Given the editor of a World shows the page of an Event of an Objective that does not end it
When the client ticks "Ends the Objective" and reloads the page
Then the page says how the Objective ends now
And the box is still ticked
```
