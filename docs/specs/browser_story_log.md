# Feature Spec: Browser Story Log

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: Clicking the edit button activates edit mode

```gherkin
Given a story log with at least one .log-entry rendered
When the client clicks .edit-btn
Then #edit-textarea appears in the DOM
```

#### Scenario 2: Cancelling edit restores the original text

```gherkin
Given edit mode is active (#edit-textarea visible)
And the textarea text has been modified
When the client clicks .cancel-btn
Then #edit-textarea is removed from the DOM
And .log-entry .text inner text is restored to the original
```

#### Scenario 3: An entry in edit survives loads of the story log, and the rest of the log loads

```gherkin
Given edit mode is active (#edit-textarea visible) on a .log-entry, with a typed text
When the story number moves, and a new narration entry exists
Then the story log loads
And the new entry shows in the log
And #edit-textarea remains in the DOM with the typed text
And the entry in edit carries data-editing, and #story-log carries data-editing-entry
```

#### Scenario 4: A failed save restores the entry and unlocks the log

```gherkin
Given edit mode is active (#edit-textarea visible) on one .log-entry and another .log-entry exists
And the textarea text has been modified
When the client clicks .save-btn and the save request fails
Then #edit-textarea is removed from the DOM
And .log-entry .text inner text is restored to the original
And the entry's pre-edit action controls are available again
And no .log-entry carries data-editing, and #story-log does not carry data-editing-entry
And other entries' .edit-btn controls work again
```

#### Scenario 5: The edit textarea fits the entry and takes focus

```gherkin
Given a story log with at least one .log-entry rendered
When the client clicks .edit-btn
Then #edit-textarea takes focus
And #edit-textarea grows to fit the entry text up to the 50vh cap, scrolling internally beyond it
```

#### Scenario 6: Escape cancels edit mode

```gherkin
Given edit mode is active (#edit-textarea visible)
And the textarea text has been modified
And the story number moved during the edit
When the client presses Escape in #edit-textarea
Then #edit-textarea is removed from the DOM
And .log-entry .text inner text is restored to the original
And the entry's pre-edit action controls are available again
And the entry's edit button has focus
And the edit button still has focus after the load that the end of the edit allows
```

#### Scenario 7: Ctrl+Enter saves the edit

```gherkin
Given edit mode is active (#edit-textarea visible)
And the textarea text has been modified
When the client presses Ctrl+Enter (or Cmd+Enter) in #edit-textarea
Then the client sends the save request for the entry, with the text of #edit-textarea
When a save has succeeded and the load that shows it has not run yet
And the client presses Ctrl+Enter in the old #edit-textarea
Then the client sends no second save request
```

#### Scenario 8: Editing locks the entry's swipe controls

```gherkin
Given a story log with at least one .log-entry rendered
When the client clicks .edit-btn
Then the entry's swipe controls show as locked, and a click on one of them does nothing
When the client cancels the edit
Then the entry's pre-edit action controls are restored immediately
And its swipe controls work again
```

#### Scenario 9: A text selection in the log survives a load

```gherkin
Given a story log with at least one .log-entry rendered
And no edit is active
And part of an entry's text is selected
When the story number moves twice and the story log loads after each move
Then the same text is still selected
And the entries are the same nodes that held the selection
```

#### Scenario 10: Focus inside a log entry survives a load

```gherkin
Given a story log with at least one .log-entry rendered
And no edit is active
And a control inside an entry has keyboard focus
When the story number moves twice and the story log loads after each move
Then the same control still has keyboard focus
And the entry is the same node the control belonged to
```

#### Scenario 11: The story log is keyboard-scrollable

```gherkin
Given a story log whose content overflows its container
When the client focuses #story-log
Then #story-log has an accessible name
And pressing ArrowDown scrolls the log's content
```

#### Scenario 12: A load that drops the oldest entry keeps the rest

```gherkin
Given a story log showing an oldest entry the next load no longer returns
When the load renders the shorter log
Then the dropped entry is removed from the DOM
And the entries that remain are the same nodes as before the load
```

#### Scenario 13: Editing locks the other entries' edit controls

