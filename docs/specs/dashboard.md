# Feature Spec: Dashboard

Endpoints:
- `GET /screen?parts=status-display` (the status display)
- `GET /screen?parts=send-control` (Send or Stop during a single Job), `GET /screen?parts=more-actions-control` (More actions), `GET /screen?parts=autoplay-start-control` (Start Autoplay), and `GET /screen?parts=autoplay-controls` (Stop during an Autoplay run)
- `GET /screen?parts=story-log` (the pending row and the story memory line at the end of the story log)
- `POST /status/reset-busy` (the stop)
- `GET /screen?parts=options-dock`
- `GET /debug/is_busy`
- `GET /debug/state`
- `GET /` (the shell that defines the icons, main landmark and command input)
- `GET /assets/<file>` and `GET /<file>` (the static files of the shell)

## Scenarios

#### Scenario 1: The status display answers with the label of a running Job, else the failure line, else Ready

The answer is one element. Its `data-status` attribute holds the machine state: `idle`, `thinking`, `autoplay` or `failed`. The label inside it is the text the status display shows.

```gherkin
Given a Game whose Job is at the narrator call of a Narration
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "thinking" and the label "Generating narration…"

Given a Game whose Job is at the narrator call of an Impersonate
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "thinking" and the label "Writing an Impersonate Input…"

Given a Game whose Job is at its analysis
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "thinking" and the label "Quantifying…"

Given a Game whose Job is at a story memory writer call
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "thinking" and the label "Writing the story memory…"

Given a Game with no Job and a failure line
When the client requests GET /screen?parts=status-display
Then the response body carries data-status "failed"
And the response body carries that failure line

Given a Game with no Job and no failure line
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "idle" and the label "Ready"
```

#### Scenario 2: The shell defines each referenced icon exactly once
```gherkin
Given a game with at least 2 Messages and a stored trigger
When the client requests GET / and GET /screen?parts=story-log and /screen?parts=games
Then the shell defines each icon exactly once
And every icon the shell or a fragment named above references is one the shell defines
And each fragment named above shows at least one icon
```

#### Scenario 3: The dock shows Options only while Send is free and the debug endpoint answers from the busy state

```gherkin
Given a Game with an offered set and a Job that holds Send
When the client requests GET /screen?parts=options-dock and GET /debug/is_busy
Then the dock shows no Options
And the debug response body is "true"

Given a Game with an offered set and no Job
When the client requests GET /screen?parts=options-dock and GET /debug/is_busy
Then the dock shows the offered option buttons with none disabled
And the debug response body is "false"

Given a Game with a stored Options failure and a Job that holds Send
When the client requests GET /screen?parts=options-dock
Then the dock shows the Options failure and no Options
```

#### Scenario 4: A stop at each model call leaves the records of the step it reached

```gherkin
Given a Game whose Job is held at one model call of the Examples table below
And the status display answers with the label of the step of that row
When the client POST /status/reset-busy
Then the stop answers "reset"
And the Game is idle
And the status display answers with no failure line
When the Job's model answer arrives after the stop
Then the Game holds exactly the records of that row

Examples:
| Kind of Job | Model call | Status while held | Records of the Game after the stop |
| Narration | the narrator call | Generating narration… | no Message of the Job |
| Narration | the analysis call | Quantifying… | the Input of the Job and the Narration, with no room on the Narration and no event Narration |
| Narration | the Options call | Generating options… | the Input of the Job, the Narration, and the room the Narration arrived in |
| Narration at a history cut | the story memory writer calls | Writing the story memory… | no Message of the Job |
| Narration before a history cut | the story memory writer call after the Narration | Writing the story memory… | the Input of the Job, the Narration and the room it arrived in, and no memory entry of the held call |
| Impersonate | the narrator call | Writing an Impersonate Input… | no Message of the Job |
| Impersonate | the analysis call | Quantifying… | the Input of the Job and no Narration |
| event Narration | the event narrator call | Generating event… | the Narration that fired the Trigger, and no event Narration |
| event Narration | the analysis call | Quantifying… | the Input of the Job, the Narration that fired the Trigger and the event Narration, with the one-shot Trigger fired in the state of the event Narration |
| Draft | the Draft call | Writing a Draft… | the request of the Job, and no Draft |
| use of a Draft | the analysis call | Quantifying… | the Swipe made from the Draft, with no room on it, and the Draft marked as used |

A stop inside a transaction is not observable: a transaction takes milliseconds, so a stop just before one leaves the records of the model call before it.
```

