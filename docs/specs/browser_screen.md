# Feature Spec: Browser Screen

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: A change loads the visible screen with one request

```gherkin
Given the dashboard is loaded on the Game tab, and the page is quiet: it shows the stamp of the engine, and no ask or load is in flight
When the revision moves, and the page asks
Then one GET /screen names the header, the failure banner and the parts of the Game tab
And each of those parts loads once
And no part of another section loads
```

#### Scenario 2: An unchanged answer loads nothing

```gherkin
Given the dashboard is loaded and the page is quiet
When the page asks and the revision did not move
Then no GET /screen is sent
```

#### Scenario 3: A new server id loads the screen

```gherkin
Given the dashboard is loaded and the page is quiet
When the answer carries a different server id and the page asks
Then the visible screen loads once
And the stamp of the page names the new server
```

#### Scenario 4: Switching this tab's Game loads the new Game, updates the address, and names it

```gherkin
Given the dashboard is loaded and the page is quiet, and the screen names Game 1
When this tab switches to Game 2 (or creates or resets into Game 2) and the page asks
Then the visible screen loads once with game=2
And the page shows Game 2
And the page address holds ?game=2
```

#### Scenario 5: A network error shows the Unreachable banner, and any answer clears it

```gherkin
Given the dashboard is loaded and the page is quiet
When the engine stops and the page asks
Then the failure banner is visible with the role alert, and says that the engine is unreachable
When the engine answers again and the page asks
Then the failure banner is hidden
```

#### Scenario 6: A non-2xx answer of the ask shows in the screen error, and a good ask clears it

```gherkin
Given the dashboard is loaded and the page is quiet
When GET /changes answers 500 and the page asks
Then the notice shows "GET /changes answered 500"
And the failure banner is hidden, because the engine answered
When GET /changes answers again and the page asks
Then the notice is hidden
```

#### Scenario 7: A hidden page does not ask

```gherkin
Given the dashboard is loaded and the browser reports the page hidden
When the timer of the page ticks several times
Then the page does not send GET /changes
When the browser reports the page visible
Then the page asks on its next tick
```

#### Scenario 8: A page that becomes visible asks at once

```gherkin
Given the dashboard is loaded, the browser reports the page hidden, and the revision moved
When the browser reports the page visible
Then the page sends GET /changes without waiting for the timer
And the visible screen loads once
```

#### Scenario 9: A load skips the entry in edit and shows the rest of the log

```gherkin
Given an edit is open in the story log with typed text, and the textarea has focus
And the log has a new narration entry
When the revision moves three times, and the page asks after each move
Then the story log loads once for each move
And the textarea is the same element, with the typed text and focus
And the new narration entry shows in the log
When the edit ends
Then the textarea is gone
```

#### Scenario 10: A load that was in flight when an edit began skips the entry in edit

```gherkin
Given a load of the screen is in flight, and its answer holds a new narration entry for the story log
When an edit opens in the story log before the answer arrives
And the answer arrives
Then the answer is written around the entry in edit
And the textarea is the same element, with its text and focus
```

#### Scenario 11: Focus moves to a surviving row when a load removes the focused node

```gherkin
Given the focus is on a control in the newest entry of the story log
When a load of the story log no longer holds that entry
Then the focus is on a control in the entry that is now the newest
```

#### Scenario 12: A load keeps the engaged state of each part

```gherkin
Given each part of the screen, with its section open
And every interactive control of the part is in its engaged state:
  an open edit with typed text and focus, a focused Option, an open Details disclosure, a text selection,
  a focused Open control of an LLM message, an open error Details popover in the failure banner,
  the chosen Settings sub-tab, each with typed text and focus where it has any
When the revision moves twice, and the page asks after each move
Then the part loads once for each move
And each node, value, open state, selection and focus of the engaged state is as it was
```

#### Scenario 13: At page start the screen of the Game tab loads exactly once

```gherkin
Given the dashboard shell is served and the revision does not move
When the page starts
Then the page asks once without waiting for the timer
And one GET /screen names the header, the failure banner and the parts of the Game tab
And each part of another section holds no content
And the page address names the Game that the load showed
```

#### Scenario 14: A request asks at once when it ends

```gherkin
Given the dashboard is loaded, the page is quiet, and the timer of the page does not run
When a request of the page ends, for example the one of the Stop control
Then the page sends GET /changes at once
And the screen loads and shows what the request changed

When the Delete control of the story log ends
Then the page sends GET /changes at once
And the story log no longer shows the deleted entry

When a request ends that wrote nothing, for example a Retrigger that fails
Then the page sends GET /changes at once
And the screen loads once
```

#### Scenario 15: A tab change empties the closing tab and loads the opening tab once

