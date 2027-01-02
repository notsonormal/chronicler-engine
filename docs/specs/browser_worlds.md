# Feature Spec: Browser Worlds

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Narrator Mode, Perspective and Tense each save on their own, stay after a reload, and Undo takes one back

```gherkin
Given the World settings of "redmist_estate" are open
When the client changes Narrator Mode, then Perspective, then Tense
Then each change POSTs /worlds/redmist_estate/settings with only that field, and the head says that it is saved
When the page reloads
Then the three selects show the chosen values
When the client activates Undo
Then Tense shows its value from before and Perspective keeps the chosen one
```

#### Scenario 2: The selected part and an open group survive a screen load, a tab change and a reload

```gherkin
Given the editor of a World is open
When the client selects a Character
And the client clicks a Trigger link under "Connected to this"
And the client opens the group of the Objectives
And the revision moves and the screen loads
And the client switches to the Games tab and back to the Worlds tab
Then the Trigger stays selected and the group stays open
When the client reloads the page
Then the Trigger stays selected
When the client selects a Character far down a short list and reloads the page
Then the list shows the selected Character
When the client scrolls the list and the screen loads after a save
Then the list keeps its scroll position and its folds
```

#### Scenario 3: A selection click during a screen load drops the stale answer

```gherkin
Given the editor of a World is open and quiet
And a load of the Worlds part is held in flight for the World settings
When the address moves to a Character while the load is in flight
And the held load answer arrives
Then the page shows the Character and not the stale selection
```

#### Scenario 4: A World made with the Quick setup opens its editor, plays a Game and can be deleted

