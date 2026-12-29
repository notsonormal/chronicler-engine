# Feature Spec: Room selection and added Rooms

Endpoints:
- `GET /fragment/message/:id/room`
- `POST /message/:id/room`, with form fields `room_id` (an existing Room id, or `__new__` to create an added Room), `name`, and `description`

While the Game is idle and its "Allow changing the Room" setting is on, the story log offers a change of the Room on the active Swipe of the last Message. The player picks a Room from the World's map or the Game's added Rooms, or creates a new added Room. Changing the Room is synchronous, runs no model call, fires no Trigger, and leaves the Characters present and the dock as they were.

While the setting is off, the last Message shows the Room name and the map pin as plain text, without a button and without the words "Change Room". The Room endpoints answer the same whether the setting is on or off.

The route words (`docs/specs/screen.md`) are "the Room was not changed" on `POST /message/:id/room` and "the form was not opened" on `GET /fragment/message/:id/room`.

## Scenarios

Each Game below has its "Allow changing the Room" setting on, unless the steps say otherwise.

#### Scenario 1: Selecting a World map Room updates the last Message without firing Triggers or clearing Characters or the dock

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2"), a room-scoped Trigger for a Character on "room2", a Character present in "room_1", and offered Options in the dock
And the Game's story holds only its opening Narration in "room_1"
When the client GET /fragment/message/<opening id>/room
Then the response is 200 and lists both map Rooms with "room_1" selected and its description shown
When the client POST /message/<opening id>/room with room_id="room2"
Then the response is 200 with an empty body
And the Game is idle and no event Narration was added
And GET /screen?parts=story-log shows the Room heading "Room room2" and the Room button labelled "Room room2"
And GET /debug/state reports the same Characters present as before
And GET /screen?parts=options-dock keeps the offered Options
When the client sends an Action
Then the narrator call's prompt holds "Current Room: Room room2"
```

#### Scenario 2: Creating a new added Room with a description stores both and selects it in the Room dialog

```gherkin
Given a Game whose story holds only its opening Narration in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Downtown Café", and description="Warm espresso and rain on the glass."
Then the response is 200 with an empty body
And GET /screen?parts=story-log shows the Room heading "Downtown Café" and the Room button labelled "Downtown Café"
And GET /fragment/message/<opening id>/room lists "Downtown Café" under Added Rooms with it selected and its description shown
When the client sends an Action
Then the narrator call's prompt holds "Current Room: Downtown Café" and "Warm espresso and rain on the glass."
```

#### Scenario 3: A player-chosen Room on the opening Narration carries into Retries and Rewrites

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2") and whose opening Narration has 1 Swipe in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Downtown Café", and description="Quiet booths."
And the client rewrites the opening Narration and uses the Draft
Then the Draft call holds "Current Room: Downtown Café" and the Quantifier call holds "<Name>Downtown Café</Name>"
And after the Game is no longer busy, GET /screen?parts=story-log shows "Downtown Café"
When the client sends another Rewrite and then a Retry on that opening Narration
Then each narrator call holds "Current Room: Downtown Café"
And GET /screen?parts=story-log still shows "Downtown Café"
```

#### Scenario 4: Switching Swipes restores the earlier Swipe's Room

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2") and whose last Narration has 2 Swipes in "room_1" with Swipe 2 active
When the client POST /message/<narration id>/room with room_id="room2"
And the client POST /message/<narration id>/swipe/0
Then GET /screen?parts=story-log shows the Room button labelled "Room room_1"
And GET /debug/state reports current Room "room_1"
```

#### Scenario 5: Invalid Room choices and stale Message ids are refused with the route's words

```gherkin
Given a Game whose story holds an opening Narration and a second Narration
When the client POST /message/<second id>/room with room_id="no_such_room"
Then the response is 400 with "The Room was not changed: Room not found."

When the client POST /message/<second id>/room with room_id="__new__" and an empty name
Then the response is 400 with "The Room was not changed: Room name cannot be empty."