```gherkin
Given the dashboard is loaded on the Game tab and the page is quiet
When the client opens the Games tab
Then GET /screen names the header, the failure banner and the Games tab, and the Games tab loads exactly once
And each part of the Game tab holds no content
When the revision moves while the Games tab is open
Then no part of the Game tab loads
When the client opens the Game tab
Then the story log loads exactly once
And the Games tab holds no content
```

#### Scenario 16: An error or refusal keeps the dialog open with its unsaved text

```gherkin
Given the Game settings form is open in the edit dialog with a changed name, Mode, and presets
When the client presses Save and the engine answers 500 or refuses with 409
Then the notice shows the summary and the status line of the dialog repeats it
And the dialog stays open with the same form, focus, typed name, Mode, Perspective, and presets
Given the Preset Add form with an inline slot is open in the edit dialog with typed text
When the client submits the form and the engine answers 400
Then the dialog stays open with the same form and typed text
And the form's slot shows the inline error while the notice and the status line of the dialog stay empty
```

#### Scenario 17: A control that saves on change goes back to its rendered value when the save fails

```gherkin
Given the Quantifier role select of the Settings tab shows the stored connection
When the client changes it to another connection, and the engine answers 500
Then the select shows the stored connection again
And the notice shows "The Quantifier was not changed."
```

#### Scenario 18: A load keeps the notice of a request

```gherkin
Given the Settings tab is open
And a failed request shows its report in the notice
When the revision moves, and the page asks
Then the Settings tab loads
And the notice still shows the same report
When the client sends the next request
Then the notice is hidden
```

#### Scenario 19: A preset form in the dialog survives a Prompt Presets load, and Cancel sends no request

```gherkin
Given the Prompt Presets tab is open
And the edit form of a preset is open in the edit dialog, with a changed name and focus in the name field
When the revision moves, and the page asks
Then the Prompt Presets tab loads exactly once
And the form is the same element, with its changed name and focus
When the client cancels the dialog
Then Cancel sent no request
```

#### Scenario 20: A load skips a select whose request is in flight

```gherkin
Given the Settings tab is open
And the client chose another connection in the Quantifier role select, and the request of the save is in flight
And the engine still renders the old connection
When the revision moves, and the Settings tab loads
Then the Quantifier role select still shows the client's choice
And its request is still in flight
And the stamp of the page is the stamp of the engine
```

#### Scenario 21: After the save, the next load sets the select to the server value

```gherkin
Given the client chose another connection in the Quantifier role select, and the request of the save is in flight
And the engine answers the save but keeps the connection that it had
When the request ends and the revision moves
Then the Settings tab loads
And the Quantifier role select shows no request in flight
And it shows the connection that the engine renders, not the client's choice
```

#### Scenario 22: No part of any tab holds an unsaved-text control

```gherkin
Given the dashboard is loaded
When the client opens each tab in turn
Then no part of the tab holds a form that waits for a Save
And a control that saves on change is not such a form
```

#### Scenario 23: A load that skipped a control in flight records the stamp, and the end of the request loads again

```gherkin
Given the Settings tab is open
And the client chose another connection in the Quantifier role select
And the engine committed the save, and kept the connection that it had, but its answer has not come yet
When the screen loads
Then the Quantifier role select still shows the client's choice
And the stamp of the page is the stamp of the engine
When the answer of the save comes
Then the screen loads again
And the Quantifier role select shows the connection that the engine renders
And the stamp of the page is the stamp of the engine
```

#### Scenario 24: A tab change during a load drops the old answer

```gherkin
Given a load of the Game tab is in flight
When the client opens the Games tab, and the old answer arrives
Then the old answer is dropped, and the parts of the Game tab hold no content
And the visible tab loads, and the Games tab shows its content
```

#### Scenario 25: Leaving the Game tab discards the story-log edit and its lock

```gherkin
Given an edit is open in the story log, and the Edit buttons of the other entries are locked
When the client opens another tab and returns to the Game tab
Then the edit is gone
And the story log is not locked
And a new edit opens
```

#### Scenario 26: After a load, each control sends only the request that it names now

```gherkin
Given the header holds a button that posts to "/old" and a button that posts to "/dropped"
When a screen load answers the first button posting to "/changed", the second with no request, and a new button that posts to "/added"
Then the first button posts to "/changed"
And the second button sends no request
And the new button posts to "/added"
```

#### Scenario 27: Writing new markup keeps a kept view state and the entry in edit

```gherkin
Given an element added to the page holds a child with a view state marked to be kept, and a story-log entry in edit
When new markup is written over them the way a screen load writes a part
Then the kept state keeps its value
And the entry in edit keeps its unsaved text
```

#### Scenario 28: Writing new markup skips a button whose request is in flight

