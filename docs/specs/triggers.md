# Feature Spec: Triggers

Endpoints:
- `GET /fragment/worlds/:key/events/new`
- `GET /fragment/worlds/:key/nudges/new`
- `POST /worlds/:key/events`
- `POST /worlds/:key/nudges`
- `POST /worlds/:key/events/:trigger_key`
- `POST /worlds/:key/events/:trigger_key/delete`
- `POST /worlds/:key/events/:trigger_key/move`
- `POST /events/trigger`
- `GET /screen?parts=ready-events`

## Scenarios

#### Scenario 2: Adding, editing, and deleting an Event updates the World and its page

```gherkin
Given a seeded World with a Character, a Room and one Event
When the client POST /worlds/{key}/events with a name and a text
Then the response is a 200 with an empty body
And the list of the editor holds the new Event
When the client POST /worlds/{key}/events/{trigger_key} with the Character, then the Room, then repeat enabled
Then the page of the Event shows each of them, its text and its key
When the client POST /worlds/{key}/events/{trigger_key} with a new name, then a new text, then repeat disabled
Then the Event keeps its key and its position in the World
And its page shows the new name and text, and that it happens once
When the client POST /worlds/{key}/events/{trigger_key}/delete
Then the response is a 200 that names the deleted Event
And the list of the editor no longer holds it
```

#### Scenario 3: Moving a Trigger reorders the World's list and the editor

```gherkin
Given a seeded World with two Triggers, "first_trigger" then "second_trigger"
When the client requests the editor of the World
Then "first_trigger" renders before "second_trigger"
And the Move up control on the page of "first_trigger" and the Move down control on the page of "second_trigger" are disabled
When the client POST /worlds/{key}/events/second_trigger/move with direction "up"
Then the response is a 200 with an empty body
And the editor shows "second_trigger" before "first_trigger"
When the client POST /worlds/{key}/events/second_trigger/move with direction "down"
Then the response is a 200 with an empty body
And the editor shows "first_trigger" before "second_trigger"
```

#### Scenario 4: A blank name or text, a bad count, or an unknown place or Character is refused

```gherkin
Given a seeded World with an Event
When the client adds an Event or a Nudge with a blank name or text
Or saves on the Event a blank name or text, a count of Narrations that is not a whole number of at least 0, a count between two showings, or a Room or Character that the World lacks
Then each response is a 400 naming the problem
And the stored Events stay as they were
```

#### Scenario 5: Editing, deleting, or moving a missing Trigger answers 404, and an invalid move answers 400

```gherkin
Given a seeded World with two Triggers, "first_trigger" then "second_trigger"
When the client sends an edit, delete, or move request for a Trigger key the World lacks, or for a missing World
Then each response is a 404 and writes nothing
When the client POST /worlds/{key}/events/first_trigger/move with direction "up"
And the client POST /worlds/{key}/events/second_trigger/move with direction "down"
And the client POST /worlds/{key}/events/first_trigger/move with direction "sideways"
Then each response is a 400 and keeps "first_trigger" before "second_trigger"
```

#### Scenario 6: A Trigger with a missing Character or Room is kept and flagged

```gherkin
Given a seeded World with an Event whose Character and Room are not in the World
When the client opens the page of the Event
Then it shows the missing Character and Room selected and says that the Event never fires
When the client POST /worlds/{key}/events/{trigger_key} with a new text
Then the response is a 200
And the page keeps the missing Character and Room and still says that the Event never fires
```

#### Scenario 7: An edited one-time Trigger that a Game already fired does not fire again there

```gherkin
Given a Game in a World with a one-time Trigger that matches on the first Action
When the client POST /action
And the Game is no longer busy
Then the story log holds an event Narration from that Trigger
When the client POST /worlds/{key}/events/{trigger_key} with a new name, then a new text, then "has met before", while repeat stays off
Then each response is a 200
When the client POST /action in that same Game
And the Game is no longer busy
Then the story log gains no second event Narration
When a second Game starts in that World and the client POST /action
And the Game is no longer busy
Then the second Game fires the edited Trigger with its new event header and direction
```

#### Scenario 8: Moving a Trigger changes which matching Trigger fires in a running Game

```gherkin
Given a Game in a World with two repeating Triggers, "first_match" then "second_match", that both match on every Action
When the client POST /action
And the Game is no longer busy
Then the event Narration uses "first_match"
When the client POST /worlds/{key}/events/second_match/move with direction "up"
Then the response is a 200 with an empty body
When the client POST /action
And the Game is no longer busy
Then the new event Narration uses "second_match"
```

#### Scenario 9: Editing an Event keeps every stored value that the edit does not name

```gherkin
Given a seeded World with an Event that has an Objective, an `after` count, a Region, a meeting of at least 3 times and a loaded Character
When the client POST /worlds/{key}/events/{trigger_key} with a new name, then a new text
Then only the name and the text change
When the client POST /worlds/{key}/events/{trigger_key} with a Room
Then the Room takes the place of the Region, and nothing else changes
```

