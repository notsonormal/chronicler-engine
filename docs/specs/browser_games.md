# Feature Spec: Browser Games

Endpoint: browser DOM.

## Scenarios

#### Scenario 27.3: Deleting a saved game keeps keyboard focus in the Games panel

```gherkin
Given the Games tab shows more than one saved game
And a saved game's Delete control has keyboard focus
When the client confirms the delete
Then that game's row is gone from the saved-games list
And the row that took its place holds keyboard focus on its first control, the Rename control
When the client deletes the last saved game and confirms
Then no saved-game row remains
And keyboard focus is inside the Games panel, or on the panel itself when no control is left in it
```

#### Scenario 27.4: An open Game settings dialog keeps its typed name and focus through three loads

```gherkin
Given the Games tab is open and the client opened the Game settings form of a saved Game with its Rename control, typed a name and kept focus in the Display name field
When the revision moves three times, and the page asks after each move
Then the Games panel loads once for each move
And the dialog is open, the Game settings form is the same element, and its Display name field is the same element, with the typed name and focus
```

#### Scenario 27.5: Rename selects the Display name, and a Save shows the new name in the Games panel

```gherkin
Given the Games tab is open
When the client presses the Rename control of a saved Game
Then the edit dialog shows the Game settings form of that Game, titled "Game settings"
And the Display name field has focus, and its whole text is selected
When the client types a new name, presses Save and the engine answers 200
Then the dialog is closed
And the Games panel loads exactly once
And the Game's row shows the new name
```

#### Scenario 27.6: The New Game dialog keeps the player's name, World and Persona through three loads

```gherkin
Given the Games tab is open
And the client opened the New Game form with the New Game control
And the client typed a Display name, and chose a World and a Persona other than the first ones
When the revision moves three times, and the page asks after each move
Then the Games panel loads once for each move
And the dialog is open, and the Display name field, the World select and the Persona select are the same elements, and show the typed name and the chosen options
```

#### Scenario 27.7: Cancelling the New Game dialog discards the choice

```gherkin
Given the Games tab is open
And the client opened the New Game form with the New Game control
And the client typed a Display name, and chose a World and a Persona other than the first ones
When the client cancels the dialog
Then the dialog is closed, and its body is empty
When the client opens the New Game form again
Then the Display name field is empty
And the World select and the Persona select show their first options
```

#### Scenario 27.8: Next and Previous move between the pages of saved Games

```gherkin
Given the engine holds 51 saved Games
And the client opened the Games tab
Then the Saved Games list shows 50 Games and the pager shows "Page 1 of 2"
And the Previous control is inert and the Next control is enabled
When the client presses Next
Then the Saved Games list shows one Game and the pager shows "Page 2 of 2"
And the Next control is inert and the Previous control is enabled
When the engine changes and the page loads the screen
Then the Saved Games list still shows page 2
When the client presses Previous
Then the Saved Games list shows 50 Games and the pager shows "Page 1 of 2"
```

#### Scenario 27.9: The page of saved Games survives a tab change and a reload

```gherkin
Given the engine holds 51 saved Games
And the client opened the Games tab and pressed Next, so the pager shows "Page 2 of 2"
When the client opens the Worlds tab
And the client opens the Games tab again
Then the Saved Games list shows 1 Game and the pager shows "Page 2 of 2"
When the client reloads the page
Then the Saved Games list shows 1 Game and the pager shows "Page 2 of 2"
```

#### Scenario 27.10: A click on Next during a load drops the old answer

```gherkin
Given the engine holds 51 saved Games
And the client opened the Games tab, which shows page 1
And a load of the screen is in flight
When the client presses Next, and the old answer arrives
Then the old answer is dropped
And the `games` part shows page 2
```

#### Scenario 27.11: Next on the last page keeps keyboard focus and does nothing

```gherkin
Given the engine holds 51 saved Games
And the client opened the Games tab and put keyboard focus on Next
When the client presses Enter on Next
Then the pager shows "Page 2 of 2"
And keyboard focus stays on the Next control
When the client presses Enter on Next again
Then the page asks for no screen load
And the pager shows "Page 2 of 2"
And keyboard focus stays on the Next control
```

#### Scenario 27.12: The Game settings dialog of the active Game shows its Game settings, and a Save writes each changed value