```gherkin
Given a story log with at least two .log-entry rendered
When the client clicks .edit-btn on one entry
Then #story-log carries data-editing-entry
And every other entry's .edit-btn shows as locked, and a click on one of them opens no second editor
When the client cancels the edit
Then #story-log does not carry data-editing-entry
And every other entry's .edit-btn works again
```

#### Scenario 14: A successful save holds the edit lock until the load re-renders

```gherkin
Given edit mode is active on one entry
And #story-log carries data-editing-entry
When the client saves the edit and the save request succeeds
Then #story-log keeps data-editing-entry while the entry still shows its editor
And the swipe controls stay locked while the entry still shows its editor
And the load that follows the save re-renders the log and removes data-editing-entry
```

#### Scenario 15: A load that appends an entry follows the log's bottom

The log follows the bottom even when it already shows its 50-Message window without dropping shown entries from the top.

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom
When a load appends an entry
Then #story-log is scrolled to its bottom
And the appended entry is in view
```

#### Scenario 16: A load that appends an entry leaves a scrolled-up log alone

When the 50-Message window appends entries while scrolled up, the text the player is reading stays in place.

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled away from its bottom
When a load appends an entry
Then #story-log keeps the scroll position it had
And the bottom of the appended entry stays below the fold
```

#### Scenario 17: A successful delete keeps keyboard focus in the log without leaving the bottom

```gherkin
Given a story log whose content overflows its container, with more than one .log-entry rendered
And #story-log is scrolled to its bottom
And the last entry's Delete control has keyboard focus
When the client confirms the delete and the delete succeeds
Then the deleted entry is gone from the log
And the entry that is now last holds keyboard focus on its Edit control
And #story-log stays scrolled to its bottom and carries data-pinned-to-bottom
```

#### Scenario 18: The first load swap leaves the log at its bottom

```gherkin
Given a story log whose content overflows its container
When the log's first load swap renders it
Then #story-log is scrolled to its bottom
And the newest entry is in view
```

#### Scenario 19: An invalid answer to a Save reports in the slot of the entry and keeps the draft

```gherkin
Given edit mode is active on one entry, with a typed text
And the engine answers the save with 400
When the client clicks the Save of the entry in edit
Then the slot of the entry in edit shows "The edit was not saved: " and the engine's message
And #notice shows no report
And #edit-textarea holds the typed text
And the entry carries data-editing, and #story-log carries data-editing-entry
When the client clicks the Cancel of the entry in edit
Then the slot of the entry holds no report
```

#### Scenario 20: A story memory write keeps the log at its bottom without a duplicate status line

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom
When the status display shows "Writing the story memory…" during a story memory writer call, and the story log loads
Then #story-log holds no .story-memory-line
And #story-log stays scrolled to its bottom with the newest .log-entry in view
When the status display shows Ready, and the story log loads
Then #story-log holds no .story-memory-line
And the entries are the ones it showed before
```

#### Scenario 21: A picture that arrives after the swap keeps a bottom-pinned log at its bottom

```gherkin
Given a story log whose content overflows its container
And the first load of a Game shows its opening Narration, which holds a picture that the browser is still fetching
When #story-log stays at its bottom, or returns to its bottom after scrolling away, and the picture arrives
Then #story-log is scrolled to its bottom
And the Message that holds the picture is in view
```

#### Scenario 22: A picture that arrives after the swap leaves an unpinned log alone

```gherkin
Given a story log whose content overflows its container
And the first load of a Game shows its opening Narration, which holds a picture that the browser is still fetching
When the player scrolls #story-log away from its bottom, opens an entry in edit, or scrolls back to where an earlier follow stopped before the picture arrives
Then #story-log keeps the scroll position it had
And the picture stays below the fold, and any entry in edit stays in edit
```

#### Scenario 23: A load that adds the pending Input row follows the log's bottom

The pending Input carries `data-pending="input"` and no `data-id`, so it adds no saved Message to the story log.

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom
When the player sends "look at the door", and the load shows its Job
Then the pending .log-entry.input[data-pending="input"] is the last row of the story entries, below the newest saved .log-entry[data-id]
And #story-log is scrolled to its bottom, with the pending Input row in view
And the saved entries are the ones it showed before
```