```gherkin
Given a button added to the page sends a request that has not ended
When new markup with a new text is written over the button the way a screen load writes a part
Then the button keeps its text
When the request has ended and the markup is written again
Then the button shows the new text
```

#### Scenario 29: The dialog says Saving until the screen shows the save

```gherkin
Given the Game settings form of a saved Game is open in the edit dialog
And a screen load is held
When the client presses Save and the engine accepts the save
Then the dialog says "Saving…" and stays open
When the screen loads and shows the save
Then the dialog closes and the Games tab shows the new name
```

#### Scenario 30: The action input clears when the screen shows the send, and only if it still holds the sent text

```gherkin
Given a screen load is held
When the client sends a command and the engine takes it
Then the Action input keeps its text
When the client types more text and the screen then shows the send
Then the Action input keeps the new text
When the client sends a command, leaves the input unchanged, and the screen shows the send
Then the Action input is empty
```

#### Scenario 31: A reload restores the active tab and the Settings sub-tab

```gherkin
Given the client opened the Settings tab and chose the Text Check sub-tab
When the page reloads
Then the Settings tab is the active tab, and the Text Check sub-tab is the chosen one
When the client opens the Game tab and then the Settings tab again
Then the Text Check sub-tab is the chosen one, although the Settings tab held no content while it was closed
```

#### Scenario 32: A save that the screen shows late does not close another dialog

```gherkin
Given the Game settings form is open in the edit dialog, and a screen load is held
When the client presses Save, and the dialog says "Saving…"
And the client presses Escape, opens the New Game form, and chooses a World and a Persona
And the held load ends, and the screen shows the save
Then the New Game dialog is still open, with its form and its choice
```

#### Scenario 33: A second Save while the dialog says Saving sends no request

```gherkin
Given the Game settings form is open in the edit dialog, and a screen load is held
When the client presses Save, and the dialog says "Saving…"
And the client submits the form again, by the Save control and by the keyboard
Then the engine received the save once
When the held load ends
Then the dialog closes
```

#### Scenario 34: Each move of the revision loads the screen once while a request of a part runs

```gherkin
Given the Settings tab is open
And the client pressed Test for a saved connection, and the request has not ended
When the revision moves, and the page asks
Then the screen loads once, and the Test control keeps its state
When the revision moves twice more, and the page asks after each move
Then the screen loads once after each move
When the request ends
Then the screen loads once more, and the stamp of the page is the stamp of the engine
```

#### Scenario 35: A wait for a stamp of another server ends only at a load that started after the wait

```gherkin
Given a screen load is in flight and the page shows a stamp of server A
And a request answer carries a stamp of server B
When the page starts to wait for the stamp of server B, and the load that was in flight ends and shows server A
Then the wait is not over
When the engine answers as server B and the screen loads
Then the wait is over
```

#### Scenario 36: An answer that the page cannot read or show gives the screen error

```gherkin
Given the dashboard is loaded and the page is quiet
When the answer of GET /changes is not JSON, and the page asks
Then the notice names GET /changes
When the answer of GET /changes is good again, and the page asks
Then the notice is empty
When a screen load cannot be written into the page, and the page asks
Then the notice names GET /screen
When a screen load can be written again, and the page asks
Then the notice is empty
```

#### Scenario 37: A restart of the engine before the load of a save closes the dialog

```gherkin
Given the Game settings form is open in the edit dialog, and a screen load is held
When the client presses Save, and the dialog says "Saving…"
And the engine restarts with another server id, and the held load ends
Then the stamp of the page names the new server
And the dialog closes
```

#### Scenario 38: A save followed by a failed screen load keeps the dialog at Saving until the next good load

```gherkin
Given the Game settings form is open in the edit dialog, and a screen load is held
When the client presses Save, and the held load answers with a failure
Then the notice names GET /screen
And the dialog says "Saving…" and names the failure, and stays open
When the next load is good
Then the dialog closes, and the notice is empty
```

#### Scenario 39: A screen failure that lasts keeps its open Details and its node

```gherkin
Given the dashboard is loaded and the page is quiet
When each load of the screen fails with the same answer
And the notice shows the failure and the client opens its Details
And the page makes more loads that fail with the same answer
Then the Details of the notice stays open
And the disclosure in the notice is the one that showed before
And every part keeps its content
```

#### Scenario 40: An ask that gets no answer shows the Unreachable banner, and the next answer clears it

```gherkin
Given the dashboard is loaded and the page is quiet
When GET /changes gets no answer and the page asks
Then 9 s later no failure banner shows
And 10 s after the request started, the failure banner shows, with the role alert
When GET /changes answers again and the page asks
Then the failure banner is hidden
```

