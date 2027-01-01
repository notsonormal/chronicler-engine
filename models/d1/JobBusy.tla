---------------------------- MODULE JobBusy ----------------------------
(***************************************************************************)
(* Spec-level model of the Job and the busy state of Chronicler.           *)
(*                                                                         *)
(* States are what a spec scenario can observe: the story, the dock, the   *)
(* failure line, the Action box, the Rewrite chat of each Swipe, the      *)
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
    MaxSwipes,   \* the most Swipes per Message (Seq(1..MaxSwipes))
    Budget,      \* the Budget of an Autoplay run; 0 means no runs
    KindsOn,     \* which requests the person sends
    Faults,      \* which failures the model may cause ("Memory": a failed write ahead; "StopFail": a Stop that
                 \* cannot read the dock; "Check": a failed Objective check, only in the configs that check
                 \* its Role, because the health of one more Role doubles the states)
    WaChoices,   \* {FALSE}, or BOOLEAN when the write ahead after a Narration is in the run
    ToggleInit,  \* the starting values of the Options toggle of a Game
    GameOps      \* which Game changes the person makes: "Switch", "Reset", "Delete"

SendVariants == {"typed", "cont", "guide", "imp", "opts"}
OtherKinds   == {"Retry", "Retrigger", "TriggerEvent", "Draft", "DraftAgain", "Use", "Run", "Save", "Swipe", "Delete", "Edit"}
FailKinds    == {"Call", "Empty", "Room", "Save", "Missing",
                 "Contradiction", "Event", "Internal"}
MsgKinds     == {"Input", "Imp", "Narr", "Event"}
Roles        == {"Narrator", "Quantifier", "ObjectiveCheck", "Options", "Memory"}
Stamps       == 1 .. MaxJobs

ASSUME /\ KindsOn \subseteq (SendVariants \cup OtherKinds)
       /\ Faults \subseteq (FailKinds \cup {"LineLost", "Memory", "StopFail", "Check"})
       /\ GameOps \subseteq {"Switch", "Reset", "Delete"}
       /\ JobGames \subseteq Games /\ Cardinality(Games) <= 2

VARIABLES
    G,        \* per Game: what the screen of that Game shows (record below)
    jb,       \* per stamp: the Job that was accepted n-th
    late,     \* stamps of stopped Jobs whose model answer is still to come
    health,   \* per Role: "ok" or "bad" (the failure banner)
    active,   \* the stored initial Game
    page,     \* the Game that the open dashboard page shows; its requests name it.
              \* "stale" after a reset or a create that this page sent, until the next load.
    next      \* the stamp of the next Job

vars == <<G, jb, late, health, active, page, next>>

(***************************************************************************)
(* Game record                                                              *)
(*  story    the kinds of the Messages, oldest first. Starts with the       *)
(*           opening Narration, which a Game never loses.                   *)
(*  swipes   the number of Swipes of each Message, oldest first (same       *)
(*           length as story)                                               *)
(*  analysed the active Swipe of the last Message holds the state that      *)
(*           the analysis wrote (a room can show on it)                     *)
(*  evCtx    the story log offers Retrigger on the last Message             *)
(*  dockSet  the offered set in the dock: 0 is none, n is the set that      *)
(*           the Job with stamp n made                                      *)
(*  dockFail the dock shows the Options failure in place of the strip       *)
(*  toggle   "Generate options after each narration"                        *)
(*  failure  the failure line of the status display, or "none"              *)
(*  lastJobEnd how the last Job ended: "none", "done", "failed", "stopped" *)
(*  box      the Action box: "empty", "new" (text of the person) or         *)
(*           "sent" (the Action that a failed or stopped Job gave back)     *)
(*  chats    the Rewrite chat of each Swipe, per Message oldest first:     *)
(*           chats[i][j] belongs to Swipe j of Message i (same length as    *)
(*           swipes[i]). "none", "noDraft" (the last request has no Draft), *)
(*           "draft" (it has a shown Draft) or "used" (that Draft is a     *)
(*           Swipe). The model tracks one chat state per Swipe, not the    *)
(*           individual requests of a chat.                                *)
(*  actives  the active Swipe index of each Message, oldest first (same   *)
(*           length as story)                                              *)
(*  narr     the stamp of the Job that saved the newest Narration           *)
(*  run      "off" or "on": an Autoplay run holds the Game                  *)
(*  cycles   the Cycles that the run completed                              *)
(*  exists   the Game is stored                                             *)
(***************************************************************************)
FreshGame(t) == [story |-> <<"Narr">>, swipes |-> <<1>>, analysed |-> TRUE, evCtx |-> FALSE,
                 dockSet |-> 0, dockFail |-> FALSE, toggle |-> t, failure |-> "none",
                 lastJobEnd |-> "none", box |-> "empty", chats |-> << <<"none">> >>,
                 actives |-> <<1>>, narr |-> 0, run |-> "off", cycles |-> 0, exists |-> TRUE]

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
\* Send frees early only after a Narration was saved (R24). A Job whose last write is an Input
\* (an Impersonate Job, the use of a Draft on an Impersonate Input or on a typed Input) never
\* frees it early: it holds Send through its write ahead. A Job that saved an event Narration
\* has saved a Narration.
\* [docs/specs/rewrite.md] SCENARIO: 46  (new scenario: story_memory 44)
HoldsSend(j) == \/ j.step \in {"Write", "Quantify", "Event"}
             \/ j.kind = "Opts"
             \/ j.fail # "none"
             \/ (j.step = "WriteAhead" /\ ~j.narr)
