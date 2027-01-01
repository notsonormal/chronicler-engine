----------------------------- MODULE GameLife -----------------------------
(***************************************************************************)
(* Spec-level model of the life of a Game: create, switch, delete, reset,  *)
(* Stop, Save of Game settings, running Jobs, and dropped late answers.    *)
(*                                                                         *)
(* Rules L1 to L9 live in models/game_life/spec.md.                        *)
(***************************************************************************)
EXTENDS Naturals, FiniteSets

CONSTANTS
    Games,    \* model values for Game slots
    MaxRev,   \* upper bound on monotonic revision counter
    MaxGen,   \* upper bound on per-Game incarnation counter
    MaxLate   \* upper bound on pending late Job completions per slot

NoGame == "none"

ASSUME /\ MaxRev >= 1
       /\ MaxGen >= 1
       /\ MaxLate >= 1

VARIABLES
    exists,      \* [Games -> BOOLEAN]: whether a Game occupies the slot
    active,      \* stored initial Game slot, or NoGame
    busy,        \* [Games -> BOOLEAN]: whether a Job holds the Game
    sendHeld,    \* [Games -> BOOLEAN]: whether Send and Game settings are held
    gen,         \* [Games -> 0..MaxGen]: incarnation counter per slot
    jobGen,      \* [Games -> 0..MaxGen]: incarnation captured by running Job (0 when idle)
    late,        \* [Games -> 0..MaxLate]: killed Jobs whose late answers have not dropped
    rev,         \* monotonic revision counter
    lastOp,      \* name of the last action taken
    lastTarget   \* slot targeted by the last action, or NoGame

vars == <<exists, active, busy, sendHeld, gen, jobGen, late, rev, lastOp, lastTarget>>

Init ==
    /\ active \in Games \cup {NoGame}
    /\ \E ex \in [Games -> BOOLEAN] :
         /\ active # NoGame => ex[active]
         /\ exists = ex
    /\ busy = [g \in Games |-> FALSE]
    /\ sendHeld = [g \in Games |-> FALSE]
    /\ gen = [g \in Games |-> IF exists[g] THEN 1 ELSE 0]
    /\ jobGen = [g \in Games |-> 0]
    /\ late = [g \in Games |-> 0]
    /\ rev = 0
    /\ lastOp = "Init"
    /\ lastTarget = NoGame

\* Deterministic start state (no Games exist yet) for /statechart --scenarios.
\* Must stay a valid specialization of Init.
ScenarioInit ==
    /\ active = NoGame
    /\ exists = [g \in Games |-> FALSE]
    /\ busy = [g \in Games |-> FALSE]
    /\ sendHeld = [g \in Games |-> FALSE]
    /\ gen = [g \in Games |-> 0]
    /\ jobGen = [g \in Games |-> 0]
    /\ late = [g \in Games |-> 0]
    /\ rev = 0
    /\ lastOp = "Init"
    /\ lastTarget = NoGame

Mark(op, g) ==
    /\ lastOp' = op
    /\ lastTarget' = g

NoChange(op, g) ==
    /\ Mark(op, g)
    /\ UNCHANGED <<exists, active, busy, sendHeld, gen, jobGen, late, rev>>

\* L2: Create a new Game in an unused slot and make it active.
Create(g) ==
    /\ ~exists[g]
    /\ gen[g] < MaxGen
    /\ rev < MaxRev
    /\ exists' = [exists EXCEPT ![g] = TRUE]
    /\ active' = g
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ gen' = [gen EXCEPT ![g] = gen[g] + 1]
    /\ jobGen' = [jobGen EXCEPT ![g] = 0]
    /\ rev' = rev + 1
    /\ UNCHANGED late
    /\ Mark("Create", g)

\* L3: Switch stored initial Game to any existing Game; running Jobs continue.
Switch(g) ==
    /\ exists[g]
    /\ rev < MaxRev
    /\ active' = g
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, busy, sendHeld, gen, jobGen, late>>
    /\ Mark("Switch", g)

\* L3: Legacy no-op switch retained only for historical trace steps.
SwitchSame(g) ==
    /\ exists[g]
    /\ active = g
    /\ NoChange("SwitchSame", g)

\* L4: Delete any existing Game (when not open in the requesting tab), killing its Job if busy.
Delete(g) ==
    /\ exists[g]
    /\ rev < MaxRev
    /\ (~busy[g] \/ late[g] < MaxLate)
    /\ exists' = [exists EXCEPT ![g] = FALSE]
    /\ late' = [late EXCEPT ![g] = IF busy[g] THEN late[g] + 1 ELSE late[g]]
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ jobGen' = [jobGen EXCEPT ![g] = 0]
    /\ active' = IF active = g THEN NoGame ELSE active
    /\ rev' = rev + 1
    /\ UNCHANGED gen
    /\ Mark("Delete", g)

\* L4: Deleting the Game open in the requesting tab is refused.
DeleteActiveRefused(g) ==
    /\ exists[g]
    /\ NoChange("DeleteActiveRefused", g)

\* L4: Deleting an unknown Game is an idempotent no-op.
DeleteUnknown(g) ==
    /\ ~exists[g]
    /\ NoChange("DeleteUnknown", g)

\* L5: Reset any existing Game, killing any running Job and starting a fresh incarnation.
Reset(g) ==
    /\ exists[g]
    /\ gen[g] < MaxGen
    /\ rev < MaxRev
    /\ (~busy[g] \/ late[g] < MaxLate)
    /\ late' = [late EXCEPT ![g] = IF busy[g] THEN late[g] + 1 ELSE late[g]]
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ gen' = [gen EXCEPT ![g] = gen[g] + 1]
    /\ jobGen' = [jobGen EXCEPT ![g] = 0]
    /\ rev' = rev + 1
    /\ active' = IF active = NoGame THEN g ELSE active
    /\ UNCHANGED exists
    /\ Mark("Reset", g)

