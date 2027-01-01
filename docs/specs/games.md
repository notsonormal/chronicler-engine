# Feature Spec: Games

Endpoints:
- `GET /fragment/games/new`
- `GET /fragment/games/import`
- `GET /fragment/games/:id/settings`
- `GET /games/:id/export`
- `POST /games`
- `POST /games/import`
- `POST /games/:id/switch`
- `POST /games/:id/settings`
- `POST /games/:id/delete`
- `POST /action`

## Scenarios

### Create

#### Scenario 1: Creating a game with valid world and persona answers nothing and returns X-Game

```gherkin
Given a seeded world with key "test" and a persona with key "test_player"
When the client POST /games with "world_key=test&persona_key=test_player" and the Game settings of that World
Then the response status is "200 OK"
And the response body is empty
And the response has no "HX-Refresh" header
And the response header X-Game is the id of the new Game
And the new Game is the stored Initial Game for tabs that name none
And the new Game's story log holds its opening Narration
```

#### Scenario 2: Creating a game with an unknown world key returns 400

```gherkin
Given a seeded persona with key "test_player"
When the client POST /games with "world_key=no_such_world&persona_key=test_player" and complete Game settings
Then the response status is "400 BAD_REQUEST"
And the response body mentions "World not found"
```

#### Scenario 3: Creating a game with an unknown persona key returns 400

```gherkin
Given a seeded world with key "test"
When the client POST /games with "world_key=test&persona_key=no_such_persona" and the Game settings of that World
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Persona not found"
```

#### Scenario 4: A create with a Display name and Game settings makes a Game with those values

```gherkin
Given a seeded World in Novel mode with perspective "second", tense "past" and "Generate options after each narration" off
And a System, a Quantifier, an Objective check, an Impersonate and an Options preset that are not the presets of either Narrator Mode, each allowing Interactive Fiction
When the client POST /games with that World, a valid persona, display_name="  The Long Road  ", narrator_mode="interactive_fiction", narrative_perspective="third", narrative_tense="present", those five presets, options_always_on="true" and authors_note="Nobody in this world can lie."
Then the response status is "200 OK"
And the response body is empty
And the new Game is the stored Initial Game
And its Display name is "The Long Road"
And its Narrator Mode is Interactive Fiction, its Perspective "third" and its Tense "present"
And its five presets are the five chosen presets
And its "Generate options after each narration" setting is on
And its Author's Note is "Nobody in this world can lie."
```

#### Scenario 5: A create with an empty Display name gets the name generated from its stable name

```gherkin
Given a seeded world with key "test" and a persona with key "test_player"
When the client POST /games with that World, that persona, display_name="   " and the Game settings of that World
Then the response status is "200 OK"
And the new Game is the stored Initial Game
And its Display name is the name generated from its stable name
```

#### Scenario 6: A create with a preset that the chosen Narrator Mode does not allow is refused with the preset's name

```gherkin
Given a seeded world with key "test" and an Initial Game
And a System preset named "Novel Only System" that allows only Novel
When the client POST /games with world "test", a valid persona, narrator_mode="interactive_fiction" and that System preset
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Novel Only System"
And the stored Initial Game is the Game that was initial before
And no Game was made
```

#### Scenario 7: A create with incomplete Game settings or a value the engine rejects answers 400 and makes no Game

```gherkin
Given a seeded world with key "test" and an Initial Game
When the client POST /games with world "test", a valid persona and no Game setting
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Game settings are incomplete"
When the client POST /games with world "test", a valid persona and every Game setting except narrative_tense
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Game settings are incomplete"
When the client POST /games with world "test", a valid persona and only options_always_on="true"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Game settings are incomplete"
When the client POST /games with world "test", a valid persona, every Game setting and narrator_mode="no_such_mode"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "no_such_mode"
When the client POST /games with world "test", a valid persona, every Game setting and a System preset id that no preset has
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Preset not found"
And the stored Initial Game is the Game that was initial before
And no Game was made
```

#### Scenario 8: An empty create form answers 400 and makes no Game

```gherkin
Given an Initial Game
When the client POST /games with an empty urlencoded body
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Game settings are incomplete"
And the stored Initial Game is the Game that was initial before
And no Game was made
```

### The opening Narration

#### Scenario 9: A new Game in a World with several Scenarios opens on one Swipe for each

```gherkin
Given a seeded World with two Scenarios that names the second as its default Scenario, and a Persona
When the client POST /games with that World and that Persona
Then the response status is "200 OK"
And the new Game's story log holds only its opening Narration
And the opening Narration has two Swipes, and the second one is active
And the text of the active Swipe is the opening text of the second Scenario
And the Persona's name stands in place of the template variable of that text
```