Front(g)  == {s \in Jobs(g) : HoldsSend(jb[s])}
TailJobs(g)   == Jobs(g) \ Front(g)
RunOn(g)  == G[g].run = "on"
SendHeld(g) == Front(g) # {} \/ RunOn(g)
Busy(g)       == Jobs(g) # {} \/ RunOn(g)
Last(g)   == G[g].story[Len(G[g].story)]
\* the Rewrite chat of the active Swipe of the last Message
Chat(g)   == G[g].chats[Len(G[g].story)][G[g].actives[Len(G[g].story)]]
\* the number of Swipes of the last Message
LastSwipes(g) == G[g].swipes[Len(G[g].story)]
\* Add Messages to a story; each new Message has one Swipe, active Swipe 1, and an empty chat.
AddMsgs(ng, ks) == [ng EXCEPT !.story = @ \o ks,
                               !.swipes = @ \o [i \in 1 .. Len(ks) |-> 1],
                               !.chats = @ \o [i \in 1 .. Len(ks) |-> <<"none">>],
                               !.actives = @ \o [i \in 1 .. Len(ks) |-> 1]]
\* Add a Swipe to the last Message. The new Swipe has an empty chat and becomes active.
IncSwipes(ng) == [ng EXCEPT !.swipes = [@ EXCEPT ![Len(ng.story)] = @ + 1],
                              !.chats = [@ EXCEPT ![Len(ng.story)] = Append(@, "none")],
                              !.actives = [@ EXCEPT ![Len(ng.story)] = ng.swipes[Len(ng.story)] + 1]]
\* Set the chat of the active Swipe of the last Message.
SetChat(ng, c) == [ng EXCEPT !.chats = [@ EXCEPT ![Len(ng.story)][ng.actives[Len(ng.story)]] = c]]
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

HasNewerJob(s, g) == \E t \in Stamps : t > s /\ jb[t].g = g /\ jb[t].st # "new"

\* The end of a Job, written to its own Game only.
\* [docs/specs/failure_display.md] SCENARIO: 5, 18, 19  [docs/specs/browser_dashboard.md] SCENARIO: 54, 55, 58
\* [docs/specs/autoplay.md] SCENARIO: 4, 31
FinishGame(s, j, ng, lost) ==
    [ng EXCEPT
        !.failure    = IF j.fail # "none" /\ ~lost THEN j.fail ELSE ng.failure,
        !.lastJobEnd = IF j.fail # "none" THEN "failed"
                       ELSE IF ng.lastJobEnd # "failed" /\ ~HasNewerJob(s, j.g) THEN "done"
                       ELSE ng.lastJobEnd,
        !.box        = IF j.fail # "none" /\ j.fromBox /\ ~j.saved /\ ng.box = "empty"
                       THEN "sent" ELSE ng.box,
        !.run        = IF j.run /\ j.fail # "none" THEN "off" ELSE ng.run,
        !.cycles     = IF j.run /\ j.fail = "none"
                          /\ ng.story[Len(ng.story)] \in {"Narr", "Event"}
                       THEN ng.cycles + 1 ELSE ng.cycles]

\* Store the new state of a Job and of its Game, or end the Job.
Settle(s, j2, ng, lost) ==
    LET g == j2.g IN
    IF j2.step # Done
    THEN /\ jb' = [jb EXCEPT ![s] = j2]
         /\ G'  = [G EXCEPT ![g] = ng]
    ELSE /\ jb' = [jb EXCEPT ![s] = [j2 EXCEPT !.st = "done"]]
         /\ G'  = [G EXCEPT ![g] = FinishGame(s, j2, ng, lost)]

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
\* A request of an open tab reaches the Game that it names, as long as that Game exists.
PageReq(g) == /\ g \in Games /\ G[g].exists

TypingOn(g) ==  \* [docs/specs/browser_dashboard.md] SCENARIO: 55, 60
    /\ G[g].exists
    /\ G' = [G EXCEPT ![g].box = "new"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

Typing == \E g \in Games : TypingOn(g)

PageLoad ==  \* the screen load shows a named existing Game (or active)
    /\ page # active
    /\ page' = active
    /\ UNCHANGED <<G, jb, late, health, active, next>>

