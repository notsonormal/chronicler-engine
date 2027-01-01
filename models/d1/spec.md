# Spec D1: the Job, the busy state, the failure line

Version 4. The model `JobBusy.tla` beside this file checks these rules, and the package `internal/application/jobspec` is their interface. The package `internal/application/jobs` builds them.

## 0. About this spec

This spec says what a player or an author can observe about the **Job**, the **busy state**, the **failure line** and the failure messages of an interactive fiction engine. The engine tells a story with model calls. This spec does not say how to build it.

- A **requirement** has the form `R<n>`. Each ends with its sources in square brackets, in the form `[actions 26]`: the number of a scenario in a spec file of the engine. The sources are the scenarios of `docs/specs/`.
- A source that carries `(new scenario: <file> <number>)` names a scenario that the owner approved and that was added with this spec. A source that carries `(inferred)` is a reading, not a scenario.
- §6 lists the questions that earlier versions of this spec left open. The owner answered every one, and §6 says in which requirement each answer stands. No question is open. G16 to G38 are the gaps that three blind designs found and four places where this spec disagreed with newer scenarios. The rule for them: the engine keeps what the player sees today, so the engine's behaviour is the answer.
- §5a lists seven things that sit outside the busy state. The engine does not decide them: it puts a question to another part and acts on the answer. This spec gives no rule for them.
- The model `JobBusy.tla` checks the rules of §2 to §4 that a state machine can hold. It names the requirement and the scenario of each rule. **Where a scenario states the order of events, the scenario wins and a mismatch is a bug of the model. For an interleaving that no scenario states, the model is the final word.** This text is the final word for the words that the player reads.
- **HTTP status codes are part of the interface.** This spec names them (400, 409, 500, ...) where a scenario fixes them. A design keeps them. The design chooses everything else about its transport.
- "Requests" are what the player's page sends. A page shows one Game, and a request names that Game (R31).
- The words "scenario" and "Scenario" differ. A *spec scenario* is a test case in a spec file. A *Scenario* is the starting state of a new Game in a World.

### Words

Use these words with these meanings (the project glossary).

| Word | Meaning |
|---|---|
| Game | One story played from one World with one Persona. Many are stored; one is the **stored Initial Game** (the default when a tab names none), and each tab opens its own Game. |
| Message | One entry of the story: an Input, a Narration or an event Narration. A Message has one or more **Swipes**. One Swipe is the active Swipe. |
| Action | What the player submits: free text, or a slash command (`/guide`, `/impersonate`, `/options`). An empty Action is a **Continue**. |
| Action box | The text box in which the player types an Action. |
| Input | A Message that holds the player's words. The player types it, or an Impersonate writes it. |
| Narration / event Narration | A Message in which the narrator tells the story. An event Narration is the Narration that a fired **Trigger** causes. The **opening Narration** is the first Message of a Game. |
| Event record | The stored record of a fired Trigger, from which an event Narration is written. |
| Impersonate | The narrator writes the player's next Message as the Persona. |
| Retry | Redo the generation of the last Message as a new Swipe. Only a Message that the model wrote has a Retry: a Narration, an event Narration or an Impersonate Input. |
| Retrigger | Write the event Narration of the last Narration again, from its event record. It adds a Message. |
| Rewrite / Draft | A Rewrite asks the narrator for a new text of the last Message. The text is a **Draft**. It becomes a Swipe only when the player **uses** it. The **Rewrite chat** of a Swipe of a Message holds its requests and Drafts. |
| Job | The background work of one accepted request. While it runs, its Game is busy. |
| Step | One named part of a Job that the player sees while it runs. |
| Autoplay run | A series of Jobs that the engine starts one after the other. It holds its Game from its start until it ends. This spec says "run" for it. |
| Cycle, Budget | A Cycle is one Input and the Narration that answers it. The Budget is the number of Cycles that a run plays. |
| Busy state | A Game is busy while a Job or an Autoplay run holds it. Otherwise it is idle. |
| Quantifier | The Agent that reads a new text and says where the player is and which Characters are present. |
| Objective check | The Agent that reads the story after a Narration or an event Narration and says which Objectives are done. |
| Options | Pre-written Actions that the engine offers. The **dock** shows the stored set only while Send is free, and its controls are never disabled. The **Options failure** is the failure that the dock shows in place of the set, also while Send is held. |
| Role | A kind of model call that the engine makes, with its own health: Narrator, Quantifier, Objective check, Options, Trigger or Story memory. The health is Healthy or Degraded. It covers every Game. |
| Failure banner | The part of the screen that names each Degraded Role. |
| Status display | The part of the screen that shows what the Game is doing: a Step label, the failure line, or "Ready". |
| Failure line | The one line of the status display that tells why the last Job failed. |
| Pending row | The row at the end of the story log that shows a typed Input until the Job saves it. |
| Write ahead | The last Step of a Job. It writes memory entries (the story memory) before the next Job. |
| Revision | The one number that the engine raises on each change that the screen can show. A request's answer carries it. |

The **tail** of a Job is what it does after it frees Send: the Options Step and the write ahead. **Send is held** from the accept of a Job until that Job frees it (R24). A Job whose last write is an Input never frees Send early, so its write ahead is not a tail.

## 1. What starts a Job

**R1. A Job starts only from an accepted request.** The requests that start a Job are:
- an Action: typed text, a Continue, a `/guide` Action, an `/impersonate` Action;
- an `/options` Action;
- a Retry of the last Message;
- a Retrigger of the last Message;
- a manual event trigger (`TriggerEvent`) for a ready event;
- a Rewrite request, or "Another Draft" for the last request: each starts a **Draft Job**;
- the use of a Draft: it starts a Job. On a typed Input the Job starts no generation, but it holds the Game and Send for its write ahead (R21);
- each Cycle of an Autoplay run (one Job for each Input and its answer).

[actions 1, 4, 31, 33; options 1; swipe_new 1; retrigger 1; triggers 17; rewrite 1, 4, 10; autoplay 1]

**R2. A Job always ends.** It ends in one of two ways: the Game is idle, or the Game is idle and shows a failure line. The Job also ends when the player presses Stop or resets or deletes its Game (R27, R30). A delayed model answer does not leave the Game busy. [actions 25; failure_display 19; dashboard 4]

**R3. One request is accepted at a time.** When two requests that start a Job arrive at the same moment, one is accepted and the other is refused (R25). The story then holds exactly one Input and one Narration of the accepted Action. (The model takes an accept as one step, so it does not check the race. A design must.) [actions 26]

## 2. The steps of a Job

### 2.1 A Narration Job (an Action, a Continue, a `/guide` Action, an option)

**R4. The order of the Steps.** A Job of an Action runs these Steps in this order, and each Step that does not apply is skipped:
1. the narrator call, which writes the text. Before it, when the history must be cut, the story memory is written (the status says "Writing the story memory…"; §5a asks when);
2. the **text save**, which stores the Input and the Narration;
3. the Quantifier, which reads the new Narration and moves the player and the Characters. The Objective check runs at the same time, and the Step ends when both have ended;
4. the event Narration, when a Trigger fired in step 3;
5. the Quantifier and the Objective check again, which read the event Narration. No further Trigger fires;
6. the Options Step, when the Game's toggle "Generate options after each narration" is on;
7. the write ahead, when one is due (§5a).

The Job frees Send after step 5, when it has saved a Narration (R24). Steps 6 and 7 are then its tail. A Job that ends with a failure line writes nothing ahead (R12). [actions 1, 3, 5; dashboard 4, 23; options 8; story_memory 18, 25]

