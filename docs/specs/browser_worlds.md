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
Given the editor of a World is open
When the client selects a Character
And the client clicks a Trigger link in that Character's preview
And the client collapses the World's node
And the revision moves and the screen loads
And the client switches to the Games tab and back to the Worlds tab
And the client reloads the page
Then the selected Trigger stays selected in the tree and preview pane
And the collapsed World stays collapsed
```

#### Scenario 3: A selection click during a screen load drops the stale answer

```gherkin
Given the editor of a World is open and quiet
And a load of the Worlds part is held in flight for the initial selection
When the client clicks Characters in the tree while the load is in flight
And the held load answer arrives
Then the preview pane shows the Characters and not the stale selection
```

#### Scenario 4: A World made with the Quick setup opens its editor, plays a Game and can be deleted

```gherkin
Given the list of Worlds is open
When the client activates Create New World, fills the Quick setup, and the screen loads
Then what was typed stays
When the client double-clicks "Create World"
Then the browser POSTs /quick-setup once and the editor of the new World opens
When the client goes back
Then the list of Worlds shows and holds the new World once
When the client opens the page of the new World, activates New Game, and creates the Game
Then the story starts with the opening text
When the client sends an Input
Then the Narration arrives
When the client returns to the Worlds tab, activates Delete, and confirms
Then the notice says that the World has 1 Game
```

#### Scenario 5: Exporting a World downloads a World file and importing adds it and imports a copy on collision

```gherkin
Given the page of a World is open
When the client activates Export
Then the browser downloads a ".zip" World file
When the client activates Import World, chooses the downloaded World file, and submits
Then the edit dialog closes and the page of the imported copy opens with a clear copy name
```

#### Scenario 6: Importing an invalid World file shows an inline error and leaves the list unchanged

```gherkin
Given the list of Worlds is open
When the client activates Import World, chooses a non-zip file, and submits
Then the edit dialog stays open and shows an inline error message
And the list of Worlds stays unchanged
```

#### Scenario 7: The page of a World shows spoilers on request, and Back and a reload keep the screen

```gherkin
Given the page of "The PK Girl" is open
Then it does not name Katryn
When the client activates "Show spoilers"
Then the page names Katryn
When the client activates "Hide spoilers"
Then it does not name Katryn
When the client activates Edit World
Then the address names the editor of the World and the editor shows
When the client goes back
Then the page of the World shows
When the client reloads
Then the page of the World shows
When the client goes back again
Then the list of Worlds shows
```