#### Scenario 24: Pictures that load late leave a bottom-pinned log at its bottom

```gherkin
Given a story log whose content overflows its container
And the opening Narration of a Game holds several pictures that the browser loads late
When each picture's load event arrives after the log has grown
Then #story-log is scrolled to its bottom
And the newest entry is in view
Given pictures that all fail to load
Then #story-log is scrolled to its bottom
```

#### Scenario 25: A scrolled-up log keeps the text the player reads still while pictures load above

```gherkin
Given a story log whose content overflows its container
And #story-log carries data-pinned-to-bottom
And the opening Narration of a Game holds several pictures that the browser is still fetching
When the player scrolls the log up with the wheel, so its bottom is below the fold
And the pictures above the viewport load
Then #story-log no longer carries data-pinned-to-bottom
And the text line the player reads at the top of the viewport stays where it was
```

#### Scenario 26: A pinned log follows a longer last Message and stays pinned for the next Narration

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom
When the last Message grows in place through a longer Retry, a Swipe switch, or a saved edit, or a Retrigger appends a longer event Narration
Then #story-log is scrolled to its bottom and carries data-pinned-to-bottom
And the end of the last Message is in view
When a new Narration arrives next
Then #story-log follows to its bottom
```

#### Scenario 27: A pinned log keeps its bottom when the viewport narrows or an edit is cancelled

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled to its bottom
When the viewport narrows from 768 px to 375 px wide
Then #story-log stays scrolled to its bottom and carries data-pinned-to-bottom
When a new Narration arrives next
Then #story-log follows to its bottom

Given a story log whose content overflows its container and whose last Message is taller than the viewport
And #story-log is scrolled to its bottom with edit mode open on the last Message
When the player cancels the edit with Escape or Cancel
Then #story-log stays scrolled to its bottom and carries data-pinned-to-bottom
And the last entry's Edit control has focus without scrolling away from the bottom
```

#### Scenario 28: A scrolled-up log keeps its reading position across resize, edits, swipes, retriggers, and deletes

```gherkin
Given a story log whose content overflows its container
And #story-log is scrolled away from its bottom
When the viewport narrows from 768 px to 375 px wide, or the player saves or cancels an edit, retries the last Message, switches to another Swipe, runs Retrigger, or deletes the last Message while the log still overflows
Then #story-log keeps its reading position and does not carry data-pinned-to-bottom
```

#### Scenario 29: Clicking Load earlier Messages prepends 50 earlier Messages without moving the reading position

```gherkin
Given a 120-Message Game open in the dashboard, showing the newest 50 Messages and .load-earlier-btn
When the player clicks .load-earlier-btn
Then GET /screen carries story_from from the button's data-earlier-from
And the log renders 100 Messages while the top visible .log-entry keeps its viewport offset
And #story-log does not jump to its bottom
When the player clicks .load-earlier-btn again
Then all 120 Messages render in order
And .load-earlier-btn is gone and .world-description renders above the opening Narration
```

#### Scenario 30: A live session keeps the loaded top Message in view across new Actions

```gherkin
Given a 120-Message Game open in the dashboard
When the player clicks .load-earlier-btn back to Message 1 and sends a new Action
Then the new Input and Narration appear at the bottom while Message 1 stays at the top of the log
```

#### Scenario 31: Editing a loaded older Message saves and renders in place

```gherkin
Given a 120-Message Game open in the dashboard with Message 1 loaded
When the player edits Message 1 and saves
Then the edited text saves and renders in Message 1 without losing the loaded 120-Message slice
```

#### Scenario 32: Tab switches keep the loaded slice while reloading or switching Games resets to the newest 50

```gherkin
Given a 120-Message Game open in the dashboard with earlier Messages loaded
When the player opens another tab and returns to the Game tab
Then the loaded earlier Messages remain in the story log
When the player reloads the page, or switches to a second Game
Then the story log resets to the newest 50 Messages
```
