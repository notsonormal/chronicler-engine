# What works as a mode today

Ticket: [06](../issues/06-research-what-works-as-a-mode-today.md). Code and web research made on
2026-12-12. The question is the owner's idea 7 in [the idea list](ideas.md). No decision is here,
and no new mode is recommended: ticket 07 decides what a mode is.

## Pins, marks and method

| Subject | Pin | Source |
|---|---|---|
| Chronicler Engine | `dd8de2b6` (HEAD when this file was written). The ticket was claimed at `376db49d`, and `src/`, `data/` and `assets/` are the same at both commits. | `git rev-parse --short HEAD`, `git diff --stat 376db49d dd8de2b6` |
| The web | each page read on 2026-12-12, with its own date in [the source list](#sources) | `web_search` and `fetch_content` |
| The family sample | five apps: AI Dungeon, Marinara Engine, SillyTavern, NovelAI and KoboldAI Lite (KoboldCpp) | this file |

- **Marks.** (known) means the code, a spec or a page says it, and I read that place. (inferred)
  means I reasoned from known facts. (guessed) means I have no source.
- **Words.** The words of `CONTEXT.md` are used here: Game, Message, Input, Narration, Persona,
  Action, Guided Generation, Impersonate, Options, Autoplay run, Cycle, Swipe, Narrator Mode.
  Another app's word appears only inside a quotation.
- **The sample is not a survey.** The family evidence is vendor help pages, vendor docs and four
  third-party pages. A vendor page states what the product does, not how well the model keeps to
  it. No app in the sample was played for this ticket.

## The word "mode" in the family

| App | What it calls a mode | What the mode decides |
|---|---|---|
| Chronicler Engine | Narrator Mode: Novel or Interactive Fiction | who writes the Persona's acts and words, and which System preset the Game narrates with (known) |
| AI Dungeon | "Do", "Say" and "Story" are "modes" in the help pages and "Action Types" in the new-player guide; "Guide" and "See" are Actions of the same list | how the typed text is wrapped before the model reads it (known) |
| Marinara Engine | three chat modes (Conversation, Roleplay, Game), plus "Game Master Mode", "Game Mode" (Classic or Overworld RPG), "Game Presentation" and the addressing modes of the speech-bubble button | the whole screen, the state the app keeps, and who the narrator is (known) |
| SillyTavern | "Instruct Mode", beside the Chat Completion / Text Completion choice | the prompt format for one family of models (known) |
| NovelAI | "Text Adventure Mode", against the normal "Storyteller" editor, with "Do" and "Say" input modes inside it | the input shape and the wrapper (known) |
| KoboldAI Lite | four modes: Instruct, Chat, Story, Adventure | the prompt template and the input box (known) |

**The pattern (inferred).** Outside Chronicler, "mode" mostly names the shape of the player's input
or the kind of chat. It rarely names who writes the Persona. Chronicler's Narrator Mode decides
that, and Marinara's chat mode moves it as part of a larger bundle (its own screen, its own state
and its own Game Master prompt). So the owner's question "what is a mode at all, since the narrator
is a mode too" has a real cause: the family puts four different things under one word.

## Part 1: what behaves like a mode in Chronicler Engine

### The structure (known)

- `PromptContext` in `src/application/prompting/assembler.rs` has no Narrator Mode field. So the
  Mode reaches the model through two things only: the System preset the Game stores, and the
  Perspective and Tense values. Nothing in the layer stack is mode-aware.
- A Game stores its Mode, Perspective, Tense, four preset ids and the Options toggle in one Save
  (`GameSettings`, `src/domain/model/game.rs`). The narrate path uses the stored preset ids as they
  are (`docs/diataxis/reference/narrative/narration_system.md`, "Preset Selection").
- Each Mode has a default System preset (`settings_defaults.rs`): `system_default` for Novel and
  `system_if_default` for Interactive Fiction. The Quantifier, Impersonate and Options presets are
  shared by both Modes by default, and each preset also carries its own `allowed_modes` list.
- A create takes the Mode, Perspective and Tense from the World (`WorldCard`, `src/domain/model/
  world.rs`). A Game can change them later in one Save.
- Changing the Mode in the Game settings dialog sets the Perspective and the System, Quantifier and
  Impersonate presets to the new Mode's defaults (`assets/dashboard-game-settings.js`,
  `switchMode`), and the hint under the select says so. The Options preset is not mode-bound and is
  left alone. The doc comment of `NarratorMode::default_perspective` describes a conditional nudge
  for a Game that still sits at the other Mode's default; the dialog applies the default
  unconditionally (known, from reading both).

