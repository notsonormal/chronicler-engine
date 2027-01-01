# Feature Spec: Worlds

Endpoints:
- `GET /screen?parts=worlds` and `GET /screen?parts=worlds&worlds_selection=<selection>`
- `GET /fragment/worlds/new`
- `GET /fragment/worlds/import`
- `GET /worlds/:key/edit`
- `GET /worlds/:key/export`
- `POST /worlds`
- `POST /worlds/import`
- `POST /worlds/:key`
- `POST /worlds/:key/delete`

## Scenarios

### World Narrator Mode, Perspective and Tense

#### Scenario 1: A World save writes Narrator Mode, Perspective and Tense

```gherkin
Given a seeded World in Interactive Fiction mode with perspective "second" and tense "past"
When the client POST /worlds/{key} with the full form carrying narrator_mode="novel", narrative_perspective="third", and narrative_tense="present"
Then the response is a 200 with an empty body
And the stored World carries mode "novel", perspective "third", and tense "present"
When the client POST /worlds with a new World key and the full form carrying narrator_mode="interactive_fiction", narrative_perspective="second", and narrative_tense="present"
Then the response is a 200 with an empty body
And the created World carries mode "interactive_fiction", perspective "second", and tense "present"
```

#### Scenario 2: A World save omitting or passing an unknown Narrator Mode, Perspective or Tense answers 400 and writes nothing

```gherkin
Given a seeded World in Interactive Fiction mode with perspective "second" and tense "past"
When the client POST /worlds/{key} with the name "Typed Name" and the form omitting narrative_tense
Then the response is a 400
And the first line of the body starts with `The World "Typed Name" was not saved:`
When the client POST /worlds/{key} with the name "Typed Name" and the form carrying narrator_mode="warp_drive"
Then the response is a 400
And the first line of the body starts with `The World "Typed Name" was not saved:` and names "warp_drive"
And the stored World still carries mode "interactive_fiction", perspective "second", and tense "past"
When the client POST /worlds with a new key, the name "Typed Name", and the form omitting narrative_tense
Then the response is a 400
And the first line of the body starts with `The World "Typed Name" was not created:`
When the client POST /worlds with a new key, the name "Typed Name", and the form carrying narrator_mode="warp_drive"
Then the response is a 400
And the first line of the body starts with `The World "Typed Name" was not created:` and names "warp_drive"
And no World of that key is stored
```

### Options toggle grammar

#### Scenario 3: The options toggle obeys the checkbox grammar

```gherkin
Given a seeded world with options_always_on disabled
When the client POST /worlds/{key} with the form carrying options_always_on="true"
Then the stored world's options_always_on is true
When the client POST /worlds/{key} again with the form omitting options_always_on
Then the stored world's options_always_on is false
```

### World edit form

#### Scenario 4: The world edit form renders the Narrator Mode, Perspective and Tense selects with the stored values

```gherkin
Given a seeded world with key "if_world" in Interactive Fiction mode (Second person, Past)
When the client GET /worlds/if_world/edit
Then the response status is "200 OK"
And the body contains "Edit World" (the edit form, not the create form)
And the form posts to /worlds/if_world and holds the narrator_mode, narrative_perspective, and narrative_tense selects
And the narrator_mode select renders "interactive_fiction" selected
And the narrative_perspective select renders "second" selected
And the narrative_tense select renders "past" selected
And the form shows the hint "New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset."
And the form holds no fieldset, no legend, no saved flag, and no Cancel scope note
And the editor root is a dialog form (`data-dialog-form`) with the title `edit-dialog-title`, and carries no hx-target
```

#### Scenario 5: The New World form holds the inputs that a World create posts

```gherkin
Given a fresh app state
When the client GET /fragment/worlds/new
Then the response status is "200 OK"
And the body is a form that posts to /worlds
And the form holds an input named for each field that the create route reads: key, name, description, story_frame, writing_style, system_preset, default_room_image, map_json, scenarios_json and options_always_on
And the form holds the narrator_mode, narrative_perspective and narrative_tense selects
And the form shows the hint "New Games in this World start with these settings. Mode default uses the Narrator Mode's own System preset."
And the form holds no fieldset and no legend
```

### A World update

#### Scenario 6: A World update keeps the default Scenario only while the form still holds it

```gherkin
Given a seeded World whose default Scenario is "test_intro", which its Scenarios hold
When the client POST /worlds/{key} with the full form whose Scenarios still hold "test_intro"
Then the response is a 200 with an empty body
And the stored World names "test_intro" as its default Scenario
When the client POST /worlds/{key} with the full form whose Scenarios no longer hold "test_intro"
Then the response is a 200 with an empty body
And the stored World names no default Scenario
```

