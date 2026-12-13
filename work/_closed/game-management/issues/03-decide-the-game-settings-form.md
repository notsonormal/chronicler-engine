# Decide the contents of the Game settings form

Type: grilling
Status: resolved
Blocked by: 01

## Question

Which fields does the one Game settings form hold, in which order, which defaults come from the World, and what happens to the auto-saving posture strip on the Games tab?

## Context

- Decided at charting: one form for create and edit, a dialog with Save and Cancel, an optional name, "Generate options after each narration" included, the Persona fixed after create (map Notes).
- The review's proposal: Display name, World, Persona (read-only in edit), Narrator Mode, Perspective, Tense, "Generate options after each narration", and the four presets under an "Advanced" disclosure. Changing the World refills the defaults ([the Game tab review](../assets/game-tab-review/report.md), P1-2). The review also proposed a Scenario field; the owner ruled it out of scope on 2026-12-06 (map, Out of scope).
- Rules the form inherits (map, "What already exists"): a change of Mode refills the mode-tagged presets and may move the Perspective; a preset must fit the Mode.
- Open points: whether Save is disabled while an Autoplay run holds the Game, what the World and the Persona show at create (a description, not only a tooltip), and what a change of World does to values the player already changed.
- Start from the seven "Open questions for ticket 03" in the answer of [Find the server changes](01-find-the-server-changes.md): replace or keep the auto-save strip, fold Rename into the dialog, an empty Display name in edit, Save during an Autoplay run, a World change before create, a forbidden preset, and which fields show at create.
- Use `/grilling` and `/domain-modeling`.

Done when the answer lists the fields, their order, their defaults and their edit rules, and the fate of the posture strip.

## Comments

- 2026-12-06, grilling round 1 (owner):
  1. The dialog replaces the auto-save strip on the Games tab. The Games tab keeps the list of Games with Rename, Switch, Delete and Reset.
  2. The dialog replaces the Rename dialog. The Display name is its first field; a Rename control opens the dialog.
  3. An empty Display name in edit is refused ("The name cannot be empty"), as Rename does today. At create, an empty name still gives the generated name.
  4. During an Autoplay run the dialog opens, and Save is disabled with a short reason. A Save that the engine refuses (a run started while the dialog was open) keeps the values and shows the reason.
  5. A Mode change in the form shows only the presets that the new Mode allows and switches them to its defaults. The server still refuses a preset that the Mode does not allow.
- 2026-12-06, grilling round 2 (owner):
  6. A change of World in the create form sets every Game setting to the new World's defaults. The Display name stays.
  7. The form shows the Display name, World, Persona, Narrator Mode, Perspective, Tense and "Generate options after each narration". The four presets are under a closed "Advanced" section, at create and in edit.
  8. The create form shows the description of the chosen World and of the chosen Persona as text under each select, and updates it on a change. The tooltips go.

## Answer

2026-12-06, from the two grilling rounds above (owner).

- **Fields, in order:** Display name; World and Persona (at create only; in edit they show as text, because the Persona is fixed after create and a Game keeps its World); Narrator Mode; Perspective; Tense; "Generate options after each narration"; then a closed "Advanced" section with the System, Quantifier, Impersonate and Options presets.
- **Defaults:** at create, the Game settings come from the chosen World and the mode preset registry (`GameSettings::from_world`). A change of World sets them all again. In edit, the form shows the Game's own values.
- **Edit rules:** the Display name cannot be empty in edit; at create an empty name gives the generated name. A Mode change limits the preset lists to the presets the Mode allows and switches them to its defaults; the server still refuses a preset the Mode does not allow. During an Autoplay run the dialog opens and Save is disabled with a reason; a refused Save keeps the values and shows the reason.
- **The posture strip and the Rename dialog:** the dialog replaces both. The Games tab keeps the list of Games with Rename, Switch, Delete and Reset; Rename opens the dialog.
