# Feature Spec: Autoplay

Endpoints:
- `POST /autoplay` (the start, with the form field `cycles`)
- `POST /status/reset-busy` (the stop)
- `POST /games/:id/settings` (the Save of the Game settings, refused while a run holds the Game)
- `GET /fragment/games/:id/settings` (the Game settings form)
- `GET /screen?parts=status-display` (the status display)

An Autoplay **run** plays the Persona by itself. It starts ordinary Jobs one after the other: an `/impersonate` Job, then a Continue Job that answers the Input the first one wrote. When the last Narration offers Options, the run picks the first Option instead of writing an Impersonate Input. The run holds its Game from its start until it ends, also between two Jobs. When the budget or an accept that cannot read a record ends the run, that accept lets go of the Game.

A **cycle** ends when a Job of the run ends without a failure line and leaves the story on a Narration. So a Continue Job answers an Input. Or the event Narration of a Trigger answers it, when the Trigger fires in the Job that wrote the Input. The **budget** is the number of cycles: it counts the answered Inputs of the run.

The next Job of a run is picked by the first of these rules that applies. This rule also picks the first Job.

- A Continue, when the last Message is an Input.
- An Action whose text is the raw text of the first Option, when the dock offers Options. This is the Action that a click on that Option sends. Every turn that offers Options uses the first one.
- An Impersonate, in every other case. So a Game with the always-on Options toggle off, and a Game whose Options run failed, impersonate.

A run ends for one of these reasons:

- A stop.
- A reset or a delete of the Game.
- The budget.
- A Job of the run that ends with a failure line.
- An accept that cannot read a record of the Game.

A failed Options run and a fallback of the Quantifier do not stop it.

The status display of a Game that a run holds answers the status `autoplay` with the label `Autoplay: cycle <cycle>/<budget> <step label>` while a Job runs, and `Autoplay: cycle <cycle>/<budget>` between two Jobs. The cycle is the number of the cycle that is in progress. The step labels are the ones of Scenario 39.1 of `docs/specs/dashboard.md`.

## Scenarios

#### Scenario 41.1: A run on a fresh Game plays its cycles and the Game is then idle

```gherkin
Given a Game whose story log holds only its opening Narration
When the client POST /autoplay with cycles=2
Then the response is 200 with an empty body
When the run ends
Then the story log holds, after the opening Narration, an Impersonate Input, a Narration, an Impersonate Input and a Narration, in this order
And the Game is idle
And the narrator call of each Continue Job carries the Impersonate Input that it answers
```

#### Scenario 41.2: A run whose last Message is an unanswered Input starts with a Continue

```gherkin
Given a Game whose last Message is an Impersonate Input with no Narration after it
When the client POST /autoplay with cycles=1
And the run ends
Then the first Job of the run is a Continue Job, with no Impersonate call
And the story log holds a Narration after that Input
And the Game is idle
```

#### Scenario 41.3: A Trigger that fires in a Continue Job adds its event Narration to the cycle

```gherkin
Given a Game whose analysis of a Continue Job fires a Trigger
When the client POST /autoplay with cycles=2
And the run ends
Then the story log holds the Impersonate Input, the Narration and the event Narration of the Trigger of the first cycle
And the second Impersonate Input and the second Narration follow the event Narration
And the run made two Impersonate Jobs and two Continue Jobs
And the Game is idle
```

#### Scenario 41.4: A failed narrator call ends the run and its failure line stays

```gherkin
Given a Game whose narrator call of the Continue Job fails
When the client POST /autoplay with cycles=3
And the run ends
Then the story log holds the Impersonate Input and no Narration of the run
And the status display answers with the failure line of that Job
And the Game is not busy
And no further Job of the run starts
```

#### Scenario 41.5: A failed Options run writes its Options failure and the run goes on

```gherkin
Given a Game whose World has the always-on Options toggle
And an Options run that fails at the end of each Continue Job
When the client POST /autoplay with cycles=2
And the run ends
Then the story log holds both cycles
And the run made two Impersonate Jobs, since no Option was offered
And the dock shows the Options failure of the failed Options run
And the Game is idle
```

#### Scenario 41.32: A Narration that offers Options is answered with the first Option as an Action

```gherkin
Given a Game whose World has the always-on Options toggle
And an Options run after each Narration that offers "Search the desk", "Question the guard" and "Leave the hall", in this order
When the client POST /autoplay with cycles=2
And the run ends
Then the story log holds, after the opening Narration, an Impersonate Input, a Narration, the Input "Search the desk" and a Narration, in this order
And the run made one Impersonate Job, one Continue Job and one Action Job, with no second Impersonate call
And the Game is idle
```

