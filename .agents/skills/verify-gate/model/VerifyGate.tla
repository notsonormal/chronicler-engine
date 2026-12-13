---- MODULE VerifyGate ----
\* The gate of the Chronicler Engine, made from the code: the busy registry, the
\* Job id check, the Autoplay holder, stop, reset, delete, the active pointer, the
\* story writes and the Game settings write.
\*
\* Each action names the code function it mirrors. One action is one hold of
\* `BusyRegistry::hold` (src/application/generation/gate.rs), or one step outside
\* every hold (a model call, a read). SKILL.md lists the actions, the rules and the
\* places where one action covers more than one hold.
\*
\* The rules (the INVARIANTS and the PROPERTY at the end) come from docs/specs/.
\* Each one quotes its scenario.
EXTENDS Integers, FiniteSets

CONSTANTS
  Games0,       \* the Games that exist at the start
  NewGames,     \* the ids that a reset or a create can give to the Game it makes
  Active0,      \* the active Game at the start
  MaxJobs,      \* the number of Jobs that can be accepted (the job ids 1..MaxJobs)
  MaxRuns,      \* the number of Autoplay runs that can start (the run ids 1..MaxRuns)
  Budget,       \* the budget of each run, in cycles
  PlainKinds,   \* the kinds of plain Job a request can start: "action", "options", "draft"
                \* (a Draft Job of a new request), "use" (the use of a Draft)
  Env           \* the requests that this config allows

AllGames == Games0 \cup NewGames
JobIds == 1..MaxJobs
RunIds == 1..MaxRuns
NoJob == 0

\* The values of the fields below. `fail` is the failure that the Job carries to its end.
JobPcs == {"idle", "start", "memory", "memsave", "memnext", "memstep", "call", "save", "draftcall",
           "draftsave", "usesave", "analyse", "quant", "update",
           "afterGens", "optstart", "optcall", "optsave", "ahead", "aheadcall", "aheadsave", "aheadnext",
           "endfail", "drop", "done"}
\* The states of the write ahead, after the Options step.
AheadPcs == {"ahead", "aheadcall", "aheadsave", "aheadnext"}
JobKinds == {"none", "action", "options", "impersonate", "continue", "draft", "use"}
RunPcs == {"idle", "accept", "job", "end", "over"}
RunEnds == {"none", "stopped", "budget", "jobFailed", "notAccepted"}

VARIABLES
  exists,       \* the Games whose rows exist
  fresh,        \* the ids of NewGames that no reset or create has used yet (a Game id is never used twice)
  active,       \* ActiveGame: the active Game
  pointerBy,    \* the request that holds the mutex of ActiveGame (the outer lock), or "none"
  holder,       \* BusyRegistry: the holder of each Game ("none" = idle)
  failLine,     \* the failure line of each Game: 0 none, -1 an accept's line, j the line of Job j
  optFail,      \* the Options failure of the dock of each Game: 0 none, j the failure of Job j
  last,         \* the type of the last Message of each Game: "narr" or "input"
  nextJob,      \* the next job id
  nextRun,      \* the next run id
  job,          \* the state of each Job
  run,          \* the state of each Autoplay run
  pending,      \* the two-part requests in flight: a delete past its check, a reset or a
                \* create before its pointer move, a switch past its Game read
  \* Ghost variables: they record what the rules read, and no code reads them.
  cut,          \* the Jobs whose entry a stop, a reset or a delete removed
  cutRuns,      \* the runs whose holder a stop, a reset or a delete removed
  late,         \* a write of a cut Job landed
  storyBusy,    \* a story write or a Job start landed while the Game had a holder
  settingsRun,  \* a Game settings write landed while a run held the Game
  badAccept,    \* a cut run accepted a Job
  deletedActive \* a delete removed the active Game

vars == <<exists, fresh, active, pointerBy, holder, failLine, optFail, last, nextJob, nextRun, job, run,
          pending, cut, cutRuns, late, storyBusy, settingsRun, badAccept, deletedActive>>

Idle == [kind |-> "none", job |-> NoJob, run |-> 0, done |-> 0]
\* `asked` is a record of the Game, kept on the Job for short: the chat of the last Message
\* holds the request of this Draft Job.
NoJobState == [g |-> 0, run |-> 0, kind |-> "none", pc |-> "idle", gen |-> "first",
               narr |-> FALSE, text |-> FALSE, fail |-> "none", lineBy |-> "none", opt |-> "none",
               optRes |-> "none", asked |-> FALSE]
NoRunState == [g |-> 0, pc |-> "idle", done |-> 0, after |-> FALSE, job |-> NoJob,
               end |-> "none", endLine |-> 0, endIdle |-> FALSE]

TypeOK ==
  /\ exists \subseteq AllGames
  /\ active \in AllGames
  /\ pointerBy \in {"none", "switch", "delete", "reset", "create"}
  /\ \A g \in AllGames : holder[g].kind \in {"none", "job", "run"}
  /\ \A j \in JobIds : job[j].pc \in JobPcs /\ job[j].kind \in JobKinds
  /\ \A r \in RunIds : run[r].pc \in RunPcs /\ run[r].end \in RunEnds
  /\ cut \subseteq JobIds /\ cutRuns \subseteq RunIds

Init ==
  /\ exists = Games0
  /\ fresh = NewGames
  /\ active = Active0
  /\ pointerBy = "none"
  /\ holder = [g \in AllGames |-> Idle]
  /\ failLine = [g \in AllGames |-> 0]
  /\ optFail = [g \in AllGames |-> 0]
  /\ last = [g \in AllGames |-> "narr"]
  /\ nextJob = 1
  /\ nextRun = 1
  /\ job = [j \in JobIds |-> NoJobState]
  /\ run = [r \in RunIds |-> NoRunState]
  /\ pending = [delete |-> {}, reset |-> 0, create |-> 0, switch |-> {}]
  /\ cut = {}
  /\ cutRuns = {}
  /\ late = FALSE
  /\ storyBusy = FALSE
  /\ settingsRun = FALSE
  /\ badAccept = FALSE
  /\ deletedActive = FALSE

