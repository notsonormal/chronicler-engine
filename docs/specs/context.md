# Feature Spec: Context for the Next Prompt

Endpoints:
- `GET /screen?parts=context`

## Scenarios

#### Scenario 1: Context matches the prompt sent by the next Action

```gherkin
Given a Game with Memory entries and an applied Card change
And a second Game whose story is long enough that older Messages leave History space when a long Action is sent
When the engine reads the next narrator prompt for a given Action before sending it
And the player then sends that exact Action
Then the assembled messages and parts shown before sending match the narrator call that the engine sends
```

#### Scenario 2: Stand-in Input appears as "your next Action" after a Narration and is omitted after an Input

```gherkin
Given an idle Game whose last Message is a Narration
When the client reads Context
Then the Messages slice includes the Stand-in Input labelled "your next Action" with its estimated tokens and shows none of the raw stand-in placeholder text
When the last Message of a Game is an Input awaiting Narration
And the client reads Context
Then no Stand-in Input appears and the existing Input stands at the end of Messages
```

#### Scenario 3: Context window slices appear in order alongside History space and Story memory meters

```gherkin
Given an active Game with Characters, Lore, Objectives, Story memory, Messages, World & State, and Instructions
When the client reads Context
Then Context includes the forecast notice noting that sizes are estimates and what the next Action can change
And the Context window bar holds the seven slices in order: Characters & Persona, Lore, Objectives, Story memory, Messages, World & State, and Instructions
And it holds Free and Reserved for reply capacity counts alongside them
And Context holds the History space and Story memory companion meters with used, budget, and remaining token counts
```

#### Scenario 4: Read-only structured fields mark Engine Card changes, Player changes, and Objective-loaded Lore

```gherkin
Given a Game with an applied Engine Card change on a Character, a Player change on the Persona, and a current Objective with keyed Material
When the client reads Context
Then the Character row marks "Engine Card change" on both the row and the changed field
And the Persona row marks "Edited" on both the row and the changed field
And the Objective's keyed Material appears in Lore marked "Loaded by Objective"
And expandable fields stay structured and read-only for Characters, Persona, Lore, Objectives, Memory entries, Messages, World & State, and Instructions
And in Next prompt, Character and Persona rows in Characters & Persona and Character rows in Not in prompt carry an Edit button opening GET /fragment/game/characters/:id or GET /fragment/game/persona into #edit-dialog-body
```

#### Scenario 5: "Not in the prompt" lists all five excluded kinds with a reason on every line

```gherkin
Given a Game that has:
  - a keyed Lore entry whose key words have not matched
  - an absent keyed Character who has not loaded
  - a waiting Objective that has not started
  - a Message that left History space with no Memory entry yet
  - an older Memory entry dropped because it no longer fits in Story memory space
When the client reads Context
Then "Not in the prompt" groups and lists all five kinds
And every line carries a non-empty reason explaining why the item is not in the prompt
```

#### Scenario 6: An overflowing prompt still opens Context and names which part is too large

```gherkin
Given a Game whose prompt exceeds its Connection's input limit or system ceiling
When the client reads Context
Then Context still opens without failing
And the overflow report states that the prompt is too large and names the oversized slice
```

#### Scenario 7: A busy Game reads stored state and shows the busy notice

```gherkin
Given a Game whose Job is held inside a model call
When the client reads Context
Then Context returns immediately from stored state without waiting for the Job
And Context carries the busy notice stating that a Job is running
```

#### Scenario 8: Missing Room, preset, or Connection shows the same failure line as a real call and keeps card edits when readable

```gherkin
Given a Game that lacks one of these: its current Room in the World's map, its System preset in the library, or its Narrator Connection in the settings
When the client reads Context
Then Context returns the same clamped failure line that a real Narration call fails with
And when the Game's World and Persona are readable, Context still renders Character and Persona cards with Edit buttons below the failure line
And when the World itself is missing or the Game has no Messages, Context renders only the failure line with no Edit buttons
```

#### Scenario 9: GET /screen?parts=context renders the per-tab Game forecast without inline form or filter controls

```gherkin
Given two saved Games G1 and G2 with distinct stories, where G1 has a held Job or missing requirement and G2 has an overflowing prompt
When the client requests GET /screen?parts=context with X-Chronicler-Game set to G1 or G2
Then each response renders only that Game's Context template
And the reads make no model call and leave the revision of GET /changes
And Stand-in appears as "your next Action" with no raw placeholder text
And busy Games show the busy notice, missing items show their clamped failure line alongside editable Character and Persona cards when readable, and overflowing prompts still open and name the oversized slice
And Character and Persona rows in Next prompt carry Edit buttons opening the per-Game card dialog, while the rendered markup contains no inline input, textarea, select, save, filter, search, or item turn-off/spoiler toggle controls (keeping only the read-only Next prompt / Last prompt sent mode switch)
```

#### Scenario 10: Context with no Connection shows the no-Connection line

```gherkin
Given a Game whose stored Settings hold no Connection
When the client GET /screen?parts=context
Then the response is 200
And Context shows "No Connection exists. Add one in Settings." as its failure line
```
