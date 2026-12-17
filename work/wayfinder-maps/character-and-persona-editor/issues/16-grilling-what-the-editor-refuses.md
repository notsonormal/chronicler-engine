# Decide what the editor refuses

Type: grilling (HITL)
Status: claimed
Blocked by: —

## Question

Which values does a save of a Character, a Persona or a Trigger refuse with a 400, and which does it keep and only flag?

## Context

- **Decided so far:**
  - A relationship or a Trigger that names a missing Character or Room is kept and flagged, not refused ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answers 3 and 5).
  - A Trigger key is unique per World and fixed after creation ([the Trigger id](02-grilling-a-stable-id-for-a-trigger.md)). A Character key and a Persona key are fixed after creation too ([the prototype](05-prototype-place-and-layout-of-the-editor.md), Answer 5).
  - A deleted Character key is never reused in its World ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md), Answer 4). A Persona key is unique across all Personas (map Notes, "World first" 5).
  - A copy is refused when the target already has a card with that name ([what a copy carries](14-grilling-what-a-copy-carries.md), Answer 3).
  - An upload accepts PNG, JPEG and WebP up to 10 MB, checked from the bytes ([the portrait upload](06-grilling-where-an-uploaded-portrait-lives.md), Answer 3).
- **Facts** (known, `f67f9d14`): the database refuses two Characters with one key in a World, and two Personas with one key. Nothing refuses two Characters with one name. The World form refuses a map or Scenarios field that is not JSON with a 400 (`docs/specs/worlds.md`, Scenario 25.17), and a create whose key exists (Scenario 25.7).
- **Open questions:**
  - Does a create or an edit refuse a name that another card of the same World (or of the free Personas) already has, as a copy does?
  - What a key may hold (characters, length), and whether the editor fills it from the name, as for a Trigger.
  - Whether a blank name or a blank description is refused.
  - Whether a relationship may name the Character herself, or name one Character twice.
  - Whether "fewer than 0 times" (`Lt` with threshold 0, never true) is refused or flagged. The threshold is a `u32`, so it cannot be negative.

## Output

The answer. It feeds the editor builds [18](18-build-the-character-editor.md), [19](19-build-the-persona-editor.md), [20](20-build-the-trigger-editor.md) and [22](22-build-the-copy.md).