-----------------------------------------------------------------------------
\* Helpers

\* `JobWriter::hold`: the job entry of the Game's holder still holds this Job's id.
Own(j) == holder[job[j].g].job = j

\* A holder removal by a stop, a reset or a delete: its Job and its run are cut.
CutOf(g) ==
  /\ cut' = IF holder[g].job # NoJob THEN cut \cup {holder[g].job} ELSE cut
  /\ cutRuns' = IF holder[g].kind = "run" THEN cutRuns \cup {holder[g].run} ELSE cutRuns

\* A record write of Job j: it lands, and the ghost notes a write of a cut Job or a
\* write to a Game whose rows are gone.
Wrote(j) == late' = (late \/ j \in cut \/ job[j].g \notin exists)

\* The record of an ended Job keeps only what the run loop and the rules read, so
\* that two ended Jobs with the same outcome are one state. `DraftJobKeepsRequest` reads
\* whether the Job was a Draft Job and whether the chat holds its request.
Done(rec, fail) == [NoJobState EXCEPT !.g = rec.g, !.run = rec.run, !.pc = "done",
                                      !.fail = fail, !.lineBy = rec.lineBy,
                                      !.kind = IF rec.kind = "draft" THEN "draft" ELSE "none",
                                      !.asked = rec.asked]

\* The model call after the story memory writer: the Draft call of a Draft Job
\* (`Job::narrate_draft`), the narrator call of every other Job.
CallPc(j) == IF job[j].kind = "draft" THEN "draftcall" ELSE "call"

\* The Job ends with no further write: `JobFailure::EntryMoved`. The drop of the
\* `JobWriter` checks its id again, finds another entry, and does nothing.
Moved(j) == job' = [job EXCEPT ![j] = Done(@, "moved")]

\* `ActiveGame::lock`: the request takes the outer lock, and `PointerHold` drops it.
\* A switch, a delete, a create and a reset hold it from their check to their last write.
TakePointer(who) == pointerBy = "none" /\ pointerBy' = who
DropPointer(who) == pointerBy' = IF pointerBy = who THEN "none" ELSE pointerBy

GhostsSame == UNCHANGED <<cut, cutRuns, late, storyBusy, settingsRun, badAccept, deletedActive>>
JobSide == UNCHANGED <<exists, fresh, active, pointerBy, pending, nextRun, run>>

-----------------------------------------------------------------------------
\* Requests (the HTTP driving side)

\* `GameWriter::accept` (job.rs `Job::start`): in one hold, the busy check, the story
\* read, the plan, `accept_in_tx` (it clears the failure line, and for a Draft Job of a
\* new request (`JobPlan::Draft` with a request) it saves the request in the same
\* transaction), and the job entry. A Draft Job of `POST /rewrite/new-draft` saves no
\* request: the model leaves it out, as it writes less than the Draft Job of a request.
YouStartAJob(g, k) ==
  /\ "plain" \in Env
  /\ g \in exists
  /\ k \in PlainKinds
  /\ nextJob \in JobIds
  /\ holder[g].kind = "none"                         \* `require_idle`
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ holder' = [holder EXCEPT ![g] = [Idle EXCEPT !.kind = "job", !.job = nextJob]]
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ job' = [job EXCEPT ![nextJob] =
               [NoJobState EXCEPT !.g = g, !.kind = k,
                  !.pc = CASE k = "options" -> "optstart"
                           [] k = "use" -> "usesave"
                           [] OTHER -> "start",
                  !.opt = CASE k = "options" -> "ondemand"
                            [] k = "draft" -> "none"
                            [] OTHER -> "after",
                  !.asked = (k = "draft")]]
  /\ nextJob' = nextJob + 1
  /\ UNCHANGED <<exists, fresh, active, pointerBy, optFail, last, nextRun, run, pending,
                 cut, cutRuns, late, settingsRun, badAccept, deletedActive>>

\* `GameWriter::accept`, the branch where the story read or a record check fails:
\* `not_accepted_with_failure` writes the failure line, and no entry is made.
TheAcceptCannotRead(g) ==
  /\ "plain" \in Env
  /\ g \in exists
  /\ holder[g].kind = "none"
  /\ failLine' = [failLine EXCEPT ![g] = -1]
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, optFail, last, nextJob, nextRun, job, run,
                 pending>>
  /\ GhostsSame

\* `GameWriter::reserve_for_autoplay` (driver.rs `AutoplayRun::start`).
YouStartAutoplay(g) ==
  /\ "run" \in Env
  /\ g \in exists
  /\ nextRun \in RunIds
  /\ holder[g].kind = "none"                         \* `require_idle`
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ holder' = [holder EXCEPT ![g] = [Idle EXCEPT !.kind = "run", !.run = nextRun]]
  /\ run' = [run EXCEPT ![nextRun] = [NoRunState EXCEPT !.g = g, !.pc = "accept"]]
  /\ nextRun' = nextRun + 1
  /\ UNCHANGED <<exists, fresh, active, pointerBy, failLine, optFail, last, nextJob, job, pending,
                 cut, cutRuns, late, settingsRun, badAccept, deletedActive>>

