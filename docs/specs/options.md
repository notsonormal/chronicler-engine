# Feature Spec: Options

Endpoints:
- `POST /action`
- `GET /screen?parts=options-dock`
- `POST /games/{game_id}/settings`

## Scenarios

### On-demand generation

#### Scenario 1: The /options command renders the generated set in the dock

```gherkin
Given a game with scene history and an options agent
When the client POST /action with command="/options"
And the Game is no longer busy
Then GET /screen?parts=options-dock renders the options strip with one button per generated option
And the strip's label reads "Options — pick one, or type your own"
```

#### Scenario 2: /options on a Game with no story text answers 400

```gherkin
Given a Game whose story holds no text (its opening Narration has none)
When the client POST /action with command="/options" or command="/options cautious"
Then the response is 400 Bad Request
And the response body names the missing scene ("No scene to generate options for yet")
And GET /screen?parts=options-dock renders no options strip and no Options failure
```

#### Scenario 3: /options with no options agent reports the agent is unavailable and keeps the set

```gherkin
Given a game with scene history, an offered set of set A, and no options agent
When the client POST /action with command="/options"
And the Game is no longer busy
Then the dock shows the Options failure saying the options agent is not available
And the dock renders no options strip
When the client POST /status/reset-busy
Then the dock renders set A
```

#### Scenario 4: The Options preset sets how many Options the dock offers

```gherkin
Given a game with scene history and an Options preset that offers 2 Options
And an options agent whose response holds 4 Options
When the client POST /action with command="/options"
And the Game is no longer busy
Then the offered set holds the first 2 Options
And the dock renders those 2 Options
```

### Using the offered set

#### Scenario 5: New Options replace the set and add no history entries

```gherkin
Given a game with scene history and an options agent whose first response yields set A and whose second yields set B
When the client POST /action with command="/options" twice, waiting for idle between calls
Then the dock renders set B after the second call and no longer renders set A
And the story-log message count is unchanged by the two /options calls
```

#### Scenario 6: A failed Options run keeps the previous set and shows the Options failure in its place

```gherkin
Given the dock shows set A
And the options agent's next responses fail to parse
When the client POST /action with command="/options"
And the Game is no longer busy
Then the dock shows the Options failure naming the failed Options run
And the dock renders no options strip
And the failure banner names the Options agent
When the client POST /status/reset-busy
Then the dock renders set A
```

#### Scenario 7: Using an offered option submits it as the player's input and narrates

```gherkin
Given a game with scene history and an options agent whose response yields set A
When the client POST /action with command="/options"
And the Game is no longer busy
And the client POST /action/check with command="Search the desk" (the form submit the Use button performs)
And the Game is no longer busy
Then the story log holds one more player-input message than before
And the newest player-input message's text is "Search the desk"
And a Narration message was added after it
```

### Always-on generation

#### Scenario 8: The always-on toggle generates options after a narration message

```gherkin
Given a world with the always-on toggle enabled
When the client POST /games creates a game from that world (the toggle is inherited at creation)
And the client POST /action with command="look"
And the Game is no longer busy
Then the dock renders a fresh option set without any /options command
```

#### Scenario 9: Turning on "Generate options after each narration" in the Game settings generates options after the next narration

```gherkin
Given a Game whose "Generate options after each narration" is off
When the client POST /games/{game_id}/settings with the Game's own settings and options_always_on="true"
And the client POST /action with command="look"
And the Game is no longer busy
Then the dock renders a fresh option set without any /options command
```

#### Scenario 10: Turning off "Generate options after each narration" in the Game settings stops the Options call after a narration

```gherkin
Given a Game created from a World with the always-on toggle on
When the client POST /games/{game_id}/settings with the Game's own settings and no options_always_on field
And the client POST /action with command="look"
And the Game is no longer busy
Then the model received no Options call
And the dock renders no options strip
```

#### Scenario 11: An impersonate message leaves the offered set unchanged

