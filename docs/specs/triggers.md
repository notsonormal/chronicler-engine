# Feature Spec: Triggers

Endpoints:
- `GET /fragment/worlds/:key/triggers/new`
- `GET /fragment/worlds/:key/triggers/:trigger_key/edit`
- `POST /worlds/:key/triggers`
- `POST /worlds/:key/triggers/:trigger_key`
- `POST /worlds/:key/triggers/:trigger_key/delete`
- `POST /worlds/:key/triggers/:trigger_key/move`
- `POST /events/trigger`
- `GET /screen?parts=ready-events`

## Scenarios

#### Scenario 1: The Trigger forms render the World's Characters, Rooms, and Trigger values

```gherkin
Given a seeded World with Characters and Rooms grouped by Region, and a stored Trigger
When the client requests GET /fragment/worlds/{key}/triggers/new
Then the response status is "200 OK"
And the form posts to /worlds/{key}/triggers
And the form holds an editable key input, the World's Characters, the condition operator options, a threshold input, the Room select with "Any Room" and Region groups, the repeat checkbox, the direction textarea, and an inline error slot
When the client requests GET /fragment/worlds/{key}/triggers/{trigger_key}/edit
Then the response status is "200 OK"
And the form posts to /worlds/{key}/triggers/{trigger_key}
And the key input is read-only and holds the Trigger's key
And the form pre-fills the stored name, Character, operator, threshold, Room, repeat state, and direction
When the client requests either opener for a missing World or missing Trigger
Then the response status is "404 Not Found" and renders no form
```

#### Scenario 2: Creating, editing, and deleting a Trigger updates the World and preview

```gherkin
Given a seeded World with a Character and a Room
When the client POST /worlds/{key}/triggers with key "hall_welcome", name "Hall Welcome", the Character, "at least" 1, that Room, repeat enabled, and a direction
Then the response is a 200 with an empty body
And GET /screen?parts=worlds&worlds_selection=world:{key}:triggers shows "Hall Welcome"
And GET /screen?parts=worlds&worlds_selection=world:{key}:trigger:hall_welcome shows the condition, direction, and key "hall_welcome"
When the client POST /worlds/{key}/triggers/hall_welcome with a changed name, condition, direction, repeat disabled, and another key in the body
Then the response is a 200 with an empty body
And the Trigger keeps its key "hall_welcome" and its position in the World
And its preview shows the updated name, condition, and direction
When the client POST /worlds/{key}/triggers/hall_welcome/delete
Then the response is a 200 with an empty body
And the Trigger no longer appears in the World's Triggers list
```

#### Scenario 3: Moving a Trigger reorders the World's list and updates the Triggers preview

```gherkin
Given a seeded World with two Triggers, "first_trigger" then "second_trigger"
When the client requests GET /screen?parts=worlds&worlds_selection=world:{key}:triggers
Then "first_trigger" renders before "second_trigger"
And the Move up control on "first_trigger" and the Move down control on "second_trigger" are disabled
When the client POST /worlds/{key}/triggers/second_trigger/move with direction "up"
Then the response is a 200 with an empty body
And GET /screen?parts=worlds&worlds_selection=world:{key}:triggers shows "second_trigger" before "first_trigger"
When the client POST /worlds/{key}/triggers/second_trigger/move with direction "down"
Then the response is a 200 with an empty body
And GET /screen?parts=worlds&worlds_selection=world:{key}:triggers shows "first_trigger" before "second_trigger"
```

#### Scenario 4: Trigger validation refuses bad keys, blank fields, duplicate keys, bad operators or thresholds, and fewer than 0 times

```gherkin
Given a seeded World with a Character and an existing Trigger "existing_trigger"
When the client POST /worlds/{key}/triggers with an empty key, an uppercase key, a key starting with a digit, a key over 64 characters, or the duplicate key "existing_trigger"
Then each response is a 400 naming the problem and writes nothing
When the client POST /worlds/{key}/triggers or POST /worlds/{key}/triggers/existing_trigger with a blank name, a blank direction, an empty Character, a missing or unknown operator, a missing, non-numeric, or negative threshold, or "fewer than" 0 times
Then each response is a 400 naming the field or condition and keeps the stored Triggers unchanged
When the client POST /worlds/{key}/triggers with "exactly" 0 times and again with "at least" 0 times
Then each response is a 200 with an empty body
```