\* `GameWriter::stop`: the dock read goes first, then the holder goes, and one
\* transaction clears the failure line and the Options failure.
\* The branch where the dock read fails changes nothing (dashboard.md 39.8).
YouPressStop(g) ==
  /\ "stop" \in Env
  /\ g \in exists
  /\ holder' = [holder EXCEPT ![g] = Idle]
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ optFail' = [optFail EXCEPT ![g] = 0]
  /\ CutOf(g)
  /\ UNCHANGED <<exists, fresh, active, pointerBy, last, nextJob, nextRun, job, run, pending,
                 late, storyBusy, settingsRun, badAccept, deletedActive>>

\* `GameCatalogue::reset`: it takes the outer lock, then `GameWriter::replace` in one
\* hold creates the new Game, removes the old holder and deletes the old Game.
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
       /\ CutOf(g)
  /\ pending' = [pending EXCEPT !.reset = n]
  /\ UNCHANGED <<active, failLine, optFail, last, nextJob, nextRun, job, run,
                 late, storyBusy, settingsRun, badAccept, deletedActive>>

\* `GameCatalogue::reset`, its last line: `PointerHold::set_new`, then the lock drops.
TheResetMovesThePointer ==
  /\ pending.reset # 0
  /\ active' = pending.reset
  /\ DropPointer("reset")
  /\ pending' = [pending EXCEPT !.reset = 0]
  /\ UNCHANGED <<exists, fresh, holder, failLine, optFail, last, nextJob, nextRun, job, run>>
  /\ GhostsSame

\* `GameCatalogue::create_game`: it takes the outer lock, then `GameWriter::create` in
\* one hold writes the new Game, which no holder holds.
YouCreateAGame(n) ==
  /\ "create" \in Env
  /\ pending.create = 0
  /\ n \in fresh
  /\ TakePointer("create")
  /\ fresh' = fresh \ {n}
  /\ exists' = exists \cup {n}
  /\ pending' = [pending EXCEPT !.create = n]
  /\ UNCHANGED <<active, holder, failLine, optFail, last, nextJob, nextRun, job, run>>
  /\ GhostsSame

\* `GameCatalogue::create_game`, its last step: `PointerHold::set_new`, then the lock drops.
TheCreateMovesThePointer ==
  /\ pending.create # 0
  /\ active' = pending.create
  /\ DropPointer("create")
  /\ pending' = [pending EXCEPT !.create = 0]
  /\ UNCHANGED <<exists, fresh, holder, failLine, optFail, last, nextJob, nextRun, job, run>>
  /\ GhostsSame

\* `GameCatalogue::delete_game`, its first lines: it takes the outer lock, then checks
\* the Game against the active Game. A refused delete changes nothing.
YouDeleteAGame(g) ==
  /\ "delete" \in Env
  /\ g \in exists
  /\ g \notin pending.delete
  /\ TakePointer("delete")
  /\ active # g
  /\ pending' = [pending EXCEPT !.delete = @ \cup {g}]
  /\ UNCHANGED <<exists, fresh, active, holder, failLine, optFail, last, nextJob, nextRun,
                 job, run>>
  /\ GhostsSame

\* `GameWriter::delete`: one hold removes the holder and the rows of the Game. Then the
\* outer lock drops.
TheDeleteRemovesTheGame(g) ==
  /\ g \in pending.delete
  /\ exists' = exists \ {g}
  /\ holder' = [holder EXCEPT ![g] = Idle]
  /\ CutOf(g)
  /\ deletedActive' = (deletedActive \/ (active = g /\ g \in exists))
  /\ DropPointer("delete")
  /\ pending' = [pending EXCEPT !.delete = @ \ {g}]
  /\ UNCHANGED <<fresh, active, failLine, optFail, last, nextJob, nextRun, job, run,
                 late, storyBusy, settingsRun, badAccept>>

\* `GameCatalogue::switch_game`, its first lines: it takes the outer lock, then reads the
\* Game. A Game that is not found, or that is already active, changes nothing.
YouSwitchTheGame(g) ==
  /\ "switch" \in Env
  /\ g \in exists
  /\ g \notin pending.switch
  /\ TakePointer("switch")
  /\ active # g
  /\ pending' = [pending EXCEPT !.switch = @ \cup {g}]
  /\ UNCHANGED <<exists, fresh, active, holder, failLine, optFail, last, nextJob, nextRun,
                 job, run>>
  /\ GhostsSame

\* `PointerHold::set`: the touch of the Game and the pointer move, then the lock drops.
\* The touch answers `Ok` when no row matches, so the move does not check the Game again.
TheSwitchSetsThePointer(g) ==
  /\ g \in pending.switch
  /\ active' = g
  /\ DropPointer("switch")
  /\ pending' = [pending EXCEPT !.switch = @ \ {g}]
  /\ UNCHANGED <<exists, fresh, holder, failLine, optFail, last, nextJob, nextRun, job, run>>
  /\ GhostsSame

\* `GameWriter::edit`: the busy check, then the text write. It changes no variable of the
\* model, because the model leaves out the story content (SKILL.md, Scope).
YouEditAMessage(g) ==
  /\ "story" \in Env
  /\ g \in exists
  /\ holder[g].kind = "none"                         \* `require_idle`
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, failLine, optFail, last, nextJob, nextRun,
                 job, run, pending, cut, cutRuns, late, settingsRun, badAccept, deletedActive>>

\* `GameWriter::show_draft`: the busy check, then the chat write that makes another Draft
\* the shown one. It is not a Job. It changes no variable of the model, because the model
\* leaves out the chat content.
YouShowADraft(g) ==
  /\ "story" \in Env
  /\ g \in exists
  /\ holder[g].kind = "none"                         \* `require_idle`
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, failLine, optFail, last, nextJob, nextRun,
                 job, run, pending, cut, cutRuns, late, settingsRun, badAccept, deletedActive>>

