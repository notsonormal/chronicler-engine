# Feature Spec: Characters

Endpoints:
- `GET /fragment/worlds/:world_key/characters/new`
- `POST /worlds/:world_key/characters`
- `GET /fragment/worlds/:world_key/characters/:key/edit`
- `POST /worlds/:world_key/characters/:key`
- `GET /fragment/worlds/:world_key/characters/:key/delete`
- `POST /worlds/:world_key/characters/:key/delete`
- `GET /fragment/worlds/:world_key/characters/:key/copy`
- `POST /worlds/:world_key/characters/:key/copy`
- `GET /images/:hash`

## Scenarios

#### Scenario 1: Creating a Character saves all fields, trims name, drops blank inventory lines and empty relationship rows

```gherkin
Given a World "redmist_estate" with an existing Character "gabriella"
When the client POST /worlds/redmist_estate/characters with key "elara_vance", name "  Elara Vance  ", colour " #FF9ECB ", description, personality, scenario, example_dialogue, secrets, headshot_image, profile_image, inventory "\n  silver ring \n\n  lantern  \n", and relationships including a completely blank row and a row pointing at "gabriella"
Then the response is 200 with an empty body
And the stored Character "elara_vance" has trimmed name "Elara Vance", normalized colour "#ff9ecb", inventory ["silver ring", "lantern"], only the non-empty relationship with "gabriella", and both image paths
```

#### Scenario 2: Creating a Character refuses blank names, bad keys, duplicate keys, deleted seed keys, and duplicate names with 400

```gherkin
Given a World "test" with Character "character_1" ("Test Character") and a deleted seed key "removed_seed"
When the client POST /worlds/test/characters with a blank or whitespace-only name
Then the response is 400 and nothing is created
When the client POST /worlds/test/characters with invalid keys ("BadKey", "9lives", "_lead", "bad-key", 65 letters, or empty)
Then every response is 400 and nothing is created
When the client POST /worlds/test/characters with duplicate name "  test character  " or duplicate key "character_1" or deleted seed key "removed_seed" or invalid colour ("red", "#fff", "#12345g")
Then every response is 400 and nothing is created
```

#### Scenario 3: Editing a Character saves updates, keeps the immutable key, and preserves flagged missing-Character relationships

```gherkin
Given a Character "gabriella" whose relationships include a missing Character key "ghost_char"
When the client POST /worlds/redmist_estate/characters/gabriella with updated sheet fields, an altered form field id "hijack", inventory, and the relationship with "ghost_char"
Then the response is 200 with an empty body
And the stored Character remains under key "gabriella" with updated fields and still keeps the relationship naming "ghost_char"
When the client POST /worlds/redmist_estate/characters/gabriella with the name of another Character in "redmist_estate"
Then the response is 400 and the stored Character is unchanged
```

#### Scenario 4: Relationships refuse self, duplicate target, blank description, blank target, and malformed JSON with 400

```gherkin
Given a World with Characters "alpha" and "beta"
When the client submits a relationship with "alpha" targeting "alpha", two rows both targeting "beta", a row targeting "beta" with whitespace-only description, a row with empty target and non-empty description, or invalid relationships_json
Then every response is 400 and the stored Character is unchanged
```

#### Scenario 5: Edit and create forms show plain-text Triggers without links and list seed images recursively

```gherkin
Given an app configured with an extra data folder and a World containing Character "gabriella", Trigger "Gabriella Introduction", a Trigger without narration keyed "gabriella_silent_flag", and a missing-Character relationship
When the client GET /fragment/worlds/redmist_estate/characters/gabriella/edit
Then the response is 200
And the form includes a readonly key input, the missing-Character row flag, plain-text "Gabriella Introduction" and the key of a Trigger without narration, "Edit them in the World's Triggers group", no "data-worlds-sel" Trigger links, and seed images from "images/" (including subfolders) across all configured data folders
When the client GET /fragment/worlds/redmist_estate/characters/new
Then the response is 200 and includes an editable autokey input and the save-first Triggers hint
```

#### Scenario 6: Delete confirmation states Games going on, named Triggers stopping, and named Characters keeping a missing name

