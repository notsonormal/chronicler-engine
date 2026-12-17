# Feature Spec: Characters

Endpoints:
- `GET /fragment/worlds/:world_key/characters/new`
- `POST /worlds/:world_key/characters`
- `GET /fragment/worlds/:world_key/characters/:key/edit`
- `POST /worlds/:world_key/characters/:key`
- `GET /fragment/worlds/:world_key/characters/:key/delete`
- `POST /worlds/:world_key/characters/:key/delete`

The Character editor and delete confirmation dialog render inside `#edit-dialog-body`. Valid creates, edits, and deletes return an empty 200 and bump the revision stamp. Invalid values or conflicts return 400 naming the rule. Requests targeting a missing World or deleted Character return 404.

## Scenarios

### Scenario 51.1: Creating a Character saves all fields, trims name, drops blank inventory lines and empty relationship rows

```gherkin
Given a World "redmist_estate" with an existing Character "gabriella"
When the client POST /worlds/redmist_estate/characters with key "elara_vance", name "  Elara Vance  ", description, personality, scenario, example_dialogue, secrets, headshot_image, profile_image, inventory "\n  silver ring \n\n  lantern  \n", and relationships including a completely blank row and a row pointing at "gabriella"
Then the response is 200 with an empty body
And the stored Character "elara_vance" has trimmed name "Elara Vance", inventory ["silver ring", "lantern"], only the non-empty relationship with "gabriella", and both image paths
```

### Scenario 51.2: Creating a Character refuses blank names, bad keys, duplicate keys, deleted seed keys, and duplicate names with 400

```gherkin
Given a World "test" with Character "character_1" ("Test Character") and a deleted seed key "removed_seed"
When the client POST /worlds/test/characters with a blank or whitespace-only name
Then the response is 400 and nothing is created
When the client POST /worlds/test/characters with invalid keys ("BadKey", "9lives", "_lead", "bad-key", 65 letters, or empty)
Then every response is 400 and nothing is created
When the client POST /worlds/test/characters with duplicate name "  test character  " or duplicate key "character_1" or deleted seed key "removed_seed"
Then every response is 400 and nothing is created
```

### Scenario 51.3: Editing a Character saves updates, keeps the immutable key, and preserves flagged missing-Character relationships

```gherkin
Given a Character "gabriella" whose relationships include a missing Character key "ghost_char"
When the client POST /worlds/redmist_estate/characters/gabriella with updated sheet fields, an altered form field id "hijack", inventory, and the relationship with "ghost_char"
Then the response is 200 with an empty body
And the stored Character remains under key "gabriella" with updated fields and still keeps the relationship naming "ghost_char"
When the client POST /worlds/redmist_estate/characters/gabriella with the name of another Character in "redmist_estate"
Then the response is 400 and the stored Character is unchanged
```

### Scenario 51.4: Relationships refuse self, duplicate target, blank description, blank target, and malformed JSON with 400

```gherkin
Given a World with Characters "alpha" and "beta"
When the client submits a relationship with "alpha" targeting "alpha", two rows both targeting "beta", a row targeting "beta" with whitespace-only description, a row with empty target and non-empty description, or invalid relationships_json
Then every response is 400 and the stored Character is unchanged
```

### Scenario 51.5: Edit and create forms show plain-text Triggers without links and list seed images recursively

```gherkin
Given an app configured with seed directory "tests/data" and a World containing Character "gabriella", Trigger "Gabriella Introduction", and a missing-Character relationship
When the client GET /fragment/worlds/redmist_estate/characters/gabriella/edit
Then the response is 200
And the form includes a readonly key input, the missing-Character row flag, plain-text "Gabriella Introduction", "Edit them in the World's Triggers group", no "data-worlds-sel" Trigger links, and seed images from both "data/images/" subfolders and "tests/data/images/"
When the client GET /fragment/worlds/redmist_estate/characters/new
Then the response is 200 and includes an editable autokey input and the save-first Triggers hint
```

### Scenario 51.6: Delete confirmation states Games going on, named Triggers stopping, and named Characters keeping a missing name

```gherkin
Given a World with two active Games, Character "gabriella" referenced by Trigger "Gabriella Introduction" and by Character "carla"'s relationship, and an unreferenced Character "louise"
When the client GET /fragment/worlds/redmist_estate/characters/gabriella/delete
Then the response is 200 and states 2 Games keep playing, "Gabriella Introduction" will no longer fire, and "Carla" keeps a missing Character name
When the client GET /fragment/worlds/redmist_estate/characters/louise/delete
Then the response is 200 and states 2 Games keep playing and "Nothing else names this Character."
```

### Scenario 51.7: Deleting a Character works with active Games, leaves Triggers and relationships intact, and blocks key reuse

```gherkin
Given a World with an active Game, Character "gabriella" named by a Trigger and by another Character's relationship
When the client POST /worlds/redmist_estate/characters/gabriella/delete with name="Gabriella"
Then the response is 200 with an empty body
And "gabriella" is removed while the Game, Trigger, and other Character's relationship stay intact
And a subsequent POST /worlds/redmist_estate/characters with id="gabriella" answers 400
```

### Scenario 51.8: Editing or deleting a Character deleted by another tab answers 404 with her name and writes nothing

```gherkin
Given Character "gabriella" was already deleted from World "redmist_estate"
When the client GETs the edit or delete dialog, or POSTs an update or delete carrying name="Gabriella" for "gabriella"
Then every response is 404 naming "Gabriella" or "gabriella" and writes nothing
When the client GETs or POSTs Character create, update, or delete endpoints for a missing World
Then every response is 404 naming the missing World
```

### Scenario 51.9: Editing a Character reaches the Action prompt and a subsequent edit reaches the Retry prompt of a running Game

```gherkin
Given an active Game in World "test" with Character "character_1" present in the starting room
When the client updates "character_1" via POST /worlds/test/characters/character_1 with initial edited card markers and sends an action
Then the Action narrator LLM request carries the updated name, description, personality, scenario, example_dialogue, and secrets
When after the action settles the client updates "character_1" via POST /worlds/test/characters/character_1 with distinct description, personality, and relationship text and sends POST /swipe/new
Then the Retry narrator LLM request carries the newly edited description, personality, and relationship text and not the earlier action markers
```
