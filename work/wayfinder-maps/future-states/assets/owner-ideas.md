# The owner's product ideas, in his own words

Source for step 1 of [Explore future states of Chronicler Engine](../../../issues/closed/79-task-explore-future-states-of-chronicler-engine.md).
This file collects the product ideas of the owner, mostly in his own words. It is the starting point for the two later
agents of that issue. It judges nothing and designs nothing: it collects what he asked for, when he asked first, and
what happened to it.

Product only. Ideas about how the repo is built (agents, skills, tests, builds, reviews, guardrails, work records) are
left out, and the **Limits** section says why they are absent.

## What is in here

The issue names four finds. Parts 1 and 2 carry the first, and Part 3 backs them:

1. **The early ideas** (Part 1 and Part 2). Part 1 is the repository's own first months, from git. Part 2 is the first
   months of his own words, from August to October 2026.
2. **The ideas he raised again and again** (Part 4). These are the ideas he invested in, and they are the safest ground
   for a future state.
3. **The ideas that were never built** (Part 5). Several of them are still open in `work/`, and the tickets are named.
4. **Where he changed his mind** (Part 6). A first version is not a settled decision.

Part 3 holds 14 themes in his words, each with its quotes and the state of the work today. Part 7 is his own account of
losing the thread, and the **Limits** section says what this file does not cover.

## How this file was made

- **Sources.** The Pi session logs in `~/.pi/agent/sessions/`, folders whose names contain `chronicler-engine`, from
  2026-08-11 to 2026-12-12. Except in Part 1, every quote is a `user` message of a session in those folders. Subagent
  sessions, skill bodies, compaction summaries, delegate results, Plannotator Inbox replies and long pasted text are
  dropped.
- **Scale.** The extract holds 4,160 of his messages across five months (August 667, September 713, October 1,540,
  November 816, December 424). Roughly two thirds of them are repo process, which is why the product material is concentrated in
  a few hundred messages.
- **The first months.** Part 1 comes from the git history, from the first engine commit on 2026-04-12 to the day the
  roadmap was deleted, 2026-07-06. Those documents were written by agents from his ideas, so they are quoted as documents
  and marked inferred.
- **The kept extract.** The per-month extract and the per-month notes are in
  `~/.local/share/chronicler-evidence/future-states/` (`owner-messages-2026-08.md` to `-12.md`, `notes-2026-08.md` to
  `-12.md`). A later agent can search them again without re-reading 1.6 GB of logs.

### How to read a quote

- **Verbatim, spelling included.** Most of his messages are voice transcriptions, so names come out wrong. The wrong
  spellings are kept as written: "chronciler", "impersontage", "repsonse", "differection", "marinara engine" for
  Marinara Engine, "silly tavern" for SillyTavern, "marina engine" and "Mariner Engine" for Marinara Engine. Read
  through them; do not quote them into product copy.
- **The date is the message time** (UTC), and the session id is in the notes. Where a message ran over several
  paragraphs, an elision is marked with `[...]` outside the quotation marks.
- **His answers to agents.** Many messages answer a numbered list of questions from a `grilling` ticket ("Q1 -> A"). The
  question itself is not in the log. Read those quotes as his position on the thing that the work record of that day
  discusses.
- **Status lines** are mine, marked known, inferred or guessed, and they read the repo at `main` on 2026-12-12.
  Known means a path or a work record shows it.

## His own words on what the project is

Three messages set the frame for everything else. They are worth reading before any theme.

> "I tend to use project as a test-bed for ideas around agents, llms and such. Which I why I often get de-railed and end
> up putting more effect things like then would be warnenered considering the scope of the project and what is does.
> This is a real game that I am developing but it is also a personal project and a projection of some of my thoughts."

2026-10-22, `2026-10-22T00:26:25.973Z`.

> "Ideally it would be released and used by other people. It is a game. But it would mostly like run on desktop or maybe
> mobile."

2026-11-01, `2026-11-01T14:16:26.923Z`, answering the questions that became `PRODUCT.md`. The same message says that
playing and tuning are equal now, and that SillyTavern and Marinara Engine are how he models the product.

> "The problem I guess if that I'm still having really thought on what to do after my inital ideas around so, as I've
> been bogged down in the details. So I'm looking for future state."

2026-12-12, `2026-12-12T00:17:03.559Z`. This is the message that created issue 79. The "inital ideas" he means are the
ones in Part 1 and Part 2.

## Part 1: the ideas the repository started with

**What this part is.** The Pi logs start on 2026-08-11, and this repository starts on 2026-03-14 with agent
configuration only. The engine began in the `mrn-general` repository and reached this history on 2026-04-12. So the first months are visible only in git. The words below are not his:
they are the documents that the agents wrote from his ideas at the time. Read them as his first ideas (inferred), since
he calls the same ideas "my inital ideas" in December.

### A living text adventure, not a chat app

The first README (2026-04-12, `2bbad636`) calls the project "an interactive fiction and text adventure framework written
in Rust", and names both halves of the family:

> The engine uses a data-driven model inspired by NetAF, ADRIFT, and SillyTavern character cards.

Its parts are a **World Card** ("High-level rules and universe facts"), a **Map Definition** (`Overworld -> Region ->
Room`) and **Character Cards** ("AI-ready NPC properties and player state"). A World still has its map of Rooms and its
Characters today.

### The roadmap of 2026-04-12

The roadmap arrived with the engine on 2026-04-12 (`2bbad636`). Its last change was on 2026-05-11 (`057f5cbf`). Both versions hold the opening and the four points quoted below (coordinator, checked with `git show`, 2026-12-12).

`chronicler_engine/docs/ROADMAP.md` held the long-term vision. This is its opening:

> The goal of **Chronicler Engine** is to create a "Living Text Adventure" that bridges the gap between structured RPGs
> (like Zork or D&D) and free-form AI roleplay (like SillyTavern).

> 1. **Semantic Understanding**: You can type anything, and the world reacts naturally via a Game Master LLM.
> 2. **Spatial Awareness**: NPCs exist in specific locations, have personal goals, and remember their interactions with
> you.
> 3. **Hard Logic + Narrative Freedom**: The "Soft" LLM narration is grounded by "Hard" engine state (inventory, health,
> location, quests).
> 4. **Autonomous State Mutation**: The AI can decide to change the world state (e.g., "Carla hands you a key", and the
> key actually appears in your `/inventory`).

