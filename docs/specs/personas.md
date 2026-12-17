# Feature Spec: Personas

Endpoints:
- `GET /fragment/worlds/:world_key/personas/new`
- `POST /worlds/:world_key/personas`
- `GET /fragment/worlds/:world_key/personas/:key/edit`
- `POST /worlds/:world_key/personas/:key`
- `POST /worlds/:world_key/personas/:key/delete`
- `GET /fragment/personas/new`
- `POST /personas`
- `GET /fragment/personas/:key/edit`
- `POST /personas/:key`
- `POST /personas/:key/delete`
- `GET /fragment/worlds/:world_key/personas/:key/copy`
- `GET /fragment/personas/:key/copy`
- `POST /worlds/:world_key/personas/:key/copy`
- `POST /personas/:key/copy`
- `GET /images/:hash`

The copy request names its source in the path. It names its target in the form field `target`. Its value is `world:<key>` for a World or `free` for the Free Personas.

The Persona editor, copy dialog, and delete confirmation dialog open inside `#edit-dialog-body`. A create or an edit is a `multipart/form-data` request: its text fields are the card, and its optional files `headshot_upload` and `profile_upload` are the portrait uploads. Valid creates, edits, copies, and deletes return an empty 200 and bump the revision stamp. A copy also names the copy's selection and editor in `X-Chronicler-Copy-Selection` and `X-Chronicler-Copy-Edit`. Invalid values or conflicts return 400 naming the rule. Requests targeting a missing World or deleted Persona return 404.

## Scenarios

#### Scenario 53.1: Creating a World Persona and a Free Persona saves all fields, trims name, drops blank inventory lines, and allows empty optional fields

```gherkin
Given a World "redmist_estate"
When the client POST /worlds/redmist_estate/personas with key "clara_redmist", name "  Clara Redmist  ", description, personality, scenario, example_dialogue, secrets, headshot_image, profile_image, and inventory "\n  silver locket \n\n  brass key  \n"
Then the response is 200 with an empty body
And the stored World Persona "clara_redmist" belongs to "redmist_estate" with trimmed name "Clara Redmist", inventory ["silver locket", "brass key"], and both image paths
When the client POST /personas with key "nomad_kai", name "  Nomad Kai  ", and empty optional fields
Then the response is 200 with an empty body
And the stored Free Persona "nomad_kai" has no World, trimmed name "Nomad Kai", and empty optional fields
```

#### Scenario 53.2: Creating a Persona refuses blank names, bad keys, deleted seed keys, duplicate keys across Worlds and Free Personas, and duplicate names in the same place with 400

```gherkin
Given Worlds "test" and "second_world", World Persona "test_resident" ("Test Resident") in "test", Free Persona "test_player" ("Test Player"), and a deleted seed Persona key "removed_persona"
When the client POST /worlds/test/personas or POST /personas with a blank or whitespace-only name
Then every response is 400 and nothing is created
When the client POST /worlds/test/personas or POST /personas with invalid keys ("BadKey", "9lives", "_lead", "bad-key", 65 letters, or empty)
Then every response is 400 and nothing is created
When the client POST /worlds/test/personas with duplicate key "test_player" or POST /personas with duplicate key "test_resident" or deleted seed key "removed_persona"
Then every response is 400 and nothing is created
When the client POST /worlds/test/personas with duplicate name "  test resident  " or POST /personas with duplicate name "  test player  "
Then every response is 400 and nothing is created
When the client POST /worlds/second_world/personas with key "other_resident" and name "Test Resident", and POST /personas with key "free_resident" and name "Test Resident"
Then both responses are 200 and both Personas are stored
```

#### Scenario 53.3: Editing a Persona saves updates, keeps the immutable key, refuses same-place duplicate names, and reaches the next Game call including its name

