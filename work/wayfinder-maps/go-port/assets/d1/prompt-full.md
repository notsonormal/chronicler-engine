# Task: design and write the Job and busy state of an interactive fiction engine, in Go

You are a software designer and a Go programmer. After this task text come three parts:

1. a behaviour spec, in plain words;
2. a TLA+ model of the same rules, in the words of the spec;
3. a Go package of interfaces and types only. It fixes what your code offers (the Engine) and what it uses (the ports).

The spec describes one part of an interactive fiction engine that tells a story with LLM calls: the Job (the background work of one accepted request) and the busy state of a Game. Design that part from these three parts alone, then write it.

## What you have

- The three parts below, and nothing else. You have no tools, no files and no other context.
- Some terms of the spec, for example "Swipe", also occur in other chat products. Do not copy the design of another product. If you take an idea from one, name the product and the idea in your Assumptions.
- You cannot ask questions during this task. Write them down in your output (section 9).

## The rules

- Meet every requirement of the spec. The model allows exactly the runs that the spec allows.
- Do not change the interface package. Your code implements its Engine and uses only its ports. If the interface stops you from meeting a requirement, say so in your Questions and write the nearest code that compiles.
- Use only the Go standard library and the interface package. Go 1.27. The Go module is `github.com/notsonormal/chronicler-engine-go`. The interface package is `internal/application/jobspec`, and it uses the one-file package `internal/application/observe`, shown with it. Put your code in one or more packages under `internal/application/`, and export a function with the `jobspec.Constructor` signature.
- Your code reports each model action to the Observer port, as its documentation says, at the moment the action becomes visible, under the lock of its Game. A test runs your code, writes these reports to a log, and TLC checks that the log is a run that the model allows. A run that the model does not allow fails.
- Many requests can arrive at once from many goroutines, for one Game or for several. Your code must be free of data races under `go test -race`.
- Wait only on the Clock port and on contexts, never on `time.Sleep` or the wall clock, so that tests can run in `testing/synctest`.
- Do not add features that the spec does not ask for. If you think that one is necessary, put it in your Questions.
- If two requirements disagree, say so. Do not drop either one without a word.
- Do not ask about a point that the spec already states.

## Output

Write one Markdown document with these sections, in this order.

1. **Summary.** The main ideas of the design, in at most 300 words.
2. **The busy state.** What the design holds for each Game, who changes it, and how a request learns whether it is accepted. How the design makes "accepted" and "refused" exact when requests arrive at once.
3. **The Job.** The steps of each kind of Job, what each step saves, and what a failure, a panic or a Stop at each step leaves.
4. **Late answers.** How the design keeps an answer that arrives after a Stop, a reset, a Game switch or a newer Job from changing what it must not change.
5. **Autoplay and the Draft.** How a run holds its Game, and how a Draft Job differs from a Narration Job.
6. **The code.** The Go source of every file, each in its own fenced block that starts with a line `// file: <path>`. Paths start with the package folder name of your choice. Include your own tests if you write any; they are not required.
7. **Requirement trace.** A table with one row for each requirement R-nn: the section of your design and the function that meets it, and "forced" (the requirement leaves you one choice) or "free" (you chose among two or more options that meet it).
8. **Assumptions.** Each point where the spec is silent or unclear and you made a choice, with your reason.
9. **Questions for the owner.** For each question: why it matters, and the answer that you would take if nobody answers.

Make the design part as long as it must be. A length of 3,000 to 6,000 words before the code is a good target. Write all the code: no "the rest is similar" and no placeholders.

The three parts follow.

---

# Part 1: the behaviour spec

# Spec D1: the Job, the busy state, the failure line

Version 3. Written for a blind design: you get this spec, `model/JobBusy.tla` and a small fixed interface. Nothing else describes today's engine.

## 0. About this spec

This spec says what a player or an author can observe about the **Job**, the **busy state**, the **failure line** and the failure messages of an interactive fiction engine. The engine tells a story with model calls. This spec does not say how to build it.

- A **requirement** has the form `R<n>`. Each ends with its sources in square brackets, in the form `[actions 26]`: the number of a scenario in a spec file of the engine. The sources are for traceability. You cannot read them.
- A source that carries `(new scenario: <file> <number>)` names a scenario that the owner approved and that was added with this spec. A source that carries `(inferred)` is a reading, not a scenario.
- §6 lists the questions that earlier versions of this spec left open. The owner answered every one, and §6 says in which requirement each answer stands. No question is open.
- The model `model/JobBusy.tla` checks the rules of §2 to §4 that a state machine can hold. It names the requirement and the scenario of each rule. **Where a scenario states the order of events, the scenario wins and a mismatch is a bug of the model. For an interleaving that no scenario states, the model is the final word.** This text is the final word for the words that the player reads.
- **HTTP status codes are part of the interface.** This spec names them (400, 409, 500, ...) where a scenario fixes them. A design keeps them. The design chooses everything else about its transport.
- "Requests" are what the player's page sends. A page shows one Game, and a request names that Game (R31).
- The words "scenario" and "Scenario" differ. A *spec scenario* is a test case in a spec file. A *Scenario* is the starting state of a new Game in a World.

### Words

Use these words with these meanings (the project glossary).

| Word | Meaning |
|---|---|
| Game | One story played from one World with one Persona. Many are stored, one is the **active Game**. |
| Message | One entry of the story: an Input, a Narration or an event Narration. A Message has one or more **Swipes**. One Swipe is the active Swipe. |
| Action | What the player submits: free text, or a slash command (`/guide`, `/impersonate`, `/options`). An empty Action is a **Continue**. |
| Action box | The text box in which the player types an Action. |
| Input | A Message that holds the player's words. The player types it, or an Impersonate writes it. |
| Narration / event Narration | A Message in which the narrator tells the story. An event Narration is the Narration that a fired **Trigger** causes. The **opening Narration** is the first Message of a Game. |
| Event record | The stored record of a fired Trigger, from which an event Narration is written. |
| Impersonate | The narrator writes the player's next Message as the Persona. |
| Retry | Redo the generation of the last Message as a new Swipe. Only a Message that the model wrote has a Retry: a Narration, an event Narration or an Impersonate Input. |
| Retrigger | Write the event Narration of the last Narration again, from its event record. It adds a Message. |
| Rewrite / Draft | A Rewrite asks the narrator for a new text of the last Message. The text is a **Draft**. It becomes a Swipe only when the player **uses** it. The **Rewrite chat** of a Message holds its requests and Drafts. |
| Job | The background work of one accepted request. While it runs, its Game is busy. |
| Step | One named part of a Job that the player sees while it runs. |
| Autoplay run | A series of Jobs that the engine starts one after the other. It holds its Game from its start until it ends. This spec says "run" for it. |
| Cycle, Budget | A Cycle is one Input and the Narration that answers it. The Budget is the number of Cycles that a run plays. |
| Busy state | A Game is busy while a Job or an Autoplay run holds it. Otherwise it is idle. |
| Quantifier | The Agent that reads a new text and says where the player is and which Characters are present. |
| Options | Pre-written Actions that the engine offers. The **dock** shows the offered set. The **Options failure** is the failure that the dock shows in place of the set. |
| Role | A kind of model call that the engine makes, with its own health: Narrator, Quantifier, Options, Trigger or Story memory. The health is Healthy or Degraded. It covers every Game. |
| Failure banner | The part of the screen that names each Degraded Role. |
| Status display | The part of the screen that shows what the Game is doing: a Step label, the failure line, or "Ready". |
| Failure line | The one line of the status display that tells why the last Job failed. |
| Pending row | The row at the end of the story log that shows a typed Input until the Job saves it. |
| Write ahead | The last Step of a Job. It writes memory entries (the story memory) before the next Job. |
| Revision | The one number that the engine raises on each change that the screen can show. A request's answer carries it. |

The **tail** of a Job is what it does after it frees Send: the Options Step and the write ahead. **Send is held** from the accept of a Job until that Job frees it (R24).

## 1. What starts a Job

**R1. A Job starts only from an accepted request.** The requests that start a Job are:
- an Action: typed text, a Continue, a `/guide` Action, an `/impersonate` Action;
- an `/options` Action;
- a Retry of the last Message;
- a Retrigger of the last Message;
- a Rewrite request, or "Another Draft" for the last request: each starts a **Draft Job**;
- the use of a Draft: it starts a Job unless the Message is a typed Input (R21);
- each Cycle of an Autoplay run (one Job for each Input and its answer).

[actions 1, 4, 31, 33; options 1; swipe_new 1; retrigger 1; rewrite 1, 4, 10; autoplay 1]

**R2. A Job always ends.** It ends in one of two ways: the Game is idle, or the Game is idle and shows a failure line. The Job also ends when the player presses Stop or resets or deletes its Game (R27, R30). A delayed model answer does not leave the Game busy. [actions 25; failure_display 19; dashboard 4]

**R3. One request is accepted at a time.** When two requests that start a Job arrive at the same moment, one is accepted and the other is refused (R25). The story then holds exactly one Input and one Narration of the accepted Action. (The model takes an accept as one step, so it does not check the race. A design must.) [actions 26]

## 2. The steps of a Job

### 2.1 A Narration Job (an Action, a Continue, a `/guide` Action, an option)

**R4. The order of the Steps.** A Job of an Action runs these Steps in this order, and each Step that does not apply is skipped:
1. the narrator call, which writes the text. Before it, when the history must be cut, the story memory is written (the status says "Writing the story memory…");
2. the **text save**, which stores the Input and the Narration;
3. the Quantifier, which reads the new Narration and moves the player and the Characters;
4. the event Narration, when a Trigger fired in step 3;
5. the Quantifier again, which reads the event Narration. No further Trigger fires;
6. the Options Step, when the Game's toggle "Generate options after each narration" is on;
7. the write ahead.

The Job frees Send after step 5 (R24). Steps 6 and 7 are its tail. A Job that ends with a failure line writes nothing ahead (R12). [actions 1, 3, 5; dashboard 4, 23; options 8; story_memory 18, 25]

**R5. A typed Action saves its Input and its Narration together.** The text save stores both or neither. Until the text save, the story log ends with a **pending row**: the typed Input. A Job that fails or stops before the text save stores nothing of its Action, and the pending row goes away. A Continue and a `/guide` Action add no Input: only the Narration. [actions 2, 4, 33; failure_display 10; dashboard 19, 20]

**R5a. The story never loses its opening Narration.** A delete on the opening alone answers 400. [story_log 9]

**R6. A blank `/guide` Action answers 400 and starts no Job.** [actions 34]

**R7. The status display names the Step while a Job runs.** The status display answers one of four states: `idle`, `thinking`, `autoplay`, `failed`. These are the exact words:

| What holds the Game | State | Label |
|---|---|---|
| nothing, and no failure line | idle | Ready |
| the narrator call of a Narration | thinking | Generating narration… |
| the narrator call of an Impersonate | thinking | Writing an Impersonate Input… |
| the Quantifier | thinking | Quantifying… |
| the event narrator call | thinking | Generating event… |
| the Options call | thinking | Generating options… |
| the Draft call | thinking | Writing a Draft… |
| the story memory writer (before a narrator call, before a Draft call, or in the write ahead) | thinking | Writing the story memory… |
| an Autoplay run, at a Step of a Job | autoplay | Autoplay: cycle `<n>`/`<Budget>` `<the Step label above>` |
| an Autoplay run, between two Jobs | autoplay | Autoplay: cycle `<n>`/`<Budget>` |
| no Job and no run, and a failure line | failed | the failure line (R37) |

`<n>` is the Cycle in progress, counted from 1. Example: "Autoplay: cycle 1/2 Generating narration…". [dashboard 1, 4, 17, 18, 22, 23; autoplay 15; story_memory 19]

### 2.2 Failures inside a Narration Job

**R8. A failure before the text save stores nothing and gives the Action back.** The narrator call fails, answers empty, finds a Room that does not exist, the storage cannot save the text, a read of the start state or the World fails, or the engine panics: the Job stores no Message. The Game is idle and shows the failure line of that failure (R35, R37). The Action goes back to the Action box (R28). [actions 19, 20; failure_display 8, 10, 11, 14, 19; swipe_new 18, 19, 20; browser_dashboard 54, 58]

**R9. A failure after the text save keeps the text.** A state update that contradicts the World, or a read of the story or of the saved state that fails after the text save, ends the Job with its failure line. The Input and the Narration stay. The Action is not given back: it is saved.

| Read that fails | Record named in the missing-data line | Messages kept |
|---|---|---|
| the World, at the first step | the world | none of the Job |
| the start state, after the narrator call | the start state | none of the Job |
| the story, after the narrator call | the story | the Input and the Narration |
| the saved state, after the Quantifier | the saved state | the Input and the Narration |

[failure_display 9, 13, 14, 16, 17]

**R10. A failed Quantifier is not a failure of the Job.** A Quantifier that fails, is cut off or answers with unusable text gives the prior Character set. The Job goes on, with no failure line. The Quantifier Role is Degraded until a usable reading succeeds. [actions 22, 24; failure_display 21; autoplay 26]

**R11. A failed event Narration keeps the Narration that fired the Trigger.** No event Message is added. The Job ends with its failure line, "The event narration failed." (R37). The story log still offers Retrigger on the Narration. [actions 21; retrigger 9; swipe_new 21]

**R12. After a failure after the text save, only the Options Step still runs.** The Options Step follows when the toggle is on. The write ahead does not run: a Job that ends with a failure line writes nothing ahead. Send stays held until the Options Step has run, and a new Action is refused with "Still thinking...". The failure line shows on the status display only when no Job holds Send (R36). [options 17, 18, 19, 27; story_memory 25; (new scenario: dashboard 28)]

### 2.3 Impersonate, Retry, Retrigger

**R13. An Impersonate Job writes an Input.** The narrator writes the player's Message. The Quantifier then reads it, and a Trigger can fire and answer the Input with an event Narration. The Job then writes ahead when a write ahead is due. It adds no Narration unless a Trigger fires. A failed Impersonate Job stores nothing and gives its Action back. [actions 31, 32; autoplay 23, 31; browser_dashboard 58; swipe_new 24, 30; story_memory 24]

**R14. A Retry adds a Swipe to the last Message.** It does not add a Message. It runs the same Steps as the Job that wrote the Message: the narrator call, the Quantifier and, for a Narration, the event Narration and the Options Step. The Retry of an event Narration writes it again from its stored event record and runs the Quantifier. The Quantifier moves nobody and fires no Trigger. The Options Step then follows when the toggle is on, and the saved Narration empties the dock first. A typed Input has no Retry. [swipe_new 1, 2, 10, 11, 13, 21, 24, 25, 26; story_log 3; story_memory 22; (new scenario: swipe_new 32)]

**R15. A failed Retry adds no Swipe.** The Game shows the failure line. A movement that an earlier Swipe made is not rolled back. Two cases keep what the Retry saved:
- A Retry whose event call failed keeps the new Swipe and the state that its analysis saved.
- The Retry of an event Narration whose own call failed keeps the earlier Swipes and adds none.

[swipe_new 18, 19, 20, 21, 22, 23]

**R16. The Retry of the opening Narration is analysed like any Narration.** The narrator gets the authored opening text of the Scenario that the active Swipe shows. The Quantifier then reads the new Swipe and the game rules run: the player can move, the Characters present can change and a Trigger can fire. A Trigger that fires adds an event Narration after the opening Narration. The Options Step follows when the toggle is on. The saved Narration empties the dock first, also when the toggle is off. [swipe_new 9; (new scenario: swipe_new 31)]

**R17. A Retrigger adds an event Narration.** It writes the event Narration again from the stored event record. It does not move the player. It answers 400 when the Game has no event record, when the last Message is a typed Input, or when the last Message is an event Narration. A failed event call sets the failure line and adds no Message. After the event Narration, the Quantifier reads it and moves nobody. The Options Step follows when the toggle is on. The saved event Narration empties the dock, so the dock is empty when the toggle is off. [retrigger 1, 2, 6, 7, 8, 9; (new scenario: retrigger 10)]

### 2.4 Options

**R18. An `/options` Action starts a Job that holds Send.** The answer replaces the offered set in the dock. It adds no Message. A story with no text answers 400. With no Options Agent the answer says that the agent is unavailable, and the previous set stays. An `/options` Job whose read of the settings fails ends with the missing-data line "The data for this request is missing: the settings." [options 1, 2, 3, 5, 23]

**R19. The dock after each kind of Job.**
- A Narration saved with the toggle on: the dock is empty until the Options Step answers. The answer replaces the set. [options 8, 9]
- A Narration saved with the toggle off: the dock is empty and the Options failure is gone. [options 10, 12, 13]
- An Impersonate Input leaves the set unchanged. [options 11]
- A Job that fails before it saves a Narration keeps the set and the Options failure. [options 14]
- An Options Step that fails, or an Options Agent that is missing, after a Narration with the toggle on: the set is empty and the dock shows the Options failure in place of the strip. [options 15, 16]
- An `/options` Job that fails keeps the previous set and shows the Options failure in its place. [options 6]
- A swipe switch empties the dock and clears the Options failure. [swipe_switch 2, 5]
- A delete of the last Message empties the dock and clears the Options failure. [(new scenario: story_log 27)]
- A Retry of the opening Narration, a Retry of an event Narration, a Retrigger and the use of a Draft each save a Narration, so each empties the dock first and then runs the Options Step when the toggle is on. [(new scenario: swipe_new 31, 32; retrigger 10; rewrite 45)]
- A Stop makes the dock show the previous set again: it clears the Options failure. [options 3, 6]
- While a Job holds the Game, the dock's controls are disabled. [dashboard 3]

