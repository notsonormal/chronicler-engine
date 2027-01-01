# Feature Spec: Browser Worlds

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Updating a World saves Narrator Mode, Perspective and Tense together, and Cancel discards changes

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

#### Scenario 2: The tree selection and open nodes survive a screen load, a tab change and a reload

```gherkin
Given the Worlds tab is open with two Worlds and Free Personas
When the client collapses the first World, expands the second World, and selects a Character in the second World
And the client clicks a Trigger link in that Character's preview
And the revision moves and the screen loads
And the client switches to the Games tab and back to the Worlds tab
And the client reloads the page
Then the selected Trigger stays selected in the tree and preview pane
And the collapsed first World stays collapsed while the expanded second World stays open
```

#### Scenario 3: A selection click during a screen load drops the stale answer

```gherkin
Given the Worlds tab is open and quiet
And a load of the Worlds part is held in flight for the initial selection
When the client clicks Free Personas in the tree while the load is in flight
And the held load answer arrives
Then the preview pane shows Free Personas and not the stale selection
```

#### Scenario 4: Creating, editing and deleting a World from the tree updates the tree and preview

```gherkin
Given the Worlds tab is open
When the client activates Create New World and submits a new World
Then the new World appears in the tree
When the client selects the new World and activates Edit World in the preview pane header
And the client saves a changed description
Then the preview pane shows the updated description
When the client deletes the new World from the preview pane header and confirms
Then the deleted World leaves the tree and the preview falls back to the remaining World
```

#### Scenario 5: Exporting a World downloads a World file and importing adds it and imports a copy on collision

```gherkin
Given the Worlds tab is open with a World
When the client activates Export in the World preview pane header
Then the browser downloads a ".zip" World file
When the client activates Import World, chooses the downloaded World file, and submits
Then the edit dialog closes and the imported copy appears in the tree with a clear copy name and is selected in the preview pane
```

#### Scenario 6: Importing an invalid World file shows an inline error and leaves the tree unchanged

```gherkin
Given the Worlds tab is open
When the client activates Import World, chooses a non-zip file, and submits
Then the edit dialog stays open and shows an inline error message
And the Worlds tree stays unchanged
```

#### Scenario 7: The World form System preset select saves a choice and hides presets the chosen Mode does not allow

```gherkin
Given a World in Interactive Fiction mode with system_preset "system_if_plain"
When the client opens the World edit form
Then the System preset select has "system_if_plain" selected and offers "Mode default" with value ""
And the System preset select lists "Mode default" first
And the Novel-only preset is hidden while the Interactive Fiction presets are visible
And the form shows the hint "New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset."
And the form shows one System preset select after the Tense select, not two
When the client chooses Novel in the Narrator Mode select
Then the System preset select shows the Interactive Fiction-only presets hidden instead: "Mode default" and the Novel-only System preset are visible and the Interactive Fiction-only presets are hidden
When the client chooses "Mode default" then the Novel-only System preset and saves the World
Then the edit dialog closes
When the page reloads and the client opens the World edit form again
Then the Narrator Mode select shows "novel" and the System preset select shows the Novel-only System preset
```