The roadmap then listed four phases. Phase 1 was done: the core engine, the data-driven World, the LLM, "Semantic
Navigation" ("Walk to Kitchen" instead of "go north"), and GM narration. Phase 2 was persistence (save and load),
**LLM function calling** (`move_item`, `change_stat`) and a parser UI. Phase 3 was **item interactions**, **Character
stats and combat**, **quantification of physical actions**, and **time and schedules** (NPCs moving on a world clock).
Phase 4 was **long-term memory**, as a vector database or a summary buffer.

### The Quantifier is an early idea

The scene Quantifier was designed on 2026-04-17, in ADR-006, and built on 2026-04-18. It is the same idea as today's
Quantifier, and the blueprint for it (`docs/specs/blueprints/scene_quantification.md`) describes three layers: an intent
layer ("The Quantifier") that maps free text to a structured intent, a verification layer in the engine that checks it
against the Game state, and a narrative layer that writes from the engine's result. Its stated benefit:

> - **Combat Readiness**: This architecture provides the foundation for a "Narrative Combat" system with hard health and
> damage stats.

ADR-006 also holds the other four parts: quantifier-driven movement, NPCs present in the sidebar, reactive Triggers on
room entry, and an NPC event layer for "times met".

### The two families are both in the design from the start

- **The web dashboard replaced the terminal.** ADR-001 (2026-04-12) moved the game from a terminal UI (Ratatui) to a
  browser dashboard, because terminal graphics made portraits and images hard, and a browser made both the screen and the
  tests easier. The dashboard is not a later addition.
- **The prompt came from the family.** ADR-005 (2026-04-13) is called "SillyTavern-Style Layered Prompt System", and its
  reason is that the earlier single-turn prompt had "No conversation history sent to LLM" and "Fragmented game state
  (room, inventory, NPCs)".

### What became of the roadmap

| Roadmap promise (2026-04-12 to 2026-05-11) | State today (known, 2026-12-12) |
| --- | --- |
| Semantic navigation and GM narration | Built, then replaced by the Quantifier's destination |
| Persistence and save/load | Built as a local database, with many Games; no save command |
| LLM function calling | Not built. The Quantifier gives the text a structure, and no call changes the state |
| Item interactions | Not built. `inventory` and `items` are stored and never read |
| Character stats and combat | Not built |
| Physical action quantification (push, grab, brawl) | The Quantifier reads presence and destination only |
| Time and schedules, NPCs on a clock | Not built. The memory map names the missing story clock as a fault |
| Long-term memory (vector database or summary buffer) | Partly built, as memory entries and a summary |
| A parser UI | Replaced by the Action box and the `/` commands |

### The vision document went away in July

The roadmap was deleted on 2026-07-06 in commit `ee3b3b69`, whose message says "Drop docs/ROADMAP.md (superseded by
plans/ + AGENTS.md navigation)". From that day there is no document of where the engine is going. `PRODUCT.md` arrived on
2026-11-01, and `VISION.md` on 2026-11-28, nearly five months after the roadmap left. This is the mechanical cause of the
"bogged down in the details" that issue 79 starts from (inferred).

## Part 2: the ideas he raised first in the logs

Six ideas come from the first weeks of the log, before the work records, and every later effort is a version of one of
them. This is the part to read first, because he says he lost sight of it.

### 1. The engine drives the story through a World, and it is not a chat

He came to Chronicler from SillyTavern and Marinara Engine, and he kept the chat shape while adding a game around it: a
World with a map of Rooms, Characters and Triggers, and a Game that runs inside it. 2026-08-15 is the first day with
product decisions in the log, and it is already about how a Character and a Persona differ, and about what the narrator
may write on the player's behalf.

> "Impersonate is essentially payer version of guided generation"

2026-08-15, `2026-08-15T17:58:23.660Z`.

> "The point of Impersonate is ai-generate player input, to pretend to be the player. Treating them diferently is the
> opposite of what we want"

2026-08-15, `2026-08-15T22:06:00.037Z`.

### 2. The family is the reference, and a difference from it needs a reason

This rule comes up in every month. It is the reason `VISION.md` has a short, closed list of chosen differences, and the
first thing to check against a bold new idea.

> "I don't understand where that came from. If that behaviour wasn't in the silly tavern or Marinara Engine prompts then
> it probably isn't a good idea."

2026-08-19, `2026-08-19T22:24:43.689Z`.

> "I'm also thinking that we should download local versions of silly tavern and marina engine and then run them as an
> actual comparision, so we can compare like with like"

2026-10-22, `2026-10-22T21:17:41.130Z`.

Later he keeps the same rule but adds caution about copying: "Of course, I don't want to blindly follow them. After all,
ST is a bit of an old app and this point and the navigiation isn't exactly managing either." (2026-12-08,
`2026-12-08T00:23:51.075Z`).

### 3. Perspective and Tense are the player's choice

The first product grilling of the log is about how the story is written, not about what happens in it.

> "I want another grilling ticket on impersonate and first/second/third person perspective. Some stories are written from
> the first [...] second [...] or third [...]. So we probably need to make this configurable from the settings."

2026-08-22, `2026-08-22T23:04:29.996Z`. The elisions are his own examples: "I went to the store", "you go to the store",
"Jack went to the store".

> "In a novel. The story can be written from the first person perspective but the actions of other characters is written
> as third person. And in a game if the actions are written from the second perspective, the rest of the game reacts as
> the third person perspec"

2026-08-23, `2026-08-23T12:57:53.933Z` (session `01a02b76`).

### 4. Two Narrator Modes: a book, and an interactive fiction game

This is the origin of the second Narrator Mode. It starts as a question about Impersonate and becomes a mode of play.

> "Create a separate grilling ticket for the two narrator thing. Whether it comes a different map or whatever can be
> determined there"

2026-08-23, `2026-08-23T13:12:53.412Z`.

> "This isn't the correct way to think about it. The standard way chatbox work is a back and forth between the user and
> the character. However, that is not generally how a CYOA/IF would work. The command itself indicates the
> differection/choice that the user is making and the LLM response is writing the response to the story based on how the
> user has done."

