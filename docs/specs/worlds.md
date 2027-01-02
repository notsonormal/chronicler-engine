# Feature Spec: Worlds

Endpoints:
- `GET /screen?parts=worlds&world_address=<address>&spoilers=1`, each parameter optional
- `POST /quick-setup`
- `GET /fragment/worlds/import`
- `POST /worlds/:key/settings`
- `POST /worlds/:key/settings/room-image`
- `POST /worlds/:key/scenarios`, `/scenarios/:id` and `/scenarios/:id/delete`
- `POST /worlds/:key/lore`, `/lore/:id` and `/lore/:id/delete`
- `GET /fragment/worlds/:key/rooms/new` and `/regions/new`
- `POST /worlds/:key/rooms`, `/rooms/:id`, `/rooms/:id/image` and `/rooms/:id/delete`
- `POST /worlds/:key/regions`, `/regions/:id` and `/regions/:id/delete`
- `GET /fragment/worlds/:key/versions` and `POST /worlds/:key/versions/:number/restore`
- `GET /worlds/:key/export`
- `POST /worlds/import`
- `POST /worlds/:key/delete`

## Scenarios

### World Narrator Mode, Perspective and Tense

#### Scenario 1: The World settings save Narrator Mode, Perspective and Tense
```gherkin
Given a seeded World in Interactive Fiction mode with perspective "second" and tense "past"
When the client saves narrator_mode="novel", then narrative_perspective="third", then narrative_tense="present"
Then each response is a 200 with an empty body
And the stored World carries mode "novel", perspective "third", and tense "present"
```

#### Scenario 2: An unknown Narrator Mode, Perspective or Tense answers 400 and writes nothing
```gherkin
Given a seeded World in Interactive Fiction mode with perspective "second" and tense "past"
When the client saves the value "warp_drive" as each of the three
Then each response is a 400
And the first line of each body starts with `The World "IF World" was not saved:` and names "warp_drive"
And the stored World still carries mode "interactive_fiction", perspective "second", and tense "past"
```

### Options toggle grammar

#### Scenario 3: The options toggle obeys the checkbox grammar
```gherkin
Given a seeded world with options_always_on disabled
When the client saves options_always_on as "false" and "true", as a ticked box posts it
Then the stored world's options_always_on is true
When the client saves options_always_on as "false" alone
Then the stored world's options_always_on is false
```

### The World settings

#### Scenario 4: The World settings show the stored choices and the hints of the fields
```gherkin
Given a seeded world with key "if_world" in Interactive Fiction mode (Second person, Past)
When the client asks for the editor of the World
Then the fields post to /worlds/if_world/settings
And the Narrator Mode, Perspective and Tense selects show the stored values
And the page holds the hints of Description, Writing style, and of the three choices
And the System preset select shows the World's own preset or Mode default
```

#### Scenario 5: The Quick setup screen holds the fields that it posts

```gherkin
Given a fresh app state
When the client GET /screen?parts=worlds&world_address=quick-setup
Then the body is a form that posts to /quick-setup with one "Create World" button
And it holds an input named for each field that the route reads: name, description, room, room_description, character, character_description, persona, persona_description and opening
```

### The default starting scenario

#### Scenario 6: Deleting the default starting scenario leaves the World without one
```gherkin
Given a seeded World whose default starting scenario is "test_intro"
When the client saves the name of that starting scenario
Then the World still names "test_intro" as its default
When the client deletes it
Then the response names the default starting scenario
And the stored World names no default
```

### The list of Worlds and the editor

#### Scenario 10: The list of Worlds pluralises the Game count