### A failed World update

#### Scenario 7: A World update whose map or Scenarios field is not JSON answers 400

```gherkin
Given a seeded World
When the client POST /worlds/{key} with the name "Typed Name" and either a map field or a Scenarios field that is not JSON
Then each response status is "400 Bad Request"
And the first line of each body starts with `The World "Typed Name" was not saved: Invalid map JSON` or `The World "Typed Name" was not saved: Invalid scenarios JSON`
```

#### Scenario 8: A World create whose map or Scenarios field is not JSON answers 400

```gherkin
Given an app with no World of the typed key
When the client POST /worlds with the name "Typed Name" and either a map field or a Scenarios field that is not JSON
Then each response status is "400 Bad Request"
And the first line of each body starts with `The World "Typed Name" was not created: Invalid map JSON` or `The World "Typed Name" was not created: Invalid scenarios JSON`
```

### World creation answers 400 for an existing identifier

#### Scenario 9: Creating a World whose identifier already exists answers 400

```gherkin
Given a seeded world with identifier "if_world", a description and a room map
When the client POST /worlds with a second World whose identifier is "if_world"
Then the response is a 400
And the body names the identifier and says it already exists
And the stored World keeps its name, description, and map
```

### World tree and preview

#### Scenario 10: The World tree and preview pluralise the Game count