**R5. A typed Action saves its Input and its Narration together.** The text save stores both or neither. Until the text save, the story log ends with a **pending row**: the typed Input. A Job that fails or stops before the text save stores nothing of its Action, and the pending row goes away. A Continue and a `/guide` Action add no Input: only the Narration. [actions 2, 4, 33; failure_display 10; dashboard 19, 20]

**R5a. The story never loses its opening Narration.** A delete on the opening alone answers 400. [story_log 9]

**R6. A blank `/guide` Action answers 400 and starts no Job.** [actions 34]

**R7. The status display names the Step while a Job runs.** The status display answers one of four states: `idle`, `thinking`, `autoplay`, `failed`. These are the exact words:

| What holds the Game | State | Label |
|---|---|---|
| nothing, and no failure line | idle | Ready |
| the narrator call of a Narration | thinking | Generating narration… |
| the narrator call of an Impersonate | thinking | Writing an Impersonate Input… |
| the Quantifier and the Objective check | thinking | Quantifying… |
| the event narrator call | thinking | Generating event… |
| the Options call | thinking | Generating options… |
| the Draft call | thinking | Writing a Draft… |
| the story memory writer (before a narrator call, before a Draft call, or in the write ahead) | thinking | Writing the story memory… |
| an Autoplay run, at a Step of a Job | autoplay | Autoplay: cycle `<n>`/`<Budget>` `<the Step label above>` |
| an Autoplay run, between two Jobs | autoplay | Autoplay: cycle `<n>`/`<Budget>` |
| no Job and no run, and a failure line | failed | the failure line (R37) |

`<n>` is the Cycle in progress, counted from 1. Between two Jobs, `<n>` is the number of finished Cycles plus one. A Cycle is finished when its Narration is saved, so the label between the Impersonate Job and the Continue Job of the first Cycle is "Autoplay: cycle 1/2". Example: "Autoplay: cycle 1/2 Generating narration…". [dashboard 1, 4, 17, 18, 22, 23; autoplay 15; story_memory 19]

### 2.2 Failures inside a Narration Job

**R8. A failure before the text save stores nothing and gives the Action back.** The narrator call fails, answers empty, finds a Room that does not exist, the storage cannot save the text, a read of a record fails, or the engine panics: the Job stores no Message. The Game is idle and shows the failure line of that failure (R35, R37). The Action goes back to the Action box (R28). [actions 19, 20; failure_display 8, 10, 11, 14, 19; swipe_new 18, 19, 20; browser_dashboard 54, 58]

**R9. A failure after the text save keeps the text.** A state update that contradicts the World, a write of the player's place or of the Characters that the storage refuses, or a read of a record that fails after the text save, ends the Job with its failure line. A storage failure when the Job writes the player's place or the Characters has the contradiction line, not the save-failed line. The Input and the Narration stay. The Action is not given back: it is saved. A read that fails before a Job is accepted (the Game record with its settings, the persona, the story, the start state, or the world for a TriggerEvent) answers 500 with the missing-data line naming that record, writes nothing of the request and starts no Job; the Game stays idle and shows the line. A read that fails inside a Step ends the accepted Job with the line naming the record that Step read, and keeps what earlier Steps saved. The table below lists the reads inside a Step. The Job reads the settings of its Game once, at its accept (R26). A later read of the Game record finds the World and chooses no preset.

| Read that fails | Record named in the missing-data line | Messages kept |
|---|---|---|
| the World, at the first step | the world | none of the Job |
| a record for the narrator prompt, before the narrator call | the game, the persona, the settings, the story, the start state, the world or the preset | none of the Job |
| the start state, after the narrator call | the start state | none of the Job |
| the World, after the narrator call | the world | the Narration, and the Input when the Action typed one |
| the story, after the narrator call | the story | the Input and the Narration |
| the settings, the preset or the Connection of the Quantifier, the card changes or the start state, before the Quantifier's call | the settings, the preset, the settings, the story, the start state | the Input and the Narration |
| the saved state, after the Quantifier | the saved state | the Input and the Narration |

[failure_display 9, 13, 14, 16, 17; (new scenario: failure_display 13)]

**R10. A failed Quantifier is not a failure of the Job.** A Quantifier that fails, is cut off, answers with unusable text or whose prompt leaves no room for an answer gives the fallback reading: the same Characters present and no movement. The Job applies it through the Game rules, with no failure line, so a Trigger can still fire and a Narration still counts for each current Objective. A called Quantifier that fails marks its Role Degraded until a usable reading succeeds. A Quantifier that is switched off or whose prompt leaves no room for an answer makes no call, and the health of its Role does not move. A record that cannot be read before the call is no failed Quantifier: the Job ends with the line naming it (R9), saves no reading and fires no Trigger. These records are read also when the Quantifier is switched off. [actions 22, 24; failure_display 21; autoplay 26]

**R10a. A failed Objective check is not a failure of the Job.** It marks nothing done, and the Job applies the Quantifier's reading. A Quantifier that gives the fallback reading keeps the answer of the check: the Job applies both. A check with no Objective to ask about, or with its Agent off, makes no call, and the health of its Role does not move. A record that cannot be read before the Quantifier's call (R10), and a reading that cannot be saved, end the Job with its failure line (R9): the answer of the check is not saved. The call of the check still ends and moves the health of its Role.

**R11. A failed event Narration keeps the Narration that fired the Trigger.** No event Message is added. The Job ends with its failure line, "The event narration failed." (R37). The story log still offers Retrigger on the Narration. The Options Step still runs when the toggle is on, and nothing is written ahead (R12). The event call belongs to the Trigger Role: a failed event call degrades the Trigger Role (R39). A failed save of the event Narration is not a model call. It writes the same event line and moves no Role's health, so the Narrator stays as it was. [actions 21; failure_display 3, 24; retrigger 9; swipe_new 21]

**R12. After a failure after the text save, only the Options Step still runs.** The Options Step follows when the toggle is on. The write ahead does not run: a Job that ends with a failure line writes nothing ahead. Send stays held until the Options Step has run, and a new Action is refused with "Still thinking...". The failure line shows on the status display only when no Job holds Send (R36). [options 17, 18, 19, 27; story_memory 25; (new scenario: dashboard 28)]

### 2.3 Impersonate, Retry, Retrigger

**R13. An Impersonate Job writes an Input.** The narrator writes the player's Message. The Quantifier then reads it, and a Trigger can fire and answer the Input with an event Narration. The Job then writes ahead when a write ahead is due. When no Trigger fired, the Job has saved no Narration, so it holds Send through its write ahead (R24). It adds no Narration unless a Trigger fires. A failed Impersonate call, or any failure before the text save, stores no Message and gives its Action back. A failure after the text save keeps the Input and does not give the Action back (R9). A failed Quantifier is not a failure of the Job (R10), so a saved Impersonate Input stays and no failure line is written. An Impersonate has no Objective check. [actions 22, 24, 31, 32; failure_display 8, 19, 21; autoplay 23, 31; browser_dashboard 58; swipe_new 24, 30; story_memory 24; (new scenario: story_memory 44)]

