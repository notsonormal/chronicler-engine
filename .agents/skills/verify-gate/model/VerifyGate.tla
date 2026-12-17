---- MODULE VerifyGate ----
EXTENDS Integers, FiniteSets

CONSTANTS
  Games0,
  NewGames,
  Active0,
  MaxJobs,
  MaxRuns,
  Budget,
  PlainKinds,
  Env

AllGames == Games0 \cup NewGames
JobIds == 1..MaxJobs
RunIds == 1..MaxRuns
NoJob == 0

JobPcs == {"idle", "start", "memory", "memsave", "memnext", "memstep", "call", "save", "draftcall",
           "draftsave", "usesave", "analyse", "quant", "update",
           "afterGens", "optstart", "optcall", "optsave", "ahead", "aheadcall", "aheadsave", "aheadnext",
           "endfail", "drop", "done"}
NarrPcs == {"start", "memory", "memsave", "memnext", "memstep", "call", "save",
            "draftcall", "draftsave", "usesave", "analyse", "quant", "update"}
AheadPcs == {"ahead", "aheadcall", "aheadsave", "aheadnext"}
JobKinds == {"none", "action", "options", "impersonate", "continue", "draft", "use"}
RunPcs == {"idle", "accept", "job", "end", "over"}
RunEnds == {"none", "stopped", "budget", "jobFailed", "notAccepted"}
Modes == {"if", "novel"}

VARIABLES
  exists,
  fresh,
  active,
  shownGame,
  draftGame,
  pointerBy,
  holder,
  failLine,
  optFail,
  last,
  gameMode,
  statusAns,
  nextJob,
  nextRun,
  job,
  run,
  pending,
  cut,
  cutRuns,
  late,
  storyBusy,
  settingsRun,
  settingsActive,
  badAccept,
  deletedActive,
  badStatus,
  badConfig,
  wrongGame,
  staleOpt

vars == <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail, last,
          gameMode, statusAns, nextJob, nextRun, job, run, pending, cut, cutRuns,
          late, storyBusy, settingsRun, settingsActive, badAccept, deletedActive, badStatus,
          badConfig, wrongGame, staleOpt>>

Idle == [kind |-> "none", job |-> NoJob, sendFree |-> FALSE, tail |-> {}, run |-> 0, done |-> 0]
NoJobState == [g |-> 0, run |-> 0, kind |-> "none", pc |-> "idle", gen |-> "first",
               narr |-> FALSE, text |-> FALSE, textStale |-> FALSE, optStale |-> FALSE, canOpt |-> TRUE,
               fail |-> "none", lineBy |-> "none", opt |-> "none", optRes |-> "none", asked |-> FALSE]
NoRunState == [g |-> 0, pc |-> "idle", done |-> 0, after |-> FALSE, job |-> NoJob,
               end |-> "none", endLine |-> 0, endIdle |-> FALSE]
NoStatusPending == [g |-> 0, hadFail |-> FALSE]
NoCfgPending == [g |-> 0, modeRead |-> "none", newMode |-> "none"]

TypeOK ==
  /\ exists \subseteq AllGames
  /\ active \in AllGames
  /\ shownGame \in AllGames
  /\ draftGame \in AllGames \cup {0}
  /\ pointerBy \in {"none", "switch", "delete", "reset", "create"}
  /\ \A g \in AllGames : holder[g].kind \in {"none", "job", "run"}
  /\ \A g \in AllGames : holder[g].tail \subseteq JobIds
  /\ \A g \in AllGames : gameMode[g] \in Modes
  /\ \A g \in AllGames : statusAns[g] \in {"none", "idle", "busy", "failed"}
  /\ \A j \in JobIds : job[j].pc \in JobPcs /\ job[j].kind \in JobKinds
  /\ \A r \in RunIds : run[r].pc \in RunPcs /\ run[r].end \in RunEnds
  /\ cut \subseteq JobIds /\ cutRuns \subseteq RunIds

Init ==
  /\ exists = Games0
  /\ fresh = NewGames
  /\ active = Active0
  /\ shownGame = Active0
  /\ draftGame = 0
  /\ pointerBy = "none"
  /\ holder = [g \in AllGames |-> Idle]
  /\ failLine = [g \in AllGames |-> 0]
  /\ optFail = [g \in AllGames |-> 0]
  /\ last = [g \in AllGames |-> "narr"]
  /\ gameMode = [g \in AllGames |-> "if"]
  /\ statusAns = [g \in AllGames |-> "none"]
  /\ nextJob = 1
  /\ nextRun = 1
  /\ job = [j \in JobIds |-> NoJobState]
  /\ run = [r \in RunIds |-> NoRunState]
  /\ pending = [delete |-> {}, reset |-> 0, create |-> 0, switch |-> {},
                status |-> NoStatusPending, cfg |-> NoCfgPending]
  /\ cut = {}
  /\ cutRuns = {}
  /\ late = FALSE
  /\ storyBusy = FALSE
  /\ settingsRun = FALSE
  /\ settingsActive = FALSE
  /\ badAccept = FALSE
  /\ deletedActive = FALSE
  /\ badStatus = FALSE
  /\ badConfig = FALSE
  /\ wrongGame = FALSE
  /\ staleOpt = FALSE

