# Chronicler Engine

An interactive fiction engine: an LLM writes the story of each Game, and the engine keeps the state of each Game in storage.

## Shown in the product

The dashboard, the World files and the prompt presets use these names. Product copy uses them and no competing word.

### Games and Worlds

**Game**:
One play of a World by one Persona, with its own story. It has a stable generated name and a Display name.
_Avoid_: Session, match, playthrough, "run" (a run is an Autoplay run)

**Display name**:
The name of a Game that the player sees and can change, distinct from its stable generated name.
_Avoid_: Title, label, nickname

**Game settings**:
The settings that belong to one Game, and that the player can change.
_Avoid_: Game config, configuration

**Author's Note**:
A lasting direction that the player writes for one Game, outside the story.
_Avoid_: Narrator Action, World alteration

**World**:
A static, authored template of the places, people and plot that a Game plays. Many Games can share one World.
_Avoid_: Setting, environment

**Version**:
A World with its Characters and World Personas as it stood at one point of its editing. Version 1 is the World before its first edit. Edits with less than an hour between them make one Version, a restore of an earlier Version starts a new one, and the newest Version is the World as it is now.
_Avoid_: Revision, snapshot, backup

**World file**:
A zip file holding one World, its Characters, its World Personas, and the images they use, in the layout of a data folder. Exporting saves a World to a World file, and importing adds it to an install without overwriting existing Worlds.
_Avoid_: World archive, World bundle, World package

**Game file**:
A zip file holding one Game with its story, state, presets, Persona, World, and images, and no LLM messages, Connections, or API keys. Exporting saves a Game to a Game file, and importing creates a new Game without overwriting existing records.
_Avoid_: Game archive, Game bundle, save file

**Story frame**:
A World field that names the World's kind of story, its source of conflict, and the limits on what the narrator adds.

**Writing style**:
A World field that says how the story's prose sounds.

**Scenario**:
A part of a World: the starting state of a new Game, with its opening text. A scenario of `docs/specs/` is a spec scenario, not this term.
_Avoid_: Campaign, module

**Start premise**:
An optional note of a Scenario that only the models see. It says how things stood when the story began.

**Objective**:
One beat of the story of a World, which puts pressure on the Persona from the world and its Characters. It is not a task for the Persona.
_Avoid_: Quest, goal, mission, chapter

**Place**:
The Room or Region of the World's map where an Objective happens.

**Needs**:
The Objectives that must end before an Objective can become current.

**Material**:
The Lore entries that belong to an Objective.

**Story line**:
The Objectives of a World that Needs tie together. A World can hold several.

**Objective states**:
Where an Objective stands in a Game: waiting, current, done or skipped. A skipped Objective was passed over: a later Objective that needed it is done, or the author added it to a part of the story that the Game had passed.

**Region**:
A named area of a World's map that groups Rooms.

**Hidden**:
A mark on a Region or a Room of a World's map: the player does not know of it until the story shows it.

**Lorebook**:
The World data that holds its lore entries and each Character's loading mode and key words.

**Key word**:
A word or phrase that stands for a Character or Lore entry in the story. It loads a keyed one. The Quantifier also recognises a Character by her key words other than her name, called tags.

**Lore entry**:
A named piece of World lore in a Lorebook.

**Room**:
A place on the map of a World, or one that a Game added to it (an added Room).
_Avoid_: Location, area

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
_Avoid_: Marker, pulse

**Route**:
The ways on the Room map that lead from the current Room to a Highlight, drawn as arrows.
_Avoid_: Path, directions

**Travel Room**:
The Room of a Region from which the Persona leaves for places off the Room map, such as where the motorcycle is parked.
_Avoid_: Hub, garage

**Travel exit**:
A highlighted area off the Room map, drawn as one box beside the Travel Room.
_Avoid_: Portal, destination

**Other place**:
An area that the player knows of, which the Room map names but does not draw.

### Persona and Characters

