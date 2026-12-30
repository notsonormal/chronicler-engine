# Feature Spec: Browser Screen

Endpoint: browser DOM.

The dashboard shows one **screen**: the header, the failure banner and the visible tab. The screen is made of **parts**. A part is an element with a `data-part` attribute that names it. The shell names the parts of the header and the failure banner, and the parts of each tab:

| Section | Parts |
|---|---|
| none | `header`, `failure-banner` |
| Game | `story-log`, `visual-sidebar`, `rewrite-panel`, `options-dock`, `more-actions-control`, `send-control`, `autoplay-start-control`, `autoplay-controls`, `status-display` |
| Context | `context` |
| Story history | `story-history` |
| Settings | `settings` |
| Prompt Presets | `prompt-presets` |
| Worlds | `worlds` |
| Games | `games` |
| LLM Messages | `llm-messages` |

The page asks `GET /changes` (`docs/specs/changes.md`) while it is visible. The answer holds the `server` and the `revision` of the engine. The page reads its initial Game from `?game=<id>` in the address bar (or omits `game` on the first load to let the engine pick the stored initial Game, then updates the address bar to `?game=<id>`). It shows the **stamp** `<server>:<revision>` of its last good load in `<html data-revision>`, and the id of the Game that the load showed in `<html data-game>`.

When the stamp of the answer differs from the stamp of the page, the page sends one `GET /screen?parts=<names>` (`docs/specs/screen.md`), carrying `game=<id>` when the tab names a Game. It loads the header, the failure banner and the visible parts of the active tab. The `rewrite-panel` part is hidden while closed, so it is named only while open, with `rewrite_message`. A direct morph writes each part. The interval of the ask is `<html data-poll-ms>`. While an ask or a load is in flight, `<html>` has the attribute `data-screen-busy`.

A tab's parts exist only while the tab is open. A tab change empties each part of the tab that closes and loads the tab that opens. No part holds a dialog form. A form that waits for a Save is in the edit dialog, outside every part. Two drafts can be inside a part: the story-log entry in edit, and the text of a form in the story editor (`docs/specs/browser_story_editor.md`).

A load keeps what it does not change. It skips two kinds of element: a draft (`data-editing`), and a control whose request is in flight. After a load, a control sends only the request that it names now. When a load starts, it carries the tab's Game (`tabGame`), the tab that was visible, the requested Games page (`<html data-games-page>`, `docs/specs/browser_games.md`), and the requested Story history page (`<html data-history-page>`, `docs/specs/browser_story_history.md`). It also carries the Game filter of the LLM Messages panel (`<html data-llm-game>`, `docs/specs/browser_llm_messages.md`), the Worlds tree selection (`<html data-worlds-selection>`, `docs/specs/browser_worlds.md`), the first shown story-log Message id (`<html data-story-from>`, `docs/specs/browser_story_log.md`), and the Context mode (`<html data-context-mode>` when `sent`, `docs/specs/browser_context.md`). On the Context tab (`docs/specs/browser_context.md`), the chosen Context slice and open item disclosures stay preserved across screen loads within the same mode and Game, and reset when switching modes or Games. The load drops an answer that does not match what is visible now. The answer does not match after a change of the tab's Game, the tab, the Games page, the Story history page, the Game filter, the Worlds selection, the first shown story-log Message id, or the Context mode. It also does not match when a visible part was not in the load, such as a Rewrite panel that opened or moved to another Message.

A load that morphs an answer records the stamp of what it rendered. Fourteen events clear that stamp until the next load. Five are a completed non-read request, a tab close, a Games pager click, a Worlds tree selection click, and an LLM Messages Game filter change. Two are a Story history pager click and a Story history timeline jump. Three more are the end of a story-log edit, opening the Rewrite panel on a Message, and clicking Load earlier Messages. Two more are switching the Context mode (`Next prompt` or `Last prompt sent`) and a load clearing `context_mode` (or `history_page`) after the tab's Game changed. A load clearing an explicit LLM Messages Game filter or `story_from` after the tab's Game changed accounts for the other two.