StaleRefusedOn(g) ==  \* 409 "The Game is gone ..." and nothing is written
    \* [docs/specs/screen.md] SCENARIO: 4, 7  [docs/specs/browser_dashboard.md] SCENARIO: 31, 49
    /\ \/ g \notin Games
       \/ (g \in Games /\ ~G[g].exists)
    /\ UNCHANGED <<G, jb, late, health, active, page, next>>

StaleRefused == StaleRefusedOn(page) \/ \E g \in Games : StaleRefusedOn(g)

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
                      ![g].lastJobEnd = "none",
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
    /\ G' = [G EXCEPT ![g].failure = "Missing", ![g].lastJobEnd = "failed"]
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
    /\ LastSwipes(g) < MaxSwipes
    /\ Len(G[g].story) + 1 <= MaxMsgs
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = MkJob(g, "Retry", step, FALSE, FALSE, FALSE, lk, fire, FALSE, wa)]
    /\ G' = [G EXCEPT ![g].failure = "none", ![g].lastJobEnd = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* Retrigger: write the event Narration again from the stored event record.
\* After its event Narration the Quantifier runs; the Options Step follows when the toggle is on.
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
    /\ G' = [G EXCEPT ![g].failure = "none", ![g].lastJobEnd = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* TriggerEvent: write an event Narration for a ready manual event.
\* Allowed after any non-Input Message, including an event Narration.
\* After its event Narration the Quantifier runs; the Options Step follows when the toggle is on.
TriggerEventAccept(g) ==
    /\ "TriggerEvent" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ next <= MaxJobs
    /\ Last(g) # "Input"
    /\ Len(G[g].story) + 1 <= MaxMsgs
    /\ \E wa \in WaChoices :
         jb' = [jb EXCEPT ![next] = MkJob(g, "TriggerEvent", "Event", FALSE, FALSE, FALSE, Last(g), FALSE, TRUE, wa)]
    /\ G' = [G EXCEPT ![g].failure = "none", ![g].lastJobEnd = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* A Draft Job: a request in the Rewrite chat, or "Another Draft" for the last request.
\* A new request does not take an unused Draft of the chat away: until the new Draft is written, the chat
\* still holds the unused Draft, and a failed or stopped Draft Job leaves it usable (R20b, R21).
\* [docs/specs/rewrite.md] SCENARIO: 1, 22, 23, 27, 29, 42, 43  [docs/specs/dashboard.md] SCENARIO: 22
DraftAccept(g, again) ==
    /\ (IF again THEN "DraftAgain" ELSE "Draft") \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ next <= MaxJobs
    /\ again => Chat(g) # "none"
    /\ jb' = [jb EXCEPT ![next] = MkJob(g, "Draft", "Write", FALSE, FALSE, FALSE, Last(g), FALSE, FALSE, FALSE)]
    /\ G' = [G EXCEPT ![g] = SetChat([G[g] EXCEPT !.failure = "none", !.lastJobEnd = "none"],
                                      IF Chat(g) = "draft" \/ (again /\ Chat(g) = "used")
                                      THEN Chat(g) ELSE "noDraft")]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* Use a Draft: it becomes the active Swipe at once; the analysis follows.
\* On the opening Narration it is analysed like a Retry of the opening.
\* On a typed Input it starts no generation: no Narrator, Quantifier or Options call, and the
\* failure line and the dock stay. Its Job still holds the Game, Send included, until it ends,
\* because its write ahead may run; it is a Job at its write ahead (R21).
\* [docs/specs/rewrite.md] SCENARIO: 10, 11, 12, 13, 14, 16, 20, 30, 31, 45, 46  [docs/specs/dashboard.md] SCENARIO: 4
UseAccept(g) ==
    LET lk == Last(g)
        isIn == lk = "Input"
        gets == lk \in {"Narr", "Event"}
        \* a use on a typed Input starts no generation: it leaves the failure line and the dock alone.
        \* The old Swipe keeps its chat with the Draft marked used; the new active Swipe has an empty chat.
        oldActive == G[g].actives[Len(G[g].story)]
        marked == [G[g] EXCEPT !.failure = IF isIn THEN @ ELSE "none",
                              !.lastJobEnd = IF isIn THEN @ ELSE "none",
                              !.analysed = IF isIn THEN @ ELSE FALSE, !.evCtx = FALSE,
                              !.chats = [@ EXCEPT ![Len(G[g].story)][oldActive] = "used"]]
        g1 == IncSwipes(marked)
        g2 == IF gets THEN NarrationSaved(g1, next) ELSE g1
        j == [MkJob(g, "Use", IF isIn THEN "WriteAhead" ELSE "Quantify", FALSE, FALSE, FALSE, lk,
                    lk \in {"Narr", "Imp"}, lk = "Event", FALSE)
                 EXCEPT !.narr = gets, !.saved = TRUE]
    IN
    /\ "Use" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ Chat(g) = "draft"
    /\ LastSwipes(g) < MaxSwipes
    /\ \E wa \in WaChoices :
         IF isIn /\ ~wa
         THEN /\ jb' = jb             \* a typed Input, nothing to write ahead: the Job ends at once
              /\ G' = [G EXCEPT ![g] = g2]
              /\ next' = next
         ELSE /\ next <= MaxJobs
              /\ jb' = [jb EXCEPT ![next] = [j EXCEPT !.wa = wa]]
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
    /\ G' = [G EXCEPT ![g].failure = k, ![g].lastJobEnd = "failed"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Swipe switch: the game is as that Swipe left it; the dock is empty; failure lines clear.