2026-08-27, `2026-08-27T19:10:27.185Z`.

> "Impersonate probably doesn't make sense at all in IF mode. What would make more sense would be a cyoa (see
> .scratch/narrator-modes-and-options/research/03-option-generation-prior-art.md) model. The CYOA model mostly
> requires what I said. That said, if you think about other computer games (Fallout, Bioware games, etc)
> it's not absolutely impossible to choice be a multi-line dialogue option."

2026-08-27, `2026-08-27T19:16:11.745Z`.

He then refuses to restrict the player, which is the shape that shipped: "In principle we probably don't need impersonate
but there is no reason to restrict either, it actually makes things more complicated. So let's let someone use it either
mode if they want." (2026-08-27, `2026-08-27T19:23:01.349Z`).

### 5. Options for the player, generated by the engine

The idea starts as a "potentionally future feature" in the same session that invents Interactive Fiction, and it is
built in September as `/options`.

> "A potentionally future feature would be an autogeneration of options for the player to pick for, which would suit the
> new mode."

2026-08-23, `2026-08-23T18:28:08.976Z`.

> "It might be juts 'push button to request choices' rather than 'always give choices'. Or both maybe"

2026-08-23, `2026-08-23T18:43:26.968Z`. Both exist today: the `/options` Action, and a World setting that offers Options
after each Narration.

### 6. Retry is a new Swipe, and Impersonate is a Retry of an Input

This is small, but it decides how many controls the Game tab has.

> "Retry is essentially just 'create a new swipe'. The problem is that the impersontage retry flow is much closer to the
> impersonate flow then it is to the narration retry flow. So grouping all the retries together is just causing
> problems."

2026-08-23, `2026-08-23T20:25:19.897Z`.

> "So the idea behind 'guided generation' is that the user types something like `/guide Carla inspects the players phone`.
> This should be stored on the message or swipe and not stored in the message history content right?"

2026-08-31, `2026-08-31T20:36:34.413Z`.

## Part 3: the themes, in his words

Each theme gives his first mention, his strongest quotes, and where the work stands. The count is messages, not
sessions, and it only says how much attention the theme got.

### The two Narrator Modes

**His idea.** A Game is played in one of two stances. In Novel, the player writes the Persona's words and the narrator
writes the world. In Interactive Fiction, the player gives a short command or picks an Option, and the narrator writes
the action and its result. The mode is a property of the World that a Game can overwrite, and each mode has its own
prompt presets.

**First raised** 2026-08-23. **Raised again** 2026-08-27, 2026-09-23, 2026-12-06, 2026-12-11. **About 14 messages.**

> "I think we need separate global settings for the two narrator modes. So we need two versions of the system, quantifier
> and impersonate prompts"

2026-08-27, `2026-08-27T18:50:09.009Z`.

> "Actually... I think we need two versions of the system prompt but I'm not actually sure about the quantifier and
> impersonate prompts. I don't know if they have different rules for the IF mode?"

2026-08-27, `2026-08-27T18:51:12.856Z`. This question is still live: the presets carry a list of the modes they are
allowed in, and the same prompt serves both modes where the rules are the same.

> "Ultimately both should work. Like, if one has problems with persectives then the other should too. I guesss we just
> haven't checked that yet. Of if one works and the other doesn't then it should be a different of prompting"

2026-12-07, `2026-12-07T01:14:22.518Z`, when told that one test World uses the Novel presets by default.