#### Scenario 10: Editing a Nudge keeps every stored value that the edit does not name

```gherkin
Given a seeded World with a Nudge that has an `every` interval, an Objective, an `after` count, a Region and a meeting
When the client POST /worlds/{key}/events/{trigger_key} with a new name, then a new text
Then only the name and the text change
```

#### Scenario 11: A nudge shows once or every N Narrations, repeats on Retry, and stays out of Options and Impersonate

```gherkin
Given a Game in a World with a current Objective, a one-shot nudge Trigger without `every`, and a repeating nudge Trigger with `every` 3
When the client POST /action for Narration 1
And the Game is no longer busy
Then the Narrator prompt holds both nudges inside <Nudge> after </Objective> and before <WritingStyle>
And no request to the model holds the name of a nudge
When the client POST /message/{id}/swipe/new to Retry Narration 1
And the Game is no longer busy
Then the Retry prompt holds the same <Nudge> block
When the client POST /action for Narration 2 and again for Narration 3
And the Game is no longer busy
Then neither prompt holds <Nudge>
When the client POST /action with command="/options"
And the Game is no longer busy
Then the Options prompt holds no <Nudge> and no <Objective>
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then the Impersonate prompt holds no <Nudge> and no <Objective>
When the client POST /action for Narration 4
And the Game is no longer busy
Then the Narrator prompt holds the repeating nudge again and not the one-shot nudge
```

#### Scenario 12: A nudge matches the state at the start of the Narration, and without `every` it shows once

```gherkin
Given a player in the hall and a repeating Trigger for the kitchen with a `nudge` and no `every` interval
When the client POST /action and the player moves to the kitchen
Then the Narrator prompt holds no <Nudge>
When the client POST /action
Then the Narrator prompt holds <Nudge> and no event Narration is written
When the client POST /action again, and also after the player leaves the kitchen and comes back
Then no later Narrator prompt holds <Nudge>
Given a Game that already holds the key of a nudge Trigger with an `every` interval as fired
Then the nudge is still due
```

#### Scenario 13: The `every` interval of a nudge counts the Narrations of its Objective, else those of the Game

```gherkin
Given a nudge Trigger with `every` 3 that names no Objective
When the client POST /action 7 times
Then the Narrator prompts 1, 4 and 7 hold <Nudge>
And an event Narration advances no count
Given a nudge Trigger for the kitchen with `every` 3 and `after` 2 on an Objective that becomes current in Narration 1
And a player who is in the kitchen for every Narration but Narration 7
When the client POST /action 12 times
Then only the Narrator prompts 4 and 10 hold <Nudge>
```

#### Scenario 14: A nudge loads its entries only on the Narrations on which it shows

```gherkin
Given a nudge Trigger with `every` 3 that loads a keyed Lore entry
When the client POST /action
Then GET /debug/state reports the entry as loaded and as held by a repeating Trigger
When the client POST /action
Then GET /debug/state no longer reports the entry as held by a repeating Trigger
```

#### Scenario 15: A call that speaks for the player holds no direction and no nudge

```gherkin
Given a Game with a current Objective and a due nudge
When the client POST /action with command="/options"
Then the Options call holds no <Objective> and no <Nudge>
When the client POST /action with command="/impersonate"
Then the Impersonate call holds no <Objective> and no <Nudge>
When the client asks for a Rewrite of that Input
Then the Rewrite call holds no <Objective> and no <Nudge>
When the client asks for a Draft of a typed Input
Then the call holds no <Objective> and no <Nudge>
```

#### Scenario 16: Nudges and Events settings control whether Nudges reach the narrator and how Events fire

```gherkin
Given a Game in a World with a Nudge after 2 Narrations, a repeating Nudge every 2 Narrations after 2, and an Event after 2 Narrations
When the player sets Nudges to "off" and sends Actions
Then no Narrator prompt holds <Nudge>
When the player sets Nudges to "instant" and sends Actions
Then the Narrator prompt holds both Nudges on the first Action, and repeats only the repeating Nudge every 2 Narrations
When the player sets Events to "instant" and sends an Action
Then the Event fires on the first Action without waiting for `after`
```

#### Scenario 17: Manual Events render ready-event buttons and fire an event Narration on POST /events/trigger

```gherkin
Given a Game in a World with two ready Events in the current Room (one named and one with a blank name), an Event in another Room, and a current Objective with `done_by` on the first Event
When the player sets Events to "manual"
Then GET /screen?parts=ready-events renders one button for each ready Event in the current Room, showing the Event's name or its key when blank, and none for the other Room
And sending an Action adds no automatic event Narration
When the client sends POST /events/trigger for the first ready Event with the last Message id
Then the response status is "200 OK"
And when the Job ends, the story log holds the new event Narration with no Input, the Event's loaded Lore entered its prompt, and the Objective ended
And GET /screen?parts=ready-events offers only the second ready Event, enabled
When the client sends POST /events/trigger for the second ready Event right after the first event Narration
Then the response status is "200 OK"
And when the Job ends, the story log holds the second event Narration and GET /screen?parts=ready-events renders empty
When the player switches Events back to "normal"
Then GET /screen?parts=ready-events renders empty even when an Event is ready for Manual mode
```

