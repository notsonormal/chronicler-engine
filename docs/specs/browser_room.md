# Feature Spec: Room selection in the browser

Endpoint: browser DOM.

The HTTP side of Room selection is in [room.md](room.md).

The last Message's control row shows a Room button (`.room-btn`) labelled with the active Swipe's Room name, beside the swipe controls and the Rewrite button. Clicking it opens the Room dialog inside `#edit-dialog`.

## Scenarios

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

#### Scenario 3: Changing Room in one tab acts on that tab's Game only

```gherkin
Given Game 1 in Tab 1 and Game 2 in Tab 2
When Tab 2 opens the Room dialog and moves Game 2 to another Room
Then Tab 2's Game moves to that Room
And Tab 1's Game keeps its own Room
```