```gherkin
Given a game with the always-on toggle on
And the offered set is set A
When the client POST /action with command="/impersonate hello"
And the Game is no longer busy
Then the offered set still holds set A
And the dock still renders set A
```

#### Scenario 12: A narration message with the toggle off clears the offered set

```gherkin
Given a game whose always-on toggle is off
And the offered set is set A
When the client POST /action with command="look"
And the Game is no longer busy
Then the offered set is empty
And the dock renders no options strip
```

#### Scenario 13: A narration message with the toggle off clears the Options failure

```gherkin
Given a game whose always-on toggle is off
And the dock shows the Options failure of Scenario 6 of `docs/specs/options.md`
When the client POST /action with command="look"
And the Game is no longer busy
Then the dock renders no Options failure
And the dock renders no options strip
```

#### Scenario 14: A Job that fails before its Narration keeps the Options failure

```gherkin
Given a game whose always-on toggle is off
And the dock shows the Options failure of Scenario 6 of `docs/specs/options.md`
When the client POST /action with command="look"
And the narrator call of that Job fails
And the Game is no longer busy
Then the dock still shows the same Options failure
And the status carries the failure line of the new Job
And the story log holds no Narration of that Action
```

#### Scenario 15: A failed always-on Options run empties the offered set and shows in the dock and banner only

```gherkin
Given a world with the always-on toggle on and an options agent whose first response yields set A and whose later responses fail to parse
When the client POST /games creates a game from that world
And the client POST /action with command="look"
And the Game is no longer busy
Then the offered set is set A
When the client POST /action with command="look" again
And the Game is no longer busy
Then the offered set is empty
And the dock renders no options strip
And the dock shows the Options failure naming the failed Options run
And the failure banner names the Options agent
And the status display answers Ready with no failure line
And the story log holds that Action's Input and its Narration
```

#### Scenario 16: With no options agent, an always-on narration message empties the offered set and reports the agent unavailable

```gherkin
Given a world with the always-on toggle on, no options agent, and an offered set of set A
When the client POST /action with command="look"
And the Game is no longer busy
Then the offered set is empty
And the dock renders no options strip
And the dock shows the Options failure saying the options agent is not available
And the status display answers Ready with no failure line
And the story log holds that Action's Input and its Narration
```

#### Scenario 17: An Options run follows a Narration whose event narration fails

```gherkin
Given a world with the always-on toggle on and an options agent
And a Trigger in that World for a Character that fires on the next Action
When the client POST /games creates a game from that world
And the client POST /action with command="examine the character"
And the Game is no longer busy
Then the dock renders a fresh option set
And the dock shows no Options failure
And the status names the event narration failure
```

#### Scenario 18: An Options run follows a Narration whose state update fails, and the failed Job keeps Send held until it ends

```gherkin
Given a Game whose story is near a cut, with the always-on toggle on and an options agent
And storage that fails the write of a state update
And the Job's Options call is held after its Narration
When the client POST /action with command="look"
And the client POST /action again while the Options call stays held
Then the second POST /action is refused with 409 ("Still thinking...")
When the held Options call answers
And the Game is no longer busy
Then the dock renders a fresh option set
And the dock shows no Options failure
And the status carries the contradiction line
And the Job wrote no memory entries
```

#### Scenario 19: An Options run follows a Narration whose event text save fails

```gherkin
Given a world with the always-on toggle on and an options agent
And a Trigger in that World for a Character that fires on the next Action
And storage that fails the write of a new Message once the Narration that fired the Trigger is saved
When the client POST /games creates a game from that world
And the client POST /action with command="examine the character"
And the Game is no longer busy
Then the dock renders a fresh option set
And the dock shows no Options failure
And the status names the event narration failure
And the raw text in the status disclosure holds the save-failed line
```

### Response shapes

#### Scenario 20: A numbered-list response renders parsed options

```gherkin
Given an options agent whose response is a numbered list ("1. Search the desk" per line)
When the client POST /action with command="/options"
And the Game is no longer busy
Then the dock renders the option texts without their list numbering
```

