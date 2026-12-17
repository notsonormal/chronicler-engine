# Feature Spec: Browser Worlds

Endpoint: browser DOM.

## Scenarios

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