**Where it stands.** Built (known). It is one of the five chosen differences in `VISION.md`. The presets per mode are in
`data/prompt_presets/`. Open work: the options that a mode turns on by default (2026-12-06: "the options aren't be
automatically triggered even though the game mode is set to 'interactive fiction'", `2026-12-06T13:23:16.170Z`).

### Perspective and Tense

**His idea.** First, second or third person, and past or present tense, are settings of the story, not a style of the
model. They belong to the World as a default and to the Game as an override. He also wants the prompt to say what a
user turn and an assistant turn look like, because the model confuses them.

**First raised** 2026-08-22. **Raised again** 2026-08-23, 2026-09-23, 2026-12-09, 2026-12-11. **About 37 messages.**

> "Oh, I was mixing up 'tense' and 'perspective'. Right let's let the impersonate perspective as second/third. And yeah
> part/present with default past is fine. That does mean it will need to be adding into the system and quantifier preset
> as well though?"

2026-08-23, `2026-08-23T13:19:02.821Z`.

> "This is a bit tangental but I was just thinking about 'user turns' and 'assistant turns'. Like some of the weirdness
> it perspectives, especially in second person, is that model is told 'you will write third person perspective' and when
> it gets a second from the player it is in second person perspective. So if wonder if it would help if we had a clear
> distinction between want it should expect user turns to look like and what it would expect assistant turns to look
> like, the LLM would have a clear idea and how to write."

2026-12-09, `2026-12-09T23:31:00.736Z`.

> "Although one thing I'm considering is whether we should suppose all tenses or and perspectives for every type. Like it
> the model struggles to work with different combinations reliable it might be better to ditch it entirely. So I think
> that is also worth considering. If some things just don't work, maybe there is a problem with what we are doing"

2026-12-11, `2026-12-11T23:12:16.121Z`. This is a rare case of him questioning a feature he asked for, and it points at
the narrow combinations that actually work.

**Where it stands.** Built as the World posture and the Game override (known). The prompt macros carry the values. The
2026-12-11 doubt is not answered anywhere.

### Impersonate, Guide and Retry: who writes the player's turn

**His idea.** The player's next Message can be written by the narrator on the Persona's behalf (Impersonate), steered by
one direction (`/guide`), or redone as a new Swipe (Retry). He wants the three to share one mechanism where they are the
same thing, and to stay separate where they are not.

**First raised** 2026-08-15. **Raised again** 2026-08-23, 2026-08-31, 2026-12-06. **About 81 messages**, the largest
product theme of the logs after the prompt itself.

> "Q4 -> The fact that Marinana stores the metadata is a bit curious, if I remember, 'guided generations' was a bit
> lighter in Marinana? Like you wrote the content in the text box and it would take it as a non-concerate thing?"

2026-08-15, `2026-08-15T18:12:10.811Z`.

> "I tried Marina engine. It is definetly possible to click "Regenerate" on a player inputed message. And as afaik as I
> can see, it seems to be unrelated to whatever the I originally typed. So the fact that the original message was not
> impersontated makes no diff"

2026-08-23, `2026-08-23T12:28:11.189Z`. This is why Retry works on an Input too.

> "Q4 -> Full removal."

2026-08-23, `2026-08-23T12:15:39.710Z`, on removing the separate Retry text from the stored Swipe.

**Where it stands.** Built (known): `/guide`, `/impersonate`, Retry and the Swipe carry it. Design records are in the
closed maps `steering-and-guided-generation`, `guided-generations-architecture` and `narrator-modes-and-options`.

### Options for the player

**His idea.** The engine offers a few Actions the player can pick, instead of the player writing one. He wants it both
ways: offered after each Narration when the World asks for it, and on demand with `/options`. Later he wonders whether
the Options agent knows the mode and the posture well enough, because the Options come back wrong for a third-person
Game.

**First raised** 2026-08-23, built in September. **About 7 messages** after the build, so it is a settled feature with a
thin record of his wishes.

> "1 -> I'm pretty sure it happens in deepseek as well, it should be a prompting issue. Raise a ticket for it although I
> think a problem is that I simply don't have a 100% sure idea of what the different combination of prompts and such
> should be. Like the `/options` come back a bit weird if you are playing in third person for example but that is a bit
> hard to figure out exactly."

2026-12-08, `2026-12-08T01:04:23.299Z` (session `01a24b6a`).

**Where it stands.** Built (known): `docs/specs/options.md`, `src/application/agents/options/`, the `/options` Action and
the World setting `options_always_on`. The prior-art research is
`work/_closed/narrator-modes-and-options/research/03-option-generation-prior-art.md` (CYOA, Roadway).

### Worlds, Characters, cards and lorebooks

**His idea.** Characters came from SillyTavern cards, and he wants the card to do what a card does there: an introduction
when the Character first appears, keys that bring a Character in when they are mentioned, and a part that only the
Character knows. The engine should not push every card into the prompt, and a person should be able to create and edit
Characters and Personas in the dashboard.

**First raised** 2026-10-22. **Raised again** 2026-11-03 (the main day), 2026-12-05. **About 96 messages** with "world",
"character card" or "persona".

> "The characters were originally came from ST character cards, so I can easily find the origianlly so we can use them
> with ST/ME."

2026-10-22, `2026-10-22T21:32:16.025Z`.

> "we current only show the summary of characters in the memory. Which means when a character first enters the scene,
> their character as presented in their first message might be wrong [...] Like originally, I simply pushed the full
> character character card for all characters in memory but that obviously isn't practical because it bloats up the
> context. ST and ME handle character introductions with lorebooks"

2026-11-03, `2026-11-03T22:25:11.495Z`.

> "We probably also need to add 'lorebook type' stuff, where characters can have keys [...] Like adding 'cook' to Louise'
> so she will be introduced if mentioned. We perhaps we should also add some kind of 'always on' trigger [...] And
> separately, we probably need have an actual lorebook for non-character info. And hm.. maybe we should look at
> 'progressive disclosure'?"

2026-11-03, `2026-11-03T22:37:04.632Z`.

> "clearly structuring the character cards in terms of like maybe having a separate 'internals' that the LLM knows that
> the character only knows but still affects their behaviour."

2026-11-03, `2026-11-03T22:41:32.413Z`. This became the `secrets` field of a card.

> "another problem I guess is that we have no ability to manage persona or character cards in the system. This is a
> feature that should be created, so we shouldn't really plan around the idea that it never happens. In fact, I do
> wonder if it would be better to implement this feature before other things"

2026-12-05, `2026-12-05T21:29:15.209Z`.

**Where it stands.** Not built (known). `work/wayfinder-maps/character-and-persona-editor/map.md` is open and holds the
create, edit and delete of Characters and Personas, the card structure with `secrets`, and the keyed mode probe. The
design rules for cards are in the closed map `long-term-memory-and-state` (its Notes, "Cards in the prompt", "Card
changes", "Standing rules"). Today a Character card is a JSON file in `data/` and the dashboard has no editor.

### Long-term memory

**His idea.** A long Game loses its early facts when the history is cut. He wants three kinds of memory: the story's,
each Character's, and possibly the player's. He does not know what the design should be, and he says so. He is clear
about one rule: the player still sees the whole story, as if nothing was summarized.

**First raised** 2026-10-31. **Raised again** 2026-11-02, 2026-11-03, 2026-11-11, 2026-11-14, 2026-11-22, 2026-12-06.
**About 79 messages.** Next to the player's turn, this is the theme he returns to most often, and the one where he says
most often that he does not know the answer.

> "Right not the chronciler engine lacks any long term memory. But this would be rather relelvant when it comes to long
> term play, auto play, member should have to do things like adding memories into the characters, changing the long term
> state, etc etc."

2026-10-31, `2026-10-31T14:59:18.104Z`.

> "For long term memory to work, we have to somehow give characters long term memory, the story long term memory and
> maybe the player long term memory (story and player memory is mostly likely the same I suppose)."

2026-11-02, `2026-11-02T23:53:50.467Z`.

> "I'm actually not entirely sure how the memory should work. Like the goal is 'long term memory' but I don't know what
> that means and how to get there. There are probably different ways of doing it [...] I don't think it's relaly a solved
> problem. And then we need trials."

2026-11-03, `2026-11-03T00:16:42.535Z`.

> "We cut the history, and because the history is cut, the person has no idea what has happened."

2026-11-11, `2026-11-11T20:51:16.517Z`.

> "in principle, the summary needs to go to the LM and all the messages afterwards, but the player needs to have the full
> message history as if it wasn't summarized."

2026-11-11, `2026-11-11T21:08:20.091Z`.

> "the summary could be configured to none, low, Medium, high frequency. And the summized content was 2 sections. Event
> progression (5 bullet points) and key facts (2 bullet points) [...] I wonder if we should suppose different types of
> summization"

2026-11-22, `2026-11-22T13:37:16.555Z`, on another application's scheme.

**Where it stands.** Partly built (known). `Story memory` and `Memory entry` are in `CONTEXT.md` and in
`src/domain/model/memory_entry.rs`; a state writer writes the memory entries at the history cut. The design map
`long-term-memory-and-state` closed on 2026-12-06 and its rules are in its Notes: three lists, each entry written once,
the oldest entry leaves the prompt and stays stored, the player may keep or edit an entry. The memory view is
[Build the memory view](../../../issues/pending/61-feature-build-memory-view.md) (pending), and the choice of memory type is
[pending 62](../../../issues/pending/62-question-memory-type-a-person-chooses.md).

### Autoplay

**His idea.** A game mode where the model plays the Persona, which the player can turn on and off. He wants it for two
reasons: it is an interesting way to watch a story, and it is the only cheap way to test a lot of LLM systems without
playing by hand. This is the reason he gives for not having built memory, compression, new Characters and new stories
earlier.

**First raised** 2026-10-17. **Raised again** 2026-10-21, 2026-12-06, 2026-12-11. **About 14 messages**, but the first
one carries the whole idea.

> "I was just add the idea of an auto/ai play mode. Since we've already implemented 'impersonate' it probably wouldn't be
> that hard since it's essential an auto-impersontage. It is also something you should be able to turn on and off. So I
> think this will be an interesting game mode itself, however another big reason for is that it would allow us to be able
> to easily test a lot of LLM related features automatically. The reason I haven't implemented a lot of LLM systems (e.g.
> memory, compression, new characters and stories) is that it's difficult to know how well they work without testing
> manually a lot. So this will likely solve that problem"

2026-10-17, `2026-10-17T21:32:35.135Z`. This one message names four ideas he held back: **memory, compression, new
Characters, new stories**.

> "this the autoplay being just one job a good model? Compared to autoplay just running a sequeuence of jobs."

2026-10-21, `2026-10-21T18:15:30.236Z`.

> "Q13 -> Maker is a weird term. And in principle an autoplayer is still a player so I don't get that logic."

2026-10-21, `2026-10-21T17:57:43.984Z`. The point: an Autoplay run is a player, not a second kind of game.

His message of 2026-12-11 also lists "Autoplay that follows the story" among the eight Quantifier ideas he approves
(the list is quoted in full under Game rules below).

**Where it stands.** Built (known): `CONTEXT.md` has `Autoplay run` and `Cycle`, the driver is
`src/application/autoplay/driver.rs`, and `VISION.md` names it as one of the five differences. Open: a run is transient
and a restart ends it, and there is no table of runs
([Keep a history of Autoplay runs](../../../issues/pending/03-autoplay-runs-history-table.md), pending).

### Images and art

**His idea.** The Game tab shows pictures: the Room the Persona is in, and a portrait of each Character present. He wants
four things beyond that: images that a scenario can name from online, Characters drawn from code instead of by an image
model, Expressions that follow the story, and animation.

**First raised** 2026-11-02 (art from code); the sidebar portraits predate the logs. **Raised again** 2026-11-03,
2026-12-06, 2026-12-11. **About 18 messages**, all short.

> "That is too restrictive. It should be able to show images from online if that's what was written into the scenario."

2026-12-06, `2026-12-06T22:15:03.648Z`.

> "Ultimately, I do want anime-style faces that can be generated from code and I can have difference faces, clothes,
> expenses. And they should look somwewhat simila to the character art we already have. So chibi doesn't seem to be
> hitting that and everything we are doing have changed very little away from the original art"

2026-11-03, `2026-11-03T20:07:52.333Z`.

> "I'm wondering in what way is it doing it. Because I have some maps around doing research about generating sprits and
> such automatically in code, although it went noway since I didn't like the result. I'm not sure if they are trying to do
> something similar, or if it is a completely different thing"

2026-12-11, `2026-12-11T23:47:28.172Z`, on the "Visual & Immersive" list in the Marinara Engine README.

**Where it stands.** The pictures exist (known): `Character` has `profile_image` and `headshot_image`, and
`data/images/` holds 19 images, the location pictures and the Character portraits. He complained on 2026-12-06 that only
paths under `data/images/` resolve. Today the text a World author writes shows a local path or a remote address
(`ImagesShown::All` in `src/adapters/driving/http/utils/view_models.rs`, known). Art from code is planned only:
`work/wayfinder-maps/character-art-from-code/map.md` is open, its Destination is a spec, and its ranked goals are
Expressions that follow the story, animation, new Characters without an image model, and clothes.

### Locations and the map

**His idea.** A World has Rooms and the Persona moves between them. He is not sure what the dashboard should show for
that, and he wonders whether a mapless Game should show a location at all, or whether the map should grow with the Rooms
the story invents.

**First raised** 2026-10-20, the one day with the long questions. **Raised again** 2026-12-11. **About 19 messages.**

> "I think we need a separate grilling ticket to rethinking about messages, locations and what they are for and how they
> should be presented. There was a separate effort to create 'mapless' games which I think was only halfway done (if at
> all) so I think it's in a weird state right now"

2026-10-20, `2026-10-20T18:19:33.700Z`.

> "So what I'm thinking is, what exactly do we need to do to represent locations in general or room transitions in the UI.
> Should be jus compare the two room names and say if there are different just shwo that in the UI very simple? Or maybe
> each message should actually consisely say what he current room is. [...] Because in principle we can kind do and kind
> of don't have locations. Like it's possible that for mapless, we should give me the idea of location display at all, if
> we can't present it well. But there also is the concept of dynamic locations [...] In which case, perhaps we should
> actually have a dynamatically expanded map or something. So there is a lot of different things to consider"

2026-10-20, `2026-10-20T19:53:22.064Z`.

> "So yes, adding newly created rooms make sense, and should have some kind of descrpiton for it."

2026-12-11, `2026-12-11T23:28:14.425Z`, answering whether a Room the story invents should stay.

**Where it stands.** Partly built (known). `Room` is in `CONTEXT.md` and in `src/domain/model/map.rs`; the Quantifier
records a `destination`, and a Game can add Rooms that its World's map does not have. There is no mapless mode, and the
question of what the dashboard shows is in the open map `dashboard-design`. Rooms also carry `items`, which nothing reads
(see Part 5).

### Story quality: AI slop, a judge, and evals

**His idea.** He judges the output by reading it. A story that "feels super AI" is his main complaint, and he wants a
cheaper and more repeatable way to see whether a change helps: an LLM judge, and evals of single parts of the prompt
against one stored story instead of a whole Game.

**First raised** 2026-11-02 (the judge). **Raised again** 2026-12-09 (evals), 2026-12-11, and on every day he played.
**About 78 messages** with a quality word.

> "So it be possible for an llm to judge a story itself. How consistent it is, whether it follows the story, understands
> the characters and such. So that seems valuable."

2026-11-02, `2026-11-02T18:52:05.354Z`.

> "I did an autoplay but the story doesn't really make sense to me. [...] It also feels super AI, more so then I've seen
> in silly tavern games or even in Redmist Estate, although perhaps I just had higher expections"

2026-12-06, `2026-12-06T19:44:52.737Z`.

> "Like wouldn't it be more efficient if we could take the same story and just be able do 20 variations of different
> system prompts and see what happens? Basically for coding they are called evals?"

2026-12-09, `2026-12-09T22:20:46.898Z`.

> "I don't really know if the `No GPTisms/AI Slop` and things like that make sense, in general when using deepseek flash
> v4.1, it still feels pretty AI, so I'm not sure it helps (although it might be worse without it). It's also possible
> that using negative framing like this is a mistake, and it would be better to reconsider"

2026-12-09, `2026-12-09T21:56:21.531Z`, on the system prompt that came from Marinara Engine.

**Where it stands.** No judge is built into the engine (known). The evals effort is an open map,
`work/wayfinder-maps/prompt-evals/map.md`, with Jev, a cheap decision model, and a set of judges. The trials that
exist are run by agents against stored stories, not by the engine.

### Game rules: clues, endings, and an agent that corrects the story

**His idea.** A World could carry rules that push the story somewhere: clues, flags, endings, relationship meters, a
setup chosen when the Game starts. He says most stories are not mysteries, and that he does not know how far an LLM can
be trusted to obey rules. He also wants an Agent that edits a finished Narration to fix one fault instead of redoing it.

**First raised** 2026-12-11, the day after the Quantifier options report. **About 17 messages.**

> "For example, I still have a single trigger. And in general, having rules and endings to work towards could make a
> story a lot more interesting (e.g. some kind of dating system, or good/bad endings). I would guess that in principle,
> we could either down the people in the world itself, or even have it generated when the game starts. Like pick the
> murderer or something."

2026-12-11, `2026-12-11T23:28:14.425Z`.

> "I mean, we don't really have that much complex game state right now, so I'm not really sure what makes sense. I mean,
> there is also a separate idea of having agents that 'correct' the story after it is written."

Same message.

> "Hmm, there's nothing really stopping us from using redmist as a dating sim either. Or rather then a dating sim
> directly, you can actually add relationship meters and endings to redmist. Athough, perhaps it would be clear to make a
> separate mini-story that you can control to have more obvious dating sim like outcomes?"

2026-12-11, `2026-12-11T23:39:53.749Z`.

The same message answers with this list of eight ideas from the Quantifier research, pasted from the agent, and asks for
each one in detail. It is the best one-message statement of what he finds promising, and his answer is "Q1 -> A" to
acting on them:

> 1. Triggers that fire on a question, such as "Julian accuses Gabriella".
> 2. Clues, flags and endings that the World author declares.
> 3. Movement decided from the Input before the Narration, so exits and locked Rooms start to matter.
> 4. The engine knows where every Character is, including absent ones.
> 5. Checks on each Narration for wrong person or tense.
> 6. Autoplay that follows the story.
> 7. Open threads and what the player carries.
> 8. A state panel you can edit by hand, plus a test bench for questions.

2026-12-11, `2026-12-11T23:39:53.749Z`.

**Where it stands.** Not built (known). The open map `work/wayfinder-maps/game-rules/map.md` holds it, and its Notes give
his view: he did not see Redmist Estate as a murder mystery, most stories will not be mysteries, rules are optional, and
a World without rules must play exactly as it does today. Its source is
[the options report](../../../issues/assets/75-quantifier-and-fast-decisions/options.md) (110 options in 11 groups). The corrector is
[An agent that corrects a Narration after it is written](../../../issues/pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md)
(pending).

### The dashboard

**His idea.** The game and the tuning surfaces live in one dashboard, and the story is the main content. He wants the
screens to be understood by a stranger, he wants the navigation to have one design instead of buttons added one at a
time, and he wants the settings of the Game to be reachable from the story.

**Raised on** 2026-09-29 (the full UI review he asks for), then 2026-10-04, 2026-10-07, 2026-10-26, 2026-12-06,
2026-12-07, 2026-12-08. **About 89 messages.** The biggest source of product complaints in the logs.

> "My concern would be dedicated to much screen onto error and status displays. Showing heath/degrated for every single
> agent at all times is a bit much I think"

2026-10-04, `2026-10-04T11:59:16.990Z`.

> "I'm red/green colour blind, so honestly, it's not the best person to figure out colours."

2026-10-07, `2026-10-07T22:17:59.124Z`.

> "For editting messages in the story log, I would prefer and inline edit. I believe this is consistent with silly tavern
> / marinara engine."

2026-10-26, `2026-10-26T11:07:30.769Z`.

> "the new game dialog only lets you set world and persona. You change the other settings, like mode, perspective, you
> have to create it first. Which isn't great. I also notice that there is no way to set the name of the game, or at
> least rename it."

2026-12-06, `2026-12-06T12:55:20.541Z`.

> "From the looks of it, you've kind of jammed in the a lot of options into the menu bar (rename, settings, switch games,
> reset, etc). I'm not sure if that is consistent with the design of the rest of the system. [...] I'm not just sure if
> there was really a holistic design thought on what exactly is the endgoal and visual structure of the apaplication"

