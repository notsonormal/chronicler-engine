# Decide what the editor refuses

Type: grilling (HITL)
Status: resolved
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

## Answer

Accepted by the owner on 2026-12-16, as seven proposals of an lplan round.

1. **A name is unique in its place, with the copy's rule.** A Character's name is unique in her World. A Persona's name is unique among the Personas of her World, or among the free Personas. The check trims spaces and ignores case. It holds for a create, an edit and a copy. A World Persona and a free Persona may share a name, so the New Game form labels each Persona as free or of the World. The reason: the narrator knows Characters by name only (the card header `--- Gabriella ---` and the relationship lines), so two Characters with one name in a World are the same person to it.
2. **A key holds lowercase `a`-`z`, digits and `_`, starts with a letter, and has at most 64 characters.** This holds for Character, Persona and Trigger keys. At create, the editor fills the key from the name: it lowercases the name, turns each run of other characters into `_`, and trims `_` from both ends ("Lenore Blackwood" gives `lenore_blackwood`). The author can change it until the first Save, and then it is read-only. A name that gives nothing leaves the field empty for the author to type. The World form keeps its own key rules (another map).
3. **The editor refuses three relationship rows:** a row that names the Character herself, a second row that names the same Character, and a row that names a Character but has no text. It drops a row that is completely empty. A relationship that names a missing Character stays kept and flagged ([the delete rule](04-grilling-delete-a-card-that-saved-games-use.md)).
4. **A save refuses only these blanks:** the name of a Character or a Persona, and the name or the direction of a Trigger. Description, personality, scenario, example dialogue, secrets and inventory may be empty. Blank inventory lines are dropped, as in the World's rules field.
5. **The Trigger editor refuses "fewer than 0 times",** which is never true. "At least 0" (each time the player is in the Room) and "exactly 0" (the introduction) stay allowed.
6. **`scripts/validate_data.py` fails on a seed file that breaks rules 1 to 5.** Every seed file passes them today. A stored card loads as today. A Save of it in the editor must fix each broken field except the key, which stays valid because it is read-only.
7. **A refusal answers 400 in the form, and the draft stays.** The message names the field and the problem ("A Character named Gabriella already exists in Redmist Estate."). One check in the application layer serves create, edit and copy, so a copy cannot drift from a create.

Rejected: flags in the preview pane instead of refusals (rules 1, 3, 4, 5). Also rejected: keys with any text or with Unicode letters, and a key that the author cannot change before the first Save. Checks only in the page were rejected too.

Each editor build applies the rules for its kind and adds them to `validate_data.py`. The split: [18](18-build-the-character-editor.md) rules 1 to 4 for Characters, [19](19-build-the-persona-editor.md) rules 1, 2 and 4 for Personas, [20](20-build-the-trigger-editor.md) rules 2, 4 and 5 for Triggers. [22](22-build-the-copy.md) calls the same check.
