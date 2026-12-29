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
The settings of one Game that the player can change: its Narrator Mode, Perspective, Tense, presets, "Generate options after each narration", "Allow changing the Room" and Author's Note.
_Avoid_: Game config, configuration

**Author's Note**:
A lasting direction that the player writes for one Game, outside the story. It is a Game setting, while a Guided Generation steers only one generation.
_Avoid_: Narrator Action, World alteration

**World**:
A static, authored template with Rooms, Characters, Triggers, a Lorebook, Scenarios, Objectives, a Story frame and a Writing style. Many Games can share one World.
_Avoid_: Setting, environment

**Story frame**:
A World field that names the World's kind of story, conflict source, and limits on what the narrator adds. An empty Story frame adds nothing to a prompt.

**Writing style**:
A World field that says how the story's prose sounds. It stands in the Writing Style section of a prompt after the preset's own style rules, and an empty Writing style adds nothing.

**Scenario**:
A part of a World: the starting state of a new Game. It has its starting Room, its opening text, an optional Start premise and the Characters present. It also has the Triggers already fired at the start and the list of Objectives that start current. A scenario of `docs/specs/` is a spec scenario, not this term.
_Avoid_: Campaign, module

**Start premise**:
An optional Scenario note that only the models see, saying how things stood when the story began. An empty Start premise adds nothing to a prompt.

**Objective**:
One beat of the story of a World, giving pressure from the world and Characters rather than a task for the Persona. Each Objective can name prerequisite `needs`, keyed `material`, an optional `place` on the World's map, and a `done_when` sentence or `done_by` Trigger that ends it.
_Avoid_: Quest, goal, mission, chapter

**Place**:
An optional Objective field that names the id of a Room or Region of the World's map. The Room map reveals it while the Objective is or was current or is done, and highlights it while the Objective is current. An unknown id shows and highlights nothing.

**Needs**:
The list of Objective keys that an Objective waits on before it becomes `current`. When an Objective becomes `done`, every unended Objective that it needs (directly or through others) becomes `skipped`.

**Material**:
The list of keyed Lore entry keys on an Objective.

**Objective states**:
The four states of an Objective in a Swipe state:
- **`waiting`**: waiting for at least one Objective in its `needs` to end.
- **`current`**: active now, with a count of Narrations since it started.
- **`done`**: completed, or assumed completed at a Scenario start.
- **`skipped`**: passed over without finishing because a later Objective that needed it became `done`.

**Region**:
A named area of a World's map that groups Rooms.

**Hidden**:
A mark on a Region or a Room of a World's map that keeps it off the Room map until it becomes visible. A hidden Region hides every Room of the Region.

**Lorebook**:
The World data that holds its lore entries and each Character's loading mode and key words.

**Lore entry**:
A named piece of World lore in a Lorebook that enters the prompt always on or when loaded by key word or Trigger.

**Room**:
A place on the map of a World.
A Game can add Rooms that the map of its World does not have. The Quantifier adds one when the Persona goes to a new place, and the player can add one by hand. An added Room has a name and a description, and its id is `added_` and the words of its name. It can join another Room, with or without a side, or stand on its own. A Persona who is still travelling when a Narration ends is in the added Room "On the Road", which has no Region.
_Avoid_: Location, area

**Room map**:
The local map of Rooms in the visual sidebar. It has Rooms at grid cells, the ways between them, and the line of other places.
_Avoid_: Mini-map, map panel

**Visible**:
A Room is visible on a Room map when it is a Room of the World's map and neither it nor its Region is hidden, when the Persona has been in it in an active Swipe state, when an Objective that is or was current or is done names it or its Region, or when it is an added Room of the current Swipe state other than On the Road. A Region as a place does not show a Room that has its own hidden mark.
_Avoid_: Revealed, unlocked

**Way**:
A line on the Room map between two visible Rooms joined by an exit in either direction or by the join of an added Room. A way is drawn even when the Persona has not used it.
_Avoid_: Edge, connection

**Highlight**:
The mark that a current Objective puts on the visible Room it names, on the visible Rooms of the Region it names, and on each other place that holds one of those Rooms. The Room the Persona is in never has it, and a named Region has none while the Persona is in it.
_Avoid_: Marker, pulse

**Other place**:
A map other than the current Room map that has a visible Room, named after the Region of its first visible Room or that Room's name if it has no Region. Other places with a highlight come first in the line of places.

### Persona and Characters