ClientNamed == {shownGame} \cup (IF draftGame # 0 THEN {draftGame} ELSE {})

OwnActive(j) ==
  /\ holder[job[j].g].kind \in {"job", "run"}
  /\ holder[job[j].g].job = j

OwnAny(j) ==
  \/ OwnActive(j)
  \/ (holder[job[j].g].kind = "job" /\ j \in holder[job[j].g].tail)

CutOf(g) ==
  /\ cut' = cut \cup (IF holder[g].job # NoJob THEN {holder[g].job} ELSE {}) \cup holder[g].tail
  /\ cutRuns' = IF holder[g].kind = "run" THEN cutRuns \cup {holder[g].run} ELSE cutRuns

Wrote(j) == late' = (late \/ j \in cut \/ job[j].g \notin exists)

Done(rec, fail) == [NoJobState EXCEPT !.g = rec.g, !.run = rec.run, !.pc = "done",
                                      !.fail = fail, !.lineBy = rec.lineBy,
                                      !.kind = IF rec.kind = "draft" THEN "draft" ELSE "none",
                                      !.asked = rec.asked]

CallPc(j) == IF job[j].kind = "draft" THEN "draftcall" ELSE "call"

Moved(j) == job' = [job EXCEPT ![j] = Done(@, "moved")]

TakePointer(who) == pointerBy = "none" /\ pointerBy' = who
DropPointer(who) == pointerBy' = IF pointerBy = who THEN "none" ELSE pointerBy

SendFreeAllows(k) == k \in {"action", "impersonate", "continue", "options"}

SettingsLocked(g) ==
  \/ holder[g].kind = "run"
  \/ (holder[g].kind = "job" /\ ~holder[g].sendFree)

GhostsSame == UNCHANGED <<cut, cutRuns, late, storyBusy, settingsRun, settingsActive, badAccept,
                         deletedActive, badStatus, badConfig, wrongGame, staleOpt>>
JobSide == UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, gameMode, pending,
                       nextRun, run>>

ClientLoadsScreen ==
  /\ "switch" \in Env
  /\ Cardinality(AllGames) > 1
  /\ shownGame # active
  /\ shownGame' = active
  /\ UNCHANGED <<exists, fresh, active, draftGame, pointerBy, holder, failLine, optFail, last,
                 gameMode, statusAns, nextJob, nextRun, job, run, pending>>
  /\ GhostsSame

ClientTypesDraft ==
  /\ "switch" \in Env
  /\ Cardinality(AllGames) > 1
  /\ "plain" \in Env \/ "run" \in Env
  /\ draftGame = 0
  /\ draftGame' = shownGame
  /\ UNCHANGED <<exists, fresh, active, shownGame, pointerBy, holder, failLine, optFail, last,
                 gameMode, statusAns, nextJob, nextRun, job, run, pending>>
  /\ GhostsSame

ClientClearsDraft ==
  /\ draftGame # 0
  /\ draftGame' = 0
  /\ UNCHANGED <<exists, fresh, active, shownGame, pointerBy, holder, failLine, optFail, last,
                 gameMode, statusAns, nextJob, nextRun, job, run, pending>>
  /\ GhostsSame

YouStartAJob(g, k) ==
  /\ "plain" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ k \in PlainKinds
  /\ nextJob \in JobIds
  /\ \/ holder[g].kind = "none"
     \/ (holder[g].kind = "job" /\ (holder[g].job = NoJob \/ holder[g].sendFree) /\ SendFreeAllows(k))
  /\ LET tgt == g
         prevActive == IF holder[tgt].kind = "job" THEN holder[tgt].job ELSE NoJob
         prevTail == IF holder[tgt].kind = "job" THEN holder[tgt].tail ELSE {}
         newTail == IF prevActive # NoJob THEN prevTail \cup {prevActive} ELSE prevTail
         clearTailOpt == (k = "options")
         newRec == [NoJobState EXCEPT !.g = tgt, !.kind = k,
                      !.pc = CASE k = "options" -> "optstart"
                               [] k = "use" -> "usesave"
                               [] OTHER -> "start",
                      !.opt = CASE k = "options" -> "ondemand"
                                [] k = "draft" -> "none"
                                [] OTHER -> "after",
                      !.asked = (k = "draft")]
     IN /\ storyBusy' = (storyBusy \/ ~(holder[tgt].kind = "none" \/ (holder[tgt].kind = "job" /\ (holder[tgt].job = NoJob \/ holder[tgt].sendFree) /\ SendFreeAllows(k))))
        /\ wrongGame' = (wrongGame \/ tgt # active \/ tgt # g)
        /\ holder' = [holder EXCEPT ![tgt] = [Idle EXCEPT !.kind = "job", !.job = nextJob, !.sendFree = FALSE, !.tail = newTail]]
        /\ failLine' = [failLine EXCEPT ![tgt] = 0]
        /\ statusAns' = [statusAns EXCEPT ![tgt] = "none"]
        /\ job' = [jid \in JobIds |->
                     IF jid = nextJob THEN newRec
                     ELSE IF jid \in newTail /\ clearTailOpt THEN [job[jid] EXCEPT !.canOpt = FALSE]
                     ELSE job[jid]]
        /\ nextJob' = nextJob + 1
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, optFail, last, gameMode, nextRun, run, pending, cut, cutRuns, late, settingsRun,
                 settingsActive, badAccept, deletedActive, badStatus, badConfig, staleOpt>>

TheAcceptCannotRead(g) ==
  /\ "plain" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ holder[g].kind = "none"
  /\ failLine' = [failLine EXCEPT ![g] = -1]
  /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, optFail, last,
                 gameMode, nextJob, nextRun, job, run, pending>>
  /\ GhostsSame