2026-12-07, `2026-12-07T00:43:53.141Z`.

**Where it stands.** Six equal tabs today (known, `assets/index.html`), while `PRODUCT.md` says that a released player
plays first and tunes less. The open map `work/wayfinder-maps/dashboard-design/map.md` holds the direction, and its
ticket [Decide the navigation and what a released player sees](../../../wayfinder-maps/dashboard-design/issues/09-navigation.md) is open. Also open: [Stream the Narration to the screen](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md) and
[Scroll back through the whole story](../../../issues/pending/19-story-scroll-back.md). Only the newest 50 Messages of a Game are
shown today.

### Release to other players

**His idea.** The goal is a public release, because it is a game. It would run on a desktop or a phone. A released player
plays first and tunes less, so the dashboard needs to show less to a player. A release stays a local install with no
accounts.

**First raised** 2026-11-01, the day the product questions were answered. **Raised again** 2026-12-01 (a review at
mobile and desktop widths) and 2026-12-06. **About 4 messages.** This is the thinnest theme in the logs, and it is the
one with the largest consequence.

> "Ideally it would be released and used by other people. It is a game. But it would mostly like run on desktop or maybe
> mobile."

2026-11-01, `2026-11-01T14:16:26.923Z`.

> "In general, I'm thinking it might be a good idea to create a separate worktree and then review the game screen ui
> yourself and see what is missing and what could be added."