#### Scenario 41.33: A run whose last Message is a Narration with offered Options starts with the first Option

```gherkin
Given a Game whose World has the always-on Options toggle
And a Game whose last Message is a Narration that offers "Search the desk", "Question the guard" and "Leave the hall", in this order
When the client POST /autoplay with cycles=1
And the run ends
Then the first Job of the run is an Action Job, with no Impersonate call
And the story log holds, after that Narration, the Input "Search the desk" and a Narration
And the Game is idle
```

#### Scenario 41.6: A stop during a Job of a run ends the run

```gherkin
Given a run whose first Job is held at its narrator call
When the client POST /status/reset-busy
Then the stop answers "reset"
And the Game is idle at once
When the Job's model answer arrives after the stop
Then the story log holds no Message of the run
And no further Job of the run starts
And the client can start a Job on the Game
```

#### Scenario 41.7: A stop between two Jobs of a run ends the run

```gherkin
Given a run between its first Job and its second Job
When the client POST /status/reset-busy
Then the stop answers "reset"
And the status display answers the status "idle"
When the run comes to its next Job
Then the story log holds the Impersonate Input of the first Job and nothing after it
And no further Job of the run starts
And the client can start a Job on the Game
```

#### Scenario 41.9: A budget that is 0, above 100, or no whole number answers 400

```gherkin
Given a Game with no Job
When the client POST /autoplay with cycles=0
Then the response status is 400
And the Game is idle

When the client POST /autoplay with cycles=101
Then the response status is 400
And the Game is idle

When the client POST /autoplay with cycles=many
Then the response status is 400
And the Game is idle

Given a Game whose Job is held at its narrator call
When the client POST /autoplay with cycles=0
Then the response status is 400
And that Job goes on
```

#### Scenario 41.31: A budget of 100 starts a run

```gherkin
Given a Game with no Job
When the client POST /autoplay with cycles=100
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 1/100 Writing an Impersonate Input…" while the first Job is at its narrator call
```

#### Scenario 41.10: A start with no `cycles` field runs with a budget of 10

```gherkin
Given a Game with no Job
When the client POST /autoplay with no cycles field
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 1/10 Writing an Impersonate Input…" while the first Job is at its narrator call
```

#### Scenario 41.11: While a run holds the Game, every story write is refused, also between two Jobs

```gherkin
Given a Game whose last Message is a Narration with two Swipes
And a run between its first Job and its second Job
When the client POST /action with command="look"
And the client POST /swipe/new
And the client switches to the other Swipe of the last Message
And the client POST /history/:id with a new text
And the client POST /history/delete
Then each response status is 409
And each response body carries "Still thinking..."
And the story log is as it was when the pause began
```

#### Scenario 41.12: A Job before Send frees or a run refuses a Save of the Game settings

```gherkin
Given a Game with a Display name, a Narrator Mode, a Perspective, a Tense and four preset selections
And a run between its first Job and its second Job
When the client POST /games/:id/settings with another Display name, another Perspective and Tense, and the other mode
Then the response status is 409
And the response body carries "Still thinking..."
And the Game's Display name and Game settings are as they were
When the client POST /status/reset-busy
And the run comes to its next Job
And the client POST /games/:id/settings with another Display name, another Perspective and Tense
Then the Game's Display name, Perspective and Tense are the new ones

Given a plain Job held before Send frees at its narrator call
When the client POST /games/:id/settings with another Display name and another Perspective
Then the response status is 409
And the response body carries "Still thinking..."
And the Game's Display name and Game settings are as they were
When the active narration steps finish and the Job is held in its post-Quantifier tail
And the client POST /games/:id/settings with another Display name, another Perspective and another Tense
Then the response status is 200
And the Game's Display name, Perspective and Tense are the new ones
```

#### Scenario 41.13: The status display answers with the progress while a run holds the Game

```gherkin
Given a run with cycles=2 on a Game
When the Impersonate Job of the first cycle is at its narrator call
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 1/2 Writing an Impersonate Input…"
When the Continue Job of the first cycle is at its narrator call
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 1/2 Generating narration…"
When the Impersonate Job of the second cycle is at its narrator call
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 2/2 Writing an Impersonate Input…"

Given a run between its first Job and its second Job
When the client requests GET /screen?parts=status-display, GET /debug/is_busy and GET /debug/state
Then the status display answers the status "autoplay" with the label "Autoplay: cycle 1/2"
And the debug response body is "true"
And the debug state reports the status "Busy", with no step
```