YouStartAutoplay(g) ==
  /\ "run" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ nextRun \in RunIds
  /\ holder[g].kind = "none"
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ wrongGame' = (wrongGame \/ g # active)
  /\ holder' = [holder EXCEPT ![g] = [Idle EXCEPT !.kind = "run", !.run = nextRun]]
  /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
  /\ run' = [run EXCEPT ![nextRun] = [NoRunState EXCEPT !.g = g, !.pc = "accept"]]
  /\ nextRun' = nextRun + 1
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, failLine, optFail, last,
                 gameMode, nextJob, job, pending, cut, cutRuns, late, settingsRun,
                 settingsActive, badAccept, deletedActive, badStatus, badConfig, staleOpt>>

YouPressStop(g) ==
  /\ "stop" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ holder' = [holder EXCEPT ![g] = Idle]
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ optFail' = [optFail EXCEPT ![g] = 0]
  /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
  /\ CutOf(g)
  /\ wrongGame' = (wrongGame \/ g # active)
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, last, gameMode, nextJob, nextRun, job, run, pending, late, storyBusy, settingsRun,
                 settingsActive, badAccept, deletedActive, badStatus, badConfig, staleOpt>>

YouReadStatus(g) ==
  /\ "status" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ pending.status.g = 0
  /\ LET hasActive == holder[g].kind = "run" \/ (holder[g].kind = "job" /\ holder[g].job # NoJob)
         ans == CASE hasActive -> "busy"
                  [] failLine[g] # 0 -> "failed"
                  [] holder[g].kind # "none" -> "busy"
                  [] OTHER -> "idle"
         mustFail == ~hasActive /\ failLine[g] # 0
     IN /\ statusAns' = [statusAns EXCEPT ![g] = ans]
        /\ badStatus' = (badStatus \/ ((holder[g].kind # "none" \/ failLine[g] # 0) /\ ans = "idle")
                                   \/ (mustFail /\ ans # "failed"))
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, gameMode, nextJob, nextRun, job, run, pending, cut, cutRuns,
                 late, storyBusy, settingsRun, settingsActive, badAccept, deletedActive, badConfig,
                 wrongGame, staleOpt>>

TheStatusReadsFailLine ==
  /\ pending.status.g # 0
  /\ LET g == pending.status.g
         ans == IF failLine[g] # 0 THEN "failed" ELSE "idle"
     IN /\ statusAns' = [statusAns EXCEPT ![g] = ans]
        /\ badStatus' = (badStatus \/ ((pending.status.hadFail \/ holder[g].kind # "none") /\ ans = "idle"))
        /\ pending' = [pending EXCEPT !.status = NoStatusPending]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, gameMode, nextJob, nextRun, job, run, cut, cutRuns, late,
                 storyBusy, settingsRun, settingsActive, badAccept, deletedActive, badConfig,
                 wrongGame, staleOpt>>

YouResetTheGame(n) ==
  /\ "reset" \in Env
  /\ active \in exists
  /\ pending.reset = 0
  /\ n \in fresh
  /\ TakePointer("reset")
  /\ fresh' = fresh \ {n}
  /\ LET g == active IN
       /\ exists' = (exists \cup {n}) \ {g}
       /\ holder' = [holder EXCEPT ![g] = Idle]
       /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
       /\ CutOf(g)
       /\ failLine' = [failLine EXCEPT ![g] = 0]
       /\ optFail' = [optFail EXCEPT ![g] = 0]
       /\ gameMode' = [gameMode EXCEPT ![g] = "if"]
  /\ shownGame' = IF "switch" \in Env THEN shownGame ELSE n
  /\ pending' = [pending EXCEPT !.reset = n]
  /\ UNCHANGED <<active, draftGame, last, nextJob, nextRun, job, run, late, storyBusy,
                 settingsRun, settingsActive, badAccept, deletedActive, badStatus, badConfig,
                 wrongGame, staleOpt>>

TheResetMovesThePointer ==
  /\ pending.reset # 0
  /\ active' = pending.reset
  /\ DropPointer("reset")
  /\ pending' = [pending EXCEPT !.reset = 0]
  /\ UNCHANGED <<exists, fresh, shownGame, draftGame, holder, failLine, optFail, last, gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

YouCreateAGame(n) ==
  /\ "create" \in Env
  /\ pending.create = 0
  /\ n \in fresh
  /\ TakePointer("create")
  /\ fresh' = fresh \ {n}
  /\ exists' = exists \cup {n}
  /\ pending' = [pending EXCEPT !.create = n]
  /\ UNCHANGED <<active, shownGame, draftGame, holder, failLine, optFail, last, gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

TheCreateMovesThePointer ==
  /\ pending.create # 0
  /\ active' = pending.create
  /\ DropPointer("create")
  /\ pending' = [pending EXCEPT !.create = 0]
  /\ UNCHANGED <<exists, fresh, shownGame, draftGame, holder, failLine, optFail, last, gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

YouDeleteAGame(g) ==
  /\ "delete" \in Env
  /\ g \in exists
  /\ g \notin pending.delete
  /\ TakePointer("delete")
  /\ active # g
  /\ pending' = [pending EXCEPT !.delete = @ \cup {g}]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, holder, failLine, optFail, last,
                 gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

TheDeleteRemovesTheGame(g) ==
  /\ g \in pending.delete
  /\ exists' = exists \ {g}
  /\ holder' = [holder EXCEPT ![g] = Idle]
  /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ optFail' = [optFail EXCEPT ![g] = 0]
  /\ gameMode' = [gameMode EXCEPT ![g] = "if"]
  /\ CutOf(g)
  /\ deletedActive' = (deletedActive \/ (active = g /\ g \in exists))
  /\ DropPointer("delete")
  /\ pending' = [pending EXCEPT !.delete = @ \ {g}]
  /\ UNCHANGED <<fresh, active, shownGame, draftGame, last, nextJob, nextRun, job, run, late,
                 storyBusy, settingsRun, settingsActive, badAccept, badStatus, badConfig,
                 wrongGame, staleOpt>>

YouSwitchTheGame(g) ==
  /\ "switch" \in Env
  /\ g \in exists
  /\ g \notin pending.switch
  /\ TakePointer("switch")
  /\ active # g
  /\ pending' = [pending EXCEPT !.switch = @ \cup {g}]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, holder, failLine, optFail, last,
                 gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

TheSwitchSetsThePointer(g) ==
  /\ g \in pending.switch
  /\ active' = g
  /\ DropPointer("switch")
  /\ pending' = [pending EXCEPT !.switch = @ \ {g}]
  /\ UNCHANGED <<exists, fresh, shownGame, draftGame, holder, failLine, optFail, last, gameMode, statusAns, nextJob, nextRun, job, run>>
  /\ GhostsSame

YouEditAMessage(g) ==
  /\ "story" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ holder[g].kind = "none"
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ wrongGame' = (wrongGame \/ g # active)
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, gameMode, statusAns, nextJob, nextRun, job, run, pending, cut,
                 cutRuns, late, settingsRun, settingsActive, badAccept, deletedActive, badStatus,
                 badConfig, staleOpt>>

YouShowADraft(g) ==
  /\ "story" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ holder[g].kind = "none"
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ wrongGame' = (wrongGame \/ g # active)
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, gameMode, statusAns, nextJob, nextRun, job, run, pending, cut,
                 cutRuns, late, settingsRun, settingsActive, badAccept, deletedActive, badStatus,
                 badConfig, staleOpt>>

YouSwitchOrDeleteASwipe(g) ==
  /\ "story" \in Env
  /\ g \in ClientNamed
  /\ g = active
  /\ g \in exists
  /\ holder[g].kind = "none"
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ wrongGame' = (wrongGame \/ g # active)
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ optFail' = [optFail EXCEPT ![g] = 0]
  /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, last, gameMode, nextJob, nextRun, job, run, pending, cut, cutRuns, late, settingsRun,
                 settingsActive, badAccept, deletedActive, badStatus, badConfig, staleOpt>>

YouSaveTheGameSettings(g, m) ==
  /\ "settings" \in Env
  /\ g \in exists
  /\ m \in Modes
  /\ pending.cfg.g = 0
  /\ ~SettingsLocked(g)
  /\ LET modeRead == gameMode[g] IN
       /\ gameMode' = [gameMode EXCEPT ![g] = m]
       /\ badConfig' = (badConfig \/ modeRead # gameMode[g])
       /\ settingsRun' = (settingsRun \/ holder[g].kind = "run")
       /\ settingsActive' = (settingsActive \/ (holder[g].kind = "job" /\ ~holder[g].sendFree))
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, statusAns, nextJob, nextRun, job, run, pending, cut, cutRuns,
                 late, storyBusy, badAccept, deletedActive, badStatus, wrongGame, staleOpt>>

TheConfigSaveLands ==
  /\ pending.cfg.g # 0
  /\ LET g == pending.cfg.g
         m == pending.cfg.newMode
         r == pending.cfg.modeRead
     IN /\ ~SettingsLocked(g)
        /\ gameMode' = [gameMode EXCEPT ![g] = m]
        /\ badConfig' = (badConfig \/ r # gameMode[g])
        /\ settingsRun' = (settingsRun \/ holder[g].kind = "run")
        /\ settingsActive' = (settingsActive \/ (holder[g].kind = "job" /\ ~holder[g].sendFree))
        /\ pending' = [pending EXCEPT !.cfg = NoCfgPending]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, statusAns, nextJob, nextRun, job, run, cut, cutRuns, late,
                 storyBusy, badAccept, deletedActive, badStatus, wrongGame, staleOpt>>

AJobStartsAGeneration(j, cuts) ==
  /\ job[j].pc = "start"
  /\ cuts \in BOOLEAN
  /\ IF OwnActive(j)
       THEN job' = [job EXCEPT ![j].pc = IF cuts THEN "memory" ELSE CallPc(j)]
       ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheMemoryWriterAnswers(j, more) ==
  /\ job[j].pc = "memory"
  /\ job[j].kind # "draft"
  /\ more \in BOOLEAN
  /\ job' = [job EXCEPT ![j].pc = IF more THEN "memnext" ELSE "memstep"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheDraftMemoryWriterAnswers(j) ==
  /\ job[j].pc = "memory"
  /\ job[j].kind = "draft"
  /\ job' = [job EXCEPT ![j].pc = "memsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheDraftMemoryIsSaved(j, more) ==
  /\ job[j].pc = "memsave"
  /\ more \in BOOLEAN
  /\ IF OwnActive(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF more THEN "memnext" ELSE "memstep"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheMemoryWriterFails(j) ==
  /\ job[j].pc = "memory"
  /\ job' = [job EXCEPT ![j].pc = "memstep"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheNextMemoryCallStarts(j) ==
  /\ job[j].pc = "memnext"
  /\ IF OwnActive(j) THEN job' = [job EXCEPT ![j].pc = "memory"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheNarrationStepReturns(j) ==
  /\ job[j].pc = "memstep"
  /\ IF OwnActive(j) THEN job' = [job EXCEPT ![j].pc = CallPc(j)] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheNarratorAnswers(j) ==
  /\ job[j].pc = "call"
  /\ job' = [job EXCEPT ![j].pc = "save"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheNarratorFails(j) ==
  /\ job[j].pc = "call"
  /\ job' = [job EXCEPT ![j].pc = "afterGens", ![j].fail = "line", ![j].lineBy = "narrator"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheDraftCallAnswers(j) ==
  /\ job[j].pc = "draftcall"
  /\ job' = [job EXCEPT ![j].pc = "draftsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheDraftCallFails(j) ==
  /\ job[j].pc = "draftcall"
  /\ job' = [job EXCEPT ![j].pc = "endfail", ![j].fail = "line", ![j].lineBy = "narrator"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheDraftIsSaved(j) ==
  /\ job[j].pc = "draftsave"
  /\ IF OwnActive(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheUsedDraftIsSaved(j) ==
  /\ job[j].pc = "usesave"
  /\ LET g == job[j].g
         savesNarr == last[g] = "narr"
     IN IF OwnActive(j)
          THEN /\ optFail' = IF savesNarr THEN [optFail EXCEPT ![g] = 0] ELSE optFail
               /\ Wrote(j)
               /\ job' = [jid \in JobIds |->
                            IF jid = j
                              THEN [job[j] EXCEPT !.pc = "analyse", !.narr = savesNarr,
                                                  !.text = TRUE, !.textStale = FALSE]
                            ELSE IF savesNarr /\ job[jid].g = g /\ job[jid].pc \notin {"idle", "done"}
                              THEN [job[jid] EXCEPT !.optStale = TRUE, !.textStale = TRUE]
                            ELSE job[jid]]
          ELSE /\ Moved(j)
               /\ UNCHANGED <<optFail, late>>
  /\ UNCHANGED <<holder, failLine, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheTextIsSaved(j) ==
  /\ job[j].pc = "save"
  /\ LET g == job[j].g
         savesNarr == job[j].gen = "event" \/ job[j].kind \in {"action", "continue"}
     IN IF OwnActive(j)
          THEN /\ last' = [last EXCEPT ![g] = IF savesNarr THEN "narr" ELSE "input"]
               /\ optFail' = IF savesNarr THEN [optFail EXCEPT ![g] = 0] ELSE optFail
               /\ Wrote(j)
               /\ job' = [jid \in JobIds |->
                            IF jid = j
                              THEN [job[j] EXCEPT !.pc = "analyse", !.narr = (@ \/ savesNarr),
                                                  !.text = TRUE, !.textStale = FALSE]
                            ELSE IF savesNarr /\ job[jid].g = g /\ job[jid].pc \notin {"idle", "done"}
                              THEN [job[jid] EXCEPT !.optStale = TRUE, !.textStale = TRUE]
                            ELSE job[jid]]
          ELSE /\ Moved(j)
               /\ UNCHANGED <<last, optFail, late>>
  /\ UNCHANGED <<holder, failLine, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheAnalysisStarts(j) ==
  /\ job[j].pc = "analyse"
  /\ IF OwnActive(j) THEN job' = [job EXCEPT ![j].pc = "quant"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheAnalysisAnswers(j) ==
  /\ job[j].pc = "quant"
  /\ job' = [job EXCEPT ![j].pc = "update"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheStateIsSaved(j, fires) ==
  /\ job[j].pc = "update"
  /\ fires \in BOOLEAN
  /\ fires => job[j].gen = "first"
  /\ IF OwnActive(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF fires THEN "start" ELSE "afterGens",
                                  ![j].gen = IF fires THEN "event" ELSE @]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

EndOfJob(j) ==
  CASE job[j].fail = "line" -> "endfail"
    [] job[j].text -> "ahead"
    [] OTHER -> "drop"

CanRunOptions(j) == job[j].opt = "after" /\ job[j].narr
CanWriteAhead(j) == job[j].fail = "none" /\ job[j].text
ShouldReleaseSend(j) == job[j].fail = "none" /\ job[j].narr /\ (CanRunOptions(j) \/ CanWriteAhead(j))

ReleaseSendFor(j) ==
  LET g == job[j].g IN
    IF holder[g].kind = "job" /\ holder[g].job = j
      THEN [holder EXCEPT ![g].sendFree = TRUE]
      ELSE holder

TheOptionsRunFollows(j) ==
  /\ job[j].pc = "afterGens"
  /\ CanRunOptions(j)
  /\ IF ShouldReleaseSend(j)
       THEN IF OwnActive(j)
              THEN /\ holder' = ReleaseSendFor(j)
                   /\ statusAns' = [statusAns EXCEPT ![job[j].g] = "none"]
                   /\ job' = [job EXCEPT ![j].pc = "optstart"]
              ELSE /\ Moved(j)
                   /\ UNCHANGED <<holder, statusAns>>
       ELSE /\ job' = [job EXCEPT ![j].pc = "optstart"]
            /\ UNCHANGED <<holder, statusAns>>
  /\ UNCHANGED <<failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

TheJobSkipsTheOptionsRun(j) ==
  /\ job[j].pc = "afterGens"
  /\ IF ShouldReleaseSend(j)
       THEN IF OwnActive(j)
              THEN /\ holder' = ReleaseSendFor(j)
                   /\ statusAns' = [statusAns EXCEPT ![job[j].g] = "none"]
                   /\ job' = [job EXCEPT ![j].pc = EndOfJob(j)]
              ELSE /\ Moved(j)
                   /\ UNCHANGED <<holder, statusAns>>
       ELSE /\ job' = [job EXCEPT ![j].pc = EndOfJob(j)]
            /\ UNCHANGED <<holder, statusAns>>
  /\ UNCHANGED <<failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

TheOptionsRunStarts(j) ==
  /\ job[j].pc = "optstart"
  /\ IF OwnAny(j)
       THEN job' = [job EXCEPT ![j].pc = "optcall", ![j].optStale = FALSE]
       ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheOptionsCallEnds(j, ok) ==
  /\ job[j].pc = "optcall"
  /\ ok \in BOOLEAN
  /\ job' = [job EXCEPT ![j].pc = "optsave", ![j].optRes = IF ok THEN "offered" ELSE "unavailable"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheOptionsAreSaved(j) ==
  /\ job[j].pc = "optsave"
  /\ LET g == job[j].g
         fenced == (~job[j].canOpt \/ job[j].optStale)
     IN IF OwnAny(j)
          THEN IF fenced
                 THEN /\ UNCHANGED <<optFail, late, staleOpt>>
                      /\ job' = [job EXCEPT ![j].pc = EndOfJob(j), ![j].optRes = "none"]
                 ELSE /\ optFail' = [optFail EXCEPT ![g] =
                                       IF job[j].optRes = "unavailable" THEN j ELSE 0]
                      /\ staleOpt' = (staleOpt \/ ~job[j].canOpt \/ job[j].optStale)
                      /\ Wrote(j)
                      /\ job' = [job EXCEPT ![j].pc = EndOfJob(j), ![j].optRes = "none"]
          ELSE /\ Moved(j)
               /\ UNCHANGED <<optFail, late, staleOpt>>
  /\ UNCHANGED <<holder, failLine, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame>>

TheWriteAheadPlans(j, calls) ==
  /\ job[j].pc = "ahead"
  /\ calls \in BOOLEAN
  /\ IF ~calls \/ job[j].textStale
       THEN job' = [job EXCEPT ![j].pc = "drop"]
       ELSE IF OwnAny(j) THEN job' = [job EXCEPT ![j].pc = "aheadcall"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheWriteAheadCallAnswers(j) ==
  /\ job[j].pc = "aheadcall"
  /\ job' = [job EXCEPT ![j].pc = "aheadsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheWriteAheadCallFails(j) ==
  /\ job[j].pc = "aheadcall"
  /\ job' = [job EXCEPT ![j].pc = "drop"]
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheWriteAheadIsSaved(j, more) ==
  /\ job[j].pc = "aheadsave"
  /\ more \in BOOLEAN
  /\ IF OwnAny(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF more THEN "aheadnext" ELSE "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheWriteAheadSaveFails(j) ==
  /\ job[j].pc = "aheadsave"
  /\ IF OwnAny(j) THEN job' = [job EXCEPT ![j].pc = "drop"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheNextWriteAheadCallStarts(j) ==
  /\ job[j].pc = "aheadnext"
  /\ IF OwnAny(j) THEN job' = [job EXCEPT ![j].pc = "aheadcall"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, statusAns, nextJob>>
  /\ JobSide /\ GhostsSame

TheFailureLineIsSaved(j) ==
  /\ job[j].pc = "endfail"
  /\ IF OwnActive(j)
       THEN /\ failLine' = [failLine EXCEPT ![job[j].g] = j]
            /\ statusAns' = [statusAns EXCEPT ![job[j].g] = "none"]
            /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED <<failLine, statusAns, late>>
  /\ UNCHANGED <<holder, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, settingsActive, badAccept, deletedActive,
                 badStatus, badConfig, wrongGame, staleOpt>>

TheJobEnds(j) ==
  /\ job[j].pc = "drop"
  /\ LET g == job[j].g IN
       /\ holder' =
            CASE holder[g].kind = "run" /\ holder[g].job = j ->
                   [holder EXCEPT ![g] = [@ EXCEPT !.job = NoJob]]
              [] holder[g].kind = "job" /\ holder[g].job = j ->
                   [holder EXCEPT ![g] =
                      IF @.tail = {} THEN Idle ELSE [@ EXCEPT !.job = NoJob, !.sendFree = TRUE]]
              [] holder[g].kind = "job" /\ j \in holder[g].tail ->
                   LET t2 == holder[g].tail \ {j} IN
                     [holder EXCEPT ![g] =
                        IF @.job = NoJob /\ t2 = {} THEN Idle ELSE [@ EXCEPT !.tail = t2]]
              [] OTHER -> holder
       /\ statusAns' = IF OwnAny(j) THEN [statusAns EXCEPT ![g] = "none"] ELSE statusAns
  /\ job' = [job EXCEPT ![j] = Done(@, @.fail)]
  /\ UNCHANGED <<failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

TheRunAccepts(r, readOk, pick) ==
  /\ run[r].pc = "accept"
  /\ readOk \in BOOLEAN
  /\ LET g == run[r].g
         ours == holder[g].kind = "run" /\ holder[g].run = r
         d == run[r].done + (IF run[r].after /\ last[g] = "narr" THEN 1 ELSE 0)
         j == nextJob
         startsAJob == ours /\ holder[g].job = NoJob /\ readOk /\ d < Budget
     IN
     /\ pick \in (IF startsAJob /\ last[g] = "narr" THEN {"impersonate", "action"} ELSE {"impersonate"})
     /\ CASE ~ours ->
            /\ readOk
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "stopped"]
            /\ UNCHANGED <<holder, failLine, statusAns, job, nextJob, badAccept>>
       [] ours /\ holder[g].job # NoJob ->
            /\ readOk
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "notAccepted"]
            /\ UNCHANGED <<holder, failLine, statusAns, job, nextJob, badAccept>>
       [] ours /\ ~readOk ->
            /\ failLine' = [failLine EXCEPT ![g] = -1]
            /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
            /\ holder' = [holder EXCEPT ![g] = Idle]
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "notAccepted",
                                  ![r].endLine = failLine'[g], ![r].endIdle = TRUE]
            /\ UNCHANGED <<job, nextJob, badAccept>>
       [] ours /\ readOk /\ d >= Budget ->
            /\ holder' = [holder EXCEPT ![g] = Idle]
            /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "budget", ![r].done = d]
            /\ UNCHANGED <<failLine, job, nextJob, badAccept>>
       [] ours /\ readOk /\ d < Budget ->
            /\ j \in JobIds
            /\ failLine' = [failLine EXCEPT ![g] = 0]
            /\ statusAns' = [statusAns EXCEPT ![g] = "none"]
            /\ holder' = [holder EXCEPT ![g] = [@ EXCEPT !.job = j, !.done = d]]
            /\ job' = [job EXCEPT ![j] =
                         [NoJobState EXCEPT !.g = g, !.run = r, !.pc = "start", !.opt = "after",
                            !.kind = IF last[g] = "input" THEN "continue" ELSE pick]]
            /\ nextJob' = nextJob + 1
            /\ run' = [run EXCEPT ![r].pc = "job", ![r].done = d, ![r].job = j]
            /\ badAccept' = (badAccept \/ r \in cutRuns)
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, optFail, last, gameMode, nextRun, pending, cut, cutRuns, late, storyBusy, settingsRun,
                 settingsActive, deletedActive, badStatus, badConfig, wrongGame, staleOpt>>