### At a glance

| Thing | Who writes the Persona's words | Who writes the Persona's acts | Who writes the rest | What changes in the prompt |
|---|---|---|---|---|
| Narrator Mode: Novel | the player, in the typed Input | the player | the narrator | System preset `system_default`: the agency rule forbids writing the Persona, and the Persona's speech is reported in indirect speech; the output format says "The player's next action is provided above." |
| Narrator Mode: Interactive Fiction | the narrator, from the player's terse command | the narrator, from the same command | the narrator | System preset `system_if_default`: a "parser-style" role, and an agency rule that says "Voice the protagonist's commanded actions and dialogue directly." |
| Perspective | — | — | — | `{{narrative_perspective}}` in the preset's writing style, resolved to `second` or `third` |
| Tense | — | — | — | `{{narrative_tense}}` in the preset's writing style, resolved to `past` or `present` |
| Impersonate (`/impersonate`) | the narrator, with the Impersonate preset | the narrator, with the Impersonate preset | no one: that call writes only the Persona's Message | the preset changes to `impersonate_default`, the `<Persona>` layer is dropped, and the direction is the call's user text |
| Guided Generation (`/guide`) | unchanged | unchanged | the narrator | one `<Guide>` layer is appended after the last user layer, and it is never a history entry |
| Options (`/options`, and "Generate options after each narration") | the player picks or edits an Action | the player | the Options agent writes the candidate Actions; the pick becomes an ordinary Input | a separate call with its own preset and its own Connection slot; it reads Perspective and Tense, not the Mode |
| Autoplay run | the narrator, in an Impersonate Job | the narrator, in the same Job | the narrator, in the Continue Job | nothing new: a run issues `Generation::Impersonate` and then a Continue |
| Retry (`/swipe/new`) on a typed Input | the narrator, with the System preset | the narrator | — | `Generation::InputRetry` with the last Input text as the user message |
| An empty Action | nobody | nobody | the narrator | one Narration, no Input, and no `<PlayerInput>` layer |
| Author's Note | — | — | — | one `<AuthorsNote>` layer in the Narration and Options calls, at the end |

### The two Narrator Modes, in detail (known)

The two System presets differ in three places:

- **Role.** `system_default` is "an interactive fiction author … acting as the narrator, the world,
  and every character within it except the protagonist, who is played by the user".
  `system_if_default` is "a parser-style interactive fiction narrator … The player directs the
  protagonist through terse commands; you elaborate those directions into the protagonist's
  actions, speech, and the world's response."
- **The agency rule.** Novel: "Never write, assume, or infer the player's actions, thoughts, or
  feelings", with three exceptions and "The player's speech lines must be in indirect speech".
  Interactive Fiction: "Voice the protagonist's commanded actions and dialogue directly. Do not
  invent actions the player did not direct."
- **The output format.** Novel: "The player's next action is provided above. Your only job is to
  narrate what happens now." Interactive Fiction: "The player's next command is provided above.
  Your job is to elaborate it into the protagonist's action and narrate what happens now."

Everything else is copied in both presets: the state-tracking rules, the world-dynamics rules, the
dialogue rules, the style block and the length rule. So a Mode is one sentence of job description
and one sentence of agency, and the perspective and tense macros.

The Input is wrapped in the same `<PlayerInput>` tag in both Modes (known). Nothing in the engine
reads the text of an Input to tell whether it is prose or a command (known): `Action::parse` in
`src/domain/model/action.rs` splits slash commands and hands every other text to the narrator
unchanged. The Mode is a rule for the model, not a check in the engine.

### Impersonate (known)

`/impersonate` makes an Input with `impersonated: true` (`src/domain/model/generation.rs`). Its call
uses the Impersonate preset, drops the `<Persona>` layer because the preset carries the Persona
sheet itself, and takes the optional direction as the user text. The default preset is the same for
both Modes and never names a Mode, so an Impersonate in Interactive Fiction is not asked for a short
Action. The prompt-evals reading found exactly that: no Interactive Fiction Input in the set is a
short Action (I10 in `failure-modes.md`, inferred there, and the eval data below). Autoplay is built
from the same call, so the Persona of an Autoplay run is written by the Impersonate preset.

### Guided Generation (known)