The text save stores a typed Action and its Narration in one transaction. So a stop before that save leaves no Message of the Job. A stop inside a transaction is not observable. A transaction takes milliseconds, so a stop just before one leaves the records of the model call before it.

#### Scenario 5: A stopped Job's late answer changes nothing, and the next Job saves its own text

```gherkin
Given a Game whose Job is held at its narrator call
And the client stopped that Job
And a second Job is held at its narrator call
When the stopped Job's model answer arrives
And the second Job's model answer arrives
Then the story log holds the Input and the Narration of the second Job
And the story log holds no Input and no Narration of the stopped Job
```

#### Scenario 6: The debug state names a Step only while a Job runs

```gherkin
Given a Game whose Job is at the narrator call of a Narration
When the client requests GET /debug/state
Then the response reports the status "Busy" and the Step "Narrating"

Given a Game with no Job and a failure line
When the client requests GET /debug/state
Then the response reports the status "Failed" with the kind of that failure line, and no Step

Given a Game with no Job and no failure line
When the client requests GET /debug/state
Then the response reports the status "Idle" and no Step
```

#### Scenario 7: A storage failure during the debug state read answers a 500

```gherkin
Given a storage that rejects the read of the story
When the client requests GET /debug/state
Then the response status is "500 Internal Server Error"
```

#### Scenario 8: A stop that cannot read the dock leaves the Job running

```gherkin
Given a Game whose Job is held at its narrator call
And a storage that rejects the read of the dock record
When the client POST /status/reset-busy
Then the response status is "500 Internal Server Error"
And the first line of the body is "The Generation was not stopped."
And the status display still answers with the step of the Job
When the Job's model answer arrives
Then the Job saves its Narration and the Game is idle
```

#### Scenario 9: A status display that cannot read the Game answers with a failure line

```gherkin
Given a Game with no Job
And a storage that rejects the read of the Game
When the client requests GET /screen?parts=status-display
Then the response body carries the line "The data for this request is missing: the game."
And the template of status-display is not a status element with data-status "idle"
```

#### Scenario 10: With no active Game, the status display answers Ready

```gherkin
Given no active Game
When the client requests GET /screen?parts=status-display
Then the template of status-display is a status element with data-status "idle" and the label "Ready"
```

#### Scenario 11: The action controls render More actions, Send and Autoplay enabled while the Game is idle

The action controls are four parts of the screen. `more-actions-control` holds the More actions trigger `#more-actions-btn`. `send-control` holds Send `#submit-btn`, and `#stop-btn` while a single Job runs. `autoplay-start-control` holds Autoplay Start `#autoplay-btn`, and `autoplay-controls` holds Stop while an Autoplay run holds the Game.

The server renders their `disabled` state from the busy state of the Game, and no script writes it. Send submits `#command-form` and Autoplay submits `#autoplay-form` through the `form` attribute. Each scenario below requests all four parts.

```gherkin
Given a Game with no Job and no failure line
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then the send answer holds #submit-btn with form "command-form" and the Send and Continue icons
And #submit-btn does not carry the disabled attribute or the text "Generating…"
And #more-actions-btn does not carry the disabled attribute
And the autoplay-start answer holds #autoplay-btn with form "autoplay-form"
And #autoplay-btn does not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 12: While a Job runs, Stop replaces Send, More actions and Autoplay render disabled

A single Job can be stopped like an Autoplay run. Before Send frees, Stop renders in Send's place and locks More actions.

```gherkin
Given a Game whose Job is at the narrator call of a Narration
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then the send answer holds #stop-btn with #i-square instead of #submit-btn, and #stop-btn posts /status/reset-busy
And #more-actions-btn carries the disabled attribute and explains that it is unavailable while the narrator is writing
And #autoplay-btn carries the disabled attribute
And the autoplay-controls answer holds no #stop-btn