#### Scenario 10: A new Game opens on the first Scenario when the World names no default

```gherkin
Given a seeded World with two Scenarios that names no default Scenario, and a Persona
When the client POST /games with that World and that Persona
Then the response status is "200 OK"
And the opening Narration has two Swipes, and the first one is active
And the text of the active Swipe is the opening text of the first Scenario
And the Persona's name stands in place of the template variable of that text
```

#### Scenario 11: A new Game from a Scenario with fired Triggers starts with those Triggers marked fired

```gherkin
Given a seeded World whose default Scenario lists a one-shot Trigger as already fired, and a Persona
When the client POST /games with that World and that Persona
Then the response status is "200 OK"
And the starting Swipe state holds that Trigger in its fired Triggers
When the client sends an Action that would otherwise meet that Trigger
Then the story log gains no event Narration for that Trigger
```

### Switch

#### Scenario 12: Switching to an existing game answers nothing, sets X-Game, and updates the stored Initial Game

```gherkin
Given two created games with ids "id1" and "id2", where "id2" is the Initial Game
When the client POST /games/{id1}/switch
Then the response status is "200 OK"
And the response body is empty
And the response has no "HX-Refresh" header
And the response header X-Game is "id1"
And a GET /screen?parts=header without a named Game shows "id1"
```

#### Scenario 13: Switching to an unknown game id returns 400

```gherkin
When the client POST /games/99999999/switch
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Game not found"
```

#### Scenario 14: A Job goes on for its own Game while another Game is opened or switched to

```gherkin
Given a Game A whose Job is held at its narrator call
And a Game B created from Game A's World, whose Job is held at its narrator call
When both Jobs' model answers arrive
And the client opens Game A again
Then Game A's story log holds its own Narration and no Narration of Game B
And Game B's story log holds its own Narration and no Narration of Game A
```

#### Scenario 15: A switch that the storage rejects answers 500 and the Initial Game stays

```gherkin
Given two created games with ids "id1" and "id2", where "id2" is the Initial Game
And the storage rejects the write that records a switch to a Game
When the client POST /games/{id1}/switch
Then the response status is "500 INTERNAL_SERVER_ERROR"
And the response body is an error fragment naming the storage failure
And the Initial Game is still "id2"
```

### Delete

#### Scenario 16: Deleting another Game returns success

```gherkin
Given two created games with ids "id1" (the tab's Game) and "id2"
When the client POST /games/{id2}/delete
Then the response status is "200 OK"
```

#### Scenario 17: Deleting the Game open in the requesting tab returns 400

```gherkin
Given one created game with id "{active_id}"
When the client POST /games/{active_id}/delete with X-Chronicler-Game set to "{active_id}"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Cannot delete the active game"
```

#### Scenario 18: Deleting an unknown game id returns success (idempotent)

```gherkin
Given two created games, one of them the tab's Game
When the client POST /games/99999999/delete
Then the response status is "200 OK"
And a GET /screen?parts=games still lists the other saved game
And the tab's Game is unchanged
```

#### Scenario 19: A delete answers nothing, and the Games list shows the empty state once the last saved game is gone

```gherkin
Given three created games, one of them the tab's Game, and two other saved games "id2" and "id3"
When the client POST /games/{id2}/delete
Then the response status is "200 OK"
And the response body is empty
And a GET /screen?parts=games lists "id3" and shows no empty state

When the client POST /games/{id3}/delete
Then the response status is "200 OK"
And the response body is empty
And a GET /screen?parts=games renders the Saved Games empty state
```

#### Scenario 20: Deleting another saved game while a Job holds it answers success, and the end of the Job leaves the tab's Game idle

```gherkin
Given two created games, the second one the tab's Game
And a Job of the first game held at its narrator call
When the client POST /games/{first}/delete
Then the response status is "200 OK"
And a GET /screen?parts=games does not list the first game
And the status display answers Ready
When the Job's model answer arrives
And the Job ends
Then the status display answers Ready
```

### Game settings

#### Scenario 21: A Save of the Game settings writes the Display name and every Game setting and answers nothing

```gherkin
Given an Initial Game in Novel mode with perspective "third", which is the perspective of its World, tense "past", the presets of the Novel mode, "Generate options after each narration" off and no Author's Note
And a System, a Quantifier, an Objective check, an Impersonate and an Options preset that are neither the Game's presets nor the presets of either Narrator Mode, each allowing Interactive Fiction
When the client POST /games/{game_id}/settings with display_name="  Night Watch  ", narrator_mode="interactive_fiction", narrative_perspective="second", narrative_tense="present", those five presets, options_always_on="true" and authors_note="Harry Potter with guns."
Then the response status is "200 OK"
And the response body is empty
And the response has no "HX-Refresh" header
And the Game's Display name is "Night Watch" and its stable name is unchanged
And its Narrator Mode is Interactive Fiction, its Perspective "second" and its Tense "present"
And its five presets are the five chosen presets
And its "Generate options after each narration" setting is on
And its Author's Note is "Harry Potter with guns."
And a GET /screen?parts=header renders "Night Watch" as the game name
```