```gherkin
Given a seeded World with exactly one Game
When the client GET /screen?parts=worlds
Then the response status is "200 OK"
And the body holds no editor slot and no root element of its own
And "Create New World" links to the Quick setup and "Import World" targets `#edit-dialog-body`
And the World's row carries a stable id, links to the page of the World and shows "1 Game" and not "1 Games"
When a second Game is created in that World
And the client GET /screen?parts=worlds
Then the row shows "2 Games"
```

#### Scenario 12: The list of Worlds is in the order of their names

```gherkin
Given a seeded World "Test World", then a World "Mist Harbour", then a World "apple Orchard"
When the client GET /screen?parts=worlds
Then the list shows the Worlds by name, ignoring letter case: "apple Orchard", "Mist Harbour", "Test World"
```

#### Scenario 13: The editor flags Triggers and relationships that name a missing Character or Room

```gherkin
Given a World with a Trigger naming a missing Character, a Trigger naming a missing Room, and a Character whose relationship names a missing Character
When the client requests the editor of that World, the page of each of the two Triggers, and the page of that Character
Then the list of parts flags both Triggers
And each Trigger page says that it never fires and names the missing Character or Room
And the Character page says that the relationship names nobody
```

#### Scenario 14: A stale address falls back safely and no Worlds shows an empty-state line

```gherkin
Given a World
When the client requests the editor with an address that names a Character, World Persona, Trigger or kind of part that the World does not hold
Then each response is the page of the World settings
When the client requests the screen with the address of a missing World, or an address that names no screen
Then the response is the list of Worlds
Given an engine with no Worlds
When the client GET /screen?parts=worlds
Then the list holds "Create New World", the Free Personas and an empty-state line, and no World
```

#### Scenario 16: A part whose key holds a colon can be selected

```gherkin
Given a seeded World whose key holds ":" with a Character and a Trigger whose keys also hold ":"
When the client follows the links of that World's editor to the Character and to the Trigger
Then each page renders that Character or Trigger
```

### World delete

#### Scenario 17: The page of a part and the list of Worlds show what they hold

```gherkin
Given a World with a Character with pictures, card text, a relationship and an inventory, a Trigger that names the Character, a World Persona, and a Free Persona
When the client requests the page of the Character, of the World Persona and of the Trigger
Then the Character page shows the pictures, card text, relationship, inventory and a link to the Trigger
And the World Persona page shows its pictures, card text and inventory
And the Trigger page shows when it fires and its direction
And the list of Worlds shows the Free Persona with its headshot, description and the control that opens its dialog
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

### The Default Room Image

#### Scenario 23: The Default Room Image saves a picture and drops an empty value
```gherkin
Given a seeded World with no default room image
When the client POST /worlds/{key}/settings/room-image with the picture "/x.png"
Then the response is a 200 with an empty body
And the stored World holds the default room image "/x.png"
When the client posts an empty picture
Then the stored World holds no default room image
```

#### Scenario 24: Saving a field keeps the Triggers, the Lorebook and the Objectives
```gherkin
Given a seeded World with Triggers, Lorebook entries, Objectives with `needs` and `material`, and a starting scenario that names an Objective
When the client saves the name of the World and the name of the starting scenario
Then the stored World holds both names
And it keeps its Triggers, its Lorebook, its Objectives and the Objectives of the starting scenario
```

#### Scenario 26: Story frame and Writing style save and show in the World settings
```gherkin
Given a seeded World
When the client saves a story_frame and a writing_style
Then the stored World holds both texts
And the World settings show both texts in their boxes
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

#### Scenario 28: A Start premise saves and shows on the page of its starting scenario
```gherkin
Given a seeded World with a starting scenario
When the client saves its start_premise
Then the stored starting scenario holds it
And the page of the starting scenario shows it in its box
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
And the response carries the X-Chronicler-World-Address header naming the page of the imported World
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

#### Scenario 35: A delete of a Room where an existing Game stands answers 400, while other Rooms pass