TheRunSeesItsJobEnd(r) ==
  /\ run[r].pc = "job"
  /\ job[run[r].job].pc = "done"
  /\ LET f == job[run[r].job].fail IN
       run' = [run EXCEPT
                 ![r].pc = IF f = "none" THEN "accept" ELSE "end",
                 ![r].after = (f = "none"),
                 ![r].end = CASE f = "none" -> "none"
                              [] f = "line" -> "jobFailed"
                              [] OTHER -> "stopped"]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, holder, failLine, optFail,
                 last, gameMode, statusAns, nextJob, nextRun, job, pending>>
  /\ GhostsSame

TheRunEnds(r) ==
  /\ run[r].pc = "end"
  /\ LET g == run[r].g
         ours == holder[g].kind = "run" /\ holder[g].run = r
         h2 == IF ours THEN [holder EXCEPT ![g] = Idle] ELSE holder
     IN /\ holder' = h2
        /\ statusAns' = IF ours THEN [statusAns EXCEPT ![g] = "none"] ELSE statusAns
        /\ run' = IF run[r].end = "notAccepted" /\ run[r].endIdle
                     THEN [run EXCEPT ![r].pc = "over"]
                     ELSE [run EXCEPT ![r].pc = "over", ![r].endLine = failLine[g],
                                      ![r].endIdle = ~(h2[g].kind = "run" /\ h2[g].run = r)]
  /\ UNCHANGED <<exists, fresh, active, shownGame, draftGame, pointerBy, failLine, optFail, last,
                 gameMode, nextJob, nextRun, job, pending>>
  /\ GhostsSame

