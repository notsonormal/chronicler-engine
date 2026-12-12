# Future states of Chronicler Engine (explorer: Fable)

Step 2 of [Explore future states of Chronicler Engine](../../../issues/closed/79-task-explore-future-states-of-chronicler-engine.md). Written on 2026-12-12 at commit `f9f24752`, from the brief `tmp/79-futures/brief.md`. I did not read the other explorer's report or notes.

**How to read the labels.** **Known** means I read it or it was measured, and a source follows. **Inferred** means I reasoned it from known facts. **Guessed** means I have no evidence. Every scene, every "what `VISION.md` would say" and every option is a proposal, not a claim. Costs and sizes are guessed unless a source is named.

**Ids.** F1 to F144 are the options of this report (section 4). Issue 75 also has options named F1 to F7. So an id of issue 75 always has the prefix `75-` here: `75-K2`, `75-F3`.

**The five chosen differences** of `VISION.md` have short names here: **D1** an authored World that many Games share, **D2** the engine keeps the state, **D3** two Narrator Modes, **D4** Autoplay is a game mode, **D5** play in a dashboard with tuning tabs.

## 1. Short answer

1. **The Chronicle.** One Game lasts a year. The engine is its historian, and the story becomes a book.
2. **The Foundry.** An author writes a World in a weekend, a crowd of model players tests it overnight, and it ships as one file.
3. **The Referee.** The engine keeps the World, the state and the rules, and another program writes the story. *Away from the vision.*
4. **The Company.** The player directs a troupe of actors who play the Characters, and other people watch the performance. *Starts from none of the four.*
5. **The Practice World.** A World made from the player's real situation, to rehearse a hard conversation or a language. *Starts from none. Away from the vision.*
6. **The World Next Door.** The World runs on the real calendar and reaches the player by letter, voice note and call. *Starts from none. Away from the vision.*

The owner's first idea, the "Living Text Adventure" with hard state, is future zero. Issue 75 and the game-rules map cover it, so it is not written again here.

**The surprise: Autoplay does the new work in five of the six futures.** It is the test crowd (2), the outside agent (3), the cast (4), the stand-in that shows you yourself (5), and the life of the World while you are away (6). The owner raised Autoplay in 14 messages and cards in 96 (known, `owner-ideas.md`, Part 4). I infer that it is the least explored asset of the engine.

## 2. The starting points

**1. The owner's own ideas.** *What they suggest:* future zero, the deleted roadmap of a "Living Text Adventure" with inventory, health, quests, time and schedules (known, `owner-ideas.md`, Part 1). The ideas he raised most are cards (96 messages), the dashboard (89), steering by Impersonate, Guided Generation and Retry (81), memory (79) and quality (78) (known, `owner-ideas.md`, Part 4). Together they describe a better version of one sitting: one person at a desk, who plays one Persona, in one Game, in text. *What they hide:* the seat. None of the 14 themes changes who the person is, how long a story lasts, when the World moves, or who else is in the room (inferred from the theme list). They also hide a supply problem. The two shipped Worlds hold 14 Rooms, 13 Characters, 2 Scenarios and 1 Trigger (known, `data/worlds/` and `data/characters/` at `f9f24752`). Memory for 2,000 Cycles has little to remember in a World of that size (inferred). And they treat Autoplay as "the instrument for testing the rest" (known, `owner-ideas.md`, Part 4), not as a thing a person would want for itself.

**2. Where models are going.** *What it suggests:* everything gets cheap. OpenRouter lists 466 text models, 77 image, 33 video, 49 speech and 48 decision models, and a 1M-token context is common. DeepSeek V4.1 Flash costs $0.045 per million input tokens and $0.25 per million output tokens (known, `https://openrouter.ai/api/v1/models`, read 2026-12-12). One 100-Cycle trial cost $0.08 in Narrator calls (known, `work/wayfinder-maps/long-term-memory-and-state/assets/model-context.md`). So a 200,000-token story fits in each prompt for about $0.009 a call before caching, and a crowd of 50 Autoplay runs costs a few dollars (inferred). *What it hides:* cheap senses are cheap for everyone. Marinara Engine already has speech, sprites, music, short videos and calls (known, its README at commit `743be3a`, read 2026-12-12). A future that only adds voice and pictures follows the family. The thing that models do not give is long consistency. Genie 4 simulates a world in real time with talking characters, and DeepMind names its limit: it is coherent "over short sessions", and "long-term consistency" is open research (known, `https://deepmind.google/blog/genie-4-a-new-generation-of-world-simulation/`, read 2026-12-12). I infer that the surface (text, voice, picture, a walkable scene) can be replaced, and that the kept World, state and history gain value as the surface gets cheap.

**3. The family.** *What it suggests:* breadth. Marinara Engine 2.5.3 has three chat modes, about 30 downloadable agents, mini apps (a social feed, an otome game, a virtual pet), optional multiplayer, and a wizard that generates a whole world in "one large request" (known, README and `docs/game/getting-started.md` at `743be3a`). SillyTavern 1.19 added backends, World Info sorting and macros, and no game layer in its core (inferred from the release notes, GitHub API, read 2026-12-12). Smaller products show other shapes: Eremoterra lets the player's own assistant be the narrator, and Uncracked City has a model solve each case before it goes live (known, both sites and Show HN posts, read 2026-12-12). *What it hides:* every member of the family puts the person in the same seat, a hero who chats. Chronicler cannot win on breadth against 30 agents. Two outside facts are also hidden. The classic interactive fiction forum made generative AI off-topic on 2026-12-11. For a trial of three months it bans "projects that are not predominantly a work of human creativity" from its public sections, because "for many in the community GenAI usage has deep moral concerns" (known, `https://intfiction.org/t/new-intfiction-org-ai-policy/83361`, read 2026-12-12). And one studio that built AI characters for two years reports that the novelty fades into "what else can it do?", and that such characters "do not become different as a result of what happened" (known, `https://www.frisson-labs.com/ai-npcs-2026`, 2026-05-21, read 2026-12-12).

**4. The audience.** *What it suggests:* one author now, who plays and tunes, and other players after a release, on a local install with no accounts, desktop first and a phone wanted (known, `PRODUCT.md`). So: hide the tuning, add a first run, fit a phone. *What it hides:* three other people. One is a World author who is not the owner. One is a person who watches. One is a person who plays for a reason other than fun. It also hides the largest step in front of a stranger: a released player must bring a model key before the first Narration (inferred from `PRODUCT.md` and the Connection in `CONTEXT.md`).

## 3. The futures

The six futures differ in four things: the seat of the person, the length of a story, the time when the World moves, and the place of play. The people in the scenes are invented. No player other than the author exists today (known, `PRODUCT.md`).

| | Future | The person is | A story lasts | The World moves when | Play happens |
|---|---|---|---|---|---|
| today | | the Persona | as long as the player keeps going | the player sends | in the dashboard |
| 1 | The Chronicle | the Persona, for a year | a year, in books | the player sends, or skips time | in the dashboard and in a book |
| 2 | The Foundry | an author, then a stranger | an evening | a test crowd plays | on an author's bench, then in one file |
| 3 | The Referee | the Persona, in another program | as the client wants | another program asks | anywhere but here |
| 4 | The Company | a director | a play of five acts | the cast plays a scene | in a rehearsal room, then for watchers |
| 5 | The Practice World | themselves | fifteen minutes, many times | the player speaks | at a desk or by voice |
| 6 | The World Next Door | the Persona, all day | thirty real days | the real clock moves | on a phone, and at the desk for scenes |

### Future 1. The Chronicle

**One Game lasts a year, and the engine is its historian.**

#### A scene of play

March 2028. Marta has played one Game of Redmist Estate since September. It has 2,300 Cycles in three Books.

She was away for three weeks. The Game tab does not open on the last Message. It opens on a page named "Previously": half a page in the narrator's voice, with the four things that are still open. One line reads: "Julian promised Lisette a reference letter in October. He has not written it."

She cannot remember why she stopped trusting Carla. She asks in the Chronicle tab: "When did Carla first lie to me?" The answer has two quotes, one from Chapter 9 and one from Chapter 31, and a link under each. She opens Chapter 9 and reads the full pages as she played them in September, not a summary.

Then she plays thirty Cycles. Gabriella speaks of the night of the fire. It happened 1,900 Cycles ago, and Gabriella has it right: who was in the Library, and what Julian said at the door. The narrator did not work from a two-line memory entry. The engine put the whole chapter of the fire into the prompt, because the scene is about it.

