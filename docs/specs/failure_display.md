# Feature Spec: Failure Display

Endpoints:
- `POST /action`
- `POST /autoplay`
- `POST /status/reset-busy`
- `POST /reset`
- `POST /games/:id/delete`
- `GET /screen?parts=header`
- `GET /screen?parts=failure-banner`
- `GET /screen?parts=settings`
- `GET /screen?parts=status-display`

## Scenarios

### Header health

#### Scenario 1: A degraded role raises the failure banner and clears on recovery

```gherkin
Given an Initial Game whose newest Quantifier attempt carries an error message
When the client GET /screen?parts=failure-banner
Then the response carries a failure banner naming the Quantifier and its failure effect
And that Role's banner line carries a dismiss control identifying the Role and that failed call
And the banner states that role health covers every game
And the banner's Details disclosure lists each role with the backend and model of its newest attempt
And a role whose newest attempt succeeded reads as a success
And a role with no recorded attempt reads as having no calls
And the raw failure text is reachable only inside that disclosure
When a later Quantifier attempt succeeds and the client GET /screen?parts=failure-banner again
Then the response carries no failure banner
```

#### Scenario 2: A degraded Event role raises the banner and leaves the Connections marker empty

```gherkin
Given an Initial Game whose newest Event Narration attempt carries an error message
When the client GET /screen?parts=failure-banner
Then the response carries a failure banner naming the Event role and its failure effect
And its Details disclosure lists the Event role with that raw failure text
When the client GET /screen?parts=settings
Then the Connections sub-tab's warning marker stays empty
```

#### Scenario 3: The failure banner marks only a failed role as degraded

```gherkin
Given an Initial Game whose newest Quantifier attempt carries an error message
And whose newest Narrator attempt succeeded
When the client GET /screen?parts=failure-banner
Then the failure banner carries a dismissible line for the Quantifier and none for the Narrator
And the Details disclosure marks the Quantifier row as degraded
And it marks no other row as degraded
```

#### Scenario 4: The header carries the game name only, and the Settings panel renders its own role health

```gherkin
Given a client showing the dashboard, with a role whose newest attempt failed
When the client GET /screen?parts=header
Then the response carries the game name
And the response carries no failure banner and no health cell
And the response carries no out-of-band swap
When the client GET /screen?parts=settings
Then the response carries a health cell for each role row, with no out-of-band swap
And the failed role's cell reports it as Degraded with the failed call timestamp, backend, and model, its raw failure text behind Details, no story effect, and no Clear button
And the response carries the Connections sub-tab's warning marker, which is present
When a later attempt for that role succeeds
And the client GET /screen?parts=settings again
Then the cell reports the role as Healthy
And the marker is empty
```

### Generation errors

#### Scenario 5: A generation error clamps to one line with the raw text in the disclosure

```gherkin
Given a Game whose last generation failed with a raw transport message
When the client GET /screen?parts=status-display
Then the response carries data-status "failed" and one short user-facing line
And the raw transport message is reachable only inside the response's disclosure
```

#### Scenario 6: A failure kind picks its own clamped line

```gherkin
Given a Game whose last generation failed because its prompt preset is missing
When the client GET /screen?parts=status-display
Then the response carries the missing-data line that names the preset, not the line for an unnamed failure
And the raw text naming the missing preset is reachable only inside the response's disclosure
```

#### Scenario 7: A spent token budget clamps to its own line with the counts in the disclosure

```gherkin
Given a Game whose last generation failed because the model spent its whole token budget before writing an answer
When the client GET /screen?parts=status-display
Then the response carries the spent-token-budget line, not the unreadable-answer line or the line for an unnamed failure
And that line says the model's reasoning spent the budget and gives no instruction
And the raw text naming the completion and reasoning token counts is reachable only inside the response's disclosure
```

#### Scenario 8: An empty answer keeps its own line and saves no text

```gherkin
Given a Game whose narrator call answers with empty text
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the empty-answer line, not the unreadable-answer line
And the story log holds no Narration of that Action
When the client GET /screen?parts=settings
And the client GET /screen?parts=failure-banner
Then the Narrator role row reports Degraded with the recorded empty-answer error
And the failure banner names the Narrator
```

#### Scenario 9: A contradiction after the text keeps the text and names its own line