Rest ==
  /\ \A j \in JobIds : job[j].pc \in {"idle", "done"}
  /\ \A r \in RunIds : run[r].pc \in {"idle", "over"}
  /\ pending.delete = {} /\ pending.reset = 0
  /\ pending.create = 0 /\ pending.switch = {}
  /\ pending.status.g = 0 /\ pending.cfg.g = 0
  /\ UNCHANGED vars

Next ==
  \/ ClientLoadsScreen
  \/ ClientTypesDraft
  \/ ClientClearsDraft
  \/ \E g \in AllGames, k \in PlainKinds : YouStartAJob(g, k)
  \/ \E g \in AllGames : TheAcceptCannotRead(g)
  \/ \E g \in AllGames : YouStartAutoplay(g)
  \/ \E g \in AllGames : YouPressStop(g)
  \/ \E g \in AllGames : YouReadStatus(g)
  \/ TheStatusReadsFailLine
  \/ \E n \in NewGames : YouResetTheGame(n)
  \/ TheResetMovesThePointer
  \/ \E n \in NewGames : YouCreateAGame(n)
  \/ TheCreateMovesThePointer
  \/ \E g \in AllGames : YouDeleteAGame(g)
  \/ \E g \in AllGames : TheDeleteRemovesTheGame(g)
  \/ \E g \in AllGames : YouSwitchTheGame(g)
  \/ \E g \in AllGames : TheSwitchSetsThePointer(g)
  \/ \E g \in AllGames : YouEditAMessage(g)
  \/ \E g \in AllGames : YouShowADraft(g)
  \/ \E g \in AllGames : YouSwitchOrDeleteASwipe(g)
  \/ \E g \in AllGames, m \in Modes : YouSaveTheGameSettings(g, m)
  \/ TheConfigSaveLands
  \/ \E j \in JobIds :
       \/ \E cuts \in BOOLEAN : AJobStartsAGeneration(j, cuts)
       \/ \E more \in BOOLEAN : TheMemoryWriterAnswers(j, more)
       \/ TheDraftMemoryWriterAnswers(j)
       \/ \E more \in BOOLEAN : TheDraftMemoryIsSaved(j, more)
       \/ TheMemoryWriterFails(j)
       \/ TheNextMemoryCallStarts(j)
       \/ TheNarrationStepReturns(j)
       \/ TheNarratorAnswers(j)
       \/ TheNarratorFails(j)
       \/ TheDraftCallAnswers(j)
       \/ TheDraftCallFails(j)
       \/ TheDraftIsSaved(j)
       \/ TheUsedDraftIsSaved(j)
       \/ TheTextIsSaved(j)
       \/ TheAnalysisStarts(j)
       \/ TheAnalysisAnswers(j)
       \/ \E fires \in BOOLEAN : TheStateIsSaved(j, fires)
       \/ TheOptionsRunFollows(j)
       \/ TheJobSkipsTheOptionsRun(j)
       \/ TheOptionsRunStarts(j)
       \/ \E ok \in BOOLEAN : TheOptionsCallEnds(j, ok)
       \/ TheOptionsAreSaved(j)
       \/ \E calls \in BOOLEAN : TheWriteAheadPlans(j, calls)
       \/ TheWriteAheadCallAnswers(j)
       \/ TheWriteAheadCallFails(j)
       \/ \E more \in BOOLEAN : TheWriteAheadIsSaved(j, more)
       \/ TheWriteAheadSaveFails(j)
       \/ TheNextWriteAheadCallStarts(j)
       \/ TheFailureLineIsSaved(j)
       \/ TheJobEnds(j)
  \/ \E r \in RunIds :
       \/ \E ok \in BOOLEAN, pick \in {"impersonate", "action"} : TheRunAccepts(r, ok, pick)
       \/ TheRunSeesItsJobEnd(r)
       \/ TheRunEnds(r)
  \/ Rest