A non-2xx answer of `GET /changes` or `GET /screen` shows in `#notice`, and every part keeps its content. Only a network error, or an engine that stays silent for the time limit (`<html data-ask-timeout-ms>`, 10 s), shows the Unreachable banner. The silence counts from the start of the request, and again from each piece of the answer that the page receives.

The scenarios start on the Game tab, with the page quiet. This means the stamp of the page equals the stamp of the engine, and no ask or load is in flight.

## Scenarios

#### Scenario 1: A change loads the visible screen with one request

```gherkin
Given the dashboard is loaded on the Game tab and the page is quiet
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
When the answer carries a different `server` and the page asks
Then the visible screen loads once
And the stamp of the page names the new server
```

#### Scenario 4: Switching this tab's Game loads the new Game, updates the address, and names it

```gherkin
Given the dashboard is loaded and the page is quiet, and the screen names Game 1
When this tab switches to Game 2 (or creates or resets into Game 2) and the page asks
Then the visible screen loads once with game=2
And `<html data-game>` is the id of Game 2
And the page address holds ?game=2
```

#### Scenario 5: A network error shows the Unreachable banner, and any answer clears it

```gherkin
Given the dashboard is loaded and the page is quiet
When the engine stops and the page asks
Then #failure-banner is visible with the role alert, and says that the engine is unreachable
When the engine answers again and the page asks
Then #failure-banner is hidden
```

#### Scenario 6: A non-2xx answer of the ask shows in the screen error, and a good ask clears it

```gherkin
Given the dashboard is loaded and the page is quiet
When GET /changes answers 500 and the page asks
Then #notice shows "GET /changes answered 500"
And #failure-banner is hidden, because the engine answered
When GET /changes answers again and the page asks
Then #notice is hidden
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
Given an edit is open in #story-log with typed text, and the textarea has focus
And the log has a new narration entry
When the revision moves three times, and the page asks after each move
Then #story-log loads once for each move
And the textarea is the same element, with the typed text and focus
And the new narration entry shows in the log
When the edit ends
Then the textarea is gone
```

#### Scenario 10: A load that was in flight when an edit began skips the entry in edit

```gherkin
Given a load of the screen is in flight, and its answer holds a new narration entry for #story-log
When an edit opens in #story-log before the answer arrives
And the answer arrives
Then the answer is morphed in around the entry in edit
And the textarea is the same element, with its text and focus
```

#### Scenario 11: Focus moves to a surviving row when a load removes the focused node

```gherkin
Given the focus is on a control in the newest .log-entry of #story-log
When a load of #story-log no longer holds that entry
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
```

#### Scenario 14: A request asks at once when it ends

```gherkin
Given the dashboard is loaded, the page is quiet, and the timer of the page does not run
When an htmx request ends, for example the Stop control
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
Then GET /screen names the header, the failure banner and the `games` part, and the `games` part loads exactly once
And each part of the Game tab holds no content
When the revision moves while the Games tab is open
Then no part of the Game tab loads
When the client opens the Game tab
Then the story log loads exactly once
And the `games` part holds no content
```

#### Scenario 16: An error or refusal keeps the dialog open with its draft

```gherkin
Given the Game settings form is open in the edit dialog with a changed name, Mode, and presets
When the client presses Save and the engine answers 500 or refuses with 409
Then #notice shows the summary and #edit-dialog-status repeats it
And the dialog stays open with the same form, focus, typed name, Mode, Perspective, and presets
Given the Preset Add form with an inline slot is open in the edit dialog with typed text
When the client submits the form and the engine answers 400
Then the dialog stays open with the same form and typed text
And the form's slot shows the inline error while #notice and #edit-dialog-status stay empty
```

#### Scenario 17: A control that saves on change goes back to its rendered value when the save fails

