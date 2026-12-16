# Feature Spec: Browser Worlds

Endpoint: browser DOM.

## Scenarios

#### Scenario 29.3: Cancelling the world edit closes the dialog and returns focus to the panel

```gherkin
Given the world edit form is open in the edit dialog
And the Cancel control has focus
When the client activates Cancel
Then the edit dialog is closed
And Cancel sent no request
And focus is on a control inside the worlds panel
```

#### Scenario 29.4: Deleting a world keeps focus in the worlds panel

```gherkin
Given the Worlds tab shows two worlds
And the first world's Delete control has focus
When the client confirms the delete
Then the panel loads and that world's row is removed
And the surviving world's Edit control has focus
When the client confirms the delete of the last world
Then no world row remains
And focus is on a control inside the worlds panel
```

#### Scenario 29.5: An invalid world delete reports in the notice and keeps focus

```gherkin
Given the Worlds tab shows two worlds
And the first world's Delete control has focus
When the client confirms a delete the engine answers 400 because the world still has games
Then #notice shows `The World "Redmist Estate" was not deleted: World still has games.`
And both rows stay in place, as the same elements
And the Delete control keeps focus
```

#### Scenario 29.7: Updating a World saves Narrator Mode, Perspective and Tense together, and Cancel discards changes

```gherkin
Given the World edit form is open in the edit dialog for "test" in Novel mode (Third person, Past)
When the client changes Narrator Mode to "interactive_fiction", Perspective to "second", and Tense to "present"
And the client activates Cancel
Then the browser sent no request
And the edit dialog is closed
When the client opens the World edit form for "test" again
Then the Narrator Mode, Perspective and Tense selects still show "novel", "third", and "past"
When the client changes Narrator Mode to "interactive_fiction", Perspective to "second", and Tense to "present"
And the client presses "Update World"
Then the browser POSTs /worlds/test with narrator_mode="interactive_fiction", narrative_perspective="second", and narrative_tense="present"
And the edit dialog is closed
When the page reloads and the client opens the World edit form for "test"
Then the Narrator Mode, Perspective and Tense selects show "interactive_fiction", "second", and "present"
```