\* `GameWriter::switch_swipe` and `GameWriter::delete_last`: the busy check, the
\* write, and `clear_failure_and_put_dock` (the failure line and the Options failure go).
YouSwitchOrDeleteASwipe(g) ==
  /\ "story" \in Env
  /\ g \in exists
  /\ holder[g].kind = "none"                         \* `require_idle`
  /\ storyBusy' = (storyBusy \/ holder[g].kind # "none")
  /\ failLine' = [failLine EXCEPT ![g] = 0]
  /\ optFail' = [optFail EXCEPT ![g] = 0]
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, last, nextJob, nextRun, job, run, pending,
                 cut, cutRuns, late, settingsRun, badAccept, deletedActive>>

\* `GameWriter::save_game_settings` (from catalogue.rs `save_game_settings`): refused while an Autoplay
\* run holds the Game. On an idle Game it changes no variable, because the model leaves out the
\* Game settings (SKILL.md, Scope).
YouSaveTheGameSettings(g) ==
  /\ "settings" \in Env
  /\ g \in exists
  /\ holder[g].kind # "run"
  /\ settingsRun' = (settingsRun \/ holder[g].kind = "run")
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, failLine, optFail, last, nextJob, nextRun,
                 job, run, pending, cut, cutRuns, late, storyBusy, badAccept, deletedActive>>

-----------------------------------------------------------------------------
\* One Job (job.rs `Job::run` and `Job::generate`, through `JobWriter`)

\* `JobWriter::start_generation`, then `run_step` and its `JobWriter::step` hold before
\* the narrator call; only reads sit between these holds, and `start_generation` sets
\* the pending row of the job entry, which no rule reads. For the first
\* generation of an Action, this action also covers the room check (a read) and the
\* build of the pending Input (`PendingInput`), which writes no record: the Input is
\* saved with the text, in `TheTextIsSaved`. `cuts` is the branch of `Job::narrate` where
\* Messages that the story memory does not cover leave the history: the action then
\* also covers the hold of `JobWriter::step(Step::WritingStoryMemory)` before the first
\* writer call of `Job::narrate_over_one_cut`, because only reads sit between these holds.
\* In the other branch `Job::narrate_over_one_cut` makes no writer call (no Message leaves,
\* or the Narration Connection gives no call settings, which `Job::write_entries`
\* logs), and the action also covers its last hold, `JobWriter::step(kind.step())`,
\* for the same reason.
\* A Draft Job (`Job::write_draft`) takes the same holds: the `run_step` hold of its room
\* check, the `run_step` hold of `Job::narrate_draft`, then the first
\* `JobWriter::step(Step::WritingStoryMemory)` hold of `Job::run_writer_calls` or, with no
\* writer call, `JobWriter::step(Kind::Draft.step())` before the Draft call.
\* The model keeps no story content, so either branch can happen in each generation.
AJobStartsAGeneration(j, cuts) ==
  /\ job[j].pc = "start"
  /\ cuts \in BOOLEAN
  /\ IF Own(j)
       THEN job' = [job EXCEPT ![j].pc = IF cuts THEN "memory" ELSE CallPc(j)]
       ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate_over_one_cut`: one story memory writer call, outside every hold. It
\* writes no record: its memory entries go to the next writer call, the narrator call
\* and the text save, which writes them in the transaction of the text. `more` is the
\* branch where the cut has a further writer call: the Job runs the calls one after
\* the other.
TheMemoryWriterAnswers(j, more) ==
  /\ job[j].pc = "memory"
  /\ job[j].kind # "draft"
  /\ more \in BOOLEAN
  /\ job' = [job EXCEPT ![j].pc = IF more THEN "memnext" ELSE "memstep"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::run_writer_calls` of a Draft Job (`EntriesLand::InRewrittenSwipe`): one story
\* memory writer call, outside every hold. Its entries do not wait for a text: no Swipe
\* follows a Draft, so the next action saves them at once.
TheDraftMemoryWriterAnswers(j) ==
  /\ job[j].pc = "memory"
  /\ job[j].kind = "draft"
  /\ job' = [job EXCEPT ![j].pc = "memsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `JobWriter::save_memory_entries` in a Draft Job: the entries of one writer call land at
\* once on the active Swipe of the last Message, the Message that the Draft rewrites.
\* `more` is the branch where the cut has a further writer call. A stop, a reset or a
\* delete during the call ends the Job here, and the entries of that call land nowhere;
\* the entries of the calls before it stay (story_memory.md 46.32). A failed save is a
\* storage fault (SKILL.md, Scope).
TheDraftMemoryIsSaved(j, more) ==
  /\ job[j].pc = "memsave"
  /\ more \in BOOLEAN
  /\ IF Own(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF more THEN "memnext" ELSE "memstep"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `Job::narrate_over_one_cut`, a failed writer call: it ends the run of writer calls.
\* The Job keeps the earlier memory entries and goes on to its narrator call. It saves
\* no failure line.
TheMemoryWriterFails(j) ==
  /\ job[j].pc = "memory"
  /\ job' = [job EXCEPT ![j].pc = "memstep"]          \* the earlier memory entries stay
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate_over_one_cut`, the `JobWriter::step(Step::WritingStoryMemory)` hold
\* before each later writer call. A stop, a reset or a delete during the call before
\* ends the Job here.
TheNextMemoryCallStarts(j) ==
  /\ job[j].pc = "memnext"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = "memory"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate_over_one_cut`, its last line: the `JobWriter::step(kind.step())` hold
\* sets the name of the narration step again. A stop, a reset or a delete during the
\* writer call ends the Job here, before its narrator call. In a Draft Job, it is the
\* `JobWriter::step(Kind::Draft.step())` hold of `Job::narrate_draft` before the Draft call.
TheNarrationStepReturns(j) ==
  /\ job[j].pc = "memstep"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = CallPc(j)] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate`: the model call, outside every hold.
TheNarratorAnswers(j) ==
  /\ job[j].pc = "call"
  /\ job' = [job EXCEPT ![j].pc = "save"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate` fails: the generation ends with a failure line (`JobFailure::Line`).