#### Scenario 22: A Save of the Game settings with an empty Display name is refused and writes nothing

```gherkin
Given an Initial Game in Novel mode
When the client POST /games/{game_id}/settings with display_name="   " and narrator_mode="interactive_fiction"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Display name cannot be empty"
And the Game's Display name and Narrator Mode are unchanged
```

#### Scenario 23: A Save with a preset that the new Narrator Mode does not allow is refused with the preset's name

```gherkin
Given an Initial Game in Novel mode whose System preset is "Default Test System", which allows only Novel
And a System preset named "Novel Only System" that allows only Novel
When the client POST /games/{game_id}/settings with narrator_mode="interactive_fiction" and the "Novel Only System" preset
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Novel Only System"
When the client POST /games/{game_id}/settings with narrator_mode="interactive_fiction" and the Game's own System preset
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Default Test System"
And the Game's Display name, Narrator Mode and System preset are unchanged
```

#### Scenario 24: A Save of the Game settings keeps a deleted preset of the Game only while the Narrator Mode stays

```gherkin
Given an Initial Game whose System preset no longer exists
When the client POST /games/{game_id}/settings with the Game's Narrator Mode, its System preset and another Tense
Then the response status is "200 OK"
And the Game's System preset is unchanged
And its Tense is the new one
When the client POST /games/{game_id}/settings with another Narrator Mode and the Game's System preset
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Preset not found"
And the Game's Narrator Mode is unchanged
```

#### Scenario 25: A Save of the Game settings with a value the engine rejects answers 400 with the reason

```gherkin
Given an Initial Game
When the client POST /games/{game_id}/settings with narrator_mode="no_such_mode"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "no_such_mode"
When the client POST /games/{game_id}/settings with every Game setting except narrative_tense
Then the response status is "400 BAD_REQUEST"
And the response body mentions "The Game settings are incomplete"
When the client POST /games/{game_id}/settings with every Game setting and options_always_on="maybe"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Invalid value for Generate options after each narration"
When the client POST /games/{game_id}/settings with every Game setting and a new System preset id that no preset has
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Preset not found"
When the client POST /games/999999/settings with valid Game settings
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Game not found"
And the Game's Display name, Narrator Mode and System preset are unchanged
```

#### Scenario 26: A Save of the Game settings that fails storage answers 500 and names the failure

```gherkin
Given an Initial Game
And the storage rejects Game settings writes
When the client POST /games/{game_id}/settings with valid Game settings
Then the response status is "500 INTERNAL_SERVER_ERROR"
And the response body is an error fragment naming the storage failure
And the Game's Display name and every Game setting are unchanged
```

#### Scenario 27: A Save of the Game settings stores exactly what the form sends

```gherkin
Given an Initial Game in Novel mode with perspective "third" and the Author's Note "An old note."
And its System, Quantifier, Objective check, Impersonate and Options presets each allow both Narrator Modes and differ from the presets of the Interactive Fiction mode
When the client POST /games/{game_id}/settings with narrator_mode="interactive_fiction", narrative_perspective="third", the Game's own five presets and authors_note="  {{user}} cannot lie.\n  "
Then the response status is "200 OK"
And the Game's Narrator Mode is Interactive Fiction
And its Perspective is "third", not the default Perspective of Interactive Fiction
And its five presets are the five sent presets, not the presets of the Interactive Fiction mode
And its Author's Note is "  {{user}} cannot lie.\n  ", with its spaces and its template variable as sent
When the client POST /games/{game_id}/settings with the same values and no authors_note field
Then the response status is "200 OK"
And the Game has no Author's Note
```

### The Author's Note at a model call

#### Scenario 28: The Author's Note shows near the end of every narrator call and of the Options call

