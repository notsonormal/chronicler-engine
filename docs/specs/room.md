# Feature Spec: Room selection and added Rooms

Endpoints:
- `GET /fragment/message/:id/room`
- `POST /message/:id/room`, with form fields `room_id` (an existing Room id, or `__new__` to create an added Room), `name`, and `description`

A player can change the Room on the active Swipe of the last Message while the Game is idle. The player picks a Room from the World's map or the Game's added Rooms, or creates a new added Room. Changing the Room is synchronous, runs no model call, fires no Trigger, and leaves the Characters present and the dock as they were.

`POST /message/:id/room` is Game-bound, so the Game header check and busy refusal of `docs/specs/screen.md` apply. A refusal or error starts with "the Room was not changed" on `POST /message/:id/room` and "the form was not opened" on `GET /fragment/message/:id/room`.

## Scenarios

#### Scenario 49.1: Selecting a World map Room updates the last Message's Swipe state without firing Triggers

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2"), a Character with a room-scoped Trigger on "room2", and whose story holds only its opening Narration in "room_1"
When the client GET /fragment/message/<opening id>/room
Then the response is 200 and lists both map Rooms with "room_1" selected and its description shown
When the client POST /message/<opening id>/room with room_id="room2"
Then the response is 200 with an empty body
And the Game is idle and no event Narration was added
And GET /screen?parts=story-log shows the Room heading "Room room2" and the Room button labelled "Room room2"
When the client sends an Action
Then the narrator call's prompt holds "Current Room: Room room2"
```

#### Scenario 49.2: Creating a new added Room stores its name and optional description and lists it in the Room dialog

```gherkin
Given a Game whose story holds only its opening Narration in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Downtown Café", and description="Warm espresso and rain on the glass."
Then the response is 200 with an empty body
And GET /screen?parts=story-log shows the Room heading "Downtown Café" and the Room button labelled "Downtown Café"
And GET /fragment/message/<opening id>/room lists "Downtown Café" under Added Rooms with it selected and its description shown
When the client sends an Action
Then the narrator call's prompt holds "Current Room: Downtown Café" and "Warm espresso and rain on the glass."

Given a Game whose story holds only its opening Narration in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Side Alley", and an empty description
Then the response is 200
And GET /fragment/message/<opening id>/room shows "No description." as the preview
When the client sends an Action
Then the narrator call's prompt holds "<GameState>\nCurrent Room: Side Alley\n</GameState>"
```

#### Scenario 49.3: A player-chosen Room carries into Retries and Rewrites of that Message without double-counting encounters

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2") and whose opening Narration has 1 Swipe in "room_1"
When the client POST /message/<opening id>/room with room_id="__new__", name="Downtown Café", and description="Quiet booths."
And the client rewrites the opening Narration and uses the Draft
Then both the Draft call and the Quantifier call hold "Current Room: Downtown Café"
And after the used Draft settles, the opening Narration's active Swipe stands in "Downtown Café"
When the client sends another Rewrite and then a Retry on that opening Narration
Then each narrator call holds "Current Room: Downtown Café"
And the retried Swipe still stands in "Downtown Café"

Given a Game whose story holds an opening Narration in "room_1" and a second Narration in "room_1" with a Character present
When the client POST /message/<second id>/room with room_id="room2"
And the client sends POST /swipe/new for the second Narration, with a Quantifier that returns no movement
Then the Retry narrator call holds "Current Room: Room room2"
And the new Swipe stands in "room2"
And the Character's encounter count did not increase beyond its count before the Retry
```

#### Scenario 49.4: Switching Swipes or deleting the last Message restores the earlier Room

```gherkin
Given a Game whose World has two Rooms ("room_1" and "room2") and whose last Narration has 2 Swipes in "room_1"
When the client POST /message/<narration id>/room with room_id="room2" on Swipe 2
And the client POST /message/<narration id>/swipe/0
Then the story log shows "room_1" again

Given a Game whose story holds an opening Narration in "room_1" and a second Narration whose Room was changed to "room2"
When the client POST /history/delete for the second Narration
Then the Game stands in "room_1" again
```

#### Scenario 49.5: Invalid Room choices and stale Message ids are refused with the route's words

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

#### Scenario 49.6: Added Rooms get unique ids without overwriting earlier added Rooms or stored legacy ids

```gherkin
Given a Game that walks into four unknown places in quick succession
Then the Swipe state holds all four added Rooms under distinct ids and stands in the last one

Given a Game whose Swipe state holds a stored legacy added Room id "dynamic_1700000000" and seeded ids including "dynamic_7", "dynamic_8", and "dynamic_9"
When the Persona walks into a new unknown place
Then the new added Room gets a distinct id that overwrites none of the stored Rooms
And walking back to "dynamic_1700000000" stands in that stored Room again
```