### Mode neutrality

#### Scenario 21: /options works in an Interactive Fiction game

```gherkin
Given an active game in Interactive Fiction mode with scene history and an options agent
When the client POST /action with command="/options"
And the Game is no longer busy
Then the dock renders the generated option set
```

#### Scenario 22: A Save of the Game settings that switches the Narrator Mode leaves the offered set alone

```gherkin
Given an active game in Novel mode whose offered set is set A
And an options agent whose next response yields set B
When the client POST /games/{game_id}/settings with narrator_mode="interactive_fiction" and the presets of the Interactive Fiction mode
Then the offered set still holds set A
```

### Concurrency

#### Scenario 23: A dangling Options slot ends the /options Job with the Settings failure

```gherkin
Given a game with scene history and an options agent
And stored settings whose Options slot names a Connection that is not in the connections list
When the client POST /action with command="/options"
And the Game is no longer busy
Then the status carries the line "The data for this request is missing: the settings."
And the raw error text inside the status disclosure names the missing Connection
```

### Dock controls

#### Scenario 24: The populated dock's controls reference icons the shell defines

```gherkin
Given a game with scene history and an options agent
When the client POST /action with command="/options"
And the Game is no longer busy
Then GET /screen?parts=options-dock shows at least one icon
And every icon it references is one GET / defines
```

#### Scenario 25: An Action accepted during end-of-Job Options drops late Options behind a newer Narration

```gherkin
Given a World with the always-on toggle on and an options agent
And the first Job's Options call is held after its Narration and Quantifier finish
When the client sends a second POST /action with command="listen" whose Narration saves with Options set B
Then the second POST /action answers 200
When the held Options call of the first Job answers with set A after the second Narration saved
Then the dock keeps set B and never shows set A
```

#### Scenario 26: Late Options that answer with failure after a newer Narration saved leave the newer dock untouched

```gherkin
Given a World with the always-on toggle on and an options agent
And the first Job's Options call is held after its Narration and Quantifier finish
When the client sends a second POST /action with command="listen" whose Narration saves with Options set B
Then the second POST /action answers 200
When the held Options call of the first Job fails after the second Narration saved
Then the dock keeps set B and shows no Options failure
```

#### Scenario 27: A failed Trigger event Narration keeps Send locked during Options and saves its failure line

```gherkin
Given a World with the always-on toggle on, an options agent, and a Trigger for a Character that fires
And the event narrator call fails while the Options call is held
When the client sends a second POST /action while the Options call stays held
Then the second POST /action is refused with 409 ("Still thinking...")
When the held Options call answers with set A
Then the dock renders set A and the status display carries the failure line of the event Narration
```

#### Scenario 28: The dock shows an Option's text like story text and keeps its raw text

```gherkin
Given a Game whose offered set holds the Option "Ask *Mrs. R.* about the <b>ledger</b> [here](https://example.com/a) ![map](map.png)"
When the client requests GET /screen?parts=options-dock
Then the Option's button shows "Mrs. R." in an emphasis element, with no asterisks
And the button holds no paragraph, no link, no image and no element that the Option's text wrote, so "<b>" shows as text
And the button's data-raw-text attribute holds the Option's raw text, asterisks included
```

#### Scenario 29: Guided `/options` puts a Direction block in the prompt and replaces `{{user}}`, while plain `/options` omits it

```gherkin
Given a Game whose Persona is "Julian" with scene history and an options agent
When the client POST /action with command="/options {{user}} asks {{system}} to wait"
And the Game is no longer busy
Then GET /screen?parts=options-dock renders the generated options
And the Options call's user prompt holds a <Direction> block with "Julian asks [FILTERED] to wait" and no "{{user}}"
And the story-log message count is unchanged
When the client POST /action with command="/options"
And the Game is no longer busy
Then GET /screen?parts=options-dock renders the new options
And the Options call's user prompt holds no <Direction> block
```