```gherkin
Given a seeded World with exactly one Game
When the client GET /screen?parts=worlds
Then the response status is "200 OK"
And the body holds no editor slot and no root element of its own
And the Create New World control and the selected World's Edit World control target `#edit-dialog-body`
And the World's node carries a stable id
And the World preview shows "1 Game" and not "1 Games"
When a second Game is created in that World
And the client GET /screen?parts=worlds
Then the World preview shows "2 Games"
```

#### Scenario 11: Group preview rows show shortened descriptions while the selected World preview shows the full description

```gherkin
Given a seeded World whose description is longer than a shortened preview, and a Character in that World with a long description
When the client GET /screen?parts=worlds
Then the tree shows the World name without its description
And the preview pane shows the full World description
When the client GET /screen?parts=worlds&worlds_selection=world:{key}:characters
Then the Character row shows the start of the Character description, cut at a word, with a cut mark
And the row does not show the end of the Character description
```

#### Scenario 12: The World tree lists the Worlds by name

```gherkin
Given a seeded World "Test World", then a World "Mist Harbour", then a World "apple Orchard"
When the client GET /screen?parts=worlds
Then the World tree lists the Worlds by name, ignoring letter case: "apple Orchard", "Mist Harbour", "Test World"
```

#### Scenario 13: The preview flags Triggers and relationships that name a missing Character or Room

```gherkin
Given a World with a Trigger naming a missing Character, a Trigger naming a missing Room, and a Character whose relationship names a missing Character
When the client requests GET /screen?parts=worlds for the World's Triggers group, each flagged Trigger, and that Character
Then the Triggers group and each flagged Trigger show "never fires" with the missing Character or Room
And the tree marks those Trigger leaves as flagged
And the Character preview flags the relationship as naming nobody
```

#### Scenario 14: A stale selection falls back safely and no Worlds shows an empty-state line

```gherkin
Given a World with no matching Character, World Persona, or Trigger for the requested selection
When the client requests GET /screen?parts=worlds with worlds_selection naming the missing Character, World Persona, or Trigger
Then each response status is "200 OK" and the preview shows that World
When the client requests GET /screen?parts=worlds with worlds_selection naming a missing Free Persona
Then the response status is "200 OK" and the preview shows Free Personas
When the client requests GET /screen?parts=worlds with worlds_selection naming a missing World
Then the response status is "200 OK" and the preview falls back to the first World
Given an engine with no Worlds
When the client requests GET /screen?parts=worlds
Then the tree shows only "Create New World" and "Free Personas"
And the preview pane shows an empty-state line
```

#### Scenario 15: A malformed worlds_selection answers 400 and renders nothing

```gherkin
Given an engine with a seeded World
When the client GET /screen?parts=worlds&worlds_selection=<value> for "", "bogus", "world:", "world:test:unknown", and "free:other"
Then each response status is "400 Bad Request"
And each body is an error fragment naming worlds_selection
And no body holds a template
```

#### Scenario 16: A World, Character, or Trigger whose key holds a colon can be selected

```gherkin
Given a seeded World whose key holds ":" with a Character and a Trigger whose keys also hold ":"
When the client requests GET /screen?parts=worlds and picks the selection values rendered in the tree
And the client requests GET /screen?parts=worlds&worlds_selection=<value> for the World, the Character, and the Trigger
Then each response status is "200 OK" and not "400 Bad Request"
And each preview pane renders the matching World, Character, or Trigger
```

### World delete

#### Scenario 17: The preview pane renders each tree item kind

```gherkin
Given a seeded World with Rooms, Characters (with headshot and profile pictures, card text, relationships, inventory, and a Trigger naming one), a World Persona, ordered Triggers, and a Free Persona, plus a second World with a Character
When the client requests GET /screen?parts=worlds with worlds_selection naming the World, each group (Characters, World Personas, Triggers, and Free Personas), the Character, the World Persona, the Free Persona, and a Trigger
Then the World preview shows the full description, counts of Characters, World Personas, Triggers, and Rooms, and the Games count
And each group preview shows its item list (or empty-state line when empty)
And the Triggers group lists the Triggers in order as condition-to-narration sentences with the note that the first match fires
And the Character preview shows the portraits, card text, relationships, inventory, and Trigger links targeting each Trigger in the tree
And each Persona preview shows its portraits, card text, and inventory
And the Trigger preview shows the condition sentence, direction, and key
And the card text of the second World's Character does not appear when another item is selected
```

#### Scenario 18: The 400 of a World delete pluralises the game count

```gherkin
Given a seeded World with exactly one game
When the client POST /worlds/{key}/delete
Then the response is a 400 that holds the text "Cannot delete world with 1 game"
And the text does not read "1 games"
When a second game is created in that World
And the client POST /worlds/{key}/delete
Then the text reads "Cannot delete world with 2 games"
And the World is still stored
```

#### Scenario 19: A World delete removes a World with no games, and an unknown key changes nothing

```gherkin
Given a seeded World "if_world" with no games
When the client POST /worlds/if_world/delete
Then the response is a 200 with an empty body
And the World is no longer stored
And a following GET /screen?parts=worlds does not list it
When the client POST /worlds/nonexistent/delete
Then the response is a 200 with an empty body
```

#### Scenario 20: Deleting a World deletes its World Personas and keeps free Personas

```gherkin
Given a seeded World "if_world" with no games, a World Persona of "if_world", and a free Persona
When the client POST /worlds/if_world/delete
Then the response is a 200 with an empty body
And a following GET /fragment/games/new no longer lists that World Persona
And it still lists the free Persona
```

#### Scenario 21: A deleted seeded World stays deleted after a restart while a new World arrives

```gherkin
Given a seed folder holding World "seed_a" with a World Persona, World "other", and a free Persona
When the engine boots from the seed folder and the client POST /worlds/seed_a/delete
Then the response is a 200 with an empty body
And a following GET /screen?parts=worlds does not list "seed_a"
When a new World "seed_b" is added to the seed folder and boot seeding runs again
Then a following GET /screen?parts=worlds still does not list "seed_a" and lists "seed_b"
And a following GET /fragment/games/new does not list the World Persona of "seed_a"
```

### The room image of the World form

#### Scenario 23: The default room image field saves a path and drops an empty value

```gherkin
Given a seeded World with no default room image
When the client POST /worlds/{key} with a default room image field of "/x.png"
Then the response is a 200 with an empty body
And the stored World holds the default room image "/x.png"
When the client POST /worlds/{key} with an empty default room image field
Then the response is a 200 with an empty body
And the stored World holds no default room image
When the client POST /worlds with a new key and a default room image field of "/x.png"
Then the response is a 200 with an empty body
And the new stored World holds the default room image "/x.png"
When the client POST /worlds with another new key and an empty default room image field
Then the response is a 200 with an empty body
And that stored World holds no default room image
```

#### Scenario 24: A World update preserves its stored Triggers and Lorebook

```gherkin
Given a seeded World whose Triggers and Lorebook hold entries
When the client POST /worlds/{key} with the full World form
Then the response is a 200 with an empty body
And the stored World keeps its Triggers and its Lorebook
```

#### Scenario 25: A World update keeps its Objectives (with `needs` and `material`) and each Scenario's `objectives` list

```gherkin
Given a seeded World with Objectives carrying `needs` and `material`, and a Scenario whose `objectives` list names starting Objectives
When the client POST /worlds/{key} with the full World form
Then the response is a 200 with an empty body
And the stored World keeps its Objectives with their `needs` and `material`
And its Scenario keeps its `objectives` list
```

#### Scenario 26: Story frame and Writing style save and show in the World edit form

```gherkin
Given a seeded World
When the client POST /worlds/{key} with story_frame and writing_style text
Then the response is a 200 with an empty body
And the stored World holds both texts
And GET /worlds/{key}/edit displays both texts in their textareas
When the client POST /worlds with a new key and story_frame and writing_style text
Then the response is a 200 with an empty body
And the created World holds both texts
```

#### Scenario 27: A blank Story frame or Writing style leaves no trace in a prompt

```gherkin
Given a preset with `{{story_frame}}` and `{{writing_style}}`, each on a line of its own
And a World with a Story frame and a Writing style that name `{{user}}`
When the client POST /action
Then the prompt holds the Story frame after its lead-in inside <StoryFrame> and the Writing style inside <WorldWritingStyle>, with the Persona's name for `{{user}}`
Given a World whose Story frame and Writing style are blank
When the client POST /action
Then the prompt holds no placeholder, no lead-in, no <StoryFrame> and no <WorldWritingStyle>
And the empty line after each placeholder goes with it
```

#### Scenario 28: A Scenario's Start premise saves and loads through the World form

```gherkin
Given a seeded World whose Scenario carries a Start premise in scenarios_json
When the client POST /worlds/{key} with the full World form carrying that Scenario's start_premise
Then the response is a 200 with an empty body
And the stored World keeps that Scenario's start_premise
And GET /worlds/{key}/edit renders that start_premise inside scenarios_json
```

### World export and import

#### Scenario 29: Exporting a World returns a zip World file with its edits, Characters, World Personas, and images

```gherkin
Given a seeded World with Characters, a World Persona, a Free Persona, static images, an uploaded portrait, and user edits to the World
When the client GET /worlds/{key}/export
Then the response status is "200 OK" with Content-Type "application/zip" and a Content-Disposition attachment filename ending in ".zip"
And the zip holds format.json, worlds/{key}/world.json, map.json, triggers.json, lorebook.json, objectives.json, characters/{key}/*.json, personas/{key}/*.json, and the images used by the World, its Characters, and its World Personas
And the zip reflects the player's current edits, names uploaded images by their data/images path in the zip, and holds no Free Personas, no settings.json, and no prompt_presets
And unpacking the zip into an empty directory loads cleanly as a data folder
```

#### Scenario 30: Exporting an unknown World answers 404

```gherkin
Given no World with key "missing_world"
When the client GET /worlds/missing_world/export
Then the response status is "404 Not Found"
And the body is an error fragment naming "missing_world"
```

#### Scenario 31: Importing a World file stores the World, Characters, World Personas, and images atomically

```gherkin
Given a valid World file exported from a World with Map, Scenarios, Story frame, Writing style, Triggers, Lorebook, Objectives, Characters, World Personas, and images
When the client POST /worlds/import with multipart field "world_file" carrying the zip
Then the response status is "200 OK"
And the response carries the X-Chronicler-World-Selection header naming the imported World
And the imported World, its Characters, its World Personas, and its images are stored and readable
```

#### Scenario 32: Importing a World file whose key already exists or is reserved creates a copy

```gherkin
Given an existing World with key "the_pk_girl" and name "The PK Girl"
When the client POST /worlds/import with a World file for "the_pk_girl"
Then the response status is "200 OK"
And the imported World has a new key and a clear copy name
And its Characters and World Personas belong to the new World key and do not overwrite the existing World or Personas
And the existing World stays unchanged
```

#### Scenario 33: Hostile or invalid World files answer 400 or 413 and change nothing

```gherkin
Given a seeded engine state
When the client POST /worlds/import with a missing file, non-zip bytes, a damaged zip, a missing format.json, a newer format version, a missing world.json, a path traversal entry, an oversized unpacked archive, or an image that fails the image check: not PNG, JPEG or WebP, damaged, animated, or more than 40 million pixels
Then each response answers 400 (or 413 when the upload exceeds the compressed limit) with an error fragment
And no World, Character, Persona, or uploaded image is created or modified
```

### World key validation and active-Room guard

#### Scenario 34: Creating a World with an unsafe key answers 400 and stores nothing

```gherkin
Given an app state with no World for the submitted key
When the client POST /worlds with a key holding "/", "?", "#", "%", whitespace, an uppercase letter, or a leading digit
Then each response status is "400 Bad Request"
And the first line of each body starts with `The World "Typed Name" was not created:`
And no World is stored for that key
```

#### Scenario 35: A World update removing a map Room where an existing Game stands answers 400 while kept and added Rooms pass

```gherkin
Given a seeded World with map Rooms "hall" ("Great Hall") and "cellar" ("Wine Cellar")
And an existing Game "Courtyard Game" standing in "hall"
When the client POST /worlds/{key} with a map that removes "hall"
Then the response status is "400 Bad Request"
And the first line of the body starts with `The World "Typed Name" was not saved:` and names the removed Room and "Courtyard Game"
And the stored World keeps its map unchanged
When the client POST /worlds/{key} with a map that keeps "hall" and removes "cellar"
Then the response is a 200 with an empty body
And the stored World holds the updated map
When a Game of that World stands in an added Room outside the map and the client POST /worlds/{key} with a map that removes "hall"
Then the response is a 200 with an empty body
And the stored World holds the updated map
```

#### Scenario 36: Importing a World file runs the image check on its images and a re-export keeps equal images

```gherkin
Given a World file whose image is a transparent PNG with a text chunk, trailing bytes and a width over 2048
When the client POST /worlds/import with that World file
Then the response is 200 and the imported World names "/images/<hash>"
And GET /images/<hash> answers the cleaned, shrunk PNG without the text chunk or trailing bytes
When the client exports that imported World and imports the file again
Then the second import names the same "/images/<hash>" and GET answers the same bytes
```

### World System preset

#### Scenario 37: A World System preset saves, shows in the edit form, and refuses invalid presets

```gherkin
Given a seeded World in Novel mode and a System preset "World System" that allows only Novel
And an Interactive Fiction-only System preset "IF Only System" and a Quantifier preset "Quantifier X"
When the client POST /worlds/{key} with system_preset="system_world"
Then the response is a 200 with an empty body
And the stored World carries system_preset "system_world"
And GET /worlds/{key}/edit lists "Mode default" first and "World System" selected, and lists no Quantifier preset
When the client POST /worlds/{key} with system_preset="system_missing"
Then the response is a 400 and the first line of the body starts with `The World "Typed Name" was not saved:` and says "Preset not found: system_missing"
When the client POST /worlds/{key} with system_preset="quantifier_x"
Then the response is a 400 and the first line names "Quantifier X"
When the client POST /worlds/{key} with system_preset="system_if_only"
Then the response is a 400 and the first line names "IF Only System" and says the preset is not allowed for Novel mode
And the stored World still carries system_preset "system_world"
When the client POST /worlds with a new World key and system_preset="system_world"
Then the response is a 200 with an empty body and the created World carries system_preset "system_world"
When the client POST /worlds/{key} with system_preset=""
Then the stored World carries no system_preset
```

#### Scenario 38: A new Game takes its World's System preset and the Mode defaults for the other presets

```gherkin
Given a seeded World in Interactive Fiction mode with system_preset "World System", a System preset that allows Interactive Fiction and carries "World preset instructions."
And a Novel mode default System preset that differs from "World System"
When the client GET /fragment/games/new
Then the System preset select has "World System" selected
And the Quantifier, Objective check, Impersonate and Options selects have the Interactive Fiction Mode defaults selected
And the World option's data-settings carries its System preset "World System"
And the World option's data-mode-defaults carries "World System" for Interactive Fiction and the Novel Mode default for Novel
When a Game of that World is created without choosing presets
Then the Game's System preset is "World System"
When the client GET /fragment/games/{game_id}/settings for that Game
Then the form's data-mode-defaults carries "World System" for Interactive Fiction and the Novel Mode default for Novel
```

#### Scenario 39: A World with an absent System preset shows it as missing and starting refuses it

```gherkin
Given a seeded World in Interactive Fiction mode with system_preset "gone_world_system", which no stored preset has
When the client GET /fragment/games/new
Then the System preset select has "(missing) gone_world_system" selected
When the client POST /games for that World with the form fields that the New Game form sent
Then the response is a 400 naming "gone_world_system" and saying it was not found
And no Game of that World is created
```

#### Scenario 40: A World with an absent System preset can be renamed but not change its preset or Mode

```gherkin
Given a seeded World in Novel mode with system_preset "gone_world_system", which no stored preset has
When the client POST /worlds/{key} with the World's name changed to "Renamed World" and the same system_preset
Then the stored World is named "Renamed World" and still carries system_preset "gone_world_system"
When the client POST /worlds/{key} with system_preset="other_missing_system"
Then the response is a 400 saying "Preset not found: other_missing_system"
When the client POST /worlds/{key} with narrator_mode="interactive_fiction" and the same system_preset
Then the response is a 400 saying "Preset not found: gone_world_system"
And the stored World still carries system_preset "gone_world_system"
```
