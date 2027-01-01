---- MODULE Trace ----
\* Trace validation of the Job and the busy state. TraceLog defines `Log`: the steps of one log,
\* in order, as the Observer of the engine reported them (scripts/trace_to_tla.py writes it).
\* TLC accepts the log when JobBusy can make the same actions in the same order, with the
\* parameters that the log reports. The first line is `Start`. A log that the model refuses stops
\* at the first step that it cannot make, and `Accepted` fails.
\*
\* Each step of the log is one action of JobBusy.tla, under the name of the action. The
\* parameters are in internal/application/jobspec/observer.go. The model has choices that a log
\* must settle, because TLC takes every branch and a branch that gets stuck refuses the log:
\* the write ahead of a Job (`writeAhead`), the toggle of a Save (`toggle`), whether the story log
\* offers Retrigger after a swipe switch or a delete (`offersRetrigger`), which Swipe a swipe
\* switch makes active (`swipe`), which Game a switch makes active (`game`), whether a failure
\* line could be saved (`lineSaved`).
\*
\* Three things are not the model's own.
\*   name  the GameID of each Game of the model. A reset makes a new GameID in the same place.
\*   ids   the JobID of each accepted Job: ids[n] is the Job that was accepted n-th, as the model
\*         numbers it.
\*   bud   the Budget of the run of each Game. The model has one Budget, set large in Trace.cfg,
\*         and this module makes the run end at the Budget of its own Game.
EXTENDS JobBusy, TraceLog

VARIABLES pos, name, ids, bud

tvars == <<G, jb, late, health, active, page, next, pos, name, ids, bud>>

S1 == CHOOSE g \in Games : TRUE
S2 == CHOOSE g \in Games : g # S1

Has(f, k)     == k \in DOMAIN f
Known(x)      == \E g \in Games : name[g] = x
Slot(x)       == CHOOSE g \in Games : name[g] = x
KnownJob(x)   == \E i \in 1 .. Len(ids) : ids[i] = x
NewJob(x)     == \A i \in 1 .. Len(ids) : ids[i] # x
Stamp(x)      == CHOOSE i \in 1 .. Len(ids) : ids[i] = x
Saved(f)      == IF Has(f, "lineSaved") THEN f.lineSaved ELSE TRUE