**R14. A Retry adds a Swipe to the last Message.** It does not add a Message. It runs the same Steps as the Job that wrote the Message: the narrator call, the Quantifier and, for a Narration, the event Narration and the Options Step. The Retry of an event Narration writes it again from its stored event record and runs the Quantifier. The Quantifier can move the player, as for another Narration, and no Trigger fires. The Options Step then follows when the toggle is on, and the saved Narration empties the dock first. A typed Input has no Retry. A Message has no most number of Swipes: every Retry adds one (§5a). [swipe_new 1, 2, 10, 11, 13, 21, 24, 25, 26; story_log 3; story_memory 22; (new scenario: swipe_new 32)]

**R15. A failed Retry adds no Swipe.** The Game shows the failure line. A movement that an earlier Swipe made is not rolled back. Two cases keep what the Retry saved:
- A Retry whose event call failed keeps the new Swipe and the state that its analysis saved.
- The Retry of an event Narration whose own call failed keeps the earlier Swipes and adds none.

[swipe_new 18, 19, 20, 21, 22, 23]

**R16. The Retry of the opening Narration is analysed like any Narration.** The narrator gets the authored opening text of the Scenario that the active Swipe shows. The Quantifier then reads the new Swipe and the game rules run: the player can move, the Characters present can change and a Trigger can fire. A Trigger that fires adds an event Narration after the opening Narration. The Options Step follows when the toggle is on. The saved Narration empties the dock first, also when the toggle is off. [swipe_new 9; (new scenario: swipe_new 31)]

**R17. A Retrigger adds an event Narration.** It writes the event Narration again from the stored event record. It answers 400 when the Game has no event record, when the last Message is a typed Input, or when the last Message is an event Narration. A failed event call sets the failure line and adds no Message. After the event Narration, the Quantifier reads it and can move the player; no Trigger fires. The Options Step follows when the toggle is on. The saved event Narration empties the dock, so the dock is empty when the toggle is off. [retrigger 1, 2, 6, 7, 8, 9; (new scenario: retrigger 10)]

**R17a. A manual event trigger (`TriggerEvent`) adds an event Narration.** It writes an event Narration for a ready manual event without an Input. It answers 400 when no Message is named, when no event is named, when the last Message is a typed Input, or when the named Trigger is not ready under the Game's settings and state. Unlike Retrigger, it is allowed after an event Narration. A failed event call sets the failure line, adds no Message, and leaves the story and Swipe state unchanged (with no Options Step, since no Narration was saved; if the Job fails after the event Narration saves, the Options Step still runs when the toggle is on, R12). After the event Narration, the Quantifier reads it and can move the player; no further Trigger fires automatically. The Options Step follows when the toggle is on, and the saved event Narration empties the dock. [triggers 17, 18]

### 2.4 Options

**R18. An `/options` Action starts a Job that holds Send.** The answer replaces the offered set in the dock. It adds no Message. A Game in which no Message's active Swipe holds text answers 400 "No scene to generate options for yet" and starts no Job. A Game whose opening Narration has text is not such a Game. With no Options Agent the answer says that the agent is unavailable, and the previous set stays. An `/options` request whose Game record (with its settings) cannot be read at the accept answers 500 with the missing-data line naming the game and starts no Job. Only a failure to resolve the settings inside the Options Step ends the accepted Job, with the missing-data line "The data for this request is missing: the settings." (for example, the settings name an Options Connection that does not exist) The Options Step tells the two cases apart: a missing Options Agent shows "Options agent is not available", and a failed Options call shows "Options generation failed". An answer in which no option can be read is a failed call. An empty set is never a good answer. [options 1, 2, 3, 5, 15, 16, 23, 33]

**R19. The dock after each kind of Job.**
- A Narration saved with the toggle on: the dock is empty until the Options Step answers. The answer replaces the set. [options 8, 9]
- A Narration saved with the toggle off: the dock is empty and the Options failure is gone. [options 10, 12, 13]
- An Impersonate Input leaves the set unchanged. [options 11]
- A Job that fails before it saves a Narration keeps the set and the Options failure. [options 14]
- An Options Step that fails, an Options answer with no readable option, an Options Agent that is missing, or a set that the storage refuses to save, after a Narration with the toggle on: the set is empty and the dock shows the Options failure in place of the strip, with the words of R18 for the two cases. The status display stays Ready. [options 15, 16, 33, 34]
- An `/options` Job that fails keeps the previous set and shows the Options failure in its place. A set that cannot be saved is such a failure. [options 6, 34]
- A swipe switch empties the dock and clears the Options failure. [swipe_switch 2, 5]
- A delete of the last Message empties the dock and clears the Options failure. [(new scenario: story_log 27)]
- A Retry of the opening Narration, a Retry of an event Narration, a Retrigger, a TriggerEvent and the use of a Draft each save a Narration, so each empties the dock first and then runs the Options Step when the toggle is on. [(new scenario: swipe_new 31, 32; retrigger 10; rewrite 45); triggers 17]
- A Stop makes the dock show the previous set again: it clears the Options failure. [options 3, 6]
- While Send is held, the dock shows no offered set, its controls are never disabled, and a stored Options failure stays shown. [dashboard 3]

The Options failure is not the failure line (R35), except for the missing-data line of R18. An Options failure after a Narration shows in the dock and in the failure banner only, and the status display stays Ready. [(new scenario: options 33)]

**R19a. Options that arrive late are dropped.** The answer of an Options Step is dropped, whether it holds a set or a failure, when a newer Narration saved after its Job's Narration. The dock keeps the newer set and shows no failure from the dropped answer. A late answer that arrives after a newer `/options` set showed is dropped too. A late answer that arrives after a newer Job was accepted, but before that Job's Narration saved, is kept in the dock. While Send is held, the dock shows no offered set; a late failure shows. If the newer Job ends before its Narration saves, the dock shows the kept set; a newer Narration then empties the dock. [options 25, 26; (new scenario: options 33)]

### 2.5 The Draft Job and the use of a Draft

**R20. A Rewrite request starts a Draft Job. The story does not change.** The Draft Job writes the Draft into the Rewrite chat of the active Swipe of the last Message, the Swipe that was active at its accept. A Swipe switch during a Draft Job is refused as busy, so the Draft lands on that Swipe. [rewrite 52] Before the Draft call, when the history must be cut, the story memory is written for the Messages that the cut drops (the status says "Writing the story memory…"). A failed call writes no Draft, keeps the request in the chat and shows the failure line. An empty Draft answer writes no Draft. A request whose start state cannot be read starts no Job, so no model call runs. It answers 500 with the missing-data line "The data for this request is missing: the start state.", writes that line as the failure line, and writes nothing in the chat: the chat holds no request. While the Draft Job runs, the panel shows the request with a pending line "Writing a Draft…" and its controls are disabled. [rewrite 1, 26, 27, 28, 42; story_memory 29]

**R20a. A Stop during a Draft Job keeps the request.** The late answer writes no Draft and shows no failure line, also when the player removed its request after the Stop. [rewrite 51] A Stop during the story memory writer of a Draft Job keeps the entries of the calls before it. After a failed or stopped Draft Job, the chat says that no Draft was written and offers another try. [rewrite 29, 43; story_memory 32]

**R20b. What is refused for a Rewrite.** An empty request answers 400 "The Draft was not started: The request is empty." and writes nothing. "Another Draft" with no request in the active Swipe's chat answers 400 "The Draft was not started: The chat has no request yet." A show or a use of a Draft that the active Swipe's chat of the last Message does not hold answers 400 ("The Draft was not shown: Draft not found." and "The Draft was not used: Draft not found."). A show of a Draft of an earlier request answers 400 "The Draft was not shown: Only a Draft of the last request can be shown." A use of a Draft that is already a Swipe answers 400 "The Draft was not used: The Draft is already a Swipe of the Message." Any unused Draft in the active Swipe's chat of the last Message may be used, also a Draft of an earlier request. Only a show is limited to the last request. A request or Draft of another Swipe is treated as not found. [rewrite 20, 22, 23, 24, 25]