```gherkin
Given an active Game in World "test" playing Free Persona "test_player", another Free Persona "wanderer" ("Wanderer"), and World Personas "local_guide" ("Local Guide") and "gate_warden" ("Gate Warden") in World "test"
When the client POST /personas/test_player with updated sheet fields including name "  Captain Rowan  ", altered form field key "hijack", inventory, and portraits
Then the response is 200 with an empty body
And the stored Free Persona remains under key "test_player" with trimmed name "Captain Rowan" and updated fields
When the client sends an Action and an Impersonate Action
Then the Action prompt carries the updated Persona name "Captain Rowan", description, personality, and scenario, and the Impersonate prompt carries "Captain Rowan", description, example_dialogue, and secrets
When the client POST /personas/test_player with name "  wanderer  "
Then the response is 400 and the stored Persona keeps name "Captain Rowan"
When the client POST /worlds/test/personas/local_guide with name "  Senior Guide  ", altered form field key "hijack_world_key", description, inventory, and headshot
Then the response is 200 with an empty body
And the stored World Persona remains under key "local_guide" in World "test" with trimmed name "Senior Guide" and updated fields
When the client POST /worlds/test/personas/local_guide with name "  gate warden  "
Then the response is 400 and the stored World Persona keeps name "Senior Guide"
When the client POST /personas/copy for a Free Persona keyed "copy" with name "  Copycat Prime  "
Then the response is 200 with an empty body and the stored Free Persona "copy" has name "Copycat Prime"
```

#### Scenario 53.4: Edit and create Persona forms show Card, Inventory, and Portrait tabs without Relationships or Triggers, and list seed images recursively

```gherkin
Given an app configured with seed directory "tests/data" and a World "redmist_estate" with World Persona "julian" and Free Persona "test_player"
When the client GET /fragment/worlds/redmist_estate/personas/julian/edit and GET /fragment/personas/test_player/edit
Then both responses are 200
And each form includes the Card, Inventory, and Portrait tabs, no Relationships or Triggers tabs, a readonly key input, and seed images from both "data/images/" subfolders and "tests/data/images/"
When the client GET /fragment/worlds/redmist_estate/personas/new and GET /fragment/personas/new
Then both responses are 200 and include an editable autokey input
```

#### Scenario 53.5: Deleting an unused World Persona or Free Persona removes it and blocks key reuse

```gherkin
Given an unused World Persona "julian" in "redmist_estate" and an unused Free Persona "wanderer"
When the client POST /worlds/redmist_estate/personas/julian/delete and POST /personas/wanderer/delete
Then both responses are 200 with empty bodies
And both Personas are removed
And subsequent creates reusing keys "julian" or "wanderer" answer 400
```

#### Scenario 53.6: Deleting a World Persona or Free Persona used by Games is refused with 400 naming those Games

```gherkin
Given a World Persona "julian" in "redmist_estate" used by Games "Redmist First" and "Redmist Second", and a Free Persona "test_player" used by Game "Free Play"
When the client POST /worlds/redmist_estate/personas/julian/delete
Then the response is 400 naming "Redmist First" and "Redmist Second"
And "julian" remains stored
When the client POST /personas/test_player/delete
Then the response is 400 naming "Free Play"
And "test_player" remains stored
```

#### Scenario 53.7: Opening, saving, or deleting a gone Persona or missing World answers 404 naming the missing record and writes nothing

```gherkin
Given a World "redmist_estate" whose World Persona "julian" was deleted, and a deleted Free Persona "wanderer"
When the client GETs the edit dialog or POSTs an update or delete for "julian" or "wanderer"
Then every response is 404 naming "julian" or "wanderer" and writes nothing
When a World "ephemeral" with World Persona "guest" is deleted by another tab
And the client GETs the new or edit dialog, or POSTs create, update, or delete under World "ephemeral"
Then every response is 404 naming "ephemeral" and writes nothing
```

#### Scenario 53.8: A created World Persona appears in the New Game form of its World only, and matching World and Free Persona names are labeled by group

```gherkin
Given Worlds "test" and "second_world", a created World Persona "Lady Evelyn" in "second_world", and a created Free Persona "Lady Evelyn"
When the client GET /fragment/games/new
Then the Persona select holds "World Personas" followed by "Free Personas"
And "Lady Evelyn" of "second_world" is hidden while "test" is first, and the Free Persona "Lady Evelyn" is visible under "Free Personas"
When a Game of "second_world" becomes active and the client GET /fragment/games/new
Then "Lady Evelyn" of "second_world" is visible under "World Personas" alongside the Free Persona "Lady Evelyn" under "Free Personas"
```

#### Scenario 53.9: Uploading a portrait into a slot of a World Persona or a Free Persona stores the image, names it on the Persona, and serves it at /images/<hash>