```gherkin
Given a World with two Games, Character "gabriella" referenced by Trigger "Gabriella Introduction", a Trigger without narration keyed "gabriella_silent_flag", and by Character "carla"'s relationship, and an unreferenced Character "louise"
When the client GET /fragment/worlds/redmist_estate/characters/gabriella/delete
Then the response is 200 and states 2 Games keep playing, "Gabriella Introduction" and "gabriella_silent_flag" will no longer fire, and "Carla" keeps a missing Character name
When the client GET /fragment/worlds/redmist_estate/characters/louise/delete
Then the response is 200 and states 2 Games keep playing and "Nothing else names this Character."
```

#### Scenario 7: Deleting a Character works with Games, leaves a Trigger with a condition on her and relationships intact, and blocks key reuse

```gherkin
Given a World with an Initial Game in which Character "gabriella" is present, and "gabriella" is named by a Trigger and by another Character's relationship
When the client POST /worlds/redmist_estate/characters/gabriella/delete with name="Gabriella"
Then the response is 200 with an empty body
And "gabriella" is removed while the Game, Trigger, and other Character's relationship stay intact
And the next Action in that Game updates the current Room and the Characters present, without "gabriella"
And a subsequent POST /worlds/redmist_estate/characters with id="gabriella" answers 400
```

#### Scenario 8: Editing or deleting a Character deleted by another tab answers 404 with her name and writes nothing

```gherkin
Given Character "gabriella" was already deleted from World "redmist_estate"
When the client GETs the edit or delete dialog, or POSTs an update or delete carrying name="Gabriella" for "gabriella"
Then every response is 404 naming "Gabriella" or "gabriella" and writes nothing
When the client GETs or POSTs Character create, update, or delete endpoints for a missing World
Then every response is 404 naming the missing World
```

#### Scenario 9: Editing a Character reaches the Action prompt and a subsequent edit reaches the Retry prompt of a running Game

```gherkin
Given an Initial Game in World "test" with Character "character_1" present in the starting room
When the client updates "character_1" via POST /worlds/test/characters/character_1 with initial edited card markers and sends an action
Then the Action narrator LLM request carries the updated name, description, personality, scenario, example_dialogue, and secrets
When after the action settles the client updates "character_1" via POST /worlds/test/characters/character_1 with distinct description, personality, and relationship text and sends POST /swipe/new
Then the Retry narrator LLM request carries the newly edited description, personality, and relationship text and not the earlier action markers
```

#### Scenario 10: Uploading a portrait into a slot stores the image, names it on the Character, serves it at /images/<hash>, and shows it in the portrait strip of a Game

```gherkin
Given a World "test" with Character "character_1" in the starting room of an Initial Game, and image files that have nothing to remove
When the client POST /worlds/test/characters with key "uploader" and a PNG file in headshot_upload and a WebP file in profile_upload
Then the response is 200 with an empty body
And the edit form of "uploader" names "/images/<hash>" in both image fields, where each hash is a hash of the file's bytes
And GET /images/<hash> answers 200 with the file's bytes, a content type taken from the bytes, and a long-lived cache header
When the client POST /worlds/test/characters/character_1 with a JPEG file in headshot_upload
Then the portrait strip of the Game shows "/images/<hash>" for "Test Character"
And a file whose name ends in ".svg" but whose bytes are a JPEG file is stored as "image/jpeg"
When the client POST /worlds/test/characters with a PNG file of exactly 10 MB in profile_upload
Then the response is 200 and GET /images/<hash> answers 200
When the client POST /worlds/test/characters/uploader with both names kept in headshot_image and profile_image and an empty file part with an empty file name in each upload field, as a browser sends for a slot with no file
Then the response is 200 and the edit form of "uploader" still names both images
```

#### Scenario 11: A file of a refused type or size, or a damaged or animated file, answers 400 or 413, and a save that fails after the read stores nothing