\* [docs/specs/swipe_switch.md] SCENARIO: 1, 2, 3, 5
SwipeSwitch(g) ==
    /\ "Swipe" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ LastSwipes(g) > 1
    /\ \E ev \in IF Last(g) \in {"Narr", "Imp"} THEN BOOLEAN ELSE {FALSE},
          idx \in 1 .. LastSwipes(g) :
         G' = [G EXCEPT ![g].failure = "none", ![g].lastJobEnd = "none", ![g].dockFail = FALSE, ![g].dockSet = 0,
                        ![g].evCtx = ev,
                        ![g].actives = [@ EXCEPT ![Len(G[g].story)] = idx]]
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
         \* the chats of every Swipe of the deleted Message go with it; the Message before it
         \* has its own chats and active Swipes back
         G' = [G EXCEPT ![g].story = SubSeq(@, 1, Len(@) - 1),
                        ![g].swipes = SubSeq(G[g].swipes, 1, Len(G[g].swipes) - 1),
                        ![g].chats = SubSeq(G[g].chats, 1, Len(G[g].chats) - 1),
                        ![g].actives = SubSeq(G[g].actives, 1, Len(G[g].actives) - 1),
                        ![g].analysed = TRUE, ![g].evCtx = ev,
                        ![g].failure = "none", ![g].lastJobEnd = "none", ![g].dockSet = 0, ![g].dockFail = FALSE]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Edit of the last Narration or event Narration clears the offered Options
\* (leaving any Options failure and the failure line alone).
EditClearDock(g) ==
    /\ "Edit" \in KindsOn
    /\ PageReq(g) /\ g \in JobGames
    /\ ~Busy(g)
    /\ Last(g) \in {"Narr", "Event"}
    /\ G' = [G EXCEPT ![g].dockSet = 0]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Save of the Game settings: refused while a Job holds Send or a run holds the Game. The busy
\* refusal comes before every other check (R25, R26). A Save during the tail starts and cancels
\* no step, and reaches no step of the Job: a Job reads the settings once, at its accept. The
\* model reads the toggle when the front steps end; Send is held until then and a Save is
\* refused, so that is the toggle of the accept.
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
    /\ G' = [G EXCEPT ![g].run = "on", ![g].cycles = 0, ![g].failure = "none", ![g].lastJobEnd = "none"]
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
    /\ G' = [G EXCEPT ![g].lastJobEnd = "none"]
    /\ next' = next + 1
    /\ UNCHANGED <<late, health, active, page>>

\* An accept of the run cannot read a record: the run ends with that line.
\* [docs/specs/autoplay.md] SCENARIO: 25
RunAcceptFails(g) ==
    /\ "Missing" \in Faults
    /\ RunOn(g) /\ Jobs(g) = {}
    /\ G[g].cycles < Budget
    /\ G' = [G EXCEPT ![g].run = "off", ![g].failure = "Missing", ![g].lastJobEnd = "failed"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* The budget is spent: the accept of the run lets go of the Game.
\* [docs/specs/autoplay.md] SCENARIO: 1
RunRelease(g) ==
    /\ RunOn(g) /\ Jobs(g) = {}
    /\ G[g].cycles >= Budget
    /\ G' = [G EXCEPT ![g].run = "off"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* Stop. It acts on the named Game and ends every Job and the run of that Game at once.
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
                         ![g].lastJobEnd = IF Busy(g) THEN "stopped" ELSE "none",
                         ![g].box = IF gives /\ @ = "empty" THEN "sent" ELSE @]
    /\ UNCHANGED <<health, active, page, next>>

Stop == \E g \in Games : StopOn(g)

\* A Stop reads the dock first. When it cannot, it answers 500 and leaves the Game and any
\* Job as they were: also on an idle Game (R27a).
\* It writes nothing: the model shows it as a step that changes no variable.
\* [docs/specs/dashboard.md] SCENARIO: 8
StopFails ==
    /\ "StopFail" \in Faults
    /\ \E g \in Games : PageReq(g)
    /\ UNCHANGED <<G, jb, late, health, active, page, next>>

\* The person changes the Game: switch, reset, delete a Game that is not active.
\* [docs/specs/games.md] SCENARIO: 14, 20  [docs/specs/reset.md] SCENARIO: 3, 8
\* [docs/specs/autoplay.md] SCENARIO: 16, 17, 18
SwitchGame ==
    /\ "Switch" \in GameOps
    /\ \E h \in Games :
         /\ G[h].exists
         /\ active' = h
    /\ UNCHANGED <<G, jb, late, health, page, next>>