2026-12-06, `2026-12-06T12:55:20.541Z`.

**Where it stands.** `PRODUCT.md` records it: "Later: other players. The goal is a public release, because Chronicler is a
game." How much of the tuning surface a released player sees is not decided, and the open ticket above is where it would
be decided. A release stays local with no accounts (`PRODUCT.md`, Capabilities and Constraints).

### Comparisons: the family, hex, and other people's games

**His idea.** SillyTavern and Marinara Engine are the measuring stick. He also looks outside the family: a Rust desktop
app that was written by an AI (hex), and how Simon Willison builds his own games and tools.

> "This a rust desktop app that was (AFAIK) entirely ai coded. So there are parellell to me with what I'm trying to do
> with this app. I know the guy who built this app is one of the top developers of opencode, so I'm hoping there are
> things I could learn."

2026-11-01, `2026-11-01T00:04:14.236Z`.

> "What I was looking for with the Simon Willison was information on how he developed his games and projects and how they
> compared to the chronciler engine"

2026-11-28, `2026-11-28T11:02:08.208Z`.

> "Of course, I don't want to blindly follow them. After all, ST is a bit of an old app and this point and the
> navigiation isn't exactly managing either."

2026-12-08, `2026-12-08T00:23:51.075Z`.

**Where it stands.** `VISION.md` names the family and the five chosen differences. The open map
`work/wayfinder-maps/comparison-research/map.md` holds the research, and
`docs/external_applications/` holds the notes on the two applications.