```gherkin
Given the Quantifier role select of the Settings tab shows the stored connection
When the client changes it to another connection, and the engine answers 500
Then the select shows the stored connection again
And #notice shows "The Quantifier was not changed."
```

#### Scenario 18: A load keeps the notice of a request

```gherkin
Given the `settings` part is open
And a failed request shows its report in #notice
When the revision moves, and the page asks
Then the `settings` part loads
And #notice still shows the same report
When the client sends the next request
Then #notice is hidden
```

#### Scenario 19: A preset form in the dialog survives a Prompt Presets load, and Cancel sends no request

```gherkin
Given the `prompt-presets` part is open
And the edit form of a preset is open in the edit dialog, with a changed name and focus in the name field
When the revision moves, and the page asks
Then the `prompt-presets` part loads exactly once
And the form is the same element, with its changed name and focus
When the client cancels the dialog
Then Cancel sent no request
```

#### Scenario 20: A load skips a select whose request is in flight

```gherkin
Given the `settings` part is open
And the client chose another connection in #role-select-quantifier, and the request of the save is in flight
And the engine still renders the old connection
When the revision moves, and the `settings` part loads
Then #role-select-quantifier still shows the client's choice
And its request is still in flight
And the stamp of the page is the stamp of the engine
```

#### Scenario 21: After the save, the next load sets the select to the server value

```gherkin
Given the client chose another connection in #role-select-quantifier, and the request of the save is in flight
And the engine answers the save but keeps the connection that it had
When the request ends and the revision moves
Then the `settings` part loads
And #role-select-quantifier no longer reports htmx-request
And #role-select-quantifier shows the connection that the engine renders, not the client's choice
```

#### Scenario 22: No part of any tab holds a draft control

```gherkin
Given the dashboard is loaded
When the client opens each tab in turn
Then no part of the tab holds a form that waits for a Save
And a control that saves on change is not such a form
```

#### Scenario 23: A load that skipped a control in flight records the stamp, and the end of the request loads again

```gherkin
Given the `settings` part is open
And the client chose another connection in #role-select-quantifier
And the engine committed the save, and kept the connection that it had, but its answer has not come yet
When the screen loads
Then #role-select-quantifier still shows the client's choice
And the stamp of the page is the stamp of the engine
When the answer of the save comes
Then the screen loads again
And #role-select-quantifier shows the connection that the engine renders
And the stamp of the page is the stamp of the engine
```

#### Scenario 24: A tab change during a load drops the old answer

```gherkin
Given a load of the Game tab is in flight
When the client opens the Games tab, and the old answer arrives
Then the old answer is dropped, and the parts of the Game tab hold no content
And the visible tab loads, and the `games` part shows its content
```

#### Scenario 25: Leaving the Game tab discards the story-log edit and its lock

```gherkin
Given an edit is open in #story-log, and the Edit buttons of the other entries are locked
When the client opens another tab and returns to the Game tab
Then the edit is gone
And #story-log is not locked
And a new edit opens
```

#### Scenario 26: After a load, each control sends only the request that it names now

```gherkin
Given the header part holds a button with hx-post="/old" and a button with hx-post="/dropped"
When a screen load answers the first button with hx-post="/changed", the second with no hx-post, and a new button with hx-post="/added"
Then the first button posts to "/changed"
And the second button sends no request
And the new button posts to "/added"
```

#### Scenario 27: A direct morph applies the keep rules

```gherkin
Given a container holds an element with data-keep naming data-view, and a story-log entry in edit
When the screen script morphs the answer of the server into it
Then the kept attribute keeps its value
And the entry in edit keeps its draft
```

#### Scenario 28: A direct morph skips a control in flight

```gherkin
Given a button of a container sends a request that has not ended
When the screen script morphs a new text into it
Then the button keeps its text
When the request has ended and the screen script morphs the text again
Then the button shows the new text
```

#### Scenario 29: The dialog says Saving until the screen shows the save