When the Job ends
And the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn returns without the disabled attribute or "Generating…"
And #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 13: A Game with a failure line is not busy, so its action controls render enabled

```gherkin
Given a Game with no Job and a failure line
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn, #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 14: With no active Game, the action controls render as for an idle Game

```gherkin
Given no active Game
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then the answer is 200
And #submit-btn, #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 15: A status that cannot be read does not fail the action controls

```gherkin
Given a Game whose record cannot be read
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then the answer is 200
And #submit-btn, #more-actions-btn and #autoplay-btn do not carry the disabled attribute
```

#### Scenario 16: A stop of an idle Game clears its failure line

```gherkin
Given a Game with no Job whose last Job failed at its narrator call
And the status display answers with the failure line of that Job
When the client POST /status/reset-busy
Then the stop answers "reset"
And the status display answers Ready
```

#### Scenario 17: While the writer before the narrator call runs, Stop replaces Send and More actions renders disabled

The Narration is still to come, so Stop replaces Send as it does before every Narration. During the write ahead the Narration is on screen, and Send unlocks beside Stop (Scenario 19 of `docs/specs/story_memory.md`).

```gherkin
Given a Game whose Job is at a story memory writer call before its narrator call
When the client requests GET /screen?parts=more-actions-control,send-control
Then the send answer holds #stop-btn in place of #submit-btn
And #more-actions-btn carries the disabled attribute

When the client stops the Job
And the client requests GET /screen?parts=more-actions-control,send-control
Then #submit-btn and #more-actions-btn render enabled with no #stop-btn
```

#### Scenario 18: While a story memory writer call runs, the story log ends with the story memory line

The story memory line is no entry of the story log. It names no Message, and the server renders it from the busy state of the Game.

```gherkin
Given a Game whose Job of the Action "look" is at a story memory writer call before its narrator call
When the client requests GET /screen?parts=story-log
Then the story log ends with .story-memory-line, which says "Writing the story memory…"
And above it sits the pending .log-entry.input row showing "look"

When the client stops the Job
And the client requests GET /screen?parts=story-log
Then the story log holds no .story-memory-line

Given a Game whose Job is at its narrator call
When the client requests GET /screen?parts=story-log
Then the story log holds no .story-memory-line
```

#### Scenario 19: While a Job has not saved its typed Action, the story log ends with a pending Input row

The pending Input renders as a `.log-entry.input` with `data-pending="input"`, a disabled Edit control, and no `data-id`. The server renders it from the busy state of the Game, which holds it in memory only. The saved Messages replace it whole. A Job with no typed Action, such as `/impersonate` or `/options`, renders no pending row in the story log.

```gherkin
Given a Game whose Job of the Action "look" is at its narrator call
When the client requests GET /screen?parts=story-log
Then the story log ends with a pending .log-entry.input showing "look" with a disabled Edit control
And the story holds no saved Input of the Action "look"

When the narrator answers and the Job is at its analysis call
And the client requests GET /screen?parts=story-log
Then the story log holds no element with data-pending
And the story log ends with the saved Input "look" and its Narration

Given a Game whose Job of /impersonate is at its narrator call
When the client requests GET /screen?parts=story-log
Then the story log holds no element with data-pending

Given a Game whose Job of the Action "look" is at its narrator call
When the client POST /status/reset-busy
And the client requests GET /screen?parts=story-log
Then the story log holds no element with data-pending
```

#### Scenario 20: A failed narrator call of an Action stores nothing of the Action

The dock keeps the Options it offered before the Action.

```gherkin
Given a Game whose dock offers a set of Options
And a narrator backend that fails
When the client sends POST /action with command="look"
And the Job ends
Then the status display answers with the failure line
And the story log holds no Input "look" and no new Narration
And the dock renders the same set of Options
```

#### Scenario 21: The narrator prompt of an Action is the prompt of the same Action already saved

The Action travels in memory as the last history row, so the prompt does not depend on the save.