```gherkin
Given a World "test"
When the client POST /worlds/test/personas with a PNG file in headshot_upload and a WebP file in profile_upload
And the client POST /personas with a JPEG file in headshot_upload
Then both responses are 200 with an empty body
And the edit form of each Persona names "/images/<hash>" in the slot of its file
And GET /images/<hash> answers 200 with the bytes and a content type taken from the bytes
And the picker of the edit form of the Free Persona lists the uploads
```

#### Scenario 53.10: A Persona file of a refused type or size answers 400 or 413, and a save that fails after the file is read stores nothing

The form of a card save has a size limit of 21 MB: two images of 10 MB and 1 MB for the text fields.

```gherkin
Given a World "test"
When the client POST /worlds/test/personas or /personas with an SVG file in profile_upload
Then the response is 400 naming "profile picture"
When the client POST the same routes with a body larger than 21 MB
Then the response is 413 naming "21 MB"
When the client POST the same routes with a valid PNG file and a bad key
Then the response is 400
When the client POST the same routes with profile_image "/images/<hash>" that no upload holds
Then the response is 400 naming "no longer stored"
When the client POST /personas/gone with a valid PNG file for a missing Persona
Then the response is 404
And after all these requests GET /images/<hash> of the valid PNG answers 404, and the edit form of each refused Persona answers 404
```

#### Scenario 53.11: A Persona upload is deleted with the last card that names it

```gherkin
Given World Persona "resident" and Free Persona "nomad" who both name the same upload in the profile picture
When the client deletes "resident"
Then GET /images/<hash> still answers 200
When the client deletes "nomad"
Then GET /images/<hash> answers 404 and no image is stored
```

#### Scenario 53.12: A Persona copies between a World and free or another World, takes the first free suffix, and leaves a running Game unchanged

```gherkin
Given World "source_world" with World Persona "julian", Worlds "target_world" and "third_world", Free Personas "wanderer" and "julian_2", and deleted Persona key "julian_3"
And a running Game in "source_world" using Persona "julian"
When the client GET /fragment/worlds/source_world/personas/julian/copy
Then the response is 200 and offers "Target World", "Third World", and "Free Personas", never "Source World"
When the client GET /fragment/personas/wanderer/copy
Then the response is 200 and offers only the Worlds as targets, never "Free Personas"
When the client POST /worlds/source_world/personas/julian/copy sends "julian" to "target_world" and to Free Personas, and POST /personas/wanderer/copy sends the Free Persona "wanderer" to "target_world" and "third_world"
Then each response is 200 with an empty body, and its selection and editor headers name the copies "julian_4", "julian_5", "wanderer_2", and "wanderer_3"
And each stored copy belongs to its target and has the source's sheet text, images, and inventory
And each copy's editor dialog opens with its readonly key and the same fields, while both source Personas stay unchanged
And the running Game row and story stay unchanged
```

#### Scenario 53.13: A Persona copy refuses its own place, name clashes, missing records, and a source the create check refuses

```gherkin
Given World "source_world" with World Personas "julian" named "Julian", "local" named "Free Name", blank-named "broken", and deleted "gone_persona"
And World "clash_world" named "Target Clash World" with World Persona "resident" named "Julian"
And Free Personas "free_existing" named "Free Name", "wanderer" named "Wanderer", blank-named "broken_free", and deleted "gone_free"
And World "other_world" and deleted World "gone_world"
When the client copies "julian" from "source_world" to "source_world", or copies Free Persona "wanderer" to Free Personas
Then both responses are 400 for its own place and nothing is written
When the client copies "julian" to "clash_world" or "local" to Free Personas
Then the responses are 400 naming "Julian" with "Target Clash World", and "Free Name" with "Free Personas"
When the client copies blank-named "broken" or "broken_free" to "other_world"
Then both responses are 400 naming the empty name from the create check
When the client copies from a missing World, missing or deleted World or Free Persona, or to a missing or deleted World
Then every response is 404 naming the missing record and nothing is written
When the client opens the copy dialog for a missing World or deleted World or Free Persona
Then every response is 404 naming the missing record
```

#### Scenario 53.14: In a one-World install the World Persona copy dialog offers a submittable Free Personas target

```gherkin
Given a database with one World "lone_world" and its World Persona "julian"
When the client GET /fragment/worlds/lone_world/personas/julian/copy
Then the response is 200 and the only target option is Free Personas with a non-empty value
When the client POST /worlds/lone_world/personas/julian/copy with that target value
Then the response is 200 with headers naming the free copy "julian_2" and its editor, and the copy belongs to no World
```