#### Scenario 18: POST /events/trigger disables while busy and refuses stale, unready, missing, or typed-Input requests

```gherkin
Given a Game with Events set to "manual" and a ready Event
When a Job holds the Game
Then GET /screen?parts=ready-events renders the ready-event button disabled
And POST /events/trigger answers 409 with "The Game is busy, so the event was not started." and "Still thinking..."
When the Game is idle and the player leaves the Room where the Event was ready
Then GET /screen?parts=ready-events no longer renders that Event
And POST /events/trigger for the old Event answers 400 ("The event was not started: That event is not ready.")
When the player sends POST /events/trigger with an older Message id
Then the response status is 409 with "The last Message changed, so the event was not started."
When the player sends POST /events/trigger with no trigger key
Then the response status is 400 ("The event was not started: No event was named.")
When the last Message is a typed Input with no Narration yet
Then POST /events/trigger answers 400 ("The event was not started: The last Message is a typed Input.")
When the narrator call for a manual Event fails
Then the Game keeps its prior state and GET /screen?parts=ready-events still renders the button
```

#### Scenario 19: A move sorts Events among Events and Nudges among Nudges, in one Objective or among those without one

```gherkin
Given a World with the Events "arrive_first", "free_first", "arrive_second", and "free_second", and the Nudges "arrive_note" and "arrive_hint", where the "arrive" ones name the Objective "arrive"
And "arrive_note" stands between "arrive_first" and "arrive_second", and "arrive_hint" is last
When the client requests the page of each Trigger in the editor
Then the Move up control is disabled on "arrive_first", "free_first", and "arrive_note"
And the Move down control is disabled on "arrive_second", "free_second", and "arrive_hint"
When the client POST /worlds/{key}/events/arrive_second/move with direction "up"
Then the response is a 200 with an empty body
And "arrive_second" and "arrive_first" have changed places, past the Nudge between them
And every other Trigger keeps its place
When the client POST /worlds/{key}/events/arrive_hint/move with direction "up"
Then "arrive_hint" and "arrive_note" have changed places
And the Events keep theirs
When the client POST /worlds/{key}/events/free_first/move with direction "up"
Then the response is a 400 and the order stays
```

#### Scenario 20: An `after` count without an Objective counts the Narrations of the Game

```gherkin
Given a Game in a World without Objectives, with a Trigger that has "after" 3 and no Objective
When the client POST /action twice
And the Game is no longer busy
Then the story log holds no event Narration
When the client POST /action
And the Game is no longer busy
Then the story log holds an event Narration from that Trigger
```

#### Scenario 21: An event Narration and its Retry, Retrigger, manual Event, and Draft hold no Nudge, and a due Nudge waits for the next Narration

```gherkin
Given a Game in a World with an automatic Event and a Nudge without `every` that becomes due after Narration 1
When the client POST /action for Narration 1, firing the Event
And the Game is no longer busy
Then the automatic event Narration prompt holds <Objective> and no <Nudge>
When the client sends POST /swipe/new to Retry that event Narration, POST /rewrite to ask for a Draft of it, and then deletes it and sends POST /retrigger
And the Game is no longer busy after each
Then each of those prompts holds <Objective> and no <Nudge>
When the client POST /action for Narration 2 and again for Narration 3
And the Game is no longer busy after each
Then the Narration 2 prompt holds the due <Nudge> and the Narration 3 prompt holds no <Nudge>
Given a Game with Events set to "manual", a ready Event, and a due Nudge
When the client sends POST /events/trigger for that Event
And the Game is no longer busy
Then the manual event Narration prompt holds no <Nudge>
When the client POST /action for the next Narration
And the Game is no longer busy
Then that Narration prompt holds the due <Nudge>
When the client asks for a Draft of that Narration
And the Game is no longer busy
Then that Draft prompt holds the due <Nudge>
```

#### Scenario 22: The page of an Event or a Nudge saves each condition and says when it comes

```gherkin
Given a World with an Event without a condition, an Event with a stored condition that the page cannot make, and a Nudge without a name
When the author saves a Room, a count of Narrations and a condition on a Character, and takes them away again, and saves the name and Repeat of the other Event
Then the page says after each change when the engine brings the Event, and says that an Event without a condition comes at once
And the empty name box of the Nudge shows the name made from its key
And the stored condition that the page cannot make is shown and kept
When the author switches an Event to a Nudge and gives it a count of Narrations between two showings
Then the page says that only the author sees its name
And the switch asks to read the text again, and says that the repeat is gone
And a count that is no number is refused
```