```gherkin
Given the Game settings form of a saved Game is open in the edit dialog
And a screen load is held
When the client presses Save and the engine accepts the save
Then the dialog says "Saving…" and stays open
When the screen loads and shows the save
Then the dialog closes and the Games part shows the new name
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
Then the Text Check sub-tab is the chosen one, although the `settings` part was empty while its tab was closed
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
Given the `settings` part is open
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
Then #notice names GET /changes
When the answer of GET /changes is good again, and the page asks
Then #notice is empty
When the morph of a screen load throws, and the page asks
Then #notice names GET /screen
When the morph works again, and the page asks
Then #notice is empty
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
Then #notice names GET /screen
And the dialog says "Saving…" and names the failure, and stays open
When the next load is good
Then the dialog closes, and #notice is empty
```

#### Scenario 39: A screen failure that lasts keeps its open Details and its node

```gherkin
Given the dashboard is loaded and the page is quiet
When each load of the screen fails with the same answer
And #notice shows the failure and the client opens its Details
And the page makes more loads that fail with the same answer
Then the Details of #notice stays open
And the disclosure node in #notice is the node that showed before
```

#### Scenario 40: An ask that gets no answer shows the Unreachable banner, and the next answer clears it

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the ask is shortened with `<html data-ask-timeout-ms>`
When GET /changes gets no answer and the page asks
Then #failure-banner shows, with the role alert, once the time limit has passed
When GET /changes answers again and the page asks
Then #failure-banner is hidden
```

#### Scenario 41: A load that gets no answer shows the Unreachable banner, and the next answer loads the screen

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened with `<html data-ask-timeout-ms>`
When the revision moves and GET /screen gets no answer
Then #failure-banner shows once the time limit has passed
When GET /screen answers again and the page asks
Then #failure-banner is hidden
And the page shows the stamp of the engine
```

#### Scenario 42: A load that keeps arriving loads the screen with no banner

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened with `<html data-ask-timeout-ms>`
When the revision moves and GET /screen sends its answer in pieces, each gap shorter than the time limit and the whole answer longer
Then the page shows the stamp of the engine
And #failure-banner is hidden
```

#### Scenario 43: A load that stops part way shows the Unreachable banner

```gherkin
Given the dashboard is loaded and the page is quiet
And the time limit of the load is shortened with `<html data-ask-timeout-ms>`
When the revision moves and GET /screen sends the start of its answer and then nothing
Then #failure-banner shows once the time limit has passed
And every part keeps its content
```

#### Scenario 44: A dialog Save that fails after Escape releases its hold and reports in the notice

```gherkin
Given the Game settings form of a saved Game is open in the edit dialog, and its save request is held
When the client presses Save and then presses Escape before the save answers
Then the edit dialog closes and empties its body
When the held save answers 500
Then #notice shows "The Game settings were not saved."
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

#### Scenario 49: Status-only updates skip morphing story-log when story_token matches

```gherkin
Given the dashboard is loaded on the Game tab and the page is quiet
When a non-story revision bump occurs (such as a Text Check Settings write) and the page asks
Then GET /screen carries story_token
And the server answers <template data-part="story-log" data-unchanged></template>
And #story-log is not morphed and screen:loaded does not include story-log
And X-Revision updates and changed parts still morph
```

#### Scenario 50: Ending an inline edit clears the cached story_token so the entry restores from server HTML

```gherkin
Given an inline edit is open in #story-log
And a non-story revision bump returned data-unchanged for story-log
When the player cancels the edit
Then the next GET /screen omits story_token
And #story-log reloads from server HTML with the entry restored
```

#### Scenario 51: Leaving the Game tab or switching Games clears the cached story_token

```gherkin
Given the dashboard is loaded on the Game tab with a cached story_token
When the player opens another tab and returns to the Game tab
Then the first GET /screen back on the Game tab omits story_token and reloads story-log
When the player switches to a second Game
Then GET /screen clears the prior story_token and renders the second Game's story-log
```