```gherkin
Given the list of Worlds is open
When the client activates Create New World, fills the Quick setup, and the screen loads
Then what was typed stays
When the client submits a Room name of spaces only
Then the focus is on the Room field, the refusal shows under it, and the other fields keep their text
When the client names the Room and double-clicks "Create World"
Then the browser POSTs /quick-setup once and the editor of the new World opens
And one line says that the World can be played, until the client dismisses it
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

#### Scenario 8: A refused save keeps what was typed and says why

```gherkin
Given the World settings are open
When the client leaves the Name as blanks
Then the field shows that a World name cannot be empty
When the screen loads
Then the field still holds what was typed, with the reason
```

#### Scenario 9: A part that another tab deleted gives a note and the World settings

```gherkin
Given a Character is open in the editor of a World
When another client deletes that Character and the screen loads
Then the head says that the part is no longer in this World
And the World settings show and the address names the editor of the World
```

#### Scenario 10: On a phone the list of parts opens from a button and closes when a part is chosen

```gherkin
Given the editor of a World is open on a screen 375 px wide
Then the list of parts is hidden
When the client activates "List of parts"
Then the list shows
When the client chooses a Character
Then the page of the Character shows and the list is hidden
When the client opens the list and chooses the part that shows already
Then the list is hidden
```

#### Scenario 11: Two fields are saved when the person leaves the page before they are sent

```gherkin
Given the World settings are open and the connection is slow
When the client changes Description and Writing style, and then chooses a part, goes Back or opens another tab
Then both fields are saved
```

#### Scenario 12: Undo waits for the saves before it

```gherkin
Given the connection is slow
When the client changes two fields and activates Undo at once
Then both are saved first, and Undo takes back the later one
```

#### Scenario 13: Three quick edits of a list are all saved

```gherkin
Given a Character is open and the connection is slow
When the client adds three key words one after another
Then the page shows all three
```

#### Scenario 14: A save that does not arrive after the person moved on gives its text back

```gherkin
Given the World settings are open
When the client changes Writing style, chooses another part, and the save does not arrive
Then a notice names the field and the part and says that it was not saved
When the client opens it from the notice
Then the field holds the typed text, with the reason
```

#### Scenario 15: A refused Default Room Image keeps its reason and can be chosen again

```gherkin
Given the World settings are open
When the client uploads a file that is no image
Then the slot says why
When the screen loads
Then the reason stays, and the same file can be chosen again
```

#### Scenario 16: Cancel drops what was typed in the Quick setup

```gherkin
Given a name is typed in the Quick setup
When the client cancels and opens the Quick setup again
Then the form is empty
```

#### Scenario 17: A delete says what was deleted, and the keyboard stays on a control

```gherkin
Given a Character is open in the editor of a World
When the client deletes it from its page
Then the head says that it is deleted and what else changed
And the focus stays on a control after the delete, and after Undo and Redo reach their last step
```

#### Scenario 18: Back skips the entries of a World that is gone, and Forward is not trapped

```gherkin
Given the client has opened a World, made another one, and deleted it
When the client goes Back once
Then the screen before the list shows
When the client goes Forward
Then the list of Worlds shows
```

#### Scenario 19: An older version of a World is read, restored, and the restore undone

```gherkin
Given the client changed the description of a World twice
When the client picks the first version in the list of versions
Then the World page shows that version and says that it is not the current World
When the client shows the spoilers
Then the page shows the secrets of that version
When the client restores the version and accepts the question
Then the editor shows the description of that version and says that it is restored
When the client presses Undo
Then the editor shows the description that was current before the restore
```

#### Scenario 20: The System preset of a World follows what its Narrator Mode allows

```gherkin
Given "the_pk_girl", an Interactive Fiction World with its own System preset
When the client opens the World settings
Then the System preset select shows that preset and offers Mode default and the Interactive Fiction presets
When the client chooses Novel as the Narrator Mode
Then the header says that System preset is now Mode default, and the select offers the Novel presets
When the client chooses a Novel preset and reloads the page
Then the select shows that preset
```

#### Scenario 21: A group that the person closed in the list stays closed over a reload

```gherkin
Given the World editor with a Character shown
When the client closes the group of the Characters and reloads the page
Then the group is still closed
```

#### Scenario 22: A text typed back while its save runs is the one that stays

```gherkin
Given a Character name whose save is answered late
When the client changes the name and, before the answer, types the old name again
Then the old name stays, also after a reload
```

#### Scenario 23: The browser's Back saves the field that the person is still in

```gherkin
Given a text typed in a field of a Character that the client did not leave
When the client presses the browser's Back
Then the text is saved
```

#### Scenario 24: What is typed while Undo runs is kept

```gherkin
Given an Undo that is answered late
When the client types in another field before the answer
Then the change is taken back and the typed text is still there
```

#### Scenario 25: A save that gets no answer is given up

```gherkin
Given a save that the engine never answers
When the client changes a second field
Then the first field says that it is not known whether it was saved, and the second is saved
```

#### Scenario 26: A part that is deleted while the person types gives the text to copy

```gherkin
Given a text typed in a field of a Character
When another tab deletes the Character before the text is saved
Then a notice names the Character and the field, and shows the text to copy, without a link to the part
```

#### Scenario 27: A failed upload after the person moved on names the image only

```gherkin
Given an image upload that does not arrive
When the client chooses another part before it fails
Then the notice names the image and the page, and no other text of the form
```

#### Scenario 28: Undo leaves what is typed elsewhere and what was not saved

```gherkin
Given a text in the Quick setup, and a field of another World whose save failed
When the client takes back a change of a World
Then both texts are still there
Given a field of this World whose save failed
When an Undo is refused, and a later Undo succeeds
Then the field keeps its text after each
```

#### Scenario 29: Undo that takes away what holds an unsaved text gives the text to copy

```gherkin
Given a field of a new Lore entry whose save failed
When the client takes the new entry back
Then a notice names the entry and the field, and shows the text to copy
```

#### Scenario 30: Undo waits its turn on every screen of the World

```gherkin
Given a changed World, and the screen "Check this World"
When the client takes the change back
Then the Undo is sent through the queue of the saves
```

#### Scenario 32: What is not a whole number is not saved

```gherkin
Given an Event with a number in its condition
When the client types "1e" in that field
Then the field says that it was not saved, and the Event keeps the number
```

#### Scenario 33: No control of the World editor keeps the look of the browser

```gherkin
Given a World with a part of each kind
When the client visits each screen of the editor and the Quick setup
Then no field, choice or button has the browser's own background
```

#### Scenario 34: The finding of a hidden Room leads to the list that shows it

```gherkin
Given a World with a hidden Room that nothing shows
When the client follows its finding in "Check this World"
Then the page of the Room has the focus on "Shown by Objectives"
```

#### Scenario 35: No typed text is lost, in any order of actions

```gherkin
Given typed texts in a World, with saves that are refused, held, unanswered, or answered without the answer arriving
When the client types, leaves fields, changes tabs and screens, takes back and makes again, and parts are deleted
Then each typed text is in the World, or in its field, or in the notice, unless an Undo or a delete took it away
```

#### Scenario 36: No screen of the editor makes the page taller than the window

```gherkin
Given a phone and The PK Girl
When the client visits each screen of the editor
Then the page does not scroll: only the screen inside it does
```
