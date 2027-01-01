# Feature Spec: Objectives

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

#### Scenario 2: An Impersonate shows no Objective blocks, makes no Objective check call, and adds nothing to the count

```gherkin
Given a Game in a World whose current Objective is "arrive" with keyed material
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then the Impersonate call holds no <Objective>, <ObjectiveStarted>, or <ObjectiveEnded> block, no plan lead-in, and no Objective material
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
Given a Game with two current Objectives "branch_a" and "branch_b", where "branch_a" has a done_when sentence
And a Trigger that names "branch_a" with "after" 2 and a Trigger that names "branch_b" with "after" 3
When the client POST /action
Then neither Trigger has fired and no event Narration was written
When the client POST /action
Then only the Trigger for "branch_a" has fired and an event Narration was written
And the debug state shows both "branch_a" and "branch_b" as current with 2 Narrations
And the <Objective> block of the last Narration call holds the direction of "branch_a" before that of "branch_b"
And the Objective check ran after each Narration and after the event Narration
When the client POST /history/delete removes the event Narration
And the client POST /retrigger on the Narration that fired it and the Game is no longer busy
Then the Objective check ran once more, after the event Narration that the Retrigger wrote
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

#### Scenario 12: A failed Quantifier does not lose the answer of the Objective check

```gherkin
Given a Game with a current Objective that has a done_when sentence
And a Quantifier backend whose answers cannot be read
And an Objective check backend that marks the Objective done with a quote
When the client POST /action
And the Game is no longer busy
Then the Objective is done with that quote
And the Quantifier role is Degraded and the Objective check role is not
And the Job ends with no failure line
```

#### Scenario 13: A failed Objective check is tried once more and never fails the Job

```gherkin
Given a Game with a current Objective that has a done_when sentence
And an Objective check backend that twice fails, is cut off, or answers text that cannot be read
When the client POST /action
And the Game is no longer busy
Then the Objective check was asked twice
And the Objective stays current
And the Room follows the Quantifier's answer
And the Objective check role is Degraded and the Quantifier role is not
And the Job ends with no failure line

Given an Objective check backend whose first answer cannot be read and whose second marks the Objective done
When the client POST /action
And the Game is no longer busy
Then the Objective is done
And the Objective check role is not Degraded
```

#### Scenario 14: Only a `done` of true for an asked Objective marks it done

```gherkin
Given a Game whose Objective check asks "free_cassie" and "find_car"
When the answer holds "done" as the text "true" or the number 1, or a "done" of true for a key that was not asked
Then no Objective is done
When the answer marks "free_cassie" done twice
Then "free_cassie" is done with the quote of the first item
When the answer marks an asked Objective done with a blank quote, or a quote that is not text
Then the Objective is done with no quote
When the answer holds an item without a text key beside a good item
Then the whole answer is refused and no Objective is done
```

#### Scenario 15: A done Objective skips what it needs and then makes the next Objective current

```gherkin
Given a World where "b" needs "a", "c" needs "b", and "d" needs "c"
And a Game whose start names "a" and "b", so both are current
When the Objective check marks "c" done
Then "c" is done, "a" and "b" are skipped, and "d" is current
Given a Game where "a" is current and "b" needs "a"
When one answer of the Objective check marks both "a" and "b" done
Then both "a" and "b" are done
```

#### Scenario 16: A `done_by` Trigger with no event ends its Objective on the matching Narration

```gherkin
Given a current Objective "b" whose done_by Trigger has no event Narration
When the Trigger matches after a Narration
Then "b" is done in the Swipe state of that Narration
And the Objective that needs "b" is current
Given an Objective that became current in the Swipe state of a Narration, with a done_by Trigger that names this Objective and already matches
Then it stays current in that Swipe state
And the next Narration ends it
```

#### Scenario 17: The material of an Objective shows with the Objective and is not loaded lore

```gherkin
Given an Objective whose material is a keyed Lore entry that its direction also names
And the direction names a keyed Character and another keyed Lore entry that are not material
When the Objective becomes current
And the client POST /action
Then the narrator prompt holds the material inside <ObjectiveStarted> and not in <LoadedLore>
And the other named entries are loaded
When the Objective has ended and the client POST /action
Then the narrator prompt still holds <ObjectiveStarted> with the material before <ObjectiveEnded>
```

#### Scenario 18: After a history cut, only a current Objective with keyed material shows again

```gherkin
Given a Game whose history is cut past the Messages where its Objectives became current
And one current Objective with keyed material, one current Objective without material, and one Objective that has ended
When the client POST /action
Then the narrator prompt holds <ObjectiveStarted> for the first Objective, with its material under "Still active from earlier in the story"
And it holds no <ObjectiveStarted> for the other two
```

#### Scenario 19: The page of an Objective saves each field and takes an Event of no Objective

```gherkin
Given a World with two Objectives, one needing the other, and an Event and a Nudge of no Objective
When the client opens the page of the first Objective
Then it offers the Event and the Nudge under "Add an existing one"
And it offers to end it only by the judgement of the AI, because no Event belongs to it
When the client saves its Name, its Direction and "End condition: what has happened"
Then the stored Objective has each, and no other field of it changed
When the client adds the Event to it
Then the page lists the Event with when it comes, and offers it as the End condition
When the client chooses the Event as the End condition
Then the page has no field "End condition: what has happened"
And the delete question names the Event
When the client deletes the Objective
Then the Objective and the Event are gone, and the Nudge stays
```

#### Scenario 20: An Objective without an ending says so, and a new one can be given its ending

```gherkin
Given a World
When the client opens the New Objective dialog
Then it asks for the End condition too, which can stay empty
When the client creates an Objective without one
Then its page warns that nothing ends it and leads to the End condition, which shows "Choose how it ends"
And the list of parts and Story lines mark it with "No ending"
When the client creates an Objective with an End condition
Then the End condition is stored, and nothing says that it has no ending
```

#### Scenario 21: What can never come is flagged

```gherkin
Given two Objectives that need each other, and an Objective that needs another, each with an Event
And a repeating Event of no Objective that stands before the Event of a third Objective
When the client opens their pages and Story lines
Then the Objective of the circle and its box in Story lines say that it never starts, and its Event says that it never fires
And Story lines draws every need of the circle
And the Event of the Objective that waits comes "As soon as" that Objective starts
And the Event behind the repeating one says that it waits for as long as that one stays due
```
