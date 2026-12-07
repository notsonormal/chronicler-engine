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

#### Scenario 27.4: An open Game settings dialog keeps its typed name and focus through a load of each kind the Games panel lists

```gherkin
Given the Games tab is open and the client opened the Game settings form of a saved Game with its Rename control, typed a name and kept focus in the Display name field
When the number of `games` moves, and the page asks
And the number of `worlds` moves, and the page asks
And the number of `presets` moves, and the page asks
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

#### Scenario 27.6: The New Game dialog keeps the player's name, World and Persona through a load

```gherkin
Given the Games tab is open
And the client opened the New Game form with the New Game control
And the client typed a Display name, and chose a World and a Persona other than the first ones
When the number of `games` moves, and the page asks
And the number of `worlds` moves, and the page asks
And the number of `presets` moves, and the page asks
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
Given an active Game whose Display name, Narrator Mode, Perspective, Tense, presets and "Generate options after each narration" each differ from the defaults of its World
And a System, a Quantifier, an Impersonate and an Options preset that are neither the Game's presets nor the presets of either Narrator Mode, each allowing both Narrator Modes
When the client opens the Games tab and presses the Settings control of the active Game
Then the edit dialog shows the Game settings form, titled "Game settings"
And it shows the World and the Persona of the Game as text, with no World select and no Persona select
And the Display name field, the Narrator Mode, Perspective and Tense selects and the "Generate options after each narration" checkbox show the Game's values
And the "Advanced" section is closed, and its four preset selects show the Game's presets
When the client types another Display name, chooses the other Narrator Mode, another Perspective and another Tense, switches "Generate options after each narration", opens "Advanced" and chooses the four presets
And the client presses Save
Then the dialog is closed
And the header shows the new Display name
When the client presses the Settings control of the active Game again
Then it shows the new Display name, Narrator Mode, Perspective, Tense, "Generate options after each narration" and the four chosen presets
```

#### Scenario 27.13: Start New Game makes the active Game with the typed name and the chosen Game settings

```gherkin
Given a System, a Quantifier, an Impersonate and an Options preset that are not the presets of either Narrator Mode, each allowing both Narrator Modes
When the client opens the Games tab and presses the New Game control
Then the edit dialog shows the New Game form, titled "New Game", with an empty Display name field and the World and Persona selects
When the client types a Display name, chooses a World and a Persona
And the client chooses a Narrator Mode, a Perspective, a Tense and a "Generate options after each narration" value that differ from the defaults of that World, opens "Advanced" and chooses the four presets
And the client presses Start New Game
Then the dialog is closed
And the header shows the typed Display name
When the client opens the Games tab and presses the Settings control of the active Game
Then it shows the World and the Persona that the client chose
And it shows the chosen Narrator Mode, Perspective, Tense, "Generate options after each narration" and the four chosen presets
```

#### Scenario 27.14: A World change in the New Game dialog sets the Game settings to the defaults of the new World

```gherkin
Given the New Game form is open, and the first World and a second World differ in Narrator Mode, Perspective, Tense, "Generate options after each narration" and the presets of their Narrator Mode
And the Perspective of each World is not the default Perspective of its Narrator Mode
And the client typed a Display name, chose the second Persona, and chose a Quantifier preset and an Options preset that are the default of neither World
When the client chooses the second World
Then the Narrator Mode, Perspective, Tense and "Generate options after each narration" fields show the defaults of the second World
And the System, Quantifier and Impersonate selects show the presets of the second World's Narrator Mode, and the Options select shows the active Options preset
And the System, Quantifier and Impersonate selects show only the presets that the second World's Narrator Mode allows
And the Display name field and the Persona select keep the typed name and the chosen Persona
When the client chooses those two presets again, and then the first World
Then each Game settings field shows the defaults of the first World
```

#### Scenario 27.15: A Narrator Mode change in the Game settings dialog switches the Mode presets, limits their lists and sets the default Perspective

```gherkin
Given the Game settings form of a Game in Novel mode is open, with perspective "third", the default Perspective of Novel
And each Narrator Mode has its own System, Quantifier and Impersonate presets
And the Game's System, Quantifier, Impersonate and Options presets are not the presets of either Narrator Mode, and its Tense is "present"
When the client chooses Interactive Fiction
Then the System, Quantifier and Impersonate selects show the presets of Interactive Fiction
And each of those selects shows only the presets that Interactive Fiction allows
And the Perspective select shows "second", the default Perspective of Interactive Fiction
And the Options select and the Tense select keep the Game's values
When the client chooses Novel again
Then the System, Quantifier and Impersonate selects show the presets of Novel, and only the presets that Novel allows
And the Perspective select shows "third"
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

#### Scenario 27.18: The New Game dialog selects the World of the active Game

```gherkin
Given the active Game is a Game of a World that comes after another World by name
When the client opens the Games tab and presses the New Game control
Then the World select lists the World of the active Game first, and the other Worlds by name
And the World select shows the World of the active Game as chosen
```