#### Scenario 30: `/options` reads always-on and loaded keyed entries inline with relationship filtering

```gherkin
Given a Game whose World holds an always-on Character with a relationship to a keyed Character, a loaded keyed Character, a loaded keyed Lore entry, and an unloaded keyed entry
When the client sends POST /action with command="/options"
And the Game is no longer busy
Then the Options prompt holds the always-on Character card without the unloaded relationship line
And the Options prompt holds the loaded keyed entries inside <LoadedLore> with "Added to the story here:" and without "Still active from earlier in the story:"
And the Options prompt holds the secrets header and the dramatic-irony closing line
And the Options prompt hides the unloaded keyed entries
```

#### Scenario 31: The Options call omits Objective direction, material, and lifecycle blocks while keeping Author's Note

```gherkin
Given a Game in a World whose current Objective has a direction and keyed material, a finished Objective, and an Author's Note
When the client POST /action with command="/options"
And the Game is no longer busy
Then the Options call's user prompt holds the Author's Note
And it holds no <Objective>, <ObjectiveStarted>, or <ObjectiveEnded> block, no plan lead-in, and no Objective material
```

#### Scenario 32: A Save after Send frees changes nothing in the Job: it keeps the Game settings it started with

A Job reads the Game settings once, when it starts. Send frees at the end of its Narration work, and a Save of the Game settings is then accepted. That Save reaches no step of the running Job. The Options run of the Job follows the toggle, and the Options Step uses the author's note, that the Job started with.

```gherkin
Given a World with the always-on toggle on and an options agent whose response yields set A
And the Game settings carry the author's note "Keep the room cold."
And the Job's Quantifier call is held after its Narration
When the held Quantifier answers, so that Send frees
And before the Job's Options Step reads anything the client POST /games/{game_id}/settings with options_always_on="false", the author's note "Make the room warm." and the other settings unchanged
Then the response status is "200 OK"
When the Job ends
Then the model received one Options call
And its prompt carries "Keep the room cold." and not "Make the room warm."
And the dock renders set A
When the client POST /action with command="listen"
And the Game is no longer busy
Then the model received no second Options call
And the dock renders no options strip

Given a Game with "Generate options after each narration" off, and a Job held at its Quantifier after a Narration that a write ahead follows
When the held Quantifier answers, so that Send frees
And before the write ahead the client POST /games/{game_id}/settings with options_always_on="true" and the other settings unchanged
Then the response status is "200 OK"
When the Job ends
Then the model received no Options call for that Job
```

#### Scenario 33: Late Options wait while a Job holds Send, and a newer set replaces them

```gherkin
Given a World with the always-on toggle on and an options agent
And the first Job's Options call is held after its Narration and Quantifier finish
When the client sends a second POST /action with command="listen" whose narrator call is held
And the held Options call of the first Job answers with set A
Then the dock renders no options strip
And the offered set is set A
When the narrator call of the second Job answers and its Narration saves while its Options call is held
Then the dock renders no options strip
When the Options call of the second Job answers with set B
Then the dock renders set B

Given a World with the always-on toggle on and an options agent
And the first Job's Options call is held after its Narration and Quantifier finish
When the client sends a second POST /action with command="/options" that answers set C
And the held Options call of the first Job answers with set A, or fails, after set C showed
Then the dock keeps set C and never shows set A
And the dock shows no Options failure
```

#### Scenario 34: A set of Options that cannot be saved shows the Options failure

```gherkin
Given a World with the always-on toggle on and an options agent
And storage refuses one save of the dock when the options agent answers
When the client POST /action with command="look"
And the Game is no longer busy
Then the offered set is empty
And the dock shows the Options failure, with the storage error in its disclosure
And the status display answers Ready with no failure line

Given a Game whose dock offers set A
And storage refuses one save of the dock when the options agent answers
When the client POST /action with command="/options"
And the Game is no longer busy
Then the offered set is set A
And the dock shows the Options failure, with the storage error in its disclosure
```
