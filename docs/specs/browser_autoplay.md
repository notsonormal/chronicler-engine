# Feature Spec: Browser Autoplay

Endpoint: browser DOM.

The Autoplay control sits inside the More actions menu on the left of the command form. Clicking `Autoplay…` opens `#autoplay-form`, which holds a budget field `#autoplay-cycles` (default 10, from 1 to 100), the label `Cycles` before it, and a start button `#autoplay-btn`. The start button posts the budget to `POST /autoplay`.

The start button `#autoplay-btn` is the `#autoplay-start-control` part of the screen. `#stop-btn` during an Autoplay run is `#autoplay-controls`. Send is `#send-control`, and More actions is `#more-actions-control`. The server renders each part's `disabled` state from the busy state. The budget field and the More actions menu stay in the shell, and no script disables a control of the action area.

`#more-actions-btn` and `#autoplay-btn` take clicks while the action area is Checking or shows a preview, because the Game is idle then. The budget field is enabled while a plain Job runs.

While an Autoplay run holds the Game, the Game is view-only. The status display shows the progress of the run, and the action area offers `#stop-btn` in place of `#more-actions-control`, the command form, and `#send-control`. The story-changing controls of the story log are disabled. The Game settings dialog of the Game opens, with Save disabled and a held reason. Save is also disabled during a Draft Job or a plain Job before Send frees, and unlocks when Send frees. Reading, scrolling and switching to another Game stay open.

The Games panel marks a held Game with `data-run-held` during Autoplay and `data-settings-held` whenever Game settings are locked. An open dialog follows `data-settings-held`: the panel loads when the lock starts or ends, and the dialog updates Save with it.

## Scenarios

#### Scenario 42.3: An Autoplay run starts with the default budget, locks story and Game controls, marks the Games list, and ends on Stop

```gherkin
Given the Games panel has loaded without `.run-badge` and the story log holds an Input and a Narration
When the client opens Autoplay inside the More actions menu
Then #autoplay-cycles holds 10
When the client presses #autoplay-btn, and the first Job waits for the model
Then #status-display shows "Autoplay: cycle 1/10 Writing an Impersonate Input…"
And the Edit, Delete and Retry controls of the story log are disabled
When the client opens the Games tab with no reload of the page
Then the item of the active Game carries a `.run-badge`
When the client presses the Settings control of the active Game
Then the Save control of the Game settings dialog is disabled
And the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."
When the client cancels, goes back to the Game tab, and presses #stop-btn
Then the status display shows "Ready"
And the command input and the Send button are visible and enabled
And the Edit, Delete and Retry controls of the story log are enabled
When the client opens the Games tab and its Settings control again
Then no item carries a `.run-badge`, the Save control is enabled, and the dialog shows no reason line
```

#### Scenario 42.2: The status display shows the progress of the run and the action area offers only Stop

```gherkin
Given the status display loads the label "Autoplay: cycle 2/10 Generating narration…"
Then #status-display shows "Autoplay: cycle 2/10 Generating narration…"
And #stop-btn is visible
And #more-actions-btn, the command input, the Send button and #autoplay-btn are not visible

When the status display loads the label "Autoplay: cycle 2/10"
Then #status-display shows "Autoplay: cycle 2/10"
And #stop-btn is visible

When the status display loads the label "Ready"
Then #status-display shows "Ready"
And #stop-btn is not visible
And #more-actions-btn, the command input and the Send button are visible and enabled
And opening Autoplay inside the More actions menu shows #autoplay-btn visible and enabled
```

#### Scenario 42.5: A save that the busy Game refuses keeps the editor open with the client's text and shows the busy message

```gherkin
Given a Job or a run holds the Game, so each story write answers 409 "Still thinking..."

When the client opens the editor of a story-log entry, types a new text and presses Save
Then #notice shows a line that names the busy Game
And the editor is still open and holds the typed text
And the entry stays in edit (`data-editing`) and #story-log keeps `data-editing-entry` while the editor is open
And the slot of the entry in edit holds no report
```

#### Scenario 42.6: A start that the busy Game refuses reports in the notice

```gherkin
Given a Job or a run holds the Game, so POST /autoplay answers 409 "Still thinking..."
When the client opens Autoplay in the More actions menu and presses #autoplay-btn
Then #notice says "The Game is busy, so the Autoplay run did not start."
And its Details disclosure holds the engine's answer
And the command input and #autoplay-btn are enabled
And #action-status is empty
```

#### Scenario 42.8: An open Game settings dialog enables its Save when the run ends

```gherkin
Given a run holds the Game, so #game-row-1 carries `data-run-held`
And the client opened the Games tab and the Settings control of the active Game, so the Save control is disabled and the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."
When the client types a Display name
And the run ends, so the revision moves and the page asks
Then the Games panel loads, and no row carries `data-run-held`
And the dialog is open with the same Game settings form, and its Display name field keeps the typed name
And the Save control of the dialog is enabled
And the dialog shows no reason line
```

#### Scenario 42.9: An open Game settings dialog disables its Save when a run starts

```gherkin
Given no run holds the Game, so no row carries `data-run-held`
And the client opened the Games tab and the Settings control of the active Game, so the Save control is enabled and the dialog shows no reason line
When the client types a Display name
And a run starts, so the revision moves and the page asks
Then the Games panel loads, and #game-row-1 carries `data-run-held`
And the dialog is open with the same Game settings form, and its Display name field keeps the typed name
And the Save control of the dialog is disabled
And the dialog shows "A generation or an Autoplay run holds this Game. Stop it to save."

When a run holds another saved Game, so `#game-row-2` carries `data-run-held` and `#game-row-1` does not
Then the Games panel loads
And the Save control of the dialog is enabled
And the dialog shows no reason line
```

#### Scenario 42.11: Autoplay takes clicks while the action area is Checking

```gherkin
Given the dashboard is loaded and idle, and the engine holds the request that checks a command
When the client submits a command
Then #action-area carries the state "checking"
When the client opens Autoplay in the More actions menu
Then #autoplay-btn is enabled and takes clicks
```

#### Scenario 42.14: Autoplay takes clicks while the action area shows a preview

```gherkin
Given the text check returns a preview for a command
When the client submits the command
Then #action-area carries the state "preview"
When the client opens Autoplay in the More actions menu and presses #autoplay-btn
Then the engine starts an Autoplay run
And #action-area carries the state "autoplay"
And the preview stays in the page
```