KillJobs(g) == [s \in Stamps |-> IF Live(s) /\ jb[s].g = g THEN [jb[s] EXCEPT !.st = "dead"] ELSE jb[s]]

\* A reset makes a new Game. The page that sent it still names the old Game until the
\* next load, so its next request is refused as gone.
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
    /\ G[h].exists
    /\ \E o \in Games : o # h /\ G[o].exists
    /\ G' = [G EXCEPT ![h] = [FreshGame(FALSE) EXCEPT !.exists = FALSE]]
    /\ jb' = KillJobs(h)
    /\ late' = late \cup Jobs(h)
    /\ active' = IF active = h THEN CHOOSE o \in Games : o # h /\ G[o].exists ELSE active
    /\ page' = IF page = h THEN "stale" ELSE page
    /\ UNCHANGED <<health, next>>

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
                        EXCEPT !.analysed = FALSE, !.evCtx = FALSE]
             IN Settle(s, [j EXCEPT !.step = "Quantify", !.saved = TRUE, !.narr = TRUE], g1, FALSE)
         [] j.kind = "Imp" ->
             LET g1 == [AddMsgs(ng, <<"Imp">>) EXCEPT !.analysed = FALSE, !.evCtx = FALSE]
             IN Settle(s, [j EXCEPT !.step = "Quantify", !.saved = TRUE], g1, FALSE)
         [] j.kind = "Retry" ->
             LET base == [IncSwipes(ng) EXCEPT !.analysed = FALSE, !.evCtx = FALSE]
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
\* The Objective check runs beside the Quantifier when the analysed Message is a Narration, and
\* the Step ends when both have answered: one action, with a flag for a failed check. A failed
\* check is not a failure of the Job; its Role is Degraded when the check reached a model, and keeps
\* its health when it reached none. A check with no Objective to ask about makes no call, so its
\* health may also stay. (R10, R39; a Narration here is "Narr" or "Event".)
\* [docs/specs/objectives.md] SCENARIO: 9, 10, 11
Checked(g) == Last(g) \in {"Narr", "Event"}
CheckHealth(g, failed) ==
    IF failed THEN {"bad", health["ObjectiveCheck"]}
    ELSE IF Checked(g) THEN {"ok", health["ObjectiveCheck"]}
    ELSE {health["ObjectiveCheck"]}

QuantifyOk(s, fires, degraded, checkFailed) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Quantify"
    /\ fires => (j.fire /\ ~j.ev)
    /\ checkFailed => (Checked(g) /\ "Check" \in Faults)
    /\ LET g1 == [ng EXCEPT !.analysed = TRUE, !.evCtx = fires]
       IN IF fires
          THEN Settle(s, [j EXCEPT !.step = "Event"], g1, FALSE)
          ELSE Settle(s, AfterFront(j, g1), g1, FALSE)
    /\ \E h \in CheckHealth(g, checkFailed) :
         health' = [health EXCEPT !["Quantifier"] = IF degraded THEN "bad" ELSE "ok",
                                  !["ObjectiveCheck"] = h]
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
           base0 == IF asSwipe THEN IncSwipes(ng) ELSE AddMsgs(ng, <<"Event">>)
           base == [base0 EXCEPT !.analysed = FALSE, !.evCtx = FALSE]
           g1 == NarrationSaved(base, s)
       IN Settle(s, [j EXCEPT !.step = "Quantify", !.ev = TRUE, !.narr = TRUE, !.saved = TRUE], g1, FALSE)
    /\ UNCHANGED health   \* the event call is the Trigger Role, which the model does not hold (R39)
    /\ UNCHANGED <<late, active, page, next>>

\* The event narrator call fails or its save fails. The Narration that fired the Trigger
\* stays, no Message is added, and the story log still offers Retrigger on it. The Options Step
\* still runs when the toggle is on; no write ahead runs. A failed event Step moves the health
\* of no Role the model holds: the event call is the Trigger Role (R11, R39), and a failed save
\* is no model call. The Narrator is not Degraded.
\* [docs/specs/actions.md] SCENARIO: 21  [docs/specs/retrigger.md] SCENARIO: 9
\* [docs/specs/swipe_new.md] SCENARIO: 21, 23  [docs/specs/options.md] SCENARIO: 17, 19, 27
EventFails(s) ==
    LET j == jb[s] g == j.g ng == G[g] IN
    /\ Live(s) /\ j.step = "Event" /\ "Event" \in Faults
    /\ LET j1 == [j EXCEPT !.fail = "Event"]
       IN \E lost \in LostChoices(j1) : Settle(s, AfterFront(j1, ng), ng, lost)
    /\ UNCHANGED health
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
                                   !.lastJobEnd = "failed",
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
         \/ \E f \in BOOLEAN, d \in BOOLEAN, c \in BOOLEAN : QuantifyOk(s, f, d, c)
         \/ \E k \in FailKinds : QuantifyFails(s, k)
         \/ EventOk(s) \/ EventFails(s)
         \/ \E ok \in BOOLEAN : OptionsDone(s, ok) \/ OptionsMissing(s)
         \/ \E ok \in BOOLEAN : WriteAheadDone(s, ok)
         \/ Panic(s)