At midnight she closes Book Three. The engine binds it: a file with chapter titles, a cover, and the portraits as they looked in that season. She sends Book One to her sister, who reads it on a train as a novel. On the last page there is a button: "Go on from here yourself." Her sister starts her own Game from the state at the end of Book One.

#### What is different from today

- **The whole story can be read.** Today the dashboard shows only the newest 50 entries of a Game (known, `work/issues/pending/19-story-scroll-back.md`).
- **The history is an object with views.** Today the engine writes memory entries, and no screen shows them (known, `work/issues/pending/61-feature-build-memory-view.md`). Here the Chronicle has chapters, a timeline, a file for each Character, a list of promises, and a list of places.
- **The history can be asked.** This does not exist today.
- **A story has Books and an edition to keep.** I found no export in `src/` (known, a search for "export", "epub" and "download" at `f9f24752` found only a hint about an environment variable).
- **Characters change.** Each Character has a page "since the start" for this Game, which the narrator reads. This answers the complaint that such characters "do not become different as a result of what happened" (known, the Frisson Labs essay).
- **Length is a tested property.** Today the trials are 100 Cycles long (known, `work/wayfinder-maps/long-term-memory-and-state/issues/08-history-cut.md`).

#### What `VISION.md` would say

> - **A Game is a long story, and the engine is its historian.**
>   The engine keeps every Message of a Game, and it can answer a question about any of them.
>   A story can last a year. In SillyTavern, by contrast, an old chat is a file that the model has forgotten.
> - **The player keeps the story as a book.**
>   A Game is divided into chapters and Books. A Book can be read without the engine, and another person can start a Game from its last page.

#### What it would take

- **The engine.** Scroll-back (pending 19 and 23), the memory view (pending 61), chapters (`75-H6`, `75-F1`), promises (`75-A8`), a recall check on each written entry (`75-F5`), questions over the story (F4), the recap (F3), and the bound book (F5). All of them read the Messages and the Swipe state that the engine already stores (inferred).
- **The World data.** A year needs more World than exists. Redmist Estate has 11 Rooms, 5 Characters, 1 Scenario and 1 Trigger (known, `data/`). So this future needs seasons that an author adds (F14), or a World that grows in play (`75-G6`, `75-G9`, `75-K7`). These are the "new Characters and new stories" that the owner held back (known, `owner-ideas.md`).
- **The models.** The whole story does not fit for a year. The whole-story arm of the memory test used about 41,000 tokens of history (known, `08-history-cut.md`). If that was a 100-Cycle story, 2,300 Cycles are about 950,000 tokens (inferred). So the engine sends the memory entries plus the whole chapters that matter now. I don't know how well any model reads 500,000 tokens of story. A benchmark for long consistency in interactive stories appeared in August 2026 (known, the abstract of arXiv 2608.08160, read 2026-12-12).
- **Cost and time.** At $0.08 per 100 Cycles, 2,300 Cycles cost about $2 with a cut history (inferred from one measured trial). With whole chapters in the prompt, I guess 5 to 10 times that. The time of a turn does not change: a Narration shows after 2.8 to 3.6 s today (known, `work/issues/pending/39-question-release-send-when-the-narration-is-saved.md`).

#### Risks, and what would make it fail

- **The story goes flat before Cycle 500.** No one has measured a Game of that length here (known). Loops (`75-C8`) and a World with nothing new are likely (guessed).
- **The historian is wrong with authority.** One wrong answer in ten ends the trust (guessed). The answer must always show its quotes.
- **One reader.** The author plays a Game "often for a long time" (known, `PRODUCT.md`). A year-long Game may be what he wants and no one else. Long chats are common in SillyTavern (inferred from its memory extensions; not measured).
- **It fails if** the World does not get new material. Memory is then a very good record of a story that has stopped.

#### The chosen differences

Keeps all five. D2 grows: the state is not only where the player is, but what happened. D5 gains a Chronicle tab.

#### Starting points

1 (memory, "the player keeps the whole story", scroll-back, the memory view) and 2 (long context, cheap calls).

### Future 2. The Foundry

**An author writes a World in a weekend, a crowd of model players tests it overnight, and it ships as one file that a stranger can play.**

#### A scene of play

Saturday, January 2028. Ines is not a programmer. She has thirty pages of notes for a mystery in a lighthouse.

She opens the World tab and picks "New World from notes". The engine drafts 9 Rooms, 6 Characters, 3 Scenarios, 14 Triggers and 4 endings. Each drafted part shows the lines of her notes that it came from. She walks the map, deletes two Rooms, and rewrites the keeper's daughter by hand.

At 23:00 she clicks "Playtest: 40 players, 80 Cycles". The engine starts 40 Autoplay runs. Eight test Personas play five Games each: the Rusher, the Flirt, the Sceptic, the Wanderer, the Silent One, the Rule-breaker, the Kind One and the Liar. She goes to bed.

On Sunday the report is the first screen. A map shows where the Games went: no Game entered the Lamp Room, because its exit is written in one direction only. In 31 of 40 Games the Persona never met the keeper's daughter. The Trigger "the storm" fired in all 40 Games before Cycle 15, which is too early. The ending "the wreck is found" was reached 0 times. Six Games fell into an interview with the keeper and did not leave it. The report also holds the three best scenes and the three worst, to read. The night cost $4.10.

She fixes the exit, moves the daughter to the kitchen, and tests again with ten players. Then she clicks Publish. The result is one file with the World, the portraits, a title page, and the line "Plays in about 90 minutes".

Her brother Pablo has no model key. He opens the file on his phone and picks the Printed edition. The Foundry made it from 400 more Autoplay runs: 600 passages and the choices between them, with every word written before he started. He plays on the train with no model. At one choice he types something that is not on the page. The edition answers: "This edition cannot answer that. Open the Live edition to leave the page."

#### What is different from today

- **The crowd.** Today an Autoplay run plays one Game (known, `CONTEXT.md`), and no table keeps the history of runs (known, `work/issues/pending/03-autoplay-runs-history-table.md`). Issue 75 proposes one run as a test of a World (`75-D9`) and Trigger ideas from played stories (`75-B11`). The Foundry goes past both: many runs at once, players of different kinds, and a report that is the author's main screen.
- **A second author.** Today the owner is the only author (known, `PRODUCT.md`), and Redmist Estate came from SillyTavern cards that were converted (known, `work/issues/pending/60-chore-merge-global-rules-into-the-world-description.md`).
- **A published form.** A World is a folder of JSON files today (known, `data/worlds/`). Here it is one file with art and a title page.
- **A Printed edition.** The story exists before the player starts, so play needs no model, no key and no wait. This is the answer to the hardest fact of a release: a stranger has no Connection.
- **Endings.** A World that "plays in about 90 minutes" has them (`75-K2`).

#### What `VISION.md` would say

> - **A World is made to be published.**
>   An author writes it, model players test it, and it ships as one file.
>   In Marinara Engine, by contrast, a wizard generates a world for one game.
> - **Autoplay is the author's test crowd, and also a game mode.**
> - **A World has two editions.**
>   In the Live edition the narrator writes each Narration. In the Printed edition every passage was written before, and it needs no model.

#### What it would take

- **The engine.** Several Games that run at once (the direction of pending 01), the history of Autoplay runs (pending 03), LLM messages that know their Game (pending 66), test Personas (F27), the report (F28 to F31), a draft of a World from notes (F23), a World pack (F33), and the compiler of the Printed edition (F35), which is the largest part.
- **The World data.** Endings, goals for the test Personas, and a version number in each World (F41).
- **The models.** Only cheap ones for the crowd. 40 runs of 80 Cycles are 3,200 Cycles, which is about $2.60 at the measured $0.08 per 100 Cycles (inferred). The $4.10 of the scene includes a reader model for the report (guessed).
- **Cost and time.** I guess 8 s for a Cycle in Autoplay. With 8 runs at a time, the night's test takes about 55 minutes (guessed). The Printed edition needs about 24,000 Cycles, so about $20, and an editing pass that I cannot size (guessed).

#### Risks, and what would make it fail