Spec == Init /\ [][Next]_vars

Live(j) == job[j].pc \notin {"idle", "done"}

OneJob ==
  \A g \in AllGames :
    Cardinality({j \in JobIds : Live(j) /\ job[j].g = g /\ j \notin cut
                                /\ (holder[g].kind # "job" \/ j \notin holder[g].tail)}) <= 1

NoConcurrentNarration ==
  /\ \A g \in AllGames :
       Cardinality({j \in JobIds : job[j].g = g /\ j \notin cut /\ job[j].pc \in NarrPcs}) <= 1
  /\ \A g \in AllGames :
       holder[g].kind = "job" /\ holder[g].sendFree /\ holder[g].job # NoJob =>
         job[holder[g].job].pc \notin NarrPcs

SendFreeNoFailure ==
  \A g \in AllGames :
    holder[g].kind = "job" /\ holder[g].sendFree /\ holder[g].job # NoJob =>
      job[holder[g].job].fail = "none"

BusyRefusesStory == ~storyBusy

StoppedJobWritesNothing == ~late

StopNoFailureLine == \A g \in exists : failLine[g] \notin cut

StopClearsOptionsFailure == \A g \in exists : optFail[g] \notin cut

NextJobKeepsHolder ==
  \A j \in JobIds :
    Live(j) /\ j \notin cut =>
      (holder[job[j].g].job = j \/ (holder[job[j].g].kind = "job" /\ j \in holder[job[j].g].tail))

RunHoldsItsGame ==
  \A r \in RunIds :
    run[r].pc \in {"accept", "job"} /\ r \notin cutRuns =>
      holder[run[r].g].kind = "run" /\ holder[run[r].g].run = r

StoppedRunStartsNoJob == ~badAccept

RunRefusesGameSettings == ~settingsRun

ActiveJobRefusesGameSettings == ~settingsActive

RunEndReasons ==
  \A r \in RunIds : run[r].pc = "over" =>
    /\ run[r].end = "stopped" => r \in cutRuns
    /\ run[r].end = "jobFailed" => job[run[r].job].lineBy = "narrator"

BudgetBound == \A r \in RunIds : run[r].done <= Budget

RunFailureLineStays ==
  \A r \in RunIds :
    run[r].pc = "over" /\ r \notin cutRuns =>
      /\ run[r].end = "jobFailed" => run[r].endLine = run[r].job
      /\ run[r].end = "notAccepted" => run[r].endLine = -1

RunEndsIdle ==
  \A r \in RunIds : run[r].pc = "over" /\ r \notin cutRuns => run[r].endIdle

WriteAheadAfterNoFailure ==
  \A j \in JobIds : job[j].pc \in AheadPcs => job[j].fail = "none"

DeleteNotActive == ~deletedActive

DraftJobKeepsRequest ==
  \A j \in JobIds : job[j].kind = "draft" /\ job[j].g \in exists => job[j].asked

ActiveExists == pending.reset = 0 => active \in exists

StatusReadConsistent == ~badStatus

ConfigCheckMatchesWrite == ~badConfig

NamedGameMatchesActive == ~wrongGame

DockMatchesCurrentSwipe == ~staleOpt

StopLeavesIdle ==
  [][\A g \in AllGames : YouPressStop(g) =>
       /\ holder'[g].kind = "none"
       /\ failLine'[g] = 0
       /\ optFail'[g] = 0]_vars

ActionSavedWhole ==
  [][\A j \in JobIds :
       /\ job[j].kind = "action" /\ job[j].gen = "first"
       /\ job'[j].pc # job[j].pc /\ job'[j].pc # "analyse"
       => last'[job[j].g] = last[job[j].g]]_vars

SwipeClearsFailures ==
  [][\A g \in AllGames : YouSwitchOrDeleteASwipe(g) => failLine'[g] = 0 /\ optFail'[g] = 0]_vars

====