**Persona**:
The protagonist that the player plays in a Game. Every Persona is a World Persona or a free Persona.
_Avoid_: Player character, avatar, "character" (a Character is never the player's)

**World Persona**:
A Persona that belongs to one World.

**Free Persona**:
A Persona that belongs to no World and can play in any World.

**Character**:
A person in a World whom the player does not play.
_Avoid_: NPC, actor, avatar

**Secrets**:
Information on a Character or Persona card that the owner hides from other people at the start.

**Card change**:
One lasting edit that the story memory writes to a Character or Persona card in one Game.
_Avoid_: Card delta, trait edit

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

**Story memory**:
The first Message of the story and the memory entries, which stand in for the Messages that left the history space. The story that the player reads keeps every Message.
_Avoid_: Recap, summary, long-term memory

**Memory entry**:
One written record in the story memory of what happened in a range of Messages.
_Avoid_: Scene entry, Summary, recap, chapter

**Swipe**:
One of the texts of a Message, with its own Swipe state. Every Message has at least one Swipe, and exactly one of them is active.
_Avoid_: Variant, alternate

### What the player asks for

**Action**:
What the player submits: free text, or a slash command such as `/guide`, `/impersonate` or `/options`.
_Avoid_: Command (alone), verb

**Retry**:
Redoing the generation of the last Message as a new Swipe of it.
_Avoid_: Regenerate, regen, reroll, resend

**Rewrite**:
Asking the narrator for a new text of the last Message that keeps what happens in it.
_Avoid_: Retry with a direction

**Draft**:
A text that a Rewrite writes. It becomes a Swipe of the Message only when the player uses it.

**Impersonate**:
Having the narrator write the player's next Message as the Persona, which makes an Impersonate Input.
_Avoid_: Roleplay as, pose as, pretend

**Guided Generation**:
A one-time direction from the player, given with `/guide`, that steers what the narrator writes in the next generation.
_Avoid_: Hint

**Options**:
Pre-written Actions that the engine offers to the player to pick from.
_Avoid_: Suggestions, quick actions, auto-inputs

**Narrator Mode**:
Which of two stances the narrator takes in a Game: Novel or Interactive Fiction. In Novel the player writes what the Persona does and says, and in Interactive Fiction the narrator writes it from the player's short Actions.
_Avoid_: Style, tone, personality, narrator persona

**Mode default**:
The preset of each kind that a Game takes when it starts in a Narrator Mode or switches to it. In the World's own Narrator Mode, a World's own System Prompt Preset replaces the Mode default's System preset.
_Avoid_: Active preset

**Response Length**:
The rule of a System Prompt Preset for how long a Narration is.

### Autoplay and the busy state

**Autoplay run**:
A series of Jobs that the engine starts one after the other, so that the Persona plays by itself.
_Avoid_: Run (alone), auto mode, bot, simulation

**Cycle**:
The unit of progress of an Autoplay run: one Input and the Narration that answers it.
_Avoid_: Round, iteration, turn

**Busy state**:
The state of a Game while a Job or an Autoplay run holds it. A Game that nothing holds is idle.
_Avoid_: Busy flag, lock, generating state

### Triggers and model calls

**Trigger**:
A condition in a World that has an effect on the story when a Game's state meets it, such as an event Narration or a Nudge.
_Avoid_: hook, callback

**Nudge**:
A short note from a Trigger to the narrator saying where the story may go now. The player may decline it.

**Nudges**:
The Game setting for how Nudges reach the narrator: Off, Normal or Instant.

**Event**:
A Trigger that makes the narrator write a scene. That scene is its event Narration.

**Events**:
The Game setting for how Events fire: Manual, Normal or Instant.

**Retrigger**:
The player's redo of an event Narration, as a new Message.

**Quantifier**:
The Agent that reads the new text of a generation for the Characters present and the Persona's destination.
_Avoid_: Scorer, evaluator

**Objective check**:
The Agent that reads the new story text and judges which Objectives have ended.

**Role**:
A kind of model call that the engine makes, with its own health. Each Agent has a Role, but not every Role belongs to an Agent.
_Avoid_: Agent (for the Narrator)

**Connection**:
A named way to reach one model.
_Avoid_: Backend, provider config

**Call timeout**:
The time that a Connection lets one model attempt take.
_Avoid_: Request timeout, deadline

**Reasoning effort**:
How much a Connection lets the model reason before it answers.

**Structured answers**:
Whether a Connection makes the provider hold an answer to a JSON schema.
_Avoid_: JSON mode

**Connection slot**:
The setting that names the Connection of one kind of call. A slot is not a Role, because Impersonate has a slot and no Role.
_Avoid_: Role connection, backend selector

**LLM message**:
The stored record of one model call: its time, Role, model, Connection, any failure, and, when stored, what the engine sent and what came back. It belongs to at most one Game.
_Avoid_: Forensics record, call log

### Startup

**Server config**:
A JSON file passed at startup that configures one running server instead of using command-line defaults. It is separate from the Settings record in the database and `data/settings.json`.
_Avoid_: Instance file, instance settings, settings file

**Connections file**:
A `connections.json` file in a data folder that holds Connections and the slots they fill. The engine takes them only while Settings hold no Connection.
_Avoid_: Connections config, connections settings

## Used only in the code and docs

Code, tests, docs and specs use these names. These names change with the design.

### Jobs

**Rewrite chat**:
The requests of the player on one Swipe of a Message and the Drafts that answer each request, in order. One Swipe has at most one Rewrite chat, and a new Swipe starts with none.
_Avoid_: Chat row

**Job**:
The background work of one accepted request, such as an Action or a Retry.
_Avoid_: Turn

**Step**:
One named part of a Job that the player sees while the Job runs.
_Avoid_: Phase, stage, hook

**Pending row**:
The typed Input of a running Job, shown as the last row of the story log until it is saved.
_Avoid_: Pending turn, draft message, placeholder message

**Write ahead**:
The last part of a Job, which writes the memory entries of the next planned history cut before the next Job.
_Avoid_: Background writer, write after the response, pre-write

**Stand-in**:
The assumed Input that the write ahead plans with, because the next Input is not known yet.
_Avoid_: Reserve, placeholder Input

**Budget**:
The number of Cycles that an Autoplay run plays, which the player sets at its start.
_Avoid_: Limit, quota, count

### Agents and the Game rules

**Agent**:
An LLM helper that runs at a Hook and gives one kind of result.
_Avoid_: Bot, assistant, operator

**Hook**:
A fixed point in a Job where its Agents run, named by its position.
_Avoid_: Phase, stage, step, analysis hook, Options hook

**State writer**:
An Agent whose result decides one part of the state that the new Swipe holds.

**Game rules**:
The code that updates a Swipe state from the results of the Quantifier and the Objective check. It makes no model call.
_Avoid_: World rules, engine commit

**Characters present**:
The Characters in the same Room as the Persona, in one Swipe state.
_Avoid_: Scene, NPCs in the area, NPCs in the room

### The prompt

**Max output tokens**:
The most tokens that a Connection lets the model write in one call, reasoning included.
_Avoid_: Max tokens, token ceiling

**Output token limit**:
The most tokens that one call asks the model to write, worked out for that call. It is never above the Max output tokens of its Connection.
_Avoid_: Response length

**History space**:
The tokens of story history that one call may hold.
_Avoid_: History cap, history limit, history budget

**History cut**:
The boundary where the oldest Messages leave History space to keep the prompt within its limit, replaced by Story memory.

**Prompt part**:
One tagged piece of an assembled prompt whose category and byte span are stored with a model call so Context can inspect the prompt by section.

### State

**Swipe state**:
The state of play that one Swipe holds, such as the Room, the Characters present and the Objective states. Memory entries and Card changes are not part of it.
_Avoid_: Snapshot, save, checkpoint

**Current state**:
The Swipe state of the active Swipe of the last Message.
_Avoid_: Live state

**Event record**:
The record of a fired Trigger from which an event Narration is written.
_Avoid_: Trigger context

**Player change**:
One edit that the player makes to a Character or Persona card in one Game, replacing a whole field.

## Deprecated Terms

**Turn**:
Don't use. Say Cycle in an Autoplay run, Message and Swipe in the story, and Job for the background work.

**Narrator Action**:
Don't use. Say Guided Generation for a direction to one generation, and Author's Note for a lasting direction outside the story. Lasting facts inside the story go in-world through Actions.

**Replay blob**:
Don't use. What a Swipe stores about its generation has no name of its own.

## Notes

- This glossary is the single source of truth for term meanings. An entry defines what a term IS, in at most two sentences. Behaviour, implementation details, field names and storage mechanics belong in `docs/` and the source.
- A term gets an entry when it is **shared** (writers in more than one module need it), **contested** (a competing word is in the repo or its history) and **not already general** (no general programming word means exactly this). An avoided word is a competing word from the repo or its history.
- Add an entry when drift is observed. Also add one when a new concept lands and its name crosses a module boundary, or when another entry cannot be defined without it. A planned term waits in its plan until its first code lands. Remove an entry when its concept leaves the code. Candidate terms wait outside this file.
- Prefer a plain word, or a plain word with an entry name in front of it (Options failure). Make up a word only when every plain word clashes with an entry, a programming meaning or a product word. A plain word that keeps its plain meaning gets no entry, and a code name that is a plain description needs none either.
- An entry names a concept, not a place on the screen. The `data-part` containers of `assets/index.html` name the parts of the screen.
- An entry goes under "Shown in the product" when the dashboard, the World files or the prompt presets use its word, in any word form. Otherwise it goes under "Used only in the code and docs".
