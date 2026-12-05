# Reframe report: the expert words for Chronicler Engine

Written on 2026-12-03. Nothing in the repo was changed.

**What this is.** A list of the words that other fields use for the parts of Chronicler Engine, with a guide to when each word is worth using. It starts from `VISION.md`, `PRODUCT.md`, `CONTEXT.md`, `README.md`, `AGENTS.md`, `docs/diataxis/`, the shipped data in `data/`, the source in `src/`, and the map Long-term memory and state.

**The short answer.**

- The gap is mostly not missing knowledge. The memory research of the repo already holds the memory words (Zep, Mem0, LongMemEval, FANToM). The software words are held too (fencing token, single writer, Memento, event sourcing), but only in the work records. Section 9 shows that the files an agent reads do not use them.
- The gap is in three places. First, the fields of dialogue systems and interactive narrative are absent: "storylet", "dialogue state", "user simulator" and "drama manager" appear in no file. Second, the repo describes itself in five different ways. Third, a few of its own words have two meanings.
- The five words that would change the most: **dialogue state tracking**, **action resolution**, **storylet**, **experience manager** and **user simulator**.

Labels: **known** means I read it in a file or on the linked page. **Inferred** means I drew it from what I read. Every link was opened on 2026-12-03. Section 8 says what each page confirmed and what I cut.

---

## 1. What the description could mean

The repo gives five one-line descriptions (section 6.1 lists them). Together they could name three different problems.

| # | The problem | The one term | The sign that tells it apart |
|---|---|---|---|
| A | The engine decides what happens, and the model only tells it. | **World simulator** | State comes first and text follows. The engine can refuse an Action. A text that disagrees with the state is wrong. |
| B | The model writes freely, and a second call reads a small typed state out of the text. | **Dialogue state tracking** | Text comes first and state follows. The engine never refuses a text. A state that disagrees with the text is wrong. |
| C | The engine steers the story toward what the author planned, while the player acts freely. | **Experience manager** (also: drama manager) | The engine holds goals for the plot and picks what happens next. |

**The most likely one is B.** The reasons, all known from the files:

- The Quantifier runs after the text save and reads `<LatestMessage>` (`src/application/agents/quantifier/prompt.rs`). The game rules apply its result. No step runs before the Narrator call to decide an outcome.
- A destination that matches no Room becomes an added Room (`docs/diataxis/reference/game_flow.md`). So the text wins over the map.
- When a state writer fails, the Job keeps the previous state and goes on. The text is never refused.
- The story memory writer has the same shape: it reads Messages that already exist and writes a record of them. `CONTEXT.md` already puts both under one word, **state writer**.
- Problem C is small today. The shipped World has one Trigger (`data/characters/redmist_estate/gabriella.json`), and its only condition is a count of visits.