**Persona**:
The protagonist that the player plays in a Game, chosen when the Game is made and fixed for its life. Every Persona is a World Persona or a free Persona.
_Avoid_: Player character, avatar, "character" (a Character is never the player's)

**World Persona**:
A Persona that belongs to one World and ships with it. A World delete removes its World Personas.

**Free Persona**:
A Persona that belongs to no World and can play in any World.

**Character**:
A person in a World whom the player does not play.
_Avoid_: NPC, actor, avatar

**Secrets**:
Information on a Character or Persona card that the owner hides from other people at the start. Secrets work as dramatic irony: they shape how their owner acts, as subtext, until the story reveals them.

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
The first Message of the story and the memory entries of the Messages that left the history space. Every call with a history space shows it before the history. The story that the player reads keeps every Message.
_Avoid_: Recap, summary, long-term memory

**Memory entry**:
One written record in the story memory of what happened in a range of Messages that leave the history space. It is written once, and it belongs to one Swipe.
_Avoid_: Scene entry, Summary, recap, chapter

**Swipe**:
One of the texts of a Message, with its own Swipe state. Every Message has at least one Swipe, and exactly one of them is active.
_Avoid_: Variant, version, alternate

### What the player asks for

**Action**:
What the player submits: free text, or a slash command such as `/guide`, `/impersonate` or `/options`.
_Avoid_: Command (alone), verb

**Retry**:
Redoing the generation of the last Message as a new Swipe of it. Only a Message that the model wrote has a Retry: a Narration, an event Narration or an Impersonate Input.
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
Pre-written Actions that the engine offers to the player to pick from. An optional one-time direction with `/options` steers what kind of Options the engine generates for that call.
_Avoid_: Suggestions, quick actions, auto-inputs

**Narrator Mode**:
Which of two stances the narrator takes in a Game: Novel or Interactive Fiction. In Novel the player writes what the Persona does and says, and in Interactive Fiction the narrator writes it from the player's short Actions.
_Avoid_: Style, tone, personality, narrator persona

**Mode default**:
The preset of each kind that a Game takes when it starts in a Narrator Mode, or switches to it. After that, the Game keeps its own presets.
_Avoid_: Active preset

**Response Length**:
The System Prompt Preset's narration length rule (`Flexible`, `Short`, `Moderate`, or `Long`), distinct from Max output tokens.

### Autoplay and the busy state

**Autoplay run**:
A series of Jobs that the engine starts one after the other, so that the Persona plays by itself. It holds its Game from its start until it ends, also between two Jobs. When the budget or an accept that cannot read a record ends the run, that accept lets go of the Game.
_Avoid_: Run (alone), auto mode, bot, simulation

**Cycle**:
The unit of progress of an Autoplay run: one Input and the Narration that answers it. An event Narration that answers the Input takes the place of that Narration.
_Avoid_: Round, iteration, turn

**Busy state**:
The state of a Game while a Job or an Autoplay run holds it. A Game that nothing holds is idle.
_Avoid_: Busy flag, lock, generating state

### Triggers and model calls

**Trigger**:
A condition in a World that, when a Game's state meets it, loads entries and can cause an event Narration or show a Nudge. A Trigger fires once unless it repeats. It can name an Objective and a count of Narrations to wait for. An Objective can name a Trigger that ends it.
_Avoid_: Trigger event, hook, callback

**Nudge**:
A short note from a Trigger to the narrator saying where the story may go now. Characters or the world may bring it up, and the player may decline it.

**Retrigger**:
The player's redo of an event Narration. It writes a new event Narration from the stored event record of the last Message, as a new Message, and rolls back no state.

**Quantifier**:
The Agent that reads the new text of a generation for the Characters present and the Persona's destination. It also writes a description for a new place and names the place's Region and the Room that it joins.
_Avoid_: Scorer, evaluator

**Objective check**:
The Agent that reads the narrator's story after a Narration, event Narration, or Retrigger. It judges each `current` or immediate next Objective with a `done_when` sentence and quotes the proof.

**Role**:
A kind of model call that the engine makes, with its own health: Narrator, Quantifier, Objective check, Options, Trigger or Story memory. Each Agent has a Role, but not every Role belongs to an Agent.
_Avoid_: Agent (for the Narrator)

**Connection**:
A named way to reach one model: its provider, its address and its model. A Connection slot names one Connection. Two slots can name the same Connection.
_Avoid_: Backend, provider config

**Call timeout**:
The seconds that one Connection lets one model attempt take, from the request to the last byte of the answer. An attempt past it fails with its own failure kind. The Connection form labels it Timeout (seconds).
_Avoid_: Request timeout, deadline

**Reasoning effort**:
How much a Connection lets the model reason before it answers, from None to Max. Provider default sends no value, so the model decides. The Connection form labels it Reasoning effort.

**Connection slot**:
The setting that names the Connection of one kind of call: Narration, Impersonate, Quantifier, Objective check or Options. A slot is not a Role, because Impersonate has a slot and no Role. An empty Impersonate or Options slot uses the Narration Connection, and an empty Objective check slot uses the Quantifier Connection.
_Avoid_: Role connection, backend selector

**LLM message**:
The stored record of one model call: what the engine sent, what came back and any failure. It belongs to at most one Game.
_Avoid_: Forensics record, call log

## Used only in the code and docs

Code, tests, docs and specs use these names. These names change with the design.

### Jobs

**Rewrite chat**:
The requests of the player on one Message and the Drafts that answer each request, in order. One Message has at most one Rewrite chat.
_Avoid_: Chat row

**Job**:
The background work of one accepted request, such as an Action or a Retry. A player or an Autoplay run starts it, and while it runs its Game is busy.
_Avoid_: Turn

**Step**:
One named part of a Job that the player sees while the Job runs. The Steps are writing the story memory, narrating, writing an Impersonate Input, writing a Draft, quantifying, generating an event, making Options, and writing ahead.
_Avoid_: Phase, stage, hook

**Pending row**:
The typed Input of a running Job, shown as the last row of the story log until it is saved. The Job saves it with its Narration. Until then the busy state holds it in memory only, so a Job that fails or stops first stores nothing of it.
_Avoid_: Pending turn, draft message, placeholder message

**Write ahead**:
The last part of a Job, which writes the memory entries of the next planned history cut before the next Job.
_Avoid_: Background writer, write after the response, pre-write

**Stand-in**:
The Player Input of 300 tokens that the write ahead plans with. It takes the place of an Input that is not known yet.
_Avoid_: Reserve, placeholder Input

**Budget**:
The number of Cycles that an Autoplay run plays, which the player sets at its start.
_Avoid_: Limit, quota, count

### Agents and the Game rules

**Agent**:
An LLM helper that runs at a Hook and gives one kind of result. The Quantifier, the Objective check, the Options Agent and the story memory writer are Agents.
_Avoid_: Bot, assistant, operator

**Hook**:
A fixed point in a Job where its Agents run, named by its position. The hooks are the before-narration hook, the after-narration hook and the end-of-Job hook.
_Avoid_: Phase, stage, step, analysis hook, Options hook

**State writer**:
An Agent whose result decides one part of the state that the new Swipe holds: the Swipe state, or the memory entries. When it fails, the Job keeps that part of the previous state. The Quantifier, the Objective check and the story memory writer are state writers.

**Game rules**:
The code that updates a Swipe state from Quantifier and Objective check results: movement, Characters present, encounters, Objectives, Triggers, and Nudges. It makes no model call.
_Avoid_: World rules, engine commit

**Characters present**:
The Characters in the same Room as the Persona, in one Swipe state.
_Avoid_: Scene, NPCs in the area, NPCs in the room

### The prompt

**Max output tokens**:
The most tokens that a call to one Connection may ask the model to write, reasoning included. A Connection holds one value, and every kind of call starts from it. A call may send a lower output token limit.
_Avoid_: Max tokens, token ceiling

**Output token limit**:
The value that one call sends as the most tokens the model may write. It is the smaller of the Max output tokens of the call's Connection and the room that the call's prompt leaves in the context window.
_Avoid_: Response length

**History space**:
The tokens of story history that one call may hold when it writes a Narration, an Impersonate Input or an event Narration. It is the smaller of the history size of the call's Connection and the free space in that Connection's context window.
_Avoid_: History cap, history limit, history budget

### State

**Swipe state**:
The part of a Game's state that one Swipe holds. It has the Room, added Rooms, Characters present, encounters, fired Triggers, loaded entries, the state of every Objective (with its Narration count when `current`) and any event record. Every Swipe has one.
_Avoid_: Snapshot, save, checkpoint

**Current state**:
The Swipe state of the active Swipe of the last Message.
_Avoid_: Live state

**Event record**:
The record of a fired Trigger from which an event Narration is written: which Trigger fired, its name and its direction.
_Avoid_: Trigger context

**Card change**:
One lasting edit to a Character or Persona card in one Game, replacing a passage or adding a relationship line. A writer change belongs to one Swipe, and only the memory writer writes card changes today.
_Avoid_: Card delta, trait edit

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
- An entry names a concept, not a place on the screen. `docs/reference/dashboard.md` names the parts of the screen.
- An entry goes under "Shown in the product" when the dashboard, the World files or the prompt presets use its word, in any word form. Otherwise it goes under "Used only in the code and docs".