#### Scenario 41: A load that gets no answer shows the Unreachable banner, and the next answer loads the screen

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened
When the revision moves and GET /screen gets no answer
Then the failure banner shows once the time limit has passed
When GET /screen answers again and the page asks
Then the failure banner is hidden
And the page shows the stamp of the engine
```

#### Scenario 42: A load that keeps arriving loads the screen with no banner

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened
When the revision moves and GET /screen sends its answer in pieces, each gap shorter than the time limit and the whole answer longer
Then the page shows the stamp of the engine
And the failure banner is hidden
```

#### Scenario 43: A load that stops part way shows the Unreachable banner

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened
When the revision moves and GET /screen sends the start of its answer and then nothing
Then the failure banner shows once the time limit has passed
And every part keeps its content
```

#### Scenario 44: A dialog Save that fails after Escape releases its hold and reports in the notice

```gherkin
Given the Game settings form of a saved Game is open in the edit dialog, and its save request is held
When the client presses Save and then presses Escape before the save answers
Then the edit dialog closes and empties its body
When the held save answers 500
Then the notice shows "The Game settings were not saved."
And the page loads the screen on the next revision check
```

#### Scenario 45: Two tabs play two Games side by side with overlapping Jobs

```gherkin
Given two Games G1 and G2 with distinct stories and a narrator that holds overlapping calls
When Tab 1 opens G1 and Tab 2 opens /?game={G2}
And Tab 1 sends an Action in G1 while Tab 2 sends a different Action in G2 before Tab 1 finishes
Then Tab 1's story log shows only G1's pending row and G1's Narration
And Tab 2's story log shows only G2's pending row and G2's Narration
And reloading both tabs keeps Tab 1 on G1 and Tab 2 on G2
```

#### Scenario 46: One Game open in two tabs stays in sync and guards against concurrent sends

```gherkin
Given Game G1 open in both Tab 1 and Tab 2
When Tab 1 sends an Action whose narrator call is held
Then Tab 2 shows the pending row and busy status on its next poll
And a send from Tab 2 while G1 holds Send is refused with 409 "The Game is busy"
When the narrator answers
Then both Tab 1 and Tab 2 show the new Narration
```

#### Scenario 47: Deleting or resetting a Game in one tab updates another tab showing it, and a gone URL shows Game not found

```gherkin
Given Game G1 open in Tab 1 and Game G2 open in Tab 2
When Tab 2 deletes G1
Then Tab 1's next screen load clears G1's story log, shows "Game not found" in the header, and reports that the Game is gone
And Tab 1 can still switch to G2 from the Games tab

Given Game G2 open in both Tab 1 and Tab 2
When Tab 2 resets G2
Then Tab 1's next screen load clears G2's story log, shows "Game not found" in the header, and reports that the old G2 id is gone

When a tab opens /?game=999999 (a Game that does not exist)
Then the header shows "Game not found", the story log is empty, and the Games tab lists existing Games
```

#### Scenario 48: Settings and Worlds stay shared across tabs

```gherkin
Given Tab 1 showing Game G1 and Tab 2 showing Game G2
When Tab 1 updates a Settings value (such as Text Check mode) or edits a World
Then Tab 2 sees the updated Settings and World on its tab load
```

#### Scenario 49: A change outside the story leaves the story log alone

```gherkin
Given the dashboard is loaded on the Game tab and the page is quiet
When a change outside the story moves the revision (such as a Text Check Settings write) and the page asks
Then GET /screen names the story that the page holds, by its story token
And the answer marks the story log as unchanged
And the story log is not written again
And the page takes the new stamp, and the changed parts show
```

#### Scenario 50: Ending an inline edit reloads the story log, so the entry is restored

```gherkin
Given an inline edit is open in the story log
And a change outside the story left the story log as it was
When the player cancels the edit
Then the next GET /screen names no story token
And the story log reloads from the engine with the entry restored
```

#### Scenario 51: Leaving the Game tab or switching Games reloads the story log

```gherkin
Given the dashboard is loaded on the Game tab and the page holds a story token
When the player opens another tab and returns to the Game tab
Then the first GET /screen back on the Game tab names no story token and reloads the story log
When the player switches to a second Game
Then the next GET /screen drops the earlier story token and shows the story log of the second Game
```

#### Scenario 52: An old answer does not bring back the Game that this tab left

```gherkin
Given the page was reloaded on the Games tab of Game 1, and a load of the screen is in flight
When this tab switches to Game 2, opens the Games tab again, and the old answer arrives
Then the old answer is dropped
And the Games tab shows Game 2 as the active Game
```

#### Scenario 53: An old answer does not undo a choice in the Game filter

```gherkin
Given the LLM Messages tab shows the attempts of Game 1, and a load of the screen is in flight
When the client chooses Game 2, which has no attempts, in the Game dropdown, and the old answer arrives
Then the old answer is dropped
And the panel shows no attempt
```