\* L6: Start a Job on an existing idle Game; Send and Game settings are held.
JobStart(g) ==
    /\ exists[g]
    /\ ~busy[g]
    /\ rev < MaxRev
    /\ busy' = [busy EXCEPT ![g] = TRUE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = TRUE]
    /\ jobGen' = [jobGen EXCEPT ![g] = gen[g]]
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, active, gen, late>>
    /\ Mark("JobStart", g)

\* L6: Job finishes Narration/Quantifier and enters its tail; Send and Game settings free.
JobReleaseSend(g) ==
    /\ exists[g]
    /\ busy[g]
    /\ sendHeld[g]
    /\ rev < MaxRev
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, active, busy, gen, jobGen, late>>
    /\ Mark("JobReleaseSend", g)

\* L6: Live Job commits and frees the Game.
JobCommit(g) ==
    /\ exists[g]
    /\ busy[g]
    /\ jobGen[g] = gen[g]
    /\ rev < MaxRev
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ jobGen' = [jobGen EXCEPT ![g] = 0]
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, active, gen, late>>
    /\ Mark("JobCommit", g)

\* L6: Killed Job's late answer is dropped without mutating state or revision.
DropLate(g) ==
    /\ late[g] > 0
    /\ late' = [late EXCEPT ![g] = late[g] - 1]
    /\ UNCHANGED <<exists, active, busy, sendHeld, gen, jobGen, rev>>
    /\ Mark("DropLate", g)

\* L7: Save of Game settings succeeds when Send is not held (idle or during tail).
SaveSettings(g) ==
    /\ exists[g]
    /\ ~sendHeld[g]
    /\ rev < MaxRev
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, active, busy, sendHeld, gen, jobGen, late>>
    /\ Mark("SaveSettings", g)

\* L7: Save of Game settings is refused while Send is held.
SaveSettingsRefused(g) ==
    /\ exists[g]
    /\ sendHeld[g]
    /\ NoChange("SaveSettingsRefused", g)

\* L8: Stop acts on its target Game g, killing its Job if busy.
Stop(g) ==
    /\ exists[g]
    /\ busy[g]
    /\ rev < MaxRev
    /\ late[g] < MaxLate
    /\ late' = [late EXCEPT ![g] = late[g] + 1]
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ sendHeld' = [sendHeld EXCEPT ![g] = FALSE]
    /\ jobGen' = [jobGen EXCEPT ![g] = 0]
    /\ rev' = rev + 1
    /\ UNCHANGED <<exists, active, gen>>
    /\ Mark("Stop", g)

Next ==
    \E g \in Games :
        \/ Create(g)
        \/ Switch(g)
        \/ SwitchSame(g)
        \/ Delete(g)
        \/ DeleteActiveRefused(g)
        \/ DeleteUnknown(g)
        \/ Reset(g)
        \/ JobStart(g)
        \/ JobReleaseSend(g)
        \/ JobCommit(g)
        \/ DropLate(g)
        \/ SaveSettings(g)
        \/ SaveSettingsRefused(g)
        \/ Stop(g)

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* Invariants                                                              *)
(***************************************************************************)
TypeOK ==
    /\ exists \in [Games -> BOOLEAN]
    /\ active \in Games \cup {NoGame}
    /\ busy \in [Games -> BOOLEAN]
    /\ sendHeld \in [Games -> BOOLEAN]
    /\ gen \in [Games -> 0..MaxGen]
    /\ jobGen \in [Games -> 0..MaxGen]
    /\ late \in [Games -> 0..MaxLate]
    /\ rev \in 0..MaxRev
    /\ lastTarget \in Games \cup {NoGame}

\* L1: active is either NoGame or an existing Game.
InitialGameValid == active # NoGame => exists[active]

\* L6: only an existing Game can be busy, and only a busy Game can hold Send.
BusyGameExists == \A g \in Games : busy[g] => exists[g]
SendHeldImpliesBusy == \A g \in Games : sendHeld[g] => busy[g]

\* L6: every running Job belongs to the current incarnation of its Game.
RunningJobMatchesGen == \A g \in Games : busy[g] => (jobGen[g] = gen[g] /\ gen[g] >= 1)
IdleJobGenZero == \A g \in Games : ~busy[g] => jobGen[g] = 0

(***************************************************************************)
(* Temporal action properties                                              *)
(***************************************************************************)
RevNeverDecreases == [][rev' >= rev]_vars
GenNeverDecreases == [][\A g \in Games : gen'[g] >= gen[g]]_vars

DeleteNeverRemovesActive ==
    [][lastOp' = "Delete" =>
        (\A g \in Games : g # lastTarget' => exists'[g] = exists[g]) /\
        (active' # NoGame => exists'[active'])]_vars

SwitchKeepsJobs ==
    [][lastOp' = "Switch" =>
        (\A g \in Games : busy'[g] = busy[g] /\ sendHeld'[g] = sendHeld[g] /\ jobGen'[g] = jobGen[g])]_vars

StopOnlyActive ==
    [][lastOp' = "Stop" =>
        (\A g \in Games : g # lastTarget' => (busy'[g] = busy[g] /\ sendHeld'[g] = sendHeld[g]))]_vars

SaveRespectsSendHeld ==
    [][lastOp' = "SaveSettings" => ~sendHeld[lastTarget']]_vars

DropLateNeverMutates ==
    [][lastOp' = "DropLate" => UNCHANGED <<exists, active, busy, sendHeld, gen, jobGen, rev>>]_vars
=============================================================================