```gherkin
Given a narrator backend that answers the narration prompt
And a state that names a Room that the World does not hold once the text is saved
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the contradiction line
And the story log holds that Action's Narration text
And the raw internal message appears once, inside that response's disclosure
```

#### Scenario 10: A failed save keeps its own line and saves nothing of the Action

```gherkin
Given a running Job whose Narration call is held
And the storage fails the write of a Narration's text while the call is held
When the call is released and the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the save-failed line, not the line for an unnamed failure
And the raw storage error is reachable only inside the response's disclosure
And the story log holds neither that Action's Input nor a Narration of that Action, since the Input and its Narration are saved together
```

#### Scenario 11: A prompt too long for the connection keeps its own line

```gherkin
Given a Game whose narration connection holds a context window too small for the system prompt and the fixed input budget
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the prompt-too-long line, not the line for an unnamed failure
And the raw context-overflow message is reachable only inside the response's disclosure
And the story log holds no Narration of that Action
```

#### Scenario 12: A Narration Connection with no API key shows the missing-key line

```gherkin
Given a Game whose Narration Connection needs an API key, has none, and uses another address than its provider's default
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the missing-key line naming the Connection and setting the key in Settings, not the line for an unnamed failure
And the full raw text is reachable only inside the response's disclosure

Given a Game whose Narration Connection needs an API key, has none, and uses its provider's default address
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the missing-key line naming the Connection and its environment variable, not the line for an unnamed failure
And the full raw text is reachable only inside the response's disclosure
```

#### Scenario 13: An unreadable Game record while a Narration call is held ends the Job with a failure line

```gherkin
Given a running Job whose Narration call is held
And the Game's record becomes unreadable while the call is held
When the call is released and the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the missing-data line that names the Game
And the raw storage message is in the response's disclosure
And the Quantifier is not asked
And the story log holds the Narration of that Action beside the opening
```

#### Scenario 14: A read that fails in a Job shows the missing-data line with the name of its record

```gherkin
Given a Game whose Job reads the record of one row of the Examples table below
And the read fails
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the missing-data line that names the record of that row
And the status response does not carry the save-failed line
And the raw storage error is reachable only inside the response's disclosure
And the story log holds the Narrations of that row

Examples:
| Read that fails | Record in the line | Narrations in the story log |
| the story entries, after the Narration call | the story | the opening and the Narration of the Action |
| the Swipe state of the start, after the Narration call | the start state | the opening only |
| the Swipe state of the saved text, after the analysis call | the saved state | the opening and the Narration of the Action |
| the World, at the first step | the world | the opening only |
| the Story memory entries, before the Narration call | the story | the opening only |
```

#### Scenario 15: A start state that cannot be read fails the request with the missing-data line

```gherkin
Given a Game whose last Narration records an event, and whose start state cannot be read
When the client sends the request of one row of the Examples table below
Then the response is 500
And the second line of the body is the missing-data line that names the start state
And the response does not carry the raw storage error
And no model is called
And the Game is idle
When the client GET /screen?parts=status-display
Then the status response carries the same line
And the raw storage error is reachable only inside the response's disclosure
And the story log and its Swipes are unchanged

Examples:
| Request |
| POST /action with command="look" |
| POST /swipe/new on the last Narration |
| POST /retrigger on the last Narration |
```

#### Scenario 16: A missing preset of the Narrator or of a hook shows the missing-data line that names the preset

```gherkin
Given a Game whose preset for the kind of one row of the Examples table below is not in the library
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the missing-data line that names the preset
And the raw text naming the missing preset is reachable only inside the response's disclosure
And the story log holds the Narrations of that row
And the Quantifier is not asked

Examples:
| Missing preset | Narrations in the story log |
| the Narrator's | the opening only |
| the Quantifier's | the opening and the Narration of the Action |
```

#### Scenario 17: A failed state update shows the contradiction line and keeps the text

```gherkin
Given a Game whose storage fails the write of a state update
And a narrator backend that answers the narration prompt
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the contradiction line, not the save-failed line
And the raw storage error is reachable only inside the response's disclosure
And the story log holds that Action's Narration text
```

#### Scenario 18: A failure line that cannot be saved leaves the Game idle with no failure line

