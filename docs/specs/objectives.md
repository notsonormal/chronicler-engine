# Feature Spec: Objectives

A World can hold Objectives that name the Objectives they need and the lore entries that serve as their material. Every Objective whose needed Objectives have ended can be current at the same time. The Swipe state stores each Objective's state (`waiting`, `current`, `done`, or `skipped`) and a Narration count for each current Objective.

When an Objective becomes current at a Message, `<ObjectiveStarted>` (naming the Objective and its keyed material) appends to the history stream at that Message. When an Objective ends (`done` or `skipped`) at a Message, `<ObjectiveEnded>` appends at that Message. After a history cut, `<ObjectiveStarted>` returns only while its Objective stays current and has keyed material. The directions of all current Objectives show in World order in an `<Objective>` block after the Author's Note under the plan lead-in. Due Trigger nudges follow `<Objective>` in a `<Nudge>` block. When a nudge Trigger names an Objective, its `every` repeat interval counts that Objective's Narrations.

An Objective ends through its `done_when` sentence (checked by the Objective check call) or through a named `done_by` Trigger. After a Narration, an event Narration, or a Retrigger, the Objective check runs concurrently with the Quantifier. It checks each `current` Objective with a `done_when` sentence. It also checks each `waiting` Objective with non-empty `needs` when every needed Objective is ended or `current` with a `done_when` sentence. An Objective behind a `waiting` Objective or a `current` `done_by` Objective stays unasked.

When Objective check marks an Objective done, the Swipe state stores its `quote` if given. `GET /debug/state` lists every Objective in World order with its state, its Narration count when current, and its `quote` when done. A Retry starts from the prior Swipe state, undoing completion and removing the quote. An Impersonate skips the Objective check call and ends no Objective. A `done_by` Trigger with an event Narration ends its Objective in the event Narration's Swipe state, so a failed event call ends nothing.

Endpoints:
- `POST /action`
- `POST /message/:id/swipe/:index`
- `POST /message/:id/swipe/new`
- `GET /debug/state`

## Scenarios

#### Scenario 1: The current Objective's direction comes after the Author's Note in a Narration and an event Narration, and no later direction shows

```gherkin
Given a Game in a World with the Objectives "arrive", "leave" and "end", material on "arrive", and an Author's Note
And a Trigger that fires on the first Action while "arrive" is current
When the client POST /action with command="look"
And the Game is no longer busy
Then the Narration call and the event Narration call hold the direction of "arrive" after the plan lead-in inside an <Objective> block after </AuthorsNote> and before <WritingStyle>
And both calls hold <ObjectiveStarted> with the material of "arrive" before <ConversationHistory>
And no call holds the direction of "leave" or "end" or <ObjectiveCheck>
And no Objective check call is made
And no Quantifier call holds a direction
```

#### Scenario 2: An Impersonate shows no direction, makes no Objective check call, and adds nothing to the count

```gherkin
Given a Game in a World whose current Objective is "arrive"
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then the Impersonate call holds no <Objective> block and no plan lead-in
And no Objective check call is made
And the debug state shows "arrive" as current with 0 Narrations, "leave" waiting, and "end" waiting
When the client POST /action with command="look"
And the Game is no longer busy
Then the debug state shows "arrive" as current with 1 Narration
```

#### Scenario 3: A `done_by` Trigger with an event Narration ends its Objective in the event Narration's Swipe state and emits lifecycle blocks

```gherkin
Given a Game whose Objective "arrive" has the event Trigger "knock_done" as its "done by" and "leave" needs "arrive"
When the client POST /action with command="listen"
And the Game is no longer busy
Then the Trigger "knock_done" has fired
And the event Narration call still holds the direction of "arrive"
And the debug state shows "arrive" as done, "leave" as current with 0 Narrations, and "end" waiting
When the client POST /action with command="cross the room"
And the Game is no longer busy
Then the Narration call holds <ObjectiveEnded> for "arrive" with status done
And the Narration call holds <ObjectiveStarted> for "leave" with its material
And the Narration call holds the direction of "leave" and not that of "arrive"
```

#### Scenario 4: A failed event call for a `done_by` Trigger leaves the Objective current