TheNarratorFails(j) ==
  /\ job[j].pc = "call"
  /\ job' = [job EXCEPT ![j].pc = "afterGens", ![j].fail = "line", ![j].lineBy = "narrator"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::narrate_draft`: the Draft call (`Narrator::write_draft`), outside every hold.
TheDraftCallAnswers(j) ==
  /\ job[j].pc = "draftcall"
  /\ job' = [job EXCEPT ![j].pc = "draftsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* The Draft call fails: `Job::run` ends the Draft Job with its failure line. No
\* Quantifier, no Options and no write ahead follow a Draft Job.
TheDraftCallFails(j) ==
  /\ job[j].pc = "draftcall"
  /\ job' = [job EXCEPT ![j].pc = "endfail", ![j].fail = "line", ![j].lineBy = "narrator"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::write_draft`, its last line: the `run_step` hold, then `JobWriter::save_draft`,
\* with no model call between. The Draft lands in the chat and nothing of the story
\* changes. Then the Job ends with no failure.
TheDraftIsSaved(j) ==
  /\ job[j].pc = "draftsave"
  /\ IF Own(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* The use of a Draft (`TextSource::UsedDraft` in `Job::generate`): the `run_step` hold of
\* the room check, then the `run_step` hold and `JobWriter::save_used_draft`, with no
\* model call between. One transaction adds the Draft as a new active Swipe of the last
\* Message, copies the memory entries and marks the Draft used. A Draft of a Narration
\* saves a Narration, so it empties the dock; a Draft of an Input does not. The type of
\* the last Message stays. Then the Quantifier, the Game rules, the Options and the
\* write ahead run as after a Retry. The model always takes the Quantifier, as it does
\* for every text: an order that `GenerationOrder::is_analysed` skips makes no further hold.
TheUsedDraftIsSaved(j) ==
  /\ job[j].pc = "usesave"
  /\ LET g == job[j].g
         savesNarr == last[g] = "narr"
     IN IF Own(j)
          THEN /\ optFail' = IF savesNarr THEN [optFail EXCEPT ![g] = 0] ELSE optFail
               /\ Wrote(j)
               /\ job' = [job EXCEPT ![j].pc = "analyse", ![j].narr = savesNarr, ![j].text = TRUE]
          ELSE /\ Moved(j)
               /\ UNCHANGED <<optFail, late>>
  /\ UNCHANGED <<holder, failLine, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `JobWriter::save_text`, with its `run_step` hold. For the first generation of an
\* Action, the one transaction saves the Input and its Narration together, so the
\* last Message is the Narration. A Narration and an event
\* Narration empty the dock (`empties_the_dock`), so the Options failure goes too.
TheTextIsSaved(j) ==
  /\ job[j].pc = "save"
  /\ LET g == job[j].g
         savesNarr == job[j].gen = "event" \/ job[j].kind \in {"action", "continue"}
     IN IF Own(j)
          THEN /\ last' = [last EXCEPT ![g] = IF savesNarr THEN "narr" ELSE "input"]
               /\ optFail' = IF savesNarr THEN [optFail EXCEPT ![g] = 0] ELSE optFail
               /\ Wrote(j)
               /\ job' = [job EXCEPT ![j].pc = "analyse", ![j].narr = (@ \/ savesNarr),
                                     ![j].text = TRUE]
          ELSE /\ Moved(j)
               /\ UNCHANGED <<last, optFail, late>>
  /\ UNCHANGED <<holder, failLine, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `run_step(Step::Quantifying)`: the `JobWriter::step` hold before the analysis call.
TheAnalysisStarts(j) ==
  /\ job[j].pc = "analyse"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = "quant"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::analyse`: the Quantifier call. It does not fail: a failed call gives the fallback.
TheAnalysisAnswers(j) ==
  /\ job[j].pc = "quant"
  /\ job' = [job EXCEPT ![j].pc = "update"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::update_state` and `JobWriter::save_state_update`, with the `run_step` hold.
\* The game rules fire a Trigger or not; a fired Trigger orders the event generation.
TheStateIsSaved(j, fires) ==
  /\ job[j].pc = "update"
  /\ fires \in BOOLEAN
  /\ fires => job[j].gen = "first"
  /\ IF Own(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF fires THEN "start" ELSE "afterGens",
                                  ![j].gen = IF fires THEN "event" ELSE @]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `Job::run` after its generations: `OptionsRun::follows`, and the toggle that
\* `options_enabled` reads. After the Options step, a Job with no failure that saved a
\* text (`SavedTexts::last`) writes ahead; every other Job goes to its end.
EndOfJob(j) ==
  CASE job[j].fail = "line" -> "endfail"
    [] job[j].text -> "ahead"
    [] OTHER -> "drop"

TheOptionsRunFollows(j) ==
  /\ job[j].pc = "afterGens"
  /\ job[j].opt = "after" /\ job[j].narr
  /\ job' = [job EXCEPT ![j].pc = "optstart"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

TheJobSkipsTheOptionsRun(j) ==
  /\ job[j].pc = "afterGens"
  /\ job' = [job EXCEPT ![j].pc = EndOfJob(j)]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::options_step`: the `run_step(Step::Options)` hold before the Options call.
TheOptionsRunStarts(j) ==
  /\ job[j].pc = "optstart"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = "optcall"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `AgentRunner::end_of_job`: the Options call. A failure gives `OptionsResult::Unavailable`.