```gherkin
Given an Initial Game whose Author's Note is "Nobody in this world can lie, not even {{user}}. Narrate in the {{narrative_tense}} tense.", whose Tense is present, and whose "Generate options after each narration" is off
When the client sends POST /action with command="/impersonate"
Then the last user prompt part of the Impersonate call holds an <AuthorsNote> block with the note, with the name of the Persona in place of {{user}} and "present" in place of {{narrative_tense}}
And the block comes after <GameState> and before <WritingStyle>
And the Impersonate call holds no <CharactersPresent>
When the client turns on "Generate options after each narration" with a Save of the Game settings
And the client sends POST /action with command="look"
Then the last user prompt part of the narrator call holds the same <AuthorsNote> block after <CharactersPresent> and before <WritingStyle>
And the last user prompt part of the Options call holds the same <AuthorsNote> block after <GameState> and before the line that asks for the Options
And the Options call holds no <CharactersPresent>
And the prompt of the Quantifier call holds no <AuthorsNote> block
```

#### Scenario 29: A blank Author's Note shows no block

```gherkin
Given an Initial Game whose Author's Note holds only spaces and line breaks, and whose "Generate options after each narration" is on
When the client sends POST /action with command="look"
Then the prompt of the narrator call holds no <AuthorsNote> block
And the prompt of the Options call holds no <AuthorsNote> block
```

### Games fragment and Game forms

#### Scenario 30: The games fragment lists only the games other than the active one

```gherkin
Given a seeded world with key "test" and an Initial Game in Novel mode
When the client GET /screen?parts=games
Then the response status is "200 OK"
And the Saved Games section says there are no other saved games (the active game is the only game)
And the active game card carries no status badge repeating the section heading
```

#### Scenario 31: The games fragment lists the other saved games and excludes the active one

```gherkin
Given a seeded world with key "test", an Initial Game, and a second saved game
When the client GET /screen?parts=games
Then the response status is "200 OK"
And the Saved Games section lists the second game
And the Saved Games section does not list the active game
```

#### Scenario 32: The games fragment is the content of the Games panel, with a stable id on every Game row