```gherkin
Given a running Job whose Narration call is held
And the storage fails the write of the failure line while the call is held
And the narrator call fails
When the call is released and the Job ends
And the client GET /screen?parts=status-display
Then the status display answers Ready with no failure line
And the story log holds neither that Action's Input nor a Narration of that Action
And the log names the failed write
```

#### Scenario 19: A Job panic saves the internal-error failure line, frees the Game, and keeps what the Job saved before the panic

```gherkin
Given a Game whose narrator call panics with an error message
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and "The engine failed with an internal error."
And the line does not name the Action
And the panic message is reachable only inside the response's disclosure
And the Game is idle
And the story log holds neither that Action's Input nor a Narration of that Action

Given a Game whose Autoplay run reaches a Job whose narrator call panics with an error message
When the client POST /autoplay with cycles=2
And the run ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and "The engine failed with an internal error."
And the panic message is reachable only inside the response's disclosure
And the Game is idle
And the story log holds no Message of that panicked Job
```

#### Scenario 20: HTTP 401, 402, 403, and 429 answers from the provider show cause-specific failure lines

```gherkin
Given a Game whose narrator call receives the HTTP status of one row of the Examples table below
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and the line of that row
And the line does not say "not sent"
And the provider's response detail is reachable only inside the response's disclosure
And the story log holds neither that Action's Input nor a Narration of that Action

Examples:
| HTTP status | Line |
| 401 | The API key was refused. Check it in Settings. |
| 403 | The API key was refused. Check it in Settings. |
| 402 | The provider reports no credit left. |
| 429 | Too many requests. Wait a moment and try again. |
```

#### Scenario 21: Unusable or cut Quantifier answers mark the Quantifier Degraded until a usable reading succeeds

```gherkin
Given a Game with a Character present in the current Room
And a narrator backend that answers with Narration text
And a quantifier backend whose first attempt hits the output token limit before finishing and whose second attempt answers either with plain text or by hitting the output token limit again
When the client POST /action with command="look"
And the Job ends
Then the Quantifier was asked twice
And the status response is Ready
And the Room and the Characters present are kept
When the client GET /screen?parts=settings
And the client GET /screen?parts=failure-banner
Then the Quantifier role row reports Degraded with an error on that call
And the failure banner names the Quantifier
When a later Action runs whose Quantifier returns a valid JSON empty Character list or another usable reading
Then the Room and the Characters present update to the usable reading and the Quantifier role row returns to Healthy with no failure banner
```

#### Scenario 22: A stopped Job's late answer does not move Role health, while a live tail Job's call does

```gherkin
Given an Initial Game with a Healthy Narrator and a running Job whose Narrator call is held
When the client POST /status/reset-busy, POST /reset, or (after switching away) POST /games/:id/delete
And the held Narrator call returns an error
Then the Narrator role row remains Healthy and no failure banner is raised
Given a running Job in the Options step that moves into the tail when an early Action sends
When the tail Job's held call finishes with an error
Then that Role's newest recorded call records the failure
```

#### Scenario 23: Pruning keeps each Role's newest call row so a rare Role stays visible

```gherkin
Given an app state with a recorded failed call for a rare Role
When busy Roles record more than the retention limit of newer calls
Then the rare Role's newest call row remains in storage
And the failure banner and settings continue to report that rare Role as Degraded until that Role records a succeeding call
```

#### Scenario 24: A failed call record write logs a warning and preserves the Job's original failure line

```gherkin
Given a running Job whose Narrator call fails or returns empty text
And storage fails the write of that call's LLM message row
When the Job ends
And the client GET /screen?parts=status-display
Then the status response still carries the Narrator call's original failure line, not a save-record failure
```

#### Scenario 25: A call that runs past the call timeout clamps to its own line with the times in the disclosure

```gherkin
Given a Game whose narrator call runs past the call timeout of its Connection: 180 seconds, given up after 181
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and the line "The language model took too long to answer.", not the line for an unreachable model
And the raw text naming the timeout and the elapsed seconds is reachable only inside the response's disclosure
```

#### Scenario 26: A failure line from an earlier Job's tail shows after a newer Job ends, and that end does not clear it

```gherkin
Given a World with the always-on toggle on and an options agent
And the first Job's Options call is held after its Narration and Quantifier finish
And that Options call panics when it is released
When the client sends a second POST /action with command="listen" while its narrator call is held
Then the status display shows the step of the second Job
When the narrator call of the second Job answers and the second Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and "The engine failed with an internal error."
And the story log holds the Input and the Narration of both Jobs
```

