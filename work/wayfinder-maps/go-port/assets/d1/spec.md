# Spec D1: the Job, the busy state, the failure line

Version 2. Written for a blind design: you get this spec, `model/JobBusy.tla` and a small fixed interface. Nothing else describes today's engine.

## 0. About this spec

This spec says what a player or an author can observe about the **Job**, the **busy state**, the **failure line** and the failure messages of an interactive fiction engine. The engine tells a story with model calls. This spec does not say how to build it.

- A **requirement** has the form `R<n>`. Each ends with its sources in square brackets, in the form `[actions 26]`: the number of a scenario in a spec file of the engine. The sources are for traceability. You cannot read them.
- A source that carries `(inferred)` is a reading, not a scenario. A source that carries `(owner)` is a ruling of the product owner that no scenario states yet. A source that carries `(guessed)` is a guess.
- §6 lists the places where two scenarios disagree, or where the scenarios say nothing about a case that the model reaches. A recommended answer stands beside each. Until the owner answers, build the recommended answer.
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

**R12. After a failure after the text save, only the Options Step still runs.** The Options Step follows when the toggle is on. The write ahead does not run: a Job that ends with a failure line writes nothing ahead. Send stays held until the Options Step has run, and a new Action is refused with "Still thinking...". The failure line shows on the status display only when no Job holds Send (R36). [options 17, 18, 19, 27; story_memory 25]

### 2.3 Impersonate, Retry, Retrigger

**R13. An Impersonate Job writes an Input.** The narrator writes the player's Message. The Quantifier then reads it, and a Trigger can fire and answer the Input with an event Narration. The Job then writes ahead when a write ahead is due. It adds no Narration unless a Trigger fires. A failed Impersonate Job stores nothing and gives its Action back. [actions 31, 32; autoplay 23, 31; browser_dashboard 58; swipe_new 24, 30; story_memory 24]

**R14. A Retry adds a Swipe to the last Message.** It does not add a Message. It runs the same Steps as the Job that wrote the Message: the narrator call, the Quantifier and, for a Narration, the event Narration and the Options Step. The Retry of an event Narration writes it again from its stored event record, runs the Quantifier, moves nobody and fires no Trigger. A typed Input has no Retry. [swipe_new 1, 2, 10, 11, 13, 21, 24, 25, 26; story_log 3; story_memory 22]

**R15. A failed Retry adds no Swipe.** The Game shows the failure line. A movement that an earlier Swipe made is not rolled back. Two cases keep what the Retry saved:
- A Retry whose event call failed keeps the new Swipe and the state that its analysis saved.
- The Retry of an event Narration whose own call failed keeps the earlier Swipes and adds none.

[swipe_new 18, 19, 20, 21, 22, 23]

**R16. The Retry of the opening Narration is not analysed.** The narrator gets the authored opening text of the Scenario that the active Swipe shows. The new Swipe keeps the starting state of the Scenario: no Quantifier call, no Trigger. [swipe_new 9; (owner) the rule that the Quantifier is not called, see gap G5]

**R17. A Retrigger adds an event Narration.** It writes the event Narration again from the stored event record. It does not move the player. It answers 400 when the Game has no event record, when the last Message is a typed Input, or when the last Message is an event Narration. A failed event call sets the failure line and adds no Message. After the event Narration, the Quantifier reads it, and the Options Step follows when the toggle is on (gap G13). [retrigger 1, 2, 6, 7, 8, 9]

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
- A Stop makes the dock show the previous set again: it clears the Options failure. [options 3, 6]
- While a Job holds the Game, the dock's controls are disabled. [dashboard 3]

The Options failure is not the failure line (R35), except for the missing-data line of R18.

**R19a. Options that arrive late are dropped.** The answer of an Options Step is dropped, whether it holds a set or a failure, when a newer Narration saved after its Job's Narration. The dock keeps the newer set and shows no failure from the dropped answer. The model also drops it when a newer `/options` set arrived (gap G12). [options 25, 26]

### 2.5 The Draft Job and the use of a Draft

**R20. A Rewrite request starts a Draft Job. The story does not change.** The Draft Job writes the Draft into the Rewrite chat of the last Message. Before the Draft call, when the history must be cut, the story memory is written for the Messages that the cut drops (the status says "Writing the story memory…"). A failed call writes no Draft, keeps the request in the chat and shows the failure line. An empty Draft answer writes no Draft. A request whose start state cannot be read answers 500 with the failure line, and the chat holds no request. While the Draft Job runs, the panel shows the request with a pending line "Writing a Draft…" and its controls are disabled. [rewrite 1, 26, 27, 28, 42; story_memory 29]