When the client POST /message/<opening id>/room with room_id="room_1"
Then the response is 409 whose first line is "The last Message changed, so the Room was not changed."

When the client GET /fragment/message/<opening id>/room
Then the response is 409 whose first line is "The last Message changed, so the form was not opened."
```

#### Scenario 6: Quick walks to unknown places keep every added Room under distinct ids

```gherkin
Given a Game at its opening Narration
When the client sends four Actions that each move the Persona to a new unknown place in quick succession
Then GET /fragment/message/<last id>/room lists all four added Rooms under distinct ids
And GET /debug/state reports 4 added Rooms and stands in the fourth Room
And GET /screen?parts=story-log shows the fourth Room's name on the Room button
```

#### Scenario 7: Creating a new added Room with a blank description previews No description and omits filler text

```gherkin
Given a Game whose story holds only its opening Narration in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Side Alley", and an empty description
Then the response is 200
And GET /fragment/message/<opening id>/room shows "No description." as the preview
When the client sends an Action
Then the narrator call's prompt holds "<GameState>\nCurrent Room: Side Alley\n</GameState>"
```

#### Scenario 8: A player-chosen Room on a later Message carries into Retry without double-counting encounters

```gherkin
Given a Game whose story holds an opening Narration in "room_1" and a second Narration in "room_1" with a Character present
When the client POST /message/<second id>/room with room_id="room2"
And the client sends POST /swipe/new for the second Narration, with a Quantifier that returns no movement
Then the Retry narrator call holds "Current Room: Room room2"
And GET /debug/state reports current Room "room2"
And GET /debug/state reports the same Character encounter count as before the Retry
```

#### Scenario 9: Deleting the last Message restores the previous Message's Room

```gherkin
Given a Game whose story holds an opening Narration in "room_1" and a second Narration whose Room was changed to "room2"
When the client POST /history/delete for the second Narration
Then GET /screen?parts=story-log shows the Room button labelled "Room room_1"
And GET /debug/state reports current Room "room_1"
```

#### Scenario 10: Stored legacy added-Room ids survive a new added Room and remain walkable

```gherkin
Given a Game whose active Swipe holds a stored legacy added Room id "dynamic_1700000000" alongside existing added-Room ids
When the client sends an Action that moves the Persona into a new unknown place
Then GET /debug/state and GET /fragment/message/<last id>/room keep every earlier added Room beside the new one
When the client sends an Action that moves the Persona back to "dynamic_1700000000"
Then GET /debug/state reports current Room "dynamic_1700000000"
```

#### Scenario 11: Allow changing the Room decides whether the last Message shows a Room button or a plain Room name

```gherkin
Given a new Game whose World has two Rooms ("room_1" and "room2") and whose story holds only its opening Narration in "room_1", and whose "Allow changing the Room" setting is off
Then GET /screen?parts=story-log shows the Room heading "Room room_1" and the Room name "Room room_1" with the map pin as plain text
And the story log has no Room button and no "Change Room"
And GET /fragment/message/<opening id>/room answers 200 and lists both map Rooms
When the client POST /games/{game_id}/settings with every Game setting and allow_room_change="true"
Then the response status is 200 and its X-Revision differs from the revision of the previous screen read
And GET /screen?parts=story-log carries that X-Revision and shows the Room button labelled "Room room_1"
And the Room name is no longer plain text
When the client POST /games/{game_id}/settings with every Game setting and no allow_room_change field
Then the response status is 200 and its X-Revision differs from the revision of the previous screen read
And GET /screen?parts=story-log carries that X-Revision and shows the Room name "Room room_1" with the map pin as plain text
And the story log has no Room button and no "Change Room"
When the client POST /message/<opening id>/room with room_id="room2"
Then the response is 200
And GET /screen?parts=story-log shows the Room name "Room room2" as plain text and no Room button
```