AnyRemoveMsg == \E g \in Games : RemoveLastMessage(g)
\* What clears the failure line of one Game (R35): the accept of a request that starts a generation,
\* the start of a run, a swipe switch, a delete of the last Message. Stop and reset also clear it
\* (StopOn, ResetOn). The use of a Draft on a typed Input is in this list but clears nothing.
NewWorkOn(g) ==
    \/ \E v \in SendVariants : SendAccept(g, v)
    \/ RetryAccept(g) \/ RetriggerAccept(g) \/ TriggerEventAccept(g)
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
         \/ RetryAccept(g) \/ RetriggerAccept(g) \/ TriggerEventAccept(g)
         \/ DraftAccept(g, FALSE) \/ DraftAccept(g, TRUE)
         \/ UseAccept(g) \/ \E k \in FailKinds : UseAcceptFails(g, k)
         \/ SwipeSwitch(g) \/ RemoveLastMessage(g) \/ EditClearDock(g) \/ SaveGameSettings(g)
         \/ StartRun(g) \/ RunNext(g) \/ RunAcceptFails(g) \/ RunRelease(g)
    \/ \E s \in Stamps :
         \/ WriteOk(s) \/ \E k \in FailKinds : WriteFails(s, k)
         \/ \E f \in BOOLEAN, d \in BOOLEAN, c \in BOOLEAN : QuantifyOk(s, f, d, c)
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
         \/ \E f \in BOOLEAN, d \in BOOLEAN, c \in BOOLEAN : QuantifyOk(s, f, d, c)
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
         /\ G[g].chats \in Seq(Seq({"none", "noDraft", "draft", "used"}))
         /\ Len(G[g].chats) = Len(G[g].story)      \* a Rewrite chat belongs to a Swipe
         /\ G[g].actives \in Seq(1 .. MaxSwipes)
         /\ Len(G[g].actives) = Len(G[g].story)
         /\ \A i \in 1 .. Len(G[g].story) :
              /\ Len(G[g].chats[i]) = G[g].swipes[i]
              /\ G[g].actives[i] <= G[g].swipes[i]
         /\ G[g].swipes \in Seq(1..MaxSwipes) /\ Len(G[g].swipes) = Len(G[g].story)
         /\ G[g].failure \in FailKinds \cup {"none"}
         /\ G[g].lastJobEnd \in {"none", "done", "failed", "stopped"}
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