#### Scenario 27.19: The Game menu opens from the Display name and works with the keyboard and the mouse

```gherkin
Given the Game tab is open, and the header shows the Game menu button `#game-menu-button`
When the client presses the Game menu button
Then the Game menu `#game-menu` shows, the button is expanded, and the Rename item has focus
When the client presses ArrowDown
Then the Game settings item has focus
When the client presses End
Then the Reset Game item has focus
When the client presses ArrowDown
Then the Rename item has focus
When the client presses ArrowUp
Then the Reset Game item has focus
When the client presses Home
Then the Rename item has focus
When the client presses Escape
Then the Game menu is hidden, the button is collapsed, and the button has focus
When the client presses ArrowDown on the button
Then the Game menu shows, and the Rename item has focus
When focus moves to the Game menu button while the Game menu shows, and the client presses Escape
Then the Game menu is hidden, the button is collapsed, and the button has focus
When the client presses ArrowDown on the button
Then the Game menu shows, and the Rename item has focus
When the client presses Tab
Then the Game menu is hidden, and focus is on the control after the Game menu button in Tab order
When the client presses the Game menu button, and then clicks the story log
Then the Game menu is hidden
```

#### Scenario 27.20: An open Game menu stays open through a screen load and keeps its focus

```gherkin
Given the client opened the Game menu and moved focus to the Game settings item
When the saved Games change, and the page loads the screen
Then the Switch Game section of the Game menu lists the new saved Games
And the Game menu shows, and the button is expanded
And the Game settings item is the same element, and it has focus
```

#### Scenario 27.21: Rename, Game settings and New Game in the Game menu open the edit dialog, and focus returns to the Game menu button

```gherkin
Given the active Game and the first saved Game have different Display names
When the client opens the Game menu and presses Rename
Then the Game menu is hidden
And the edit dialog shows the Game settings form, titled "Game settings", with the Display name of the active Game
And the Display name field has focus, and its whole text is selected
When the client cancels the dialog
Then the Game menu button has focus
When the client opens the Game menu and presses Game settings
Then the edit dialog shows the Game settings form with the Display name of the active Game, and the Display name field has focus with no text selected
When the client cancels the dialog
Then the Game menu button has focus
When the client opens the Game menu and presses New Game
Then the edit dialog shows the New Game form, titled "New Game"
When the client cancels the dialog
Then the Game menu button has focus
```

#### Scenario 27.22: "All saved Games…" in the Game menu opens the Games tab

```gherkin
Given the Game tab is open
When the client opens the Game menu and presses "All saved Games…"
Then the Game menu is hidden
And the Games tab is active, and the Games panel shows the saved Games
```

#### Scenario 27.23: A switch from the Games tab shows the chosen Game on the Game tab

```gherkin
Given an active Game and three saved Games
When the client opens the Games tab and presses Switch on the row of a saved Game that is not the first row
Then the Game tab is active
And the header shows the Display name of that Game, and the page shows that Game
```

#### Scenario 27.24: A Reset from the Game menu or the Games tab keeps the name and shows the Game tab

```gherkin
Given an active Game with the Display name "Keeps This Name"
And the Prompt Presets tab is open
When the client opens the Game menu, presses Reset Game and accepts the confirmation
Then the confirmation asked "Reset this Game? The story so far is deleted, and the story starts again from the opening. The Display name and the Game settings are kept."
And the Game tab is active, the page shows a new Game, and the header shows "Keeps This Name"
When the client opens the Games tab, presses the Reset control of the active Game and accepts the confirmation
Then the Game tab is active, the page shows a new Game, and the header shows "Keeps This Name"
```

#### Scenario 27.25: Start New Game from the Game menu or from the Games tab shows the new Game on the Game tab

```gherkin
Given the Worlds tab is open
When the client opens the Game menu and presses New Game
And the client types "Menu Start" in the Display name field and presses Start New Game
Then the dialog is closed, the Game tab is active, and the header shows "Menu Start"
When the client opens the Games tab, presses the New Game control, types "Tab Start" and presses Start New Game
Then the dialog is closed, the Game tab is active, and the header shows "Tab Start"
```

#### Scenario 27.26: A refused switch or an invalid New Game from the Game menu keeps the open tab

```gherkin
Given the Worlds tab is open
When the client presses a Switch item of the Game menu and the engine answers 409
Then the Worlds tab is still active, and #notice reports the refusal
When the client presses New Game in the Game menu, presses Start New Game and the engine answers 400
Then the edit dialog is open with the New Game form, and its error slot reports the rejection
And the Worlds tab is still active
```

#### Scenario 27.27: A switch from the Game menu shows the chosen Game on the Game tab

```gherkin
Given the Worlds tab is open
When the client opens the Game menu and presses the second Switch item
Then the Game menu is hidden
And the Game tab is active, and the page shows the Game of that item
```