```gherkin
Given an active Game whose Display name, Narrator Mode, Perspective, Tense, presets, "Generate options after each narration" and Author's Note each differ from the defaults of its World
And a System, a Quantifier, an Impersonate and an Options preset that are neither the Game's presets nor the presets of either Narrator Mode, each allowing both Narrator Modes
When the client opens the Games tab and presses the Settings control of the active Game
Then the edit dialog shows the Game settings form, titled "Game settings"
And it shows the World and the Persona of the Game as text, with no World select and no Persona select
And the Display name field, the Narrator Mode, Perspective and Tense selects, the "Generate options after each narration" checkbox and the Author's Note field show the Game's values
And the "Advanced" section is closed, and its four preset selects show the Game's presets
When the client types another Display name, chooses the other Narrator Mode, another Perspective and another Tense, switches "Generate options after each narration", types another Author's Note of two lines, opens "Advanced" and chooses the four presets
And the client presses Save
Then the dialog is closed
And the header shows the new Display name
When the client presses the Settings control of the active Game again
Then it shows the new Display name, Narrator Mode, Perspective, Tense, "Generate options after each narration", Author's Note and the four chosen presets
```

#### Scenario 27.13: Start New Game makes the active Game with the typed name and the chosen Game settings

```gherkin
Given a System, a Quantifier, an Impersonate and an Options preset that are not the presets of either Narrator Mode, each allowing both Narrator Modes
When the client opens the Games tab and presses the New Game control
Then the edit dialog shows the New Game form, titled "New Game", with an empty Display name field and the World and Persona selects
When the client types a Display name, chooses a World and a Persona
And the client chooses a Narrator Mode, a Tense and a "Generate options after each narration" value that differ from the defaults of that World, and a Perspective that differs from the default Perspective of the chosen Narrator Mode, opens "Advanced" and chooses the four presets
And the client presses Start New Game
Then the dialog is closed
And the header shows the typed Display name
When the client opens the Games tab and presses the Settings control of the active Game
Then it shows the World and the Persona that the client chose
And it shows the chosen Narrator Mode, Perspective, Tense, "Generate options after each narration" and the four chosen presets
```

#### Scenario 27.14: A World change in the New Game dialog sets the defaults of the new World and keeps the typed Author's Note

```gherkin
Given the New Game form is open, and the first World and a second World differ in Narrator Mode, Perspective, Tense, "Generate options after each narration" and the presets of their Narrator Mode
And the Perspective of each World is not the default Perspective of its Narrator Mode
And the client typed a Display name and an Author's Note, chose the second Persona, and chose a Quantifier preset and an Options preset that are the default of neither World
When the client chooses the second World
Then the Narrator Mode, Perspective, Tense and "Generate options after each narration" fields show the defaults of the second World
And the System, Quantifier, Impersonate and Options selects show the presets of the second World's Narrator Mode
And the System, Quantifier, Impersonate and Options selects show only the presets that the second World's Narrator Mode allows
And the Display name field, the Author's Note field and the Persona select keep the typed name, the typed note and the chosen Persona
When the client chooses those two presets again, and then the first World
Then each Game settings field shows the defaults of the first World
And the Author's Note field keeps the typed note
```

#### Scenario 27.15: A Narrator Mode change in the Game settings dialog switches the Mode presets, limits their lists and sets the default Perspective

```gherkin
Given the Game settings form of a Game in Novel mode is open, with perspective "third", the default Perspective of Novel
And each Narrator Mode has its own System, Quantifier, Impersonate and Options presets
And the Game's System, Quantifier, Impersonate and Options presets are not the presets of either Narrator Mode, and its Tense is "present"
When the client chooses Interactive Fiction
Then the System, Quantifier, Impersonate and Options selects show the presets of Interactive Fiction
And each of those selects shows only the presets that Interactive Fiction allows
And the Perspective select shows "second", the default Perspective of Interactive Fiction
And the paragraph under the Narrator Mode select reads the Interactive Fiction sentence
And the Tense select keeps the Game's value
When the client chooses Novel again
Then the System, Quantifier, Impersonate and Options selects show the presets of Novel, and only the presets that Novel allows
And the Perspective select shows "third"
And the paragraph under the Narrator Mode select reads the Novel sentence
```

#### Scenario 27.16: The Game settings dialog sends no Save with an empty Display name

```gherkin
Given the Game settings form of a saved Game is open
When the client empties the Display name field and presses Save
Then the client sends no request
And the dialog is open with the Game settings form
```

