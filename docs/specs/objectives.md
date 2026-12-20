# Feature Spec: Objectives

A World can hold an ordered list of Objectives. One is current in a Game at a time. The direction of the current one shows in an `<Objective>` block after the Author's Note, with a plan lead-in. That lead-in states where the author wants the story to go, and that it has not happened unless the story above shows it. The Quantifier decides when an Objective with a "done when" sentence is done, and a Trigger named by `done_by` ends the others. The debug state shows the current Objective's key and its count of Narrations.

Endpoints:
- `POST /action`
- `POST /message/:id/swipe/:index`
- `POST /message/:id/swipe/new`
- `GET /debug/state`

## Scenarios

#### Scenario 1: The direction of the current Objective shows after the Author's Note in a Narration and an event Narration, and a later direction never shows

```gherkin
Given a Game in a World with the Objectives "arrive", "leave" and "end", and an Author's Note
And a Trigger that fires on the first Action while "arrive" is current
When the client POST /action with command="look"
And the Game is no longer busy
Then the Narration call and the event Narration call hold the direction of "arrive" after the plan lead-in inside an <Objective> block after the </AuthorsNote> block and before <WritingStyle>
And no call holds the direction of "leave" or "end"
And no Quantifier call holds a direction
```

#### Scenario 2: An Impersonate shows no direction, asks no question, and adds nothing to the count

```gherkin
Given a Game in a World whose current Objective has a "done when" sentence
When the client POST /action with command="/impersonate"
And the Game is no longer busy
Then the Impersonate call holds no <Objective> block and no plan lead-in
And the Quantifier call after it holds no done question
And the debug state shows the Objective "arrive" with 0 Narrations, even if the Quantifier answers that it is done
When the client POST /action with command="look"
And the Game is no longer busy
Then the debug state shows 1 Narration
```

#### Scenario 3: The Quantifier is asked only while the current Objective has a "done when", and a confirmed one makes the next current

```gherkin
Given a Game whose current Objective "arrive" has a "done when" sentence and whose next Objective "leave" has a "done by" Trigger
When the client POST /action with command="look" and the Quantifier answers that the Objective is not done
Then the Quantifier call holds the "done when" sentence and asks for objective_done
And the debug state shows "arrive" with 1 Narration
When the client POST /action and the Quantifier answers that the Objective is done
Then the debug state shows "leave" with 0 Narrations
When the client POST /action
Then the Narration call holds the direction of "leave" and not that of "arrive"
And the Quantifier call holds no question
And the Quantifier's answer that "leave" is done moves nothing
```

#### Scenario 4: A fired `done_by` Trigger ends the Objective, and its event Narration shows the next direction

```gherkin
Given a Game whose Objective "leave" has the Trigger "bolt_door" as its "done by"
When "leave" becomes current by the Quantifier's answer
Then the Trigger does not fire in that Action
When the client POST /action
And the Game is no longer busy
Then the Trigger "bolt_door" has fired
And the debug state shows "end" with 0 Narrations
And the event Narration call holds the direction of "end"
```

#### Scenario 5: A Trigger with `after` waits for that many Narrations of its Objective

```gherkin
Given a Game with a Trigger that names "arrive" and has "after" 2
When the client POST /action
Then the Trigger has not fired and no event Narration was written
When the client POST /action
Then the Trigger has fired and an event Narration was written
```

#### Scenario 6: A Retry undoes an advance and counts its Narration once

```gherkin
Given a Game where the second Action made "leave" current, after one Narration of "arrive"
When the client POST /message/{id}/swipe/new on the last Message and the Quantifier answers that the Objective is not done
Then the debug state shows "arrive" with 2 Narrations
And the Retry's Narration call holds the direction of "arrive"
```

#### Scenario 7: A Scenario Swipe starts at its Objective

```gherkin
Given a World whose first Scenario names no Objective and whose second Scenario names "leave"
When a Game starts
Then the debug state shows "arrive" with 0 Narrations
When the client POST /message/{id}/swipe/1
Then the debug state shows "leave" with 0 Narrations
When the client POST /action
Then the Narration call holds the direction of "leave"
```

#### Scenario 8: A World without Objectives shows none and adds no words to any call

```gherkin
Given a Game in a World with no Objectives
When the client POST /action with command="look"
And the Game is no longer busy
Then the debug state shows no Objective and no count
And no call holds an <Objective> block or a done question
```