TheOptionsCallEnds(j, ok) ==
  /\ job[j].pc = "optcall"
  /\ ok \in BOOLEAN
  /\ job' = [job EXCEPT ![j].pc = "optsave", ![j].optRes = IF ok THEN "offered" ELSE "unavailable"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `JobWriter::save_options`: a set clears the Options failure, and a failed run writes it.
TheOptionsAreSaved(j) ==
  /\ job[j].pc = "optsave"
  /\ IF Own(j)
       THEN /\ optFail' = [optFail EXCEPT ![job[j].g] =
                             IF job[j].optRes = "unavailable" THEN j ELSE 0]
            /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = EndOfJob(j), ![j].optRes = "none"]
       ELSE /\ Moved(j)
            /\ UNCHANGED <<optFail, late>>
  /\ UNCHANGED <<holder, failLine, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `Job::write_ahead`, the last part of `Job::run` before `end`: the reads of the story,
\* the Game and the settings, the plan of each next call and the choice of the largest
\* drop, all outside every hold. `calls` is the branch where that drop takes Messages
\* that no memory entry covers and the Narration Connection gives call settings: the
\* action then also covers the hold of `JobWriter::step(Step::WritingAhead)` before
\* the first writer call of `Job::run_writer_calls`, because only reads sit between. The
\* other branch makes no hold and goes to the end of the Job with no failure: no Message
\* to write, no call settings, or a failed read or plan, which `Job::write_ahead` logs.
TheWriteAheadPlans(j, calls) ==
  /\ job[j].pc = "ahead"
  /\ calls \in BOOLEAN
  /\ IF ~calls
       THEN job' = [job EXCEPT ![j].pc = "drop"]
       ELSE IF Own(j) THEN job' = [job EXCEPT ![j].pc = "aheadcall"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::run_writer_calls` in the write ahead: one story memory writer call, outside
\* every hold.
TheWriteAheadCallAnswers(j) ==
  /\ job[j].pc = "aheadcall"
  /\ job' = [job EXCEPT ![j].pc = "aheadsave"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* A failed writer call ends the run of writer calls. The entries of the calls before it