The Options failure is not the failure line (R35), except for the missing-data line of R18. An Options failure after a Narration shows in the dock and in the failure banner only, and the status display stays Ready. [(new scenario: options 32)]

**R19a. Options that arrive late are dropped.** The answer of an Options Step is dropped, whether it holds a set or a failure, when a newer Narration saved after its Job's Narration. The dock keeps the newer set and shows no failure from the dropped answer. A late answer that arrives after a newer `/options` set showed is dropped too. A late answer that arrives after a newer Job was accepted, but before that Job's Narration saved, shows: the dock keeps its set until the newer Narration saves, and that Narration then empties the dock. [options 25, 26; (new scenario: options 33)]

### 2.5 The Draft Job and the use of a Draft

**R20. A Rewrite request starts a Draft Job. The story does not change.** The Draft Job writes the Draft into the Rewrite chat of the last Message. Before the Draft call, when the history must be cut, the story memory is written for the Messages that the cut drops (the status says "Writing the story memory…"). A failed call writes no Draft, keeps the request in the chat and shows the failure line. An empty Draft answer writes no Draft. A request whose start state cannot be read answers 500 with the failure line, and the chat holds no request. While the Draft Job runs, the panel shows the request with a pending line "Writing a Draft…" and its controls are disabled. [rewrite 1, 26, 27, 28, 42; story_memory 29]

**R20a. A Stop during a Draft Job keeps the request.** The late answer writes no Draft. A Stop during the story memory writer of a Draft Job keeps the entries of the calls before it. After a failed or stopped Draft Job, the chat says that no Draft was written and offers another try. [rewrite 29, 43; story_memory 32]

**R20b. What is refused for a Rewrite.** An empty request answers 400 "The Draft was not started: The request is empty." and writes nothing. "Another Draft" with no request in the chat answers 400 "The Draft was not started: The chat has no request yet." A show or a use of a Draft that the chat of the last Message does not hold answers 400 ("The Draft was not shown: Draft not found." and "The Draft was not used: Draft not found."). A show of a Draft of an earlier request answers 400 "The Draft was not shown: Only a Draft of the last request can be shown." A use of a Draft that is already a Swipe answers 400 "The Draft was not used: The Draft is already a Swipe of the Message." [rewrite 20, 22, 23, 24, 25]

**R21. The use of a Draft makes a Swipe at once.** The Swipe is the active Swipe and the Draft is marked used. Then:
- on a Narration it starts a Job: the Quantifier reads the Swipe, a Trigger can fire, the Options Step follows when the toggle is on, and the dock is empty when it is off. The Job then writes ahead when a write ahead is due; the writer sees the Draft, not the earlier Swipe;
- on an event Narration it starts a Job: the Quantifier reads the Swipe, it moves nobody and fires no Trigger;
- on an Impersonate Input it starts a Job: the Quantifier reads the Swipe, and a Trigger can fire; the Job writes ahead when due;
- on a typed Input it starts no Job. It skips the Quantifier, leaves the dock alone and keeps the failure line [rewrite 14; (new scenario: rewrite 46)];
- on the opening Narration it saves the Draft as the active Swipe and starts a Job: the Quantifier reads the Draft, the game rules run and a Trigger can fire, as in the Retry of the opening (R16). The Options Step follows when the toggle is on. The next Continue or Impersonate reads the Draft [rewrite 21; (new scenario: rewrite 45)].

A Stop during the Quantifier keeps the new Swipe. A use that fails before its save adds no Swipe and leaves the Draft unused. A Trigger that fires after a used Draft adds an event Narration, and a request on the used Narration is then refused (R25a). [rewrite 10, 11, 12, 13, 14, 15, 16, 18, 21, 30, 31; story_memory 30, 31, 40; dashboard 4]

**R21a. A Rewrite chat belongs to a Message.** A delete of the last Message deletes its chat, and the Message before it gives its own chat back (the model holds one chat per Message and checks this). A Retry, a swipe switch or an edit keeps the Message last. A reset deletes the chats of the old Game. A Game switch shows the chat of each Game only while that Game is active. After an Action, the panel of the old Message still shows its chat, and its requests are refused. The chat is stored, so a new server process shows it again. [rewrite 32, 33, 34, 35, 36, 37, 38]

### 2.6 Autoplay

**R22. An Autoplay run holds its Game from its start until it ends, also between two Jobs.** While it holds the Game, every story write is refused with the busy refusal (R25): an Action, a Retry, a swipe switch, an edit, a delete. [autoplay 13, 14, 19, 22, 24, 27]

**R23. What a run starts.** Its Budget is a whole number from 1 to 100. A missing `cycles` field means 10. A Budget of 0, above 100 or not a whole number answers 400 and starts no run, and the answer comes before the busy check. For each Cycle the run starts one Job:
- a Continue, when the last Message is an Input;
- the first offered Option as an Action, when the last Message is a Narration and the dock offers Options;
- an Impersonate Job, in every other case.

A Trigger that fires in a Continue Job adds its event Narration to the Cycle. A Trigger that fires in an Impersonate Job answers the Input and ends the Cycle. When the Budget is spent, the accept of the run lets go of the Game and the Game is idle. [autoplay intro, 1, 2, 3, 5, 6, 7, 10, 11, 12, 23]

**R23a. A failure ends the run, with two exceptions.** Any Job of the run that ends with a failure line ends the run: a failed narrator call, a failed Impersonate Job, a panic, a contradiction, an event failure, or an accept that cannot read a record. The failure line stays. Two failures do not end it:
- a failed Options Step writes its Options failure and the run goes on;
- a failed Quantifier is not a failure of the Job (R10), so the run plays the whole Budget.

What the Cycle stored depends on the Job. A failed Continue or Option Job stores no Narration and keeps its Input, when the Input was saved before. A failed Impersonate Job stores nothing. A start on a Game that holds an old failure line clears the line. [autoplay intro, 4, 5, 25, 26, 30, 31; failure_display 19]

**R23b. A Stop ends the run.** It does so during a Job and between two Jobs. A run that a Stop ended does not release a run that started after it, and does not start a Job on the Game of that later run. An Action after a Stop between two Jobs keeps its Game from the stopped run. (The model keeps one flag for a run, so it does not tell a stopped run from a new one. A design checks this with its own tests.) [autoplay 8, 9, 19, 28, 29]

**R23c. The run survives a Game switch. A reset or a delete of its Game ends it.** [autoplay 16, 17, 18]

**R23d. While a run holds the Game, the status display shows its progress** (the labels of R7), and the Games list marks the Game as held. [autoplay 15, 21]

## 3. The busy state

**R24. Send is held from the accept of a Job until the Job frees it.** A Job frees Send in one of three ways:
- after the Quantifier and any event Narration have finished with no failure, when Options or the write ahead follow (an early free);
- when it ends;
- never, for an `/options` Job: it holds Send until it ends.

A Job that fails after its text save keeps Send held until its Options Step has run (R12), and it runs no write ahead. The reason: a new accept clears the failure line, so the Job keeps Send until the line is safe to show. The Stop button stays beside Send while a tail runs, so the player can cancel it. [dashboard 23; options 27; story_memory 19; (new scenario: dashboard 28)]

**R25. A refused request answers 409 with two lines.** The first line is "The Game is busy, so `<the words of the request>`." The second line is "Still thinking...". The refusal writes nothing and starts no Job. The answer carries the revision (R42).

The words of the request come from this table. Each starts with a lower-case letter in the sentence above:

| Request | Words |
|---|---|
| Action | the Action was not sent |
| Retry | the Retry was not started |
| Rewrite request, Another Draft | the Draft was not started |
| show of a Draft | the Draft was not shown |
| use of a Draft | the Draft was not used |
| edit of a Message | the edit was not saved |
| Game settings save | the Game settings were not saved |
| Room change of a Message | the Room was not changed |
| Stop (fails with 500) | The Generation was not stopped. |
| reset | the Game was not reset |

For a request that this table does not list (Retrigger, the start of an Autoplay run, a delete of a Message, a swipe switch): the words are the design's: one sentence in the form "the `<thing>` was not `<done>`".

**The order of the checks.** The busy refusal comes first, once the form parses. Four requests run another check first: a request that names no Message (or no Draft) answers 400; the Budget of an Autoplay run is checked before the busy check; a Game settings save checks the Display name first; the text check of an Action runs first and can answer a preview. A request that fails a later check while the Game is idle answers with that failure and no wait line. [screen 3, 17; actions 26; screen I.2; autoplay 10]

**R25a. A request on a Message that is not the last one answers 409.** It applies to every request that acts on the last Message: Retry, Retrigger, delete, swipe switch, Room change, Rewrite request, Another Draft, show and use. The first line is "The last Message changed, so `<the words of the request>`." Example: "The last Message changed, so the Draft was not used." The second line is "The page showed a Message that is no longer the last one." The request changes nothing. A request that names no Message answers 400 with one line ending in ": The request names no Message." [screen 19, 26; rewrite 18, 35]

**R26. What is accepted and what is refused.**

| Request | While a Job holds Send, or a run holds the Game | After Send is free, while a tail runs | Idle |
|---|---|---|---|
| Action, `/guide`, `/impersonate`, `/options` (they start a Job) | refused | accepted | accepted |
| A Save of the Game settings | refused | accepted | accepted |
| Start of an Autoplay run | refused | refused | accepted |
| Retry, Retrigger, Rewrite request, "Another Draft", use of a Draft | refused | refused | accepted |
| A swipe switch, an edit, a delete of a Message | refused | refused | accepted |
| Stop | accepted | accepted | accepted |
| Reset, Game switch, Game create, Game delete | accepted | accepted | accepted |

A Draft Job holds Send like a Narration Job. A Save of the Game settings is also refused while a run holds the Game, before its preset checks. The Job reads the settings that it started with: a Save that is accepted during its tail does not change what the Job already did. A Save during the Options Step starts no step and cancels none: the step answers, and its set shows. The next Job reads the new settings. [(new scenario: options 31)] The story log renders its Edit, Delete and Retry controls disabled during a tail. The active Game cannot be deleted: the request answers 400 "The Game "`<its Display name>`" was not deleted: Cannot delete the active game." A delete of another Game answers success. [(new scenario: options 31); actions 30; autoplay 13, 14, 32; screen 3, I.2; story_memory 19; dashboard 23; games 14, 18, 20]

**R27. A Stop ends every Job and the run of the active Game at once.** The Game is then idle with no failure line. A Stop of an idle Game clears its failure line. What the Job saved before the Stop stays, and nothing else is stored. The answer of a Stop is "reset". A Stop acts on the active Game only. The Job of another Game goes on: the player switches back to that Game and presses Stop there. [dashboard 4, 16; autoplay 8, 9; (new scenario: games 54)]

| Where the Job was held | Records after the Stop |
|---|---|
| the narrator call of an Action or an Impersonate | no Message of the Job |
| the story memory writer before the narrator call | no Message of the Job |
| the Quantifier of a Narration | the Input and the Narration, without the room that the Quantifier would give, and no event Narration |
| the Quantifier of an Impersonate | the Input, no Narration |
| the event narrator call | the Narration that fired the Trigger, no event Narration |
| the Quantifier that reads an event Narration | the Input, the Narration and the event Narration, with the Trigger fired |
| the Options call | the Input, the Narration and the room that the Quantifier gave |
| the story memory writer of the write ahead | the Input, the Narration and the room; no memory entry of the held call |
| the Draft call | the request, no Draft |
| the story memory writer of a Draft Job | the request, no Draft, and the entries of the calls before it |
| the Quantifier of a used Draft | the new Swipe, the Draft marked used |

**R27a. A Stop that cannot read the dock answers 500 and the Job goes on.** The first line of the body is "The Generation was not stopped." The status display still shows the Step of the Job. When the Job's model answer arrives, the Job saves its Narration and the Game is idle. (The model shows it as a step that changes nothing.) [dashboard 8]

**R28. A Stop or a failure before the text save gives the Action back.** The Action goes back into the Action box, but only when the box is empty. Text that the player typed meanwhile stays, and the given-back Action is then lost. The sent Action shows nowhere else. The Action of a `/options` or `/guide` request is given back like any other Action. It is also given back when an `/options` Job fails only in its Options call: the dock then shows the Options failure and the Action comes back. The page keeps the unsaved Action of each Game apart, and a switch to another Game neither drops it nor gives it back on the wrong Game. A screen load that comes before the Stop answers keeps the Action. [browser_dashboard 54, 55, 57, 58, 60, 61; (new scenario: browser_dashboard 71, 72)]

**R29. The late answer of a stopped Job changes nothing.** It stores no text and moves no Role's health. The next Job saves its own text. A reset or a delete of the Game has the same effect on the Job of that Game, at every Step: the late answer of a Quantifier call or an Options call leaves the new Game as the reset made it, with no room, no Character, no set and no Options failure from the old Job. A live tail Job's failed call does move the health of its Role. [dashboard 5; failure_display 22; rewrite 29; reset 3; (new scenario: reset 8)]

**R30. A Job writes only to its own Game.** The Job goes on when the player switches the active Game. A reset of the Game while a Job holds it leaves a new Game with its opening Narration only. A delete of a saved Game while a Job holds it answers success, and the Job's end leaves the active Game idle. [games 14, 20; reset 3; autoplay 16]

**R31. A request from a stale page is refused.** A page shows one Game. Each Game-bound request carries the Game that the page shows. When the active Game is another Game, the answer is 409. The first line is "The active Game changed, so `<the words of the request>`." The second line is "The request named a Game that is no longer active." Nothing is written, the revision does not move, and a Stop of the active Game does not happen. A header that names no Game is refused the same way. A switch, a create or a reset that this page sent also makes the page stale until its next load. A refused send keeps the typed text in the Action box. [screen 4, 5, 7, I.4; browser_dashboard 31, 49]