#### Scenario 5: Editing, deleting, or moving a missing Trigger answers 404, and an invalid move answers 400

```gherkin
Given a seeded World with two Triggers, "first_trigger" then "second_trigger"
When the client sends an edit, delete, or move request for a Trigger key the World lacks, or for a missing World
Then each response is a 404 and writes nothing
When the client POST /worlds/{key}/triggers/first_trigger/move with direction "up"
And the client POST /worlds/{key}/triggers/second_trigger/move with direction "down"
And the client POST /worlds/{key}/triggers/first_trigger/move with direction "sideways"
Then each response is a 400 and keeps "first_trigger" before "second_trigger"
```

#### Scenario 6: Saving a Trigger with a missing Character or Room keeps it and flags it

```gherkin
Given a seeded World with a Trigger whose Character and Room are not in the World
When the client requests GET /fragment/worlds/{key}/triggers/{trigger_key}/edit
Then the form shows the missing Character and Room selected and shows a "never fires" flag banner
When the client POST /worlds/{key}/triggers/{trigger_key} keeping that missing Character and Room with an updated direction
Then the response is a 200 with an empty body
And GET /screen?parts=worlds&worlds_selection=world:{key}:trigger:{trigger_key} keeps the missing Character and Room and flags them as never firing
```

#### Scenario 7: An edited one-time Trigger that a Game already fired does not fire again there

```gherkin
Given a Game in a World with a one-time Trigger that matches on the first Action
When the client POST /action
And the Game is no longer busy
Then the story log holds an event Narration from that Trigger
When the client POST /worlds/{key}/triggers/{trigger_key} changing its condition to "at least" 0 times, its name, and its direction while keeping repeat off
Then the response is a 200 with an empty body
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
When the client POST /worlds/{key}/triggers/second_match/move with direction "up"
Then the response is a 200 with an empty body
When the client POST /action
And the Game is no longer busy
Then the new event Narration uses "second_match"
```

#### Scenario 9: Editing a Trigger keeps its Objective and its `after` count

```gherkin
Given a World with a Trigger that names the Objective "arrive", has "after" 2, a Region and loads
When the client POST /worlds/{key}/triggers/{trigger_key} with a changed name and direction
Then the response is a 200 with an empty body
And the stored Trigger still names "arrive" and still has "after" 2
And the stored Trigger keeps its Region and its loads
When the client POST /worlds/{key}/triggers/{trigger_key} with a Room
Then the stored Trigger holds that Room and no Region
```

#### Scenario 10: Editing a nudge Trigger keeps its `nudge` and `every` interval

```gherkin
Given a World with a Trigger that holds a `nudge`, an `every` interval of 3, an Objective, and an `after` count
When the client POST /worlds/{key}/triggers/{trigger_key} with changed condition fields and form direction text
Then the response is a 200 with an empty body
And the stored Trigger keeps its `nudge`, its `every` interval of 3, its Objective, its `after` count, and no event `narration`
```

#### Scenario 11: A nudge shows once or every N Narrations, repeats on Retry, and stays out of Options and Impersonate

```gherkin
Given a Game in a World with a current Objective, a one-shot nudge Trigger without `every`, and a repeating nudge Trigger with `every` 3
When the client POST /action for Narration 1
And the Game is no longer busy
Then the Narrator prompt holds both nudges inside <Nudge> after </Objective> and before <WritingStyle>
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
When the client requests GET /screen?parts=worlds&worlds_selection=world:{key}:triggers
Then the Move up control is disabled on "arrive_first", "free_first", and "arrive_note"
And the Move down control is disabled on "arrive_second", "free_second", and "arrive_hint"
When the client POST /worlds/{key}/triggers/arrive_second/move with direction "up"
Then the response is a 200 with an empty body
And "arrive_second" and "arrive_first" have changed places, past the Nudge between them
And every other Trigger keeps its place
When the client POST /worlds/{key}/triggers/arrive_hint/move with direction "up"
Then "arrive_hint" and "arrive_note" have changed places
And the Events keep theirs
When the client POST /worlds/{key}/triggers/free_first/move with direction "up"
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