`/guide` never becomes a Message. The text goes into a `<Guide>` layer after the last user layer, and
`with_impersonate` clears it, so one generation takes one steering source. The layer's lead sentence
is "Take the following into special consideration for your next message:".

### Options (known)

Options are pre-written Actions. The agent makes its own call with the preset in the Options slot
and reads Perspective and Tense, not the Mode (`src/application/agents/options/`). The dashboard
puts the clicked Option into the input box and submits it (`useOption` in
`assets/dashboard-action-area.js`), so the pick is an ordinary typed Input. With "Generate options
after each narration" on, every Narration is followed by one Options call.

### Retry and the empty Action (known)

A Retry of a typed Input is a narration call with the System preset and the old Input text as the
user message (`Generation::InputRetry`). An empty Action makes a Narration with no Input. Both are
Input shapes, not Modes.

### Things that look like a mode and are not

| Thing | Where it lives | Why it is not a Mode |
|---|---|---|
| Text check mode (disabled, spell, grammar, both) | the Settings tab, one row for the whole engine | it checks the player's text after the fact and makes no model call about who writes |
| `single_user_message`, `reasoning_effort`, `max_history_tokens`, `max_context_tokens` | a Connection | they change how a call is sent, not who writes |
| `allowed_modes` on a preset | each preset | it gates which preset a Mode may select; the user copy calls it "allowed mode", and it is a gate, not a stance |
| The World's Mode, Perspective, Tense and Options toggle | `world.json` | they are the defaults a new Game starts with, and the Game owns them after its create |
| The Author's Note | one Game setting | a lasting direction, and it reads the same in both Modes |

## Part 2: where a dialogue-only Input would sit

**What the owner asks for (known).** Idea 7: a mode where the player writes only what the Persona
says, and the narrator writes what the Persona does.

**It is not Interactive Fiction (known).** In Interactive Fiction the player writes a *command*, and
the narrator writes both the acts and the words that answer it. A dialogue-only Input is the
opposite split: the words come from the player and the acts from the narrator. The two split the
Persona's turn on the other axis.

**It is not Novel either (known).** In Novel the player writes the Persona's acts and the Persona's
words, and the narrator is told not to write the Persona. A dialogue-only Input would leave the
Persona's acts to nobody: today an Input of pure dialogue is accepted, but no rule asks the narrator
to fill in the acts around it. What the narrator then writes is untested (inferred).

**The nearest thing that exists today (known).** Impersonate. The narrator writes the Persona's
words and acts together and the player can edit the draft before it becomes an Input. A
dialogue-only mode is Impersonate's split with the player on the other side of the words.

**The nearest thing in the family (known).** AI Dungeon's Say action. The player types only the
words, and the game itself writes the act around them ("You say, \"…\"") before the model reads the
story. The act is written by a fixed wrapper, not by a model. That is the only member of the sample
that separates the Persona's words from the Persona's acts at the input.

**Where it would sit (inferred).** As a third stance on the same two questions that the two Modes
answer: who writes the Persona's words, and who writes the Persona's acts.

| Stance | Persona's words | Persona's acts |
|---|---|---|
| Novel | the player | the player |
| Dialogue-only Input | the player | the narrator |
| Interactive Fiction | the narrator | the narrator |
| Impersonate (any Mode) | the narrator, as a draft the player accepts | the narrator, as a draft the player accepts |

**The cost of adding it (inferred).** The PromptContext has no mode field, so a third stance needs
one of two shapes: a third System preset with its own agency rule (the shape the engine has today,
one preset per Mode), or a field that reaches the layer stack and the Impersonate preset (a new
shape). Which one is right is ticket 07's question.

## Part 3: the family in detail

### AI Dungeon