**R21. The use of a Draft makes a Swipe at once.** The Swipe is the active Swipe and the Draft is marked used (R21a). Then:
- on a Narration it starts a Job: the Quantifier reads the Swipe, a Trigger can fire, the Options Step follows when the toggle is on, and the dock is empty when it is off. The Job then writes ahead when a write ahead is due; the writer sees the Draft, not the earlier Swipe;
- on an event Narration it starts a Job: the Quantifier reads the Swipe and can move the player, and no Trigger fires;
- on an Impersonate Input it starts a Job: the Quantifier reads the Swipe, and a Trigger can fire; the Job writes ahead when due, and it holds Send through the write ahead (R24);
- on a typed Input it starts no generation: no Narrator, Quantifier or Options call runs. The Job still holds the Game, Send included, until it ends, because its write ahead may run. The write ahead is the only call that the Job may make: when nothing is due, the Job ends with no call. The Job leaves the dock alone and keeps the failure line, and a write ahead that succeeds does not clear it [rewrite 14; (new scenario: rewrite 46)];
- on the opening Narration it saves the Draft as the active Swipe and starts a Job: the Quantifier reads the Draft, the game rules run and a Trigger can fire, as in the Retry of the opening (R16). The Options Step follows when the toggle is on. The next Continue or Impersonate reads the Draft [rewrite 21; (new scenario: rewrite 45)].

A Stop during the Quantifier keeps the new Swipe. A use that fails before its save adds no Swipe and leaves the Draft unused. A Trigger that fires after a used Draft adds an event Narration, and a request on the used Narration is then refused (R25a). [rewrite 10, 11, 12, 13, 14, 15, 16, 18, 21, 30, 31; story_memory 30, 31, 40; dashboard 4]

**R21a. A Rewrite chat belongs to a Swipe.** A new Swipe starts with an empty chat: a Retry adds a Swipe with an empty chat and makes it active, and a use of a Draft adds a Swipe with an empty chat and marks the Draft used in the old Swipe's chat. A swipe switch shows the chat of the active Swipe and keeps every Swipe's chat; an edit keeps the active Swipe's chat. The Draft prompt of a Swipe holds only the requests and Drafts of that Swipe. A delete of the last Message deletes the chats of all its Swipes, and the Message before it gives its own chats and active Swipe back. A reset deletes the chats of the old Game. A Game switch shows the chat of each Game only while that Game is active. After an Action, the panel of the old Message still shows the chat of its active Swipe, and its requests are refused. The chat is stored, so a new server process shows it again. The model holds one chat per Swipe. It checks the empty new chat, the Used mark on the old Swipe, the chats that a switch and an edit keep, and the chats that a delete gives back. [rewrite 32, 33, 34, 35, 36, 37, 38, 48, 52]

**R21b. Remove acts on the active Swipe's chat.** A remove deletes the named request and every later request of that chat, with their Drafts. Clear chat is a remove of the first request. A remove needs the last Message and an idle Game, and raises the revision. It starts no Job, adds no Swipe, changes no text and keeps the failure line. A remove of an unknown request, or of a request of another Swipe, answers 400 "The request was not removed: Request not found." The model has no remove action, so it does not check this rule. [rewrite 49, 50, 51]

### 2.6 Autoplay

**R22. An Autoplay run holds its Game from its start until it ends, also between two Jobs.** While it holds the Game, every story write is refused with the busy refusal (R25): an Action, a Retry, a swipe switch, an edit, a delete. [autoplay 13, 14, 19, 22, 24, 27]

**R23. What a run starts.** Its Budget is a whole number from 1 to 100. A missing `cycles` field means 10. A Budget of 0, above 100 or not a whole number answers 400 and starts no run, and the answer comes before the busy check. For each Cycle the run starts one Job:
- a Continue, when the last Message is an Input;
- the first offered Option as an Action, when the last Message is a Narration and the Game has an offered set;
- an Impersonate Job, in every other case.

A Trigger that fires in a Continue Job adds its event Narration to the Cycle. A Trigger that fires in an Impersonate Job answers the Input and ends the Cycle. When the Budget is spent, the accept of the run lets go of the Game and the Game is idle. [autoplay 1, 2, 3, 5, 6, 7, 10, 11, 12, 23]

**R23a. A failure ends the run, with two exceptions.** Any Job of the run that ends with a failure line ends the run: a failed narrator call, a failed Impersonate Job, a panic, a contradiction, an event failure, or an accept that cannot read a record. The failure line stays. Two failures do not end it:
- a failed Options Step writes its Options failure and the run goes on;
- a failed Quantifier is not a failure of the Job (R10), so the run plays the whole Budget.

What the Cycle stored depends on the Job. A failed Continue or Option Job stores no Narration and keeps its Input, when the Input was saved before. A failed Impersonate Job stores nothing when it fails before its text save, and keeps its Input when it fails after (R13). A start on a Game that holds an old failure line clears the line. [autoplay 4, 5, 25, 26, 30, 31; failure_display 19]

**R23b. A Stop ends the run.** It does so during a Job and between two Jobs. A run that a Stop ended does not release a run that started after it, and does not start a Job on the Game of that later run. An Action after a Stop between two Jobs keeps its Game from the stopped run. (The model keeps one flag for a run, so it does not tell a stopped run from a new one. A design checks this with its own tests.) [autoplay 8, 9, 19, 28, 29]

**R23c. The run survives a Game switch. A reset or a delete of its Game ends it.** [autoplay 16, 17, 18]

**R23d. While a run holds the Game, the status display shows its progress** (the labels of R7), and the Games list marks the Game as held. [autoplay 15, 21]

## 3. The busy state

**R24. Send is held from the accept of a Job until the Job frees it.** A Job frees Send in one of three ways:
- after the Quantifier and any event Narration have finished with no failure, when Options or the write ahead follow, and only when the Job has saved a Narration (an early free);
- when it ends;
- never, for an `/options` Job: it holds Send until it ends.

A Job whose last write is an Input has saved no Narration, so it never frees Send early: it holds Send through its write ahead and frees it when it ends. These Jobs are an Impersonate Job, the use of a Draft on an Impersonate Input and the use of a Draft on a typed Input. A Job that saved an event Narration has saved a Narration, so an Impersonate Job whose Trigger fired frees Send early. While such a Job writes ahead, a new Action is refused with "Still thinking..." and the status display shows the label of the write ahead.

A Job that fails after its text save keeps Send held until its Options Step has run (R12), and it runs no write ahead. The reason: a new accept clears the failure line, so the Job keeps Send until the line is safe to show. The Stop button stays beside Send while a tail runs, so the player can cancel it. [dashboard 23; options 27; story_memory 19; (new scenario: dashboard 28; new scenario: story_memory 44)]

**R25. A refused request answers 409 with two lines.** The first line is "The Game is busy, so `<the words of the request>`." The second line is "Still thinking...". The refusal writes nothing and starts no Job. The answer carries the revision (R42).

The words of the request come from this table. Each starts with a lower-case letter in the sentence above:

| Request | Words |
|---|---|
| Action | the Action was not sent |
| Retry | the Retry was not started |
| Rewrite request, Another Draft | the Draft was not started |
| show of a Draft | the Draft was not shown |
| use of a Draft | the Draft was not used |
| remove of a request | the request was not removed |
| edit of a Message | the edit was not saved |
| Game settings save | the Game settings were not saved |
| Room change of a Message | the Room was not changed |
| TriggerEvent | the event was not started |
| Stop (fails with 500) | The Generation was not stopped. |
| reset | the Game was not reset |

For a request that this table does not list (Retrigger, the start of an Autoplay run, a delete of a Message, a swipe switch): the words are the design's: one sentence in the form "the `<thing>` was not `<done>`".

**The order of the checks.** The busy refusal comes first, once the form parses. Three requests run another check first: a request that names no Message answers 400, as does a show or a use that names no Draft, a remove that names no request, and a TriggerEvent that names no event; the Budget of an Autoplay run is checked before the busy check; the text check of an Action runs first and can answer a preview. A Game settings save during a Job that holds Send, or during a run, is refused as busy before its Display name check and its preset checks (R26). A request that fails a later check while the Game is idle answers with that failure and no wait line. [screen 3, 17, 41; actions 26; autoplay 10]

**R25a. A request on a Message that is not the last one answers 409.** It applies to every request that acts on the last Message: Retry, Retrigger, TriggerEvent, delete, swipe switch, Room change, Rewrite request, Another Draft, show, use and remove. The first line is "The last Message changed, so `<the words of the request>`." Example: "The last Message changed, so the Draft was not used." The second line is "The page showed a Message that is no longer the last one." The request changes nothing. A request that names no Message answers 400 with one line ending in ": The request names no Message." [screen 19, 26; rewrite 18, 35, 49, 50]

**R26. What is accepted and what is refused.**

| Request | While a Job holds Send, or a run holds the Game | After Send is free, while a tail runs | Idle |
|---|---|---|---|
| Action, `/guide`, `/impersonate`, `/options` (they start a Job) | refused | accepted | accepted |
| A Save of the Game settings | refused | accepted | accepted |
| Start of an Autoplay run | refused | refused | accepted |
| Retry, Retrigger, TriggerEvent, Rewrite request, "Another Draft", use of a Draft, remove of a request | refused | refused | accepted |
| A swipe switch, an edit, a delete of a Message, a Room change | refused | refused | accepted |
| Stop | accepted | accepted | accepted |
| Reset, Game switch, Game create, Game delete | accepted | accepted | accepted |

A Draft Job holds Send like a Narration Job. A Save of the Game settings is also refused while a run holds the Game. The busy refusal comes before the Display name check and the preset checks. A Job reads the settings of its Game once, when it starts. A Save that is accepted during its tail reaches no step of the Job, also no step that has not run yet. The Options Step and the write ahead keep the toggle, the Author's Note, the presets, the Perspective and the Tense that the Job started with, and the prompts carry them. A Save during the Options Step starts no step and cancels none: the step answers, and its set shows. The next Job reads the new settings. [(new scenario: options 32)] The story log renders its Edit, Delete, Retrigger, Previous swipe, Next swipe, Retry, Rewrite and Room change controls disabled during a tail (R33a). The active Game cannot be deleted: the request answers 400 "The Game "`<its Display name>`" was not deleted: Cannot delete the active game." A delete of another Game answers success. [(new scenario: options 32); actions 30; autoplay 13, 14, 32; screen 3, 38; story_memory 19; dashboard 23; games 14, 18, 20]

**R27. A Stop ends every Job and the run of the target Game at once.** The Game is then idle with no failure line. A Stop of an idle Game clears its failure line. What the Job saved before the Stop stays, and nothing else is stored. The answer of a Stop is "reset" (§5a). A Stop acts on the request's named Game (or the Initial Game when none is named) only. The Job of another Game goes on: the player opens or names that Game and presses Stop there. [dashboard 4, 16; autoplay 8, 9; (new scenario: games 54)]

| Where the Job was held | Records after the Stop |
|---|---|
| the narrator call of an Action or an Impersonate | no Message of the Job |
| the story memory writer before the narrator call | no Message of the Job |
| the Quantifier of a Narration | the Input and the Narration, without the room that the Quantifier would give, and no event Narration |
| the Quantifier of an Impersonate | the Input, no Narration |
| the event narrator call | any earlier Messages stay, no event Narration |
| the Quantifier that reads an event Narration | the Input, the Narration and the event Narration, with the Trigger fired |
| the Objective check | the same as for the Quantifier beside it: no reading and no Objective done. A Stop ends both calls |
| the Options call | the Input, the Narration and the room that the Quantifier gave |
| the story memory writer of the write ahead | the Input, the Narration and the room; no memory entry of the held call |
| the Draft call | the request, no Draft |
| the story memory writer of a Draft Job | the request, no Draft, and the entries of the calls before it |
| the Quantifier of a used Draft | the new Swipe, the Draft marked used |

**R27a. A Stop that cannot read the dock answers 500 and the Job goes on.** A Stop reads the dock first, before it ends anything. When that read fails, the Stop leaves the Game and any Job as they were. This also holds on an idle Game: the answer is 500 and the failure line stays. The first line of the body is "The Generation was not stopped." The status display still shows the Step of the Job. When the Job's model answer arrives, the Job saves its Narration and the Game is idle. (The model shows it as a step that changes nothing.) [dashboard 8]

**R28. A Stop or a failure before the text save gives the Action back.** The Action goes back into the Action box, but only when the box is empty. Text that the player typed meanwhile stays, and the given-back Action is then lost. The sent Action shows nowhere else. The Action of a `/options` or `/guide` request is given back like any other Action. It is also given back when an `/options` Job fails only in its Options call: the dock then shows the Options failure and the Action comes back. The page keeps the unsaved Action of each Game apart, and a switch to another Game neither drops it nor gives it back on the wrong Game. A screen load that comes before the Stop answers keeps the Action. [browser_dashboard 54, 55, 57, 58, 60, 61; (new scenario: browser_dashboard 71, 72)]

**R29. The late answer of a stopped Job changes nothing.** It stores no text and moves no Role's health. The next Job saves its own text. A reset or a delete of the Game has the same effect on the Job of that Game, at every Step: the late answer of a Quantifier call or an Options call leaves the new Game as the reset made it, with no room, no Character, no set and no Options failure from the old Job. A live tail Job's failed call does move the health of its Role. [dashboard 5; failure_display 22; rewrite 29; reset 3; (new scenario: reset 8)]

**R30. A Job writes only to its own Game.** The Job goes on when the player switches the Initial Game or opens another Game in a tab. A reset of the Game while a Job holds it leaves a new Game with its opening Narration only. A delete of another Game while a Job holds it answers success, and the Job's end leaves other Games idle. [games 14, 20; reset 3; autoplay 16]

**R31. A request naming a gone Game is refused.** A browser tab opens one Game and may name it via `X-Chronicler-Game` (or `?game=`). When the named Game does not exist in storage (for example, deleted or reset by another tab, or an invalid id), the answer is 409. The first line is "The Game is gone, so `<the words of the request>`." The second line is "The request named a Game that does not exist." Nothing is written, the revision does not move, and a Stop of another Game does not happen. A header that names no Game is refused the same way. A reset that this tab sent also makes the old Game id gone until the tab's next load switches to the replacement Game. A refused send keeps the typed text in the Action box. [screen 4, 5, 7; browser_dashboard 31, 49]