```gherkin
Given a seeded World with map Rooms "hall" ("Great Hall") and "cellar" ("Wine Cellar")
And an existing Game "Courtyard Game" standing in "hall"
And no starting scenario starts in "hall"
When the client POST /worlds/{key}/rooms/hall/delete
Then the response status is "400 Bad Request"
And the first line of the body starts with `The Room "Great Hall" was not deleted:` and names the Room and "Courtyard Game"
And the stored World keeps its map unchanged
When the client POST /worlds/{key}/rooms/cellar/delete
Then the response is a 200
And the stored World has only "hall"
When a Game of that World stands in an added Room outside the map and the client POST /worlds/{key}/rooms/hall/delete
Then the response is a 200
And the stored World has no Room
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

### The page of a World and the Quick setup

#### Scenario 37: The page of a World holds no spoilers until they are asked for

```gherkin
Given the shipped Worlds
When the client requests the page of "the_pk_girl"
Then the page shows the description and the starting scenarios that a person may read
And it holds no name of Octal, of Katryn or of the starting scenario "Missing"
When the client requests it with spoilers=1
Then the page holds all three
```

#### Scenario 38: The Quick setup makes a World that a Game can start in

```gherkin
Given an app state
When the client POST /quick-setup with a Persona name of blanks
Then the response is a 400 and no World is stored
When the client POST /quick-setup with every field filled
Then the response is a 200 and X-Chronicler-World-Address names the editor of the made World
And the World has one Room and one starting scenario
And the New Game dialog of that World offers the World Persona
```

### The World settings and Find

#### Scenario 39: Every field of the World settings is read and changed

```gherkin
Given the editor of each shipped World
When every field of the World settings, the Default Room Image too, is posted as the page shows it
Then the World is equal to what it was
When each field is changed
Then the page shows the changed value
```

#### Scenario 40: Find shows the parts that have the words

```gherkin
Given the editor of "the_pk_girl"
When the client asks for it with world_find=katryn
Then the list shows the Characters that have the word, with the match marked and a link to each
When the client asks with words that no part has
Then the list says that nothing in this World has them
```

#### Scenario 41: A refused setting says why and changes nothing

```gherkin
Given a World
When the client saves the name of the World settings as blanks
Then the response is a 400 that says the World was not saved
And the World is unchanged
```

#### Scenario 42: A selection of the former tree opens the page or the part

```gherkin
Given a browser tab that still holds a selection of the former tree
When the client asks for world_address=world:<key>
Then the page of that World shows
When it names a part or Story lines of the World
Then the editor shows with that part, or the nearest screen that exists
```

#### Scenario 43: Every field of every shipped part is read and changed

```gherkin
Given the page of each Region, Room, starting scenario, Character, World Persona, Lore entry, Objective, Event and Nudge of the shipped Worlds
When every field is posted as the page shows it
Then the World and its cards are equal to what they were
When each field of one page of each kind and set of fields in a World is changed
Then the page shows the changed value, except that an Event that ends an Objective stays an Event
```

#### Scenario 44: A Narrator Mode that the engine does not know shows as it is

```gherkin
Given a World whose stored Narrator Mode the engine does not know
When the World settings open
Then the Narrator Mode shows the stored value, marked as unknown
```

### World System preset

#### Scenario 45: A World System preset saves, shows on the World settings, and refuses invalid presets

```gherkin
Given a seeded World in Novel mode and a System preset "World System" that allows only Novel
And an Interactive Fiction-only System preset "IF Only System" and a Quantifier preset "Quantifier X"
When the client POST /worlds/{key}/settings with system_preset="system_world"
Then the response is a 200 with an empty body
And the stored World carries system_preset "system_world"
And the World settings show "Mode default" first and "World System" selected, and offer no preset of another kind or Mode
When the client saves a preset that is missing, that is of another kind, or that does not allow Novel
Then the response is a 400 whose first line says that the World was not saved and why
And the stored World still carries system_preset "system_world"
When the client saves narrator_mode="interactive_fiction"
Then the stored World carries no system_preset
And the response says that System preset is now Mode default
```

#### Scenario 46: A new Game takes its World's System preset and the Mode defaults for the other presets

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

#### Scenario 47: A World with an absent System preset shows it as missing and starting refuses it

```gherkin
Given a seeded World in Interactive Fiction mode with system_preset "gone_world_system", which no stored preset has
When the client GET /fragment/games/new
Then the System preset select has "(missing) gone_world_system" selected
When the client POST /games for that World with the form fields that the New Game form sent
Then the response is a 400 naming "gone_world_system" and saying it was not found
And no Game of that World is created
```

#### Scenario 48: A World with an absent System preset can be renamed but not change its preset or Mode

```gherkin
Given a seeded World in Novel mode with system_preset "gone_world_system", which no stored preset has
When the client saves the name "Renamed World" and then the same system_preset
Then the stored World is named "Renamed World" and still carries system_preset "gone_world_system"
And the World settings show "(missing) gone_world_system" selected
When the client saves system_preset="other_missing_system"
Then the response is a 400 saying "Preset not found: other_missing_system"
When the client saves narrator_mode="interactive_fiction"
Then the response is a 400 saying "Preset not found: gone_world_system"
And the stored World still carries system_preset "gone_world_system"
```

#### Scenario 49: The page of a World with spoilers shows every written text

```gherkin
Given the shipped Worlds
When the client requests the page of each with spoilers=1
Then it holds every text that an author wrote in the World, its Characters and its World Personas
And {{user}} reads as the World Persona's name when there is one Persona, else as "the player"
```

#### Scenario 50: The list of Versions names what each version changed

```gherkin
Given a World made by Quick setup, whose description was saved once
When the client GET /fragment/worlds/{world_key}/versions
Then the newest version names "World settings"
And version 1 says that it is the World before its first edit
```

#### Scenario 51: A World that has a Game says so, and asks no delete question

```gherkin
Given a World whose Event text says {{user}}, with one World Persona
When the client reads its page with spoilers
Then the page names the Persona where the text says {{user}}
And the delete button asks first, and the editor says nothing of Games
When a Game starts in the World
Then the editor says "1 Game uses this World. Edits reach it at once."
And the delete button asks nothing, because the delete is refused
```