## Part 4: the ideas he raised again and again

Ranked by how often he came back to them. The count is messages in the extract, and it measures attention, not
agreement: several of these are places where he says he does not know the answer.

| Idea | Messages | First | Last | The one line |
| --- | --- | --- | --- | --- |
| Long-term memory | 79 | 2026-10-31 | 2026-12-06 | The story keeps the facts after the history is cut. |
| Impersonate, Guide, Retry | 81 | 2026-08-15 | 2026-12-06 | One mechanism for who writes the player's turn. |
| Perspective and Tense | 37 | 2026-08-22 | 2026-12-11 | The player chooses how the story is written. |
| Story quality and a judge | 78 | 2026-11-02 | 2026-12-11 | "It also feels super AI" is the complaint, and evals are the instrument. |
| Characters, cards, Personas | 96 | 2026-10-22 | 2026-12-05 | A card does what a SillyTavern card does, and a person can edit it. |
| The dashboard | 89 | 2026-09-29 | 2026-12-08 | One design for the screens, and the story first. |
| Locations and the map | 19 | 2026-10-20 | 2026-12-11 | What to show for a Room, and whether to show one at all. |
| Images and art | 18 | 2026-11-02 | 2026-12-11 | Expressions from code, and images the scenario names. |
| Game rules and endings | 17 | 2026-12-11 | 2026-12-11 | A World can push the story towards an end. |
| The two Narrator Modes | 14 | 2026-08-23 | 2026-12-11 | A book, or an interactive fiction game. |
| Autoplay | 14 | 2026-10-17 | 2026-12-11 | A game mode, and the instrument for testing the rest. |
| Options | 7 | 2026-08-23 | 2026-12-08 | The engine offers the player a few Actions. |
| Release to other players | 4 | 2026-11-01 | 2026-12-06 | A public release, played before tuned. |

Two shapes are worth naming, because they recur across themes:

- **The instrument comes before the feature.** He delays memory, compression, new Characters and new stories until
  Autoplay can test them (2026-10-17). He delays prompt changes until evals can measure them (2026-12-09). When a future
  state needs a new capability, ask first what would show whether it works.
- **The player keeps the whole story.** "the player needs to have the full message history as if it wasn't summarized"
  (2026-11-11, `2026-11-11T21:08:20.091Z`). The engine may compress what the model sees, and never what the player sees.
  The dashboard breaks this rule today in a smaller way: it shows the newest 50 Messages only
  ([pending 19](../../../issues/pending/19-story-scroll-back.md)).

## Part 5: ideas raised and never built

These are the ideas with no code today. Each has a pointer, and most have a ticket, which is why they are the cheapest
place for a future state to start.

- **Art from code.** Anime-style faces, Expressions, clothes and animation, written as data by an author or an agent,
  instead of painted PNGs or an image model. 2026-11-02 and 2026-11-03. Status: a plan only, in
  `work/wayfinder-maps/character-art-from-code/map.md` (open). He rejected the chibi results.
- **Lorebooks and keyed Characters.** A Character enters the prompt when a key word appears, or is always on, and a
  separate lorebook holds the non-Character facts. 2026-11-03. Status: a design in a closed map and one open probe,
  [Probe the keyed mode of a Character](../../../wayfinder-maps/character-and-persona-editor/issues/09-prototype-keyed-mode-probe.md).
- **A card editor and Persona management.** 2026-12-05. Status: open map
  `work/wayfinder-maps/character-and-persona-editor/map.md`, no editor in the dashboard.
- **The memory view.** A person reads the memory entries, edits one, and keeps one that left the prompt. 2026-11-03 and
  2026-11-14. Status: [pending 61](../../../issues/pending/61-feature-build-memory-view.md). The engine already writes memory
  entries; the player cannot see them.
