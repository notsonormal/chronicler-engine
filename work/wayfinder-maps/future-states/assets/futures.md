# Future states of Chronicler Engine: a reading guide

Step 3 of [Explore future states of Chronicler Engine](../../../issues/closed/79-task-explore-future-states-of-chronicler-engine.md) (issue 79). Written by the coordinator on 2026-12-12. This file adds no idea and recommends no direction. It reports what two reports say. My own observations are marked **coordinator note**.

## 1. How to read this

- Two explorers wrote independent reports from one brief, on different models, and did not see each other's drafts: [futures-fable.md](futures-fable.md) (six futures, options Fable F1 to F144) and [futures-opus.md](futures-opus.md) (six futures, options Opus F1 to Opus F102).
- Both reports number their options F1, F2 and so on, and issue 75 also has F1 to F7. So this file writes `Fable F12`, `Opus F12` and `75-A4` (an option of [issue 75's report](../../../issues/assets/75-quantifier-and-fast-decisions/options.md)).
- A future is named by its report, its number and its name: "Fable 1, The Chronicle", "Opus 2, The Flowchart". Each name links to its section.
- The labels known, inferred and guessed are the reports' own. Every scene and option in them is a proposal.

## 2. The twelve futures at a glance

"Away from the vision" means that the report says the future drops one of the five chosen differences of `VISION.md`. Neither report gives one size for a whole future, so the last column gives the cost of play and the largest part that each report names, with its label.

| Future | Name | In one sentence | Starts from | Away from the vision? | Size, as the report guesses it |
|---|---|---|---|---|---|
| Fable 1 | [The Chronicle](futures-fable.md#future-1-the-chronicle) | One Game lasts a year, the engine is its historian, and the story becomes a book that another person can read and go on from. | The owner's ideas; where models are going | No. Keeps all five. | About $2 for 2,300 Cycles with a cut history (inferred), 5 to 10 times that with whole chapters in the prompt (guessed). |
| Fable 2 | [The Foundry](futures-fable.md#future-2-the-foundry) | An author drafts a World from notes in a weekend, a crowd of Autoplay runs tests it overnight, and it ships as one file, also as a Printed edition that needs no model. | The owner's ideas; models; the audience | No. Changes Autoplay (first an instrument) and the dashboard (an author's bench). | A night test of 40 runs costs about $4 (guessed). A Printed edition costs about $20 (guessed), and its compiler is the largest part (XL). |
| Fable 3 | [The Referee](futures-fable.md#future-3-the-referee) | The engine stops narrating: it keeps the World, the state and the rules, and another program (SillyTavern, an assistant) writes the story through it. | The family; models | Yes. Drops "two Narrator Modes", and drops "played in a dashboard" for play. | A ruling costs about $0.00006 and 0.25 s (known, measured). It needs the hard state of the 2026 roadmap first. The tool server and the extension are large. |
| Fable 4 | [The Company](futures-fable.md#future-4-the-company) | The player directs a troupe of actors who play the Characters in takes, and the finished play is performed for people who watch. | None (the theatre) | No. Changes the modes, Autoplay and the dashboard most. | A scene costs 3 to 5 times today, and an evening $0.30 to $3 (guessed). |
| Fable 5 | [The Practice World](futures-fable.md#future-5-the-practice-world) | A World made in ten minutes from the player's real life, to rehearse a hard conversation or a language, with a debrief. | None (flight simulators, role-play in training, language classes) | Yes. Drops "a game in an authored World". | A rehearsal costs under $0.05 (guessed). Voice needs the first word in about a second. |
| Fable 6 | [The World Next Door](futures-fable.md#future-6-the-world-next-door) | The World runs on the real calendar and reaches the player by letter, voice note and call, and a scene at the desk is the peak of a week. | None (novels in letters, play-by-mail, alternate-reality games) | Yes. Drops "played in a dashboard" as the only place of play. | Under $2 a month without calls (guessed). It needs a machine that is always on, or a catch-up when the engine starts. |
| Opus 1 | [The House Keeps Time](futures-opus.md#future-1-the-house-keeps-time) | The 2026 roadmap finished: a story clock, Characters with schedules, things the Persona holds, and endings. | The owner's ideas | No. Keeps all five and makes the first two stronger. | About $0.002 a Job (guessed). About three times the World data of Redmist Estate (guessed). |
| Opus 2 | [The Flowchart](futures-opus.md#future-2-the-flowchart) | A Game is a tree: the player goes back to any Message, takes another way, and carries what the Persona learnt into the next branch. | None (branching and time-loop games) | No. The state becomes the state of each branch. | A player who finds 9 endings plays 4 to 6 times the Narrations of one Game, about $1 to $3 (guessed). |
| Opus 3 | [The Archive](futures-opus.md#future-3-the-archive) | The story has already happened: the engine holds a hidden case file, writes the evidence when the player searches, and judges the conclusion. | None (Her Story, Return of the Obra Dinn, novels in letters) | Yes. Drops most of "an authored World" (the map of Rooms), and adds a third Narrator Mode. | Under $0.50 a Game (guessed). |
| Opus 4 | [The Radio Play](futures-opus.md#future-4-the-radio-play) | A cast of voices speaks the story, and the player answers aloud on a walk or in the car. | Where models are going (also the owner's unbuilt streaming idea, and the family) | Yes. Drops "played in a dashboard" for the player. | The cost of speech is unknown. The first word must come within about 1.5 s (guessed). |
| Opus 5 | [The Channel](futures-opus.md#future-5-the-channel) | A World plays itself as a show: viewers watch, vote and start rumours, and the author is the showrunner. | The owner's ideas (Autoplay); the family; the audience | Not marked. Changes the dashboard. Away from `PRODUCT.md`: it needs a server that viewers can reach. | $0.05 to $0.20 an episode, a few dollars a day for a show that runs all day (guessed). |
| Opus 6 | [The Household](futures-opus.md#future-6-the-household) | Friends share one Game over days, each with a Persona, and Autoplay plays for whoever is away. | The audience; none for its shape (play-by-post, tabletop) | Not marked. Away from `CONTEXT.md` (one Persona for each Game) and `PRODUCT.md` (one user). | About today's cost per round, with longer Narrations (guessed). The host's machine must be reachable. |

**Coordinator note.** Five of the twelve futures are marked "away from the vision". The difference they drop most often is "the game is played in a dashboard" (Fable 3, Fable 6, Opus 4). Five futures start from none of the four starting points (Fable 4, 5, 6 and Opus 2, 3), and Opus 6 starts from none for its shape.

**Coordinator note.** The reports read the owner's first roadmap differently. Fable calls the "Living Text Adventure" of 2026 "future zero" and does not write it, because issue 75 and the game-rules map cover it. Opus writes it as Opus 1, The House Keeps Time.

## 3. Where the reports agree

The explorers did not see each other's work. So an idea that both reached is a signal. For each, the closeness is my reading (coordinator note).

1. **Autoplay does new work.** Fable's largest surprise is that Autoplay "does the new work in five of the six futures": the test crowd, the outside agent, the cast, the player's double, the life of the World while the player is away. In Opus, Autoplay is the centre of The Channel, the explorer of branches in The Flowchart, the player for an absent friend in The Household, and an episode to hear in The Radio Play. Both say the owner treats Autoplay as an instrument. Both put a record of Autoplay runs (pending 03) among the steps for every future. *Very close.*
2. **People who watch.** Fable 4, The Company, ends in a performance for watchers, with event cards from the audience (Fable F73) and a nightly serial with a vote on the cliffhanger (Fable F79). Opus 5, The Channel, is a show with votes (Opus F70), rumours from viewers (Opus F71) and episodes (Opus F72). *Close in the parts. Different in who drives:* in Fable the player directs and rehearses first, and in Opus the crowd steers a running show and the author is the showrunner.
3. **The World moves on a clock and reaches the player between sittings.** Fable 6 uses the real calendar, with letters, voice notes and calls. Opus 1 uses a story clock inside the story, with schedules. Opus also has real time (Opus F87), letters between sessions (Opus F88) and the Persona's phone (Opus F23). *Close in the options.* Fable made real time a whole future, and Opus made the story clock one.
4. **A Game is something to keep.** Fable 1 is built on it: Books, a bound book, "Previously", questions about the story. Opus has a closing page that it also names "The Chronicle" (Opus F9), a printed book (Opus F67), "Previously" (Opus F37), the Game's wiki (Opus F100), and step 10 of its section 5. *Close. Both chose the word "Chronicle".* Fable made it a future, and Opus made it a step and options.
5. **Model help for authors, and model players who test a World.** Fable 2, The Foundry, is built on it. Opus has a World from a paragraph (Opus F49), playtesters with a temper (Opus F52), a World in one file (Opus F50), a library of Worlds (Opus F51) and an author's companion (Opus F59). Both compare the companion to Marinara Engine's "Professor Mari". *Close in the options.* Only Fable made a future of it, and only Fable has a Printed edition.
6. **The audience of `PRODUCT.md` hides other people.** Both starting-point sections name a person who watches and a World author who is not the owner. Fable adds a person who plays for a reason other than fun. Opus adds a group that plays together and a person who plays without a screen. *Close.*
7. **The family grows in breadth, and Chronicler cannot win there.** Fable: Chronicler "cannot win on breadth against 30 agents". Opus: copying that breadth "would make it a smaller Marinara Engine" (inferred). *Very close.*
8. **Voice.** Opus 4, The Radio Play, is built on it. Fable has voice in Fable 4, 5 and 6 (Fable F97, F104, F105, F119, F74). Both say voice needs a streamed Narration (pending 30) and a first word in one to two seconds. *Close in the needs. Different in weight:* one whole future in Opus, options in Fable.
9. **Small new Worlds are the cheapest test.** Fable step 9: one new World written for the chosen future. Opus step 8: mini-stories of about 20 Messages. Both note that today's Worlds are too small to judge a future. *Very close.*
10. **The player takes another seat.** Fable 4 makes the player a director. Fable also has "play any Character" (Fable F128) and "play the World" (Fable F129). Opus has Director mode (Opus F24) and "play a Character for a scene" (Opus F25). *Close in the options.* Only Fable made it a future.
11. **A Game can end.** Fable step 6 says so for five futures. Opus builds endings into Opus 1, 2 and 3, and asks "Must a Game be able to end?". Both cite 75-K2. *Close.*
12. **Rehearsal and language learning.** Fable 5 is a whole future. Opus has a rehearsal room (Opus F98) and language learning (Opus F99) in its "Far out" group. *The same idea, with very different weight.*
13. **The local install with no accounts is strained.** Fable 6 needs a machine that is always on. Opus 5 and 6 need a server that others can reach. Both say this is away from `PRODUCT.md`. *Close.*

## 4. Where only one report went

**Only Fable:**

- **The engine as a service** (Fable 3, The Referee, and its group C): another program writes the prose, and Chronicler keeps the World, the state and the rules. Opus has nothing in this direction.
- **Play with no model** (Fable F35 to F38): a Printed edition compiled from Autoplay runs, a gamebook, an export to Twine or Ink.
- **A use outside the story** as a whole future (Fable 5): a debrief, a change of seats, Dialogue mode, a dial for how hard a Character is.
- **Actors who last across Worlds** and takes of a whole scene (Fable F61 to F68).
- **A stranger with no model key** (Fable group I): a first run with no key, a login in place of a key, one file to install.
- **World models and places to walk in** (Fable F123 to F126), with Genie 4 and its stated limit to short sessions (known).
- **Teaching:** a class plays one World (Fable F96), a seat in history (Fable F95).
- **Two outside facts:** the interactive fiction forum's ban on generative AI projects in its public sections (known, 2026-12-11), and a studio's report that AI characters "do not become different as a result of what happened" (known).

**Only Opus:**

- **A Game as a tree** (Opus 2, The Flowchart): branches from any Message, knowledge the Persona carries across branches, loop Worlds. Its surprise is that the Swipe state already stores a branch, and only the swipe-switch rule keeps a Game a line (inferred). Fable comes near only with a gallery of dropped Swipes (Fable F21) and three continuations side by side (Fable F88).
- **Play by search and deduction** (Opus 3, The Archive): a hidden case file, documents written when opened, a board of links, an accusation. Fable comes near with a detective kit (Fable F47) and a diary to find (Fable F117).
- **Several people in one Game** (Opus 6, The Household): rounds, a view for each player, Autoplay for an empty seat. Fable has group play only as options (Fable F53, F55, F116).
- **The first roadmap as a future** (Opus 1, The House Keeps Time), with a wait Action and an "Elsewhere" line.
- **Prose quality as the first step in every future**, with "too AI" marks (Opus F34) and the player's taste across Games (Opus F39).
- **Games and puzzles inside the story** (Opus F27, F28), an unreliable narrator (Opus F30), a narrator who takes a side (Opus F101), a Persona that grows across Games (Opus F31).
- **One kind of fact with who may see it**, as the shared base of the futures (Opus section 5, step 2).
- **A missing future:** Opus names a visual novel future that its report does not have.

## 5. Directions

**Coordinator note.** This grouping is mine. The reports do not group their futures this way. A future can sit in two directions.

| Direction | In one sentence | Futures |
|---|---|---|
| **A Game that lasts** | The World keeps time and history, and one Game runs for weeks or a year. | Fable 1, The Chronicle; Opus 1, The House Keeps Time; Fable 6, The World Next Door |
| **A new shape of play** | The player's Action or seat changes: a branch, a search, a note to an actor, a rehearsal. | Opus 2, The Flowchart; Opus 3, The Archive; Fable 4, The Company; Fable 5, The Practice World |
| **Other people in the room** | Watchers, a group of friends, or an audience join the one player of today. | Fable 4, The Company; Opus 5, The Channel; Opus 6, The Household |
| **Away from the desk** | Play happens by voice, by post, on a phone, or in another program. | Opus 4, The Radio Play; Fable 6, The World Next Door; Fable 3, The Referee |
| **Worlds for others** | The World and its state become the thing that is made, tested and shared. | Fable 2, The Foundry; Fable 3, The Referee |

## 6. What helps in every future

The union of [Fable section 5](futures-fable.md#5-what-helps-in-every-future) and [Opus section 5](futures-opus.md#5-what-helps-in-every-future). Fable gives ten steps and Opus gives ten.

| Step | Report | Open work the report names |
|---|---|---|
| The whole story can be read and kept: scroll-back, chapters, an export to a book. | both | Pending 19 and 23 |
| Autoplay runs last and leave a record. Fable adds that a run has a goal and a result. | both | Pending 03; 75-D5, 75-D9 |
| The Narration streams to the screen. | both | Pending 30 |
| Small or new Worlds, written to try a future cheaply. | both | None found |
| Facts that only some can see. Fable: a Character has a want, a mood and a thing it hides. Opus: one kind of fact with its visibility (the player, the narrator, one Character, one Persona, nobody). | both, in different forms | The game-rules map; 75-J1, 75-A3, 75-A4, 75-J3 |
| The scene is a unit, beside the Message and the Swipe. | Fable | 75-F1, 75-A1, 75-H6 |
| Several Games run at once. | Fable | Pending 01 and 66 |
| A Narrator Mode is data, not a list of two. | Fable | — |
| A Game can end. | Fable | 75-K2; the game-rules map |
| A first run with no model key. | Fable | None found |
| Make the prose better, and measure it. | Opus | The map `prompt-evals`; Opus F34 |
| A story clock. | Opus | 75-A2 |
| A person edits Characters and Worlds in the dashboard. | Opus | The map `character-and-persona-editor` |
| Branch from an earlier Message, first as a tuning tool. | Opus | Opus F1 |
| Decide what a released player sees. | Opus | Ticket 09 of `dashboard-design` |

Fable also names three open efforts that do **not** help in every future (inferred): art for Characters, the tuning of prompt presets, and the design of the six dashboard tabs.

## 7. Questions for the owner

The two lists ([Fable](futures-fable.md#7-questions-for-the-owner), [Opus](futures-opus.md#7-questions-for-the-owner)) hold 24 questions. Here they are merged into 12.

| # | Question | What waits for the answer | Asked by |
|---|---|---|---|
| 1 | Who is the second person after you: a player, a World author, a person who watches, someone who rehearses, or a group? | Fable 2, 4, 5; Fable F67, F73, F79 to F82, F137 to F144; Opus 5, 6; Opus F69 to F86 | both |
| 2 | Is the player always the Persona who moves through Rooms? Or may the player direct, play another side, write the Narration, or act by search, letter or stage direction? | Fable 4; Fable F86, F128, F129; Opus 3; Opus F17 to F24 | both |
| 3 | Must it be a game? And may a Character be made from a real person? | Fable 5; Fable F57, F83, F100, F134 | Fable |
| 4 | Is the narrator the product, or the World and its state? When the prose and the facts disagree, which one wins? | Fable 3; Fable F49 to F60; Opus 1, 3 | both |
| 5 | How long is one story (20 Messages, an evening, thirty real days, a year), and must a Game be able to end? | Fable 1, 2, 6; Fable F14, F109, F112; Opus 1, 2, 3; Opus F9, F11, F13, F16, F21, F54, F77, F89; 75-K2 | both |
| 6 | May a model write the first draft of a World (from notes, a paragraph, overnight, or a finished Game)? | Fable 2, 5; Fable F23 to F26, F83; Opus F49, F53, F93, F102 | both |
| 7 | How far may a release leave "a local install with no accounts"? May the World reach out to the player by notification, calendar or voice? | Fable 6; Fable F101 to F108; Opus 5, 6; Opus F51, F69, F82 | both |
| 8 | Are voices, pictures and clips part of what Chronicler is, or decoration? Must the player sit at a screen? | Fable 4, 5, 6; Fable F97, F104, F105, F119; Opus 4; Opus F42, F60 to F65, F68, F89 to F91; the map `character-art-from-code` | both |
| 9 | Is an edition with no model still Chronicler? | The far end of Fable 2; Fable F35 to F38 | Fable |
| 10 | May a Game be a tree, with branches from any Message? | Opus 2; Opus F1 to F6, F10, F76 | Opus |
| 11 | Is a finished Game something to keep: a book, a Chronicle, an episode? | Opus F9, F67, F68, F74 | Opus |
| 12 | What would you play or write next? Fable asks which World you write next (a play in five acts, a lighthouse with four endings, thirty days with a calendar, a second year of Redmist Estate). Opus asks which of its futures you would play next month. | Fable section 5, step 9; all futures | both |

## 8. The long lists

The 246 options are not merged here. The [Fable long list](futures-fable.md#4-the-long-list) and the [Opus long list](futures-opus.md#4-the-long-list) each keep their own groups.

**Fable, 144 options in nine groups** (sizes S, M, L, XL; a star marks a fantastical option):

| Group | Options | Count |
|---|---|---|
| [A. The story as a thing you keep](futures-fable.md#a-the-story-as-a-thing-you-keep) | F1 to F22 | 22 |
| [B. Making and publishing Worlds](futures-fable.md#b-making-and-publishing-worlds) | F23 to F48 | 26 |
| [C. The engine as a service](futures-fable.md#c-the-engine-as-a-service) | F49 to F60 | 12 |
| [D. The stage](futures-fable.md#d-the-stage) | F61 to F82 | 22 |
| [E. Practice](futures-fable.md#e-practice) | F83 to F100 | 18 |
| [F. Time and reach](futures-fable.md#f-time-and-reach) | F101 to F118 | 18 |
| [G. The senses](futures-fable.md#g-the-senses) | F119 to F127 | 9 |
| [H. Other seats](futures-fable.md#h-other-seats) | F128 to F136 | 9 |
| [I. For a stranger](futures-fable.md#i-for-a-stranger) | F137 to F144 | 8 |

**Opus, 102 options in ten groups** (sizes small, medium, large):

| Group | Options | Count |
|---|---|---|
| [4.1 The shape of a story and its time](futures-opus.md#41-the-shape-of-a-story-and-its-time) | F1 to F16 | 16 |
| [4.2 New ways to play](futures-opus.md#42-new-ways-to-play) | F17 to F30 | 14 |
| [4.3 The Persona and the player](futures-opus.md#43-the-persona-and-the-player) | F31 to F40 | 10 |
| [4.4 Characters as people](futures-opus.md#44-characters-as-people) | F41 to F48 | 8 |
| [4.5 Worlds and the author](futures-opus.md#45-worlds-and-the-author) | F49 to F59 | 11 |
| [4.6 Sight and sound](futures-opus.md#46-sight-and-sound) | F60 to F68 | 9 |
| [4.7 Watching and sharing](futures-opus.md#47-watching-and-sharing) | F69 to F77 | 9 |
| [4.8 Playing together](futures-opus.md#48-playing-together) | F78 to F86 | 9 |
| [4.9 Time outside the Game](futures-opus.md#49-time-outside-the-game) | F87 to F92 | 6 |
| [4.10 Far out](futures-opus.md#410-far-out) | F93 to F102 | 10 |

**Options that both lists hold in similar form** (coordinator note: the pairing is mine; some looser pairs are left out):

| Pair | What both describe |
|---|---|
| Fable F3 ≈ Opus F37 | "Previously": a recap when the player comes back to a Game |
| Fable F5 ≈ Opus F67 | A Game exported as a book with chapters and pictures |
| Fable F2 ≈ Opus F12 | Chapters with titles in the story log |
| Fable F13 ≈ Opus F8 | Skip time, or a montage: one Narration covers days, and the state moves once |
| Fable F15 ≈ Opus F16 | An heir: a new Persona goes on in a World that remembers the earlier one |
| Fable F23 ≈ Opus F49 | A World drafted from the author's notes or a paragraph |
| Fable F27 ≈ Opus F52 | Test Personas with different habits for Autoplay runs |
| Fable F33 ≈ Opus F50 | A World in one file, with its art and presets |
| Fable F42 ≈ Opus F51 | A shelf or library of shared Worlds |
| Fable F43 ≈ Opus F53 | Remix a World |
| Fable F44 ≈ Opus F56 | The World's bible, with its secrets |
| Fable F45 ≈ Opus F59 | A helper that edits the World from a short request |
| Fable F128 ≈ Opus F25 | The player plays a Character in place of the Persona |
| Fable F119 ≈ Opus F42 | A voice for each Character |
| Fable F120 ≈ Opus F62 | One picture for each chapter or scene |
| Fable F127 ≈ Opus F64 | A comic of the story |
| Fable F101 ≈ Opus F87 | The World's clock follows the real calendar |
| Fable F102 ≈ Opus F88 | Letters from Characters between sittings |
| Fable F110 ≈ Opus F90 | A phone view |
| Fable F90 ≈ Opus F99 | The story at the player's level of a language |
| Fable F93 ≈ Opus F98 | A Scenario that rehearses a real talk, such as a job interview |
| Fable F142 ≈ Opus F40 | The cost of a Game, shown to the player |
| Fable F143 ≈ Opus F35 | Dials for content |
| Fable F79 ≈ Opus F72 | A World aired as episodes for people who watch |
| Fable F73 ≈ Opus F71 | Watchers put an event into the story (a card, or a rumour) |

That is 25 pairs.

## 9. Limits

Neither explorer had a web search tool. Both fetched pages by address with `curl`, so the web part of each report is a sample, not a survey. Each report lists the rest in its own limits section: [Fable](futures-fable.md#what-i-did-not-read-or-check), [Opus](futures-opus.md#what-i-did-not-do-or-check).

**Fable could not check:**

- Reddit blocked the fetch. The AI Dungeon pages gave only the names of updates, and two other pages gave nothing usable.
- For the family it read Marinara Engine's README and five docs at one commit (no code) and SillyTavern's release notes only. It did not look at NovelAI, Character.AI, Hidden Door, KoboldAI or RisuAI. So each sentence about what the family does **not** have is inferred.
- It read only the abstracts of the research papers.
- Model prices are list prices of one day. It found no price for one image, one second of video or one minute of speech, and it tested no model.
- It did not read the owner's raw messages, the tickets inside the maps, or the code (a few searches only).
- Its largest unknowns: whether a model holds a story for 2,000 Cycles (Fable 1), whether a Printed edition is possible at a good size (Fable 2), whether a client's narrator obeys a ruling (Fable 3), whether a note changes a take (Fable 4), and whether a Character stays difficult (Fable 5).

**Opus could not check:**

- The games and books it names as sources for Opus 2, 3 and 6 are from memory, not checked.
- It knows little about AI Dungeon in December 2026.
- It found no count of audio tokens for a minute of speech, so the cost of The Radio Play is unknown. It did not check local speech models.
- It did not read the owner's message extract (only `owner-ideas.md`), read issue 75's report by its tables only, and read no source file.
- The `mrn-wiki` vault has no page that compares role-play engines, so its section on the family rests on the repo's notes and the web.

**Coordinator note: two facts differ between the reports.** Both read the OpenRouter model list on 2026-12-12 and label the results known.

- DeepSeek V4.1 Flash: Fable gives $0.045 in and $0.25 out per million tokens. Opus gives $0.05 in and $0.48 out. I don't know which is right, or whether they read different providers.
- Models by output: Fable counts 77 image, 33 video and 49 speech models (it also queried the list with an output filter). Opus counts 14 image, 2 video and 4 audio outputs. I infer that they counted different things, but I did not check.