**R31a. A request that carries no Game name acts on the Initial Game.** A request whose `X-Chronicler-Game` header is absent and whose `game` query is absent or empty acts on the stored Initial Game (or the newest saved Game when unset); an `X-Chronicler-Game` header that is present but empty or invalid is refused with 409 as in R31. [screen 6] (The model's requests all name their Game, so the model does not hold this.)

**R31b. With no stored Game, every Game-bound request without a named Game answers 400 and its body holds "No active game".** [screen 27]

**R32. The status display shows one state.**

| State | When |
|---|---|
| Autoplay (progress) | a run holds the Game |
| step label (thinking) | a Job holds Send |
| failed (the failure line) | no Job holds Send, no run holds the Game, and the Game has a failure line (also while a tail runs) |
| step label of the tail (thinking) | only a tail runs and there is no failure line |
| Ready (idle) | nothing holds the Game and there is no failure line |

A read of the status that races with a new accept never answers Ready: a failed or busy Game never shows as idle. A second Job that fails while an earlier Job's tail runs shows its failure line at once, with Send enabled beside Stop and no pending row. A status display that cannot read its Game answers the missing-data line "The data for this request is missing: the game." and is not idle. With no Initial Game, the status display answers Ready. [dashboard 1, 9, 10, 24, 25; autoplay 15; failure_display 5]

**R32a. The debug read of the busy state.** It answers true while a Job or a run holds the Game, also during a tail and between two Jobs of a run, and false otherwise. The debug state reports Busy (with the Step, when a Job runs), Failed or Idle. [dashboard 3, 6; autoplay 15]

**R33. The action controls follow the busy state.** While a Job holds Send, Stop replaces Send, and More actions and Autoplay are disabled. While a run holds the Game, Send and Autoplay are disabled and Stop is present. While a tail runs, Send and More actions are enabled beside Stop, and Autoplay is disabled. More actions then offers the Action requests only: the Retry-like requests of the story log stay disabled (R26). While a Draft Job runs, Stop replaces Send. A Game with a failure line is not busy: its controls are enabled. With no Initial Game, or when the status cannot be read, the controls are enabled. [dashboard 11, 12, 13, 14, 15, 17, 22, 23; autoplay 27]

**R33a. The other controls of the screen follow the busy state.** While a Job or a run holds the Game, the story log's Edit, Delete, Retrigger, Previous swipe, Next swipe, Retry, Rewrite and Room change controls are disabled. While a Job holds Send or a run holds the Game, the Game settings form shows Save disabled, with the reason. After Send frees during a tail, Save is enabled. The dock shows the stored set only while Send is free: it shows no offered set while a Job holds Send or a run holds the Game, and shows the offered set during a tail. Its controls are never disabled, and a stored Options failure shows also while Send is held. [actions 30; autoplay 20, 21, 22, 24; dashboard 3, 18; story_memory 19]

## 4. The failure line and the failure messages

**R34. A Game has at most one failure line.** A Job's end writes it, and a request that fails at its accept writes it (R37, last paragraph). A status read of a Game that cannot be read shows the missing-data line without a stored line (R32). The failure line shows on the status display until it is cleared. [failure_display 5, 15; dashboard 1, 9]

**R35. What clears the failure line, and only this:**
- the accept of a Job that starts a generation (also an Action that is accepted during another Job's tail);
- the start of an Autoplay run;
- a Stop;
- a swipe switch;
- a delete of the last Message (new scenario: story_log 27);
- a reset of the Game.

These six events clear the line, and no other event does. The use of a Draft on a typed Input starts no generation and does not clear the line (R21). A removed Game has no line to clear. The end of a Job does not clear it, and the end of a Job that succeeds does not clear a line that another Job wrote. A Job that writes a failure line replaces the line on the status display, whichever Job wrote last. A failure with a line in the tail of an earlier Job, a panic included, writes its line after a newer Job's accept: the line shows when the newer Job ends, and that end does not clear it. A swipe switch, a delete of a Message and a Stop also clear the Options failure and a delete also empties the dock. [dashboard 16, 24, 25; swipe_switch 5; autoplay 30; options 3, 6; (new scenario: failure_display 26; story_log 27)]

**R35a. The status display marks how the last Job of a Game ended.** Each Game carries an in-memory mark (`done`, `failed`, `stopped`, or cleared). A Job that ends normally writes `done`, unless a failure already marked the Game or a newer Job was accepted meanwhile. A Job that fails, an `/options` Job whose Options call fails, and a failure line written at accept all write `failed`, also when the failure line could not be saved. A Stop writes `stopped` when a Job or a run was running and clears the mark when the Game was idle. The other five events of R35, as well as the start of each later Cycle's Job in an Autoplay run, clear the mark. [dashboard 29; browser_dashboard 54, 70, 72]

**R36. A line that a failed Job wrote while the Job still holds Send is not shown as "failed".** The status shows the step label until Send is free. Then it shows the failure line. [options 27; dashboard 25]

**R37. Which failure shows which line.** Each failure kind has its own clamped line. The raw text of the failure is only inside the disclosure of the status display, never in the line. Where a scenario fixes the words, the table gives them. For every other failure the words are the design's: one short line, with the raw text in the disclosure.

| Failure | Line | Stored text | Action back |
|---|---|---|---|
| The provider answers 401 or 403 | "The API key was refused. Check it in Settings." | none | yes |
| The provider answers 402 | "The provider reports no credit left." | none | yes |
| The provider answers 429 | "Too many requests. Wait a moment and try again." | none | yes |
| The call runs past the Call timeout (§5a) | "The language model took too long to answer." | none | yes |
| The event Narration fails | "The event narration failed." | the Narration stays | no |
| The engine panics | "The engine failed with an internal error." (it does not name the Action) | what was saved before stays | when before the text save |
| A record cannot be read | "The data for this request is missing: `<record>`." The line names the record that the failed read used: at the accept (500, no Job) the game, the persona, the story or the start state; inside a Step (the Job ends with the line) the game, the persona, the settings, the story, the start state, the saved state, the world, or the preset | as saved (R9) | when before the text save |
| The model call fails (unnamed) | the line for an unnamed failure | none | yes |
| The model's answer is empty | the empty-answer line | none | yes |
| The answer is not readable | the unreadable-answer line | none | yes |
| The model spent its token budget before it wrote an answer | the spent-token-budget line, with no instruction | none | yes |
| The prompt is too long for the connection | the prompt-too-long line | none | yes |
| The Narrator's connection has no API key | "No key: `<Connection>` (set in Settings).", or "No key: `<Connection>` (export `<variable>`)." for a Connection at its default address. `<Connection>` is the display name of the Connection of the call, or its identifier when it has no name (§5a) | none | yes |
| A Room that does not exist | the line for the failure | none | yes |
| The storage cannot save the text | the save-failed line | none | yes |
| The state update contradicts the World, or the storage refuses the write of the player's place or the Characters | the contradiction line (not the save-failed line) | the text stays | no |

Each of the last nine lines has its own words, and no two are the same line (the words are the design's). 
A failed request that starts no Job, because a read at its accept fails (the Game record with its settings, the persona, the story or the start state), answers 500 with the missing-data line, and the Game shows the same line. A Rewrite request of this kind writes nothing in the Rewrite chat (R20). [failure_display 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 25; actions 21, 23; rewrite 26; options 23]

**R38. A failure line that cannot be saved leaves the Game idle with no failure line.** The mark of R35a still records `failed`, so the client still gives the Action back when it never reached its text save. This is the one allowed silent end: the engine has nowhere to put the line. [failure_display 18; (new scenario: browser_dashboard 70)]

**R39. A failed call moves the health of its Role.** There are six Roles. The Narrator is Degraded after an error or an empty answer and Healthy after the next good answer. The Quantifier is Degraded when its answer is unusable and Healthy again after a usable reading. The Objective check is Degraded when a call of it fails after exhausting retries, and Healthy after the next usable answer; a check that reaches no model, for example without an API key, moves no health. The Options Role follows its Options Step. The Trigger Role is Degraded when its newest attempt carries an error. Every event call is a Trigger call, a Retrigger and a TriggerEvent included: it moves the Trigger Role and never the Narrator. Only a failed model call moves the health of its Role. A failed save, for example of an event Narration, moves none. The Story memory Role is Degraded when a story memory writer call fails after exhausting retries.

The health of a Role is read from its newest recorded call, covers every Game and survives a new server process. The failure banner names each Degraded Role with its failure effect, with a dismiss control for that Role and that failed call, and says that role health covers every Game. It clears when the Role recovers. Its Details disclosure lists each Role with the connection and the model of its newest attempt, and marks only the Degraded ones. A failed save of the call record keeps the Job's original failure line.

The trace check of the model compares no health. The fields `degraded` and `checkFailed` of a log only choose the health that the model takes, and a log that reports `checkFailed` false passes whatever the check did. A Step that ends with a failure line keeps the model's health, though the engine records the calls that ran. The scenario suite of the engine asserts the health and the two fields.

A write ahead that fails keeps the Narration, leaves the Game idle and shows no failure line. Only the banner names the Story memory. The next Job writes ahead again from the failed call's first Message. [failure_display 1, 2, 3, 8, 21, 24; dashboard 5; story_memory 23, 26] (The model holds the Story memory Role because the write ahead is a Step. It does not hold the Trigger Role.)

**R40. A panic ends its Job with the internal-error line.** It frees Send and the Game, also inside an Autoplay run. It happens at any Step, also in the tail of a Job. What the Job saved before stays: a panic after the text save keeps the saved text and writes the internal-error line, and the Action is not given back. At the Write Step the model shows it as the failure kind "Internal" of that Step. [failure_display 19; (new scenario: failure_display 27)]

## 5. Screen sync as far as the busy state shows

**R41. Every change of the busy state raises the revision.** That means: the accept of a Job, a Job that reaches its first Step, a Job that ends, a Stop, the start of an Autoplay run, the end of a run, also for a Game other than the stored Initial Game (or open in another tab). A committed write to a Rewrite chat also raises it. A save that fails leaves it. The answer of `GET /changes` holds a server id (the same in every answer of one server process) and the revision, which starts again in a new process. [changes 2, 5, 6, 7, 8; rewrite 44]

**R42. Every answer to a request carries the revision of the engine after its write.** A success, a refusal and a failure all carry it. A refusal carries the current revision and does not move it. [screen 1, 2, 3]

**R43. A late answer of a stopped Job and a refusal do not move the revision.** (inferred from R29 and R25: nothing was written.)

## 5a. What the engine asks other parts

Seven things that a Job needs sit outside the busy state. The engine does not decide them and this spec gives no rule for them. For each, the engine puts a question to another part of the system. It acts on the answer as the table says. The last column is what the player sees today, so that a part can keep it. A design keeps the question and the action of the engine.

| # | The engine asks | The engine then | What the player sees today |
|---|---|---|---|
| Q1 | After a Job saved its text: is a write ahead due, and for which Messages? | When one is due, it runs the write ahead as the last Step, shows "Writing the story memory…", accepts a Stop, and frees Send when the Job saved a Narration (R4, R7, R24). A Job whose last write is an Input holds Send through it. When none is due, it still enters the write-ahead Step while checking the part, makes no model call, and then ends the Job. | The part plans the history cut for each call that may come next. It takes the call whose cut keeps the fewest Messages, and writes for the Messages that this cut leaves out. When no Message leaves, nothing is due. No number of Messages is fixed. [story_memory 18, 25, 33, 34] |
| Q2 | Before a narrator call or a Draft call: must the history be cut, and which Messages leave it? | It writes the story memory for those Messages first, under the label "Writing the story memory…", and then makes the call (R20, R27). When none leaves, it makes the call at once. | The cut is sized from the history size of the Connection of the call. [story_memory 1, 2, 9, 13, 17, 29] |
| Q3 | What text does this model call send? The engine names the kind of call (Narration, Impersonate, event, Retry, Retrigger, Draft), the Game, the Message and the Game settings that the Job read (R26). | It sends the text that the part gives, as it is. A failure of the part is a failure of the call. | The part writes the prompts. A Retry of a Narration sends the Input of the first call again. An event call and a Retrigger send the earlier Narration and the direction of the Trigger; a TriggerEvent sends the story up to the named Message and the direction of the manual Trigger. An Impersonate call sends its direction. A Draft call sends an empty Input and the request. [story_memory 17; rewrite 21] |
| Q4 | How long may a model call run? | The engine sets no timer. When the part reports that a call ran past its Call timeout, the engine ends the Job with the timeout line (R37), and the Role of the call is Degraded (R39). | The Call timeout is a setting of each Connection. Its default is 180 seconds. [failure_display 25] |
| Q5 | What does the transport write for an accepted Stop? | The engine reports that the Stop was accepted. The transport writes the word "reset" (R27). The refusal of R27a is the engine's. | The body is "reset". [dashboard 4, 16; games 54] |
| Q6 | May a Retry add one more Swipe to this Message? | It adds the Swipe and starts the Job (R14). When the store refuses to save, the Job fails as a failed save (R8). | No Message has a most number of Swipes, and no Retry is refused for it. |
| Q7 | Which Connection does this call use: its display name, its identifier and where its key is set? | It puts the display name, or the identifier when the Connection has no name, into the missing-key line (R37). | The line says "No key: `<Connection>` (set in Settings)." or, at the default address, "No key: `<Connection>` (export `<variable>`)." [failure_display 12] |

## 6. Resolved questions

Earlier versions of this spec listed 15 conflicts and gaps between the scenarios (G1 to G15). The owner answered all of them. Version 4 adds G16 to G34, the 19 gaps that three blind designs found, and G35 to G38, four places where this spec disagreed with newer scenarios. G39 and G40 came later, from checks of the engine. For these 25 the answer is the behaviour of the engine today, because the port keeps what the player sees. The answers are requirements above. No question is open. The table tells you where each answer stands. The model builds every answer that changes an order of steps or a state that it holds: G28, G32, G33, G34, G35, G38 and G39. The other answers of G16 to G39 change no step or state of the model, or sit outside it. The model does not build G6.

| Question (old number) | Answer | Where |
|---|---|---|
| G1: a failure line that an earlier Job's tail writes after a newer Job's accept | It shows when the newer Job ends. The end of the newer Job does not clear it. | R35, R36 |
| G2: a failure line that cannot be saved | Keep the silent end. The Action still comes back. | R38 |
| G3: the given-back Action when the box holds new text | The sent Action is lost. The new text stays. | R28 |
| G4: a panic after the text save | The saved text stays. The internal-error line shows, also for a panic in the tail. | R40 |
| G5: the Retry of the opening, the Retry of an event Narration and the use of a Draft on the opening | Each runs the Quantifier. The opening can move the player, change the Characters and fire a Trigger. An event Narration can move the player and fires no Trigger. The Options Step follows when the toggle is on. | R14, R16, R19, R21 |
| G6: the note under a Narration that the model cut | Out of scope of this spec. A separate issue covers it. | §7 |
| G7: a Save of the Game settings during the Options Step | The step goes on and its set shows. The Job keeps the settings it started with. | R26 |
| G8: a Stop of the Job of a Game that is not active | A Stop acts on the named Game only. The player opens or names that Game and presses Stop there. | R27 |
| G9: a late answer after a reset | It changes nothing of the new Game, at every Step. | R29 |
| G10: the Options failure and the failure line | The Options failure shows in the dock and the failure banner only. A record that cannot be read in an `/options` Job writes the line. | R18, R19 |
| G11: when Send frees | After no failure, it frees early. A Job that failed keeps Send through its Options Step and writes nothing ahead. | R12, R24 |
| G12: Options that arrive after a newer accept | They are kept until a newer Narration saves or a newer `/options` set drops them. A late set shows only if the newer Job ends before its Narration saves; a late failure shows while Send is held. | R19a |
| G13: the Quantifier and Options after a Retrigger, and the effect of a delete | A Retrigger runs both. A delete clears the failure line, the Options failure and the set. | R17, R19, R35 |
| G14: a Draft used on a typed Input and the failure line | The line stays. | R21, R35 |
| G15: the Action of an `/options` or `/guide` request that fails or stops | It comes back, also when only the Options call failed. | R28 |
| G16: a failed Impersonate Job: "stores nothing" (R13) or keeps the Input (R9)? | Both hold, by the place of the failure. A failure before the text save stores nothing and gives the Action back. A failure after it keeps the Input. A failed Quantifier is no failure of the Job, so a saved Input stays and no line is written. | R9, R13, R23a |
| G17: when is a write ahead due? | The engine does not know. It asks the story memory part (Q1). It keeps the Step, the label, and Send free after a saved Narration (R24). | §5a Q1, R4 |
| G18: when must the history be cut before a call? | The engine does not know. It asks the story memory part (Q2). It writes the memory for the Messages that leave, then calls. | §5a Q2, R4, R20 |
| G19: what is "a story with no text" for `/options`? | A Game in which no Message's active Swipe holds text. It answers 400 "No scene to generate options for yet". A Game whose opening has text may offer Options. | R18 |
| G20: where does the Connection name of the missing-key line come from? | From the settings: the display name of the Connection of the call, or its identifier. The line says where to set the key, or the variable at the default address. | R37, §5a Q7 |
| G21: a missing Options Agent, a failed Options call, an empty set | The Options Step tells the missing Agent from the failed call, with two words. An answer with no readable option is a failed call. A failure empties the set, shows the Options failure in the dock and leaves the status Ready. | R18, R19 |
| G22: what text does a Retry, a Retrigger or an event call send? | The engine does not know. It asks the part that writes the prompts (Q3). It sends the text that the part gives. | §5a Q3 |
| G23: who ends a model call that runs too long, and when? | The part that calls the model, at the Call timeout of the Connection (default 180 seconds). The engine ends the Job with the timeout line and has no timer. | R37, §5a Q4 |
| G24: what does an accepted Stop return? | The engine reports "accepted". The transport writes "reset". | R27, §5a Q5 |
| G25: a Rewrite request whose start state cannot be read | 500 with the missing-data line for the start state, the line as failure line, no Job, no model call, nothing in the chat. | R20, R37 |
| G26: a failed event call: no fire, Role Degraded, does the Job go on? | No event Message and the Narration stays. The Trigger Role is Degraded. The Options Step runs when the toggle is on. Nothing is written ahead. | R11, R12, R39 |
| G27: the kind of a storage error when the player's place or the Characters are written | The contradiction line. The saved text stays. | R9, R37 |
| G28: does a failed save in the event Step degrade the Narrator? | No. Only a failed model call moves the health of its Role, and an event call is a Trigger call. A failed save writes the event line and moves no Role. | R11, R39 |
| G29: the Autoplay label between two Jobs | The finished Cycles plus one. A Cycle is finished when its Narration is saved. | R7, R23d |
| G30: is there a most number of Swipes? | No. The engine asks the part that stores Swipes (Q6), and none refuses today. | R14, §5a Q6 |
| G31: does the health of a Role survive a new server process? | Yes. It is read from the newest recorded call of the Role, and it covers every Game. | R39 |
| G32: may an older unused Draft of the last Message be used? | Yes. Any unused Draft in the chat of the active Swipe of the last Message may be used. Only a show is limited to the last request. A used Draft is refused. | R20b, R21 |
| G33: a Stop of an idle Game whose dock cannot be read | It answers 500 and changes nothing, also on an idle Game. The failure line stays. | R27a |
| G34: a Save of the Game settings during a run: which check comes first? | The busy refusal (409), before the Display name check and the preset checks. | R25, R26 |
| G35: the use of a Draft on a typed Input (R21, R35 said "starts no Job") | It starts no generation but holds the Game, Send included, for a write ahead that may run. It keeps the line and the dock. | R1, R21, R35 |
| G36: a read of the World that fails after the narrator call (R9) | The line names the world. The Narration stays, and the Input when the Action typed one. | R9 |
| G37: a Save during the tail (R26) and the prompts (§7) | A Job reads the Game settings once, at its accept. A Save reaches no step of the Job. The prompts carry the settings of the accept. | R26, §7 |
| G38: what clears the failure line (R35) | Six events: the accept of a Job that starts a generation, the start of a run, a Stop, a swipe switch, a delete of the last Message, a reset. The last Job that writes a line replaces the line. | R35 |
| G39: when does a Job free Send early (R24)? | Only after a Narration was saved. A Job whose last write is an Input (an Impersonate Job, a used Draft on an Impersonate Input or on a typed Input) holds Send through its write ahead and frees it when it ends. An event Narration counts as a Narration. | R4, R13, R21, R24, §5a Q1 |
| G40: a read that fails at the accept, or inside a Step (R9, R18, R37) | At the accept, a failed read of the Game record (with its settings), the persona, the story or the start state answers 500 with the missing-data line naming that record, and starts no Job. Inside a Step, a failed read ends the accepted Job with the line naming the record that Step read. The settings line of an `/options` Job comes from the Options Step (options 23). | R9, R18, R37 |

## 7. Out of scope

- The words of a failure line that no scenario fixes (R37) and of a request outside the tables of R25. The design chooses them.
- How the Job is built: threads, tasks, mutual exclusion, storage transactions.
- The writing of the prompts, the story memory writer's content, the Quantifier's reading, the Trigger rules and the rooms. Only their order and their outcome (Healthy or Degraded, fires or not) matter here. One thing about the prompts does matter: a Job gives its prompts the Game settings that it read at its accept (R26).
- The history cut and the story memory entries. The model holds the write ahead as one Step. §5a lists the questions that the engine puts about them.
- The one-line note under a Narration that the model cut at its token limit. A separate issue covers it, and it does not touch the busy state.
- A Game that holds two server processes at once, and the order of mutual exclusion in the engine. A second server on the same save is not a case of this spec.
- Text check of the Action before it is sent.
- Pruning of call records.
- The Trigger Role as a state of the model: R39 states it, the model does not hold it.
- The statuses 405, 415 and 422 of a malformed request, and the 403 of a form from another site.
- That the Initial Game names a stored Game. The model checks only that a removed Game holds no Job and no run (`GoneGameHoldsNothing`).