#### Scenario 27.17: Start New Game with an empty Display name makes the active Game with the generated name

```gherkin
Given the New Game form is open with an empty Display name field
When the client presses Start New Game
Then the dialog is closed
And the header shows a Display name that differs from the Display name of the previous active Game
And that Display name is the name of the chosen World, a date and a number
When the client opens the Games tab and presses the Settings control of the active Game
Then the Display name field shows the same Display name
```

#### Scenario 27.23: A switch from the Games tab shows the chosen Game on the Game tab

```gherkin
Given an active Game and three saved Games
When the client opens the Games tab and presses Switch on the row of a saved Game that is not the first row
Then the Game tab is active
And the header shows the Display name of that Game, and the page shows that Game
```

#### Scenario 27.24: A Reset from the Games tab keeps the name and shows the Game tab

```gherkin
Given an active Game with the Display name "Keeps This Name"
And the Games tab is open
When the client presses the Reset control of the active Game and accepts the confirmation
Then the confirmation asked "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept."
And the Game tab is active, the page shows a new Game, and the header shows "Keeps This Name"
```

#### Scenario 27.25: Start New Game from the Games tab shows the new Game on the Game tab

```gherkin
Given the Games tab is open
When the client presses the New Game control, types "Tab Start" in the Display name field and presses Start New Game
Then the dialog is closed, the Game tab is active, and the header shows "Tab Start"
```

#### Scenario 27.26: A refused switch or an invalid New Game from the Games tab keeps the open tab

```gherkin
Given the Games tab is open
When the client presses the Switch control of a saved Game and the engine answers 409
Then the Games tab is still active, and #notice reports the refusal
When the client presses the New Game control, presses Start New Game and the engine answers 400
Then the edit dialog is open with the New Game form, and its error slot reports the rejection
And the Games tab is still active
```

#### Scenario 27.28: A Save of the Game settings says "Saved" on the row of that Game, and a refused Save does not

```gherkin
Given the Games tab is open, and the client opened the Game settings form of a saved Game with its Rename control
And that Game's row shows no "Saved"
When the client presses Save and the engine answers 200
Then the dialog is closed
And the row of that Game shows "Saved"
When the client opens the form again, presses Save and the engine answers 409
Then the dialog is open with the Game settings form
And the row of that Game shows no "Saved"
```

#### Scenario 27.29: The Narrator Mode select says what the narrator does in the chosen Mode

```gherkin
Given the New Game form is open, and its Narrator Mode select shows Novel
Then the paragraph under the Narrator Mode select reads "You write what your Persona does and says. The narrator plays the World and every Character."
When the client chooses Interactive Fiction
Then that paragraph reads "You type short Actions. The narrator turns them into what your Persona does and says."
When the client chooses Novel again, and then chooses a World whose Narrator Mode is Interactive Fiction
Then that paragraph reads the Interactive Fiction sentence, because the new World moves the Narrator Mode with it
```

#### Scenario 27.30: The description under the World and the Persona selects follows each select

```gherkin
Given the New Game form is open, and its World and Persona selects show their first options
Then the paragraph under the World select reads the description of that World
And the paragraph under the Persona select reads the description of that Persona
When the client chooses another World
Then the paragraph under the World select reads the description of the new World
When the client chooses another Persona
Then the paragraph under the Persona select reads the description of the new Persona
```

#### Scenario 27.31: A World change in the New Game dialog filters the Personas for that World and keeps a free Persona

```gherkin
Given the New Game form is open on World A, which has a World Persona, while World B has its own World Persona and a free Persona exists
Then the Persona select shows World A's Persona and the free Persona, and hides World B's Persona
When the client chooses World B
Then the Persona select stays the same element, hides World A's Persona, shows World B's Persona and the free Persona, selects World B's Persona, and updates the Persona description
When the client chooses the free Persona and then chooses World A again
Then the Persona select keeps the free Persona selected
```

#### Scenario 27.32: Switching to a World with no Persona shows the empty state and disables Start New Game

```gherkin
Given the New Game form is open on World A, which has a World Persona, while World B has no World Persona and no free Persona exists
When the client chooses World B
Then the Persona select hides, the empty Persona message shows, and Start New Game is disabled
When the client chooses World A again
Then the Persona select shows with World A's Persona selected, the empty Persona message hides, and Start New Game is enabled
```