**R20a. A Stop during a Draft Job keeps the request.** The late answer writes no Draft. A Stop during the story memory writer of a Draft Job keeps the entries of the calls before it. After a failed or stopped Draft Job, the chat says that no Draft was written and offers another try. [rewrite 29, 43; story_memory 32]

**R20b. What is refused for a Rewrite.** An empty request answers 400 "The Draft was not started: The request is empty." and writes nothing. "Another Draft" with no request in the chat answers 400 "The Draft was not started: The chat has no request yet." A show or a use of a Draft that the chat of the last Message does not hold answers 400 ("The Draft was not shown: Draft not found." and "The Draft was not used: Draft not found."). A show of a Draft of an earlier request answers 400 "The Draft was not shown: Only a Draft of the last request can be shown." A use of a Draft that is already a Swipe answers 400 "The Draft was not used: The Draft is already a Swipe of the Message." [rewrite 20, 22, 23, 24, 25]

**R21. The use of a Draft makes a Swipe at once.** The Swipe is the active Swipe and the Draft is marked used. Then:
- on a Narration it starts a Job: the Quantifier reads the Swipe, a Trigger can fire, the Options Step follows when the toggle is on, and the dock is empty when it is off. The Job then writes ahead when a write ahead is due; the writer sees the Draft, not the earlier Swipe;
- on an event Narration it starts a Job: the Quantifier reads the Swipe, it moves nobody and fires no Trigger;
- on an Impersonate Input it starts a Job: the Quantifier reads the Swipe, and a Trigger can fire; the Job writes ahead when due;
- on a typed Input it starts no Job. It skips the Quantifier, leaves the dock alone and does not clear the failure line (gap G14);
- on the opening Narration it saves the Draft as the active Swipe, and the next Continue or Impersonate reads it (gap G5).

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

A Job that fails after its text save keeps Send held until its Options Step has run (R12). The Stop button stays beside Send while a tail runs, so the player can cancel it. [dashboard 23; options 27; story_memory 19]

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

A Draft Job holds Send like a Narration Job. A Save of the Game settings is also refused while a run holds the Game, before its preset checks. The Job reads the settings that it started with: a Save that is accepted during its tail does not change what the Job already did. The story log renders its Edit, Delete and Retry controls disabled during a tail. The active Game cannot be deleted: the request answers 400 "The Game "`<its Display name>`" was not deleted: Cannot delete the active game." A delete of another Game answers success. [actions 30; autoplay 13, 14, 32; screen 3, I.2; story_memory 19; dashboard 23; games 14, 18, 20]

**R27. A Stop ends every Job and the run of the active Game at once.** The Game is then idle with no failure line. A Stop of an idle Game clears its failure line. What the Job saved before the Stop stays, and nothing else is stored. The answer of a Stop is "reset". [dashboard 4, 16; autoplay 8, 9]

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

**R28. A Stop or a failure before the text save gives the Action back.** The Action goes back into the Action box, but only when the box is empty. Text that the player typed meanwhile stays, and the given-back Action is then lost (gap G3). The page keeps the unsaved Action of each Game apart, and a switch to another Game neither drops it nor gives it back on the wrong Game. A screen load that comes before the Stop answers keeps the Action. [browser_dashboard 54, 55, 57, 58, 60, 61]

**R29. The late answer of a stopped Job changes nothing.** It stores no text and moves no Role's health. The next Job saves its own text. A reset or a delete of the Game has the same effect on the Job of that Game. A live tail Job's failed call does move the health of its Role. [dashboard 5; failure_display 22; rewrite 29; reset 3]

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
- a delete of a Message (guessed, see gap G13);
- a reset of the Game, or the removal of the Game.

The use of a Draft on a typed Input starts no Job and does not clear the line (gap G14). The end of a Job does not clear it. The end of a Job that succeeds does not clear a line that another Job wrote (gap G1). A swipe switch and a Stop also clear the Options failure. [dashboard 16, 24; swipe_switch 5; autoplay 30; options 3, 6]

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

**R38. A failure line that cannot be saved leaves the Game idle with no failure line.** The Action is still given back by the client when it never reached its text save. (This is the one allowed silent end: gap G2.) [failure_display 18]

**R39. A failed call moves the health of its Role.** There are five Roles. The Narrator is Degraded after an error or an empty answer and Healthy after the next good answer. The Quantifier is Degraded when its answer is unusable and Healthy again after a usable reading. The Options Role follows its Options Step. The Trigger Role is Degraded when its newest attempt carries an error. The Story memory Role is Degraded when a story memory writer call fails on both tries.