- **Optional game rules: clues, flags, endings, relationship meters, a setup chosen at Game start.** 2026-12-11. Status:
  open map `work/wayfinder-maps/game-rules/map.md`, no design approved.
- **An agent that corrects a finished Narration.** 2026-12-11. Status:
  [pending 77](../../../issues/pending/77-task-an-agent-that-corrects-a-narration-after-it-is-written.md).
- **A mapless Game, or a map that grows with the story.** 2026-10-20. Status: nothing. His note says the mapless effort
  was "only halfway done (if at all)". A Room the story invents does stay in the Game.
- **Streaming the Narration to the screen.** Ambition audit, 2026-11-28. Status:
  [pending 30](../../../issues/pending/30-feature-stream-the-narration-to-the-screen.md). Each call sends `"stream": false` today.
- **Scrolling back through the whole story.** 2026-11-03. Status: [pending 19](../../../issues/pending/19-story-scroll-back.md).
  The dashboard shows the newest 50 Messages, and the database keeps every one.
- **Two Games in two browser tabs.** Status: [pending 01](../../../issues/pending/01-per-tab-games.md). This is his, from the Games
  tab discussions.
- **A history of Autoplay runs.** Status: [pending 03](../../../issues/pending/03-autoplay-runs-history-table.md). A run lives in
  memory and a restart ends it, so he cannot compare two runs.
- **Items on a Character and in a Room.** `CharacterCard` has `inventory` and `Room` has `items` (`src/domain/model/`),
  and nothing reads either one (known, `rg` on `src/`): they are stored and never shown or sent to the model. They are
  the leftover of the first roadmap's "Hard Logic", which promised "inventory, health, location, quests" and item
  interactions (Part 1). No message in the log asks for them after August.
- **Items 7 and 8 of the eight Quantifier ideas.** "Open threads and what the player carries" and "A state panel you can
  edit by hand, plus a test bench for questions" (2026-12-11). Nothing exists for either.

## Part 6: where he changed his mind

An idea he asks for is not always an idea he keeps. These are the reversals in the log. A later state of the engine must
not treat the first version as settled.

| Idea | First | Then | Where it stands |
| --- | --- | --- | --- |
| Impersonate in Interactive Fiction | "Impersonate probably doesn't make sense at all in IF mode", 2026-08-27 | "there is no reason to restrict either", seven minutes later | Built as he changed it: any mode |
| Options, always or on demand | "It might be juts 'push button to request choices' rather than 'always give choices'", 2026-08-23 | "Or both maybe" | Both: `/options`, and a World setting |
| The art style | Chibi sprites were the first trial | "chibi doesn't seem to be hitting that", 2026-11-03 | The map targets anime-style faces, and no art exists |
| Art from code at all | It was a serious effort in November | "it went noway since I didn't like the result", 2026-12-11 | The map is open, and he questions the approach |
| Mapless Games | Mapless was a separate effort, "only halfway done", 2026-10-20 | He asks whether to drop the location display entirely | Nothing is built |
| The word "posture" | It named Narrator Mode, Perspective and Tense together | "I don't think it's a great name to be using in the first place so no need to codifify", 2026-09-23 | Not in `CONTEXT.md`; the code still has `/worlds/:key/posture` and `posture_selects` |
| Every combination of Perspective and Tense | "we probably need to make this configurable", 2026-08-22 | "If some things just don't work, maybe there is a problem with what we are doing", 2026-12-11 | All combinations are offered; which ones work is unknown |
| "No GPTisms/AI Slop" in the prompt | Taken from Marinara Engine and kept | "I don't really know if [...] that make sense", 2026-12-09 | In the prompt, with his doubt unrecorded in the map |
| The whole Character card in the prompt | "originally, I simply pushed the full character character card for all characters" | "that obviously isn't practical because it bloats up the context", 2026-11-03 | Cards enter by Trigger and summary; the keyed mode is a probe |
| A summary as the story memory | The first base was one rewritten summary | "The summary of the base is the method of a coding harness, and it does not fit a story generator" (map note, owner, 2026-11-14) | Memory entries are written from a scene and never rewritten |
| How far the engine's rules can go | The roadmap promised hard state and combat | "an LLM is an LLM so I'm not really sure how far we can go with this", 2026-12-11 | Optional game rules, tested before designed |

Two of these are open questions rather than decisions, and a future state should answer them: the Perspective and Tense
combinations that work, and how far a rule can bind the narration.

## Part 7: what he says about losing the thread

His own account of why this file exists, in order:

> "So the problem I have now is that I got somewhat distracted. I implemented part of the ticket
> .scratch/narrator-modes-and-options when am still on the guided-generations. I'm going to check in this work but wanted
> to pause work on this scractch map"

2026-08-29, `2026-08-29T19:01:31.937Z`. It is the first time he says it in the log.

> "I'm still having really thought on what to do after my inital ideas around so, as I've been bogged down in the
> details. So I'm looking for future state."

2026-12-12, `2026-12-12T00:17:03.559Z`.

The same message names the method he wants for this issue: what he asked issue 75 to do, with a "special agent (running on
fable xhigh)" and permission to think big and fantastical.

## Limits

- **Repo process is left out on purpose.** Agents, skills, tests, builds, reviews, guardrails and work records fill about
  two thirds of the extract and most of November and December. Their share is real and it is why the product record is
  thin in places. One line is enough for the biggest of them: he wants a repo where an agent's work is checkable, cheap
  to run and hard to fake, and he invests heavily in that because it is how the game gets built at all.
- **This file is the owner's view only.** It does not record what the agents proposed, what the research found, or what
  the family does. The maps and the reports hold that.
- **The logs start on 2026-08-11.** Ideas from before that date are in Part 1 only as far as the git documents record
  them. A question he asked an agent in April and did not write down is lost.
- **Quotes are voice transcriptions.** A wrong name in a quote is the transcription, not his mistake, and the notes in
  `~/.local/share/chronicler-evidence/future-states/` give the session id for every one.
- **Nothing here is a decision.** The decisions are in `VISION.md`, `PRODUCT.md`, `CONTEXT.md` and the maps.