#### Scenario 27: A panic after the text save keeps the saved text and saves the internal-error failure line, also in the tail

```gherkin
Given a Game whose Quantifier call panics with an error message
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and "The engine failed with an internal error."
And the line does not name the Action
And the panic message is reachable only inside the response's disclosure
And the Game is idle
And the story log holds that Action's Input and its Narration

Given a World with the always-on toggle on and an options agent whose call panics with an error message
And the story is near a cut, so that a write ahead would have an entry to write
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and "The engine failed with an internal error."
And the story log holds that Action's Input and its Narration
And the Job wrote no memory entries
```

#### Scenario 28: Role health survives a server restart

```gherkin
Given a Game whose Narrator call failed
And the failure banner names the Narrator as Degraded
When the server starts again over the same storage
And the client GET /screen?parts=failure-banner
Then the response is the failure banner that the old server showed
When the client GET /screen?parts=settings
Then the Narrator role row reports Degraded
```

#### Scenario 29: A failed save of the event text after its Narrator call moves no Role's health

```gherkin
Given a Game whose Narration fires a Trigger, and whose event Narration call is held
When the storage rejects the write of the event text while the call is held
And the call answers and the Job ends
Then the status display carries the line "The event narration failed."
And the story log holds the Narration and no event Narration
And the newest recorded call of the Narrator, the Quantifier and the Trigger carries no error
And GET /screen?parts=failure-banner carries no failure banner
```

#### Scenario 30: Transient failures retry up to three times and succeed when a later attempt answers

```gherkin
Given an Initial Game whose narrator call fails with HTTP 429, HTTP 503, or an empty answer
When the client POST /action with command="look"
Then the Game stays busy with no failure line shown while the engine waits 2 seconds before the first retry, 4 seconds before the second, and 8 seconds before the third
When the fourth attempt answers with Narration text
And the Job ends
Then the status response is Ready with no failure line
And the story log holds that Action's Input and Narration
And one LLM message is recorded with no error and total duration covering the retry waits
And the Narrator role row reports Healthy

Given an Initial Game whose narrator call fails with HTTP 429 carrying a Retry-After header of 5 seconds
When the client POST /action with command="look"
And the second attempt answers with Narration text
And the Job ends
Then the single recorded LLM message stores a duration covering the 5-second wait rather than the default 2-second wait

Given an Initial Game whose narrator call fails with HTTP 429 carrying a Retry-After header of 120 seconds
When the client POST /action with command="look"
And the second attempt answers with Narration text
And the Job ends
Then the single recorded LLM message stores a duration capped at 30 seconds
```

#### Scenario 31: A transient failure shows its failure line after the third retry fails

```gherkin
Given an Initial Game whose narrator call receives HTTP 429, HTTP 503, or an empty answer on all four attempts
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries data-status "failed" and the cause-specific failure line
And the story log holds neither that Action's Input nor a Narration of that Action
And one LLM message is recorded with the final error and total duration covering all three retry waits
```

#### Scenario 32: Stopping a Game during a retry wait cancels the wait at once and moves no Role health

```gherkin
Given an Initial Game with a Healthy Narrator whose narrator call fails with HTTP 429 and starts its retry wait
When the client POST /status/reset-busy
Then the Game becomes idle with no failure line
And no further retry attempt reaches the model
And the Narrator role row stays Healthy with no failure banner raised
```

#### Scenario 33: Every failed store call and every failed model call is told

```gherkin
Given any request that writes, or any kind of Job
And one store call that it makes, or one model call after all its tries, fails
When the request is answered and its Job has ended
Then the answer or the screen gives the cause of the failure, or the log names it when the request or the Job goes on without one of these parts:
  | a call record, or the deletion of old LLM messages |
  | a Story memory write, or an Objective check |
  | the names that the text check ignores, or its settings |
  | the names in the note of a story edit |
```

#### Scenario 34: A refused Job with no Connection says no Connection exists and names Settings

```gherkin
Given a Game whose stored Settings hold no Connection
When the client POST /action with command="look"
And the Job ends
And the client GET /screen?parts=status-display
Then the status response carries the failed state and a line saying that no Connection exists and naming Settings
```