Problem A is what `README.md` claims ("resolves player actions") and what a reader expects from "text-adventure engine". The research says why A is hard to hand to a model: GPT-4 was "an unreliable world simulator" on text game state changes ([Wang et al., ACL 2024](https://arxiv.org/abs/2406.06485)).

---

## 2. The terms, ranked by how much each would change what gets built

Each term has five parts: the meaning, the part of Chronicler it names, a real use with a link, what it lets you ask an agent for, and the words the repo uses today.

### 1. Dialogue state tracking (DST), with **slot** and **joint goal accuracy**

- **Meaning.** After each turn of a conversation, a tracker fills a fixed set of named fields (slots) from the text.
- **It names.** The Quantifier and the Swipe state. The slots are the Room and the Characters present.
- **Real use.** "Dialogue State Tracking (DST) is of paramount importance in ensuring accurate tracking of user goals and system actions" ([Feng et al., EMNLP 2023](https://arxiv.org/abs/2310.14970)). The standard score is joint goal accuracy: "the average accuracy of predicting all slot assignments for a turn correctly" ([DSTC8 task page](https://github.com/google-research-datasets/dstc8-schema-guided-dialogue/blob/e852981a/dstc8.md)).
- **It lets you ask for.**
  - "Label 100 stored Narrations with the right Room and Characters present. Report the joint goal accuracy of the Quantifier preset on each Connection."
  - "What does a new slot (items, wounds) cost in joint goal accuracy?"
  - "Find DST work that compares a full-state answer with an update answer." The engine already chose the full-state answer and computes the diff itself.
- **In the repo today.** The Quantifier "detects", "extracts", "reads", "quantifies" and does "the analysis", depending on the file. Its accuracy has no number. The one measured sign is 14 to 20 wrong State lines in one trial story (map Long-term memory and state, Out of scope).

### 2. Action resolution

- **Meaning.** The step that decides what an attempted action really does, apart from the telling of it.
- **It names.** A step that the engine does not have. The system preset gives the job to the Narrator: "Treat the player's input as an attempted action", "Judge the player's attempted actions with success or failure" (`data/prompt_presets/system/default.json`). The Narrator decides and tells in one answer.
- **Real use.** Intra, an LLM text adventure: the goal is "to identify the difference between 'what the player does' and 'what the player attempts to do'", and "the action resolution is its own prompt". The author calls a resolution that changes no formal state "ungrounded" ([Bicking, design notes on Intra](https://ianbicking.org/blog/2025/07/intra-llm-text-adventure)).
- **It lets you ask for.**
  - "Split action resolution from narration: one call answers with a typed outcome, and the Narrator tells that outcome. What does it cost for each Cycle?"
  - "Which outcomes must be grounded in the Swipe state, and which can stay ungrounded in the text?"
- **In the repo today.** No word for it. `README.md` says the pipeline "resolves player actions", which the code does not do as a step (known).

### 3. Storylet, with **quality** and **salience**

- **Meaning.** A piece of content with prerequisites that say when it can play, and effects on the state after it played.
- **It names.** The Trigger. Its `requirement` and `room_id` are the prerequisites. Its `narration_prompt` is the content. Its one effect is the mark that it fired. A **quality** is a number that gates storylets: `times_met` is the only quality today. **Salience** means that the engine picks the most fitting of several matches: today the first match fires, in Character id order and file order.
- **Real use.** "There is a piece of content… there are prerequisites that determine when the content can play… there are effects on the world state" ([Short, Storylets: You Want Them](https://emshort.blog/2019/11/29/storylets-you-want-them/)). Storylets "gated by preconditions", often bound to a location ([Kreminski and Wardrip-Fruin, ICIDS 2018](https://mkremins.github.io/publications/Storylets_SketchingAMap.pdf)). Quality-based and salience-based structures ([Short, Beyond Branching](https://emshort.blog/2016/04/12/beyond-branching-quality-based-and-salience-based-narrative-structures/)).
- **It lets you ask for.**
  - "Let a Trigger requirement read any quality of the Swipe state."
  - "Give a Trigger effects."
  - "Choose between matching Triggers by salience."
  - "Place the Trigger on the map of the storylet design space, and name what it lacks."
- **In the repo today.** No mention of "storylet". "Trigger" is the product word and stays.

### 4. Experience manager (the wider word for drama manager)

- **Meaning.** A part that watches the story world and steps in to move the story forward by some measure of a good story.
- **It names.** A part that the engine does not have. The map Long-term memory and state lists the hole as "Open threads": promises and plans that the story has not closed, and "no part holds them yet". The trial stories lose old facts mostly because they drop threads.
- **Real use.** "A drama manager is an intelligent, omniscient, and disembodied agent that monitors the virtual world and intervenes to drive the narrative forward… An experience manager is a generalization of this concept" ([Riedl and Bulitko, AI Magazine 2013](https://faculty.cc.gatech.edu/~riedl/pubs/aimag.pdf)).
- **It lets you ask for.**
  - "Design the smallest experience manager: a list of open threads tied to the Swipe, and one step that brings a thread back through a Guided Generation."
  - "Survey how drama managers choose when to step in."
- **In the repo today.** No mention. The Trigger is the only part that makes the story do something the player did not ask for.

### 5. Structured outputs

- **Meaning.** The request carries a JSON schema, and the provider holds the answer of the model to it.
- **It names.** The answers of the Quantifier and the story memory writer. Today they are free text, a tolerant parser and a second try.
- **Real use.** `response_format` with `type: json_schema` on Chat Completions ([OpenRouter docs](https://openrouter.ai/docs/features/structured-outputs)). A `format` field that takes a JSON schema on the native Ollama API ([Ollama blog](https://ollama.com/blog/structured-outputs)).
- **It lets you ask for.** "Send the Quantifier schema with the request on each Connection that supports it, and keep the parser for the rest. Count the refused answers before and after."
- **In the repo today.** Named as an option in one work record (`work/wayfinder-maps/code-concepts/assets/research-01-lens.md`). `src/` sends no schema (known). I do not know whether OpenCode Go supports it, or whether the OpenAI-compatible Ollama endpoint that the engine uses takes the schema. An answer cut off at the length limit stays a failure either way (inferred).

### 6. User simulator

- **Meaning.** A model that plays the human side, so that a system can run and be measured with no person.
- **It names.** Autoplay, in its second job. `VISION.md` calls Autoplay a game mode. `scripts/trial.py` also uses it as the instrument of every trial.
- **Real use.** "User simulation techniques… crucial for replicating real user interactions, enabling… robust evaluation" ([Sekulić et al., 2024](https://arxiv.org/abs/2402.13374)). A benchmark built on "a user (simulated by language models)" ([τ-bench](https://arxiv.org/abs/2406.12045)).
- **It lets you ask for.**
  - "Compare the Impersonate Inputs of a trial with my typed Inputs: length, kind of Action, how often the Persona moves."
  - "Does a fault count measured on Autoplay stories hold for typed play?"
  - "Give the simulator a play style that differs from the Narrator's."
- **In the repo today.** No mention. The trials treat Autoplay as an instrument, with no word for that job.

### 7. Paired difference and standard error

- **Meaning.** Compare two arms question by question, and give the result with a measure of how far chance alone could move it.
- **It names.** The sentences "a gap under about 10 points is noise" and "a change of this size is inside the noise" of the memory test and the trials.
- **Real use.** The paper recommends standard errors, clustered standard errors "when questions are drawn in related groups", inference "on the question-level paired differences", and power analysis ([Miller, Adding Error Bars to Evals](https://arxiv.org/html/2411.00640v1)).
- **It lets you ask for.**
  - "Report the memory test as the mean paired difference for each question, with its standard error. Cluster by story."
  - "Run a power analysis: how many questions show a 10-point gap?"
- **In the repo today.** "Noise" and "spread", from the range of 3 runs. No standard error and no interval.

### 8. Theory of mind and information asymmetry

- **Meaning.** Theory of mind is the skill of keeping apart what each person knows. Information asymmetry is the situation in which they know different things.
- **It names.** "Who knows what", one of the three memory faults.
- **Real use.** FANToM tests theory of mind "within information-asymmetric conversational contexts" ([Kim et al., EMNLP 2023](https://arxiv.org/abs/2310.15421)).
- **It lets you ask for.** Literature under the name that the papers use. The repo already holds the papers.
- **In the repo today.** "Who knows what" in 23 files, "theory of mind" in 1. This is a case of an alias, not of missing knowledge.

### 9. Episodic memory and semantic memory

- **Meaning.** Episodic memory holds what happened. Semantic memory holds what is true.
- **It names.** Two of the three lists of the story memory: the memory entries (episodic) and the world facts (semantic).
- **Real use.** "Facts can be written to semantic memory, while experiences can be written to episodic memory" ([Sumers et al., Cognitive Architectures for Language Agents](https://arxiv.org/html/2309.02427v3)).
- **It lets you ask for.** "How do systems turn episodic entries into semantic facts, and how do they measure it?" This is the open risk that the map names: nobody measured whether a model tells a lasting fact from a passing detail.
- **In the repo today.** 1 mention.

### 10. Conversation segmentation

- **Meaning.** Cutting a long conversation into stretches that each hold one topic.
- **It names.** The scene starts that the story memory writer gives, and the word "scene".
- **Real use.** SeCom builds its memory "at segment level by introducing a conversation segmentation model that partitions long-term conversations into topically coherent segments" ([Pan et al., 2025](https://arxiv.org/abs/2502.05589)).
- **It lets you ask for.**
  - "Score the scene starts of the writer against starts that I marked by hand."
  - "Does the size of a scene change the memory test score?"
- **In the repo today.** "Scene" has two meanings (section 6.2).

---

## 3. Three neighboring fields

### Task-oriented dialogue systems (booking and support bots)

- **What carries over.** The split between a part that writes and a part that tracks, the score of the tracker, and the user simulator. The MultiWOZ dataset is labelled "with dialogue belief states and dialogue actions" and reports "belief tracking, dialogue act and response generation" ([Budzianowski et al., EMNLP 2018](https://arxiv.org/abs/1810.00278)).
- **Where it breaks.** A bot tracks the goal of the user, and Chronicler tracks the world. A bot has a fixed list of slots and a task that ends, so success can be counted. A story has open state and no end. In a bot the state decides the next reply. In Chronicler the state mostly follows the reply (inferred).
- **Terms that come back.** Dialogue state tracking, slot, joint goal accuracy, user simulator.

### Tabletop role-playing rules

- **What carries over.** A human game master solves the same problem with a bad memory: keep the fiction consistent, decide outcomes, and keep trouble moving. The narration reference already says that the narrator acts "as a Game Master".
  - A **move** is a rule with a trigger in the fiction: "Every rule has an explicit fictional trigger" ([Dungeon World SRD, Playing the Game](https://www.dungeonworldsrd.com/playing-the-game/)).
  - A **progress clock** counts toward trouble: "When the clock is full, the danger comes to fruition" ([Blades in the Dark, Progress Clocks](https://bladesinthedark.com/progress-clocks)). `times_met` with a threshold is one clock of one kind.
  - A **front** holds what happens if the player does nothing: grim portents are "dark designs for what could happen if a danger goes unchecked" ([Dungeon World SRD, Fronts](https://www.dungeonworldsrd.com/gamemastering/fronts/)).
- **Where it breaks.** A game master has judgement, and the players agreed to the rules. A model does not keep a clock over a long story unless the engine holds it (inferred from the history cut). Dice decide outcomes at a table, and the engine has no such step.
- **Terms that come back.** Move, progress clock, front, action resolution.

### Narratology (the study of how stories are told)

- **What carries over.** Two distinctions.
  - **Fabula** is "the chronological sequence of events within the world of a narrative", and syuzhet is the telling ([Wikipedia](https://en.wikipedia.org/wiki/Fabula_and_syuzhet)). A memory entry (story time, place, who took part, what happened) records fabula. The Messages are the telling.
  - **Focalization** is "a selection or restriction of narrative information in relation to the experience and knowledge of the narrator, the characters or other… entities" ([the living handbook of narratology](https://www-archiv.fdm.uni-hamburg.de/lhn/node/18.html)). The Narrator call sees every card and every secret. The "character view" of the repo's own research is a focalized prompt.
- **Where it breaks.** Narratology describes finished texts by one author. It gives no mechanism and no score. The card probe of the repo showed that a rule text did not hold on the trial model, so a better word in a prompt may change nothing (known for that model).
- **Terms that come back.** Fabula, story time, focalization.

---

## 4. What the files do not mention

1. **The description claims more than the engine tracks.** `VISION.md` says "The engine keeps the state of each Game, not the model." That is true for the Room, the Characters present, the encounters and the fired Triggers. The system preset gives the rest to the model: "Track physical state: clothing, positions, locations, injuries, objects held" and "Track knowledge state". That state lives only in the history, and it leaves at the history cut. The repo's own count is that Game 6 records 3 of 11 visible state changes.
2. **Who decides what happens.** See action resolution. The Narrator is the judge and the teller in one call, and no file says that this is a choice.
3. **The accuracy of the tracker.** The Quantifier has no labelled set and no score.
4. **The trust in the simulator.** Every measured result that I read (the fault counts, the memory test stories, the cached share) comes from Autoplay stories, in which one model plays both sides. I found no check of those results against typed play.
5. **Nothing moves the plot.** The Trigger reacts to a count of visits. No part holds the open threads or picks one to bring back.

---

## 5. The description, rewritten with the new words

> Chronicler Engine is a character chat application of the SillyTavern family, built as a game in an authored World.
> A generative Narrator writes each Narration and resolves the Action of the player in that same call.
> After each Narration, a dialogue state tracker (the Quantifier) fills two slots from the text: the Room and the Characters present. The Game rules derive the encounters from them.
> Storylets (the Triggers), gated by that tracked state, add authored event Narrations.
> The tracked state belongs to the Swipe, so a Retry or a swipe switch changes the text and the state together.
> When Messages leave the history space, a writer segments them into scenes and writes one episodic memory entry for each scene. An entry never changes.
> A user simulator (Autoplay) plays the Persona, as a game mode and as the instrument of the trials.
> The engine has no experience manager and no separate action resolution: the Narrator decides what happens, and the engine records it.

---

## 6. Where the repo's own words disagree today

These need no decision about field words.

### 6.1 Five one-line descriptions

| File | What it says the product is |
|---|---|
| `VISION.md` | "a character chat application in the same family as SillyTavern and Marinara Engine" |
| `PRODUCT.md`, `CONTEXT.md` | "an interactive fiction engine" |
| `README.md` | "an interactive fiction / text-adventure engine… resolves player actions" |
| `AGENTS.md` | "Interactive fiction/text adventure engine… data-driven game state from JSON configs" |
| `docs/diataxis/reference/narrative/narration_system.md` | "an LLM acting as a Game Master for a text adventure" |

"Text adventure" points an agent at problem A. "Character chat" points it at problem B. An agent that reads only `README.md` and `AGENTS.md` gets A, and the code is B (inferred).

### 6.2 "Scene" has two meanings and no entry

- In the code, `scene` is the field of the Swipe state that holds the Characters present (`src/domain/model/state/swipe_state.rs`). `CONTEXT.md` lists "Scene" as a word to avoid for exactly this.
- In the story memory, a scene is the stretch of Messages that one memory entry covers (`src/domain/model/memory_entry.rs`, `docs/specs/story_memory.md`). `CONTEXT.md` defines a memory entry with "a range of the Messages" and avoids "Scene entry".

### 6.3 Many verbs for one job

The Quantifier detects, extracts, reads, quantifies and analyses. The system preset uses "State tracking rules" for what the model keeps in its head, which is the opposite owner.

### 6.4 The evaluation words live only in work records

"Trial", "reference trial", "check trial", "memory test" and "the three memory faults" are defined in the maps under `work/` and in the docstring of `scripts/trial.py`. No file under `docs/` defines them. A new session learns them only if it reads the map.

---

## 7. A guide: which word, when

The rule that I recommend: **the product word names the thing, and the field word names the problem.** Use the product word in code, in docs and in the dashboard, as `CONTEXT.md` says. Use the field word when you ask for research, a score, prior art or another design. A field word pulls in what the model already knows about the problem. A product word pulls in only what the repo says.

| Your word | Field word | Say the field word when you ask for | Worth it? |
|---|---|---|---|
| Quantifier, Swipe state | dialogue state tracking, slot | a score, a new state field, a tracker design | Yes |
| (no word) | joint goal accuracy | the accuracy of the Quantifier | Yes |
| (no word) | action resolution | any change to who decides an outcome | Yes |
| Trigger | storylet, quality, salience | any change to the Trigger | Yes |
| (no word), "open threads" | experience manager, drama manager | pacing, threads, plot | Yes |
| Autoplay (as an instrument) | user simulator | the design of a trial, the trust in a trial | Yes |
| "noise", "spread" | standard error, paired difference | a comparison of two arms | Yes |
| second try, refused answer | structured outputs | the answer shape of an Agent | When that work starts |
| who knows what | theory of mind, information asymmetry | a literature search | For search only |
| memory entry, world fact | episodic, semantic memory | a literature search | For search only |
| scene start | conversation segmentation | a score of the scene starts | For search only |
| history cut | context compaction | nothing new: the repo already made its choices here | No |
| Swipe state for each Swipe | Memento, snapshot | nothing new: `work/wayfinder-maps/code-concepts/` holds it | No |
| id check | fencing token | see section 9: the word is in the work records only | Yes, section 9 |

**Where the field words could live.** This is not decided, and it touches two open maps (conceptual integrity, and the concepts the code follows). Three options:

1. **Nowhere in the repo.** You use this table when you write a brief. It costs nothing, and it depends on you.
2. **One line for each entry of `CONTEXT.md`**, beside `_Avoid_`, that gives the field word. Every agent already reads `CONTEXT.md`, so the word reaches every session. The risk is that an agent starts to write "storylet" in code and copy. The line must say that the field word is for reasoning and search only.
3. **The concept catalogue** that the map "the concepts the code follows" plans. That catalogue pairs each concept with its pretrained name, which is the same idea. Today its scope is software concepts, and it waits for the other map.

My view (inferred, not tested): option 2 for the five "Yes" words that have a product word, because those change the default of an agent. The words with no product word (action resolution, experience manager) are not glossary entries. They are positions, and `VISION.md` is the file for a position: for example, one line that says the Narrator decides what happens and the engine records it. The one-line descriptions of section 6.1 are worth aligning under any option.

---

## 8. The links: what each page confirmed

| Link | Confirmed on the page |
|---|---|
| [arXiv 2310.14970](https://arxiv.org/abs/2310.14970) | The abstract defines DST as tracking user goals and system actions in task-oriented dialogue |
| [DSTC8 task page](https://github.com/google-research-datasets/dstc8-schema-guided-dialogue/blob/e852981a/dstc8.md) | The definition of joint goal accuracy, as the primary metric |
| [arXiv 1810.00278](https://arxiv.org/abs/1810.00278) | The abstract: belief states, belief tracking, dialogue act, response generation |
| [arXiv 2406.06485](https://arxiv.org/abs/2406.06485) | The abstract: "world simulators", GPT-4 "unreliable" |
| [Intra design notes](https://ianbicking.org/blog/2025/07/intra-llm-text-adventure) | The sections "Action resolution" and "A Game with Real State": the quoted sentences, "ground truth", "ungrounded" |
| [Storylets: You Want Them](https://emshort.blog/2019/11/29/storylets-you-want-them/) | The three-part definition |
| [Beyond Branching](https://emshort.blog/2016/04/12/beyond-branching-quality-based-and-salience-based-narrative-structures/) | Quality-based narrative and salience-based narrative, both defined |
| [Kreminski and Wardrip-Fruin](https://mkremins.github.io/publications/Storylets_SketchingAMap.pdf) | Storylets "gated by preconditions", bound to locations |
| [Riedl and Bulitko](https://faculty.cc.gatech.edu/~riedl/pubs/aimag.pdf) | The definitions of drama manager and experience manager. This is the author's copy: the journal page answered HTTP 520 |
| [OpenRouter structured outputs](https://openrouter.ai/docs/features/structured-outputs) | `response_format` with `json_schema` on Chat Completions; support depends on the model |
| [Ollama structured outputs](https://ollama.com/blog/structured-outputs) | The `format` field with a JSON schema on `/api/chat` |
| [arXiv 2402.13374](https://arxiv.org/abs/2402.13374) | The abstract: user simulation for the evaluation of dialogue systems |
| [arXiv 2406.12045](https://arxiv.org/abs/2406.12045) | The abstract: "a user (simulated by language models)" |
| [arXiv 2411.00640](https://arxiv.org/html/2411.00640v1) | The five recommendations: standard errors, clustered standard errors, paired differences, power analysis |
| [arXiv 2310.15421](https://arxiv.org/abs/2310.15421) | The abstract: theory of mind, "information-asymmetric conversational contexts" |
| [arXiv 2309.02427](https://arxiv.org/html/2309.02427v3) | Episodic and semantic memory, used as in section 2 |
| [arXiv 2502.05589](https://arxiv.org/abs/2502.05589) | The abstract: conversation segmentation into topically coherent segments |
| [Dungeon World SRD, Playing the Game](https://www.dungeonworldsrd.com/playing-the-game/) | The move, and the fictional trigger |
| [Dungeon World SRD, Fronts](https://www.dungeonworldsrd.com/gamemastering/fronts/) | Fronts and grim portents |
| [Blades in the Dark, Progress Clocks](https://bladesinthedark.com/progress-clocks) | Progress clocks and danger clocks |
| [Fabula and syuzhet](https://en.wikipedia.org/wiki/Fabula_and_syuzhet) | The definition of fabula |
| [Living handbook of narratology, Focalization](https://www-archiv.fdm.uni-hamburg.de/lhn/node/18.html) | The definition of focalization |

**Cut.** Riedl and Young, "Narrative Planning" (the abstract does not use "fabula", and the journal page did not load). A citation for "LLM-as-a-judge" and one for "context compaction" (the repo already holds both ideas, and I opened no page for them).

**Limits.** I read abstracts and the quoted passages, not whole papers. The counts of mentions come from a search of `.md`, `.rs` and `.py` files, without `old-docs/` and the `local-only` folders.

---

## 9. Software concepts: the words for how the code is built

Added on 2026-12-03, after the owner's question. Sections 1 to 8 are about the words for *what the engine does*. This section is about the words for *how the code is built*. I agree with the question: `CONTEXT.md` is not the whole vocabulary, and my first answer ("the software words are held too") was too quick.

### 9.1 The finding

The map "the concepts the code follows" already named 97 software concepts, each with its well-known name, its opposite and code evidence (`work/wayfinder-maps/code-concepts/assets/research-10-synthesis.md`). So the knowledge exists. But the names stay in `work/`. The files that an agent reads to do a task say the same things in local plain words, or not at all.

The table counts files that hold each name (known, from a search on 2026-12-03). "Always read" means `AGENTS.md`, `CONTEXT.md`, `CODING_STANDARDS.md`, `README.md`, `VISION.md`, `ENVIRONMENT.md`, `tests/STRATEGY.md` and the two index files.

| Name | Always read | `docs/` | `src/`, `tests/` | Skills | `work/` |
|---|---|---|---|---|---|
| single writer | 0 | 0 | 0 | 0 | 21 |
| fencing (token) | 0 | 0 | 0 | 1 | 8 |
| functional core | 0 | 0 | 0 | 1 | 12 |
| hexagon, ports and adapters | 0 | 1 | 1 | 0 | 31 |
| tolerant reader | 0 | 0 | 0 | 0 | 8 |
| hypermedia | 0 | 0 | 0 | 0 | 7 |
| sociable, classicist (tests) | 0 | 0 | 0 | 0 | 7 |
| fitness function | 0 | 0 | 0 | 0 | 6 |
| *local word:* writer rule | 1 | 1 | 4 | 0 | 41 |
| *local word:* id check | 0 | 3 | 0 | 2 | 57 |
| *local word:* guardrail | 7 | 3 | 30 | 8 | 384 |

Three facts explain the table:

- **`CONTEXT.md` leaves these words out on purpose.** Its Notes say that a term gets an entry only when no general programming word means the same. So a software concept has no home there, and that rule is sound.
- **The planned home is not built.** The map "the concepts the code follows" ends with a catalogue and a pointer from `AGENTS.md`. It waits for the map on conceptual integrity.
- **`AGENTS.md` gives the design in one sentence with no concept in it:** "Always build code cleanly, modularly, and with proper architecture and separation of concerns." An agent cannot act on that sentence. It falls back on its own defaults.

### 9.2 Three kinds of software word, and where each one lives

| Kind | Examples | Where it lives today | Problem |
|---|---|---|---|
| A well-known pattern name | single writer, fencing token, functional core | `work/` only | It does not reach an agent |
| A mechanism word of this repo | holder, guard, id check, writer rule, part, tier, guardrail | The reference doc that uses it first. No index | Some have several meanings (9.5) |
| A word that a skill brings | module, interface, seam, depth, adapter (`codebase-design`), ADR (`domain-modeling`) | The skill file | Some disagree with the docs (9.5) |

### 9.3 The concepts that would shorten or correct a rule

Ranked by how much text each one replaces, and by how far the default of an agent differs from the repo. Each link was opened on 2026-12-03. Table 9.8 says what each page confirmed.

**1. Ports and adapters, with a port only where two adapters exist.**
*What it names:* `LlmProvider` and `TextChecker` are ports. `Storage` is concrete.
*What it corrects (known):* `docs/diataxis/reference/architecture_system.md` opens with "The engine is organised as a hexagon" and says that `domain/` and `application/` "depend on port traits only". Nine files of `src/application/` import `Storage`. `docs/diataxis/explanation/architecture.md` says "the application layer reaches LLM, storage, and text-check through port traits", and later in the same file it says that `Storage` is concrete by design. The repo has three words for this one position: "phantom" (`architecture.md`), "hypothetical seam" (`codebase-design` skill) and "concrete-by-design".
*Risk of the bare word:* "hexagon" ([Cockburn](https://alistair.cockburn.us/hexagonal-architecture/)) tells an agent to put a repository trait in front of storage. The owner rejected that. The name needs its limit beside it, every time.
*It lets you ask:* "Does this new dependency have two adapters today? If not, it gets no trait."

**2. Single writer.** ([Thompson](https://mechanical-sympathy.blogspot.com/2011/09/single-writer-principle.html): one writer mutates an item of data, many may read.)
*What it names:* the writer rule, the "Who Owns What" table, "only the Job that makes a Swipe writes its Swipe state" (`game_flow.md`), "each part has one writer and one shape" (`dashboard_design.md`), and the dock record, which is a table of its own because the config routes also write the Game record (`storage_design.md`).
*What it shortens:* five rule texts in four docs are one stance. The repo names only one instance of it ("the writer rule").
*Where the analogy breaks:* Thompson's reason is speed without locks. The reason here is that two writers overwrite each other.
*It lets you ask:* "List each kind of record with its one writer. Show every kind that has two."

**3. Functional core, imperative shell.** ([Bernhardt](https://www.destroyallsoftware.com/screencasts/catalog/functional-core-imperative-shell))
*What it names:* `JobPlan::for_request` and the game rules are pure functions. The Narrator "returns text", and an Agent "returns values" (the Owns table). Only the Job writes. Two `arch-lint` rules enforce it (`model` and `agent-edge` may not import `storage`).
*What it shortens:* three rows of the Owns table, the two lint reasons and the "domain purity" commitment say one thing.
*It lets you ask:* "Put this decision in the core as a pure function. The Job applies the result."

**4. Fencing token, and the bug it prevents: check-then-act.** ([Kleppmann](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html); [time-of-check to time-of-use](https://en.wikipedia.org/wiki/Time-of-check_to_time-of-use))
*What it names:* the id check of each `JobWriter` save, and guardrail rule 18 ("a check and its writes are one critical section").
*What it adds:* the known failure. A check that runs outside the lock, or before the model call, is stale when the write lands.
*Where the analogy breaks:* Kleppmann's token is a number that grows, and the storage server checks it. Here `GameWriter` compares the Job id with the entry of the holder, under the registry lock. That is enough only because the engine is one process.
*Why it matters now (inferred):* the pending work "write the story memory after the response" adds a save that lands after its Job ended. Rule 18 already names that case in a long sentence. The short form is "a late save needs a fencing token".

**5. A server-rendered screen that refreshes by poll and morph.** ([htmx, hypermedia-driven application](https://htmx.org/essays/hypermedia-driven-applications/); [Turbo, page refreshes with morphing](https://turbo.hotwired.dev/handbook/page_refreshes))
*What it names:* "The browser keeps no copy of engine data", "a request answers only its outcome" and "only a screen load writes a part" (`dashboard_design.md`). Several guardrail rows are consequences of it, for example: scripts write no part, scripts fetch only the screen reads, no out-of-band swaps, and scripts write no disabled.
*Risk of the bare word:* `AGENTS.md` and `README.md` say "HTMX dashboard". The common htmx habit is that a request answers a fragment and htmx swaps it into a target. The dashboard forbids that. The Turbo page describes the dashboard's model more closely: the server sends one general signal, and the page loads again and morphs. (That an agent takes the common habit from the word "HTMX" is inferred.)
*It lets you ask:* "Does this feature keep data in the browser, or answer content from a write request? Then it breaks the screen model."

**6. Sociable tests, with test doubles only at the ports.** ([Fowler, Unit Test](https://martinfowler.com/bliki/UnitTest.html); [Fowler, Test Double](https://martinfowler.com/bliki/TestDouble.html))
*What it names:* "What a tier fakes defines it", and rule 2 of `tests/STRATEGY.md`: tests replace only the ports, and every module inside the program is real.
*What it corrects:* `MockBackend` is a fake that answers any call. It is not a mock in the sense of the Test Double page (an object with expectations about its calls). `ScriptedModel` is the one that checks its calls. The word "mock" tells an agent to assert on calls.
*It lets you ask:* "A sociable test at the public interface. Doubles only for the LLM and the text checker."

**7. Tolerant reader.** ([Fowler](https://martinfowler.com/bliki/TolerantReader.html))
*What it names:* the Agent parsers, the second try, and "a failed state writer keeps the previous state".
*What it adds:* the opposite has a name too: structured outputs (term 5 of section 2). The choice between the two is one decision, and no doc states it as a decision.

**Lower gain.** These names fit, but the docs already say the same in one or two plain sentences:

- **Asynchronous request-reply** ([Microsoft](https://learn.microsoft.com/en-us/azure/architecture/patterns/async-request-reply)): the Job. `game_flow.md` says it in two sentences.
- **Fitness function** ([Thoughtworks](https://www.thoughtworks.com/radar/techniques/architectural-fitness-function)) and **ratchet** ([qntm](https://qntm.org/ratchet)): the guardrails and the lists that may only shrink. "Guardrail" is the stronger local word. Use the field names for search only.
- **Parse, don't validate** ([King](https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/)): the plan refusals and the intent enums. It is useful as a review question, not as a doc line.

**Names that add nothing or mislead here.** Unit of Work: the repo replaced "save unit" with the plain word "transaction", and that is better. Claim check: the repo passes ids so that no copy goes stale, not because a payload is large. CQRS: too large a word for one read facade.

### 9.4 Concepts that the code does not use today and could

- **Crash-only recovery** ([Candea and Fox](https://www.usenix.org/conference/hotos-ix/crash-only-software): one way to stop, one way to start). The gate already works this way: the holder lives in memory, so every Game is idle after a start. The story memory writer also works this way: it runs when Messages that no memory entry covers are outside the history space (`game_flow.md`), so a missed write is found again at the next call. If the writer moves after the response, keeping that one check means that the move needs no recovery code. (Inferred from the doc sentence. I did not check the code path.)
- **A ratchet as the general rule for "two ways to do one job".** The concept research found five ways to fake the model, four ways to seed a Game row, and thin and fat handlers side by side. Today each case has its own note, for example "`ScriptedModel`, or `MockBackend` in older files". One sentence would cover all of them: the doc names the target way, and a list that may only shrink holds the old sites. The repo already does this for the unit-test allowlist and for the quarantine pin. (A proposal, not tested.)
- **Structured outputs**, from section 2.

### 9.5 Mechanism words that have several meanings

This is the same problem as "scene" in section 6.2, for the code words. All known, from the files named.

| Word | Meanings | Where |
|---|---|---|
| part | A part of a generation. A part of the screen. A prompt part. A "Part" of the program | `game_flow.md` "The Parts of a Generation". `data-part` in `dashboard.md`. `prompt_part.rs`. The Owns table of `architecture_system.md` |
| part and Step | `CONTEXT.md` defines Step as "one named part of a Job that the player sees". The parts of a generation are a different list | `CONTEXT.md`, `game_flow.md` |
| guard | The registry lock. The write guard of storage (the injected failure). A "wiring guard" test. RAII test guards. Guardrail | Guardrail rules 6 and 18. `storage/write_guard.rs`. `tests/AGENTS.md`. `SettingsTestGuard` |
| hold, holder | One lock hold of the registry. The holder (the Job or run that makes a Game busy). The run hold. The hold of a model call in a test | `game_flow.md`. `tests/http/autoplay/`. `ScriptedModel::hold` |
| gate | `GameWriter` and its registry. The build gate | `game_flow.md` "The Gate". `AGENTS.md` "the full gate" |
| persistence boundary | It carries a rule: application code may call `Storage` "when the call is part of the persistence boundary". No file says which files are on it. The `codebase-design` skill bans the word "boundary" | `architecture_system.md:21`, `storage.md:8` |
| seam | A port trait. A closure. A tagged test ("seam contract"). The skill's "place where a module's interface lives" | `architecture.md`, `tests/STRATEGY.md`, `codebase-design` |
| ADR | The `domain-modeling` skill describes `docs/adr/`. `docs/agents/domain.md` says that no such folder exists by design. Decisions live in `work/wiki/` and in each map | The two files named |

### 9.6 What I recommend (my view, not tested)

The rule of section 7 holds here too, with one change. **The local word names the mechanism. The well-known name stands beside it once, where the mechanism is defined, with its limit.** The well-known name gives an agent the failure modes and the opposite at no cost. The limit stops the defaults that the name brings and that the owner rejected.

1. **Withdrawn (owner, 2026-12-03): do not replace the sentence of `AGENTS.md` with a list of concepts.** That sentence states a responsibility: own the design, and stop when a feature does not fit. A list of names is a different thing, and a name alone does not make writers align. The repo's own research says so: in `work/wayfinder-maps/conceptual-integrity/`, the avoided words fell only when a planned code change removed them, and names never fail a build. Section 9.7 gives the form that replaces this item.
2. **Reference docs: one mention at the place of definition.** For example, in `game_flow.md`: "the id check (a fencing token)". Nothing else changes in the doc.
3. **Correct the two architecture docs** so that "hexagon" and "port traits only" carry the storage limit in the same sentence. This is a correction of fact, and it does not depend on the vocabulary question.
4. **Choose one meaning for each word of 9.5**, or give the second meaning another word. "Part" and "guard" are the two that cost most, because they appear in rule texts.
5. **Skills:** the `codebase-design` glossary and the architecture docs name the same things with different words (module and part, seam and port, "boundary" banned and used). One of the two sets must give way, or the skill must say how its words map to the repo's words.

Items 2 and 5 are the destination of the map "the concepts the code follows", and that map waits for the map on conceptual integrity. So they are a hand-off to those maps, not a separate change. Items 3 and 4 can be done at any time.

### 9.7 How to make it actionable: one concept at a time

Added after the owner's reply. The unit of work is one concept, taken through four steps. The repo did this once already: the 15 design rules of `work/_closed/turn-state-model/assets/sketch-25-new-design.md` §6.2 each have a reason, a level and a check, and six of them are now rows of `tests/infrastructure/guardrails/walker_rows.rs`.

1. **State it** in the reference doc where the mechanism is defined: the name, its limit and its opposite, in one or two sentences. The reference doc is the right place because each source file names its doc on line 1 (`[DOC: ...]`). For example, 26 files name `game_flow.md`, 49 name `storage.md` and 14 name `architecture_system.md`. (Whether an agent opens the named doc is not measured.)
2. **Audit the code** against the sentence. A first list exists: `work/wayfinder-maps/code-concepts/assets/research-10-docs-vs-code.md` section 2 holds 23 places where a doc states a concept and the code follows it in part. The list is from October and needs a new check.
3. **Decide each difference:** change the code, or narrow the sentence. This is the owner's decision.
4. **Give it a check:** a guardrail row when a walker can see it. Otherwise say "review-only", as `tests/STRATEGY.md` does for each of its rules.

A concept is done when its sentence is true of the code and its check exists. A concept with no difference and no possible check gets step 1 only.

**A first concept, to learn the cost:** the storage position (row 2.1 of that list). The doc says "port traits only", nine application files hold `Storage`, and "persistence boundary" names the allowed set without listing it. The decision is small: name the files that may hold `Storage`. A call-site row can then check it.

### 9.8 The links of this section: what each page confirmed

| Page | Confirms |
|---|---|
| [Cockburn, Hexagonal architecture](https://alistair.cockburn.us/hexagonal-architecture/) | "Ports and Adapters", with "Hexagonal Architecture" as the other name; the application works without a UI or a database |
| [Thompson, Single Writer Principle](https://mechanical-sympathy.blogspot.com/2011/09/single-writer-principle.html) | An item of data is mutated by one writer only; other contexts may read |
| [Bernhardt, Functional Core, Imperative Shell](https://www.destroyallsoftware.com/screencasts/catalog/functional-core-imperative-shell) | A functional core surrounded by a shell of imperative code that acts on the values of the core |
| [Kleppmann, How to do distributed locking](https://martin.kleppmann.com/2016/02/08/how-to-do-distributed-locking.html) | A fencing token goes with every write request to the storage service |
| [Time-of-check to time-of-use](https://en.wikipedia.org/wiki/Time-of-check_to_time-of-use) | A class of bug from a race between the check of a state and the use of the result |
| [htmx, Hypermedia-Driven Applications](https://htmx.org/essays/hypermedia-driven-applications/) | The term "Hypermedia-Driven Application (HDA)" |
| [Turbo handbook, page refreshes](https://turbo.hotwired.dev/handbook/page_refreshes) | The page loads again and morphs, so only changed elements update; the server can send one general signal |
| [Fowler, Unit Test](https://martinfowler.com/bliki/UnitTest.html) | Sociable and solitary unit tests |
| [Fowler, Test Double](https://martinfowler.com/bliki/TestDouble.html) | Meszaros's words: dummy, fake, stub, spy, mock |
| [Fowler, Tolerant Reader](https://martinfowler.com/bliki/TolerantReader.html) | Be as tolerant as possible when you read data; take only what you need |
| [Microsoft, Asynchronous Request-Reply](https://learn.microsoft.com/en-us/azure/architecture/patterns/async-request-reply) | The pattern name; HTTP polling for long-running work |
| [Thoughtworks, Architectural fitness function](https://www.thoughtworks.com/radar/techniques/architectural-fitness-function) | The term, as a measure of how close a design is to its aims |
| [qntm, Ratchets in software development](https://qntm.org/ratchet) | A count of an unwanted pattern that the build lets shrink and never grow |
| [King, Parse, don't validate](https://lexi-lambda.github.io/blog/2019/11/05/parse-don-t-validate/) | The slogan and its meaning in type-driven design |
| [Candea and Fox, Crash-Only Software](https://www.usenix.org/conference/hotos-ix/crash-only-software) | One way to stop (a crash) and one way to start (recovery) |

**Not linked.** I opened pages for "Unit of Work", "Specification by Example", "Semantic Diffusion" and "make illegal states unrepresentable". I do not use them above, or I use the name only to reject it.

**Limits.** I did not read the 97 concept rows against the code again. The counts in 9.1 are files that hold the name, from a search of `.md`, `.rs`, `.py` and `.toml` files without `old-docs/` and `local-only/`. The draft in 9.6 is an example of size and form. It is not a reviewed text.