- **Model players do not play like people.** The report then tunes the World for the model (the risk of `75-K8`).
- **The draft is bland.** "Authored" becomes "generated", which is Marinara's wizard. The defence in the scene is that each part cites the author's notes and that she approves it.
- **The Printed edition may not be possible at a good size.** The number of states can grow without limit (inferred). The prose may read like the Show HN comment on Uncracked City: "horribly bland" (known, read 2026-12-12).
- **The nearest ready audience has closed its door.** The interactive fiction forum bans such projects from its public sections for a three-month trial (known, intfiction.org, 2026-12-11). A gamebook made by Autoplay is such a project.
- **It fails if** there is no second author. I guess that authors are far fewer than players.

#### The chosen differences

D1 grows stronger. D2 stays. D3 stays, and the Printed edition is a third form beside the two modes. D4 changes: Autoplay is first an instrument. D5 changes: the dashboard becomes an author's bench, and the player gets a plain player's screen.

#### Starting points

1 ("the instrument comes before the feature", Autoplay), 2 (cheap calls in large numbers) and 4 (the World author, and the stranger with no key).

### Future 3. The Referee

**The engine stops narrating: it keeps the World, the state and the rules, and any front end or assistant writes the story through it.** *Away from the vision.*

#### A scene of play

Tomas has played in SillyTavern for three years, and he still does. In 2028 he adds one extension, named Chronicler, and picks Redmist Estate from its list of Worlds.

His own model and his own preset write the prose, as before. But when he types "I go down to the cellar", SillyTavern first asks the Referee. The Referee answers in data: there is no cellar on the map, the Kitchen has a locked door that leads down, and Julian holds no key. The narrator gets a ruling of one line, and writes the locked door in the voice that Tomas likes.

A small panel beside the chat shows the map, who is present, the hour in the World, and what Julian holds. When Tomas swipes a reply, the state goes back with the swipe.

On Thursday he is on a train with only his phone. He opens his assistant app and says: "Go on with my Redmist game." The assistant calls three tools of the Referee: read the scene, ask for a ruling, record the outcome. It is the same Game with the same state. On Saturday a friend joins from her own assistant as Jezebel. The Referee holds the one state for both of them, and tells each narrator only what that player's character can know.

The owner's dashboard still exists. It is the Referee's bench: an author reads the log of rulings and writes the rules of a World.

#### What is different from today

- **The engine is a service with a contract.** Today it is the whole application: it builds the prompt, calls the narrator and shows the dashboard (known, `docs/diataxis/reference/game_flow.md`). The contract has four calls: the scene (what a narrator must know now), a ruling on an Action before the Narration (`75-G3`, `75-E6`), a reading of the Narration after it (the Quantifier), and a state for each Swipe.
- **Play happens in other programs.** A SillyTavern extension, a tool server for assistants, a chat bot for a group of friends, a terminal.
- **The scarce part is the product.** Any assistant can narrate. Eremoterra already works this way: the site serves plain text for each place, and the player's own assistant is the narrator (known, `https://eremoterra.com/`, read 2026-12-12). Uncracked City plans a tool server "so a game master can build their own scenario from ChatGPT or Claude" (known, its Show HN post, 2026-11-03).
- **Chronicler joins the family's apps, and does not compete with them.** A SillyTavern player keeps SillyTavern.

#### What `VISION.md` would say

> Chronicler is the game layer of the character chat family. It is not a chat application.
>
> - **Chronicler keeps the World and rules on it. Another program writes the story.**
>   The player stays in SillyTavern, in an assistant, or in any client that can ask.
> - **The state is the product.**
>   A ruling says what is true before the narrator writes. A reading says what changed after.
> - **Any model that asks is a player.**
>   A person's client and a model that plays a Persona use the same calls.

#### What it would take

- **The engine.** A public contract for rulings before the Narration, a tool server (F49), a SillyTavern extension in JavaScript (F50), a login for use on a home network, and a small reference client made from today's Game tab.
- **The World data.** Rules worth asking about. Today the state says where the player is, which Characters are present and which Triggers fired (known, `VISION.md`). That is too little to referee. So this future needs future zero first: what the Persona holds (`75-A5`), exits and locks (`75-G1`, `75-G2`), who knows what (`75-A7`). The Referee is the way future zero reaches other people.
- **The models.** The client's own model narrates. The Referee uses decision models: six to eight typed questions in one request cost about $0.00006 and 0.25 s (known, `work/wayfinder-maps/prompt-evals/assets/jev.md`).
- **Cost and time.** The player pays the Referee almost nothing. Each turn waits 0.25 to 0.5 s more for the ruling (inferred).

#### Risks, and what would make it fail

- **The narrator ignores the ruling.** The Referee does not own the prompt. Then the text and the state disagree (`75-C5`), and the product is a panel that is wrong.
- **It gives away what the owner works on most.** Quality (78 messages) and person and tense (37) become the client's business (known counts, `owner-ideas.md`). The prompt presets and the Narrator Modes lose their place.
- **Three clients to keep alive.** The extension interface of SillyTavern is not ours.
- **It fails if** the rules stay as thin as today, or if players will not install a second program.

#### The chosen differences

D1 stays and matters more. D2 becomes the whole product. D3 is **dropped**: the mode belongs to the client. D4 changes: any agent that calls the Referee is an Autoplay player. D5 is **dropped** for play, and stays as the author's bench. The first sentence of `VISION.md` ("a character chat application") also changes.

#### Starting points