```gherkin
Given two copies of one Game
When the client sends POST /action with command="look" to the first copy
And the second copy holds the Input "look" as a saved Message, and the client sends an empty POST /action to it
Then the narrator calls of both copies carry the same system prompt and the same user prompt
```

#### Scenario 22: While a Draft Job runs, Stop replaces Send and More actions renders disabled

```gherkin
Given a Game whose Draft Job is at its narrator call
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then the send answer holds #stop-btn instead of #submit-btn, and #stop-btn posts /status/reset-busy
And #more-actions-btn and #autoplay-btn carry the disabled attribute
And the autoplay-controls answer holds no #stop-btn

When the Draft Job ends
And the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn returns enabled
And #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 23: Send and More actions enable beside Stop after Quantifier and any Trigger finish, while Options or write ahead run

Once the Narration, its Quantifier and any fired event Narration finish with no failure and Options or write ahead follow, the Job frees Send. More actions unlocks with Send. Autoplay stays disabled, and Stop stays beside Send so the player can cancel the remaining work.

```gherkin
Given a Game whose Job is at its end-of-Job Options call after the Quantifier
When the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn does not carry the disabled attribute and has no "Generating…" label
And #more-actions-btn does not carry the disabled attribute
And the send answer holds #stop-btn after #submit-btn, which posts /status/reset-busy
And #autoplay-btn carries the disabled attribute
And the status display answers "Generating options…"

When the client stops the Job with POST /status/reset-busy
And the client requests GET /screen?parts=more-actions-control,send-control,autoplay-start-control,autoplay-controls
Then #submit-btn, #more-actions-btn and #autoplay-btn do not carry the disabled attribute
And none of the answers holds a #stop-btn
```

#### Scenario 24: A status display read across the Failed-to-Busy transition never answers Idle

`GET /screen?parts=status-display` reads the busy holder and the failure line inside one hold. An accept between those steps can never make a failed or busy Game render as Ready.

```gherkin
Given a Game whose last Action failed with a failure line
And a GET /screen?parts=status-display request racing with a new Action accept
When the new Action accept clears the failure line and starts the Job
Then GET /screen?parts=status-display never renders data-status="idle"
```

#### Scenario 25: A failed second Job during a first Job's tail surfaces its failure line immediately

Suppose a second Job fails before saving text while an earlier Job's tail is still running. Status shows the failure line instead of hiding it behind the tail step.

```gherkin
Given a Game whose first Action reached post-Quantifier Options held in the model
And a second Action whose narrator call fails while the first Job's Options call stays held
When the client requests GET /screen?parts=status-display,send-control,story-log
Then the status display carries data-status="failed" and the failure line of the second Job
And #submit-btn renders enabled beside #stop-btn and the story log holds no element with data-pending
```

#### Scenario 26: The shell exposes a main landmark and a labelled command input

```gherkin
Given an engine serving GET /
When the client requests GET /
Then a skip link targets the main landmark (#main-content)
And a label names #command-input "Action" and differs from the input's placeholder
```

#### Scenario 27: Each static file of the shell asks the browser to revalidate, and an unchanged file answers 304

```gherkin
Given an engine serving the dashboard shell at GET /
When the client requests GET /assets/styles.css and GET /styles.css
Then each response status is 200
And each response carries Cache-Control "no-cache"
And each response carries Last-Modified
When the client requests each file again with If-Modified-Since of the Last-Modified of its first answer
Then each response status is 304
And each response carries Cache-Control "no-cache"
When the client requests GET /assets/not-a-file.css and GET /not-a-file.css
Then each response status is 404
And each response carries Cache-Control "no-cache"
```

#### Scenario 28: A stop of an idle Game that cannot read the dock answers 500

```gherkin
Given a Game with no Job whose last Job failed at its narrator call
And a storage that rejects the read of the dock record
When the client POST /status/reset-busy
Then the response status is "500 Internal Server Error"
And the first line of the body is "The Generation was not stopped."
And the status display still answers with the failure line of that Job
When the storage reads the dock again
And the client POST /status/reset-busy
Then the stop answers "reset"
And the status display answers Ready
```