**R31a. A request that carries no Game name acts on the active Game.** [screen 6, I.3] (The model's requests all name their Game, so the model does not hold this.)

**R31b. With no active Game, every Game-bound request answers 400 and its body holds "No active game".** [screen 27, I.8]

**R32. The status display shows one state.**

| State | When |
|---|---|
| Autoplay (progress) | a run holds the Game |
| step label (thinking) | a Job holds Send |
| failed (the failure line) | no Job holds Send, no run holds the Game, and the Game has a failure line (also while a tail runs) |
| step label of the tail (thinking) | only a tail runs and there is no failure line |
| Ready (idle) | nothing holds the Game and there is no failure line |

A read of the status that races with a new accept never answers Ready: a failed or busy Game never shows as idle. A second Job that fails while an earlier Job's tail runs shows its failure line at once, with Send enabled beside Stop and no pending row. A status display that cannot read its Game answers the missing-data line "The data for this request is missing: the game." and is not idle. With no active Game, the status display answers Ready. [dashboard 1, 9, 10, 24, 25; autoplay 15; failure_display 5]

**R32a. The debug read of the busy state.** It answers true while a Job or a run holds the Game, also during a tail and between two Jobs of a run, and false otherwise. The debug state reports Busy (with the Step, when a Job runs), Failed or Idle. [dashboard 3, 6; autoplay 15]

**R33. The action controls follow the busy state.** While a Job holds Send, Stop replaces Send, and More actions and Autoplay are disabled. While a run holds the Game, Send and Autoplay are disabled and Stop is present. While a tail runs, Send and More actions are enabled beside Stop, and Autoplay is disabled. More actions then offers the Action requests only: the Retry-like requests of the story log stay disabled (R26). While a Draft Job runs, Stop replaces Send. A Game with a failure line is not busy: its controls are enabled. With no active Game, or when the status cannot be read, the controls are enabled. [dashboard 11, 12, 13, 14, 15, 17, 22, 23; autoplay 27]

**R33a. The other controls of the screen follow the busy state.** While a Job or a run holds the Game: the story log's Edit, Delete, Previous swipe, Retry and Rewrite controls are disabled; so are its Retrigger and Next swipe controls during a run; the dock's option buttons are disabled; the Game settings form shows Save disabled, with the reason, during a run. During a write ahead the story log ends with a line "Writing the story memory…" under the Narration. [autoplay 20, 21, 22, 24; dashboard 3, 18; story_memory 19]

## 4. The failure line and the failure messages

**R34. A Game has at most one failure line.** A Job's end writes it, and a request that fails at its accept writes it (R37, last paragraph). A status read of a Game that cannot be read shows the missing-data line without a stored line (R32). The failure line shows on the status display until it is cleared. [failure_display 5, 15; dashboard 1, 9]

**R35. What clears the failure line, and only this:**
- the accept of any request that starts a Job (also an Action that is accepted during another Job's tail);
- the start of an Autoplay run;
- a Stop;
- a swipe switch;
- a delete of a Message (new scenario: story_log 27);
- a reset of the Game, or the removal of the Game.

The use of a Draft on a typed Input starts no Job and does not clear the line (R21). The end of a Job does not clear it, and the end of a Job that succeeds does not clear a line that another Job wrote. A failure with a line in the tail of an earlier Job, a panic included, writes its line after a newer Job's accept: the line shows when the newer Job ends, and that end does not clear it. A swipe switch, a delete of a Message and a Stop also clear the Options failure and a delete also empties the dock. [dashboard 16, 24, 25; swipe_switch 5; autoplay 30; options 3, 6; (new scenario: failure_display 26; story_log 27)]

**R36. A line that a failed Job wrote while the Job still holds Send is not shown as "failed".** The status shows the step label until Send is free. Then it shows the failure line. [options 27; dashboard 25]

**R37. Which failure shows which line.** Each failure kind has its own clamped line. The raw text of the failure is only inside the disclosure of the status display, never in the line. Where a scenario fixes the words, the table gives them. For every other failure the words are the design's: one short line, with the raw text in the disclosure.

| Failure | Line | Stored text | Action back |
|---|---|---|---|
| The provider answers 401 or 403 | "The API key was refused. Check it in Settings." | none | yes |
| The provider answers 402 | "The provider reports no credit left." | none | yes |
| The provider answers 429 | "Too many requests. Wait a moment and try again." | none | yes |
| The call runs past the timeout | "The language model took too long to answer." | none | yes |
| The event Narration fails | "The event narration failed." | the Narration stays | no |
| The engine panics | "The engine failed with an internal error." (it does not name the Action) | what was saved before stays | when before the text save |
| A record cannot be read | "The data for this request is missing: `<record>`." The record is the game, the persona, the start state, the settings, the story, the saved state, the world, or the preset (the line names it) | as saved (R9) | when before the text save |
| The model call fails (unnamed) | the line for an unnamed failure | none | yes |
| The model's answer is empty | the empty-answer line | none | yes |
| The answer is not readable | the unreadable-answer line | none | yes |
| The model spent its token budget before it wrote an answer | the spent-token-budget line, with no instruction | none | yes |
| The prompt is too long for the connection | the prompt-too-long line | none | yes |
| The Narrator's connection has no API key | the missing-key line, naming the Connection and where to set the key | none | yes |
| A Room that does not exist | the line for the failure | none | yes |
| The storage cannot save the text | the save-failed line | none | yes |
| The state update contradicts the World | the contradiction line (not the save-failed line) | the text stays | no |

Each of the last nine lines has its own words, and no two are the same line (the words are the design's). 
A failed request that starts no Job, because its start state or the Game cannot be read, answers 500 with the missing-data line, and the Game shows the same line. [failure_display 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 25; actions 21, 23; rewrite 26; options 23]

**R38. A failure line that cannot be saved leaves the Game idle with no failure line.** The Action is still given back by the client when it never reached its text save. This is the one allowed silent end: the engine has nowhere to put the line. [failure_display 18; (new scenario: browser_dashboard 70)]

**R39. A failed call moves the health of its Role.** There are five Roles. The Narrator is Degraded after an error or an empty answer and Healthy after the next good answer. The Quantifier is Degraded when its answer is unusable and Healthy again after a usable reading. The Options Role follows its Options Step. The Trigger Role is Degraded when its newest attempt carries an error. The Story memory Role is Degraded when a story memory writer call fails on both tries.

The failure banner names each Degraded Role with its failure effect, with a dismiss control for that Role and that failed call, and says that role health covers every Game. It clears when the Role recovers. Its Details disclosure lists each Role with the connection and the model of its newest attempt, and marks only the Degraded ones. A failed save of the call record keeps the Job's original failure line.

A write ahead that fails keeps the Narration, leaves the Game idle and shows no failure line. Only the banner names the Story memory. The next Job writes ahead again from the failed call's first Message. [failure_display 1, 2, 3, 8, 21, 24; dashboard 5; story_memory 23, 26] (The model holds the Story memory Role because the write ahead is a Step. It does not hold the Trigger Role.)

**R40. A panic ends its Job with the internal-error line.** It frees Send and the Game, also inside an Autoplay run. It happens at any Step, also in the tail of a Job. What the Job saved before stays: a panic after the text save keeps the saved text and writes the internal-error line, and the Action is not given back. At the Write Step the model shows it as the failure kind "Internal" of that Step. [failure_display 19; (new scenario: failure_display 27)]

## 5. Screen sync as far as the busy state shows

**R41. Every change of the busy state raises the revision.** That means: the accept of a Job, a Job that reaches its first Step, a Job that ends, a Stop, the start of an Autoplay run, the end of a run, also for a Game that is not the active Game. A committed write to a Rewrite chat also raises it. A save that fails leaves it. The answer of `GET /changes` holds a server id (the same in every answer of one server process) and the revision, which starts again in a new process. [changes 2, 5, 6, 7, 8; rewrite 44]

**R42. Every answer to a request carries the revision of the engine after its write.** A success, a refusal and a failure all carry it. A refusal carries the current revision and does not move it. [screen 1, 2, 3, I.1]

**R43. A late answer of a stopped Job and a refusal do not move the revision.** (inferred from R29 and R25: nothing was written.)

## 6. Resolved questions

Earlier versions of this spec listed 15 conflicts and gaps between the scenarios. The owner answered all of them, and the answers are requirements above. No question is open. The table tells you where each answer stands. The model builds every answer except the one for G6.

| Question (old number) | Answer | Where |
|---|---|---|
| G1: a failure line that an earlier Job's tail writes after a newer Job's accept | It shows when the newer Job ends. The end of the newer Job does not clear it. | R35, R36 |
| G2: a failure line that cannot be saved | Keep the silent end. The Action still comes back. | R38 |
| G3: the given-back Action when the box holds new text | The sent Action is lost. The new text stays. | R28 |
| G4: a panic after the text save | The saved text stays. The internal-error line shows, also for a panic in the tail. | R40 |
| G5: the Retry of the opening, the Retry of an event Narration and the use of a Draft on the opening | Each runs the Quantifier. The opening can move the player, change the Characters and fire a Trigger. An event Narration moves nobody and fires no Trigger. The Options Step follows when the toggle is on. | R14, R16, R19, R21 |
| G6: the note under a Narration that the model cut | Out of scope of this spec. A separate issue covers it. | §7 |
| G7: a Save of the Game settings during the Options Step | The step goes on and its set shows. The Job keeps the settings it started with. | R26 |
| G8: a Stop of the Job of a Game that is not active | The player switches back to the Game and presses Stop. | R27 |
| G9: a late answer after a reset | It changes nothing of the new Game, at every Step. | R29 |
| G10: the Options failure and the failure line | The Options failure shows in the dock and the failure banner only. A record that cannot be read in an `/options` Job writes the line. | R18, R19 |
| G11: when Send frees | After no failure, it frees early. A Job that failed keeps Send through its Options Step and writes nothing ahead. | R12, R24 |
| G12: Options that arrive after a newer accept | They show until a newer Narration saves, and a newer `/options` set drops them. | R19a |
| G13: the Quantifier and Options after a Retrigger, and the effect of a delete | A Retrigger runs both. A delete clears the failure line, the Options failure and the set. | R17, R19, R35 |
| G14: a Draft used on a typed Input and the failure line | The line stays. | R21, R35 |
| G15: the Action of an `/options` or `/guide` request that fails or stops | It comes back, also when only the Options call failed. | R28 |

## 7. Out of scope

- The words of a failure line that no scenario fixes (R37) and of a request outside the tables of R25. The design chooses them.
- How the Job is built: threads, tasks, mutual exclusion, storage transactions.
- The writing of the prompts, the story memory writer's content, the Quantifier's reading, the Trigger rules and the rooms. Only their order and their outcome (Healthy or Degraded, fires or not) matter here.
- The history cut and the story memory entries. The model holds the write ahead as one Step.
- The one-line note under a Narration that the model cut at its token limit. A separate issue covers it, and it does not touch the busy state.
- A Game that holds two server processes at once, and the order of mutual exclusion in the engine. A second server on the same save is not a case of this spec.
- Text check of the Action before it is sent.
- Pruning of call records.
- The Trigger Role as a state of the model: R39 states it, the model does not hold it.
- The statuses 405, 415 and 422 of a malformed request, and the 403 of a form from another site.
- That the active Game names a stored Game. The model checks only that a removed Game holds no Job and no run (`GoneGameHoldsNothing`).

# Part 2: the TLA+ model

```tla
---------------------------- MODULE JobBusy ----------------------------
(***************************************************************************)
(* Spec-level model of the Job and the busy state of Chronicler.           *)
(*                                                                         *)
(* States are what a spec scenario can observe: the story, the dock, the   *)
(* failure line, the Action box, the Rewrite chat of each Message, the     *)
(* Autoplay run, what the status display shows.                            *)
(* Actions are what a person or the model does: send an Action, press      *)
(* Stop, a model answer (or its failure, or a late answer after a Stop).   *)
(* Each rule names the requirement of spec.md and the spec scenario that   *)
(* it checks, in the form  \* [docs/specs/<file>.md] SCENARIO: <n>         *)
(*                                                                         *)
(* A "stamp" numbers each accepted Job. It stands for "the Job that was    *)
(* accepted n-th". It is not an id that a design must keep.                *)
(***************************************************************************)
EXTENDS Naturals, Sequences, FiniteSets

CONSTANTS
    Games,       \* the Games, 2 at most (model values)
    JobGames,    \* the Games on which a Job or a run may start
    MaxJobs,     \* the most Jobs that the whole run accepts
    MaxMsgs,     \* the most Messages in one story
    MaxSwipes,   \* the most Swipes of the last Message
    Budget,      \* the Budget of an Autoplay run; 0 means no runs
    KindsOn,     \* which requests the person sends
    Faults,      \* which failures the model may cause ("Memory": a failed write ahead; "StopFail": a Stop that cannot read the dock)
    WaChoices,   \* {FALSE}, or BOOLEAN when the write ahead after a Narration is in the run
    ToggleInit,  \* the starting values of the Options toggle of a Game
    GameOps      \* which Game changes the person makes: "Switch", "Reset", "Delete"

SendVariants == {"typed", "cont", "guide", "imp", "opts"}
OtherKinds   == {"Retry", "Retrigger", "Draft", "DraftAgain", "Use", "Run", "Save", "Swipe", "Delete"}
FailKinds    == {"Call", "Empty", "Room", "Save", "Missing",
                 "Contradiction", "Event", "Internal"}
MsgKinds     == {"Input", "Imp", "Narr", "Event"}
Roles        == {"Narrator", "Quantifier", "Options", "Memory"}
Stamps       == 1 .. MaxJobs

ASSUME /\ KindsOn \subseteq (SendVariants \cup OtherKinds)
       /\ Faults \subseteq (FailKinds \cup {"LineLost", "Memory", "StopFail"})
       /\ GameOps \subseteq {"Switch", "Reset", "Delete"}
       /\ JobGames \subseteq Games /\ Cardinality(Games) <= 2

VARIABLES
    G,        \* per Game: what the screen of that Game shows (record below)
    jb,       \* per stamp: the Job that was accepted n-th
    late,     \* stamps of stopped Jobs whose model answer is still to come
    health,   \* per Role: "ok" or "bad" (the failure banner)
    active,   \* the active Game
    page,     \* the Game that the open dashboard page shows; its requests name it.
              \* "stale" after a reset or a create that this page sent, until the next load.
    next      \* the stamp of the next Job

vars == <<G, jb, late, health, active, page, next>>

(***************************************************************************)
(* Game record                                                              *)
(*  story    the kinds of the Messages, oldest first. Starts with the       *)
(*           opening Narration, which a Game never loses.                   *)
(*  swipes   the number of Swipes of the last Message                       *)
(*  analysed the active Swipe of the last Message holds the state that      *)
(*           the analysis wrote (a room can show on it)                     *)
(*  evCtx    the story log offers Retrigger on the last Message             *)
(*  dockSet  the offered set in the dock: 0 is none, n is the set that      *)
(*           the Job with stamp n made                                      *)
(*  dockFail the dock shows the Options failure in place of the strip       *)
(*  toggle   "Generate options after each narration"                        *)
(*  failure  the failure line of the status display, or "none"              *)
(*  box      the Action box: "empty", "new" (text of the person) or         *)
(*           "sent" (the Action that a failed or stopped Job gave back)     *)
(*  chats    the Rewrite chat of each Message, oldest first (same length as *)
(*           story): "none", "noDraft" (the last request has no Draft),     *)
(*           "draft" (it has a shown Draft) or "used" (that Draft is a Swipe)*)
(*  narr     the stamp of the Job that saved the newest Narration           *)
(*  run      "off" or "on": an Autoplay run holds the Game                  *)
(*  cycles   the Cycles that the run completed                              *)
(*  exists   the Game is stored                                             *)
(***************************************************************************)
FreshGame(t) == [story |-> <<"Narr">>, swipes |-> 1, analysed |-> TRUE, evCtx |-> FALSE,
                 dockSet |-> 0, dockFail |-> FALSE, toggle |-> t, failure |-> "none",
                 box |-> "empty", chats |-> <<"none">>, narr |-> 0,
                 run |-> "off", cycles |-> 0, exists |-> TRUE]

NoJob == [st |-> "new", g |-> "none", kind |-> "Act", step |-> "Write",
          inp |-> FALSE, fromBox |-> FALSE, saved |-> FALSE, narr |-> FALSE,
          fail |-> "none", run |-> FALSE, wa |-> FALSE, tgt |-> "Narr",
          fire |-> FALSE, ev |-> FALSE]

(***************************************************************************)
(* Reading the busy state                                                   *)
(***************************************************************************)
Live(s)   == jb[s].st = "live"
Jobs(g)   == {s \in Stamps : Live(s) /\ jb[s].g = g}
\* Send is held while a Job has not freed it, also when the Job has failed
\* and only its tail still runs. [docs/specs/options.md] SCENARIO: 27
HoldsSend(j) == \/ j.step \in {"Write", "Quantify", "Event"}
             \/ j.kind = "Opts"
             \/ j.fail # "none"
Front(g)  == {s \in Jobs(g) : HoldsSend(jb[s])}
TailJobs(g)   == Jobs(g) \ Front(g)
RunOn(g)  == G[g].run = "on"
SendHeld(g) == Front(g) # {} \/ RunOn(g)
Busy(g)       == Jobs(g) # {} \/ RunOn(g)
Last(g)   == G[g].story[Len(G[g].story)]
\* the Rewrite chat of the last Message
Chat(g)   == G[g].chats[Len(G[g].story)]
\* Add Messages to a story; a new Message has no chat.
AddMsgs(ng, ks) == [ng EXCEPT !.story = @ \o ks, !.chats = @ \o [i \in 1 .. Len(ks) |-> "none"]]
\* Set the chat of the last Message.
SetChat(ng, c) == [ng EXCEPT !.chats = [@ EXCEPT ![Len(ng.story)] = c]]
\* the pending Input row of the story log
\* [docs/specs/dashboard.md] SCENARIO: 19
Pending(g) == \E s \in Front(g) : jb[s].kind = "Act" /\ jb[s].inp /\ ~jb[s].saved

\* what the status display shows
\* [docs/specs/dashboard.md] SCENARIO: 1, 24, 25  [docs/specs/autoplay.md] SCENARIO: 15
Display(g) ==
    IF RunOn(g) THEN "autoplay"
    ELSE IF Front(g) # {} THEN "step"
    ELSE IF G[g].failure # "none" THEN "failed"
    ELSE IF TailJobs(g) # {} THEN "step"
    ELSE "idle"

(***************************************************************************)
(* Initial state                                                            *)
(***************************************************************************)
Init == \* the toggle of each Game starts either way
    /\ \E t \in [Games -> ToggleInit] : G = [g \in Games |-> FreshGame(t[g])]
    /\ jb = [s \in Stamps |-> NoJob]
    /\ late = {}
    /\ health = [r \in Roles |-> "ok"]
    /\ active \in Games
    /\ page = active
    /\ next = 1

(***************************************************************************)
(* Helpers for Jobs                                                         *)
(***************************************************************************)
MkJob(g, kind, step, inp, fromBox, isRun, tgt, fire, ev, wa) ==
    [NoJob EXCEPT !.st = "live", !.g = g, !.kind = kind, !.step = step,
                  !.inp = inp, !.fromBox = fromBox, !.run = isRun, !.tgt = tgt,
                  !.fire = fire, !.ev = ev, !.wa = wa]

\* A Job that has no step left: its end writes the failure line and the Action box.
Done == "Done"

LostChoices(j) == IF j.fail # "none" /\ "LineLost" \in Faults THEN BOOLEAN ELSE {FALSE}

\* The end of a Job, written to its own Game only.
\* [docs/specs/failure_display.md] SCENARIO: 5, 18, 19  [docs/specs/browser_dashboard.md] SCENARIO: 54, 55, 58
\* [docs/specs/autoplay.md] SCENARIO: 4, 31
FinishGame(j, ng, lost) ==
    [ng EXCEPT
        !.failure = IF j.fail # "none" /\ ~lost THEN j.fail ELSE ng.failure,
        !.box     = IF j.fail # "none" /\ j.fromBox /\ ~j.saved /\ ng.box = "empty"
                    THEN "sent" ELSE ng.box,
        !.run     = IF j.run /\ j.fail # "none" THEN "off" ELSE ng.run,
        !.cycles  = IF j.run /\ j.fail = "none"
                       /\ ng.story[Len(ng.story)] \in {"Narr", "Event"}
                    THEN ng.cycles + 1 ELSE ng.cycles]

\* Store the new state of a Job and of its Game, or end the Job.
Settle(s, j2, ng, lost) ==
    LET g == j2.g IN
    IF j2.step # Done
    THEN /\ jb' = [jb EXCEPT ![s] = j2]
         /\ G'  = [G EXCEPT ![g] = ng]
    ELSE /\ jb' = [jb EXCEPT ![s] = [j2 EXCEPT !.st = "done"]]
         /\ G'  = [G EXCEPT ![g] = FinishGame(j2, ng, lost)]

\* After the last model step of a Job: its tail (Options, write ahead) or its end.
\* [docs/specs/dashboard.md] SCENARIO: 23  [docs/specs/options.md] SCENARIO: 17, 18, 19
\* A Job of a Narration runs the Options Step when the toggle is on, also after a failure.
\* A Job that has a write ahead runs it, and only when it ends with no failure line:
\* an Impersonate Job and the use of a Draft write ahead too.
\* [docs/specs/story_memory.md] SCENARIO: 24, 25, 31, 40
AfterFront(j, ng) ==
    IF j.narr /\ ng.toggle THEN [j EXCEPT !.step = "Options"]
    ELSE IF j.wa /\ j.fail = "none" THEN [j EXCEPT !.step = "WriteAhead"]
    ELSE [j EXCEPT !.step = Done]

\* A Narration was saved: the dock is empty until the Options of this Job arrive.
\* [docs/specs/options.md] SCENARIO: 12, 13, 14, 25
NarrationSaved(ng, s) == [ng EXCEPT !.dockSet = 0, !.dockFail = FALSE, !.narr = s]

SetHealth(r, v) == health' = [health EXCEPT ![r] = v]

(***************************************************************************)
(* The person's actions                                                     *)
(***************************************************************************)
\* A request of the open page reaches the Game that it names, which is the active Game.
\* A stale page gets a refusal. [docs/specs/screen.md] SCENARIO: 4, 5, 7
PageReq(g) == /\ page = g /\ active = g /\ G[g].exists

Typing ==  \* [docs/specs/browser_dashboard.md] SCENARIO: 55, 60
    /\ page \in Games /\ G[page].exists
    /\ G' = [G EXCEPT ![page].box = "new"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

PageLoad ==  \* the screen load shows the active Game
    /\ page # active
    /\ page' = active
    /\ UNCHANGED <<G, jb, late, health, active, next>>

StaleRefused ==  \* 409 "The active Game changed ..." and nothing is written
    \* [docs/specs/screen.md] SCENARIO: 4, 7  [docs/specs/browser_dashboard.md] SCENARIO: 31, 49
    /\ \/ page \notin Games
       \/ page # active
       \/ (page \in Games /\ ~G[page].exists)
    /\ UNCHANGED <<G, jb, late, health, active, page, next>>

\* The most Messages that a Job of this kind can add: the Input, the Narration and an
\* event Narration. It is only headroom for the bound MaxMsgs.
AddLen(v) == CASE v = "typed" -> 3 [] v = "cont" -> 2 [] v = "guide" -> 2
               [] v = "imp" -> 2 [] OTHER -> 0

\* Send an Action. Accepted when no Job holds Send and no run holds the Game.
\* [docs/specs/actions.md] SCENARIO: 1, 4, 26, 31, 33  [docs/specs/dashboard.md] SCENARIO: 23
SendAccept(g, v) ==
    LET boxNeeded == v # "cont"
        j == CASE v = "typed" -> MkJob(g, "Act", "Write", TRUE, TRUE, FALSE, "Narr", TRUE, FALSE, FALSE)
          [] v = "cont"  -> MkJob(g, "Act", "Write", FALSE, FALSE, FALSE, "Narr", TRUE, FALSE, FALSE)
          [] v = "guide" -> MkJob(g, "Act", "Write", FALSE, TRUE, FALSE, "Narr", TRUE, FALSE, FALSE)
          [] v = "imp"   -> MkJob(g, "Imp", "Write", FALSE, TRUE, FALSE, "Narr", TRUE, FALSE, FALSE)
          [] OTHER       -> MkJob(g, "Opts", "Options", FALSE, TRUE, FALSE, "Narr", FALSE, FALSE, FALSE)
    IN
    /\ v \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~SendHeld(g)
    /\ next <= MaxJobs
    /\ Len(G[g].story) + AddLen(v) <= MaxMsgs
    /\ IF boxNeeded THEN G[g].box # "empty" ELSE G[g].box = "empty"
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = [j EXCEPT !.wa = wa]]
    /\ G' = [G EXCEPT ![g].failure = "none",
                      ![g].box = IF boxNeeded THEN "empty" ELSE G[g].box]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* The request fails at once with the missing-data line (500) and starts no Job.
\* [docs/specs/failure_display.md] SCENARIO: 15  [docs/specs/actions.md] SCENARIO: 23
\* The Action box keeps its text: the answer is an error answer. Like any Action, it is
\* also accepted while a tail runs.
Accept500(g) ==
    /\ "Missing" \in Faults
    /\ PageReq(g) /\ g \in JobGames
    /\ ~SendHeld(g)
    /\ G' = [G EXCEPT ![g].failure = "Missing"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* A request that the busy state refuses: 409 "Still thinking...", nothing is written.
\* [docs/specs/screen.md] SCENARIO: 3  [docs/specs/actions.md] SCENARIO: 26
\* [docs/specs/autoplay.md] SCENARIO: 13, 14
Refused ==
    /\ \E g \in Games :
         /\ PageReq(g)
         /\ Busy(g)     \* an Action while Send is held; a Retry, an edit, a delete, a Draft, a run while any Job holds the Game
    /\ UNCHANGED <<G, jb, late, health, active, page, next>>

\* Retry: redo the last generation as a new Swipe. A Message that the model wrote only.
\* The Retry of the opening Narration is analysed like any Narration: the Quantifier
\* can move the player and a Trigger can fire. The Retry of an event Narration fires no Trigger.
\* [docs/specs/swipe_new.md] SCENARIO: 1, 9, 10, 18, 19, 25, 26, 31, 32
RetryAccept(g) ==
    LET lk == Last(g)
        step == IF lk = "Event" THEN "Event" ELSE "Write"
        fire == lk \in {"Narr", "Imp"}
    IN
    /\ "Retry" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ next <= MaxJobs
    /\ lk # "Input"                   \* a typed Input has no Retry
    /\ G[g].swipes < MaxSwipes
    /\ Len(G[g].story) + 1 <= MaxMsgs
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = MkJob(g, "Retry", step, FALSE, FALSE, FALSE, lk, fire, FALSE, wa)]
    /\ G' = [G EXCEPT ![g].failure = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* Retrigger: write the event Narration again from the stored event record.
\* After its event Narration the Quantifier runs and moves nobody; the Options Step follows when
\* the toggle is on.
\* [docs/specs/retrigger.md] SCENARIO: 1, 6, 7, 8, 9, 10
RetriggerAccept(g) ==
    /\ "Retrigger" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ next <= MaxJobs
    /\ G[g].evCtx /\ Last(g) \in {"Narr", "Imp"}
    /\ Len(G[g].story) + 1 <= MaxMsgs
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = MkJob(g, "Retrigger", "Event", FALSE, FALSE, FALSE, Last(g), FALSE, TRUE, wa)]
    /\ G' = [G EXCEPT ![g].failure = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* A Draft Job: a request in the Rewrite chat, or "Another Draft" for the last request.
\* [docs/specs/rewrite.md] SCENARIO: 1, 22, 23, 27, 29, 42, 43  [docs/specs/dashboard.md] SCENARIO: 22
DraftAccept(g, again) ==
    /\ (IF again THEN "DraftAgain" ELSE "Draft") \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ next <= MaxJobs
    /\ again => Chat(g) # "none"
    /\ jb' = [jb EXCEPT ![next] = MkJob(g, "Draft", "Write", FALSE, FALSE, FALSE, Last(g), FALSE, FALSE, FALSE)]
    /\ G' = [G EXCEPT ![g] = SetChat([G[g] EXCEPT !.failure = "none"],
                                      IF again /\ Chat(g) \in {"draft", "used"} THEN Chat(g) ELSE "noDraft")]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* Use a Draft: it becomes the active Swipe at once; the analysis follows.
\* On the opening Narration it is analysed like a Retry of the opening.
\* [docs/specs/rewrite.md] SCENARIO: 10, 11, 12, 13, 14, 16, 20, 30, 31, 45, 46  [docs/specs/dashboard.md] SCENARIO: 4
UseAccept(g) ==
    LET lk == Last(g)
        isIn == lk = "Input"
        gets == lk \in {"Narr", "Event"}
        \* a use on a typed Input starts no Job: it leaves the failure line alone
        g1 == SetChat([G[g] EXCEPT !.failure = IF isIn THEN @ ELSE "none", !.swipes = @ + 1,
                                   !.analysed = IF isIn THEN @ ELSE FALSE, !.evCtx = FALSE], "used")
        g2 == IF gets THEN NarrationSaved(g1, next) ELSE g1
        j == [MkJob(g, "Use", "Quantify", FALSE, FALSE, FALSE, lk, lk \in {"Narr", "Imp"}, lk = "Event", FALSE)
                 EXCEPT !.narr = gets, !.saved = TRUE]
    IN
    /\ "Use" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ isIn \/ next <= MaxJobs      \* a use on a typed Input starts no Job
    /\ Chat(g) = "draft"
    /\ G[g].swipes < MaxSwipes
    /\ \E wa \in WaChoices :
         IF isIn
         THEN /\ jb' = jb             \* a typed Input: no analysis, no Job beyond the save
              /\ G' = [G EXCEPT ![g] = g2]
              /\ next' = next
         ELSE /\ jb' = [jb EXCEPT ![next] = [j EXCEPT !.wa = wa]]
              /\ G' = [G EXCEPT ![g] = g2]
              /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* A use that fails before its save adds no Swipe and leaves the Draft unused.
\* [docs/specs/rewrite.md] SCENARIO: 26, 31
UseAcceptFails(g, k) ==
    /\ "Use" \in KindsOn
    /\ k \in Faults /\ k \in {"Room", "Missing", "Internal"}
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ Chat(g) = "draft"
    /\ G' = [G EXCEPT ![g].failure = k]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Swipe switch: the game is as that Swipe left it; the dock is empty; failure lines clear.
\* [docs/specs/swipe_switch.md] SCENARIO: 1, 2, 3, 5
SwipeSwitch(g) ==
    /\ "Swipe" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ G[g].swipes > 1
    /\ \E ev \in IF Last(g) \in {"Narr", "Imp"} THEN BOOLEAN ELSE {FALSE} :
         G' = [G EXCEPT ![g].failure = "none", ![g].dockFail = FALSE, ![g].dockSet = 0,
                        ![g].evCtx = ev]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Delete the last Message (never the only one).
\* It clears the failure line, the Options failure and the offered set.
\* [docs/specs/story_log.md] SCENARIO: 1, 2, 3, 9, 27  [docs/specs/rewrite.md] SCENARIO: 33
RemoveLastMessage(g) ==
    /\ "Delete" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ Len(G[g].story) >= 2
    /\ \E ev \in BOOLEAN :
         \* the chat of the deleted Message goes with it; the Message before it has its own chat back
         G' = [G EXCEPT ![g].story = SubSeq(@, 1, Len(@) - 1), ![g].swipes = 1,
                        ![g].chats = SubSeq(G[g].chats, 1, Len(G[g].chats) - 1),
                        ![g].analysed = TRUE, ![g].evCtx = ev,
                        ![g].failure = "none", ![g].dockSet = 0, ![g].dockFail = FALSE]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Save of the Game settings: refused while a Job holds Send or a run holds the Game.
\* A Save during the Options Step starts and cancels no step: a Job reads the toggle when its
\* Quantifier step ends.
\* [docs/specs/actions.md] SCENARIO: 30  [docs/specs/options.md] SCENARIO: 31  [docs/specs/autoplay.md] SCENARIO: 14, 22, 32
SaveGameSettings(g) ==
    /\ "Save" \in KindsOn
    /\ G[g].exists
    /\ ~SendHeld(g)
    /\ \E t \in ToggleInit : G' = [G EXCEPT ![g].toggle = t]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Autoplay.
\* [docs/specs/autoplay.md] SCENARIO: 1, 10, 11, 12, 30
StartRun(g) ==
    /\ "Run" \in KindsOn /\ Budget > 0
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ G' = [G EXCEPT ![g].run = "on", ![g].cycles = 0, ![g].failure = "none"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* The run picks the next Job: a Continue when the last Message is an Input; else the
\* first Option when the dock offers Options; else an Impersonate.
\* [docs/specs/autoplay.md] SCENARIO: 1, 2, 6, 7
RunNext(g) ==
    LET lk == Last(g)
        v == IF lk \in {"Input", "Imp"} THEN "cont" ELSE IF G[g].dockSet # 0 THEN "opt" ELSE "imp"
        j == CASE v = "cont" -> MkJob(g, "Act", "Write", FALSE, FALSE, TRUE, "Narr", TRUE, FALSE, FALSE)
          [] v = "opt"  -> MkJob(g, "Act", "Write", TRUE, FALSE, TRUE, "Narr", TRUE, FALSE, FALSE)
          [] OTHER      -> MkJob(g, "Imp", "Write", FALSE, FALSE, TRUE, "Narr", TRUE, FALSE, FALSE)
        add == IF v = "opt" THEN 3 ELSE 2
    IN
    /\ RunOn(g) /\ Jobs(g) = {}
    /\ G[g].cycles < Budget
    /\ next <= MaxJobs
    /\ Len(G[g].story) + add <= MaxMsgs
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = [j EXCEPT !.wa = wa]]
    /\ next' = next + 1
    /\ UNCHANGED <<G, late, health, active, page>>

\* An accept of the run cannot read a record: the run ends with that line.
\* [docs/specs/autoplay.md] SCENARIO: 25
RunAcceptFails(g) ==
    /\ "Missing" \in Faults
    /\ RunOn(g) /\ Jobs(g) = {}
    /\ G[g].cycles < Budget
    /\ G' = [G EXCEPT ![g].run = "off", ![g].failure = "Missing"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* The budget is spent: the accept of the run lets go of the Game.
\* [docs/specs/autoplay.md] SCENARIO: 1
RunRelease(g) ==
    /\ RunOn(g) /\ Jobs(g) = {}
    /\ G[g].cycles >= Budget
    /\ G' = [G EXCEPT ![g].run = "off"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Stop. It acts on the active Game and ends every Job and the run at once.
\* It gives back an Action whose text the Job has not saved, when the box is empty.
\* It clears a failure line and the Options failure.
\* [docs/specs/dashboard.md] SCENARIO: 4, 16, 22, 23  [docs/specs/autoplay.md] SCENARIO: 8, 9
\* [docs/specs/browser_dashboard.md] SCENARIO: 57, 61, 72  [docs/specs/screen.md] SCENARIO: 5
\* [docs/specs/games.md] SCENARIO: 54
StopOn(g) ==
    /\ PageReq(g)
    /\ LET js == Jobs(g)
           gives == \E s \in js : jb[s].fromBox /\ ~jb[s].saved
       IN
       /\ jb' = [s \in Stamps |-> IF s \in js THEN [jb[s] EXCEPT !.st = "dead"] ELSE jb[s]]
       /\ late' = late \cup js
       /\ G' = [G EXCEPT ![g].run = "off", ![g].failure = "none", ![g].dockFail = FALSE,
                         ![g].box = IF gives /\ @ = "empty" THEN "sent" ELSE @]
    /\ UNCHANGED <<health, active, page, next>>

Stop == \E g \in Games : StopOn(g)

\* A Stop that cannot read the dock answers 500 and leaves the Job running.
\* It writes nothing: the model shows it as a step that changes no variable.
\* [docs/specs/dashboard.md] SCENARIO: 8
StopFails ==
    /\ "StopFail" \in Faults
    /\ \E g \in Games : PageReq(g) /\ Busy(g)
    /\ UNCHANGED <<G, jb, late, health, active, page, next>>

\* The person changes the Game: switch, reset, delete a Game that is not active.
\* [docs/specs/games.md] SCENARIO: 14, 20  [docs/specs/reset.md] SCENARIO: 3, 8
\* [docs/specs/autoplay.md] SCENARIO: 16, 17, 18
SwitchGame ==
    /\ "Switch" \in GameOps
    /\ \E h \in Games :
         /\ h # active /\ G[h].exists
         /\ active' = h
    /\ UNCHANGED <<G, jb, late, health, page, next>>

KillJobs(g) == [s \in Stamps |-> IF Live(s) /\ jb[s].g = g THEN [jb[s] EXCEPT !.st = "dead"] ELSE jb[s]]

\* A reset makes a new Game. The page that sent it still names the old Game until the
\* next load, so its next request is refused as stale.
\* [docs/specs/browser_dashboard.md] SCENARIO: 31
ResetOn(g) ==
    /\ "Reset" \in GameOps
    /\ PageReq(g)
    /\ G' = [G EXCEPT ![g] = FreshGame(G[g].toggle)]
    /\ jb' = KillJobs(g)
    /\ late' = late \cup Jobs(g)
    /\ page' = "stale"
    /\ UNCHANGED <<health, active, next>>

ResetGame == \E g \in Games : ResetOn(g)

RemoveOn(h) ==
    /\ "Delete" \in GameOps
    /\ h # active /\ G[h].exists
    /\ \E o \in Games : o # h /\ G[o].exists
    /\ G' = [G EXCEPT ![h] = [FreshGame(FALSE) EXCEPT !.exists = FALSE]]
    /\ jb' = KillJobs(h)
    /\ late' = late \cup Jobs(h)
    /\ UNCHANGED <<health, active, page, next>>

RemoveGame == \E h \in Games : RemoveOn(h)

(***************************************************************************)
(* What the model does: the steps of a Job                                  *)
(***************************************************************************)
\* The narrator call of a Narration, an Impersonate Input, a Retry or a Draft answers with a text.
\* A typed Action saves its Input with its Narration in one unit.
\* [docs/specs/actions.md] SCENARIO: 1, 2, 4, 33  [docs/specs/failure_display.md] SCENARIO: 10
\* [docs/specs/swipe_new.md] SCENARIO: 1, 24  [docs/specs/rewrite.md] SCENARIO: 1, 27
WriteOk(s) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Write"
    /\ CASE j.kind = "Act" ->
             LET g1 == [AddMsgs(NarrationSaved(ng, s), IF j.inp THEN <<"Input", "Narr">> ELSE <<"Narr">>)
                        EXCEPT !.swipes = 1, !.analysed = FALSE, !.evCtx = FALSE]
             IN Settle(s, [j EXCEPT !.step = "Quantify", !.saved = TRUE, !.narr = TRUE], g1, FALSE)
         [] j.kind = "Imp" ->
             LET g1 == [AddMsgs(ng, <<"Imp">>) EXCEPT !.swipes = 1, !.analysed = FALSE, !.evCtx = FALSE]
             IN Settle(s, [j EXCEPT !.step = "Quantify", !.saved = TRUE], g1, FALSE)
         [] j.kind = "Retry" ->
             LET base == [ng EXCEPT !.swipes = @ + 1, !.analysed = FALSE, !.evCtx = FALSE]
                 g1 == IF j.tgt = "Narr" THEN NarrationSaved(base, s) ELSE base
                 j1 == [j EXCEPT !.saved = TRUE, !.narr = (j.tgt = "Narr")]
             IN Settle(s, [j1 EXCEPT !.step = "Quantify"], g1, FALSE)
         [] OTHER \* a Draft
             -> Settle(s, [j EXCEPT !.step = Done],
                       SetChat(ng, "draft"), FALSE)
    /\ IF j.kind = "Draft" \/ j.kind = "Act" \/ j.kind = "Imp" \/ j.kind = "Retry"
       THEN SetHealth("Narrator", "ok") ELSE UNCHANGED health
    /\ UNCHANGED <<late, active, page, next>>

\* The narrator call fails, answers empty, finds an invalid room, the save fails, or
\* the engine panics. Nothing of the Job is stored; the Action goes back to the box.
\* [docs/specs/actions.md] SCENARIO: 19, 20  [docs/specs/failure_display.md] SCENARIO: 8, 10, 11, 19, 20, 25
\* [docs/specs/swipe_new.md] SCENARIO: 18, 19, 20  [docs/specs/rewrite.md] SCENARIO: 27, 28
WriteFails(s, k) ==
    LET j == jb[s] ng == G[j.g] IN
    /\ Live(s) /\ j.step = "Write" /\ k \in Faults
    /\ k \in {"Call", "Empty", "Room", "Save", "Missing", "Internal"}
    /\ \E lost \in LostChoices([j EXCEPT !.fail = k]) :
         Settle(s, [j EXCEPT !.fail = k, !.step = Done], ng, lost)
    /\ IF k \in {"Call", "Empty"} THEN SetHealth("Narrator", "bad") ELSE UNCHANGED health
    /\ UNCHANGED <<late, active, page, next>>

\* The Quantifier answers. Its result is saved with the text.
\* A Trigger may fire in an analysed generation. A Quantifier that fails or answers
\* unusably gives a fallback; the Job goes on and the Quantifier is Degraded.
\* [docs/specs/actions.md] SCENARIO: 3, 22, 24  [docs/specs/failure_display.md] SCENARIO: 21
QuantifyOk(s, fires, degraded) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Quantify"
    /\ fires => (j.fire /\ ~j.ev)
    /\ LET g1 == [ng EXCEPT !.analysed = TRUE, !.evCtx = fires]
       IN IF fires
          THEN Settle(s, [j EXCEPT !.step = "Event"], g1, FALSE)
          ELSE Settle(s, AfterFront(j, g1), g1, FALSE)
    /\ SetHealth("Quantifier", IF degraded THEN "bad" ELSE "ok")
    /\ UNCHANGED <<late, active, page, next>>

\* The state update fails or a read fails after the text was saved: the text stays,
\* the Job ends with its line, and the tail still runs, with Send held.
\* [docs/specs/failure_display.md] SCENARIO: 9, 13, 14, 16, 17  [docs/specs/options.md] SCENARIO: 18
QuantifyFails(s, k) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Quantify" /\ k \in Faults
    /\ k \in {"Contradiction", "Missing"}
    /\ LET j1 == [j EXCEPT !.fail = k]
           g1 == [ng EXCEPT !.analysed = FALSE, !.evCtx = FALSE]
       IN \E lost \in LostChoices(j1) : Settle(s, AfterFront(j1, g1), g1, lost)
    /\ UNCHANGED health
    /\ UNCHANGED <<late, active, page, next>>

\* The event Narration is written: a new Message, or a new Swipe when a Retry redoes one.
\* The Quantifier then reads it again; no further Trigger fires.
\* [docs/specs/actions.md] SCENARIO: 3, 21  [docs/specs/retrigger.md] SCENARIO: 1  [docs/specs/swipe_new.md] SCENARIO: 10
EventOk(s) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Event"
    /\ LET asSwipe == j.kind = "Retry" /\ j.tgt = "Event"
           base0 == IF asSwipe THEN ng ELSE AddMsgs(ng, <<"Event">>)
           base == [base0 EXCEPT !.swipes = IF asSwipe THEN @ + 1 ELSE 1,
                                 !.analysed = FALSE, !.evCtx = FALSE]
           g1 == NarrationSaved(base, s)
       IN Settle(s, [j EXCEPT !.step = "Quantify", !.ev = TRUE, !.narr = TRUE, !.saved = TRUE], g1, FALSE)
    /\ SetHealth("Narrator", "ok")
    /\ UNCHANGED <<late, active, page, next>>

\* The event narrator call fails or its save fails. The Narration that fired the Trigger
\* stays, no Message is added, and the story log still offers Retrigger on it.
\* [docs/specs/actions.md] SCENARIO: 21  [docs/specs/retrigger.md] SCENARIO: 9
\* [docs/specs/swipe_new.md] SCENARIO: 21, 23  [docs/specs/options.md] SCENARIO: 17, 19, 27
EventFails(s) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Event" /\ "Event" \in Faults
    /\ LET j1 == [j EXCEPT !.fail = "Event"]
       IN \E lost \in LostChoices(j1) : Settle(s, AfterFront(j1, ng), ng, lost)
    /\ SetHealth("Narrator", "bad")
    /\ UNCHANGED <<late, active, page, next>>

\* The Options call answers or fails. A late answer behind a newer Narration or a newer set is dropped.
\* An /options Job whose Options call fails shows the Options failure and gives its Action back.
\* [docs/specs/options.md] SCENARIO: 1, 6, 15, 16, 25, 26, 33  [docs/specs/autoplay.md] SCENARIO: 5
\* [docs/specs/browser_dashboard.md] SCENARIO: 72
OptionsDone(s, ok) ==
    LET j == jb[s] g == j.g ng == G[g]
        stale == ng.narr > s \/ ng.dockSet > s
        g1 == IF j.kind = "Opts"
              THEN IF ok THEN [ng EXCEPT !.dockSet = s, !.dockFail = FALSE]
                   ELSE [ng EXCEPT !.dockFail = TRUE,
                                   !.box = IF @ = "empty" THEN "sent" ELSE @]   \* the Action comes back
              ELSE IF stale THEN ng
                   ELSE IF ok THEN [ng EXCEPT !.dockSet = s, !.dockFail = FALSE]
                   ELSE [ng EXCEPT !.dockSet = 0, !.dockFail = TRUE]
        j1 == IF j.kind # "Opts" /\ j.wa /\ j.fail = "none" THEN [j EXCEPT !.step = "WriteAhead"]
              ELSE [j EXCEPT !.step = Done]
    IN
    /\ Live(s) /\ j.step = "Options"
    /\ \E lost \in LostChoices(j1) : Settle(s, j1, g1, lost)
    /\ SetHealth("Options", IF ok THEN "ok" ELSE "bad")
    /\ UNCHANGED <<late, active, page, next>>

\* An /options Job whose read of the settings fails ends with the missing-data line. The
\* previous set stays. The Options failure of the dock is not written.
\* [docs/specs/options.md] SCENARIO: 23
OptionsMissing(s) ==
    LET j == jb[s] IN
    /\ Live(s) /\ j.step = "Options" /\ j.kind = "Opts" /\ "Missing" \in Faults
    /\ LET j1 == [j EXCEPT !.fail = "Missing"]
       IN \E lost \in LostChoices(j1) : Settle(s, [j1 EXCEPT !.step = Done], G[j.g], lost)
    /\ UNCHANGED <<late, health, active, page, next>>

\* The write ahead (a story memory write after the Narration) ends. When it fails on
\* both tries, the Narration stays, the Game is idle and shows no failure line; the
\* Story memory Role is Degraded.
\* [docs/specs/story_memory.md] SCENARIO: 19, 23, 26  [docs/specs/dashboard.md] SCENARIO: 23
WriteAheadDone(s, ok) ==
    LET j == jb[s] IN
    /\ Live(s) /\ j.step = "WriteAhead"
    /\ ok \/ "Memory" \in Faults
    /\ \E lost \in LostChoices(j) : Settle(s, [j EXCEPT !.step = Done], G[j.g], lost)
    /\ SetHealth("Memory", IF ok THEN "ok" ELSE "bad")
    /\ UNCHANGED <<late, active, page, next>>

\* A panic ends a Job at any step with the internal-error line. What the Job saved before stays.
\* A panic at the Write step is the failure kind "Internal" of WriteFails. A panic in the tail
\* writes its line even when a newer Job was accepted meanwhile.
\* [docs/specs/failure_display.md] SCENARIO: 19, 26, 27
Panic(s) ==
    LET j == jb[s] IN
    /\ "Internal" \in Faults
    /\ Live(s) /\ j.step \in {"Quantify", "Event", "Options", "WriteAhead"}
    /\ \E lost \in LostChoices([j EXCEPT !.fail = "Internal"]) :
         Settle(s, [j EXCEPT !.fail = "Internal", !.step = Done], G[j.g], lost)
    /\ UNCHANGED <<late, health, active, page, next>>

\* The answer of a model call of a Job that a Stop, a reset or a delete ended comes late.
\* It changes nothing, and it does not move the health of a Role.
\* [docs/specs/dashboard.md] SCENARIO: 5  [docs/specs/failure_display.md] SCENARIO: 22
\* [docs/specs/rewrite.md] SCENARIO: 29  [docs/specs/reset.md] SCENARIO: 3, 8
LateAnswer(s) ==
    /\ s \in late
    /\ late' = late \ {s}
    /\ UNCHANGED <<G, jb, health, active, page, next>>

(***************************************************************************)
(* Groups of actions that the properties name                              *)
(***************************************************************************)
AnyLate  == \E s \in Stamps : LateAnswer(s)
AnyStep  ==
    \E s \in Stamps :
         \/ WriteOk(s) \/ \E k \in FailKinds : WriteFails(s, k)
         \/ \E f \in BOOLEAN, d \in BOOLEAN : QuantifyOk(s, f, d)
         \/ \E k \in FailKinds : QuantifyFails(s, k)
         \/ EventOk(s) \/ EventFails(s)
         \/ \E ok \in BOOLEAN : OptionsDone(s, ok) \/ OptionsMissing(s)
         \/ \E ok \in BOOLEAN : WriteAheadDone(s, ok)
         \/ Panic(s)
AnyRemoveMsg == \E g \in Games : RemoveLastMessage(g)
\* What clears the failure line of one Game (R35): the accept of a request that starts a Job,
\* the start of a run, a swipe switch, a delete of a Message. Stop, reset and removal of the
\* Game also clear it (StopOn, ResetOn, RemoveOn).
NewWorkOn(g) ==
    \/ \E v \in SendVariants : SendAccept(g, v)
    \/ RetryAccept(g) \/ RetriggerAccept(g)
    \/ DraftAccept(g, FALSE) \/ DraftAccept(g, TRUE)
    \/ UseAccept(g)
    \/ SwipeSwitch(g) \/ RemoveLastMessage(g) \/ StartRun(g)

(***************************************************************************)
(* Next-state relation                                                      *)
(***************************************************************************)
Next ==
    \/ Typing \/ PageLoad \/ StaleRefused \/ Refused \/ Stop \/ StopFails
    \/ SwitchGame \/ ResetGame \/ RemoveGame
    \/ \E g \in Games :
         \/ \E v \in SendVariants : SendAccept(g, v)
         \/ Accept500(g)
         \/ RetryAccept(g) \/ RetriggerAccept(g)
         \/ DraftAccept(g, FALSE) \/ DraftAccept(g, TRUE)
         \/ UseAccept(g) \/ \E k \in FailKinds : UseAcceptFails(g, k)
         \/ SwipeSwitch(g) \/ RemoveLastMessage(g) \/ SaveGameSettings(g)
         \/ StartRun(g) \/ RunNext(g) \/ RunAcceptFails(g) \/ RunRelease(g)
    \/ \E s \in Stamps :
         \/ WriteOk(s) \/ \E k \in FailKinds : WriteFails(s, k)
         \/ \E f \in BOOLEAN, d \in BOOLEAN : QuantifyOk(s, f, d)
         \/ \E k \in FailKinds : QuantifyFails(s, k)
         \/ EventOk(s) \/ EventFails(s)
         \/ \E ok \in BOOLEAN : OptionsDone(s, ok) \/ OptionsMissing(s)
         \/ \E ok \in BOOLEAN : WriteAheadDone(s, ok)
         \/ Panic(s)
         \/ LateAnswer(s)

\* The steps of the model (not the person) happen eventually.
ModelSteps ==
    \/ \E s \in Stamps :
         \/ WriteOk(s) \/ \E k \in FailKinds : WriteFails(s, k)
         \/ \E f \in BOOLEAN, d \in BOOLEAN : QuantifyOk(s, f, d)
         \/ \E k \in FailKinds : QuantifyFails(s, k)
         \/ EventOk(s) \/ EventFails(s)
         \/ \E ok \in BOOLEAN : OptionsDone(s, ok) \/ OptionsMissing(s)
         \/ \E ok \in BOOLEAN : WriteAheadDone(s, ok)
         \/ Panic(s)
         \/ LateAnswer(s)
    \/ \E g \in Games : RunNext(g) \/ RunAcceptFails(g) \/ RunRelease(g)

Spec     == Init /\ [][Next]_vars /\ WF_vars(ModelSteps)

(***************************************************************************)
(* Invariants. Each names its requirement of spec.md and its scenarios.     *)
(***************************************************************************)
TypeOK ==
    /\ active \in Games /\ page \in Games \cup {"stale"}
    /\ \A g \in Games :
         /\ G[g].story \in Seq(MsgKinds) /\ Len(G[g].story) \in 1..MaxMsgs
         /\ G[g].chats \in Seq({"none", "noDraft", "draft", "used"})
         /\ Len(G[g].chats) = Len(G[g].story)      \* a Rewrite chat belongs to a Message
         /\ G[g].swipes \in 1..MaxSwipes
         /\ G[g].failure \in FailKinds \cup {"none"}
         /\ G[g].box \in {"empty", "new", "sent"}
         /\ G[g].dockSet \in 0..MaxJobs
         /\ G[g].dockSet < next                    \* a dock set comes from a Job that was accepted
         /\ G[g].run \in {"off", "on"}
    /\ \A s \in Stamps : jb[s].st \in {"new", "live", "done", "dead"}

\* R3, R24: Send is held by one Job at a time. [docs/specs/actions.md] SCENARIO: 26
OneFrontJob == \A g \in Games : Cardinality(Front(g)) <= 1

\* R22: while a run holds its Game, every Job on that Game is a Job of the run.
\* [docs/specs/autoplay.md] SCENARIO: 13, 19, 28
RunHoldsGame == \A g \in Games : RunOn(g) => \A s \in Jobs(g) : jb[s].run

\* R22, R23b: a Job of a run is live only while the run holds the Game. A stopped run starts no Job.  [docs/specs/autoplay.md] SCENARIO: 28, 29
RunJobsOnlyInRun == \A s \in Stamps : (Live(s) /\ jb[s].run) => RunOn(jb[s].g)

\* R23c, R30: a Game that is gone holds no Job and no run. [docs/specs/autoplay.md] SCENARIO: 18
GoneGameHoldsNothing == \A g \in Games : ~G[g].exists => (Jobs(g) = {} /\ G[g].run = "off")

\* R5a: the story of a Game is never empty, and starts with its opening Narration.
\* [docs/specs/story_log.md] SCENARIO: 9
StoryKeepsOpening == \A g \in Games : G[g].story[1] = "Narr"

\* R32: the status display is Ready only when nothing holds the Game and no failure line shows.
\* [docs/specs/dashboard.md] SCENARIO: 1, 24
ReadyMeansNothingHolds ==
    \A g \in Games : Display(g) = "idle" => (Jobs(g) = {} /\ ~RunOn(g) /\ G[g].failure = "none")

\* R28: the Action box never holds a given-back Action while a Job still carries it.
\* [docs/specs/browser_dashboard.md] SCENARIO: 54, 57
NoDoubleAction ==
    \A g \in Games :
      G[g].box = "sent" => \A s \in Jobs(g) : ~(jb[s].fromBox /\ ~jb[s].saved)

\* R21a: a delete of the last Message deletes its chat, and the Message before it has its own
\* chat back. [docs/specs/rewrite.md] SCENARIO: 33
DeleteGivesEarlierChatBack ==
    [][\A g \in Games : RemoveLastMessage(g) =>
         G'[g].chats = SubSeq(G[g].chats, 1, Len(G[g].chats) - 1)]_vars

\* R12, R24: a Job that ends with a failure line writes nothing ahead.
\* [docs/specs/story_memory.md] SCENARIO: 25
NoWriteAheadAfterFailure == \A s \in Stamps : jb[s].step = "WriteAhead" => jb[s].fail = "none"

\* R21: the use of a Draft on a typed Input starts no Job and leaves the failure line and the dock.
\* [docs/specs/rewrite.md] SCENARIO: 14
UseOnInputStartsNoJob ==
    [][\A g \in Games : (UseAccept(g) /\ Last(g) = "Input") =>
         (jb' = jb /\ next' = next /\ G'[g].failure = G[g].failure
          /\ G'[g].dockSet = G[g].dockSet /\ G'[g].dockFail = G[g].dockFail)]_vars

\* R39: a write ahead that fails keeps the Narration and shows no failure line.
\* [docs/specs/story_memory.md] SCENARIO: 23, 26
FailedWriteAheadShowsNoLine ==
    [][\A s \in Stamps : WriteAheadDone(s, FALSE) =>
         (jb'[s].fail = "none" /\ G'[jb[s].g].failure = G[jb[s].g].failure
          /\ G'[jb[s].g].story = G[jb[s].g].story /\ jb'[s].st = "done")]_vars

\* R5: a stored Narration of a typed Action always comes with its Input in one unit.
\* No step of a Job leaves an Input last: only a delete of the Narration does
\* (the Input then stays as the last Message).
\* [docs/specs/failure_display.md] SCENARIO: 10  [docs/specs/dashboard.md] SCENARIO: 19, 20
InputWithNarration ==
    [][~AnyRemoveMsg =>
         \A g \in Games :
           (G'[g].exists /\ G'[g].story[Len(G'[g].story)] = "Input")
              => (G[g].story[Len(G[g].story)] = "Input" \/ ~G[g].exists)]_vars

\* R19a: the Options of a Job that a newer Narration or set passed never reach the dock.
\* [docs/specs/options.md] SCENARIO: 25, 26
LateOptionsDropped ==
    [][\A g \in Games :
         (G'[g].dockSet # G[g].dockSet /\ G'[g].dockSet # 0)
            => (G'[g].dockSet >= G'[g].narr)]_vars

\* R35: a failure line is cleared only by new work, a Stop, a swipe switch, a delete,
\* the start of a run, a reset, or the removal of the Game.
\* [docs/specs/swipe_switch.md] SCENARIO: 5  [docs/specs/dashboard.md] SCENARIO: 16
FailureClearedOnlyBy ==
    [][\A g \in Games :
         (G[g].failure # "none" /\ G'[g].failure = "none")
            => (NewWorkOn(g) \/ StopOn(g) \/ ResetOn(g) \/ RemoveOn(g))]_vars

\* R27: a Stop leaves the Game idle with no failure line.
\* [docs/specs/dashboard.md] SCENARIO: 4, 16  [docs/specs/autoplay.md] SCENARIO: 8, 9
StopLeavesIdle ==
    [][Stop =>
         \A g \in Games : (g = active) => (Jobs(g)' = {} /\ ~RunOn(g)' /\ G'[g].failure = "none")]_vars

\* R19, R35: a Stop makes the dock show the previous set again: it clears the Options failure.
\* [docs/specs/options.md] SCENARIO: 3, 6
StopClearsOptionsFailure ==
    [][\A g \in Games : StopOn(g) => ~G'[g].dockFail]_vars

\* R28: a Stop that ends a Job before its text save gives the Action back, unless the person
\* typed other text meanwhile.
\* [docs/specs/browser_dashboard.md] SCENARIO: 55, 57, 61
StopGivesActionBack ==
    [][Stop =>
         \A g \in Games : (g = active) =>
            (((G[g].box = "empty" /\ \E s \in Jobs(g) : jb[s].fromBox /\ ~jb[s].saved)
               => G'[g].box = "sent")
            /\ (G[g].box = "new" => G'[g].box = "new"))]_vars

\* R8, R28: a Job that fails before its text save gives its Action back, unless the person
\* typed other text meanwhile.
\* [docs/specs/browser_dashboard.md] SCENARIO: 54, 55, 58
FailedJobGivesActionBack ==
    [][\A s \in Stamps :
         (jb[s].st = "live" /\ jb'[s].st = "done" /\ jb'[s].fail # "none"
            /\ jb[s].fromBox /\ ~jb[s].saved)
           => (G'[jb[s].g].box = (IF G[jb[s].g].box = "empty" THEN "sent" ELSE G[jb[s].g].box))]_vars

\* R35, R40: a panic, in the tail of a Job too, keeps the saved text and writes the
\* internal-error line. The newer Job's end does not clear it (FailureClearedOnlyBy).
\* [docs/specs/failure_display.md] SCENARIO: 19, 26, 27
PanicKeepsTextWritesLine ==
    [][\A s \in Stamps : Panic(s) =>
         (G'[jb[s].g].story = G[jb[s].g].story
          /\ (G'[jb[s].g].failure = "Internal" \/ "LineLost" \in Faults))]_vars

\* R16, R21: the Retry of the opening Narration and the use of a Draft on it are analysed:
\* the Quantifier reads the new Swipe, so a Trigger can fire.
\* [docs/specs/swipe_new.md] SCENARIO: 31  [docs/specs/rewrite.md] SCENARIO: 45
OpeningIsAnalysed ==
    [][\A g \in Games :
         /\ (Len(G[g].story) = 1 /\ (RetryAccept(g) \/ UseAccept(g)))
               => (jb'[next].fire /\ jb'[next].tgt = "Narr")
         /\ \A s \in Stamps :
              (jb[s].kind = "Retry" /\ Len(G[g].story) = 1 /\ jb[s].g = g /\ WriteOk(s))
                 => jb'[s].step = "Quantify"]_vars

\* R28: an /options Job whose Options call fails shows the Options failure and gives its Action
\* back, unless the person typed other text meanwhile.
\* [docs/specs/browser_dashboard.md] SCENARIO: 72
OptionsCallFailureGivesActionBack ==
    [][\A s \in Stamps :
         (OptionsDone(s, FALSE) /\ jb[s].kind = "Opts" /\ G[jb[s].g].box = "empty")
            => (G'[jb[s].g].box = "sent" /\ G'[jb[s].g].dockFail)]_vars

\* R29: a late answer of a stopped Job changes nothing and does not move a Role's health.
\* A design rule: the model builds it in, so TLC cannot find a violation.
\* [docs/specs/dashboard.md] SCENARIO: 5  [docs/specs/failure_display.md] SCENARIO: 22
LateAnswerChangesNothing ==
    [][AnyLate => (G' = G /\ health' = health /\ jb' = jb)]_vars

\* R25, R31: a refusal and a stale-header request write nothing.
\* A design rule: the model builds it in, so TLC cannot find a violation.
\* [docs/specs/screen.md] SCENARIO: 3, 4
RefusalWritesNothing ==
    [][(Refused \/ StaleRefused) => (G' = G /\ jb' = jb /\ next' = next)]_vars

\* R30: a Job writes to its own Game only.
\* [docs/specs/games.md] SCENARIO: 14  [docs/specs/autoplay.md] SCENARIO: 16
JobWritesOwnGameOnly ==
    [][AnyStep =>
         \E g \in Games : \A h \in Games : h # g => G'[h] = G[h]]_vars

(***************************************************************************)
(* Reachability checks. Each is an invariant that must FAIL: TLC finds a   *)
(* trace to the state that it names. This shows the model is not empty.    *)
(* Run them with the configs of reach/ (see README.md).                    *)
(***************************************************************************)
\* Each target names the scenario that makes its state worth reaching.
\* two Jobs of one Game, one in its tail [docs/specs/dashboard.md] SCENARIO: 23, 25
NR_TwoJobsLive    == \A g \in Games : Cardinality(Jobs(g)) < 2
\* a failure line while a tail runs [docs/specs/options.md] SCENARIO: 27
NR_FailureWhileTail == \A g \in Games : ~(G[g].failure = "Contradiction" /\ TailJobs(g) # {})
\* an Action given back [docs/specs/browser_dashboard.md] SCENARIO: 54, 57
NR_ActionGivenBack == \A g \in Games : G[g].box # "sent"
\* a late answer still to come [docs/specs/dashboard.md] SCENARIO: 5
NR_LateAnswerPending == late = {}
\* a run plays 2 Cycles [docs/specs/autoplay.md] SCENARIO: 1
NR_RunCompletes   == \A g \in Games : G[g].cycles < 2
\* a failure ends a run [docs/specs/autoplay.md] SCENARIO: 4
NR_RunEndsOnFailure == \A g \in Games : ~(G[g].run = "off" /\ G[g].cycles = 1 /\ G[g].failure = "Call")
\* a used Draft [docs/specs/rewrite.md] SCENARIO: 10
NR_DraftUsed      == \A g \in Games : \A i \in 1 .. Len(G[g].chats) : G[g].chats[i] # "used"
\* an event Narration [docs/specs/actions.md] SCENARIO: 3
NR_EventMessage   == \A g \in Games : ~("Event" \in {G[g].story[i] : i \in 1..Len(G[g].story)})
\* a Retry [docs/specs/swipe_new.md] SCENARIO: 1
NR_SecondSwipe    == \A g \in Games : G[g].swipes < 2
\* an offered set [docs/specs/options.md] SCENARIO: 8
NR_OptionsOffered == \A g \in Games : G[g].dockSet = 0
\* an Options failure [docs/specs/options.md] SCENARIO: 15
NR_OptionsFailed  == \A g \in Games : ~G[g].dockFail
\* a stale page [docs/specs/screen.md] SCENARIO: 4
NR_StaleRefused   == ~(\E g \in Games : page # active)
\* a page made stale by its own reset [docs/specs/browser_dashboard.md] SCENARIO: 31
NR_StaleAfterReset == page # "stale"
\* a removed Game [docs/specs/games.md] SCENARIO: 20
NR_GameGone       == \A g \in Games : G[g].exists
\* a late set that the dock drops [docs/specs/options.md] SCENARIO: 25
NR_LateSetDropped ==
    [][\A s \in Stamps : ~(OptionsDone(s, TRUE) /\ jb[s].kind # "Opts"
                            /\ (G[jb[s].g].narr > s \/ G[jb[s].g].dockSet > s))]_vars
\* a failure line that cannot be saved [docs/specs/failure_display.md] SCENARIO: 18
NR_LineLost       == \A s \in Stamps : ~(jb[s].st = "done" /\ jb[s].fail # "none" /\ \A g \in Games : G[g].failure = "none")
\* the Quantifier reads an event Narration [docs/specs/actions.md] SCENARIO: 5
NR_EventQuantified == \A s \in Stamps : ~(Live(s) /\ jb[s].ev /\ jb[s].step = "Quantify" /\ jb[s].kind = "Act")
\* the Options Step after a failure [docs/specs/options.md] SCENARIO: 17, 18
NR_OptionsAfterFailure == \A s \in Stamps : ~(Live(s) /\ jb[s].step = "Options" /\ jb[s].fail # "none")
\* an /options Job ends with the missing-data line [docs/specs/options.md] SCENARIO: 23
NR_OptionsMissing == \A s \in Stamps : ~(jb[s].kind = "Opts" /\ jb[s].fail = "Missing")
\* an Impersonate Job writes ahead [docs/specs/story_memory.md] SCENARIO: 24
NR_ImpersonateWritesAhead == \A s \in Stamps : ~(Live(s) /\ jb[s].kind = "Imp" /\ jb[s].step = "WriteAhead")
\* the use of a Draft writes ahead [docs/specs/story_memory.md] SCENARIO: 31
NR_UseWritesAhead == \A s \in Stamps : ~(Live(s) /\ jb[s].kind = "Use" /\ jb[s].step = "WriteAhead")
\* a failed write ahead [docs/specs/story_memory.md] SCENARIO: 23
NR_StoryMemoryDegraded == health["Memory"] = "ok"
\* a delete that gives an earlier Message its chat back [docs/specs/rewrite.md] SCENARIO: 33
NR_EarlierChatBack ==
    [][\A g \in Games : ~(RemoveLastMessage(g)
         /\ \E i \in 1 .. (Len(G[g].chats) - 1) : G[g].chats[i] # "none")]_vars
\* a use of a Draft on a typed Input [docs/specs/rewrite.md] SCENARIO: 14
NR_UseOnInput == [][\A g \in Games : ~(UseAccept(g) /\ Last(g) = "Input")]_vars

\* the Retry of the opening Narration fires a Trigger [docs/specs/swipe_new.md] SCENARIO: 31
NR_OpeningRetryFires ==
    [][\A s \in Stamps : ~(jb[s].kind = "Retry" /\ jb[s].tgt = "Narr" /\ Len(G[jb[s].g].story) = 1
                            /\ \E d \in BOOLEAN : QuantifyOk(s, TRUE, d))]_vars
\* the use of a Draft on the opening Narration fires a Trigger [docs/specs/rewrite.md] SCENARIO: 45
NR_OpeningUseFires ==
    [][\A s \in Stamps : ~(jb[s].kind = "Use" /\ Len(G[jb[s].g].story) = 1
                            /\ \E d \in BOOLEAN : QuantifyOk(s, TRUE, d))]_vars
\* an /options Job whose Options call fails gives its Action back [docs/specs/browser_dashboard.md] SCENARIO: 72
NR_OptionsCallActionBack ==
    [][\A s \in Stamps : ~(OptionsDone(s, FALSE) /\ jb[s].kind = "Opts" /\ G'[jb[s].g].box = "sent")]_vars
\* a panic in the tail of a Job after a newer Job of its Game was accepted
\* [docs/specs/failure_display.md] SCENARIO: 26
NR_TailPanicAfterAccept ==
    [][\A s \in Stamps : ~(Panic(s) /\ jb[s].step \in {"Options", "WriteAhead"}
                            /\ \E t \in Stamps : t > s /\ Live(t) /\ jb[t].g = jb[s].g)]_vars
\* a panic after the text save [docs/specs/failure_display.md] SCENARIO: 27
NR_PanicAfterSave == [][\A s \in Stamps : ~(Panic(s) /\ jb[s].saved)]_vars

(***************************************************************************)
(* Temporal properties                                                      *)
(***************************************************************************)
\* R2: a Job always ends: the Game is then idle or shows a failure line.
\* [docs/specs/actions.md] SCENARIO: 25  [docs/specs/dashboard.md] SCENARIO: 4
JobsEnd == \A s \in Stamps : Live(s) ~> ~Live(s)

\* R23: a run ends. The bounds MaxJobs and MaxMsgs can stop the model before the run ends;
\* runlive.cfg sets them so that only MaxJobs can.
RunEnds == \A g \in Games : RunOn(g) ~> (~RunOn(g) \/ next > MaxJobs \/ Len(G[g].story) + 3 > MaxMsgs)



====
```

# Part 3: the Go interface package

```go
// file: internal/application/observe/observe.go
// Package observe is how code reports its steps to a trace. A step is a name and a map of
// fields, both in the words of the spec that a model checks. The engine runs with Nop. A test
// passes an Observer that writes a log (`internal/testkit/tracelog`), and TLC checks that the
// model allows the run in the log (`scripts/tlc_check.sh`).
package observe

// Fields are the values that a step reports, by the names that the model uses.
type Fields map[string]any

// Observer is told of each step. The caller reports a step while it still holds the lock that
// orders the steps, so the order of the reports is the order of the run.
type Observer interface {
	Step(name string, fields Fields)
}

// Nop is the Observer of the running engine: it reports nothing.
type Nop struct{}

// Step does nothing.
func (Nop) Step(string, Fields) {}
```

```go
// file: internal/application/jobspec/doc.go
// Package jobspec is the fixed interface of the Job and the busy state.
//
// A design is a package with `func New(Deps) Engine` (see Constructor). It meets the
// requirements R1 to R43 of the spec of the Job, the busy state and the failure line. This package
// holds interfaces, plain data, constants and nothing else: the only methods are the two
// Error methods of ReadError and CallError.
//
// # What a design decides
//
// How a Job runs, what holds a Game, how Send frees early, how a stopped Job is told from a
// live one, and how the revision moves (R41 to R43). Everything that this package fixes is on
// the outside: what a person can ask (Engine), what the engine may use (Store, Model, Clock) and
// what it reports so that a model checker can follow it (Observer, in observer.go).
//
// # The ports
//
// Store keeps the Games. One Update is one atomic commit of one Game: a design makes one Update
// for the change of Game state that one model action makes, so the writes that the spec says
// happen in one step stand together (R5). Model makes one call for each Role. Clock gives the
// time. Observer reports each model action for trace validation.
//
// # Words
//
// A Game, a Message, an Action, a Swipe, a Draft, a Job, a Step, a run, the busy state, the dock,
// the pending row and the failure line mean what the spec says. A "run" is an Autoplay run.
//
// # Concurrency
//
// Every method of Engine is safe for concurrent use. A Store and a Model are safe for concurrent
// use too. A request returns when it is accepted or refused: the work of an accepted Job goes on
// in the background. A Job uses its own context, not the context of the request (the request
// ends with its answer, R2, R30).
package jobspec
```

```go
// file: internal/application/jobspec/engine.go
package jobspec

import "context"

// GameID names a Game. The Store makes it. A reset makes a new Game and so a new GameID (R30).
type GameID string

// MessageID names a Message of a story.
type MessageID string

// DraftID names a Draft of a Rewrite chat.
type DraftID string

// RoomID names a Room of a World.
type RoomID string

// Revision is the one number that rises on each change that the screen can show (R41).
type Revision uint64

// RefKind says how a request names its Game.
type RefKind int

const (
	// NamesGame: the request carries the Game that its page shows. The request is refused when
	// that Game is not the active Game (R31).
	NamesGame RefKind = iota
	// NamesNoGame: the request carries a header that names no Game. It is refused like a stale
	// page (R31). The page sends it after its own reset or create.
	NamesNoGame
	// NamesNothing: the request carries no Game name and acts on the active Game (R31a).
	NamesNothing
)

// GameRef is the Game that a Game-bound request names (R31, R31a, R31b).
type GameRef struct {
	Kind RefKind
	// Game is the Game of the page, for NamesGame.
	Game GameID
}

// ActionKind is what the player sent (R1). The five kinds are the five requests of an Action.
type ActionKind string

const (
	// Typed is free text. It saves an Input with its Narration (R5).
	Typed ActionKind = "typed"
	// Continue is an empty Action: it adds a Narration and no Input (R5).
	Continue ActionKind = "cont"
	// Guide is a `/guide` Action. A blank one is refused with 400 (R6).
	Guide ActionKind = "guide"
	// Impersonate is an `/impersonate` Action: the narrator writes the Input (R13).
	Impersonate ActionKind = "imp"
	// Options is an `/options` Action: it replaces the offered set (R18).
	Options ActionKind = "opts"
)

// Action is what the player submits. Text is empty for a Continue.
type Action struct {
	Kind ActionKind
	Text string
}

// Settings are the Game settings that a Save writes (R26).
type Settings struct {
	Name string
	// OptionsAfterNarration is the toggle "Generate options after each narration" (R4, R19).
	OptionsAfterNarration bool
}

// Request names a request for a refusal (R25, R26). The Observer reports it in a Refused step.
type Request string

// The requests. Each acts on the Game that its GameRef names.
const (
	RequestAction           Request = "Action" // an Action of any ActionKind
	RequestRetry            Request = "Retry"
	RequestRetrigger        Request = "Retrigger"
	RequestRewrite          Request = "Rewrite"
	RequestAnotherDraft     Request = "AnotherDraft"
	RequestDraftShow        Request = "DraftShow"
	RequestDraftUse         Request = "DraftUse"
	RequestEdit             Request = "Edit"
	RequestDelete           Request = "Delete" // a delete of a Message
	RequestSwipeSwitch      Request = "SwipeSwitch"
	RequestChangeRoom       Request = "ChangeRoom"
	RequestSaveGameSettings Request = "SaveGameSettings"
	RequestStartAutoplay    Request = "StartAutoplay"
	RequestStop             Request = "Stop"
	RequestReset            Request = "Reset"
)

// Reason is the cause of a refusal. The status code and the lines follow from it.
type Reason string

const (
	// ReasonBusy: 409, the busy refusal of R25. Two lines: BusyLead, the words of the request
	// and ".", then BusyWait.
	ReasonBusy Reason = "busy"
	// ReasonLastChanged: 409, the request names a Message that is not the last (R25a).
	ReasonLastChanged Reason = "last-changed"
	// ReasonStaleGame: 409, the request names a Game that is not the active Game (R31).
	ReasonStaleGame Reason = "stale-game"
	// ReasonNoGame: 400 with the body NoActiveGame (R31b).
	ReasonNoGame Reason = "no-game"
	// ReasonNoMessage: 400, the request names no Message (R25a).
	ReasonNoMessage Reason = "no-message"
	// ReasonInvalid: 400, any other check that fails (R5a, R6, R17, R18, R20b, R23, R26).
	ReasonInvalid Reason = "invalid"
	// ReasonFailed: 500, the request failed with its failure line (R27a, R37).
	ReasonFailed Reason = "failed"
)

// Refusal is a request that did not start. It writes nothing of the story. Lines is the body,
// first line first (R25: two lines for a 409).
type Refusal struct {
	Status int
	Reason Reason
	Lines  []string
}

// Reply is the answer of a request. Refusal is nil when the request is accepted. The revision is
// that of the engine after the write of the request, or the current one for a refusal, which does
// not move it (R42, R43).
type Reply struct {
	Revision Revision
	Refusal  *Refusal
}

// The fixed words of the refusals. A design builds a line from these and the words of the
// request. For a request that the table of R25 does not list (Retrigger, StartAutoplay, Delete,
// SwipeSwitch) the words are the design's: one sentence "the <thing> was not <done>".
const (
	WordsAction        = "the Action was not sent"
	WordsRetry         = "the Retry was not started"
	WordsDraftStart    = "the Draft was not started" // a Rewrite request, Another Draft
	WordsDraftShow     = "the Draft was not shown"
	WordsDraftUse      = "the Draft was not used"
	WordsEdit          = "the edit was not saved"
	WordsSaveSettings  = "the Game settings were not saved"
	WordsChangeRoom    = "the Room was not changed"
	WordsReset         = "the Game was not reset"
	StopNotDone        = "The Generation was not stopped." // first line of the 500 of R27a
	BusyLead           = "The Game is busy, so "           // then the words, then "."
	BusyWait           = "Still thinking..."               // second line of a busy refusal
	LastChangedLead    = "The last Message changed, so "   // then the words, then "."
	LastChangedWhy     = "The page showed a Message that is no longer the last one."
	NoMessageTail      = ": The request names no Message." // after the words of the request
	StaleLead          = "The active Game changed, so "    // then the words, then "."
	StaleWhy           = "The request named a Game that is no longer active."
	NoActiveGame       = "No active game"
	DraftRequestEmpty  = "The Draft was not started: The request is empty."
	DraftNoRequest     = "The Draft was not started: The chat has no request yet."
	DraftNotShown      = "The Draft was not shown: Draft not found."
	DraftNotUsed       = "The Draft was not used: Draft not found."
	DraftOldRequest    = "The Draft was not shown: Only a Draft of the last request can be shown."
	DraftAlreadySwipe  = "The Draft was not used: The Draft is already a Swipe of the Message."
	DeleteActiveLead   = `The Game "` // then the Display name, then DeleteActiveTail
	DeleteActiveTail   = `" was not deleted: Cannot delete the active game.`
	DefaultAutoplayRun = 10 // the Budget when `cycles` is missing (R23)
)

// Engine is what a person does and sees. A design implements it. Each method that returns a Reply
// is one request. Where a method says "reports", the Observer step is named in observer.go.
//
// The order of the checks is the one of R25: the form first; a request that names no Message (or
// no Draft) answers 400; the Budget of a run is checked before the busy check; the Game settings
// check the Display name first; then the Game of the request (R31), the busy state (R25, R26), the
// last Message (R25a), and last the checks that the request has of its own.
type Engine interface {
	// Send sends an Action (R1, R3, R5, R6, R13, R18, R24, R26). A refusal reports Refused or
	// StaleRefused. An accept reports SendAccept, or Accept500 when a record cannot be read (R37).
	// It is accepted while a tail runs, and refused while a Job holds Send or a run holds the Game.
	Send(ctx context.Context, game GameRef, action Action) Reply
	// Retry redoes the last Message as a new Swipe (R14, R15, R16). It reports RetryAccept.
	Retry(ctx context.Context, game GameRef, last MessageID) Reply
	// Retrigger writes the event Narration of the last Narration again (R17). It reports
	// RetriggerAccept.
	Retrigger(ctx context.Context, game GameRef, last MessageID) Reply
	// Rewrite starts a Draft Job with a request of the player (R1, R20, R20b). It reports
	// DraftAccept with again false.
	Rewrite(ctx context.Context, game GameRef, last MessageID, request string) Reply
	// AnotherDraft starts a Draft Job for the last request of the chat (R20, R20b). It reports
	// DraftAccept with again true.
	AnotherDraft(ctx context.Context, game GameRef, last MessageID) Reply
	// DraftShow shows a Draft of the last request (R20b). Accepted when idle; it changes nothing the
	// model holds, so it reports nothing. A refusal reports as any other.
	DraftShow(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// DraftUse makes the Draft a Swipe at once and, except on a typed Input, starts a Job (R21).
	// It reports UseAccept, or UseAcceptFails when it fails before its save.
	DraftUse(ctx context.Context, game GameRef, last MessageID, draft DraftID) Reply
	// Edit saves new text of a Message (R26). Not a model action: it reports nothing when accepted.
	Edit(ctx context.Context, game GameRef, message MessageID, text string) Reply
	// Delete deletes the last Message, with its Rewrite chat (R5a, R19, R21a, R35). It reports
	// RemoveLastMessage.
	Delete(ctx context.Context, game GameRef, last MessageID) Reply
	// SwitchSwipe makes another Swipe of the last Message the active one (R19, R35). It reports
	// SwipeSwitch.
	SwitchSwipe(ctx context.Context, game GameRef, last MessageID, swipe int) Reply
	// ChangeRoom moves the Message to a Room (R25). Not a model action: it reports nothing when
	// accepted.
	ChangeRoom(ctx context.Context, game GameRef, last MessageID, room RoomID) Reply
	// SaveGameSettings saves the Game settings (R26). Accepted while a tail runs. It reports
	// SaveGameSettings.
	SaveGameSettings(ctx context.Context, game GameRef, settings Settings) Reply
	// StartAutoplay starts a run of cycles Cycles; nil means DefaultAutoplayRun. A Budget outside
	// 1 to 100 answers 400 before the busy check (R23). It reports StartRun.
	StartAutoplay(ctx context.Context, game GameRef, cycles *int) Reply
	// Stop ends every Job and the run of the active Game at once (R27, R27a, R29). It reports Stop,
	// or StopFails when it cannot read the dock. It is never refused as busy.
	Stop(ctx context.Context, game GameRef) Reply
	// Reset makes a new Game of the Game (R21a, R29, R30). The new Game is the active Game. It
	// reports ResetGame.
	Reset(ctx context.Context, game GameRef) Reply
	// SwitchGame makes another stored Game the active Game. A Job goes on (R23c, R30). It reports
	// SwitchGame.
	SwitchGame(ctx context.Context, game GameID) Reply
	// CreateGame makes a new Game the active Game. The model holds no create, so it reports
	// nothing (a trace test does not use it).
	CreateGame(ctx context.Context) Reply
	// RemoveGame deletes a stored Game that is not active; a Job or run of it ends (R23c, R26,
	// R30). It reports RemoveGame.
	RemoveGame(ctx context.Context, game GameID) Reply

	// Status is the status display of the Game (R7, R32, R36). With no active Game it is Ready.
	Status(ctx context.Context, game GameID) Status
	// Failure is the failure line of the Game, false when it has none (R34). It is stored even
	// while the status display still shows a Step (R36).
	Failure(ctx context.Context, game GameID) (FailureLine, bool)
	// Dock is the dock of the Game (R19, R33a).
	Dock(ctx context.Context, game GameID) Dock
	// Pending is the typed Input of the pending row, false when there is none (R5).
	Pending(ctx context.Context, game GameID) (string, bool)
	// TakeGivenBack gives once the Action that the last Job of the Game did not save (R8, R28).
	// The page puts it in the Action box when the box is empty and drops it otherwise. A
	// Continue and the Action of a run are never given back.
	TakeGivenBack(ctx context.Context, game GameID) (Action, bool)
	// Health is the health of each Role, for every Game (R39).
	Health(ctx context.Context) map[Role]Health
	// Revision is the current revision (R41).
	Revision() Revision
	// Active is the active Game, false when there is none.
	Active(ctx context.Context) (GameID, bool)
	// Close ends the background work of the engine, for a shutdown or the end of a test. It is
	// not a model action: it reports nothing and writes nothing.
	Close()
}

// StatusState is the state of the status display. The four words are exact (R7).
type StatusState string

// The states of the status display.
const (
	StatusIdle     StatusState = "idle"
	StatusThinking StatusState = "thinking"
	StatusAutoplay StatusState = "autoplay"
	StatusFailed   StatusState = "failed"
)

// The labels of R7. An Autoplay label is AutoplayLead, then the Step label when a Job runs.
const (
	LabelReady         = "Ready"
	LabelNarration     = "Generating narration…"
	LabelImpersonate   = "Writing an Impersonate Input…"
	LabelQuantifier    = "Quantifying…"
	LabelEvent         = "Generating event…"
	LabelOptions       = "Generating options…"
	LabelDraft         = "Writing a Draft…"
	LabelMemory        = "Writing the story memory…"
	AutoplayLeadFormat = "Autoplay: cycle %d/%d" // the Cycle in progress from 1, the Budget
)

// Status is what the status display and the controls show (R7, R24, R32, R32a, R33).
type Status struct {
	State StatusState
	// Label is the Step label, the Autoplay progress, the failure line or LabelReady.
	Label string
	// Step is the Step of the Job that holds the Game, empty when none runs.
	Step Step
	// Busy is true while a Job or a run holds the Game, also during a tail and between two Jobs
	// of a run (R32a).
	Busy bool
	// SendHeld is true from the accept of a Job until it frees Send, and during a run (R24).
	SendHeld bool
}

// Dock is the dock of a Game (R19). Offered is empty when no set is offered. Failure is the
// Options failure shown in place of the strip. Disabled is true while a Job or a run holds the
// Game (R19, R33a).
type Dock struct {
	Offered  []string
	Failure  *FailureLine
	Disabled bool
}
```

```go
// file: internal/application/jobspec/observer.go
package jobspec

// The Observer is the hook of trace validation. A design reports to the `observe.Observer` of
// its Deps each model action that becomes visible, in the name of the action of the model
// (models/d1/JobBusy.tla) and with the parameters below. TLC then checks that the model allows
// the run in the log (models/d1/Trace.tla).
//
// # Rules of reporting
//
//   - One step for each model action, in the order of the run. A request that the model has no
//     action for (an accepted edit, a show of a Draft, a Room change, a create of a Game) reports
//     nothing. A trace test does not make it.
//   - A step is reported while the design holds the lock of its Game, at the moment its change
//     becomes visible to the queries of Engine: after the Store committed the write of the step,
//     and before the lock is let go. A step that reads or moves the active Game (every request
//     with a GameRef, SwitchGame, ResetGame, RemoveGame) is also reported under the lock that
//     orders the active Game. So the order of the lines is the order of the run.
//   - A step that changes nothing but is a model action (Refused, StaleRefused, StopFails,
//     LateAnswer) is reported too.
//   - A Game is named by its GameID, a Job by a JobID. The design makes a JobID for each
//     accepted Job; it is any string that no other Job of the same Engine has. The model numbers
//     the Jobs itself by the order of the accepts in the log.
//   - A value is a JSON string, boolean or number. A parameter that this file lists is always
//     present, except where it says "when".
//
// # The harness lines
//
// The harness of the judge reports three steps of the page, not the engine: Start (the first
// line, with two Games), Typing and PageLoad. A page names the Game that it last loaded, and no
// Game (NamesNoGame) after its own reset. The harness writes Typing before a typed, `/guide`,
// `/impersonate` or `/options` Action, and writes none before a Continue.

// The names of the steps. Each is a model action of JobBusy.tla.
const (
	// ActStart (harness): games, a list of two GameIDs; active, one of them; toggles, a list of
	// two booleans, the OptionsAfterNarration of each Game.
	ActStart = "Start"
	// ActTyping (harness): game. The player typed text in the Action box of the page.
	ActTyping = "Typing"
	// ActPageLoad (harness): none. The page loads the active Game.
	ActPageLoad = "PageLoad"

	// ActStaleRefused: game, the Game that the request named, empty for a header with no Game.
	// A request was refused with 409 "The active Game changed" (R31).
	ActStaleRefused = "StaleRefused"
	// ActRefused: game, request (a Request). A request was refused as busy with 409 (R25). A
	// RequestAction or RequestSaveGameSettings is refused only while Send is held (R26), any other
	// request while the Game is busy. A refusal of another kind (400, R25a) writes nothing and is
	// not a model action: it reports nothing.
	ActRefused = "Refused"
	// ActSendAccept: game, kind (an ActionKind), job, writeAhead. An Action started a Job (R1,
	// R3). writeAhead says that the Job runs a write ahead after its Steps when it ends with no
	// failure line (R4, R12). A Continue is a Job with no Input (R5).
	ActSendAccept = "SendAccept"
	// ActAccept500: game. An accept failed because a record could not be read: no Job, the
	// failure line is the missing-data line, the box keeps its text (R37, last paragraph).
	ActAccept500 = "Accept500"
	// ActRetryAccept: game, job, writeAhead (R14). A Retry of the last Message started a Job.
	ActRetryAccept = "RetryAccept"
	// ActRetriggerAccept: game, job, writeAhead (R17).
	ActRetriggerAccept = "RetriggerAccept"
	// ActDraftAccept: game, job, again. A Rewrite request (again false) or Another Draft (again
	// true) started a Draft Job (R20). Its Steps are Write only.
	ActDraftAccept = "DraftAccept"
	// ActUseAccept: game, and when the last Message is not a typed Input: job, writeAhead. The use
	// of a Draft made a Swipe at once (R21). On a typed Input it starts no Job (no job, no
	// writeAhead) and leaves the failure line.
	ActUseAccept = "UseAccept"
	// ActUseAcceptFails: game, kind, one of FailRoom, FailMissing or FailInternal. The use of a
	// Draft failed before its save: no Swipe, the Draft unused, a failure line (R21).
	ActUseAcceptFails = "UseAcceptFails"
	// ActSwipeSwitch: game, offersRetrigger. A swipe switch (R19, R35). offersRetrigger is true
	// when the story log offers Retrigger on the Message after the switch (HasEvent).
	ActSwipeSwitch = "SwipeSwitch"
	// ActRemoveLastMessage: game, offersRetrigger, as for ActSwipeSwitch, for the Message that
	// is last after the delete (R5a, R21a, R35).
	ActRemoveLastMessage = "RemoveLastMessage"
	// ActSaveGameSettings: game, toggle, the OptionsAfterNarration that was saved (R26).
	ActSaveGameSettings = "SaveGameSettings"
	// ActStartRun: game, budget (R23). The Game is held by a run from now.
	ActStartRun = "StartRun"
	// ActStop: game, the active Game (R27). Every Job and the run of the Game end at once.
	// A Job that a Stop ended reports ActLateAnswer once when its model call returns.
	ActStop = "Stop"
	// ActStopFails: game. A Stop that could not read the dock answered 500 (R27a).
	ActStopFails = "StopFails"
	// ActSwitchGame: game, the Game that became the active Game (R23c).
	ActSwitchGame = "SwitchGame"
	// ActResetGame: game, the Game that was reset; into, the GameID of the new Game, which is the
	// active Game (R29, R30). The Jobs and the run of the old Game end, as for a Stop.
	ActResetGame = "ResetGame"
	// ActRemoveGame: game, the Game that was deleted (R30). Its Jobs and its run end.
	ActRemoveGame = "RemoveGame"

	// ActWriteOk: job. The Write Step answered and its text is saved: the Input and the
	// Narration of a typed Action, the Narration of a Continue, the Input of an Impersonate
	// Job, the new Swipe of a Retry, or the Draft of a Draft Job (the Job then ends) (R4, R5).
	ActWriteOk = "WriteOk"
	// ActWriteFails: job, kind, lineSaved. The Write Step failed, or the engine panicked in it,
	// with kind one of FailCall, FailEmpty, FailRoom, FailSave, FailMissing or FailInternal
	// (R8, R40). Nothing of the Job is stored. The Job ends.
	ActWriteFails = "WriteFails"
	// ActQuantifyOk: job, fires, degraded. The Quantifier Step saved its reading. fires: a
	// Trigger fired and the Step Event follows. degraded: the Quantifier failed or was unusable
	// and the prior set stays (R10).
	ActQuantifyOk = "QuantifyOk"
	// ActQuantifyFails: job, kind, lineSaved. The state update contradicts the World
	// (FailContradiction) or a read fails (FailMissing) after the text save (R9). The text stays.
	// The tail still runs.
	ActQuantifyFails = "QuantifyFails"
	// ActEventOk: job. The event Narration is saved as a new Message, or as a new Swipe when a
	// Retry redoes an event Narration (R4, R14, R17).
	ActEventOk = "EventOk"
	// ActEventFails: job, lineSaved. The event call or its save failed: the Narration stays, no
	// Message is added (R11).
	ActEventFails = "EventFails"
	// ActOptionsDone: job, ok, lineSaved. The Options Step ended. ok is false for a failure or
	// a missing Options Agent. It is reported when the call ends, also when the dock drops the
	// answer as late (R19a).
	ActOptionsDone = "OptionsDone"
	// ActOptionsMissing: job, lineSaved. An `/options` Job could not read the settings (R18).
	ActOptionsMissing = "OptionsMissing"
	// ActWriteAheadDone: job, ok, lineSaved. The write ahead ended; ok is false when the story
	// memory writer failed on both tries (R39). It writes no failure line.
	ActWriteAheadDone = "WriteAheadDone"
	// ActPanic: job, lineSaved. The engine panicked in the Step Quantify, Event, Options or
	// WriteAhead (R40). A panic in the Step Write is ActWriteFails with FailInternal.
	ActPanic = "Panic"
	// ActLateAnswer: job. A Job that a Stop, a reset or a delete ended is done with the model:
	// its answer came late, or its call was cancelled. It changed nothing (R29). Reported once
	// for each ended Job.
	ActLateAnswer = "LateAnswer"

	// ActRunNext: game, job, writeAhead. The run accepted its next Job: a Continue, the first
	// offered Option as an Action, or an Impersonate (R23).
	ActRunNext = "RunNext"
	// ActRunAcceptFails: game. The accept of the run could not read a record: the run ends with
	// the missing-data line (R23a).
	ActRunAcceptFails = "RunAcceptFails"
	// ActRunRelease: game. The Budget is spent and the run let go of the Game (R23).
	ActRunRelease = "RunRelease"
)

// The keys of the fields of a step.
const (
	FieldGame            = "game"
	FieldJob             = "job"
	FieldKind            = "kind"
	FieldRequest         = "request"
	FieldWriteAhead      = "writeAhead"
	FieldAgain           = "again"
	FieldFires           = "fires"
	FieldDegraded        = "degraded"
	FieldOK              = "ok"
	FieldOffersRetrigger = "offersRetrigger"
	FieldToggle          = "toggle"
	FieldBudget          = "budget"
	FieldInto            = "into"
	// FieldLineSaved is false when the step ended a Job with a failure and the failure line
	// could not be saved (R38). It is true, or missing, otherwise.
	FieldLineSaved = "lineSaved"
	// The fields of the harness line ActStart.
	FieldGames   = "games"
	FieldActive  = "active"
	FieldToggles = "toggles"
)
```

```go
// file: internal/application/jobspec/ports.go
package jobspec

import (
	"context"
	"errors"
	"time"

	"github.com/notsonormal/chronicler-engine-go/internal/application/observe"
)

// Constructor makes an Engine from its ports. Each design exports `func New(Deps) Engine`, so
// the judge harness builds any design the same way. A nil Observer means observe.Nop. A design
// reads the active Game from the Store.
type Constructor func(Deps) Engine

// Deps are the ports of an Engine.
type Deps struct {
	Store    Store
	Model    Model
	Clock    Clock
	Observer observe.Observer
}

// Role is a kind of model call with its own health (R39).
type Role string

// The five Roles.
const (
	RoleNarrator    Role = "Narrator"
	RoleQuantifier  Role = "Quantifier"
	RoleOptions     Role = "Options"
	RoleTrigger     Role = "Trigger"
	RoleStoryMemory Role = "MemoryWriter"
)

// Health is the health of a Role.
type Health string

// The two healths.
const (
	Healthy  Health = "healthy"
	Degraded Health = "degraded"
)

// Step is a named part of a Job (R4). The names are those of the model. A Draft Job and a
// Retry have the same Steps as the Job whose work they redo.
type Step string

// The Steps. Write is the narrator call and the text save (also the Draft call).
const (
	StepWrite      Step = "Write"
	StepQuantify   Step = "Quantify"
	StepEvent      Step = "Event"
	StepOptions    Step = "Options"
	StepWriteAhead Step = "WriteAhead"
)

// FailKind groups the failures of a Job as the model does. The Observer reports it.
type FailKind string

// The failure kinds. FailCall covers an unnamed failure, a timeout and the provider causes; the
// empty answer is FailEmpty.
const (
	FailCall          FailKind = "Call"
	FailEmpty         FailKind = "Empty"
	FailRoom          FailKind = "Room"
	FailSave          FailKind = "Save"
	FailMissing       FailKind = "Missing"
	FailContradiction FailKind = "Contradiction"
	FailEvent         FailKind = "Event"
	FailInternal      FailKind = "Internal"
)

// FailureLine is the one line that tells why a Job failed, with the raw text for the disclosure
// (R34, R37). Text never holds the raw text.
type FailureLine struct {
	Kind    FailKind
	Text    string
	Details string
}

// The failure lines whose words a scenario fixes (R37). Every other line is the design's. The line
// for a record that cannot be read is LineMissingLead, "the ", the Record and "." (for example
// "The data for this request is missing: the saved state.").
const (
	LineKeyRefused  = "The API key was refused. Check it in Settings."
	LineNoCredit    = "The provider reports no credit left."
	LineRateLimited = "Too many requests. Wait a moment and try again."
	LineTimeout     = "The language model took too long to answer."
	LineEventFailed = "The event narration failed."
	LineInternal    = "The engine failed with an internal error."
	LineMissingLead = "The data for this request is missing: "
)

// Record names a stored record that a read can fail on (R9, R37).
type Record string

// The records.
const (
	RecordGame       Record = "game"
	RecordPersona    Record = "persona"
	RecordStartState Record = "start state"
	RecordSettings   Record = "settings"
	RecordStory      Record = "story"
	RecordSavedState Record = "saved state"
	RecordWorld      Record = "world"
	RecordPreset     Record = "preset"
	// RecordDock is the dock. A Stop that cannot read it answers 500 (R27a). It has no failure line.
	RecordDock Record = "dock"
)

// ---------------------------------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------------------------------

// StoryKind is the kind of a Message (the model's story kinds).
type StoryKind string

// The kinds of Message.
const (
	KindInput       StoryKind = "Input" // typed by the player (R5)
	KindImpersonate StoryKind = "Imp"   // an Input that an Impersonate wrote (R13)
	KindNarration   StoryKind = "Narr"  // a Narration, the opening one included
	KindEvent       StoryKind = "Event" // an event Narration
	// Only a Message of KindImpersonate, KindNarration or KindEvent has a Retry (R14).
)

// Message is a Message of a story, oldest first in a Story.
type Message struct {
	ID   MessageID
	Kind StoryKind
	// Swipes is the number of Swipes; Active the one that shows, counted from 1.
	Swipes, Active int
	// HasEvent is true when the active Swipe holds the event record of a fired Trigger: the story
	// log offers Retrigger (R17).
	HasEvent bool
	// Chat is the Rewrite chat of the Message (R21a), oldest request first.
	Chat []RewriteRequest
}

// RewriteRequest is a request of a Rewrite chat, with the Drafts that it got, oldest first.
type RewriteRequest struct {
	Text   string
	Drafts []Draft
}

// Draft is a text that becomes a Swipe when the player uses it (R21).
type Draft struct {
	ID   DraftID
	Text string
	Used bool
}

// Story is the Messages of a Game, oldest first. The first is the opening Narration (R5a).
type Story []Message

// Fired is the stored record of a fired Trigger, from which an event Narration is written.
type Fired struct{ Text string }

// Reading is what the Quantifier said: where the player is and who is present (R4).
type Reading struct {
	Room    RoomID
	Present []string
}

// StoryEntry is a Message of a text save (R5, R13): the Input and the Narration of a typed Action,
// the Narration alone of a Continue, a `/guide` Action or an Autoplay Narration, the Input of kind
// KindImpersonate of an Impersonate Job.
type StoryEntry struct {
	Kind StoryKind
	Text string
}

// Game is the record of a Game.
type Game struct {
	ID GameID
	// Failure is the failure line, nil when none (R34).
	Failure *FailureLine
}

// ErrContradiction is what SaveReading answers for a state update that contradicts the World (R9).
var ErrContradiction = errors.New("the state update contradicts the World")

// ErrNoRoom is what Read(RecordStartState) answers for a Room that does not exist (R8).
var ErrNoRoom = errors.New("the Room does not exist")

// CallRecord is the record of one model call, failed or not (R39).
type CallRecord struct {
	Game       GameID
	Role       Role
	Connection string
	Model      string
	// Error is empty for a call that answered.
	Error string
	At    time.Time
}

// Reader reads the records of a Game. A read that fails answers *ReadError (R9, R37), or
// ErrNoRoom from Read(RecordStartState), the Room of the start state not being in the World (R8).
type Reader interface {
	Game(ctx context.Context, id GameID) (Game, error)
	Settings(ctx context.Context, id GameID) (Settings, error)
	Story(ctx context.Context, id GameID) (Story, error)
	Dock(ctx context.Context, id GameID) (Dock, error)
	// Read reads a record whose content is the prompt's and not the busy state's: the Persona,
	// the start state, the saved state, the World or the preset. A design needs only to know
	// whether the read worked. The content is out of the spec.
	Read(ctx context.Context, id GameID, record Record) error
}

// Tx is a Game inside one Update. A write of a Tx is a change of the Game that a model action
// makes. The Store commits all of them or none.
type Tx interface {
	Reader
	// SetFailure writes the failure line, or clears it with nil (R34, R35).
	SetFailure(ctx context.Context, id GameID, line *FailureLine) error
	// SaveText adds the Messages of a text save, in this order, each with one Swipe, not
	// analysed. A Narration among them also empties the dock (R5, R19).
	SaveText(ctx context.Context, id GameID, messages ...StoryEntry) error
	// AddSwipe adds a Swipe to the Message and makes it the active one; it is not analysed. It
	// empties the dock when the Message is a Narration or an event Narration (R14, R19).
	AddSwipe(ctx context.Context, id GameID, message MessageID, text string) error
	// AddEvent adds an event Narration after the last Message and empties the dock (R4, R17).
	AddEvent(ctx context.Context, id GameID, text string) error
	// SaveReading stores the reading of the Quantifier on the active Swipe, with the event
	// record of a Trigger that fired. It answers ErrContradiction when the reading contradicts
	// the World (R9). A reading of an event Narration moves nobody (R14).
	SaveReading(ctx context.Context, id GameID, message MessageID, reading Reading, fired *Fired) error
	// SetDock replaces the dock: the offered set and the Options failure (R19). The Disabled field
	// is the Engine's and the Store ignores it.
	SetDock(ctx context.Context, id GameID, dock Dock) error
	// SwitchSwipe makes the Swipe the active one (R19, R35).
	SwitchSwipe(ctx context.Context, id GameID, message MessageID, swipe int) error
	// DeleteLast deletes the last Message and its chat; the one before gives its chat back (R21a).
	DeleteLast(ctx context.Context, id GameID) error
	// DraftUse adds the Draft as a Swipe, makes it the active one and marks it used. A
	// Narration or an event Narration empties the dock (R21).
	DraftUse(ctx context.Context, id GameID, message MessageID, draft DraftID) error
	// AddChatRequest adds a request to the chat of the Message; StoreDraft adds a Draft to its last
	// request (R20).
	AddChatRequest(ctx context.Context, id GameID, message MessageID, text string) error
	StoreDraft(ctx context.Context, id GameID, message MessageID, text string) (DraftID, error)
	// SaveMemory writes the entries of the story memory of a write ahead (R4, R20).
	SaveMemory(ctx context.Context, id GameID, text string) error
	// SetSettings, Edit and SetRoom write the Game settings, the text and the Room of a Message.
	SetSettings(ctx context.Context, id GameID, settings Settings) error
	Edit(ctx context.Context, id GameID, message MessageID, text string) error
	SetRoom(ctx context.Context, id GameID, message MessageID, room RoomID) error
}

// Store holds the Games. Its methods are safe for concurrent use.
//
// One Update is one atomic commit of one Game. A design makes one Update for the change of
// Game state that one model action makes, so that "stores both or neither" (R5) and the writes
// that the spec says happen in one step stand together. A design does not call the Store from
// inside a callback except through its Tx. A callback that returns an error rolls the Update back.
type Store interface {
	Reader
	Update(ctx context.Context, id GameID, fn func(Tx) error) error
	// RecordCall stores a call record. A failure of it never changes a failure line (R39).
	RecordCall(ctx context.Context, call CallRecord) error
	// NewestCalls is the newest call of each Role that has one, across all Games (R39).
	NewestCalls(ctx context.Context) (map[Role]CallRecord, error)

	// Active is the active Game, false when there is none (R31b).
	Active(ctx context.Context) (GameID, bool, error)
	// SetActive makes a stored Game the active Game.
	SetActive(ctx context.Context, id GameID) error
	// Create makes a new Game with its opening Narration and makes it the active Game.
	Create(ctx context.Context) (GameID, error)
	// Reset replaces the Game by a new one that keeps its settings, with the opening Narration
	// only and no chat, and makes it the active Game (R21a, R30). It answers the new GameID.
	Reset(ctx context.Context, id GameID) (GameID, error)
	// Delete removes a stored Game with its records.
	Delete(ctx context.Context, id GameID) error
}

// ---------------------------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------------------------

// Call is one call to the model. Input is the text that the call is about. The writing of the
// prompt is out of the spec (R37, section 7).
type Call struct {
	Game  GameID
	Input string
}

// Model makes the calls of the Roles. A call ends when its context ends. A failure is a
// *CallError. The Narrator is the call of a Narration, of an Impersonate Input, of an event
// Narration, and, with the same method, of a Retry; the Draft call writes a Draft.
type Model interface {
	Narrator(ctx context.Context, call Call) (string, error)
	Draft(ctx context.Context, call Call) (string, error)
	Quantifier(ctx context.Context, call Call) (Reading, error)
	Options(ctx context.Context, call Call) ([]string, error)
	// Trigger answers the event record of a Trigger that fires, nil when none does.
	Trigger(ctx context.Context, call Call) (*Fired, error)
	MemoryWriter(ctx context.Context, call Call) error
}

// CallFailure says how a model call failed (R37).
type CallFailure string

// The kinds of a failed call.
const (
	CallKeyRefused    CallFailure = "key-refused"     // 401 or 403
	CallNoCredit      CallFailure = "no-credit"       // 402
	CallRateLimited   CallFailure = "rate-limited"    // 429
	CallTimedOut      CallFailure = "timed-out"       // ran past the timeout
	CallEmpty         CallFailure = "empty"           // the answer is empty
	CallUnreadable    CallFailure = "unreadable"      // the answer is not readable
	CallBudgetSpent   CallFailure = "budget-spent"    // no answer, all tokens spent
	CallPromptTooLong CallFailure = "prompt-too-long" // the prompt is too long for the connection
	CallMissingKey    CallFailure = "missing-key"     // the Connection has no API key
	CallOther         CallFailure = "other"           // an unnamed failure
)

// CallError is a failed model call. Detail is the raw text for the disclosure.
type CallError struct {
	Failure CallFailure
	Status  int
	Detail  string
}

func (e *CallError) Error() string { return string(e.Failure) + ": " + e.Detail }

// ReadError is a read that failed. Record is the record that the failure line names (R9, R37).
type ReadError struct {
	Record Record
	Err    error
}

func (e *ReadError) Error() string {
	return "cannot read the " + string(e.Record) + ": " + e.Err.Error()
}
func (e *ReadError) Unwrap() error { return e.Err }

// Clock is the time of the engine. A design takes every timestamp and every wait from it, so
// that a test with testing/synctest runs a timeout in no time.
type Clock interface {
	Now() time.Time
	// After sends once, after d.
	After(d time.Duration) <-chan time.Time
}
```