```gherkin
Given a World "test" with no uploaded image
When the client POST /worlds/test/characters with an SVG file, a GIF file, a WAVE file, a text file, a file of the two bytes of a JPEG start, or an empty file with a file name in headshot_upload
Then every response is 400 naming the slot and "PNG, JPEG or WebP"
When the client POST /worlds/test/characters with a damaged PNG, an animated PNG, an animated WebP, or a PNG that claims 100000 by 100000 pixels in headshot_upload
Then every response is 400 naming the slot and the reason: damaged, animated images not supported yet, or more than 40 million pixels
When the client POST /worlds/test/characters with a PNG file of more than 10 MB in profile_upload
Then the response is 400 naming "10 MB"
When the client POST /worlds/test/characters with a body larger than 21 MB
Then the response is 413 naming "21 MB"
When the client POST /worlds/test/characters with a valid PNG file and a blank name
Then the response is 400
When the client POST /worlds/test/characters/gone with a valid PNG file for a missing Character
Then the response is 404
When the client POST /worlds/test/characters with headshot_image "/images/<hash>" that no upload holds
Then the response is 400 naming "no longer stored"
And after all these requests GET /images/<hash> of the valid PNG answers 404, and the edit form of each refused Character answers 404
When the client GET /images/<hash> for a hash that no upload holds
Then the response is 404
```

#### Scenario 12: An upload stays while a card or the history of a World names it

```gherkin
Given Character "uploader" in World "test", Character "twin" in World "second_world" and Free Persona "keeper", who all name the same upload in their headshot
Then GET /images/<hash> answers 200
When the client saves "uploader" with the headshot cleared
Then the upload stays because "twin" and "keeper" still name it
When the client deletes "twin"
Then the upload stays because "keeper" still names it
When the client saves "keeper" with a seed image path in the headshot
Then GET /images/<hash> answers 200 because the history of each World names it
When the client saves "uploader" with two new files, and then with a third file in the headshot and the second upload kept in the profile
Then GET /images/<hash> of all three files answers 200
When the client deletes "uploader"
Then GET /images/<hash> of every upload answers 200
When both Worlds are deleted
Then GET /images/<hash> of every upload answers 404
```

#### Scenario 13: The portrait picker of the Character editor lists the uploads after the seed images

```gherkin
Given a World "test" and an uploaded image "/images/<hash>" that a Character names
When the client GET /fragment/worlds/test/characters/new
Then each slot's picker lists the seed images and then "/images/<hash>"
```

#### Scenario 14: Deleting a World deletes the uploads that only its cards name

```gherkin
Given World "second_world" with Characters "alone" (PNG upload) and "shared" (JPEG upload) and World Persona "resident" (WebP upload), and Character "elsewhere" in World "test" with the same JPEG upload
When the client POST /worlds/second_world/delete
Then the response is 200 with an empty body
And GET /images/<hash> answers 404 for the PNG and WebP uploads and 200 for the JPEG upload
```

#### Scenario 15: A Character copies to every other World, keeps its key or takes the first free suffix, and leaves a running Game unchanged

```gherkin
Given World "source_keep" with Character "gabriella" carrying sheet text, both images, inventory, a missing-Character relationship, and a Trigger naming her
And Worlds "empty_world", "tombstone_world" with deleted Character key "gabriella", and "crowded_world" with Characters "gabriella" and "gabriella_2"
And a running Game in "source_keep"
When the client GET /fragment/worlds/source_keep/characters/gabriella/copy
Then the response is 200 and offers only "Crowded World", "Empty World", and "Tombstone World" as targets, never "Source Keep"
When the client POST /worlds/source_keep/characters/gabriella/copy with target "world:empty_world", "world:tombstone_world", and "world:crowded_world"
Then each response is 200 with an empty body, and its X-Chronicler-Copy-Selection and X-Chronicler-Copy-Edit headers name the copies "gabriella", "gabriella_2", and "gabriella_3" respectively
And each copy request names its source in the path and its target World in the form field "target", as "world:<key>"
And each copy's editor dialog opens with its readonly key, the same sheet, images, inventory, and relationship text as the source, and the missing Character relationship flagged
And the target Worlds receive no Trigger, the source Character stays unchanged, and the running Game row and story stay unchanged
```

#### Scenario 16: A Character copy refuses its own World, name clashes, missing records, and a source the create check refuses