```gherkin
Given a seeded world with key "test", an Initial Game, and a second saved game
When the client GET /screen?parts=games
Then the response status is "200 OK"
And the body does not hold an element with the class "games-panel"
And the active game row and the row of the second game each carry the id "game-row-{game_id}"
And each Game row has a Rename control and a Settings control that load `/fragment/games/{game_id}/settings` into `#edit-dialog-body`
And the fragment has a New Game control that loads `/fragment/games/new` into `#edit-dialog-body`
And the Delete control of the second game asks "Delete this Game? This cannot be undone."
And the fragment holds no form that waits for a Save, no disclosure and no Narrator Mode, Perspective, Tense or preset select
```

#### Scenario 33: A Game Display name with HTML-significant characters renders as escaped text

```gherkin
Given a seeded World and a saved Game whose Display name holds "<script>alert('xss')</script>"
When the client GET /screen?parts=games
Then the response body holds the Display name as escaped text, not markup
And the response body contains no raw "<script>" tag
```

#### Scenario 34: Each Game row of the games fragment shows the name of its World

```gherkin
Given a seeded World "Test World" with an Initial Game
And a seeded World "World B Test" with a saved Game
When the client GET /screen?parts=games
Then the response status is "200 OK"
And the row of each Game shows the name of its World
```

#### Scenario 35: The Game settings form of a Game shows its Display name, its World and Persona as text, and its Game settings

```gherkin
Given a seeded World in Novel mode with perspective "second", tense "past" and "Generate options after each narration" off
And a seeded Game of that World with the display name "The Long Road", in Interactive Fiction mode with perspective "third", tense "present", "Generate options after each narration" on, five presets that are not the presets of either Narrator Mode, and an Author's Note
When the client GET /fragment/games/{game_id}/settings
Then the response status is "200 OK"
And the body is a dialog form (`data-dialog-form`) titled "Game settings" with the title `edit-dialog-title`
And the body has a form that posts to /games/{game_id}/settings
And the form has a required display_name field holding "The Long Road"
And it shows the name of the Game's World and the name of its Persona as text, with no world_key and no persona_key field
And the narrator_mode select has "interactive_fiction" selected, the narrative_perspective select "third" and the narrative_tense select "present"
And the narrator_mode select names `game-settings-mode-description`, which says what the Interactive Fiction narrator does
And the narrator_mode select names the hint `game-settings-mode-hint`, which says that a Mode change also sets the Perspective and the prompt presets to that Mode's defaults, and that in the World's own Mode the World's System preset is used if it has one
And the options_always_on checkbox is checked
And the Author's Note field holds the Game's Author's Note
And a closed details element (`game-settings-advanced`) holds the five preset selects, each with the Game's preset selected
And the form has an error slot, a Save control and a Cancel control that closes the dialog
```

#### Scenario 36: The New Game form lists the Worlds and the Personas and starts from the Game settings of the first World

```gherkin
Given a seeded world with key "test" in Novel mode with perspective "second", tense "present" and "Generate options after each narration" on, and a persona with key "test_player"
And the Initial Game is in Interactive Fiction mode with perspective "third", tense "past" and "Generate options after each narration" off
And the Novel mode has a System, a Quantifier, an Objective check, an Impersonate and an Options preset that are not the presets of the Initial Game or of Interactive Fiction
When the client GET /fragment/games/new
Then the response status is "200 OK"
And the body is a dialog form (`data-dialog-form`) titled "New Game" with the title `edit-dialog-title`
And the body has a form that posts to /games
And the form has an empty display_name field that is not required
And it has a World select with the option "test" and a Persona select with the option "test_player"
And the narrator_mode select has "novel" selected, the narrative_perspective select "second" and the narrative_tense select "present"
And the options_always_on checkbox is checked
And the System, Quantifier, Objective check, Impersonate and Options selects have the presets of the Novel mode selected
And the form has an error slot, a Start New Game control and a Cancel control that closes the dialog
```

#### Scenario 37: The New Game form has no form when no World exists

```gherkin
Given a fresh app state with no World
When the client GET /fragment/games/new
Then the response status is "200 OK"
And the body says that no World is available
And the body has no form
```

#### Scenario 38: The preset selects tag each preset with its Narrator Modes and hide the presets that the Game's mode does not allow

```gherkin
Given an Initial Game in Novel mode
And, for each of the System, Quantifier, Objective check, Impersonate and Options types, a preset that allows only Novel, a preset that allows only Interactive Fiction, and a preset that allows both modes
When the Game selects the preset that allows both modes and the client GET /fragment/games/{game_id}/settings
Then the select of that type lists the three presets, and each option names the Narrator Modes that its preset allows
And the option of the preset that allows only Interactive Fiction is hidden, and the other two are not
And only the preset that allows both modes is selected
And no option reads "(missing)"
When the Game selects the preset that allows only Interactive Fiction and the client GET /fragment/games/{game_id}/settings
Then that preset is selected and not hidden, and its option names only Interactive Fiction
When the Game selects a preset id that no stored preset has and the client GET /fragment/games/{game_id}/settings
Then the first option of the select reads "(missing) {id}", is selected and names only Novel
```

#### Scenario 39: The Game settings form carries the defaults that a World change and a Narrator Mode change set

```gherkin
Given a seeded world with key "test" in Novel mode with perspective "second", tense "past" and "Generate options after each narration" off
And a seeded world with key "if_world" in Interactive Fiction mode with perspective "third", tense "present" and "Generate options after each narration" on
And a Novel mode and an Interactive Fiction mode whose System, Quantifier, Objective check, Impersonate and Options presets differ from each other and from the presets of the Initial Game
When the client GET /fragment/games/new
Then the option of each World carries data-settings with the Game settings that a Game of that World starts with: its Narrator Mode, Perspective, Tense and "Generate options after each narration", and the presets of its Narrator Mode
And the option of each World carries data-mode-defaults with, for each Narrator Mode, its System, Quantifier, Objective check, Impersonate and Options presets and its default Perspective
And the option of each World carries no authors_note
When the client GET /fragment/games/{game_id}/settings
Then the form carries data-mode-defaults with the same defaults of each Narrator Mode
```

#### Scenario 40: The New Game form lists the World of the tab's or Initial Game first and the other Worlds by name

```gherkin
Given a seeded World "Zulu World" in Novel mode, then a World "alpha World" in Novel mode, then a World "Mid World" in Interactive Fiction mode, and the tab's or Initial Game is a Game of that World
When the client GET /fragment/games/new
Then the World select lists first "Mid World", then the other Worlds by name, ignoring letter case: "alpha World", "Zulu World"
And the World select has "Mid World" selected
And the narrator_mode select has "interactive_fiction" selected, the Narrator Mode of "Mid World"
```

#### Scenario 41: The New Game form lists the Worlds by name when no Game exists

```gherkin
Given a seeded World "Zulu World", then a World "Mid World", then a World "alpha World", and no Game
When the client GET /fragment/games/new
Then the World select lists the Worlds by name, ignoring letter case: "alpha World", "Mid World", "Zulu World"
```

#### Scenario 42: The New Game form lists the Personas by name

```gherkin
Given a seeded Persona "Mid Persona", then a Persona "Zulu Persona", then a Persona "alpha Persona"
When the client GET /fragment/games/new
Then the Persona select lists the Personas by name, ignoring letter case: "alpha Persona", "Mid Persona", "Zulu Persona"
```

#### Scenario 43: A World option of the New Game form shows the World's name alone

```gherkin
Given a seeded World "Long World" whose description is several sentences long
When the client GET /fragment/games/new
Then the option of that World reads "Long World"
And no tooltip over the dialog holds the World's description
```

### Pages of saved Games

#### Scenario 44: The first page lists 50 saved Games and offers the next page

```gherkin
Given an Initial Game and 51 saved Games that last changed at the same time
When the client GET /screen?parts=games
Then the response status is "200 OK"
And the Saved Games section lists 50 Games, the newest first, and of two with the same time the one with the greater id first
And the Active Game section lists the active Game, and the Saved Games section does not
And the pager (`games-pager`) shows "Page 1 of 2"
And the Previous control is inert (`aria-disabled="true"`)
And the Next control is enabled and goes to page 2
```

#### Scenario 45: The last page lists the Games that remain and offers the previous page

```gherkin
Given an Initial Game and 51 saved Games
When the client GET /screen?parts=games&games_page=2
Then the response status is "200 OK"
And the Saved Games section lists one Game, the oldest
And the pager shows "Page 2 of 2"
And the Next control is inert (`aria-disabled="true"`)
And the Previous control is enabled and goes to page 1
```

#### Scenario 46: A Game moves to the first page when a write updates it

```gherkin
Given an Initial Game and 51 saved Games, where the oldest is on page 2
When the client POST /games/{oldest_id}/settings with display_name="Renamed Oldest" and its Game settings
And the client GET /screen?parts=games
Then the first Game of the Saved Games section is "Renamed Oldest"
When the client GET /screen?parts=games&games_page=2
Then the Saved Games section lists the second-oldest Game
```

#### Scenario 47: A page past the end shows the last page

```gherkin
Given an Initial Game and 51 saved Games
When the client GET /screen?parts=games&games_page=9
Then the response status is "200 OK"
And the pager shows "Page 2 of 2"
And the Saved Games section lists one Game
```

#### Scenario 48: A list of 50 saved Games is one page with no pager

```gherkin
Given an Initial Game and 50 saved Games
When the client GET /screen?parts=games
Then the Saved Games section lists 50 Games
And the body has no pager (`games-pager`)
```

#### Scenario 49: A Save of the Game settings validates presets inside the write hold across a concurrent mode switch

```gherkin
Given a Game in Novel Narrator Mode using a Novel-only system preset
When one Save keeps Novel Mode while another Save switches to Interactive Fiction and deletes the Novel preset
Then the Game never stores a deleted preset across the concurrent mode switch
```

#### Scenario 50: A create with another World's World Persona answers 400 and makes no Game, while a free Persona plays in any World

```gherkin
Given a seeded World A with a World Persona, a seeded World B with a World Persona, and a seeded free Persona
And an Initial Game
When the client POST /games with World B and the World Persona of World A
Then the response status is "400 BAD_REQUEST"
And the response body names the Persona and says it cannot play in World B
And the stored Initial Game is unchanged, and no Game was made
When the client POST /games with World B and the free Persona
Then the response status is "200 OK"
And a new Game of World B with that free Persona becomes the stored Initial Game
```

#### Scenario 51: The New Game form lists the chosen World's Personas first, hides other Worlds' Personas, and lists free Personas second

```gherkin
Given an Initial Game in World A
And World A has World Personas "Zara" and "Ada"
And World B has World Persona "Beatrice"
And free Personas "Quinn" and "Adam" exist
When the client GET /fragment/games/new
Then the Persona select holds a "World Personas" group followed by a "Free Personas" group
And "World Personas" lists "Ada" and "Zara" for World A as visible, then "Beatrice" for World B as hidden
And each Persona option names the Worlds that the Persona fits: "Ada" and "Zara" name World A, "Beatrice" names World B, and "Adam" and "Quinn" name both Worlds
And "Ada" is selected, and the Persona description matches "Ada"
```

#### Scenario 52: The New Game form shows the empty state and disables Start New Game when the chosen World offers no Persona

```gherkin
Given an Initial Game in World A, where World A has no World Persona and no free Persona exists
And World B has a World Persona
When the client GET /fragment/games/new
Then the form shows the empty Persona state and disables the Start New Game control
And the Persona select stays in the form as hidden so switching to World B can offer its Persona
```

#### Scenario 53: The New Game form does not open when the Personas cannot be read

```gherkin
Given a seeded World and a Persona
And the read of the Personas fails
When the client GET /fragment/games/new
Then the response status is "500 Internal Server Error"
And the body says "The form was not opened." and names the failure
And the body is not the empty Persona state ("No personas available. Create a persona first.") and holds no dialog form
```

#### Scenario 54: A Stop acts on the target Game only, so the Job of another Game goes on

```gherkin
Given a Game A whose Job is held at its narrator call
And a Game B created from Game A's World, which becomes the stored Initial Game
When the client POST /status/reset-busy (for Game B)
Then the status display of Game B answers Ready
When the client checks Game A via X-Chronicler-Game (or switches the Initial Game back to Game A)
And the client GET /screen?parts=status-display
Then the status display answers "Generating narration…"
When the client POST /status/reset-busy for Game A
Then the status display answers Ready with no failure line
And Game A's story log holds no Message of that Job
```

#### Scenario 55: A Save of the Game settings preserves a custom Objective check preset when a partial form omits it

```gherkin
Given an Initial Game created or saved with a custom Objective check preset
When the client POST /games/{game_id}/settings with valid Game settings that omit objective_check_preset_id
Then the response status is "200 OK"
And the Game keeps its custom Objective check preset
```

#### Scenario 56: A Scenario's Start premise renders for models and stays out of the story log

```gherkin
Given a seeded World whose default Scenario carries a Start premise naming "{{user}}" and a keyed Lore entry, and a Persona
When the client POST /games with that World and that Persona
Then the response status is "200 OK"
And the story log holds the opening text without the Start premise
When the client sends POST /action with command="look"
Then the narrator prompt holds a <StartPremise> block with the Persona's name in place of "{{user}}" and a <LoadedLore> block with that keyed Lore entry
```

#### Scenario 57: A new Game starts with Allow changing the Room off, and a World does not set it

```gherkin
Given a seeded World and a Persona
When the client GET /fragment/games/new
Then the response status is "200 OK"
And the New Game form has no allow_room_change field
When the client GET /worlds/{world_key}/edit
Then the response status is "200 OK"
And the World form has no allow_room_change field
When the client POST /games with that World, that Persona and every Game setting, without allow_room_change
Then the response status is "200 OK"
And the Game's "Allow changing the Room" setting is off
And GET /fragment/games/{game_id}/settings has an unchecked allow_room_change checkbox
```

#### Scenario 58: The Debug section of the Game settings form saves Allow changing the Room on and off

```gherkin
Given an Initial Game whose "Allow changing the Room" setting is off
When the client GET /fragment/games/{game_id}/settings
Then the response status is "200 OK"
And a closed details element (`game-settings-debug`) holds the Debug section
And the allow_room_change checkbox inside it is unchecked
When the client POST /games/{game_id}/settings with every Game setting and allow_room_change="true"
Then the response status is "200 OK"
And the Game's "Allow changing the Room" setting is on
And GET /fragment/games/{game_id}/settings shows the allow_room_change checkbox as checked
When the client POST /games/{game_id}/settings with every Game setting and no allow_room_change field
Then the response status is "200 OK"
And the Game's "Allow changing the Room" setting is off
When the client POST /games/{game_id}/settings with every Game setting and allow_room_change="maybe"
Then the response status is "400 BAD_REQUEST"
And the response body mentions "Invalid value for Allow changing the Room"
And the Game's "Allow changing the Room" setting stays off
```

#### Scenario 59: A Game stored before Allow changing the Room existed opens with it off

```gherkin
Given a database written before the Allow changing the Room column existed, with Games in it
When the engine opens that database
Then the engine opens it without an error
And every opened Game's "Allow changing the Room" setting is off
And GET /screen?parts=story-log for each Game shows its Room name as plain text with no Room button
```

### Per-tab Game operations

#### Scenario 60: Another tab can delete a Game even when it is the stored Initial Game

```gherkin
Given Game 1 (the stored Initial Game) and Game 2
When the client sends POST /games/{Game 1}/delete with X-Chronicler-Game set to Game 2
Then the response status is "200 OK"
And Game 1 is removed from storage
And GET /screen?parts=header,story-log,games&game={Game 1} answers "200 OK" with X-Game empty, header "Game not found", empty story-log, and Game 2 listed in games
And GET /screen?parts=header without a named Game falls back to Game 2 as the Initial Game
```

### Game export and import

#### Scenario 61: Exporting a Game returns a zip Game file with full Game state and no secrets or LLM messages

```gherkin
Given a Game with Swipes, edits, fired Triggers, memory entries, card changes, a Rewrite chat, an options dock, custom presets, a Persona, a World, and an uploaded image
And stored Connections with API keys and stored LLM messages with prompts and replies
When the client GET /games/{game_id}/export
Then the response status is "200 OK" with Content-Type "application/zip" and a Content-Disposition attachment filename ending in ".zip"
And the zip holds format.json, game.json, presets.json, the World's files, Characters, Personas, and images
And the zip and every unpacked entry contain no stored LLM messages, no Connections, and no API keys
```

#### Scenario 62: Exporting a Game while a Job or Autoplay run holds it refuses with 409

```gherkin
Given an Initial Game whose Job or Autoplay run is in progress
When the client GET /games/{game_id}/export
Then the response status is "409 Conflict"
And the response body holds "The Game is busy, so the Game was not exported." and "Still thinking..."
```

#### Scenario 63: Exporting an unknown Game answers 404

```gherkin
Given no Game with id 999999
When the client GET /games/999999/export
Then the response status is "404 Not Found"
And the response body is an error fragment
```

#### Scenario 64: Importing a valid Game file creates a new Game with new IDs and preserves all state

```gherkin
Given a valid Game file exported from a long Game with Swipes, edits, fired Triggers, memory entries, card changes, history cuts, player changes, a Rewrite chat, an options dock, custom presets, a Persona, a World, and an uploaded image
When the client POST /games/import with multipart field "game_file" carrying the zip on a fresh install
Then the response status is "200 OK"
And the response header X-Game is the id of the new Game
And the new Game becomes the stored Initial Game
And its story Messages, Swipes, active swipe indices, memory entries, card changes, history cuts, player changes, options dock, Rewrite chats, Game settings, Trigger/Objective/Room state, presets, Persona, World, and images are stored with remapped IDs
```

#### Scenario 65: Importing a Game file reuses identical Worlds, Personas, and presets and copies differing ones

```gherkin
Given an existing install with a World, a Persona, and a Prompt Preset
When the client POST /games/import with a Game file whose World, Persona, or Prompt Preset has identical content
Then the imported Game reuses the existing record without modifying it
When the client POST /games/import with a Game file whose World, Persona, or Prompt Preset differs in content or has a reserved key
Then the existing records stay unchanged
And the import creates a copy with a new key or ID and links the new Game to that copy
```

#### Scenario 66: Hostile or invalid Game files answer 400 or 413 and change nothing

```gherkin
Given a seeded engine state
When the client POST /games/import with a missing file, non-zip bytes, a damaged zip, a World file zip, a missing format.json, a newer format version, a missing game.json, a path traversal entry, a zip holding settings.json or llm_messages.json, an oversized unpacked archive, or an image that fails the image check: not PNG, JPEG or WebP, damaged, animated, or more than 40 million pixels
Then each response answers 400 (or 413 when the upload exceeds the compressed limit) with an error fragment
And no Game, World, Character, Persona, Prompt Preset, or uploaded image is created or modified
```

#### Scenario 67: Opening the Import Game dialog renders the upload form

```gherkin
When the client GET /fragment/games/import
Then the response status is "200 OK"
And the body is a dialog form (`data-dialog-form`) titled "Import Game"
And the form posts multipart data to /games/import with file field "game_file"
```

#### Scenario 68: Importing a Game file runs the image check on its images and a re-export keeps equal images

```gherkin
Given a Game file whose World image is a transparent PNG with a text chunk, trailing bytes and a width over 2048
When the client POST /games/import with that Game file
Then the response is 200 and the imported World names "/images/<hash>"
And GET /images/<hash> answers the cleaned, shrunk PNG without the text chunk or trailing bytes
When the client exports that imported Game and imports the file again
Then the second import names the same "/images/<hash>" and GET answers the same bytes
```

#### Scenario 69: The Game settings form saves Nudges and Events, defaults omitted values to Normal, and rejects unknown values

```gherkin
Given a seeded World and a Persona
When the client POST /games with that World, that Persona and every Game setting without nudges or events
Then the new Game opens with Nudges set to "normal" and Events set to "normal"
And GET /fragment/games/{game_id}/settings renders the nudges select with "normal" selected and the events select with "normal" selected
When the client POST /games/{game_id}/settings with Nudges set to "off" and Events set to "manual"
Then the response status is "200 OK"
And GET /fragment/games/{game_id}/settings renders nudges as "off" and events as "manual"
When the client POST /games/{game_id}/settings with Nudges set to "instant" and Events set to "instant"
Then the response status is "200 OK"
And GET /fragment/games/{game_id}/settings renders nudges as "instant" and events as "instant"
When the client POST /games/{game_id}/settings with nudges="bogus" or events="bogus"
Then each response status is "400 BAD_REQUEST" and writes nothing
```

#### Scenario 70: Importing a Game file remaps a World's System preset and reuses the World on a re-import

```gherkin
Given a Game file whose World names a custom System preset "Shared World System" and whose Game also uses that preset
And an install whose preset "Shared World System" differs from the file's preset
When the client POST /games/import with that Game file
Then the imported Game and its imported World both name the same newly copied System preset instead of "Shared World System"
When the client POST /games/import with that same Game file again
Then the second imported Game links to the existing imported World without adding another World
```