- **Five Actions in one input box (known).** "Take a Turn: Do, Say, Story, Guide, or See", with a
  keyboard form for each (`/do`, `/say`, `/story`, `/guide`, `/see`). (Latitude, "How do I play AI
  Dungeon?", updated 2026-12-08.)
- **The help pages call Do, Say and Story "modes" (known).** The three pages are titled "What is the
  Do mode", "What is the Say mode" and "What is the Story mode", while the new-player guide calls
  the same list "Action Types". (Latitude, the three pages; "New Player Guide", updated 2026-10-22.)
- **Each one is a wrapper, not a prompt (known).** Do adds "You" and turns first-person into
  second-person outside quotes; Say adds "You say," and wraps the text in quotation marks; Story
  adds nothing. The examples are explicit: "Enter the throne room to tell the king of my discovery."
  becomes "> You enter the throne room to tell the king of your discovery." (Latitude, "The Do
  Mode", updated 2026-12-07, and "The Say Mode", updated 2026-02-18.)
- **So Say is the closest relative of a dialogue-only Input (known).** The player types speech only,
  and the wrapper writes the act of speaking. The model still writes the rest of the turn,
  including anything the Persona does next.
- **Story is the other end (known).** A Story input is "treated the same as AI outputs", so the
  player writes Narration and the model continues it. That is the nearest thing in the sample to the
  "player as narrator" seat of idea 1 (inferred). (Latitude, "The Story Mode".)
- **Guide is a Guided Generation (known).** "Guide lets you tell the AI what should happen next
  without adding anything to the story yourself." (Latitude, "Guide", updated 2026-12-08.) It is the
  same mechanism as `/guide`, with its own name in a list of Actions.
- **Perspective is a separate setting, not a mode (known).** With the Third-Person plot component
  on, the wrappers use the character's name instead of "You". (The Do and Say pages.)
- **A named cost of one input shape (known).** "If you only use Do and Say modes during gameplay,
  the AI is more likely to generate repetitive sentences that always start with 'You'", so the page
  advises mixing the three. (The Do and Say pages.)

### Marinara Engine

- **Three chat modes, picked at the start (known).** Conversation ("a plain AI chat, styled like a
  messaging app"), Roleplay ("a story with one or more characters") and Game ("a single-player game.
  The AI acts as the Game Master"). The sidebar tabs read CONVO, RP and GM. (Marinara Engine docs,
  "Getting Started with Marinara Engine", screenshots from 2.5.1.)
- **A chat mode changes the screen and the state (known).** Roleplay adds a stage, sprites and a HUD
  of trackers; Game adds a map, a party, dice, combat, sessions and world generation. In Game mode
  the player writes the Persona's Actions and speech and the GM writes the rest (known, the Game
  page); Roleplay reads the same way (inferred). Game mode also brings its own GM prompt.
- **"Game Master Mode" is a second kind of mode (known).** Standalone GM ("Marinara builds a snarky
  narrator for you") or Character GM ("uses one of your character cards as the GM"). This one does
  change who writes the Narration. (Marinara Engine docs, "Game Mode: Getting Started".)
- **"Game Presentation" is a third (known).** Standard or Storyboard Optimized, where the Storyboard
  Game Prompt "shapes GM turns into filmable visual beats". It is a prompt shape with a mode's name.
  (The same page.)
- **The addressing button is a fourth (known).** "Choose who to address" has three modes: default,
  "Talk to Party" and "Talk to GM", which add a marker and ask the GM out of character. (The same
  page.)
- **"Classic or Overworld RPG" is a fifth, and not available yet (known).** It is a game mode chosen
  at the start and kept. (The same page.)

### SillyTavern

- **No Narrator Mode (inferred).** The docs have no page on a narrator stance, no Mode select, and no
  second system preset for a story; the player always writes the Persona and the model writes the
  character. This rests on the pages read for this ticket, not on a full reading of the docs.
- **Its "mode" is a prompt format (known).** "Instruct Mode allows you to adjust the prompting for
  instruction-following models trained on various prompt formats", and it "Applies to: Text
  Completion APIs" (SillyTavern docs, "Instruct Mode"). The sibling choice, Chat Completion against
  Text Completion, picks the whole prompt builder.
- **It names generation kinds, not modes (known).** World Info entries can be limited to a list of
  "generation types": Normal, Continue, Impersonate, Swipe, Regenerate and Quiet. (SillyTavern docs,
  "World Info", "Triggers".) That list is the same taxonomy of model calls that Chronicler splits
  into Generations.
- **Who writes the Persona is a button, not a mode (known).** A "Quick 'Impersonate' button: Show
  button for single-message character impersonation" (SillyTavern docs, "User Settings"). A
  third-party guide says the draft lands in the input box for the player to edit (UnsavedAI, "What
  does Impersonate do in SillyTavern?", third party).
- **A neutral voice exists as a slash command, not a mode (known).** `/sys` "adds a message from the
  neutral narrator", and `/sendas` sends as a named character (SillyTavern docs, "STscript Language
  Reference", and "Slash commands").
- **The lasting directions are settings, not modes (known).** The Author's Note is "inserted …
  at any position and at any frequency" (SillyTavern docs, "Author's Note"), and a Persona is "the
  identity you use to participate in chats" (SillyTavern docs, "Personas").

### NovelAI

- **Two products under one editor switch (known).** "Text Adventure mode" against the normal
  "Storyteller" editor. (NovelAI docs, "Text Adventure Mode".)
- **Two input modes inside Text Adventure (known).** "There's two different auto formatting modes for
  the AI, one for actions, and one for dialogue": Do adds "> You", and Say adds "> You say" or ">
  You ask" or "> You yell", depending on the last punctuation mark. (The same page.)
- **The command is not story text (known).** "These `>` actions do not form part of the story itself
  but rather serve as cues for the AI" (the same page). So NovelAI has the closest relative of
  Chronicler's Interactive Fiction: the player's command is a cue, not a Message.
- **Perspective and person are not modes here (inferred).** The page does not offer a perspective
  setting; the wrapper fixes second person.

### KoboldAI Lite (KoboldCpp)

- **Four modes in Settings (known).** "Instruct" (assistant-style questions, the start mode), "Chat"
  (talking with a character, with a Group button), "Story" (co-writing: you write, the model
  continues) and "Adventure" (text adventures, "You type actions"). (koboldcpp.dev, "How to use
  KoboldAI Lite", checked against KoboldCpp 1.124.2, updated 2026-12-07, third party.)
- **Adventure is the stance closest to Interactive Fiction (inferred).** The older KoboldAI client
  documents Adventure mode as "Users input actions in second person … and the AI responds with story
  developments" (DeepWiki on `henk717/KoboldAI`, third party; the mode list itself is in the
  KoboldCpp page above).
- **What each mode changes is the prompt template (inferred).** The page says it inspected the
  request of Story mode only and "have not captured the request shape of the other three modes".

## Part 4: the eval evidence in this repo

The [prompt-evals map](../../../_closed/prompt-evals/map.md) holds every measurement of how well a model keeps
to a Narrator Mode. It is evidence about the two Modes, and it is thin in one place.

- **The two second-person cases exist (known).** Ticket 01's evidence folder "holds the two new
  stories (second person, and the Interactive Fiction Mode)"; issue 73 supplied the four Novel
  third-person ones. "v1 IF" is the Interactive Fiction Mode in second person, present tense, and it is scored
  against the same criteria as the Novel stories. The Novel set is v1 to v4 in third person, past
  tense, plus "v1 2nd" in second person, past tense.
  ([failure-modes.md](../../../_closed/prompt-evals/assets/failure-modes.md), "Groups".)
- **The one Mode-specific fault is I10, "Not a short Action in Interactive Fiction Mode" (known).**
  Definition: "the Input is a full prose turn (asterisks around the actions in the first 7) instead
  of a short Action". 7 of the 20 Interactive Fiction Inputs carry the asterisks, and the section's
  pass line is "none: no Interactive Fiction Input in this set is a short Action". Ticket 01 marks
  the cause as inferred: "The Impersonate preset is the same for both Modes and does not ask for a
  short Action. I don't know which form the owner wants from Impersonate here." (The same file, I10
  and the table before it.)
- **So the Mode was never tested as a Mode (known).** Ticket 01 says it plainly: "Interactive
  Fiction Mode did not test the case: Impersonate wrote full turns, so the narrator never had to
  elaborate a short Action" (I10). The IF story's Inputs are full prose, so the narrator was never
  given a terse command to elaborate. So no claim about how the narrator handles a terse command
  rests on this set. The one thing the set shows is that the Interactive Fiction story stayed in
  present tense (the same file, "Modes I did not find").
- **Person drift is measured, and it is the largest Mode-adjacent fault (known).** Ticket 01 writes:
  "The Narration addresses the Persona as 'you' in 3 of 41. It changes person in the middle of the
  story (sec-37, sec-41, if-40). Impersonate is in the wrong person in 20 of 20 second-person Novel
  Inputs (I3)." The Impersonate table gives I3 as 20 in the second-person story and 10 in the
  Interactive Fiction story. ([failure-modes.md](../../../_closed/prompt-evals/assets/failure-modes.md), "The
  known faults and views, tested".)
- **The checkers for both Mode faults pass (known).** "Not a short Action (Interactive Fiction)" is a
  script with 100 % of 17 planted faults found and 0 false alarms in 10, and "Wrong person" passes
  ([judges.md](../../../_closed/prompt-evals/assets/judges.md), the Impersonate table).
- **The 8 combinations are a planned trial, not a result (known).** Ticket 09 carries "Person and
  tense combinations": all 8 of Mode × person × tense, scored by Wrong person and Wrong tense, with
  "a combination with more than 1 wrong answer in 10" going to the owner as a removal proposal. It
  also carries the Persona rule for each Mode, scored by "Writes Julian", and that checker does not
  pass yet. Neither has run: ticket 09 is claimed, and `../assets/trial-results.md` does not exist.
  ([criteria.md](../../../_closed/prompt-evals/assets/criteria.md), "Person and tense combinations" and "When
  the Narrator may write the Persona"; [ticket 09](../../../_closed/prompt-evals/issues/09-run-the-prompt-trials.md).)
- **The criteria already word the two Modes apart (known).** "Novel only: the Narration retells the
  player's action in the player's words", and "Interactive Fiction: writing out the command as an
  action". The two sentences the presets should carry are written out in criteria.md, one per Mode,
  and both come from Marinara v13, rule 3a.

## Part 5: what this research does not settle

- **How far a model keeps to Interactive Fiction is unknown.** No case in the prompt-evals evidence
  gives a model a terse command. Ticket 09's person-and-tense trial does not add one either: it
  varies person and tense, not the Input shape.
- **What a dialogue-only Input produces today is unknown.** No case in the evidence is an Input of
  pure dialogue in either Mode.
- **The family gives no measurement at all.** Every claim in Part 3 is vendor copy or one third-party
  guide. No app in the sample publishes how often its model keeps to its own mode.
- **Whether the owner wants a Mode to be a preset or a field is ticket 07's question.** This file
  shows where the seam already is: the Mode lives in the preset, and the layer stack cannot see it.

## Sources

All pages read on 2026-12-12.

- Latitude, "How do I play AI Dungeon?", help.voyage.io/faq/how-to-play, page updated 2026-12-08.
- Latitude, "The Do Mode", help.voyage.io/faq/do-mode, updated 2026-12-07.
- Latitude, "The Say Mode", help.voyage.io/faq/say-mode, updated 2026-02-18.
- Latitude, "The Story Mode", help.voyage.io/faq/story-mode, no date shown on the page.
- Latitude, "Guide", help.voyage.io/faq/guide-action, updated 2026-12-08.
- Latitude, "New Player Guide", help.voyage.io/new-player-guide, updated 2026-10-22 (from the search
  index; the page answered through the search provider).
- AI RPG Scout, "AI Dungeon's Do, Say, Story and See controls explained",
  airpgscout.com/articles/ai-dungeon-do-say-story/, 2026-12-01 (third party).
- Marinara Engine docs, "Getting Started with Marinara Engine",
  marinaraengine.net/docs/home/welcome/, no date shown; screenshots from 2.5.1.
- Marinara Engine docs, "Roleplay Mode: Getting Started",
  marinaraengine.net/docs/roleplay/getting-started/, no date shown.
- Marinara Engine docs, "Game Mode: Getting Started",
  marinaraengine.net/docs/game/getting-started/, no date shown.
- SillyTavern documentation, "Instruct Mode",
  docs.sillytavern.app/usage/core-concepts/instructmode/, no date shown.
- SillyTavern documentation, "World Info",
  docs.sillytavern.app/usage/core-concepts/worldinfo/, no date shown.
- SillyTavern documentation, "User Settings", docs.sillytavern.app/usage/user-settings/, no date
  shown.
- SillyTavern documentation, "Slash commands",
  docs.sillytavern.app/usage/core-concepts/slashcommands/, no date shown.
- SillyTavern documentation, "STscript Language Reference",
  docs.sillytavern.app/for_contributors/st-script.md, no date shown.
- SillyTavern documentation, "Author's Note",
  docs.sillytavern.app/usage/core-concepts/authors-note/, no date shown.
- SillyTavern documentation, "Personas", docs.sillytavern.app/usage/core-concepts/personas/, no date
  shown.
- UnsavedAI, "What does Impersonate do in SillyTavern?",
  unsavedai.com/learn/what-is-impersonate-in-sillytavern, updated 2026-10-21 (third party).
- NovelAI documentation, "Text Adventure Mode", docs.novelai.net/en/text/textadventure/, no date
  shown.
- koboldcpp.dev, "How to use KoboldAI Lite, the chat and story UI in KoboldCpp",
  koboldcpp.dev/kobold-lite/, updated 2026-12-07, checked against KoboldCpp 1.124.2 (third party).
- DeepWiki, "henk717/KoboldAI", deepwiki.com/henk717/KoboldAI, no date shown (third party).