```gherkin
Given World "source_world" with valid Character "gabriella", deleted Character "gone_char", and Character "broken_char" whose relationship names herself
And World "clash_world" named "Target Clash World" with Character "resident" named "Gabriella"
And World "other_world", and deleted World "gone_world"
When the client POST /worlds/source_world/characters/gabriella/copy with target "world:source_world"
Then the response is 400 and nothing is written
When the client POST /worlds/source_world/characters/gabriella/copy with target "world:clash_world"
Then the response is 400 naming "Gabriella" and "Target Clash World"
When the client POST /worlds/source_world/characters/broken_char/copy with target "world:other_world"
Then the response is 400 with the create's self-relationship refusal
When the client copies from a missing World, a missing or deleted Character, or to a missing or deleted World
Then every response is 404 naming the missing record and nothing is written
When the client opens the copy dialog for a missing or deleted source Character or World
Then every response is 404 naming the missing record
```

#### Scenario 17: A Character copy keeps a suffixed key under the 64-character limit and skips a key named by a source relationship

```gherkin
Given World "source_world" with a 64-character key ending "__b", a 64-character all-letter key, and Character "gabriella" whose relationship names "gabriella_2"
And World "target_world" already holding Characters with those three keys
When the client POST /worlds/source_world/characters/:key/copy copies each Character to "world:target_world"
Then each response is 200 and the copies take the truncated suffixed keys "a…_2", "c…_2", and "gabriella_3" with no trailing underscore before the suffix
And each key fits the 64-character key rule and the copy of "gabriella" keeps her relationship with "gabriella_2"
```

#### Scenario 18: A copy shares an uploaded portrait with its source, so the upload stays while either World has it

```gherkin
Given World "source_world" with Character "uploader" whose portrait is an uploaded image at "/images/<hash>"
When the client copies "uploader" to World "target_world"
Then GET /images/<hash> answers 200 with the image's bytes
When the client deletes the source Character "uploader"
Then GET /images/<hash> still answers 200 because the copy names it
When the client deletes the copied Character
Then GET /images/<hash> still answers 200 because an Undo can show the Character again
When World "source_world" is deleted
Then GET /images/<hash> still answers 200 because the history of "target_world" names it
When World "target_world" is deleted
Then GET /images/<hash> answers 404
```

#### Scenario 19: Editing and copying a Character preserve a Persona relationship

```gherkin
Given World "source_world" with Character "aria" having a Persona relationship and a relationship with Character "bram", and World "target_world"
When the client GET /fragment/worlds/source_world/characters/aria/edit
Then the response is 200 and renders the Persona option selected without flagging it as a missing Character
When the client POST /worlds/source_world/characters/aria with updated Persona relationship text and POST /worlds/source_world/characters/aria/copy to "world:target_world"
Then both the updated Character in "source_world" and the copy in "target_world" preserve the Persona relationship and the relationship with "bram"
```

#### Scenario 20: An uploaded image is cleaned, turned upright and shrunk before it is stored

```gherkin
Given World "test" with no uploaded image
When the client POST /worlds/test/characters with a PNG that has a text chunk and bytes after IEND in headshot_upload
Then the response is 200 and GET /images/<hash> answers the PNG without the text chunk or trailing bytes
And uploading those cleaned bytes again stores the same "/images/<hash>"
When the client POST /worlds/test/characters with a JPEG of 60 by 30 pixels whose EXIF orientation is 6 and whose EXIF holds GPS data in headshot_upload
Then the stored JPEG is 30 by 60 pixels, upright, with no EXIF data
When the client POST /worlds/test/characters with a 4000 by 3000 transparent PNG in headshot_upload
Then the stored image is a PNG of 2048 by 1536 with its transparency kept
When the client POST /worlds/test/characters with a 4000 by 3000 opaque PNG in headshot_upload
Then the stored image is a JPEG of 2048 by 1536
```

#### Scenario 21: Deleting a Character takes her out of the starting scenarios and of what Triggers load, and the confirmation says so

```gherkin
Given a World "redmist_estate" whose starting scenario lists "gabriella" and "carla", with a Lorebook rule for "gabriella", a Trigger "Gabriella Introduction" that loads her and "carla", and a Trigger that only loads her
When the client GET /fragment/worlds/redmist_estate/characters/gabriella/delete
Then the response is 200 and states that Gabriella is taken out of the starting scenario, that her loading mode and key words are deleted, that "Gabriella Introduction" no longer brings her in, and that the second Trigger is deleted
When the client POST /worlds/redmist_estate/characters/gabriella/delete with name="Gabriella"
Then the response is 200 and neither the starting scenario, the Lorebook nor a Trigger loads "gabriella", and the second Trigger is gone
```