The failure banner names each Degraded Role with its failure effect, with a dismiss control for that Role and that failed call, and says that role health covers every Game. It clears when the Role recovers. Its Details disclosure lists each Role with the connection and the model of its newest attempt, and marks only the Degraded ones. A failed save of the call record keeps the Job's original failure line.

A write ahead that fails keeps the Narration, leaves the Game idle and shows no failure line. Only the banner names the Story memory. The next Job writes ahead again from the failed call's first Message. [failure_display 1, 2, 3, 8, 21, 24; dashboard 5; story_memory 23, 26] (The model holds the Story memory Role because the write ahead is a Step. It does not hold the Trigger Role.)

**R40. A panic ends its Job with the internal-error line.** It frees Send and the Game, also inside an Autoplay run. It happens at any Step. What the Job saved before stays. At the Write Step the model shows it as the failure kind "Internal" of that Step. [failure_display 19; (owner) a Job that panics always ends with a line]

## 5. Screen sync as far as the busy state shows

**R41. Every change of the busy state raises the revision.** That means: the accept of a Job, a Job that reaches its first Step, a Job that ends, a Stop, the start of an Autoplay run, the end of a run, also for a Game that is not the active Game. A committed write to a Rewrite chat also raises it. A save that fails leaves it. The answer of `GET /changes` holds a server id (the same in every answer of one server process) and the revision, which starts again in a new process. [changes 2, 5, 6, 7, 8; rewrite 44]

**R42. Every answer to a request carries the revision of the engine after its write.** A success, a refusal and a failure all carry it. A refusal carries the current revision and does not move it. [screen 1, 2, 3, I.1]

**R43. A late answer of a stopped Job and a refusal do not move the revision.** (inferred from R29 and R25: nothing was written.)

## 6. Conflicts and gaps

Each item names the scenarios and a recommended answer for the owner. The model builds the recommended answer. "TLC" says whether a model check found it.

**G1. A failure line that comes after a newer Job's accept.** `dashboard 24` says that an accept clears the failure line. `dashboard 25` says that a second Job that fails while the first Job's tail runs shows its line at once. The specs say nothing about a failure line that an earlier Job's tail writes after a newer Job's accept (for example a panic in the write ahead of Job A while Job B holds Send).
Recommended: the line shows. The accept of Job B cleared the old line, and the new line is new information. The end of Job B does not clear it. The model builds this: a Job's end never clears a line.

**G2. A failure line that cannot be saved.** `failure_display 18` says that the Game is then idle with no failure line. The product wants a Job that ends with no records to always show a line (owner ruling: a Job that ends with no records always writes a failure line).
Recommended: keep scenario 18 for a storage failure of the line itself, since the engine has nowhere to put the line. The player is not left with no word: the Action is given back to the Action box. Mark this as the one allowed silent end. TLC: the fault `LineLost` in the config `autoplay` reaches it (`NR_LineLost`).

**G3. The given-back Action when the box holds new text.** `browser_dashboard 55, 57, 60, 61` keep the text the player typed during the Job and give the Action back only to an empty box. The specs say nothing about the Action that was sent: it is lost.
Recommended: accept the loss, since the player typed new words. Alternative: keep the sent Action as a second line above the box. The model builds the loss (`StopGivesActionBack`).

**G4. A panic after the text save.** `failure_display 19` says "stores nothing of the Job". The scenario panics in the narrator call. A panic in a later Step has no scenario: the Stop table (`dashboard 4`) and `failure_display 9` keep what the Job saved.
Recommended: a panic after the text save keeps the saved text, like a contradiction (R9, R40). The text "stores nothing of the Job" in scenario 19 then reads "stores nothing that was not saved already". The model builds this (`Panic`).

**G5. The Retry of the opening Narration, the Retry of an event Narration, and the use of a Draft on the opening.** `swipe_new 9` says only that the narrator call of the opening's Retry shows the Room and the Characters of the Scenario that the player switched to. The owner ruled that the opening is not analysed, no Trigger runs and the new Swipe has the starting state of the Scenario. No scenario states "not analysed". `rewrite 21` (a use on the opening) has no rule for the analysis. `swipe_new 10, 11, 13, 21` say that a Retry of an event Narration runs the Quantifier but say nothing of the Options Step. After a Retry of the opening or of an event Narration, no scenario says whether the dock is emptied.
Recommended: add a scenario for "not analysed". The Options Step follows the Retry of the opening and the Retry of an event Narration when the toggle is on, because each is a Narration that the model wrote (inferred), and the Narration saved empties the dock first. The use of a Draft on the opening is not analysed, like its Retry. The model builds the first two. The Retry of the opening empties the dock like any saved Narration.

**G6. A cut Narration.** The owner ruled that a Narration that the model cut at its token limit keeps its text and shows a small line under the Swipe, not a failure line: the status stays Ready. No scenario states this. It does not touch the busy state, so the model does not hold it.
Recommended: add a scenario. Out of scope here.