\* The failure line is written when the step ends a Job with a failure, unless it could not be saved.
\* The lastJobEnd mark is always "failed" when a Job fails (even when the failure line could not be saved).
EndOk(s, f) ==
    /\ ((jb'[s].st = "done" /\ jb'[s].fail # "none") =>
          /\ G'[jb[s].g].lastJobEnd = "failed"
          /\ (IF Saved(f) THEN G'[jb[s].g].failure = jb'[s].fail
                          ELSE G'[jb[s].g].failure = G[jb[s].g].failure))
    /\ ((jb'[s].st = "done" /\ jb[s].kind = "Opts" /\ Has(f, "ok") /\ ~f.ok) =>
          G'[jb[s].g].lastJobEnd = "failed")

Same   == UNCHANGED <<name, ids, bud>>
Quiet  == UNCHANGED <<G, jb, late, health, active, page, next>>

\* A Job of a Game is accepted: its JobID is the next in the list.
Enter(f) == NewJob(f.job) /\ ids' = Append(ids, f.job) /\ UNCHANGED <<name, bud>>

\* A request is refused as busy. An Action and a Save are refused only while Send is held (R26). A
\* Save names its own Game, so it needs no page that shows that Game.
TRefused(f) ==
    /\ Known(f.game)
    /\ f.request = "SaveGameSettings" \/ PageReq(Slot(f.game))
    /\ f.request \notin {"Stop", "Reset"}
    /\ IF f.request \in {"Action", "SaveGameSettings"} THEN SendHeld(Slot(f.game)) ELSE Busy(Slot(f.game))
    /\ Quiet /\ Same

\* The page loads the stored initial Game; a load of the Game that it shows changes nothing.
TPageLoad == (PageLoad \/ (page = active /\ Quiet)) /\ Same

\* The budget of the run of its own Game spends: the model's Budget is only an upper bound.
TRunNext(g) == RunNext(g) /\ G[g].cycles < bud[g]
TRunRelease(g) ==
    /\ RunOn(g) /\ Jobs(g) = {} /\ G[g].cycles >= bud[g]
    /\ G' = [G EXCEPT ![g].run = "off"]
    /\ UNCHANGED <<jb, late, health, active, page, next>>

\* The use of a Draft. On a typed Input it starts no generation (R21, G35): the log has no `job`
\* when no write ahead is due, and a `job` (a Job at its write ahead) when one is. On any other
\* Message the log always has a `job`.
TUse(g, f) ==
    /\ UseAccept(g)
    /\ IF Last(g) = "Input" /\ ~Has(f, "job")
       THEN next' = next /\ ids' = ids /\ UNCHANGED <<name, bud>>
       ELSE Has(f, "job") /\ jb'[next].wa = f.writeAhead /\ Enter(f)

\* The state of a run that starts at a `Start` line: the Games, their toggles, the stored initial Game.
\* A log holds many runs one after the other, each with its own `Start`. The model starts again.
BootG(f)      == [g \in Games |-> FreshGame(IF g = S1 THEN f.toggles[1] ELSE f.toggles[2])]
BootName(f)   == [g \in Games |-> IF g = S1 THEN f.games[1] ELSE f.games[2]]
BootActive(f) == IF f.active = f.games[1] THEN S1 ELSE S2

TStart(f) ==
    /\ G' = BootG(f)
    /\ name' = BootName(f)
    /\ active' = BootActive(f)
    /\ page' = BootActive(f)
    /\ jb' = [s \in Stamps |-> NoJob]
    /\ late' = {}
    /\ health' = [r \in Roles |-> "ok"]
    /\ next' = 1
    /\ ids' = <<>>
    /\ bud' = [g \in Games |-> 0]

\* The Job of the next accept: its JobID is new, its write ahead is the one that the log says.
TJob(f) == jb'[next].wa = f.writeAhead /\ Enter(f)

TSend(f) ==
    /\ Known(f.game) /\ f.kind \in SendVariants
    /\ SendAccept(Slot(f.game), f.kind)
    /\ TJob(f)

TRetry(f) ==
    /\ Known(f.game)
    /\ RetryAccept(Slot(f.game))
    /\ TJob(f)

TRetrigger(f) ==
    /\ Known(f.game)
    /\ RetriggerAccept(Slot(f.game))
    /\ TJob(f)

TTriggerEvent(f) ==
    /\ Known(f.game)
    /\ TriggerEventAccept(Slot(f.game))
    /\ TJob(f)

TDraft(f) ==
    /\ Known(f.game)
    /\ DraftAccept(Slot(f.game), f.again)
    /\ Enter(f)

TUseOn(f) ==
    /\ Known(f.game)
    /\ TUse(Slot(f.game), f)

\* The Message that is last after a swipe switch or a delete offers Retrigger as the log says.
TSwipe(f) ==
    /\ Known(f.game)
    /\ SwipeSwitch(Slot(f.game))
    /\ G'[Slot(f.game)].actives[Len(G'[Slot(f.game)].story)] = f.swipe
    /\ G'[Slot(f.game)].evCtx = f.offersRetrigger
    /\ Same

TRemoveLast(f) ==
    /\ Known(f.game)
    /\ RemoveLastMessage(Slot(f.game))
    /\ G'[Slot(f.game)].evCtx = f.offersRetrigger
    /\ Same

TSave(f) ==
    /\ Known(f.game)
    /\ SaveGameSettings(Slot(f.game))
    /\ G'[Slot(f.game)].toggle = f.toggle
    /\ Same

TStartRun(f) ==
    /\ Known(f.game)
    /\ StartRun(Slot(f.game))
    /\ bud' = [bud EXCEPT ![Slot(f.game)] = f.budget]
    /\ UNCHANGED <<name, ids>>

TStopFails(f) ==
    /\ Known(f.game)
    /\ PageReq(Slot(f.game))
    /\ StopFails
    /\ Same

TSwitch(f) ==
    /\ Known(f.game)
    /\ SwitchGame
    /\ active' = Slot(f.game)
    /\ Same

TReset(f) ==
    /\ Known(f.game)
    /\ (~Known(f.into) \/ f.into = f.game)
    /\ ResetOn(Slot(f.game))
    /\ name' = [name EXCEPT ![Slot(f.game)] = f.into]
    /\ UNCHANGED <<ids, bud>>

\* A step of a Job: the model action, then the check of the failure line.
TStep(f, act) == KnownJob(f.job) /\ act /\ Same
TEnd(f, act)  == KnownJob(f.job) /\ act /\ EndOk(Stamp(f.job), f) /\ Same

TRunNextOn(f) ==
    /\ Known(f.game)
    /\ TRunNext(Slot(f.game))
    /\ TJob(f)

TRunFails(f) ==
    /\ Known(f.game)
    /\ RunAcceptFails(Slot(f.game))
    /\ G[Slot(f.game)].cycles < bud[Slot(f.game)]
    /\ Same

Matches(e) ==
    LET f == e.fields
        s == Stamp(f.job)
    IN
    CASE e.step = "Start"           -> TStart(f)
      [] e.step = "Typing"          -> Known(f.game) /\ TypingOn(Slot(f.game)) /\ Same
      [] e.step = "PageLoad"        -> TPageLoad
      [] e.step = "StaleRefused"    -> StaleRefusedOn(IF Known(f.game) THEN Slot(f.game) ELSE "stale") /\ Same
      [] e.step = "Refused"         -> TRefused(f)
      [] e.step = "SendAccept"      -> TSend(f)
      [] e.step = "Accept500"       -> Known(f.game) /\ Accept500(Slot(f.game)) /\ Same
      [] e.step = "RetryAccept"     -> TRetry(f)
      [] e.step = "RetriggerAccept" -> TRetrigger(f)
      [] e.step = "TriggerEventAccept" -> TTriggerEvent(f)
      [] e.step = "DraftAccept"     -> TDraft(f)
      [] e.step = "UseAccept"       -> TUseOn(f)
      [] e.step = "UseAcceptFails"  -> Known(f.game) /\ UseAcceptFails(Slot(f.game), f.kind) /\ Same
      [] e.step = "SwipeSwitch"     -> TSwipe(f)
      [] e.step = "RemoveLastMessage" -> TRemoveLast(f)
      [] e.step = "EditClearDock"   -> Known(f.game) /\ EditClearDock(Slot(f.game)) /\ Same
      [] e.step = "SaveGameSettings" -> TSave(f)
      [] e.step = "StartRun"        -> TStartRun(f)
      [] e.step = "Stop"            -> Known(f.game) /\ StopOn(Slot(f.game)) /\ Same
      [] e.step = "StopFails"       -> TStopFails(f)
      [] e.step = "SwitchGame"      -> TSwitch(f)
      [] e.step = "ResetGame"       -> TReset(f)
      [] e.step = "RemoveGame"      -> Known(f.game) /\ RemoveOn(Slot(f.game)) /\ Same
      [] e.step = "WriteOk"         -> TStep(f, WriteOk(s))
      [] e.step = "WriteFails"      -> TEnd(f, WriteFails(s, f.kind))
      [] e.step = "QuantifyOk"      -> TStep(f, QuantifyOk(s, f.fires, f.degraded, f.checkFailed))
      [] e.step = "QuantifyFails"   -> TEnd(f, QuantifyFails(s, f.kind))
      [] e.step = "EventOk"         -> TStep(f, EventOk(s))
      [] e.step = "EventFails"      -> TEnd(f, EventFails(s))
      [] e.step = "OptionsDone"     -> TEnd(f, OptionsDone(s, f.ok))
      [] e.step = "OptionsMissing"  -> TEnd(f, OptionsMissing(s))
      [] e.step = "WriteAheadDone"  -> TEnd(f, WriteAheadDone(s, f.ok))
      [] e.step = "Panic"           -> TEnd(f, Panic(s))
      [] e.step = "LateAnswer"      -> TStep(f, LateAnswer(s))
      [] e.step = "RunNext"         -> TRunNextOn(f)
      [] e.step = "RunAcceptFails"  -> TRunFails(f)
      [] e.step = "RunRelease"      -> Known(f.game) /\ TRunRelease(Slot(f.game)) /\ Same
      [] OTHER                      -> FALSE

TraceInit ==
    /\ Len(Log) >= 1 /\ Log[1].step = "Start"
    /\ LET f == Log[1].fields IN
       /\ G = BootG(f)
       /\ name = BootName(f)
       /\ active = BootActive(f)
       /\ page = BootActive(f)
    /\ jb = [s \in Stamps |-> NoJob]
    /\ late = {}
    /\ health = [r \in Roles |-> "ok"]
    /\ next = 1
    /\ ids = <<>>
    /\ bud = [g \in Games |-> 0]
    /\ pos = 1

TraceNext ==
    /\ pos < Len(Log)
    /\ Matches(Log[pos + 1])
    /\ pos' = pos + 1

TraceSpec == TraceInit /\ [][TraceNext]_tvars /\ WF_tvars(TraceNext)

Accepted == <>[](pos = Len(Log))
====
