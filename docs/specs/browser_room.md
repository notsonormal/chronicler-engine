# Feature Spec: Room selection in the browser

Endpoint: browser DOM.

The HTTP side of Room selection is in [room.md](room.md).

The last Message's control row shows a Room button (`.room-btn`) labelled with the active Swipe's Room name beside the swipe controls and the Rewrite button only while the Game's "Allow changing the Room" setting is on. Clicking it opens the Room dialog inside `#edit-dialog`. While the setting is off, the control row shows the Room name and map pin as quiet plain text (`.room-name`), without a button or the words "Change Room".

The Game settings dialog has a closed "Debug" section (`details.game-settings-debug`) holding the checkbox "Allow changing the Room".

## Scenarios

Each Game below has its "Allow changing the Room" setting on, unless the steps say otherwise.

#### Scenario 1: The Room dialog previews each Room's description and toggles the new-Room fields

```gherkin
Given the dashboard with a Room dialog open showing two World Rooms and "Create a new Room…"
When the player selects the second Room in #room-select
Then #room-select-description shows the second Room's description
And #room-new-fields stays hidden
When the player selects "Create a new Room…" in #room-select
Then #room-select-description is hidden
And #room-new-fields is visible with #room-new-name required and focused
When the player selects the first Room again
Then #room-new-fields is hidden and #room-select-description shows the first Room's description
```

#### Scenario 2: Creating a new added Room from the last Message works while the Rewrite panel is open and persists across reload

```gherkin
Given a running dashboard on a Game whose opening Narration starts in "Room room_1"
When the player opens the Rewrite panel on the opening Narration
Then the Room button on the opening Narration stays visible and shows "Room room_1"
When the player clicks the Room button, chooses "Create a new Room…", enters the name "Downtown Café" and the description "Warm espresso.", and saves
Then #edit-dialog closes
And the opening Narration's Room heading and Room button both read "Downtown Café"
When the player reloads the page
Then the opening Narration's Room heading and Room button still read "Downtown Café"
```

#### Scenario 3: The Debug Game setting switches the Room button on the last Message without a page reload

```gherkin
Given a running dashboard on a new Game whose opening Narration starts in "Room room_1"
Then the last Message shows the Room name "Room room_1" with the map pin as quiet plain text
And there is no Room button and no "Change Room" on the last Message
And the plain Room name is not a button and has no pointer cursor
When the player opens the active Game's settings on the Games tab
Then the Debug section is closed
And the "Allow changing the Room" checkbox is unchecked
When the player opens the Debug section, checks "Allow changing the Room" and saves
And the player returns to the Game tab
Then the page did not reload
And a story-log screen load was asked and written after the save
And the last Message shows the Room button labelled "Room room_1" with "Change Room"
And the Room name is no longer plain text
When the player opens the active Game's settings, unchecks "Allow changing the Room" and saves
And the player returns to the Game tab
Then the page did not reload
And the last Message shows the Room name "Room room_1" with the map pin as plain text
And there is no Room button and no "Change Room" on the last Message
```

#### Scenario 4: The Game settings dialog keeps a focused control and the opened Debug section clear of Save and Cancel

```gherkin
Given the Game settings dialog is open at 1280 by 800 and at 375 by 812
When the player moves focus with Tab to the Debug summary
Then the Debug summary is inside the dialog and above the sticky Save and Cancel row
When the player clicks Debug and Tabs to "Allow changing the Room"
Then the checkbox is in view, focused, and above the Save and Cancel row
```

#### Scenario 5: Changing Room in one tab acts on that tab's Game only

```gherkin
Given Game 1 in Tab 1 and Game 2 in Tab 2
When Tab 2 opens the Room dialog and moves Game 2 to another Room
Then Tab 2's Game moves to that Room
And Tab 1's Game keeps its own Room
```