#### Scenario 41.14: A run goes on when the client switches the active Game

```gherkin
Given a run whose first Job is held at its narrator call
When the client creates a second Game, which becomes the active Game
And the Job's model answer arrives
And the run ends
Then the story log of the first Game holds the Messages of the run
And the story log of the second Game holds its opening Narration only
```

#### Scenario 41.15: A reset of the Game ends its run

```gherkin
Given a run whose first Job is held at its narrator call
When the client POST /reset
And the Job's model answer arrives after the reset
And the run ends
Then the new Game's story log holds its opening Narration only
And the status display answers the status "idle"
And no further Job of the run starts
```

#### Scenario 41.16: A delete of the Game ends its run

```gherkin
Given a run on a Game that is not the active Game, whose first Job is held at its narrator call
When the client POST /games/:id/delete for that Game
And the Job's model answer arrives after the delete
And the run ends
Then no further Job of the run starts
```

#### Scenario 41.17: The end of a stopped run does not release the run that started after it

```gherkin
Given a run A whose first Job is held at its narrator call
And the client stopped run A
And the client started a run B on the same Game, whose first Job is held at its narrator call
When the model answer of run A arrives
And run A ends
Then the status display answers with the progress of run B
And a typed Action answers 409 with "Still thinking..."
When the model answer of run B arrives
And run B ends
Then the story log holds the Messages of run B's budget
And the Game is idle
```

#### Scenario 41.18: While a Job or a run holds the Game, the story log and the options dock render their story-changing controls disabled

While any Job or Autoplay run holds the Game, the story log renders its story-changing controls disabled, and the server refuses story writes while busy. Before Send frees (including Draft Jobs, `/options`, and `/impersonate`), the options dock and Game settings Save also render disabled. Once a Narration Job frees Send for post-Quantifier Options or write ahead, the options dock and Game settings Save render enabled. Story-log controls still stay disabled (Scenario 46.18 of `docs/specs/story_memory.md`). An Autoplay run writes the story by itself (owner, Q4), so the story log, the options dock, and Game settings Save render disabled. Scenarios 41.18 to 41.22 of `docs/specs/autoplay.md` test this rule.

```gherkin
Given a Game whose last Message is a Narration with two Swipes, the second one active
And an offered set of options in the dock
When the client GET /screen?parts=story-log and GET /screen?parts=options-dock
Then no Edit, Delete, Previous swipe, Retry or Rewrite control carries the `disabled` attribute
And no option button carries the `disabled` attribute

Given a run that holds the Game before its first Job
When the client GET /screen?parts=story-log and GET /screen?parts=options-dock
Then every Edit, Delete, Previous swipe, Retry and Rewrite control carries the `disabled` attribute
And every option button carries the `disabled` attribute
And the entries and their text are as before

When the client POST /status/reset-busy
And the client GET /screen?parts=story-log and GET /screen?parts=options-dock
Then none of those controls carries the `disabled` attribute

Given a plain Job at its narrator call
When the client GET /screen?parts=story-log
Then every Edit, Delete, Previous swipe, Retry and Rewrite control carries the `disabled` attribute
```

#### Scenario 41.19: The Games fragment marks a Game that a run holds

```gherkin
Given two Games, with the second one active
And a run that holds the Game before its first Job on the first Game
When the client GET /screen?parts=games
Then the item of the first Game carries a `.run-badge` and a `data-run-held`
And the item of the active Game carries no `.run-badge` and no `data-run-held`

Given a run that holds the Game before its first Job on the active Game
When the client GET /screen?parts=games
Then the item of the active Game carries a `.run-badge` and a `data-run-held`
```

#### Scenario 41.20: While a run holds the Game, its Game settings form renders Save disabled with the reason

```gherkin
Given a run between its first Job and its second Job on the active Game
When the client GET /fragment/games/{game_id}/settings
Then the Save control of the form carries the `disabled` attribute
And the form shows "A generation or an Autoplay run holds this Game. Stop it to save." (`game-settings-held`)
And the Display name field and the Game settings fields are not disabled

When the client POST /status/reset-busy
And the client GET /fragment/games/{game_id}/settings
Then the Save control does not carry the `disabled` attribute
And `game-settings-held` is hidden
```

#### Scenario 41.21: A Trigger that fires in an Impersonate Job answers the Input and ends the cycle

