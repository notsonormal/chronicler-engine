# Feature Spec: Room selection in the browser

Endpoint: browser DOM.

## Scenarios

#### Scenario 1: The Room dialog previews each Room's description and toggles the new-Room fields

```gherkin
Given the dashboard of a Game with "Allow changing the Room" on, with a Room dialog open showing two World Rooms and "Create a new Room…"
When the player selects the second Room in the Room list
Then the description under the list shows the second Room's description
And the new-Room fields stay hidden
When the player selects "Create a new Room…" in the Room list
Then the description under the list is hidden
And the new-Room fields are visible, with the name field required and focused
When the player selects the first Room again
Then the new-Room fields are hidden and the description under the list shows the first Room's description
```

#### Scenario 2: Creating a new added Room from the last Message works while the Rewrite panel is open and persists across reload

```gherkin
Given a running dashboard on a Game with "Allow changing the Room" on, whose opening Narration starts in "Room room_1"
When the player opens the Rewrite panel on the opening Narration
Then the Room button on the opening Narration stays visible and shows "Room room_1"
When the player clicks the Room button, chooses "Create a new Room…", enters the name "Downtown Café" and the description "Warm espresso.", and saves
Then the Room dialog closes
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
And the story log was loaded again after the save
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
When the player moves focus with Tab to the Debug section's heading
Then the Debug section's heading is inside the dialog and above the sticky Save and Cancel row
When the player clicks Debug and Tabs to "Allow changing the Room"
Then the checkbox is in view, focused, and above the Save and Cancel row
```

#### Scenario 5: Changing Room in one tab acts on that tab's Game only

```gherkin
Given Game 1 in Tab 1 and Game 2 in Tab 2, where Game 2 has "Allow changing the Room" on
When Tab 2 opens the Room dialog and moves Game 2 to another Room
Then Tab 2's Game moves to that Room
And Tab 1's Game keeps its own Room
```