\* R24: Send frees early only after a Narration was saved. A live Job that does not hold Send
\* has saved a Narration (or failed, or is an /options Job, which hold Send anyway).
\* (new scenario: story_memory 44)
EarlyFreeNeedsNarration == \A s \in Stamps : (Live(s) /\ ~HoldsSend(jb[s])) => jb[s].narr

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
         (G'[g].chats = SubSeq(G[g].chats, 1, Len(G[g].chats) - 1)
          /\ G'[g].actives = SubSeq(G[g].actives, 1, Len(G[g].actives) - 1))]_vars

\* R21a: a Retry and a use make the new Swipe active, with an empty chat, and a use marks the
\* old active Swipe's chat used. A swipe switch and an edit keep every Swipe's chat.
\* [docs/specs/rewrite.md] SCENARIO: 10, 34, 48
RetryAndUseGiveNewSwipeEmptyChat ==
    [][\A g \in Games :
         LET li == Len(G'[g].story)
             newSwipeActive == /\ G'[g].actives[li] = G'[g].swipes[li]
                               /\ G'[g].chats[li][G'[g].actives[li]] = "none"
         IN
         /\ ((\E s \in Stamps : Live(s) /\ jb[s].g = g /\ jb[s].kind = "Retry"
                               /\ ((jb[s].step = "Write" /\ WriteOk(s))
                                   \/ (jb[s].step = "Event" /\ EventOk(s))))
             => newSwipeActive)
         /\ (UseAccept(g) => newSwipeActive)]_vars

UseMarksOldSwipeChatUsed ==
    [][\A g \in Games : UseAccept(g) =>
         LET li == Len(G[g].story)
             old == G[g].actives[li]
         IN G'[g].chats[li][old] = "used"]_vars

SwipeSwitchAndEditKeepChats ==
    [][\A g \in Games :
         /\ (SwipeSwitch(g) => (G'[g].chats = G[g].chats /\ G'[g].swipes = G[g].swipes))
         /\ (EditClearDock(g) => G'[g].chats = G[g].chats)]_vars

\* R12, R24: a Job that ends with a failure line writes nothing ahead.
\* [docs/specs/story_memory.md] SCENARIO: 25
NoWriteAheadAfterFailure == \A s \in Stamps : jb[s].step = "WriteAhead" => jb[s].fail = "none"

\* R21: the use of a Draft on a typed Input starts no generation. It leaves the failure line and
\* the dock. A Job that it starts is a Job at its write ahead, and it holds Send until it ends.
\* [docs/specs/rewrite.md] SCENARIO: 14, 46
UseOnInputStartsNoGeneration ==
    [][\A g \in Games : (UseAccept(g) /\ Last(g) = "Input") =>
         (G'[g].failure = G[g].failure
          /\ G'[g].dockSet = G[g].dockSet /\ G'[g].dockFail = G[g].dockFail
          /\ (next' = next
              \/ (next' = next + 1 /\ jb'[next].kind = "Use" /\ jb'[next].step = "WriteAhead"
                  /\ HoldsSend(jb'[next]))))]_vars

\* R11, R39: a failed event Step moves the health of no Role (the Trigger Role is not held), and
\* a good one does not move the Narrator.
\* [docs/specs/actions.md] SCENARIO: 21  [docs/specs/failure_display.md] SCENARIO: 3, 24
EventStepMovesNoRole ==
    [][\A s \in Stamps : (EventOk(s) \/ EventFails(s)) => health' = health]_vars

\* R39: only the end of the analysis of a Narration moves the health of the Objective check, so an
\* Impersonate Input moves it never. A design rule: the model builds it in, so TLC cannot find a
\* violation. [docs/specs/objectives.md] SCENARIO: 10
OnlyANarrationMovesTheCheck ==
    [][health'["ObjectiveCheck"] # health["ObjectiveCheck"]
         => \E s \in Stamps : Live(s) /\ jb[s].step = "Quantify" /\ Checked(jb[s].g)]_vars

\* R26: a Save of the Game settings is never accepted while a Job holds Send or a run holds the Game.
\* [docs/specs/autoplay.md] SCENARIO: 14  [docs/specs/actions.md] SCENARIO: 30
SaveRefusedWhileSendHeld ==
    [][\A g \in Games :
         (G[g].exists /\ G'[g].exists /\ G'[g].toggle # G[g].toggle) => ~SendHeld(g)]_vars

\* R20b, R21: a new request keeps an unused Draft of the chat usable until a new Draft is written.
\* [docs/specs/rewrite.md] SCENARIO: 20, 24, 25
NewRequestKeepsUnusedDraft ==
    [][\A g \in Games : (\E again \in BOOLEAN : DraftAccept(g, again) /\ Chat(g) = "draft")
         => G'[g].chats[Len(G'[g].story)][G'[g].actives[Len(G'[g].story)]] = "draft"]_vars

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

\* R35: the failure line of a Game is cleared by six events only: the accept of a Job that starts a
\* generation, the start of a run, a Stop, a swipe switch, a delete of the last Message and a reset.
\* (A removed Game has no line to clear.) The use of a Draft on a typed Input does not clear it.
\* [docs/specs/swipe_switch.md] SCENARIO: 5  [docs/specs/dashboard.md] SCENARIO: 16
\* [docs/specs/failure_display.md] SCENARIO: 26
FailureClearedOnlyBy ==
    [][\A g \in Games :
         (G[g].failure # "none" /\ G'[g].failure = "none" /\ G'[g].exists)
            => (NewWorkOn(g) \/ StopOn(g) \/ ResetOn(g))]_vars

\* A failure line on a Game never leaves lastJobEnd marked "done".
FailedLineNeverMarkedDone == \A g \in Games : G[g].failure # "none" => G[g].lastJobEnd # "done"

\* A failed Job (including a failed /options Job and a failure whose line could not be saved)
\* sets lastJobEnd to "failed" and never leaves it "done".
FailedJobNeverLeavesDone ==
    [][\A s \in Stamps :
         (jb[s].st = "live" /\ jb'[s].st = "done"
          /\ (jb'[s].fail # "none" \/ (jb[s].kind = "Opts" /\ OptionsDone(s, FALSE))))
            => G'[jb[s].g].lastJobEnd = "failed"]_vars

\* Failure-line saves at accept (Accept500, UseAcceptFails, RunAcceptFails) mark "failed".
AcceptFailureMarksFailed ==
    [][\A g \in Games :
         (Accept500(g) \/ (\E k \in FailKinds : UseAcceptFails(g, k)) \/ RunAcceptFails(g))
            => G'[g].lastJobEnd = "failed"]_vars

\* lastJobEnd is cleared only by the clearing events of R35, Stop on an idle Game, RunNext,
\* reset, or delete.
LastJobEndClearedOnlyBy ==
    [][\A g \in Games :
         (G[g].lastJobEnd # "none" /\ G'[g].lastJobEnd = "none" /\ G'[g].exists)
            => (NewWorkOn(g) \/ StopOn(g) \/ RunNext(g) \/ ResetOn(g))]_vars

\* A Stop marks "stopped" when the Game was busy, or clears lastJobEnd when idle.
StopMarksLastJobEnd ==
    [][\A g \in Games : StopOn(g) =>
         G'[g].lastJobEnd = (IF Busy(g) THEN "stopped" ELSE "none")]_vars

\* R27: a Stop leaves the Game idle with no failure line.
\* [docs/specs/dashboard.md] SCENARIO: 4, 16  [docs/specs/autoplay.md] SCENARIO: 8, 9  [docs/specs/games.md] SCENARIO: 54
StopLeavesIdle ==
    [][\A g \in Games : StopOn(g) => (Jobs(g)' = {} /\ ~RunOn(g)' /\ G'[g].failure = "none")]_vars

\* R19, R35: a Stop makes the dock show the previous set again: it clears the Options failure.
\* [docs/specs/options.md] SCENARIO: 3, 6
StopClearsOptionsFailure ==
    [][\A g \in Games : StopOn(g) => ~G'[g].dockFail]_vars

\* R28: a Stop that ends a Job before its text save gives the Action back, unless the person
\* typed other text meanwhile.
\* [docs/specs/browser_dashboard.md] SCENARIO: 55, 57, 61
StopGivesActionBack ==
    [][\A g \in Games : StopOn(g) =>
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
NR_DraftUsed      == \A g \in Games : \A i \in 1 .. Len(G[g].chats) :
                        \A j \in 1 .. Len(G[g].chats[i]) : G[g].chats[i][j] # "used"
\* an event Narration [docs/specs/actions.md] SCENARIO: 3
NR_EventMessage   == \A g \in Games : ~("Event" \in {G[g].story[i] : i \in 1..Len(G[g].story)})
\* a Retry [docs/specs/swipe_new.md] SCENARIO: 1
NR_SecondSwipe    == \A g \in Games : \A i \in 1 .. Len(G[g].swipes) : G[g].swipes[i] < 2
\* an offered set [docs/specs/options.md] SCENARIO: 8
NR_OptionsOffered == \A g \in Games : G[g].dockSet = 0
\* an Options failure [docs/specs/options.md] SCENARIO: 15
NR_OptionsFailed  == \A g \in Games : ~G[g].dockFail
\* a gone page [docs/specs/screen.md] SCENARIO: 4
NR_StaleRefused   == ~(\E g \in Games : page = "stale" \/ ~G[g].exists)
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
         /\ \E i \in 1 .. (Len(G[g].chats) - 1) :
              \E j \in 1 .. Len(G[g].chats[i]) : G[g].chats[i][j] # "none")]_vars
\* a use of a Draft on a typed Input [docs/specs/rewrite.md] SCENARIO: 14
NR_UseOnInput == [][\A g \in Games : ~(UseAccept(g) /\ Last(g) = "Input")]_vars
\* a use of a Draft on a typed Input starts a Job for its write ahead [docs/specs/rewrite.md] SCENARIO: 46
NR_UseOnInputWritesAhead ==
    [][\A g \in Games : ~(UseAccept(g) /\ Last(g) = "Input" /\ next' = next + 1)]_vars
\* a new request over an unused Draft [docs/specs/rewrite.md] SCENARIO: 24
NR_RequestOverDraft ==
    [][\A g \in Games : ~(DraftAccept(g, FALSE) /\ Chat(g) = "draft")]_vars
\* a Stop that cannot read the dock on an idle Game [docs/specs/dashboard.md] SCENARIO: 8
NR_StopFailsOnIdle == ~(ENABLED StopFails /\ \A g \in Games : ~Busy(g))

\* the Retry of the opening Narration fires a Trigger [docs/specs/swipe_new.md] SCENARIO: 31
NR_OpeningRetryFires ==
    [][\A s \in Stamps : ~(jb[s].kind = "Retry" /\ jb[s].tgt = "Narr" /\ Len(G[jb[s].g].story) = 1
                            /\ \E d \in BOOLEAN, c \in BOOLEAN : QuantifyOk(s, TRUE, d, c))]_vars
\* the use of a Draft on the opening Narration fires a Trigger [docs/specs/rewrite.md] SCENARIO: 45
NR_OpeningUseFires ==
    [][\A s \in Stamps : ~(jb[s].kind = "Use" /\ Len(G[jb[s].g].story) = 1
                            /\ \E d \in BOOLEAN, c \in BOOLEAN : QuantifyOk(s, TRUE, d, c))]_vars
\* a Trigger fires after a failed Quantifier (R10)
NR_FailedQuantifierFires ==
    [][\A s \in Stamps : \A c \in BOOLEAN : ~QuantifyOk(s, TRUE, TRUE, c)]_vars
\* a failed Objective check [docs/specs/objectives.md] SCENARIO: 9
NR_CheckDegraded == health["ObjectiveCheck"] = "ok"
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