```gherkin
Given a Game whose analysis of an Impersonate Job fires a Trigger
When the client POST /autoplay with cycles=2
And the run ends
Then the story log holds, after the opening Narration, the first Impersonate Input, the event Narration of the Trigger, the second Impersonate Input and a Narration, in this order
And the event Narration ends the first cycle, so the run ends after two cycles
And the run made three Jobs: two Impersonate Jobs and one Continue Job
And the Game is idle
```

#### Scenario 41.22: While a run holds the Game, the Retrigger and Next swipe controls render disabled

```gherkin
Given a Game whose last Message is an Impersonate Input whose event Narration failed
And a run that holds the Game before its first Job
When the client GET /screen?parts=story-log
Then the Retrigger control carries the `disabled` attribute

When the client POST /status/reset-busy
And the client GET /screen?parts=story-log
Then the Retrigger control does not carry the `disabled` attribute

Given a Game whose last Message is a Narration with two Swipes, the first one active
And a run that holds the Game before its first Job
When the client GET /screen?parts=story-log
Then the Next swipe control carries the `disabled` attribute

When the client POST /status/reset-busy
And the client GET /screen?parts=story-log
Then the Next swipe control does not carry the `disabled` attribute
```

#### Scenario 41.23: A run whose accept cannot read a record ends with the failure line of that record

```gherkin
Given a Game whose story the engine cannot read
When the client POST /autoplay with cycles=2
And the run ends
Then the status display answers with the failure line of the unreadable story
And the Game is not busy
And no model call is made

Given a Game whose start state the engine cannot read
When the client POST /autoplay with cycles=2
And the run ends
Then the status display answers with the failure line that names the start state
And the Game is not busy
And no model call is made
```

#### Scenario 41.24: A run whose Quantifier fails plays its whole budget

```gherkin
Given a Game whose Quantifier call fails at each attempt
When the client POST /autoplay with cycles=2
And the run ends
Then the story log holds, after the opening Narration, an Impersonate Input, a Narration, an Impersonate Input and a Narration, in this order
And the Game is idle
```

#### Scenario 41.25: While a run holds the Game, the action controls render Send and Autoplay disabled and Stop present

```gherkin
Given a run that holds the Game before its first Job on the active Game
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn, #more-actions-btn and #autoplay-btn carry the disabled attribute
And the autoplay-controls answer holds #stop-btn, which posts to /status/reset-busy
And the send answer holds no #stop-btn

When the client POST /status/reset-busy
And the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn, #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And the autoplay-controls answer holds no #stop-btn
```

#### Scenario 41.26: The run that a stop ended does not start a Job on the Game of the run that started after it

```gherkin
Given a run A between its first Job and its second Job
And the client stopped run A
And the client started a run B on the same Game, which waits before its first Job
When run A comes to its next Job
And run A ends
Then no Job of run A starts
And no further model call is made
And the status display answers with the progress of run B
When run B goes on
And run B ends
Then the story log holds the Input of run A's first Job and the Narration of run B that answers it
And the Game is idle
```

#### Scenario 41.27: An Action after a stop between two Jobs keeps its Game from the stopped run

```gherkin
Given a run between its first Job and its second Job
And the client stopped the run
And the client sent an Action whose Job is held at its narrator call
When the run comes to its next Job
And the run ends
Then the status display answers the label of the Job of the Action
When the model answer of the Job of the Action arrives
Then the story log holds the Narration of the Job of the Action
And the Game is idle
```

#### Scenario 41.28: A run on a Game that holds an old failure line plays its whole budget and clears the line

```gherkin
Given a Game whose last Job, of the Action "look", failed at its narrator call
When the client POST /autoplay with cycles=1
And the run ends
Then the story log holds no Input "look", since the failed Job stored nothing
And the story log holds the Impersonate Input of the run and the Narration that answers it
And the status display answers Ready
And the status display answers with no failure line
```

#### Scenario 41.29: A failed Impersonate Job ends the run and stores nothing of its cycle

A failed Continue Job keeps the Impersonate Input of its cycle (Scenario 41.4 of `docs/specs/autoplay.md`), and the next run narrates it (Scenario 41.2 of `docs/specs/autoplay.md`).

```gherkin
Given a Game whose narrator call of the Impersonate Job fails
When the client POST /autoplay with cycles=3
And the run ends
Then the story log holds no Message of the run
And the status display answers with the failure line of that Job
And no further Job of the run starts
```

#### Scenario 41.30: While a run holds the Game, a Save of the Game settings is refused before preset checks

```gherkin
Given a Game held by a running Autoplay run in Novel Mode
When the client POST /games/{id}/settings switching to Interactive Fiction with a Novel-only preset
Then the response status is 409 ("Still thinking..."), not a 400 preset error
```