\* stay, and the Job goes to its end with no failure line and no further hold. So a stop
\* during a writer call that then fails ends the Job as `JobEnd::Done`, not as a moved
\* entry: its Autoplay run sees the stop at its next accept.
TheWriteAheadCallFails(j) ==
  /\ job[j].pc = "aheadcall"
  /\ job' = [job EXCEPT ![j].pc = "drop"]
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `JobWriter::save_memory_entries`: the entries of one writer call land at once in the
\* Swipe of the last text the Job saved. `more` is the branch where the plan has a
\* further writer call. A stop, a reset or a delete during the call ends the Job here,
\* and the entries of that call land nowhere.
TheWriteAheadIsSaved(j, more) ==
  /\ job[j].pc = "aheadsave"
  /\ more \in BOOLEAN
  /\ IF Own(j)
       THEN /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = IF more THEN "aheadnext" ELSE "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED late
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `JobWriter::save_memory_entries` whose transaction fails: the hold answers a failure
\* line, and `Job::write_ahead` logs it and ends the write ahead with no failure.
TheWriteAheadSaveFails(j) ==
  /\ job[j].pc = "aheadsave"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = "drop"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::run_writer_calls` in the write ahead: the `JobWriter::step(Step::WritingAhead)`
\* hold before each later writer call.
TheNextWriteAheadCallStarts(j) ==
  /\ job[j].pc = "aheadnext"
  /\ IF Own(j) THEN job' = [job EXCEPT ![j].pc = "aheadcall"] ELSE Moved(j)
  /\ UNCHANGED <<holder, failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

\* `Job::end` and `JobWriter::save_failure`: the failure line of the Job.
TheFailureLineIsSaved(j) ==
  /\ job[j].pc = "endfail"
  /\ IF Own(j)
       THEN /\ failLine' = [failLine EXCEPT ![job[j].g] = j]
            /\ Wrote(j)
            /\ job' = [job EXCEPT ![j].pc = "drop"]
       ELSE /\ Moved(j)
            /\ UNCHANGED <<failLine, late>>
  /\ UNCHANGED <<holder, optFail, last, nextJob>>
  /\ JobSide
  /\ UNCHANGED <<cut, cutRuns, storyBusy, settingsRun, badAccept, deletedActive>>

\* `impl Drop for JobWriter`: the entry goes only while it holds this Job's id. A plain
\* Job's holder goes with it; a run's holder stays, with no Job.
TheJobEnds(j) ==
  /\ job[j].pc = "drop"
  /\ LET g == job[j].g IN
       holder' = IF holder[g].job = j
                   THEN [holder EXCEPT ![g] =
                           IF @.kind = "run" THEN [@ EXCEPT !.job = NoJob] ELSE Idle]
                   ELSE holder
  /\ job' = [job EXCEPT ![j] = Done(@, @.fail)]
  /\ UNCHANGED <<failLine, optFail, last, nextJob>>
  /\ JobSide /\ GhostsSame

-----------------------------------------------------------------------------
\* One Autoplay run (driver.rs `AutoplayRun::run_jobs`)

\* `GameWriter::accept_for_autoplay`, in one hold: the run check, the story read,
\* `AutoplayRun::decide` (the cycle count and the budget), and `plan_and_start`.
\* `readOk` FALSE is the branch where the story read or a record check fails.
TheRunAccepts(r, readOk) ==
  /\ run[r].pc = "accept"
  /\ readOk \in BOOLEAN
  /\ LET g == run[r].g
         ours == holder[g].kind = "run" /\ holder[g].run = r
         d == run[r].done + (IF run[r].after /\ last[g] = "narr" THEN 1 ELSE 0)
         j == nextJob
     IN
     CASE ~ours ->                                    \* `AutoplayAccept::Ended`
            /\ readOk
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "stopped"]
            /\ UNCHANGED <<holder, failLine, job, nextJob, badAccept>>
       [] ours /\ holder[g].job # NoJob ->            \* its own Job in flight: unreachable
            /\ readOk
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "notAccepted"]
            /\ UNCHANGED <<holder, failLine, job, nextJob, badAccept>>
       [] ours /\ ~readOk ->                          \* `AutoplayAccept::NotAccepted`
            /\ failLine' = [failLine EXCEPT ![g] = -1]
            /\ holder' = [holder EXCEPT ![g] = Idle]
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "notAccepted",
                                  ![r].endLine = failLine'[g], ![r].endIdle = TRUE]
            /\ UNCHANGED <<job, nextJob, badAccept>>
       [] ours /\ readOk /\ d >= Budget ->            \* `AutoplayAccept::Finished`
            /\ holder' = [holder EXCEPT ![g] = Idle]
            /\ run' = [run EXCEPT ![r].pc = "end", ![r].end = "budget", ![r].done = d]
            /\ UNCHANGED <<failLine, job, nextJob, badAccept>>
       [] ours /\ readOk /\ d < Budget ->             \* `AutoplayAccept::Accepted`
            /\ j \in JobIds
            /\ failLine' = [failLine EXCEPT ![g] = 0]
            /\ holder' = [holder EXCEPT ![g] = [@ EXCEPT !.job = j, !.done = d]]
            /\ job' = [job EXCEPT ![j] =
                         [NoJobState EXCEPT !.g = g, !.run = r, !.pc = "start", !.opt = "after",
                            !.kind = IF last[g] = "input" THEN "continue" ELSE "impersonate"]]
            /\ nextJob' = nextJob + 1
            /\ run' = [run EXCEPT ![r].pc = "job", ![r].done = d, ![r].job = j]
            /\ badAccept' = (badAccept \/ r \in cutRuns)
  /\ UNCHANGED <<exists, fresh, active, pointerBy, optFail, last, nextRun, pending,
                 cut, cutRuns, late, storyBusy, settingsRun, deletedActive>>

\* `Job::run_accepted` returns its `JobEnd` to the loop.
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
  /\ UNCHANGED <<exists, fresh, active, pointerBy, holder, failLine, optFail, last, nextJob, nextRun,
                 job, pending>>
  /\ GhostsSame

\* `impl Drop for AutoplayRun` and `GameWriter::end_autoplay`: the holder goes only
\* while it names this run. The ghost fields note the failure line at the moment the
\* run lets go of the Game (for `NotAccepted`, that is the accept itself), and
\* whether the run still holds the Game (a request that came after the run let go of
\* the Game can hold it again, and that is not a break).
TheRunEnds(r) ==
  /\ run[r].pc = "end"
  /\ LET g == run[r].g
         ours == holder[g].kind = "run" /\ holder[g].run = r
         h2 == IF ours THEN [holder EXCEPT ![g] = Idle] ELSE holder
     IN /\ holder' = h2
        /\ run' = IF run[r].end = "notAccepted" /\ run[r].endIdle
                     THEN [run EXCEPT ![r].pc = "over"]
                     ELSE [run EXCEPT ![r].pc = "over", ![r].endLine = failLine[g],
                                      ![r].endIdle = ~(h2[g].kind = "run" /\ h2[g].run = r)]
  /\ UNCHANGED <<exists, fresh, active, pointerBy, failLine, optFail, last, nextJob, nextRun, job, pending>>
  /\ GhostsSame

\* Every process has ended and no request can start more work. TLC sees no deadlock here.
Rest ==
  /\ \A j \in JobIds : job[j].pc \in {"idle", "done"}
  /\ \A r \in RunIds : run[r].pc \in {"idle", "over"}
  /\ pending.delete = {} /\ pending.reset = 0
  /\ pending.create = 0 /\ pending.switch = {}
  /\ UNCHANGED vars

Next ==
  \/ \E g \in AllGames, k \in PlainKinds : YouStartAJob(g, k)
  \/ \E g \in AllGames : TheAcceptCannotRead(g)
  \/ \E g \in AllGames : YouStartAutoplay(g)
  \/ \E g \in AllGames : YouPressStop(g)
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
  \/ \E g \in AllGames : YouSaveTheGameSettings(g)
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
       \/ \E ok \in BOOLEAN : TheRunAccepts(r, ok)
       \/ TheRunSeesItsJobEnd(r)
       \/ TheRunEnds(r)
  \/ Rest

Spec == Init /\ [][Next]_vars

-----------------------------------------------------------------------------
\* The rules. Each one quotes the spec scenario it checks; SKILL.md has the list.

Live(j) == job[j].pc \notin {"idle", "done"}

\* actions.md 3.5: "one Action is accepted and the other is refused with 409".
OneJob ==
  \A g \in AllGames : Cardinality({j \in JobIds : Live(j) /\ job[j].g = g /\ j \notin cut}) <= 1

\* screen.md 45.17: "Given a Job holds the Game ... Then each response status is 409".
\* rewrite.md 47.32: "Each route is refused while the Game is busy, before its other
\* checks ... Then each response is 409 ... And the chat is as it was".
BusyRefusesStory == ~storyBusy

\* dashboard.md 39.5: "the story log holds no Input and no Narration of the stopped Job";
\* reset.md 7.3: "no Input and no Narration of the Job the reset ended";
\* dashboard.md 39.4: "the Narration, with no room on the Narration"; and its row of the
\* writer call after the Narration: "the Narration and the room it arrived in, and no
\* memory entry of the held call".
\* rewrite.md 47.42: "When the held Draft answer arrives after the stop Then the panel shows
\* the request "Shorter" with no Draft under it"; rewrite.md 47.43: "And the Quantifier answer
\* arrives after the stop ... And the story log shows no room on that Message";
\* story_memory.md 46.32: "And the held writer answer arrives after the stop Then the last
\* Narration still has 1 Swipe".
StoppedJobWritesNothing == ~late

\* dashboard.md 39.4: "And the status display answers with no failure line".
StopNoFailureLine == \A g \in exists : failLine[g] \notin cut

\* options.md 24.5: "When the client POST /status/reset-busy Then the dock renders set A".
StopClearsOptionsFailure == \A g \in exists : optFail[g] \notin cut

\* dashboard.md 39.5: "the story log holds the Input and the Narration of the second Job".
NextJobKeepsHolder ==
  \A j \in JobIds : Live(j) /\ j \notin cut => holder[job[j].g].job = j

\* autoplay.md intro: "The run holds its Game from its start until it ends, also between two Jobs."
\* autoplay.md 41.17: "the status display answers with the progress of run B".
\* autoplay.md 41.27: "Then the status display answers the label of the Job of the Action".
RunHoldsItsGame ==
  \A r \in RunIds :
    run[r].pc \in {"accept", "job"} /\ r \notin cutRuns =>
      holder[run[r].g].kind = "run" /\ holder[run[r].g].run = r

\* autoplay.md 41.6, 41.7 and 41.26: "And no further Job of the run starts", "Then no Job of run A starts".
StoppedRunStartsNoJob == ~badAccept

\* autoplay.md 41.12: "While a run holds the Game, a Save of the Game settings is refused and the Game
\* settings stay".
RunRefusesGameSettings == ~settingsRun

\* autoplay.md intro: "A run ends for one of these reasons: ... A failed Options run
\* and a fallback of the Quantifier do not stop it." story_memory.md 46.5: "And a model
\* whose story memory writer call fails ... Then the Narration is saved": a failed writer
\* call gives no failure line, so it does not end the run either. story_memory.md 46.22:
\* "a model whose story memory writer call after the Narration fails on both tries ...
\* Then the Narration is saved And the Game is idle": the same holds for the write ahead.
RunEndReasons ==
  \A r \in RunIds : run[r].pc = "over" =>
    /\ run[r].end = "stopped" => r \in cutRuns
    /\ run[r].end = "jobFailed" => job[run[r].job].lineBy = "narrator"

\* autoplay.md intro: "The **budget** is the number of cycles".
BudgetBound == \A r \in RunIds : run[r].done <= Budget

\* autoplay.md 41.4: "the status display answers with the failure line of that Job
\* And the Game is not busy"; 41.23: "the status display answers with the failure line
\* ... And the Game is not busy".
RunFailureLineStays ==
  \A r \in RunIds :
    run[r].pc = "over" /\ r \notin cutRuns =>
      /\ run[r].end = "jobFailed" => run[r].endLine = run[r].job
      /\ run[r].end = "notAccepted" => run[r].endLine = -1

\* autoplay.md 41.1 "And the Game is idle"; 41.23 "And the Game is not busy".
RunEndsIdle ==
  \A r \in RunIds : run[r].pc = "over" /\ r \notin cutRuns => run[r].endIdle

\* story_memory.md 46.24: "A Job that ends with a failure line writes nothing ahead".
WriteAheadAfterNoFailure ==
  \A j \in JobIds : job[j].pc \in AheadPcs => job[j].fail = "none"

\* games.md 19.2: "Deleting the active game returns 400".
DeleteNotActive == ~deletedActive

\* rewrite.md 47.40: "the panel shows the request "Shorter" with no Draft under it";
\* 47.42: "Then the panel shows the request "Shorter" with no Draft under it".
\* A reset or a delete deletes the chat with its Game.
DraftJobKeepsRequest ==
  \A j \in JobIds : job[j].kind = "draft" /\ job[j].g \in exists => job[j].asked

\* game_flow.md: "The pointer always names a Game that exists." games.md 18.2 and 19.2
\* name its two sides: a switch to a Game that does not exist is refused, and so is a
\* delete of the active Game. A reset deletes the active Game in its hold and moves the
\* pointer just after, so the rule waits for that move.
ActiveExists == pending.reset = 0 => active \in exists

\* dashboard.md 39.4 and autoplay.md 41.6: "Then the stop answers "reset" And the Game is idle".
\* dashboard.md 39.17: "When the client POST /status/reset-busy ... And the status display
\* answers Ready" (a stop of an idle Game clears its failure line); options.md 24.5: "Then
\* the dock renders set A" (it clears the Options failure). The rule also checks the idle
\* path: `StopNoFailureLine` and `StopClearsOptionsFailure` read only the Jobs that a stop cut.
StopLeavesIdle ==
  [][\A g \in AllGames : YouPressStop(g) =>
       /\ holder'[g].kind = "none"
       /\ failLine'[g] = 0
       /\ optFail'[g] = 0]_vars

\* dashboard.md 39.5: "And the story log holds no Input and no Narration of the stopped
\* Job". dashboard.md 39.21: "And the story log holds no Input "look" and no new Narration".
\* A step of the Job of a typed Action changes the story only when it saves the text
\* (the step to "analyse"), so a Job that stops or fails before that save stores nothing.
ActionSavedWhole ==
  [][\A j \in JobIds :
       /\ job[j].kind = "action" /\ job[j].gen = "first"
       /\ job'[j].pc # job[j].pc /\ job'[j].pc # "analyse"
       => last'[job[j].g] = last[job[j].g]]_vars

\* swipe_switch.md 36.7: "When the client switches to the other Swipe Then the status
\* display answers Ready And the dock renders no Options failure".
SwipeClearsFailures ==
  [][\A g \in AllGames : YouSwitchOrDeleteASwipe(g) => failLine'[g] = 0 /\ optFail'[g] = 0]_vars

====
