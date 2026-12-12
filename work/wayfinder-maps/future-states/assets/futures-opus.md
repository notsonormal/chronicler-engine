# Future states of Chronicler Engine (Opus)

Step 2 of [Explore future states of Chronicler Engine](../../../issues/closed/79-task-explore-future-states-of-chronicler-engine.md) (issue 79). Written 2026-12-12 by an explorer on Claude Opus 5.5. A second explorer writes the same kind of report on another model. I did not read it.

**How to read this report.** Every scene, future and option is a proposal, not a claim. A claim about the engine, the family or the models has a label: **known** (I read or measured it, and the source follows), **inferred** (I draw it from known facts) or **guessed**. Costs, sizes and times are guessed unless a source measured them. The words come from `CONTEXT.md`. Where a future needs a word that does not exist yet, I mark it as a candidate word in quotation marks.

**What counts as covered.** Issue 75's 110 options (`../75-quantifier-and-fast-decisions/options.md`) and the game-rules map (`../../../wayfinder-maps/game-rules/map.md`) are covered. Where a future uses one of those options, I cite its id (A4, K2 and so on). The long list in section 4 holds only options that go beyond them.

## 1. Short answer

Six futures, each a different answer to "what is Chronicler":

1. **The House Keeps Time.** The 2026 roadmap finished: a World on a clock, Characters with schedules, things you hold, and endings. (From the owner's ideas.)
2. **The Flowchart.** A Game is a tree: go back to any Message, take another way, and carry what you learnt into the next branch. (From none of the four.)
3. **The Archive.** The story has already happened. The engine holds the truth, writes the evidence when you search, and judges your conclusion. (From none of the four. Away from the vision: the map of Rooms.)
4. **The Radio Play.** A cast of voices speaks the story, and you answer aloud, on a walk or in the car. (From the models. Away from the vision: the dashboard.)
5. **The Channel.** A World plays itself as a show. People watch, vote and start rumours, and the author is the showrunner. (From the family, Autoplay and a new audience.)
6. **The Household.** Friends share one Game over days, each with a Persona, and Autoplay plays for whoever is away. (From the audience, and from play-by-post games.)

The long list has 102 options beyond issue 75. Ten steps help in every future (section 5).

**The idea that surprised me most.** The engine already stores a branching story and shows it as a counter. Each Swipe holds its own Swipe state, and memory entries belong to the Swipe that wrote them (known, `CONTEXT.md`, `game_flow.md`). Only the rule that a swipe switch is refused on a Message that is not the last one (known, `docs/specs/swipe_switch.md`, 36.6) keeps a Game a line. So the Flowchart is less far away than it looks (inferred).

## 2. The starting points

**1. The owner's own ideas** (`owner-ideas.md`, read 2026-12-12). They suggest a world that keeps hard facts under soft prose: the deleted roadmap of 2026-04-12 promised a "Living Text Adventure" between Zork and SillyTavern, with inventory, health, quests, Characters on a clock and "the key actually appears in your `/inventory`" (known, owner-ideas Part 1). His most repeated themes are memory, who writes the player's turn, story quality, Characters and cards, and the dashboard (known, Part 4). What they hide: almost every idea is about *one* person playing *one* linear story with *text* in a *browser*, and the idea with the largest consequence, a release to other players, has four messages (known, Part 4). Two habits also shape them. He builds the instrument before the feature (Autoplay, then evals), and he wants the player to keep the whole story (known, Part 4). Both are good, and both keep the attention on the tuner, not on a stranger who plays.

**2. Where models are going.** It suggests that cost and speed stop being the limit for text. On the OpenRouter model list of 2026-12-12, DeepSeek V4.1 Flash costs $0.05 per million input tokens and $0.48 per million output tokens with a context of 1,048,576 tokens, and Qwen4 35B A3B costs $0.024 and $0.144 (known, measured from `https://openrouter.ai/api/v1/models`, 2026-12-12). A decision model, Jev, answers typed questions in a median of 0.24 s (known, `work/wayfinder-maps/game-rules/map.md`, Notes, from the measurements in `prompt-evals/assets/jev.md`). Image, video and voice output are on the same list: 14 entries give images (three of them are OpenRouter's own routers), 2 give video (Gemini Omni 1.1 and 1.2 Flash), and 4 give audio, two of them music (Lyria 3) (known, same fetch). So a whole Game of a few hundred Messages fits in one context, a Narration costs about a tenth of a cent (guessed: 20,000 tokens in and 600 out at the V4.1 Flash prices), and pictures, voices and short clips are a call away. What it hides: cheap tokens do not fix the owner's main complaint, that the story "feels super AI" (known, owner-ideas Part 3), and a longer context does not make a model keep a fact. Speed and media change what play *feels like*. They do not decide what play *is*.

**3. The family.** It suggests breadth. Marinara Engine v2.5.3 now has three chat modes (Conversation as Discord-style DMs, Roleplay, Game with a Game Master, party, quests and combat), a catalogue of downloadable agents (trackers, a Narrative Director, an Echo Chamber of fake viewers, audio and video calls, 2D and 3D avatars that talk), mini-games against Characters (chess, poker, UNO), whole "apps" built on the Characters (a social feed, a virtual pet, an otome game, a co-written book), optional multiplayer, a phone app, image, video, voice and music connections, and decision models (known, Marinara Engine README, `https://raw.githubusercontent.com/Pasta-Devs/Marinara-Engine/main/README.md`, read 2026-12-12). SillyTavern 1.19 (2026-09-14) and 1.19.1 (2026-11-19) are mostly providers, World Info and security fixes, one of them for scripts that ran from a Character card (known, GitHub releases API, read 2026-12-12). AI Dungeon remains a free text adventure with community scenarios, an app and a Steam version; its latest update, "Gauntlet", is about "brutal trials where player choices carry sharper consequences" (known, `https://aidungeon.com/gauntlet`, read 2026-12-12). What it hides: the family grows by adding *more things beside the chat*. None of them makes the *structure* of a story different. Chronicler copying that breadth would make it a smaller Marinara Engine (inferred).

**4. The audience** (`PRODUCT.md`, read 2026-12-12). It suggests a split: one author now, who plays and tunes as equals, and later strangers, who play first. It also fixes a local install with no accounts, a desktop browser first, and a long reading session (known). What it hides: it names only people who *play* or *tune*. A person who *watches*, a person who *writes a World for others*, a group of people who play *together*, and a person who plays *without a screen* are all absent. It also hides time: every Game is a sitting at a desk, never ten minutes on a bus or one Message a day.

**Where the escape came from.** Two of the six futures start from none of the four: one from branching and time-loop games (Detroit: Become Human, the Zero Escape series, Majora's Mask, Outer Wilds), one from games where the story has already happened and the player reads it (Her Story, Return of the Obra Dinn, Heaven's Vault). A third future comes partly from play-by-post forums and tabletop play, which are also outside the four.

## 3. The futures

Six futures, from the nearest to the farthest from today. Each is whole: it says what the product *is*, not only what it adds. They can mix, and section 5 names what they share.

### Future 1: The House Keeps Time

**In one sentence.** The roadmap of April 2026, finished: the World runs on a clock, the Characters live by their own plans, and hard facts (time, places, keys, endings) hold the prose in place.

**A scene of play.** A Thursday evening, about a year from now. The author opens his Redmist Game. Above the story, a thin line says "Day 3 · late evening · the hall". Under it, a second line that did not exist before, "Elsewhere": "A light is on in the study. Someone is playing the piano in the guest wing."

He types "wait in the hall until Gabriella goes to bed". The engine does not write one long Narration. It moves the story clock forward in steps, and at each step it checks the schedules that the author wrote for the Characters. At 22:50 it stops, because something happened in the Persona's Room: Lisette crosses the hall with a tray for the guest wing. The Narration starts there. Julian follows her and sees Gabriella take a small brass key from the tray.

Later he tries the study door. The inventory beside the portraits lists his phone, his wallet and the archive key that Jezebel gave him on day 1. The narrator writes that the archive key does not turn in this lock, because the engine checked the command before the Narration (E5, E6) and told the narrator that the act fails. The study opens two days later, when Lisette, who trusts him now (A4), lends him the brass key.

On day 7 of the story the Game reaches one of the four endings that the author declared (K2): "The will stands." A closing page, the Chronicle, shows the week as a short illustrated book: one picture and one paragraph for each day, the secrets he learnt, the ones he never found, and the two endings that were still open on day 5.

**What is different from today.**

- Time is state. Today the engine has no story clock (known, owner-ideas Part 1, "the missing story clock"). Here the clock moves, and the player can ask it to move ("wait until", "sleep", "spend the afternoon in the library"). A wait is a new kind of Action that the engine plays forward in steps, not one Narration.
- The Characters are elsewhere, and they have business. They follow schedules (G8) and goals (J1, J2), and they come to the Persona when their goal needs him (B8).
- The Persona perceives what happens next door: the "Elsewhere" line shows sounds, lights and voices from the Rooms beside his (new, beyond A11 and H5).
- Things exist. A key can be given, lost, locked away (A5, G2, G10). The roadmap promise "the key actually appears in your `/inventory`" is kept (known, owner-ideas Part 1).
- A Game ends, and its end is a page worth keeping: the Chronicle (new, beyond K2).

**What `VISION.md` would say.**

> Chronicler is a living text adventure. Its World keeps time.
> The Characters live by their own plans, also when the Persona is not there.
> The engine keeps the facts of each Game: the time, the places, the things and the people. The narrator writes inside those facts and never against them.
> A Game can end, and its ending is something to keep.

**What it would take.**

- *Engine (inferred):* a story clock (A2), a Room for each Character (A11) and schedules (G8), things held and placed (A5, G10), exits and locks (G1, G2), the command check (E5, E6), endings (K2), a "wait" Action that runs a series of short steps, and the "Elsewhere" line. Most of the parts are in issue 75. What is new is the clock as the spine that they all hang on, and the wait Action.
- *World data (guessed):* about three times the data of Redmist today: a schedule and a goal for each Character, a list of things with their places, the endings and their conditions. The author needs the card editor (open map `character-and-persona-editor`) and a schedule editor.
- *Models (inferred):* the narrator as today, plus decision calls after each Narration (I1, I2). The wait Action calls the narrator only when the Persona's Room changes, so a wait of a story hour costs one or two Narrations.
- *Cost and time of play (guessed):* about $0.002 a Job on V4.1 Flash with the decision calls, and under one second more per Job when the questions go in one request (I2).

**Risks, and what would make it fail.**

- The author does not want to write schedules. A World with no schedules plays like today, so the feature must earn its data (guessed).
- The prose drifts from the facts in a long Game, and the player loses trust in the facts. A state panel with a hand edit (H1) is the repair path, and the owner already asks for it (known, owner-ideas Part 3, item 8 of the eight ideas).
- It becomes book-keeping. The owner says that most stories are not mysteries (known, game-rules map Notes). A romance in Redmist needs the clock and the schedules more than the keys.
- "An LLM is an LLM" (known, owner, game-rules map Notes): the narrator may still write that the door opens.

**The five chosen differences.** Keeps all five, and makes the first two stronger: the World is more authored, and the engine keeps more of the state.

**Starting points.** The owner's own ideas: the roadmap of 2026-04-12 (time and schedules, items, hard logic), Part 5 (items that nothing reads), and his eight ideas of 2026-12-11.

### Future 2: The Flowchart

**In one sentence.** A Game is a tree, not a line: the player sees every path he took, returns to any Message to take another way, and carries what he learnt from one path into the next.

**A scene of play.** A released player, about eighteen months from now, plays *Death Flag: Your Family's Full of Villains*. The World says that "in every route and every ending" the fate of House Blackwood is "trials, exile and death" (known, `data/worlds/death_flag/world.json`). Her Persona is a Blackwood daughter who remembers that this world is a game.

Beside the story, where the location picture used to be, there is a flowchart. The trunk starts at "The entrance ceremony of the Académie". It splits three times. Two branches end in red cards: "Executed. Act II" and "Exiled to the northern border. Act III". Each red card has a short closing Narration that the engine wrote when the branch reached that ending. A counter says "Endings found: 2 of 9. 4 are hidden."

She clicks a node on the second branch, "Tea with Princess Chevillon", and starts a new branch there. Above the Action box, a short list says "You remember from other branches": "Damascus reports to Lucian every fourth night." "The barley ledger is in the chapel." The narrator knows that the Persona remembers these things, and it also knows that Chevillon does not. So when the Persona speaks of the ledger, Chevillon goes silent and studies her, and in the next Narration she asks how a duke's daughter knows the price of barley in the west.

The branch reaches a gold card, an ending that the World hides: "The Thorns turn." She opens the flowchart in full screen and sees, for the first time, where her four attempts parted and where they joined again.

**What is different from today.**

- Branches exist at every Message. Today a swipe switch is refused on a Message that is not the last one (known, `docs/specs/swipe_switch.md`, Scenario 36.6), so a Game is a line with alternatives only at its end. Here a Retry or a new Action on an earlier Message starts a new branch and keeps the old one.
- The engine already has half of the structure. Each Swipe holds its own Swipe state, and memory entries belong to the Swipe whose Job wrote them (known, `CONTEXT.md` and `docs/diataxis/reference/game_flow.md`). So each branch already has its own state and its own memory, and the change is to let a branch start earlier and to show the tree (inferred).
- Knowledge crosses branches. The Game keeps one list of what the Persona carries from branch to branch. The narrator sees it with a rule: the Persona knows, the Characters do not. This list is new, and it is the game: you learn the World by dying in it.
- A World can be written as a fate to escape. The author declares the "fixed events" that happen in every branch unless the player stops them (the coup on the night of the ball), the endings (K2), and which endings are hidden.
- Autoplay explores. "Play this branch forward from here for 10 Cycles" makes a grey branch that the player can read, keep or delete (beyond K6, which shows a line about three futures before a choice).

**What `VISION.md` would say.**

> Chronicler is a game of many paths through one World.
> A Game is a tree. The player can go back to any Message and take another way.
> The engine keeps the state of every branch, and what the Persona carries between branches.
> A World can be a fate, and the game is to find the way out.

**What it would take.**

- *Engine (inferred):* a parent link for each Message, so the story is a tree; a branch start on any Message; the story window and the history space of one branch; the carried-knowledge list and its rule in the prompt; the flowchart view; named nodes (one short call writes a node title of four words); endings (K2) and fixed events (needs a story clock, A2).
- *World data (guessed):* endings with conditions, some marked hidden; fixed events with a time; an optional "loop" rule (the Persona wakes on the morning of day 1 after each death, as in Majora's Mask). Death Flag has no Triggers today (known, game-rules map Notes), so it would be the World to write first.
- *Models (inferred):* nothing new. The narrator must keep the line between what the Persona knows and what the Characters know, which is close to the secrets rule of a card (A7).
- *Cost and time of play (guessed):* each branch costs as much as a linear Game of its length. A player who finds 9 endings may play 4 to 6 times the Narrations of one linear Game, about $1 to $3 at V4.1 Flash prices for a long World.

**Risks, and what would make it fail.**

- The branches feel the same. Side by side, two branches show the sameness of a model's prose more clearly than one line does. That is the owner's main complaint, "it also feels super AI" (known, owner-ideas Part 3), made visible (guessed).
- The narrator leaks carried knowledge to the Characters. That breaks the main rule of the future.
- The endings depend on rules that the game-rules map has not designed yet (known, that map's Not yet specified).
- A tree is hard to read on a phone (guessed).

**The five chosen differences.** Keeps all five. It changes the second one from "the state of each Game" to "the state of each branch, and what crosses branches". Autoplay changes from a game mode to an explorer of branches.

**Starting points.** None. It comes from the flowchart of Detroit: Become Human, the flowcharts of the Zero Escape series and 428: Shibuya Scramble, the three-day loop of Majora's Mask, the knowledge loop of Outer Wilds, the "return by death" of the Re:Zero novels, and the "Loom" tree interfaces of the base-model community (all from memory, not checked in this run). The one link to the engine is a fact about it: the Swipe state.

### Future 3: The Archive

**In one sentence.** The story has already happened: the engine holds the hidden truth, writes the evidence when the player asks for it, and judges what the player concludes.

**A scene of play.** A friend of the author, about eighteen months from now, opens a World called *The Redmist Papers*. There is no Persona walking through Rooms. The Game tab is a desk: a search box, a stack of opened papers, and a cork board.

He types "will". Six results come back, by title and date only: a letter from the family lawyer dated 14 March, a page of Bernard's diary, a text message from Jezebel to a number with no name, a police note about a break-in at the archive, the transcript of a voice memo, and a photograph of the study desk. None of them existed a moment ago as text. The engine made the list from the hidden case file that it wrote when the Game started, and it writes each document when he first opens it, from that case file.

He opens the diary page and the text message, pins both to the board, and draws a line between them: "Jezebel knew about Julian before the will was read." A small tick appears on the line. The connection is true in the case file. He does not learn more than that.

He can also question a Character. Lisette answers as in a statement to the police. She lies where her card's `secrets` tell her to, and the lie contradicts the voice memo he opened an hour ago. On the last evening he writes his conclusion in his own words. The engine compares it with the case file and writes the epilogue: what really happened in the house that month, what he got right, and the one document he never opened, which would have told him.

**What is different from today.**

- The Action is a search, a question or a link, not a move or a line of speech. The Persona is a reader.
- The hidden truth is state that the player cannot see and the model must never break. The owner already wants a setup chosen at Game start, "pick the murderer or something" (known, owner-ideas Part 3), and the game-rules map lists it as not yet specified (known).
- Each opened document is a Message with one Swipe. A Retry makes no sense: a document is a fact once written.
- The map of Rooms matters little. Places are what the documents mention.
- It also fits stories that are not mysteries, which the owner says are most stories (known, game-rules map Notes): a family history told through letters, a love affair found in a box of postcards, the last week of a ship told through its log.

**What `VISION.md` would say.**

> Chronicler is a game of reading. The story of a World has already happened.
> The engine holds the truth. The model writes the evidence. The player finds out what happened.
> Archive is a Narrator Mode beside Novel and Interactive Fiction.

**What it would take.**

- *Engine (inferred):* a case file written at Game start and hidden from the player; an index of documents made with it (titles and dates first, text when opened); a check of each new document against the case file (close to C5 and F7, but against a hidden truth instead of a visible state); the board of pins and links, with a true-or-false check on each link; questioning as a mode; an accusation judge, with several decision models voting (I9).
- *World data (guessed):* the shape of the case, not the truth: the cast, their motives, the possible culprits or the possible secrets, the kinds of documents the World has (letters, logs, police notes), and the period.
- *Models (inferred):* a strong model writes the case file once. A cheap model writes each document. A decision model checks each document and each link.
- *Cost and time of play (guessed):* $0.05 for the case file, then about $0.001 a document; a Game of 60 documents is well under $0.50.

**Risks, and what would make it fail.**

- One contradiction between two documents breaks the game, because the player is looking for contradictions.
- The case file is unfair or dull. Writing a fair puzzle is a skill that models may not have (guessed).
- The future drops the Persona as an actor, which is most of what the family is about (inferred).

**The five chosen differences.** Away from the vision: it drops most of the first one, the map of Rooms (the World is a cast and a case, not a map), and it changes the third one, by adding a third Narrator Mode. It keeps the second one and makes it the centre: the engine keeps a truth that the model must serve. Autoplay becomes "the detective plays alone" and the player watches, which is less useful.

**Starting points.** None. It comes from Her Story and Telling Lies (search a database of clips), Return of the Obra Dinn (deduce what happened from fixed scenes), Heaven's Vault (translate and connect), and epistolary novels such as *Dracula* (all from memory, not checked in this run).

### Future 4: The Radio Play

**In one sentence.** Chronicler is played by voice: a cast of voices speaks the story, the player answers aloud, and a Game goes with him on a walk, in the car or into the kitchen.

**A scene of play.** An evening, about a year from now. The owner walks the dog with earbuds in. He says "Continue Redmist." A narrator's voice says "Day 4. Rain on the conservatory glass." Under it, faint rain and a clock. Then Carla, in the low, clipped voice that her card names: "You're up early."

He says "Ask her what she knows about Jezebel's foundation." About a second later Carla answers, while the rest of the Narration is still being written. He says "Options," and a softer voice reads three. He picks the second by saying "two." At one point Carla's answer sounds wrong for her, and he says "again". The engine makes a new Swipe and Carla says it a different way.

At home, the Game tab shows the whole walk as text. Each Message has a play button, and a small mark shows the Messages that he heard but never read. That night he starts an Autoplay run of 30 Cycles. The next morning, on the train, he listens to it as an episode: "Redmist, episode 12", 25 minutes, with a short recap at the start that the engine wrote from the memory entries.

**What is different from today.**

- Speech in and speech out. Each Character has a voice, and the narrator has one. Rooms can have a sound bed: rain, a crowd, a fire.
- Streaming is required, not a nice extra. Today each call sends `"stream": false` (known, owner-ideas Part 5, and pending 30). A voice that waits ten seconds is not a conversation (guessed).
- The Narration is written for the ear: shorter sentences, clear speaker turns, no visual-only description. That is a prompt preset, much like the presets of each Narrator Mode today (inferred).
- Interactive Fiction mode fits voice best, because a spoken Action is short (inferred).
- The phone becomes the main device. `PRODUCT.md` says "desktop first, phone later" (known).
- Autoplay gets a second use: an episode to listen to.

**What `VISION.md` would say.**

> Chronicler is a story that you hear and answer.
> Each Character has a voice. The player speaks an Action, and the story answers in a second or two.
> A Game goes where the player goes. The dashboard is where the author reads, tunes and fixes.

**What it would take.**

- *Engine (inferred):* streaming of the Narration (pending 30); text to speech for each speaker, which needs the Narration split by speaker (a script, or a decision call over each line); speech to text for the Action; spoken words for the controls (again, options, guide, stop); a phone screen that is a big button and the last line; a way for the phone to reach the server at home, because a release stays a local install (known, `PRODUCT.md`).
- *World data (guessed):* a voice for each Character and for the narrator, a sound bed for each Room, and music for some scenes (K10 picks it).
- *Models (known and guessed):* four models on the OpenRouter list give audio output, among them `openai/gpt-audio-mini` at $2.40 per million audio output tokens, and two Lyria 3 music models (known, fetched 2026-12-12). I did not check the number of audio tokens per minute of speech, so the cost of an hour of speech is unknown. A local speech model is possible, and I did not check which one is good in December 2026 (I don't know).
- *Time of play (guessed):* the first word must come within about 1.5 s of the end of the player's sentence, or it feels like a phone call with a delay.

**Risks, and what would make it fail.**

- Voices that sound synthetic make the "feels super AI" complaint (known, owner-ideas Part 3) worse, not better (guessed).
- A long Narration is tiring to hear. The narrator must write less.
- The phone reaching a server at home is a setup task that a stranger may not manage (guessed).
- The author must still tune on a screen, so the tuning work does not get smaller. Voice adds a new thing to tune: which voice fits which Character.

**The five chosen differences.** Away from the vision: it drops the fifth one for the player, "the game is played in a dashboard". The dashboard stays for the author. It keeps the World, the state, the modes and Autoplay (which becomes an episode to hear).

**Starting points.** Where models are going (voice output, streaming, cheap fast narration), with the owner's unbuilt streaming idea (Part 5). The family already ships text to speech and calls with Characters (known, Marinara Engine README, read 2026-12-12), so the family is a second source.

### Future 5: The Channel

**In one sentence.** A World plays itself as a running show: people watch it, nudge it and vote on it, and the author is the showrunner who writes the season.

**A scene of play.** About eighteen months from now. A viewer opens a link on her laptop: "Redmist. Season 2, episode 7. Live." The story appears line by line, with the portraits of the Characters present beside it. An Autoplay run plays a Cycle every two minutes.

Under the story there is a vote: "What does Julian do at Gabriella's door? Knock. Listen. Walk away. 41 s left." The vote picks the Option for the next Cycle. Under the vote there is a second control: "Start a rumour". She types "someone saw Carla at the harbour at midnight". If enough viewers back the same rumour before the next scene, it goes to the narrator as a Guided Generation.

The author is in his own dashboard. He sees the same story, and beside it a showrunner view: the open threads, the endings still possible, the Cycles left in this episode, and the rumours that viewers are backing. Between episodes he writes the beats of the next one in a few lines. At the end of each episode the engine writes a recap and a "previously" for the next one from the memory entries. People who missed the live show read the episode as a chapter, with the votes shown in the margin.

**What is different from today.**

- An Autoplay run lives for a season. Today a run lives in memory, and a restart ends it (known, pending 03).
- The run has episodes, ends at a story event (D1, D8) and builds to a cliffhanger (beyond D4, which paces tension but does not aim at an end of episode).
- People who watch are a new kind of user. `PRODUCT.md` names only the author and later players (known).
- The inputs of an Autoplay run come from a crowd: votes pick Options, and backed rumours become Guided Generations.
- The engine serves a page for viewers, beside the dashboard.

**What `VISION.md` would say.**

> Chronicler can run a World as a show.
> Autoplay plays the Persona, and the people who watch steer it between Cycles.
> The author is the showrunner: he writes the World and the beats, and he can step in at any time.

**What it would take.**

- *Engine (inferred):* Autoplay runs that survive a restart and have a history (pending 03); episodes as Budgets in story units (D8); a public read-only page for viewers that works on a phone; votes over the Options of the next Cycle; rumours that viewers back; recaps from memory entries; a showrunner view.
- *World data (guessed):* beats for each episode, written as short lines by the author; a season arc as a few endings (K2).
- *Models (inferred):* a cheap narrator for most Cycles, and the strong one for the climax of an episode (I5).
- *Cost (guessed):* about $0.05 to $0.20 for an episode of 20 to 30 Cycles at V4.1 Flash prices. A show that runs all day costs a few dollars a day.
- *Hosting (inferred):* a show needs viewers who can reach it. That breaks "a release stays a local install with no accounts" (known, `PRODUCT.md`), unless the show is a watch party on a home network, or the engine exports each episode as static pages.

**Risks, and what would make it fail.**

- Autoplay stories still "don't really make sense" (known, owner, 2026-12-06, owner-ideas Part 3). Viewers leave faster than a player does.
- Viewers type things that must not go to the narrator. Rumours need a filter (a decision call is enough to start, guessed).
- Few people watch. A show with no viewers is a long Autoplay run with extra parts (guessed).
- The family has a simulated audience, Marinara Engine's Echo Chamber agent (known, `docs/external_applications/marinara_engine.md`), and no real one. That may mean nobody asked for this, or that nobody has tried (I don't know).

**The five chosen differences.** Keeps the World and the state. Makes Autoplay the centre of the product. Changes the fifth one: the dashboard splits into a showrunner view and a viewer page. Away from `PRODUCT.md` more than from `VISION.md`: it needs a reachable server.

**Starting points.** The owner's Autoplay idea ("an interesting game mode itself", known, owner-ideas Part 3), the family (Marinara Engine's Echo Chamber), and the audience, with a kind of user that `PRODUCT.md` does not name.

### Future 6: The Household

**In one sentence.** Several people share one Game, each plays a Persona, and Autoplay plays for whoever is away.

**A scene of play.** Four friends play *Death Flag* over two weeks. Each plays one Blackwood child. On Monday evening Ana writes her Action on her phone during dinner: her Persona slips out of the ball to follow the second prince. The round stays open until 22:00 or until all four have acted.

At 22:00 Ben has not written. Autoplay plays his Persona for this round, in his manner: it read his last Inputs, and he always makes his Persona joke at the worst time. A grey mark on his part says "played for Ben". The Narration then answers all four Actions in one scene. The next morning Ben reads what "he" did. He can accept it, or ask for his part again, and the others see a small vote: "Ben wants to redo his part. Allow?"

Each player sees one private line that only her Persona knows: "You know that Lucian's ledger is under the chapel floor." The narrator keeps each secret with its owner until that Persona speaks it.

On Saturday the four sit at one table with the Game on the television. They play live for two hours, and the round closes when all four have spoken. The narrator's voice comes from the television (Future 4).

**What is different from today.**

- A Game has more than one Persona. Today a Game is "one play of a World by one Persona" (known, `CONTEXT.md`). K5 lets two Personas play in an Autoplay run while the player watches; this future has several humans, and Autoplay fills only the empty seats.
- Rounds replace the single Action. A round closes at a time or when every Persona has acted.
- Each player has a view that shows her secrets and not the others'.
- Autoplay becomes a stand-in for one Persona, and it plays in the manner of the person it stands in for.
- A Game runs over days, so the engine tells a player when the round has closed.

**What `VISION.md` would say.**

> Chronicler is a game that a group can play in one World.
> Each player has a Persona and her own secrets. The narrator answers the whole group in one scene.
> Autoplay plays the Persona of a player who is away, and that player can take her part back.

**What it would take.**

- *Engine (inferred):* Games with several Personas; rounds; a view for each player; secrets for each Persona; Autoplay for one seat; a host and join link with no accounts (a code in the link, guessed); a notice when a round closes; a fair share of the scene for each Persona (close to D10, applied to Personas).
- *World data (guessed):* Scenarios for several Personas, with a starting Room and a secret for each.
- *Models (inferred):* the narrator must weave four Actions into one Narration. That is a harder prompt than today, and it is worth an eval before any build (the open map `prompt-evals`).
- *Cost and time of play (guessed):* about the same cost a round as a Job today, with longer Narrations. A Game runs for days.

**Risks, and what would make it fail.**

- One player gets the spotlight every time (guessed). Groups break on fairness.
- The host's computer must be on and reachable for the others. That strains the local install with no accounts (known, `PRODUCT.md`).
- The slow rhythm kills the story. Play-by-post games often stall (guessed).
- The owner plays alone today, and no message of his asks for group play (inferred, owner-ideas has no such theme).

**The five chosen differences.** Keeps the World, the state and the modes. Changes Autoplay from a mode to a stand-in for a seat. Changes the dashboard: each player has a player view, and the host keeps the tuning tabs. It is away from `CONTEXT.md` (one Persona for each Game) and from `PRODUCT.md` (one user), more than from `VISION.md`.

**Starting points.** The audience (other players, after a release), and none of the four for its shape: play-by-post forums, Diplomacy's orders that resolve together, and a table of friends with a game master (from general knowledge, not checked in this run). The family has a first step: Marinara Engine's optional multiplayer, with private shared sessions (known, README, read 2026-12-12).

## 4. The long list

102 options, in ten groups. None of them repeats an option of issue 75. Where an option builds on one, it names the id. The futures are numbered as in section 3: 1 The House Keeps Time, 2 The Flowchart, 3 The Archive, 4 The Radio Play, 5 The Channel, 6 The Household. "All" means that the option helps in every future. Every size is guessed: small is days of work, medium is weeks, large changes the shape of the engine.

### 4.1 The shape of a story and its time

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F1 | **Branch from any Message.** A Retry or a new Action on an earlier Message starts a branch, and the old line stays. Today only the last Message can change Swipe (known, `docs/specs/swipe_switch.md`, 36.6). | 2, 1, 5 | Large |
| F2 | **The flowchart.** A view of the branches of a Game, with a four-word title for each node and a mark for each ending. | 2 | Medium |
| F3 | **What the Persona carries.** A list of what the Persona remembers from other branches. The narrator knows that the Characters do not. | 2 | Medium |
| F4 | **Loop Worlds.** At a death or at a set hour, the Game returns to a checkpoint, and the World plays the same unless the Persona changes it. | 2, 1 | Large |
| F5 | **Fixed events.** The author declares what happens at a set time in every branch unless the Persona stops it: the coup on the night of the ball. Needs a story clock (A2). | 1, 2, 5 | Medium |
| F6 | **Bookmarks.** The player marks a Message "come back here" and jumps to it later. | 2, 1 | Small |
| F7 | **The wait Action.** "Wait until Gabriella goes to bed", "sleep", "spend the afternoon in the library". The engine plays the clock forward and stops when something happens in the Persona's Room. | 1 | Medium |
| F8 | **The montage.** "Train with Carla every morning for a week" gives one short Narration that covers the week and changes the state once. | 1, 5 | Small |
| F9 | **The Chronicle.** A finished Game gets a closing page: one picture and one paragraph a story day, the secrets found and missed, the endings that were still open. Beyond K2's closing page, it is a thing to keep and to share. | 1, 2, 5 | Medium |
| F10 | **The canon branch.** The player marks one branch as the true story, and the book export follows it. The other branches stay as drafts. | 2, 5 | Small |
| F11 | **Years later.** After an ending, a short epilogue for each Character met: where each one is ten years on. | 1, 2, 5 | Small |
| F12 | **Chapters that the player closes.** The player ends a chapter and names it. The memory writer uses the border, and the story log shows the title. H6 makes chapters from detected scenes; this one is the player's. | 1, 4, 5 | Small |
| F13 | **A sequel Game.** A new Game in the same World starts from the end state of an old one: the trust, the things held, the Rooms added. | 1, 5 | Medium |
| F14 | **The pace control.** A setting from "slow" to "fast" says how much story time a Narration covers. | 1, 4 | Small |
| F15 | **A flashback.** The player plays a scene from the Persona's past. It adds to the memory and changes no Room. | 1, 2 | Medium |
| F16 | **Generations.** A Game spans decades. When the Persona dies or grows old, the player goes on as an heir, and the World remembers the parent. Redmist and Death Flag are both family stories. | 1, 2 | Large |

### 4.2 New ways to play

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F17 | **Archive mode.** A third Narrator Mode: the Action is a search, and the results are documents. | 3 | Large |
| F18 | **A hidden timeline at Game start.** The engine writes the whole truth of the story when the Game starts: who did what, when and why. The game-rules map lists "a setup chosen at Game start" as not yet specified; this is the full version. | 3, 1, 2 | Medium |
| F19 | **The board.** The player pins documents and draws links. The engine says only whether each link is true. | 3 | Medium |
| F20 | **The statement.** The Persona questions one Character in a formal frame, and the answers go on a record that the player can quote back. | 3, 1 | Medium |
| F21 | **The accusation.** The player writes a conclusion in his own words. The engine compares it with the truth, by a vote of models (I9), and writes the reveal. | 3, 1 | Medium |
| F22 | **Letters.** The Persona writes a letter to a Character. The answer comes as a letter some story days later, and the wait is part of the play. | 3, 6, 1 | Medium |
| F23 | **The Persona's phone.** Characters text the Persona between scenes, and the texts are Messages of the Game. Redmist's opening already has Carla ask for Julian's phone (known, `data/worlds/redmist_estate/world.json`). | 1, 6 | Medium |
| F24 | **Director mode.** No Persona. The player gives stage directions to the Characters, and the narrator writes the scene. | 5 | Small |
| F25 | **Play a Character for a scene.** The player takes one Character for a scene, and Autoplay plays the Persona meanwhile. Today the Persona is fixed for the life of a Game (known, `CONTEXT.md`). | 2, 6 | Large |
| F26 | **Two Personas, one player.** The player plays two Personas in turns, like the alternating chapters of a novel. K5 has two Personas in an Autoplay run; here the player holds both. | 1, 2 | Large |
| F27 | **Games inside the story.** A hand of cards, a game of chess or a duel with a Character, played as a real game. Its result enters the state. Marinara Engine has chess, poker and UNO against Characters, outside the story (known, README, read 2026-12-12). | 1, 6 | Medium |
| F28 | **Real puzzles.** The author writes a cipher, a combination or a riddle with an exact answer. The engine checks it, not the model. | 1, 3 | Small |
| F29 | **Hints.** The player asks for a hint, and the engine answers from the endings and clues without spoiling them. | 1, 2, 3 | Small |
| F30 | **An unreliable narrator.** A mode where the narrator has its own agenda and sometimes lies. The engine knows the truth, and the player wins by noticing. | 3, 2 | Medium |

### 4.3 The Persona and the player

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F31 | **A Persona that grows across Games.** A Persona belongs to no World (known, `CONTEXT.md`). It keeps a scar, a habit or a memory from each Game it finished, and brings it to the next. | 1, 2 | Medium |
| F32 | **A Persona made by questions.** At Game start the narrator asks the player five questions in the story's voice, and the answers make the Persona for this Game. | 1, 6 | Small |
| F33 | **The Persona's journal.** At the end of each story day, the engine writes a diary page in the Persona's voice. The player can read and edit it, and it feeds the memory. | 1, 4 | Small |
| F34 | **"Too AI" marks.** The player selects a sentence and marks it. The marks become a short style note for that Game, and a tuner can read them across Games. It aims at the owner's main complaint. | All | Small |
| F35 | **Content dials.** For a stranger: how dark, how violent, how much romance, as settings of a Game. | All | Small |
| F36 | **Lines and veils.** From tabletop safety tools: topics that never appear, and topics that happen off the page. | All, mostly 6 | Small |
| F37 | **"Previously".** When a player opens a Game after some days, a short recap from the memory entries comes first. | 1, 4, 5, 6 | Small |
| F38 | **Reading mode.** All controls hide, and the story reads as a page of a book, with page turns. | 1, 2, 5 | Small |
| F39 | **Taste across Games.** The player's marks and Swipe choices form a note of his taste, which every new Game gets. K9 picks between two presets; this learns from one person. | All | Medium |
| F40 | **The cost of a Game.** A Game shows what it has cost so far, and what a Narration costs on average. | All | Small |

### 4.4 Characters as people

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F41 | **A web between Characters.** Gabriella and Jezebel have their own relation, and it changes. A view shows it as a graph. A4 covers only the Persona and each Character. | 1, 5, 6 | Medium |
| F42 | **A voice for each Character.** The card names a voice, and the Narration is spoken in it. | 4, 6 | Medium |
| F43 | **Talk to a Character out of the story.** The player asks Carla, outside the story, what she thought of last night. Marinara Engine offers out-of-character chat (known, README). | 5, 1 | Small |
| F44 | **A casting pool.** The author writes archetypes with portraits. When the story needs a new person, the engine casts from the pool. G9 makes a card for a new person; the pool makes the person fit the World. | 1, 5 | Medium |
| F45 | **Character arcs.** The author writes stages for a Character ("cold", "testing", "loyal"), and the engine tracks the stage and shows it to the narrator. | 1, 5 | Medium |
| F46 | **Import cards from the family.** A SillyTavern or Chub card becomes a Character of a World. The owner's cards came from SillyTavern (known, owner-ideas Part 3). The card-format research is ticket 07 of `character-and-persona-editor`. | 1, 5, 6 | Small |
| F47 | **A model for each Character.** Carla speaks through one model and Gabriella through another, so their voices differ in the text. | 1, 5 | Medium |
| F48 | **A companion across Worlds.** Carla can follow the Persona into another World as a companion. | 1 | Large |

### 4.5 Worlds and the author

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F49 | **A World from a paragraph.** The author writes one paragraph. The engine drafts the Rooms, the Characters, a Scenario and the endings, and the author edits the draft. K7 grows a World by play; this drafts it before play. | 1, 3, 5 | Medium |
| F50 | **A World in one file.** The map, the cards, the images and the presets in one file that a stranger imports with one click. | All | Medium |
| F51 | **A library of Worlds.** A place outside the local install where authors share Worlds, like the card sites of the family. | All | Large |
| F52 | **Playtesters with a temper.** The author picks the reckless, the shy, the completionist and the romantic, and an Autoplay run plays each. D9 gives the report; this gives the testers. | 1, 2, 5 | Small |
| F53 | **Remix a World.** A player copies a World and changes one thing: "Redmist in 1925", "Redmist where Bernard is alive". | All | Medium |
| F54 | **Mini-stories.** A World form for a short Game of about 20 Messages, with one goal and two endings. The owner suggested a "separate mini-story" for a dating sim (known, owner-ideas Part 3). | 1, 2 | Small |
| F55 | **Genre kits.** A new World starts from a kit (mystery, romance, survival, court intrigue) that brings its rules, endings and presets. | 1, 2, 3 | Medium |
| F56 | **The World bible.** One page shows the facts, the Characters, the secrets and the Triggers of a World, and a model marks the places where two of them disagree. | 1, 3 | Medium |
| F57 | **Play in another language.** A World written in English plays in Japanese or French, with the names kept. | All | Small |
| F58 | **Worlds that link.** The Persona leaves Redmist for the harbour of Islaport, which is a World of its own, and comes back. | 1 | Large |
| F59 | **An author's companion.** A chat beside the World editor that writes cards, Triggers and endings from a short request. Marinara Engine's "Professor Mari" drafts lorebooks and themes (known, README). | All | Medium |

### 4.6 Sight and sound

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F60 | **Speak the Action.** The player speaks, and the engine writes the Input. | 4, 6 | Medium |
| F61 | **A sound bed for each Room.** Rain on the conservatory, the kitchen's clatter. | 4, 1 | Small |
| F62 | **A storyboard.** One picture for each scene or chapter, in a strip above the story. Marinara Engine has a Storyboard agent (known, README). K11 draws a new Room; this draws a moment. | 1, 5 | Medium |
| F63 | **Clips.** A five-second video from the picture of a key moment or an ending. Two models on the OpenRouter list give video (known, fetched 2026-12-12). | 5, 1 | Medium |
| F64 | **Comic mode.** The Narration shows as panels with speech balloons. | 5 | Large |
| F65 | **Visual novel display.** The portraits stand in front of the Room picture, and the story shows one line at a time. Marinara Engine has it (known, README). | 1, 2 | Medium |
| F66 | **A map with fog.** The map is drawn as the Persona explores it, and the unknown parts stay dark. H5 shows the map; this hides what the Persona has not seen. | 1 | Medium |
| F67 | **A printed book.** A Game exports as an EPUB or a PDF, with chapters and pictures. | 1, 2, 5 | Small |
| F68 | **An episode to hear.** An Autoplay run exports as an audio episode with voices and music. | 4, 5 | Medium |

### 4.7 Watching and sharing

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F69 | **A page for viewers.** A live, read-only page of a Game, which works on a phone. | 5 | Medium |
| F70 | **Viewers vote.** The viewers pick the Option of the next Cycle. | 5 | Medium |
| F71 | **Rumours.** Viewers back a short line, and the most backed line goes to the narrator as a Guided Generation, after a filter. | 5 | Medium |
| F72 | **Episodes and seasons.** An Autoplay run is cut into episodes that end on a story event (D1, D8) and a season that ends on an ending (K2). | 5, 4 | Medium |
| F73 | **The showrunner view.** The author sees the open threads, the possible endings, the Cycles left and the backed rumours, and he can write the beats of the next episode. | 5 | Medium |
| F74 | **Share a moment.** One Narration as a card with its picture, to send to a friend. | 5, 1 | Small |
| F75 | **A commentator.** A second voice comments on an Autoplay run like a reader in the margin. It is a real reader for one, not Marinara Engine's simulated chat. | 5 | Small |
| F76 | **Two runs side by side.** Two Autoplay runs from the same start, shown in two columns. It is a way to watch and a way to tune. | 2, 5 | Small |
| F77 | **The terrarium.** A World left running for weeks at a slow pace. The player looks in now and then, like at an aquarium. | 5 | Large |

### 4.8 Playing together

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F78 | **Several Personas in one Game.** | 6 | Large |
| F79 | **Rounds.** A round closes at a set time or when every Persona has acted. | 6 | Medium |
| F80 | **A view for each player.** Each player sees her own secrets and not the others'. | 6 | Medium |
| F81 | **An empty seat.** Autoplay plays the Persona of a player who is away, in that player's manner, and marks what it played. | 6 | Medium |
| F82 | **Join by link.** A friend joins with a link and a code, with no account. | 6, 5 | Medium |
| F83 | **Table mode.** One big screen and one voice; the players speak in turn. | 6, 4 | Medium |
| F84 | **A friend plays a Character.** In the author's Game, a friend takes Carla, and the narrator plays the rest. | 6 | Large |
| F85 | **A human game master.** The narrator drafts each Narration, and a human approves or edits it before the players see it. | 6 | Medium |
| F86 | **A second screen.** The phone shows the Persona's things, phone and map while the television shows the story. | 6, 1 | Medium |

### 4.9 Time outside the Game

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F87 | **Real time.** The story clock follows the real clock: a day in Redmist is a real day. | 1, 6 | Large |
| F88 | **Letters between sessions.** A Character writes to the Persona while the player is away, and it waits in the Game when he comes back. K12 plays the World forward; this sends the player something. | 1, 6 | Medium |
| F89 | **A scene a day.** One short scene each day, like a newspaper serial. | 4, 5 | Small |
| F90 | **A phone layout.** `PRODUCT.md` wants it, and it is not built (known). | All | Medium |
| F91 | **Go on anywhere.** The Game goes on on the phone where the desktop stopped. | 4, 6 | Medium |
| F92 | **Play with no network.** A small local model ships with the engine. Marinara Engine ships one for helper jobs (known, README). | All | Medium |

### 4.10 Far out

| Id | What the player or author sees | Futures | Size |
| --- | --- | --- | --- |
| F93 | **A new World every morning.** Overnight the engine writes a small World from the player's taste and offers it at breakfast. | All | Large |
| F94 | **The World remembers you.** The Characters remember the player's earlier Games of the same World: "You again." | 2 | Large |
| F95 | **Your town is the map.** The map of a World is the player's real town, and walking to a real place moves the Persona. | 4 | Large |
| F96 | **Props in the post.** The Archive prints one document as a real letter for the table. | 3, 6 | Medium |
| F97 | **Crossovers.** A Character of one World visits the Game of another World for one scene. | 1, 5 | Large |
| F98 | **A rehearsal room.** A Scenario that practises a real talk: a job interview, a hard talk with a parent. It leaves fiction. | 4 | Medium |
| F99 | **Learn a language by playing.** The narrator writes at a set level of French, and new words are marked. | 4, 1 | Medium |
| F100 | **The Game's wiki.** Every Game keeps a wiki of its people, places and events that it writes itself, with links from the story text. The memory view (pending 61) is its first page. | 1, 2, 3 | Medium |
| F101 | **The narrator takes a side.** The narrator is a Character with a stake in the story, and tells it from that side. | 3, 2 | Medium |
| F102 | **The Game of the Game.** After an ending, the engine offers to turn the Game into a new World for others: the Rooms, the people and the open questions it made. Beyond K7, the result is published, not only exported. | All | Large |

## 5. What helps in every future

These steps pay off whichever future the owner picks. All of them are proposals. The order is my guess at the value.

1. **Make the prose better, and measure it.** Every future makes the story's sameness easier to see: side by side in the Flowchart, aloud in the Radio Play, in public in the Channel, to friends in the Household. The owner's main complaint is that the story "feels super AI" (known, owner-ideas Part 3). The open map `prompt-evals` is the instrument for it, and F34 ("too AI" marks) gives it data from play.
2. **One kind of fact, with who may see it.** Each future needs a fact that some people see and others do not: the House's state panel (seen by the player), the Flowchart's carried knowledge (the Persona knows, the Characters do not), the Archive's truth (nobody sees it), the Household's secrets (one player sees each). If the engine has one way to store a fact with its visibility (the player, the narrator, one Character, one Persona, nobody), each future is a set of facts and views, not a new system (inferred). It is the game-rules map's building block 6, "what the narrator sees of the state", made wider.
3. **A story clock.** The House is built on it. The Flowchart's fixed events, the Channel's episodes, the Household's rounds, F87 and F88 read it. It is A2 in issue 75.
4. **Autoplay runs that last and leave a record.** The Channel needs runs that survive a restart, the Flowchart uses Autoplay to explore, and the Household uses it for an empty seat. The tuner needs the record in every future. It is pending 03.
5. **Stream the Narration.** The Radio Play cannot exist without it, and the Channel and the Household feel slow without it (guessed). It is pending 30.
6. **Let a person edit Characters and Worlds in the dashboard.** Every future adds data to a World: schedules, voices, endings, case shapes, secrets for each Persona. The open map `character-and-persona-editor` is the first part of that.
7. **Branch from an earlier Message, first as a tuning tool.** F1 is the core of the Flowchart, and it is also the owner's eval wish in another form: "take the same story and just be able do 20 variations" (known, owner-ideas Part 3). A tuner who can redo Message 40 with another preset tests a prompt on real play (inferred). It follows the owner's habit of building the instrument first.
8. **Small Worlds.** A mini-story of about 20 Messages (F54) is the cheapest way to try any future: a three-ending Flowchart, a ten-document Archive, a two-player Household. The owner suggested a mini-story himself (known, owner-ideas Part 3).
9. **Decide what a released player sees.** Every future reaches strangers through the screen they see first. It is the open ticket 09 of `dashboard-design`.
10. **A Game you can keep.** An export to a book or a page (F67, F9) is small, and it gives a finished Game a value outside the engine. Marinara Engine exports a chat as a styled HTML story (known, README, read 2026-12-12).

## 6. The open work in each future

Product work only. The open maps and pending issues about the repo's process (audits, guardrails, retros, the agent tools) do not change with the future, so they are left out. "Needs" is what the future cannot do without. "Matters less" is what the future makes less urgent, not useless. All of it is inferred.

| Future | Needs | Matters less |
| --- | --- | --- |
| 1 The House Keeps Time | `game-rules` (the core), `character-and-persona-editor` (schedules, goals), `prompt-evals` (prose that keeps the facts), `dashboard-design` (where the state panel and the "Elsewhere" line go), pending 61 (memory view), pending 77 (fix a Narration that breaks a fact) | pending 01 (per-tab Games); `character-art-from-code` (nice, not needed) |
| 2 The Flowchart | pending 19 (move through the whole story), pending 61 (memory of each branch), pending 03 (Autoplay explores), `game-rules` (endings), `dashboard-design` (the place of the flowchart), `prompt-evals` (an eval for leaked knowledge) | pending 77 (a branch replaces a correction); `character-art-from-code` |
| 3 The Archive | `game-rules` (the setup at Game start, checks against hidden facts), `prompt-evals` (a judge of consistency), `character-and-persona-editor` (`secrets`) | pending 30 (documents are short); pending 03; the map options of issue 75 (G1 to G10); `character-art-from-code` |
| 4 The Radio Play | pending 30 (required), `prompt-evals` (a preset for the ear), `dashboard-design` (a phone layout), `character-and-persona-editor` (a voice on the card) | `character-art-from-code`; pending 19; pending 21 (line breaks in the Narration) |
| 5 The Channel | pending 03 (required), pending 30, `game-rules` (endings, a run that ends on an event), `prompt-evals` (Autoplay stories that make sense), `dashboard-design` (the viewer page), pending 19 | pending 01; pending 58 (a failed Job gives back the Action) |
| 6 The Household | pending 01 (several views of one server is the same problem as per-tab Games), pending 03, `game-rules` (secrets for each Persona), `prompt-evals` (one Narration for four Actions), `dashboard-design` ticket 09 (player view and host view), pending 58 | `character-art-from-code` |

`comparison-research` serves every future in the same way, because its adopted ideas are mostly about how the engine is tested (known, the ticket titles on that map). `character-art-from-code` matters most in a future that this report does not have: a visual novel future. F65 points at it.

## 7. Questions for the owner

1. **Is Chronicler for one person, or may it be for a group or for people who watch?** Futures 5 and 6; F69 to F86.
2. **Must the player sit at a screen?** Future 4; F60, F61, F68, F89 to F91.
3. **May a Game be a tree, with branches that start at any Message?** Future 2; F1 to F6, F10, F76.
4. **Must a Game be able to end?** Futures 1, 2 and 3; F9, F11, F13, F21. Issue 75's K2 also waits for this.
5. **Must the Persona move through Rooms, or may an Action also be a search, a letter or a stage direction?** Future 3; F17 to F24.
6. **Is a World always written by a person, or may the engine write one (from a paragraph, overnight, from a finished Game)?** F49, F53, F93, F102.
7. **How far may a release leave "a local install with no accounts"?** Futures 5 and 6; F51, F69, F82.
8. **Is a finished Game something to keep: a book, a Chronicle, an episode?** F9, F67, F68, F74.
9. **What is the shortest Game you would enjoy: 20 Messages, an evening, or months?** F16, F54, F77, F89.
10. **Are voices, pictures and clips part of what Chronicler is, or decoration?** Future 4; F42, F61 to F65; the map `character-art-from-code`.
11. **When the prose and the facts disagree, which one wins?** Futures 1 and 3. The game-rules map records that you have no view yet (known).
12. **Which of the six futures would you play yourself next month, if it existed today?** All of them. The answer may matter more than the others.

## 8. Limits and sources

### What I did not do or check

- **No `web_enable` tool.** My session had no tool by that name. I fetched web pages with `curl` from the shell instead, and I read only the pages listed below. I did no web search, so I found pages only where I knew the address.
- **The titles of games and books** in Futures 2, 3 and 6 (Detroit: Become Human, Zero Escape, 428: Shibuya Scramble, Majora's Mask, Outer Wilds, Re:Zero, Her Story, Telling Lies, Return of the Obra Dinn, Heaven's Vault, *Dracula*, Diplomacy, the "Loom" interfaces) are from memory. I did not check them in this run. They are sources of ideas, not claims about the engine.
- **AI Dungeon.** Its update pages give only a sentence each, so I know little about what it does in December 2026.
- **Voice costs.** I did not find how many audio tokens a minute of speech uses, so the cost of the Radio Play is unknown. I did not check which local speech models are good.
- **The owner's message extract** in `~/.local/share/chronicler-evidence/future-states/` I did not read. I used `owner-ideas.md`, which was made from it.
- **Issue 75's report** I read by its tables (the first line of each option), its groups and its section titles, not in full. I read the game-rules map in full.
- **The code.** I read no source file. The facts about the engine come from `CONTEXT.md`, `docs/diataxis/reference/game_flow.md`, `docs/specs/swipe_switch.md`, the World files and the work records.
- **The `mrn-wiki` vault.** It has no page that compares roleplay engines: its `comparisons/` pages are about coding agents, models and hardware, and its research session "llm-chat-engines" is about research and search chat apps (known, the folder listing and the session's `MANIFEST.md`, read 2026-12-12). So the family section rests on the repo's notes and on the web.

### Sources in the repo (read 2026-12-12)

- `work/issues/closed/79-task-explore-future-states-of-chronicler-engine.md`, `tmp/79-futures/brief.md`
- `work/wayfinder-maps/future-states/assets/owner-ideas.md`
- `VISION.md`, `PRODUCT.md`, `CONTEXT.md`, `README.md`, `docs/diataxis/reference/game_flow.md`, `docs/specs/swipe_switch.md`
- `data/worlds/redmist_estate/world.json`, `data/worlds/death_flag/world.json`, `data/worlds/death_flag/map.json`
- `work/issues/assets/75-quantifier-and-fast-decisions/options.md` (tables), `work/wayfinder-maps/game-rules/map.md`
- `work/issues/assets/76-decision-model-usage/survey.md` (short answer and source table)
- The Destination of the open maps `character-and-persona-editor`, `character-art-from-code`, `comparison-research`, `dashboard-design`, `prompt-evals`, and the ticket lists of those maps; the file names in `work/issues/pending/`
- `docs/external_applications/marinara_engine.md`
- `/workspace/mrn-wiki/comparisons/` (listing) and `/workspace/mrn-wiki/raw/research-sessions/2026-10-07-llm-chat-engines/MANIFEST.md`

### Sources on the web (all read or fetched 2026-12-12)

- OpenRouter model list, `https://openrouter.ai/api/v1/models`: 466 models, their output types, context sizes and prices.
- Marinara Engine README, `https://raw.githubusercontent.com/Pasta-Devs/Marinara-Engine/main/README.md`, and the repository record `https://api.github.com/repos/Pasta-Devs/Marinara-Engine` (last push 2026-12-11).
- SillyTavern releases, `https://api.github.com/repos/SillyTavern/SillyTavern/releases?per_page=3`: 1.19.1 (2026-11-19), 1.19.0 (2026-09-14), 1.18.0 (2026-05-03).
- AI Dungeon, `https://aidungeon.com/`, `https://aidungeon.com/updates`, `https://aidungeon.com/gauntlet`, `https://aidungeon.com/saga`.
- `https://marinaraengine.net/docs/` gave only its title, and `https://latitude.io/blog` gave only its title. I used neither.
