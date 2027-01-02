# Chronicler Engine

An interactive fiction engine: an LLM writes the story of each Game, and the engine keeps the state of each Game in storage.

## Language

The product, the code, the tests, the docs and the specs use these names and no competing word. An entry marked _Code and docs only_ stays out of the dashboard, the World files and the prompt presets, and its name can change with the design.

### Games and Worlds

**Game**:
One play of a World by one Persona, with its own story. It has a stable generated name and a Display name.
_Avoid_: Session, match, playthrough, "run" (a run is an Autoplay run)

**Display name**:
The name of a Game that the player sees and can change, distinct from its stable generated name.
_Avoid_: Title, label, nickname

**Active Game**:
The Game open in one browser tab. Each tab has its own Active Game.

**Initial Game**:
The stored Game that a tab opens when it names no Game.
_Avoid_: Active Game (for the stored Game)
_Code and docs only_

**Game settings**:
The settings that belong to one Game, and that the player can change.
_Avoid_: Game config, configuration

**Author's Note**:
A lasting direction that the player writes for one Game, outside the story.
_Avoid_: Narrator Action

**World**:
A static, authored template of the places, people and plot that a Game plays. Many Games can share one World.
_Avoid_: Setting, environment

**Version**:
A World with its Characters and World Personas as it stood at one point of its editing. The newest Version is the World as it is now.
_Avoid_: Revision, snapshot, backup

**World file**:
A file that holds one World with its Characters, World Personas and images, so that the World can move to another install.
_Avoid_: World archive, World bundle

**Game file**:
A file that holds one Game with everything it needs to play on another install, and no LLM messages, Connections or API keys.
_Avoid_: Game archive, Game bundle, save file

**Scenario**:
A part of a World: the starting state of a new Game, with its opening text. A scenario of `docs/specs/` is a spec scenario, not this term.
_Avoid_: Campaign, module

**Objective**:
One beat of the story of a World, which puts pressure on the Persona from the world and its Characters. It is not a task for the Persona.
_Avoid_: Quest, goal, mission, chapter

### The map

**Room**:
A place on the map of a World, or one that a Game added to it (an added Room).
_Avoid_: Location, area

**Region**:
A named area of a World's map that groups Rooms.

**Room map**:
The drawn map of the Rooms around the Persona that the player knows of.
_Avoid_: Mini-map, map panel

**Visible**:
Said of a Room that the player knows of, so that the Room map can show it.
_Avoid_: Revealed, unlocked

**Way**:
A line on the Room map between two Rooms that join.
_Avoid_: Edge, connection

**Highlight**:
The mark on the Room map that shows where the story goes next.
_Avoid_: Marker

**Route**:
The Ways on the Room map that lead from the current Room to a Highlight, drawn as arrows.
_Avoid_: Path, directions

**Travel Room**:
The Room of a Region from which the Persona leaves for places off the Room map, such as where the motorcycle is parked.
_Avoid_: Hub

**Travel exit**:
A highlighted area off the Room map, drawn as one box beside the Travel Room.
_Avoid_: Portal, destination

### Lore

**Lore entry**:
A named piece of World lore.

**Key word**:
A word or phrase that stands for a Character or Lore entry in the story. It loads a keyed one. The Quantifier also recognises a Character by her key words other than her name, called tags.

### Persona and Characters