```gherkin
Given a Game whose Objective "arrive" has the event Trigger "knock_done" as its "done by"
When the client POST /action with command="listen" and the event Narration call fails
And the Game is no longer busy
Then the Trigger "knock_done" has not fired
And the debug state shows "arrive" as current with 1 Narration and "leave" waiting
When the client POST /action with command="listen again" and the event Narration succeeds
And the Game is no longer busy
Then the Trigger "knock_done" has fired
And the debug state shows "arrive" as done and "leave" as current with 0 Narrations
```

#### Scenario 5: A Trigger with `after` waits for that many Narrations of its Objective

```gherkin
Given a Game with two current Objectives "branch_a" and "branch_b"
And a Trigger that names "branch_a" with "after" 2 and a Trigger that names "branch_b" with "after" 3
When the client POST /action
Then neither Trigger has fired and no event Narration was written
When the client POST /action
Then only the Trigger for "branch_a" has fired and an event Narration was written
And the debug state shows both "branch_a" and "branch_b" as current with 2 Narrations
```

#### Scenario 6: A Retry starts from the prior Objective state

```gherkin
Given a Game where an immediate `done_by` Trigger ended "arrive" and made "leave" current
When the client POST /message/{id}/swipe/new on the last Message
And the Game is no longer busy
Then the Retry's Narration call holds the direction of "arrive" and not the material of "leave"
```

#### Scenario 7: A Scenario Swipe starts at its Objectives and marks needed Objectives done

```gherkin
Given a World whose first Scenario names no Objectives and whose second Scenario names "leave", which needs "arrive"
When a Game starts
Then the debug state shows "arrive" as current with 0 Narrations and "leave" waiting
When the client POST /message/{id}/swipe/1
Then the debug state shows "arrive" as done and "leave" as current with 0 Narrations
When the client POST /action
Then the Narration call holds the direction and material of "leave" and not the direction of "arrive"
```

#### Scenario 8: A World without Objectives shows none and adds no words to any call

```gherkin
Given a Game in a World with no Objectives
When the client POST /action with command="look"
And the Game is no longer busy
Then the debug state lists no Objectives
And no call holds <Objective>, <ObjectiveStarted>, <ObjectiveEnded>, or <ObjectiveCheck>
And no Objective check call is made
```

#### Scenario 9: An Objective check "yes" ends the Objective with its quote in the debug state, and a Retry undoes it

```gherkin
Given a Game in a World with an Objective "unlock_door" whose done_when sentence is "The player unlocked the iron door."
When the client POST /action with command="turn the key" and the Objective check call returns done true with a quote
And the Game is no longer busy
Then GET /debug/state reports "unlock_door" as done with that quote
And an objective_check LLM message row is stored without error
When the client POST /message/{id}/swipe/new on the last Message and the Objective check call returns done false
And the Game is no longer busy
Then GET /debug/state reports "unlock_door" as current with 1 Narration and no quote
```

#### Scenario 10: An Impersonate skips the Objective check call and leaves done_when Objectives current

```gherkin
Given a Game in a World with a current Objective "unlock_door" that has a done_when sentence
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then no Objective check call is made
And GET /debug/state reports "unlock_door" as current with 0 Narrations
```

#### Scenario 11: Objective check asks only the active frontier and skips waiting Objectives behind a `done_by` or `waiting` dependency

```gherkin
Given a Game in a World with Objectives "arrive" (`done_by` "knock_done"), "investigate" (`done_when`, needs "arrive"), "escape" (`done_when`, needs "investigate"), and "dawn" (`done_when`, needs "escape")
And an immediate Trigger "knock_done"
When the client POST /action with command="look"
And the Game is no longer busy
Then no Objective check call is made
And GET /debug/state reports "arrive" as done and "investigate" as current
When the client POST /action with command="reach the gate" and the Objective check call marks "escape" done
And the Game is no longer busy
Then one Objective check call is made
And its <ObjectiveCheck> block lists "investigate" and "escape" and omits "dawn"
And GET /debug/state reports "arrive" as done, "investigate" as skipped, "escape" as done, and "dawn" as current
```