**G7. A Save of the Game settings that turns the toggle on or off while an Options Step runs.** `actions 30` allows the Save after Send is free. `options 9, 10` say that a changed toggle takes effect at the next Narration. The specs say nothing about the Options Step that runs now.
Recommended: the Options Step that runs goes on, and its answer shows. This agrees with "the Job reads the settings it started with" (R26). The model builds this: the toggle is read once, when the Quantifier finishes.

**G8. The Stop of a Job of a Game that is not the active Game.** `screen 5` says that a Stop with a stale Game header does not stop the Job of the active Game. `games 14` says that a Job goes on in a Game that is not active. No scenario says how a Job of an inactive Game is stopped.
Recommended: the player switches back to the Game and presses Stop. No new request. The model builds this (a Stop acts on the active Game only).

**G9. A late answer after a reset.** `reset 3` says that a reset while a Job runs leaves the new Game with its opening only. `dashboard 5` covers a Stop. The late answer after a reset must not change the new Game: the model builds this (`LateAnswerChangesNothing`) and no scenario states it for the Quantifier or the Options Step.
Recommended: add the case to `reset 3`.

**G10. The Options failure and the failure line.** `options 6, 15, 16` write an Options failure into the dock. `dashboard 25` and `options 27` show a failure line only for the Narration kinds. `options 6` also makes the failure banner name the Options Agent. `options 23` shows an `/options` Job that fails to read the settings and writes the missing-data line.
Recommended: an Options Agent failure goes to the dock and to the failure banner only. A failure to read a record in an `/options` Job writes the failure line (R18). The model builds both.

**G11. The timing of the early free of Send.** `dashboard 23` says that Send frees after the Quantifier and any Trigger finish *with no failure*. `options 27` and `options 17, 18, 19` say that after a failure Send stays held while Options runs.
Recommended: keep both. A failed Job holds Send until its Options Step has run, and it runs no write ahead (R12, R24). Reason: the failure line must not be cleared by a new accept while its Job still runs.

**G12. A Job that is accepted during a tail, and the Options set of the Job before it.** `options 25` drops the late set of Job A when Job B's Narration saved first. No scenario says what the dock shows when Job A's Options answer arrives after Job B was accepted and before Job B's Narration saved, or after a newer `/options` set.
Recommended: the dock shows set A until Job B's Narration saves, since set A is still the newest. Job B's Narration then empties the dock. A late Options answer is dropped when a newer `/options` set is already in the dock. The model builds both.

**G13. What a Retrigger does after its event Narration, and the effect of a delete.**
(a) `retrigger 1` says nothing about the Quantifier or the Options Step after the event Narration. The model runs the Quantifier, then the Options Step with the toggle on, and the saved event Narration empties the dock. Recommended: keep this, because a Retrigger writes a Narration (inferred).
(b) `swipe_switch 2, 5` say that a swipe switch empties the dock and clears the failure line and the Options failure. `story_log 1, 2, 3` do not say what a delete does to them. Recommended: a delete clears the failure line, the Options failure and the offered set, like a swipe switch (guessed). The model builds this.

**G14. The use of a Draft on a typed Input and the failure line.** `rewrite 14` says that the use starts no Job and leaves the dock. It does not say whether the failure line stays.
Recommended: the line stays, because no Job started (R35). The model builds this.

**G15. The given-back Action of an `/options` or `/guide` Job.** `browser_dashboard 54, 57` give the Action back for an Action that failed or stopped before its text save. No scenario says whether `/options` or `/guide` is given back.
Recommended: give it back, like any Action that stored nothing. The model builds this.

## 7. Out of scope

- The words of a failure line that no scenario fixes (R37) and of a request outside the tables of R25. The design chooses them.
- How the Job is built: threads, tasks, mutual exclusion, storage transactions.
- The writing of the prompts, the story memory writer's content, the Quantifier's reading, the Trigger rules and the rooms. Only their order and their outcome (Healthy or Degraded, fires or not) matter here.
- The history cut and the story memory entries. The model holds the write ahead as one Step.
- The notice under a cut Narration (G6).
- A Game that holds two server processes at once, and the order of mutual exclusion in the engine. A second server on the same save is not a case of this spec.
- Text check of the Action before it is sent.
- Pruning of call records.
- The Trigger Role as a state of the model: R39 states it, the model does not hold it.
- The statuses 405, 415 and 422 of a malformed request, and the 403 of a form from another site.
- That the active Game names a stored Game. The model checks only that a removed Game holds no Job and no run (`GoneGameHoldsNothing`).