**Persona**:
The protagonist that the player plays in a Game. A World Persona belongs to one World, and a free Persona belongs to no World and can play in any World.
_Avoid_: Player character, avatar, "character" (a Character is never the player's)

**Character**:
A person in a World whom the player does not play.
_Avoid_: NPC, actor, avatar

**Card change**:
One lasting edit that the story memory writes to a Character or Persona card in one Game.
_Avoid_: Card delta

**Player change**:
One edit that the player makes to a Character or Persona card in one Game, replacing a whole field.
_Avoid_: Card change (for the player's edit)
_Code and docs only_

### The story

**Message**:
One item of a Game's story: a typed Input, an Impersonate Input, a Narration or an event Narration. Each Message has one or more Swipes.
_Avoid_: Chat

**Input**:
A Message that speaks for the Persona: a typed Input, which the player writes, or an Impersonate Input, which the narrator writes.
_Avoid_: Free action, player text

**Narration**:
A Message that the narrator writes. An event Narration is a Narration that a fired Trigger causes, and the opening Narration is the first Message of a Game.
_Avoid_: Narrative

**Inner thought**:
What a Character or the Persona thinks silently in a Narration, shown apart from spoken words and action.

**Swipe**:
One of the texts of a Message, with its own Swipe state. Every Message has at least one Swipe, and exactly one of them is active.
_Avoid_: Variant, alternate

**Story memory**:
The first Message of the story and the memory entries, which stand in for the Messages that left the History space. The story that the player reads keeps every Message.
_Avoid_: Recap, summary, long-term memory

**Memory entry**:
One written record in the story memory of what happened in a range of Messages.
_Avoid_: Scene entry, Summary, recap, chapter

### What the player asks for

**Action**:
What the player submits: free text, or a slash command.
_Avoid_: Command (alone), verb

**Text Check**:
The optional check of a typed Input for spelling and grammar before the engine sends it.
_Avoid_: Spell & Grammar Check, spellcheck

**Retry**:
Redoing the generation of the last Message as a new Swipe of it.
_Avoid_: Regenerate, regen, reroll, resend

**Rewrite**:
Asking the narrator for a new text of the last Message that keeps what happens in it.
_Avoid_: Retry with a direction

**Draft**:
A text that a Rewrite writes. It becomes a Swipe of the Message only when the player uses it.
_Avoid_: "draft" (for unsaved form text)

**Rewrite chat**:
The requests of the player on one Swipe and the Drafts that answer each request, in order.
_Avoid_: Chat row
_Code and docs only_

**Impersonate**:
Having the narrator write the player's next Message as the Persona, which makes an Impersonate Input.
_Avoid_: Roleplay as

**Guided Generation**:
A one-time direction from the player, given with `/guide`, that steers what the narrator writes in the next generation.
_Avoid_: Hint

**Options**:
Pre-written Actions that the engine offers to the player to pick from.
_Avoid_: Suggestions, quick actions

### Narrator Mode and presets

**Narrator Mode**:
Which of two stances the narrator takes in a Game: Novel, in which the player writes what the Persona does and says, or Interactive Fiction, in which the narrator writes it from the player's short Actions.
_Avoid_: Style, tone, personality

**Prompt preset**:
A named prompt for one kind of model call: System, Quantifier, Objective check, Impersonate or Options. The System preset is the prompt of the narrator.
_Avoid_: System Prompt Preset (say System preset)

**Mode default**:
The Prompt preset of each kind that a Game takes when it starts in a Narrator Mode or switches to it.
_Avoid_: Active preset

### Jobs and Autoplay

**Job**:
The background work of one accepted request, such as an Action or a Retry.
_Avoid_: Turn
_Code and docs only_

**Step**:
One named part of a Job that the player sees while the Job runs.
_Avoid_: Phase, stage, hook
_Code and docs only_

**Pending row**:
The typed Input of a running Job, shown as the last row of the story log until it is saved.
_Avoid_: draft message, placeholder message
_Code and docs only_

**Write ahead**:
The last part of a Job, which writes the memory entries of the next planned History cut before the next Job.
_Code and docs only_

**Stand-in**:
The assumed Input that the Write ahead plans with, because the next Input is not known yet.
_Avoid_: Reserve
_Code and docs only_

**Autoplay run**:
Play in which the engine plays the Persona by itself, one Cycle after another.
_Avoid_: Run (alone), auto mode, bot, simulation

**Cycle**:
The unit of progress of an Autoplay run: one Input and the Narration that answers it.
_Avoid_: Round, iteration, turn

**Budget**:
The number of Cycles that an Autoplay run plays, which the player sets at its start.
_Avoid_: Limit, quota, count
_Code and docs only_

**Busy state**:
The state of a Game while a Job or an Autoplay run holds it. A Game that nothing holds is idle.
_Avoid_: Busy flag, lock, generating state
_Code and docs only_

### Triggers

**Trigger**:
A condition in a World that has an effect on the story when a Game's state meets it, such as an event Narration or a Nudge.
_Avoid_: hook, callback

**Nudge**:
A short note from a Trigger to the narrator saying where the story may go now. The player may decline it.

**Event**:
A Trigger that makes the narrator write a scene. That scene is its event Narration.

**Retrigger**:
The player's redo of an event Narration, as a new Message.
_Avoid_: Retry (for an event Narration)

**Event record**:
The record of a fired Trigger from which an event Narration is written.
_Code and docs only_

### Agents and the Game rules

**Agent**:
An LLM helper that runs at a Hook and gives one kind of result.
_Avoid_: Bot, assistant, operator
_Code and docs only_

**Hook**:
A fixed point in a Job where its Agents run, named by its position.
_Avoid_: Phase, stage, step
_Code and docs only_

**Role**:
A kind of model call that the engine makes, with its own health. Each Agent has a Role, but not every Role belongs to an Agent.
_Avoid_: Agent (for the Narrator)

**Quantifier**:
The Agent that reads the new text of a generation for the Characters present and the Persona's destination.
_Avoid_: Scorer, evaluator

**Objective check**:
The Agent that reads the new story text and judges which Objectives have ended.

**Game rules**:
The fixed rules that update a Swipe state from the results of the Quantifier and the Objective check, with no model call.
_Avoid_: World rules
_Code and docs only_

### Connections and model calls

**Connection**:
A named way to reach one model.
_Avoid_: Backend, provider config

**Connection slot**:
The setting that names the Connection of one kind of call. A slot is not a Role, because Impersonate has a slot and no Role.
_Avoid_: Role connection
_Code and docs only_

**Call timeout**:
The time that a Connection lets one model attempt take.
_Avoid_: Request timeout, deadline
_Code and docs only_

**Max output tokens**:
The most tokens that a Connection lets the model write in one call, reasoning included.
_Avoid_: Max tokens, token ceiling

**Structured answers**:
Whether a Connection makes the model answer in a fixed structure.
_Avoid_: JSON mode

**LLM message**:
The stored record of one model call. It belongs to at most one Game.
_Avoid_: call log

**Server config**:
The file that configures one running server at startup, apart from the Settings that the player edits.
_Avoid_: settings file

### The prompt

**History space**:
The tokens of story history that one call may hold.
_Avoid_: History cap, history limit, history budget

**History cut**:
The point before which the oldest Messages leave the History space, and Story memory stands in for them.
_Code and docs only_

### State

**Swipe state**:
The state of play that one Swipe holds, such as the Room, the Characters present and where each Objective stands. Memory entries and Card changes are not part of it.
_Avoid_: Snapshot, save, checkpoint
_Code and docs only_

**Current state**:
The Swipe state of the active Swipe of the last Message.
_Avoid_: Live state
_Code and docs only_

**Characters present**:
The Characters in the same Room as the Persona, in one Swipe state.
_Avoid_: Scene

### Storage and Visitors

**Browser storage mode**:
The storage mode in which each Visitor's data lives in her own browser, and the server keeps no shared database.
_Avoid_: Demo mode (a public demo is one server that uses Browser storage mode)

**Visitor**:
One person whom a server in Browser storage mode serves, known by a cookie, with her own Games and settings.
_Avoid_: Session (for the person)
_Code and docs only_

## Deprecated Terms

**Turn**:
Don't use. Say Cycle in an Autoplay run, Message and Swipe in the story, and Job for the background work. Only the prompt presets keep "turn", because the model reads them.

## Notes

- This glossary is the single source of truth for term meanings. An entry defines what a term IS, in at most two sentences. Behaviour, implementation details, field names and storage mechanics belong in `docs/` and the source.
- A term gets an entry when it is **shared** (writers in more than one module need it), **contested** (a competing word names it in the repo, or is the common word a writer would reach for) and **not already general** (no general programming word means exactly this). A term that fails this test keeps its entry only when another entry or a spec uses it as a name.
- Add an entry when drift is observed. Also add one when a new concept lands and its name crosses a module boundary. A planned term waits in its plan until its first code lands. Remove an entry when its concept leaves the code. Candidate terms wait outside this file.
- Prefer a plain word, or a plain word with an entry name in front of it (Options failure). Make up a word only when every plain word clashes with an entry, a programming meaning or a product word. A plain word that keeps its plain meaning gets no entry, and a code name that is a plain description needs none either. A field name of a World or a setting is such a plain word.
- An entry names a concept, not a place on the screen. The `data-part` containers of `assets/index.html` name the parts of the screen. Entries are grouped by topic.