3 (SillyTavern as the host, Eremoterra, Marinara's rule that "the engine, not the model, calculates combat round math") and 2 (assistants that call tools).

### Future 4. The Company

**The player is a director: a troupe of actors plays the Characters, takes notes, argues back, and performs the finished play for people who watch.** *Starts from none of the four.*

#### A scene of play

Kenji has a company of seven actors. An actor is not a Character. Asel is an actor who is good at cold people. In Redmist Estate she plays Gabriella, and last month, in Death Flag, she played Elizabeth.

Tonight the company rehearses Act 2, Scene 3: Gabriella finds Julian in the Library with the will. Kenji does not play Julian. An actor does. Kenji clicks "Run the scene" and watches twenty exchanges go by.

He stops it and writes a note: "Asel, she is angry too early. She wants him to believe she is on his side." Asel answers as herself, not as Gabriella: "Then she needs a reason to be in the Library at night. Let her bring the letter from Scene 1." He agrees. Before the second take he drags Carla on the map to the Library door, so that she is there from the first line.

Take 2 is better in its second half. He keeps the first half of take 1 and the second half of take 2. He writes one line for Julian himself. The scene is now set, and the prompt book holds it: who is on, where they stand, the beats in order, and his notes.

After three weeks of evenings the play has five acts. On Saturday at 20:00 it opens. Four friends open a link and watch. The cast performs the play from the prompt book, with a voice for each Character. It is a live performance, so some lines differ from every rehearsal. Each watcher holds one card for each act, and one of them plays "a knock at the door". The cast must deal with it.

Afterwards, in the green room, Kenji asks Asel what she thought. She says he always cuts her long speeches. That is true, and she knows it from two plays.

#### What is different from today

- **The seat.** Today the player is the Persona. Impersonate, Guided Generation and Retry steer one Message (known, `CONTEXT.md`). The owner came back to these tools in 81 messages (known, `owner-ideas.md`, Part 4). Here steering is the game.
- **The unit.** A scene and a take, not a Message and a Swipe.
- **Two kinds of person.** An actor lasts across Worlds and remembers the director. A Character is a part in one World.
- **A channel out of character.** Marinara has "Talk to GM" (known, its Game Mode docs). Here every actor can be spoken to, and can disagree about the part. A Character does not need to be agreeable for this, so the default helpfulness of a model has a proper place (inferred from the Frisson Labs essay: "helpfulness is not the same thing as personhood").
- **Something to show.** The product of play is a performance for others. Autoplay is how the play runs. Today the author "sometimes watches an Autoplay run" (known, `PRODUCT.md`), so the watcher's seat already exists for one person.
- **Not `75-K4`.** There the engine is a director that deals beats to the player. Here the player directs.

#### What `VISION.md` would say

> - **The player directs.**
>   A company of actors plays the Characters. The player gives notes, and an actor can answer.
>   In SillyTavern, by contrast, the player is one of the voices.
> - **A scene has takes.**
>   The player keeps the best parts of each take, and the prompt book holds the result.
> - **A story is rehearsed, then performed.**
>   A performance is an Autoplay run that follows the prompt book. Other people can watch it.

#### What it would take

- **The engine.** Scenes as a unit (`75-F1`, `75-A1`, `75-H6`), a take of a whole scene (F61), notes to one Character (F62), one model call for each Character on stage (F70), the prompt book (F66), a clean view for watchers (F67), and a store for actors that outlives a Game and a World (F63, near `75-K3`).
- **The World data.** A World written as a play: acts, slots for scenes (`75-K1`), and a want for each Character (`75-J1`).
- **The models.** A strong model for the actors' talk about the craft, and a cheap one for the lines. A voice for each actor: OpenRouter lists 49 speech models (known, read 2026-12-12).
- **Cost and time.** One call for each Character makes a scene three to five times the cost of today (guessed). An evening with four takes of three scenes is 300 to 600 calls. I guess $0.30 to $3.

#### Risks, and what would make it fail

- **Directing is work.** It suits a person who likes to tune. That is the owner (known, `PRODUCT.md`: he "plays and tunes"). It may not suit a released player.
- **The note changes nothing.** If take 2 is not visibly different because of the note, the whole frame is decoration. This can be measured before anything is built: give a note, and compare the takes.
- **The actor is a second mask with nothing behind it.** Its talk about craft could be the "therapist" voice that the Frisson essay names.
- **No one comes on Saturday.** Then the performance is a replay for one person.
- **It fails if** the player still wants to be in the story. Then the Company is a slower way to do what Impersonate does.

#### The chosen differences

D1 stays: the World is a play. D2 stays, and the prompt book joins the state. D3 changes: a Stage mode writes speech and stage directions. D4 changes most: Autoplay is the normal way a scene runs. D5 changes: a rehearsal room replaces the Game tab, and notes replace much of the tuning.

#### Starting points

None. It comes from the theatre: rehearsal, notes, takes, the prompt book, a repertory company. It touches the owner's steering tools, but it did not start from them.

### Future 5. The Practice World

**A World made in ten minutes from the player's real situation, to rehearse what is hard to try in life: a hard conversation, a language, another person's view.** *Starts from none of the four. Away from the vision.*

#### A scene of play

On Friday, Amira must tell her business partner Daniel that she wants to leave the company. It is Wednesday evening.

She opens Chronicler and picks "Rehearse a conversation". The engine asks her questions for ten minutes. Who is he? How does he talk when he is cornered? What is she afraid he will say? Where will they meet? Then it shows her what it made: one Room (the café near the office), one Character (Daniel), and herself as the Persona. She corrects the card: "He does not shout. He goes quiet." The engine also keeps three things about Daniel that it does not show her yet: his trust in her, his fear about money, and what he already suspects.

She plays in Dialogue mode: speech only, and one line for what she sees. Her first try opens with an apology. Daniel goes quiet. In twelve exchanges it ends badly.

The debrief shows the talk as a line, with Daniel's trust under it. The line drops at one point. "Here you said: it is not about you. Daniel heard: it is about me." She goes back to that Message and tries three other sentences. The debrief shows how each one goes.

Then she changes seats. She plays Daniel, and the engine plays Amira with the sentences she used herself an hour ago. She hears her own opening from the other chair. It sounds like an accusation.

She sets Daniel one step harder and plays once more, by voice this time. By Thursday night she has a first sentence that she trusts. The debrief ends with the same line each time: "This Daniel is made from what you told me. The real one may answer differently."

A second, shorter picture: Jonas learns Spanish. He plays Redmist Estate in Spanish at his level. The Characters use the words he knows and five new ones in each scene. When he makes a mistake, Lisette says the sentence back correctly in her answer, inside the story. After the evening he has fourteen new words, each with the line of the story where he met it.

#### What is different from today

- **The aim is outside the story.** The player wins when she is more ready on Friday.
- **The World is personal and short-lived.** An interview writes it. Today an author writes a World, and many Games share it (known, `VISION.md`).
- **The mechanics exist, with other names.** Swipe is "try that line again". Impersonate is "show me a line I could say". Autoplay is "play it without me". The Swipe state is "go back to before it went wrong" (known words, `CONTEXT.md`; the mapping is inferred). No other future uses as much of the engine as it is.
- **New parts.** The interview, Dialogue mode, the hidden state of one Character, the debrief, the change of seats, a dial for how hard a Character is, and voice.
- **The research exists.** Recent papers use LLM role-play with a game master to teach casual speech in a second language, use interactive fiction for perspective-taking, and use it to retell one's own story (known, the abstracts of arXiv 2511.15504, 2505.05786 and 2609.12537, read 2026-12-12). I read no results, only abstracts.

#### What `VISION.md` would say

> Chronicler is a place to rehearse.
>
> - **A World can be made from the player's own life.**
>   The engine asks, writes a small World, and the player corrects it.
> - **The engine keeps the state of the other person.**
>   It says what he trusts, what he fears and what he knows. The debrief shows which line moved it.
> - **The player can change seats.**
>   The player plays the other side, and the model plays the player.
> - **There are three Narrator Modes.**
>   Novel, Interactive Fiction, and Dialogue, which is speech only.

#### What it would take

- **The engine.** The interview that writes a World (F83), a mood and a trust value for a Character (`75-A3`, `75-A4`), private thoughts (`75-J3`), Dialogue mode as a prompt preset and a view (F84), the debrief (F85, near `75-H2`), a change of seats (F86), and voice in and out (F97).
- **The World data.** Very small Worlds, and a shelf of templates: a pay talk, a break-up, a job interview, a talk with a doctor (F93).
- **The models.** A model that can stay unhelpful in character. A local model matters here more than in any other future, because the Character is a real person (`75-I8`). Open models that a strong home machine can run are listed today, for example `google/gemma-4-26b-a4b-it` and `qwen/qwen4-35b-a3b` (known names, OpenRouter, read 2026-12-12; their sizes are inferred from the names). I don't know whether one of them plays a difficult person well.
- **Cost and time.** A rehearsal of 15 exchanges is 15 to 45 calls, under $0.05 on a cheap model (guessed). Voice needs the first word within about a second. The first piece of a streamed Narration arrived after 0.96 to 1.89 s in a probe (known, `work/issues/pending/30-feature-stream-the-narration-to-the-screen.md`).

#### Risks, and what would make it fail

- **The model's Daniel is not Daniel.** A person may trust a rehearsal too much. The use is close to therapy for some people, and the owner may not want that duty.
- **Privacy.** The details of a real person go to a model provider, unless the model is local.
- **It is not a game.** The owner wrote: "It is a game" (known, `owner-ideas.md`). This is the future that is furthest from that sentence.
- **It fails if** the Character gives way too easily. A Daniel who agrees after two exchanges teaches nothing.

#### The chosen differences

D1 is **dropped**: the World is made by the player, for a few Games in one week. D2 stays and is the centre: the hidden state and the debrief. D3 changes: a third mode. D4 changes: Autoplay shows the player the scene from outside. D5 changes: the debrief replaces the tuning tabs.

#### Starting points

None. It comes from flight simulators, from role-play in training and in drama therapy, and from language classes.

### Future 6. The World Next Door

**The World runs on the real calendar and reaches the player by letter, voice note and call; a scene at the desk is the peak of a week, not the whole game.** *Starts from none of the four. Away from the vision.*

#### A scene of play

November 2028. It is also November in Islaport. Lena's Game is named "Thirty days at Redmist". It began on the day after the funeral, and it ends on the day the will is read. Today is day 9.

At 07:40 her phone shows the morning post. There is a letter from Jezebel: the foundation's accounts are short by a sum that she will not put on paper. There is a note of two lines from Lisette. There is the front page of the Islaport Courier, with a paragraph about the Redmist family. Lena answers Jezebel in three sentences on the tram. That is her whole move for the morning.

At 13:00 a voice note comes from Carla, twenty seconds long, in Carla's voice. Someone stood at the gate last night.

Since Monday the post has said that Gabriella asks to see Julian on Thursday evening in the Guest Wing. The meeting is in Lena's own calendar. On Thursday at 19:30 she sits at the desk and plays a scene of 25 Cycles in the dashboard, in Novel mode, as today. The week is in the scene. Gabriella has read the Courier. Jezebel has acted on the letter.

Lena did not open the Game on day 6. The World did not wait: the gardener gave notice and left. She learns it from a letter on day 7.

On day 30 the will is read, and the Game ends. She gets the month as a small book: every letter, every note, the four scenes, and the Courier of each day.

#### What is different from today

- **Time.** Today a Game moves only when the player sends or an Autoplay run plays (known, `docs/diataxis/reference/game_flow.md`). Here a day in the World is a real day, and a missed day has a price.
- **Three speeds.** A letter is one Input for a day. A call is three minutes of speech. A scene is today's play.
- **Reach.** The World comes to the player: a notification, a calendar entry, a voice note. Today the player comes to the dashboard.
- **An end date.** The Game is finite, and the player knows the day it ends.
- **A life off stage.** Each night the engine decides what each Character did (`75-J2`, `75-K12`). This future goes past both: the clock is the real one, and the results arrive as post.
- **Overlap with the family.** Marinara has a Conversation mode like direct messages, a social feed where characters post, and audio and video calls (known, README at `743be3a`). I infer that it does not have one authored World with a calendar, where the letters, the calls and the scenes are one Game with one state. I did not check this in its code.

#### What `VISION.md` would say

> - **A World has a calendar, and it is the player's calendar.**
>   A day in the World is a day for the player. The World does not wait.
> - **A Game has three speeds.**
>   A letter, a call and a scene belong to one Game and change one state.
> - **A Game ends on a date.**

#### What it would take

- **The engine.** A World clock tied to real dates (`75-A2`), a step for each night, new kinds of Message (letter, note, newspaper, call), delivery to a phone, a calendar file, a phone view (`PRODUCT.md` wants one), and voice (F104, F105).
- **The limit of a local install.** `PRODUCT.md` says a release is a local install with no accounts (known). A laptop that sleeps cannot send a morning post. So either the engine works out the missed nights when it starts (F108), or it runs on a machine that is always on. The second choice moves away from `PRODUCT.md` (inferred).
- **The World data.** A calendar of authored events (Triggers with dates, `75-B7`), a want for each Character (`75-J1`), a writing voice for each Character's letters, and a newspaper.
- **The models.** Cheap ones for the night step and the letters. A speech model for the notes. A model that takes speech in and gives speech out for a call: one is listed at $0.60 and $2.40 per million tokens (known, `openai/gpt-audio-mini` on OpenRouter, read 2026-12-12).
- **Cost and time.** Five night steps and three letters are about ten calls a day, about $0.01 (guessed). A scene of 25 Cycles is about $0.02 (inferred from $0.08 per 100 Cycles). A month costs under $2 without calls (guessed).

#### Risks, and what would make it fail

- **It nags.** The player mutes it on day 4 (guessed). A slow game must be worth thirty seconds each morning.
- **Small forms are hard.** A note of three lines must be good. A weak narrator hides better in a long Narration (guessed).
- **Events with no witness feel random.** "The gardener left" needs a cause that the player can find afterwards.
- **A Character that calls you** is the road of companion apps. Some people grow dependent on such a voice. The owner may not want that audience.
- **It fails if** the letters and the scenes do not change each other. Then it is a chat app beside a game.

#### The chosen differences

D1 stays and gains a calendar. D2 stays and gains time. D3 changes: a letter and a call are new forms of Narration. D4 changes: the night step is Autoplay with no Persona, and "play my day for me" is Autoplay with one. D5 is **dropped** as the only place of play. The dashboard stays for scenes and for tuning.

#### Starting points

None. It comes from novels in letters, from play-by-mail games and from alternate-reality games. Its overlap with Marinara is named above.

## 4. The long list

144 options in nine groups. Each row says what the player or the author sees. "Serves" names the futures by number (1 Chronicle, 2 Foundry, 3 Referee, 4 Company, 5 Practice World, 6 World Next Door; 0 is future zero, the Living Text Adventure). Every size is guessed: **S** small, **M** medium, **L** large, **XL** very large. A star (★) marks a fantastical option. Where an option stands on an option of issue 75, the row names it.

### A. The story as a thing you keep

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F1 | **Read from the first page.** The story log scrolls back to Message 1 (pending 19 and 23). | all | M |
| F2 | **Chapters with titles.** The engine proposes a chapter break and a title, and the player renames it (`75-H6`, `75-F1`). | 1, 2, 4 | S |
| F3 | **"Previously".** A Game that was closed for more than a day opens on half a page of recap, with the open matters. | 1, 6 | S |
| F4 | **Ask the Chronicler.** A question about the story gets an answer with quotes and links to the Messages. | 1, 4, 5 | M |
| F5 | **Bind a book.** A Game or a Book becomes one file to read: chapter titles, a cover, the portraits. Marinara exports text, Markdown and a styled HTML story (known, README). | 1, 2, 4, 6 | M |
| F6 | **Go on from the last page.** A reader of a shared book starts a Game of their own from its final state. | 1, 2 | M |
| F7 | **The annals.** One line for each scene or day, as a timeline that links to the pages. | 1, 6 | S |
| F8 | **A file for each Character.** What happened between this Character and the Persona in this Game, with quotes. | 1, 4, 6 | M |
| F9 | **Promises and debts.** A page of what was promised, to whom, and whether it was kept (`75-A8`). | 1, 6 | M |
| F10 | **Notes in the margin.** The player writes a note on any Message. A marked note reaches the narrator. | 1, 4 | S |
| F11 | **A shelf of best scenes.** The player marks a scene, and the shelf holds the marked scenes of all Games. | 1, 2 | S |
| F12 | **"Since the start".** Each Character has a page for this Game that says who they have become. The player can edit it, and the narrator reads it. | 1, 4, 6 | M |
| F13 | **Skip time.** "Three weeks pass." The engine writes what happened as one page of the chronicle, and the state moves with it. | 1, 6 | M |
| F14 | **Seasons.** A Game closes a Book and opens the next one with a new Scenario by the author. The state carries over. | 1, 2 | M |
| F15 | **The heir.** A new Game starts in a World where an earlier Game is history, with a new Persona (near `75-K3`). | 1 | L |
| F16 | **The gazetteer.** Every place the story made, with what happened there (`75-G6`). | 1 | S |
| F17 | **A reader's link.** Another person on the home network reads a Game and cannot change it. | 1, 4 | S |
| F18 | **The other account.** The same events as one Character would tell them, for example Gabriella's diary of the month. | 1, 4, 6 | M |
| F19 | **Retell.** A finished Game is written again in another person, tense or style, as a new book. | 1 | M |
| F20 | **The whole story in the prompt.** A setting of the Connection for 1M-token models, with the cost of each call shown. | 1 | S |
| F21 | **A gallery of dropped Swipes.** Every Swipe that the player did not keep, as the roads not taken. | 1, 4 | S |
| F22 | **Dreams.** When a Game was idle for a night, a Character's dream of the last events waits on the next page. ★ | 1, 6 | S |

### B. Making and publishing Worlds

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F23 | **A World from notes.** The author pastes a setting. The draft World shows, for each part, the lines of the notes it came from. | 2, 5 | L |
| F24 | **A World from a card.** A SillyTavern card and its lorebook come in, and the engine proposes Rooms and Triggers. Redmist Estate came from converted cards (known, pending 60). | 2, 3 | M |
| F25 | **A World from an old book.** A novel in the public domain becomes a World. Glagol sells classics as short visual novels of "about ten minutes an episode" (known, `https://playglagol.tech/`, read 2026-12-12). | 2 | L |
| F26 | **A World from a real place.** A floor plan, a street map or photos become the map of Rooms. Uncracked City sets each case in a real city (known). | 2, 5, 6 | L |
| F27 | **Test Personas.** A set of model players with different habits: one hurries, one flirts, one breaks rules. | 2 | S |
| F28 | **The crowd playtest.** Many Autoplay runs at once, and a report in the morning (`75-D9` is one run). | 2 | L |
| F29 | **Where the Games went.** A map of the Rooms that were entered, the share of each Character in the text (`75-A15`), the Triggers that fired, the endings reached. | 2 | M |
| F30 | **Where the Games stopped moving.** The report lists loops and interviews (`75-C8`, `75-D2`), with the page. | 2 | S |
| F31 | **Three best and three worst scenes.** The report picks them, and the author reads them. | 2 | M |
| F32 | **Two versions, one crowd.** The same test players play two versions of a World, and the report compares. | 2 | M |
| F33 | **A World pack.** One file with the World, the Characters, the art, the prompt preset and a title page. | 2, 3 | M |
| F34 | **A solved World.** A World cannot be published until a model player has reached each ending. Uncracked City does this for each case (known). | 2 | M |
| F35 | **The Printed edition.** The Foundry compiles a World into passages and choices. Play needs no model. ★ | 2 | XL |
| F36 | **The mixed edition.** A printed passage shows at once. A typed Input that is not on the page goes to the narrator (near `75-E8`). | 2 | L |
| F37 | **A paper gamebook.** The Printed edition as a PDF with numbered sections. | 2 | M |
| F38 | **Export to Twine or Ink.** The Printed edition in the formats of the classic tools. | 2 | M |
| F39 | **A check of the World.** Rooms that cannot be reached, Characters in no Scenario, Triggers that cannot fire. | 2, 3, 0 | S |
| F40 | **The author's commentary.** Notes on Rooms and Triggers that a player may read after an ending. | 2 | S |
| F41 | **World versions.** A Game says which version of its World it started on. | 2, 3 | M |
| F42 | **A shelf of Worlds.** A folder on the machine, and a public list of packs with no accounts. | 2, 3 | M |
| F43 | **Remix.** An author copies a World and changes its cast or its century. | 2 | S |
| F44 | **The World's bible.** The engine writes the author's document from the World data, with every secret. | 2 | S |
| F45 | **A helper in the World tab.** The author says what to change, and the helper edits the World. Marinara has "Professor Mari" for lorebooks and themes (known, README). | 2 | L |
| F46 | **A World written by its Games.** The ten best Games of a World become proposals for new Triggers and Scenarios, which the author accepts or drops (`75-K8`, `75-B11`). | 2, 1 | L |
| F47 | **A detective kit.** Suspects who lie, a solution that can be checked, and a screen where the player names the culprit (`75-A6`, `75-J6`). | 2, 3, 0 | L |
| F48 | **A trailer.** Thirty seconds of video for the title page of a World. | 2 | M |

### C. The engine as a service

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F49 | **A tool server for assistants.** Three tools: read the scene, ask for a ruling, record the outcome. | 3 | L |
| F50 | **A SillyTavern extension.** A state panel beside the chat, and a ruling in the prompt. | 3 | L |
| F51 | **A ruling before the Narration**, as a call that any client can make (`75-G3`, `75-E6`). | 3, 0 | M |
| F52 | **The scene as plain text.** One address returns what a narrator must know now. Eremoterra serves each place this way (known). | 3 | S |
| F53 | **A chat bot for a group.** Friends play one Game in their group chat. | 3, 4 | M |
| F54 | **A terminal client.** | 3 | S |
| F55 | **A second player from another client** joins the same Game as another Character (`75-K5`). | 3 | L |
| F56 | **Events for other tools.** A lamp, a music player or a script can react to "a Trigger fired". | 3, 6 | S |
| F57 | **The player writes, the engine rules.** The player writes the Narration by hand, as in a solo journal game. The engine keeps the state and says no. | 3, 5 | M |
| F58 | **Rule packs.** A World picks a set of rules: clues for a mystery, meters for a romance, supplies for survival (the game-rules map). | 3, 2, 0 | L |
| F59 | **The log of rulings.** Every ruling with its reason (`75-H2`). | 3, 2 | S |
| F60 | **Paste a Narration.** The player pastes text from any chat, and the engine reads it and updates the state. | 3 | M |

### D. The stage

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F61 | **Scenes with takes.** A scene is a unit, and a take replaces the whole scene. | 4, 1 | L |
| F62 | **A note to one Character**, out of character, and the actor's answer. | 4 | M |
| F63 | **Actors.** A player of parts who lasts across Worlds and remembers the director (near `75-K3`). ★ | 4 | L |
| F64 | **Casting.** The player chooses the actor of a Character: a style, a model and a voice. | 4, 2 | M |
| F65 | **Blocking.** The player places Characters on the map before a scene, and sets who enters when (`75-G8`, `75-A11`). | 4 | M |
| F66 | **The prompt book.** The beats and the notes of each scene. A performance follows it. | 4 | M |
| F67 | **A performance.** An Autoplay run for watchers, in a clean view with no controls. | 4, 2 | M |
| F68 | **Join two takes.** The first half of one take and the second half of another. | 4 | M |
| F69 | **Stage mode.** The Narration is a script: speech and stage directions. | 4, 5 | M |
| F70 | **One call for each Character.** Each actor has its own prompt and does not see the secrets of the others (`75-J3`). | 4, 5, 6 | L |
| F71 | **The green room.** The player talks with an actor after the show. | 4 | S |
| F72 | **The understudy.** Another model takes over one Character in the middle of a Game, and the player compares. | 4, 2 | M |
| F73 | **Cards from the audience.** A watcher plays one event card in each act. | 4 | M |
| F74 | **A table read.** The engine reads a scene aloud with all voices before the player enters it. | 4, 6 | M |
| F75 | **An improvised night.** A performance from a premise only, with no prompt book. | 4 | S |
| F76 | **First night and director's cut.** Two kept versions of one play. | 4, 1 | S |
| F77 | **The critic.** After a performance, a review appears in the newspaper of the World. | 4, 2 | S |
| F78 | **A chorus.** One voice that comments on the action and takes no part in it. The player turns it on or off. | 4 | S |
| F79 | **The serial.** A World airs one episode each night, and the watchers vote on the cliffhanger. ★ | 4, 6 | L |
| F80 | **The engine plays for the window.** A page that always shows a running Autoplay Game, like the attract mode of an arcade machine. | 2, 4 | S |
| F81 | **Two models, two Personas, one World.** Two model players want opposite things, and people watch. | 2, 4 | M |
| F82 | **A prediction slip.** Before a run, the watcher writes what will happen. The end of the run scores it. | 4, 2 | S |

### E. Practice

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F83 | **An interview that writes a World.** Ten minutes of questions give one Room, one or two Characters and a Persona, and the player corrects them. | 5, 2 | L |
| F84 | **Dialogue mode.** A Narrator Mode with speech only, and one line for what the Persona sees. | 5, 4, 6 | M |
| F85 | **The debrief.** The talk as a line, with the hidden state of the Character under it, and the sentence that moved it (`75-H2`, `75-A4`). | 5, 4 | M |
| F86 | **Change seats.** The player plays the other side, and the model plays the player from the player's own earlier lines. | 5, 4 | M |
| F87 | **A dial for each Character.** More guarded, less patient, more tired. | 5 | S |
| F88 | **Three ways from this line.** The engine plays three short continuations of one Input side by side (`75-K6`). | 5, 1 | M |
| F89 | **A coach in the margin.** One quiet line of advice, only when the player asks. | 5 | S |
| F90 | **A language level.** The Characters speak at the player's level, new words have a gloss, and a Character repeats a wrong sentence correctly inside the story. | 5 | M |
| F91 | **A word deck from the story.** The new words of an evening, each with the line where the player met it. | 5 | S |
| F92 | **Any World in any language**, also mixed: the Characters speak Spanish and the narrator writes English. | 5, 1 | M |
| F93 | **Situation templates.** A pay talk, a break-up, a job interview, a talk with a doctor or a landlord. | 5 | S each |
| F94 | **A day in another person's place.** A short authored World where the player is someone unlike them (the abstract of arXiv 2505.05786). | 5, 2 | M |
| F95 | **A seat in history.** A World at a real moment, with its sources, written by a teacher. | 5, 2 | L |
| F96 | **A class plays.** Twenty-five students play one World, and the teacher sees where each one went. | 5, 2, 3 | L |
| F97 | **Voice in and out.** The player speaks and the Character answers in speech. | 5, 6, 4 | L |
| F98 | **Nothing leaves the machine.** A whole rehearsal runs on a local model (`75-I8` is the decision model only). | 5 | M |
| F99 | **Say it again.** The player repeats one exchange until it is right, and keeps the best line. | 5 | S |
| F100 | **A letter that is never sent.** The player writes to a Character made from a real person. The reply is marked as fiction. It is a sensitive use. ★ | 5, 6 | S |

### F. Time and reach

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F101 | **The World's calendar is the real calendar** (`75-A2` is a clock inside the story). | 6, 1 | M |
| F102 | **The morning post.** Letters and notes are kinds of Message, and one answer is the move of the day. | 6 | M |
| F103 | **The newspaper of the World.** One page a day about what happened, with the player's own acts in it. | 6, 1, 2 | M |
| F104 | **A voice note** from a Character, in that Character's voice. | 6, 4 | M |
| F105 | **A call.** Three minutes of live speech with one Character. Marinara has calls in its Conversation mode (known, README). | 6, 5 | L |
| F106 | **Appointments.** A Character asks to meet at a time, and the meeting goes into the player's calendar. | 6 | S |
| F107 | **The World does not wait.** A missed day happens without the player (`75-K12`, `75-J2`). | 6 | M |
| F108 | **Catch-up at the start.** A local install works out the missed nights when it starts, and delivers the post of each. | 6, 1 | M |
| F109 | **A Game with an end date.** The player knows the day it ends (`75-K2`). | 6, 2 | S |
| F110 | **A phone view.** Read the post and answer in one line (`PRODUCT.md` wants a phone). | 6, 1, 2 | M |
| F111 | **One move a day.** A whole Game by post, as in play-by-mail. | 6 | S |
| F112 | **A sitting with a length.** The player says "I have twenty minutes", and the story reaches a resting point in that time (near `75-D4`). | 1, 2, 6 | M |
| F113 | **The house is the map.** The Rooms are bound to the rooms of the player's home. The phone in the kitchen is the Kitchen. ★ | 6 | L |
| F114 | **The player's weather.** Rain and daylight in the World follow the player's town. | 6 | S |
| F115 | **A letter on paper.** A letter as a file to print, or sent by a postcard service. ★ | 6 | S to L |
| F116 | **A letter game for three friends.** Each friend holds the post of one Character. | 6, 3 | L |
| F117 | **A diary to find.** A Character keeps a diary in the World, and the Persona may come across it (`75-J3`). | 6, 1 | M |
| F118 | **Events on real dates.** The author writes what happens in the World on 24 December. | 6, 2 | S |

### G. The senses

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F119 | **The Narration read aloud**, with a voice for each Character (`75-K10` is sound and light). | 4, 6, 1 | M |
| F120 | **One picture for a chapter**, at its key moment, not for each Message (`75-K11` draws the Room). | 1, 2 | M |
| F121 | **Faces and clothes from the state** (`75-H4`, `75-A10`, the character-art-from-code map). | all | M |
| F122 | **A score.** Music that follows the tension of the scene (`75-A13`). A music model is listed (known, `google/lyria-3-pro-preview` on OpenRouter). | 4, 6 | M |
| F123 | **A scene to walk into.** A world model renders three minutes of one scene from the state. Afterwards the engine reads what happened and updates the state. Genie 4 is the first such model with dialogue, and it holds only short sessions (known). ★ | all | XL |
| F124 | **Rooms as places made from code.** At authoring time, agents build each Room as a 3D scene for the browser. One public project builds whole city blocks this way (known, `github.com/PhiloLabs/fable51-worlds`, read 2026-12-12). ★ | 2 | XL |
| F125 | **A panorama for each Room.** A panorama model is listed (known, `tencent/hy-world-2.1-panorama` on OpenRouter). | 2 | M |
| F126 | **A talking portrait** for a call. Avatar models are listed (known, `heygen/heygen-avatar-6` on OpenRouter). | 6 | L |
| F127 | **A comic page** of a chapter. | 1, 2 | L |

### H. Other seats

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F128 | **Play any Character.** The player picks Gabriella as the Persona, and Julian becomes a Character. | 4, 5, 1 | M |
| F129 | **Play the World.** The player writes the Narration, and a model plays the protagonist. | 4, 3 | M |
| F130 | **Traces of other Games.** Rumours in a World come from what happened in other Games of it (`75-K3`, `75-K8`). ★ | 1, 2 | M |
| F131 | **A crossing.** A Character walks from one World into another, with their file. ★ | 1, 4 | M |
| F132 | **A contest of prompt presets.** Presets play the same World, and readers vote without the names. | 2 | M |
| F133 | **A bedtime World.** A child chooses, a parent reads aloud, and the story ends in fifteen minutes. | 5, 6 | M |
| F134 | **The oracle.** The player asks a Character a real question. The answer comes in character, from the World, and is marked as fiction. ★ | 5 | S |
| F135 | **A novelist's sandbox.** A writer puts the cast of their own novel into a World to see what they would do. One research app works with scenes and beats for fiction writers (known, the abstract of arXiv 2606.14411). | 2, 4, 5 | M |
| F136 | **Games with one rule.** "You may only ask questions." "You may never leave the Room." | 2, 5 | S |

### I. For a stranger

| Id | What the player or the author sees | Serves | Size |
|---|---|---|---|
| F137 | **A first run with no key.** A small local model, or a free model, writes the first Narration within two minutes. OpenRouter lists 14 free models (known, read 2026-12-12). | all | M |
| F138 | **A login in place of a key.** The player uses a model subscription they already pay for. Marinara offers this for three providers (known, README). | all | M |
| F139 | **A player's screen.** One switch hides the tuning tabs. Today "every player sees every tab" (known, `PRODUCT.md`), and ticket 09 of the dashboard-design map is open on this. | 1, 2, 6 | S |
| F140 | **Words as they are written.** The Narration streams to the screen (pending 30). | all | M |
| F141 | **A demo World.** Thirty minutes, with an ending, made to show the engine to a stranger. | 2, all | M |
| F142 | **A cost meter.** "This Game has cost $0.42." | all | S |
| F143 | **Dials for content.** A World states its rating, and the player sets limits. | 2, 5 | S |
| F144 | **One file to install.** | all | M |

## 5. What helps in every future

These ten steps pay off whichever future the owner picks. The "Futures" column is inferred from the scenes of section 3.

| # | Step | Why it helps everywhere | Futures | Work that exists |
|---|---|---|---|---|
| 1 | **The whole story can be read and kept** (F1, F2, F5). | Every future ends with something to read again: a Book, a best scene in a report, a take, a debrief, the post of a month. | all | Pending 19 and 23 |
| 2 | **The scene is a unit.** | Today the units are the Message and the Swipe (known, `CONTEXT.md`). A chapter (1), a passage (2), a scene for a client (3), a take (4), a rehearsal (5) and an appointment (6) are all scenes. | all | `75-F1`, `75-A1`, `75-H6` |
| 3 | **Several Games run at once, and each run leaves a record.** | The crowd (2), two clients (3), a performance beside a rehearsal (4), a change of seats (5), the night step (6). | 2 to 6 | Pending 01, 03 and 66 |
| 4 | **A Narrator Mode is data, not a list of two.** | A mode is a prompt preset and a view of the Message. Five futures add a form: a Printed passage (2), a script (4), speech only (5), a letter and a call (6). | 2, 4, 5, 6 | D3 of `VISION.md` says "two" |
| 5 | **A Character has something of its own:** a want, a mood, a thing it hides. | It is the base of a file that changes (1), a suspect who lies (2), a ruling (3), an actor's part (4), a hard counterpart (5), a life off stage (6). | all | The game-rules map; `75-J1`, `75-A3`, `75-A4`, `75-J3` |
| 6 | **A Game can end.** | A Book (1), "plays in 90 minutes" (2), a final curtain (4), a rehearsal (5), day 30 (6). | 1, 2, 4, 5, 6 | `75-K2`, the game-rules map |
| 7 | **The Narration streams.** | Voice needs the first word in about a second (4, 5, 6). Every reader waits less. | all but 3 | Pending 30 |
| 8 | **A first run with no key** (F137, F138). | Each future has a second person, and that person has no Connection. | all | None found |
| 9 | **One new World, written for the chosen future.** | No future can be judged on the data of today: Redmist Estate has 11 Rooms, 5 Characters, 1 Scenario and 1 Trigger (known). A play in five acts, a lighthouse with four endings, or thirty days with a calendar can be written first and played with today's engine and workarounds by hand. This is the cheapest test of any future (inferred). | all | None found |
| 10 | **An Autoplay run has a goal and a result.** | The run is the instrument of five futures. | 2 to 6 | `75-D5`, `75-D9`, pending 03 |

Three open efforts do **not** help in every future (inferred). Art for Characters matters only where there is a screen of ours: not in 3, and little in 5. The tuning of prompt presets loses its place in 3, where the client owns the prose. The design of the six dashboard tabs is replaced in 3, 4 and 5.

## 6. The open work in each future

**N** the future needs it. **h** it helps. **–** no effect. **U** the future makes it unimportant. Every cell is inferred. The open maps about how the repo is built (audits, retros, work records, quality tools, state machines, `agnesse-and-tear`, `comparison-research`, `reframe`, `pi-explain`) are out of scope, and no future changes them. The pending bugs and chores that are not in the table have no effect on the choice.

| Open work | 1 Chronicle | 2 Foundry | 3 Referee | 4 Company | 5 Practice | 6 Next Door |
|---|---|---|---|---|---|---|
| Map: game-rules (facts, Triggers that ask, endings) | h | N | N | h | N | N |
| Map: character-and-persona-editor | h | N | h | N | N | h |
| Map: character-art-from-code | h | h | U | h | U | h |
| Map: dashboard-design | N | N | U | U | U | h |
| Map: prompt-evals | N | N | U | N | N | N |
| 01 Two Games in two tabs | – | N | N | N | h | N |
| 03 History of Autoplay runs | – | N | h | N | h | h |
| 19, 23 Scroll back through the story | N | h | U | h | h | N |
| 30 Stream the Narration | h | h | U | N | N | N |
| 39 Release Send when the Narration is saved | h | – | – | – | h | – |
| 58 A failed turn gives the Action back | h | h | – | – | h | h |
| 60 Merge global rules into the description | – | h | h | – | – | – |
| 61 Build the memory view | N | – | h | h | – | h |
| 62 The memory type a person chooses | N | – | – | – | U | – |
| 66 LLM messages know their Game | – | N | h | h | – | h |
| 77 An agent that corrects a Narration | h | h | U | h | – | h |
| 78 Story memory fails at reasoning "low" | N | – | – | h | U | h |

How to read the table:

- **The Chronicle needs the most of the open work.** It is the future the open work already points at (inferred).
- **The Referee makes the most of it unimportant.** It moves the prose, the screen and the art to another program.
- **Pending 01, 03 and 66 are needed by four futures,** and each of them is small beside a future (guessed). They are step 3 of section 5.
- **The prompt-evals map is needed by five futures.** Each of them has a claim that only a measurement can settle: a note changes a take (4), a Character holds its ground (5), a note of three lines is good (6).

## 7. Questions for the owner

1. **Who is the second person, after you?** A player, a World author, a watcher, or someone who rehearses. *Waits:* the choice between 2, 4 and 5; F137 to F144.
2. **Is the player always the protagonist?** Or may the player direct, play any side, or write the Narration. *Waits:* 4; F86, F128, F129.
3. **Must it be a game?** You wrote "It is a game". A rehearsal for Friday is not one. *Waits:* 5; F57, F100, F134.
4. **Is the narrator the product, or the World and its state?** Would you let another program write the prose. *Waits:* 3; F49 to F60.
5. **How long is one story?** An evening, thirty real days, or a year. *Waits:* 1, 2, 6; F14, F109, F112.
6. **May a model write the first draft of a World?** In the scenes, each drafted part cites the author's notes, and the author approves it. Or does "authored" mean written by hand. *Waits:* 2, 5; F23 to F26, F83.
7. **May the World reach out to the player,** by notification, calendar or voice? And may the engine then need a machine that is always on, against `PRODUCT.md`. *Waits:* 6; F101 to F108.
8. **Do you want a voice?** For reading aloud, for notes, or for live speech. *Waits:* 4, 5, 6; F97, F104, F105, F119.
9. **Is an edition with no model still Chronicler?** *Waits:* the far end of 2; F35 to F38.
10. **Do you want people who watch?** *Waits:* 4; F67, F73, F79 to F82.
11. **May a Character be a real person?** *Waits:* 5; F83, F100.
12. **Which World do you write next?** A play in five acts, a lighthouse with four endings, thirty days with a calendar, or a second year of Redmist. The answer is a cheap first test of a future. *Waits:* step 9 of section 5.

## 8. Limits and sources

### What I did not read or check

- **No web search tool.** `web_enable` answered "Cannot enable unavailable tools". I fetched pages with `curl` from the shell. My leads came from the search API of Hacker News and from addresses I knew. Search-engine pages gave nothing usable. So the web part is a sample, not a survey.
- **Pages I could not read.** Reddit blocked the fetch. The AI Dungeon pages are filled in by scripts, so I got only the names of its updates. The Table Canon and Loreline pages gave a title and a menu. I do not use them for any claim.
- **The family.** For Marinara Engine I read the README and five docs at one commit, and no code. For SillyTavern I read the release notes only. I did not look at NovelAI, Character.AI, Hidden Door, KoboldAI or RisuAI. So each sentence about what the family does **not** have is inferred.
- **Research.** I read the abstracts of the arXiv papers, not the papers.
- **Models.** The prices are list prices from OpenRouter on one day. I did not find a price for one image, one second of video or one minute of speech. I tested no model.
- **The repo.** I read `VISION.md`, `PRODUCT.md`, `CONTEXT.md`, `README.md`, `game_flow.md`, all of `owner-ideas.md`, the options report of issue 75, the game-rules map, the first lines of the open maps and of 14 pending issues, and the World data. I did not read the owner's raw messages, the tickets inside the maps, or the code, except for a few searches.
- **The vault `/workspace/mrn-wiki`.** I searched it for the names of the family. The files that matched are about coding models and research products, not about role-play engines (known, the search of 2026-12-12). I read none of them in full.
- **The other explorer.** I did not read `futures-opus.md`, or the files `list-opus.md` and `notes-opus.md` in `tmp/79-futures/`.
- **The scenes.** Nothing in a scene was built or tried. The largest unknowns are whether a model holds a story for 2,000 Cycles (1), whether a Printed edition is possible at a good size (2), whether a client's narrator obeys a ruling (3), whether a note changes a take (4), and whether a Character stays difficult (5).

### Sources

All web sources were read on 2026-12-12.

| Source | Date of the source | Used for |
|---|---|---|
| `https://openrouter.ai/api/v1/models`, also with `?output_modalities=` image, video, speech, audio, decisions | live list | Counts of models, context sizes, prices, model names |
| `https://deepmind.google/blog/genie-4-a-new-generation-of-world-simulation/` | 2026-10-27 | Genie 4 and its stated limits |
| `https://github.com/Pasta-Devs/Marinara-Engine`: README, `docs/game/getting-started.md`, and the docs on roleplay, built-in agents, rulesets and Professor Mari | commit `743be3a`, 2026-11-28 | What Marinara Engine has |
| GitHub API, releases of `SillyTavern/SillyTavern` | 1.19.1 of 2026-11-19, 1.19.0 of 2026-09-14, 1.18.0 of 2026-05-03 | Where SillyTavern goes |
| `https://www.frisson-labs.com/ai-npcs-2026` | 2026-05-21 | Why AI characters did not last in games |
| `https://intfiction.org/t/new-intfiction-org-ai-policy/83361` | 2026-12-11 | The forum's policy on generative AI |
| `https://hn.algolia.com/api/v1/` (search, and item 50358352) | 2026-06 to 2026-12 | Leads; the Show HN post and comments on Uncracked City (2026-11-03) |
| `https://eremoterra.com/` | Show HN of 2026-11-05 | The player's own assistant as narrator |
| `https://github.com/PhiloLabs/fable51-worlds` (README) | Hacker News, 2026-09-02 | Places built from code |
| `https://playglagol.tech/` | Show HN of 2026-12-02 | Classics as short visual novels |
| `https://aidungeon.com/`, `/updates`, `/gauntlet`, `/saga` | no date on the pages | Only the names of the updates; no claim rests on them |
| `http://export.arxiv.org/api/query` (abstracts): 2608.08160, 2606.14411, 2511.15504, 2505.05786, 2609.12537 | 2025-05 to 2026-09 | Long consistency; a writers' tool; language learning; perspective-taking; retelling |

Sources in the repo, at commit `f9f24752`:

- `VISION.md`, `PRODUCT.md`, `CONTEXT.md`, `docs/diataxis/reference/game_flow.md`
- `work/wayfinder-maps/future-states/assets/owner-ideas.md`
- `work/issues/assets/75-quantifier-and-fast-decisions/options.md` and `work/wayfinder-maps/game-rules/map.md`
- `work/issues/assets/76-decision-model-usage/survey.md` and `work/wayfinder-maps/prompt-evals/assets/jev.md`
- `work/wayfinder-maps/long-term-memory-and-state/assets/model-context.md` and `issues/08-history-cut.md`
- `work/issues/pending/`: 01, 03, 19, 23, 30, 39, 58, 60, 61, 62, 66, 77, 78
- `data/worlds/redmist_estate/`, `data/worlds/death_flag/`, `data/characters/`

My notes and the fetched pages are in `tmp/79-futures/fable-notes.md` and `tmp/79-futures/web/`.
