----------------------------- MODULE ScreenSync -----------------------------
(***************************************************************************)
(* Spec-level model of the screen sync protocol, revision ledger, gone    *)
(* Game refusal guard, and server-side dialog-save / busy transitions.     *)
(*                                                                         *)
(* Rules S1 to S9 live in models/screen/spec.md.                           *)
(*                                                                         *)
(* HTTP header mapping:                                                    *)
(*   - Response revision header: X-Revision ("<server>:<revision>")        *)
(*   - Response Game header:     X-Game (resolved Game id, or "" if none)  *)
(*   - Request Game header:      X-Chronicler-Game (named Game id)         *)
(***************************************************************************)
EXTENDS Naturals, FiniteSets

CONSTANTS
    Games,       \* model values for stored/creatable Games
    ScreenReqs,  \* concurrent GET /screen slots
    MaxRev,      \* upper bound on ledger revision
    MaxVer,      \* upper bound on committed visible mutation count
    BumpChoices  \* {1} or {1, 2} (two bumps per logical change allowed)

NoGame == "none"

ASSUME /\ MaxRev >= 1
       /\ MaxVer >= 1
       /\ BumpChoices \subseteq {1, 2}
       /\ BumpChoices # {}

VARIABLES
    rev,          \* authoritative monotonic revision counter (revision.Ledger)
    stateVer,     \* monotonic counter of committed visible mutations
    revStateVer,  \* stateVer already visible at the latest Bump
    pendingBumps, \* bumps owed by committed visible mutations
    active,       \* stored initial Game for tabs that name none, or "none"
    exists,       \* [Games -> BOOLEAN]: which Games exist in storage
    busy,         \* [Games -> BOOLEAN]: server-side busy state per Game
    pending,      \* [Games -> BOOLEAN]: pending typed Input row while busy
    lastChanges,  \* last revision returned by GET /changes
    inFlight,     \* in-flight GET /screen requests
    dialogWait,   \* 0 when idle, else X-Revision returned by a dialog save POST
    lastPostRev,  \* last X-Revision returned by a POST
    lastWriteOK   \* TRUE after a committed write, FALSE after a rejected/stale write

vars == <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
          lastChanges, inFlight, dialogWait, lastPostRev, lastWriteOK>>

ClosedScreen == [open |-> FALSE, stamp |-> 0, minVer |-> 0,
                 hasSnap |-> FALSE, game |-> NoGame, dataVer |-> 0,
                 snapBusy |-> FALSE, snapPending |-> FALSE]

Init ==
    /\ rev = 0
    /\ stateVer = 0
    /\ revStateVer = 0
    /\ pendingBumps = 0
    /\ active \in Games \cup {NoGame}
    /\ \E ex \in [Games -> BOOLEAN] :
         /\ active # NoGame => ex[active]
         /\ exists = ex
    /\ busy = [g \in Games |-> FALSE]
    /\ pending = [g \in Games |-> FALSE]
    /\ lastChanges = 0
    /\ inFlight = [r \in ScreenReqs |-> ClosedScreen]
    /\ dialogWait = 0
    /\ lastPostRev = 0
    /\ lastWriteOK = FALSE

CanCommit(b) ==
    /\ b \in BumpChoices
    /\ stateVer < MaxVer
    /\ rev + pendingBumps + b <= MaxRev

BumpVars(b) ==
    /\ stateVer' = stateVer + 1
    /\ pendingBumps' = pendingBumps + b

StateUnchanged == UNCHANGED <<rev, revStateVer, active, exists, busy, pending,
                              lastChanges, inFlight, dialogWait, lastPostRev>>

Quiet == UNCHANGED vars

\* A committed write (settings, card, story, dialog save) becomes visible before Bump.
CommitData(g, b) ==
    /\ exists[g]
    /\ CanCommit(b)
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ StateUnchanged

\* A new Game is created and made active.
GameCreate(g, b) ==
    /\ ~exists[g]
    /\ CanCommit(b)
    /\ exists' = [exists EXCEPT ![g] = TRUE]
    /\ active' = g
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ pending' = [pending EXCEPT ![g] = FALSE]
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, lastChanges, inFlight, dialogWait, lastPostRev>>

\* Switch stored initial Game to an existing Game.
GameSwitch(g, b) ==
    /\ exists[g]
    /\ CanCommit(b)
    /\ active' = g
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, exists, busy, pending, lastChanges, inFlight, dialogWait, lastPostRev>>

\* Switch to the Game that is already the stored initial Game: no-op, no bump.
GameSwitchSame(g) ==
    /\ exists[g]
    /\ active = g
    /\ Quiet

\* Delete any existing Game; clears stored initial Game if it pointed to g.
GameDelete(g, b) ==
    /\ exists[g]
    /\ CanCommit(b)
    /\ exists' = [exists EXCEPT ![g] = FALSE]
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ pending' = [pending EXCEPT ![g] = FALSE]
    /\ active' = IF active = g THEN NoGame ELSE active
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, lastChanges, inFlight, dialogWait, lastPostRev>>

\* Reset any existing Game, clearing its busy state and setting active if empty.
GameReset(g, b) ==
    /\ exists[g]
    /\ CanCommit(b)
    /\ active' = IF active = NoGame THEN g ELSE active
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ pending' = [pending EXCEPT ![g] = FALSE]
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, exists, lastChanges, inFlight, dialogWait, lastPostRev>>

\* Busy state transitions: Job/Autoplay start, pending clear after save, and end (or Stop).
BusyStart(g, b, p) ==
    /\ exists[g]
    /\ ~busy[g]
    /\ p \in BOOLEAN
    /\ CanCommit(b)
    /\ busy' = [busy EXCEPT ![g] = TRUE]
    /\ pending' = [pending EXCEPT ![g] = p]
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, active, exists, lastChanges, inFlight, dialogWait, lastPostRev>>

PendingClear(g, b) ==
    /\ exists[g]
    /\ pending[g]
    /\ CanCommit(b)
    /\ pending' = [pending EXCEPT ![g] = FALSE]
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, active, exists, busy, lastChanges, inFlight, dialogWait, lastPostRev>>

BusyEnd(g, b) ==
    /\ exists[g]
    /\ busy[g]
    /\ CanCommit(b)
    /\ busy' = [busy EXCEPT ![g] = FALSE]
    /\ pending' = [pending EXCEPT ![g] = FALSE]
    /\ BumpVars(b)
    /\ lastWriteOK' = TRUE
    /\ UNCHANGED <<rev, revStateVer, active, exists, lastChanges, inFlight, dialogWait, lastPostRev>>

\* revision.Ledger.Bump() runs after a committed visible mutation.
Bump ==
    /\ pendingBumps > 0
    /\ rev < MaxRev
    /\ rev' = rev + 1
    /\ pendingBumps' = pendingBumps - 1
    /\ revStateVer' = stateVer
    /\ UNCHANGED <<stateVer, active, exists, busy, pending, lastChanges, inFlight,
                   dialogWait, lastPostRev, lastWriteOK>>

\* GET /changes reads the authoritative revision counter.
Changes ==
    /\ lastChanges' = rev
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   inFlight, dialogWait, lastPostRev, lastWriteOK>>

\* GET /screen step 1: read X-Revision BEFORE resolved Game and data (models/screen/spec.md S3).
ScreenBegin(r) ==
    /\ ~inFlight[r].open
    /\ inFlight' = [inFlight EXCEPT ![r] =
         [open |-> TRUE, stamp |-> rev, minVer |-> revStateVer,
          hasSnap |-> FALSE, game |-> NoGame, dataVer |-> 0,
          snapBusy |-> FALSE, snapPending |-> FALSE]]
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, dialogWait, lastPostRev, lastWriteOK>>

\* GET /screen step 2: read named Game (or initial Game when target = NoGame),
\* live busy/pending snapshot, and data version atomically.
ScreenSnapshot(r, target) ==
    /\ target \in Games \cup {NoGame, "other"}
    /\ inFlight[r].open
    /\ ~inFlight[r].hasSnap
    /\ LET resolved == IF target = NoGame THEN active
                       ELSE IF target \in Games /\ exists[target] THEN target
                       ELSE NoGame
       IN
       /\ inFlight' = [inFlight EXCEPT ![r].hasSnap = TRUE,
                                       ![r].game = resolved,
                                       ![r].dataVer = stateVer,
                                       ![r].snapBusy = IF resolved = NoGame THEN FALSE ELSE busy[resolved],
                                       ![r].snapPending = IF resolved = NoGame THEN FALSE ELSE pending[resolved]]
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, dialogWait, lastPostRev, lastWriteOK>>

\* GET /screen step 3: return 200 with X-Revision and X-Game; every part uses the one snapshot.
ScreenRespond(r) ==
    /\ inFlight[r].open
    /\ inFlight[r].hasSnap
    /\ dialogWait' = IF dialogWait > 0 /\ inFlight[r].stamp >= dialogWait
                     THEN 0 ELSE dialogWait
    /\ inFlight' = [inFlight EXCEPT ![r] = ClosedScreen]
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, lastPostRev, lastWriteOK>>

\* GET /screen error: 400 (bad parts, before ScreenBegin) or 500 (render error, after ScreenBegin).
ScreenFail(r) ==
    /\ inFlight[r].open
    /\ inFlight' = [inFlight EXCEPT ![r] = ClosedScreen]
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, dialogWait, lastPostRev, lastWriteOK>>

ScreenBadQuery == Quiet

RejectWrite ==
    /\ lastWriteOK' = FALSE
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, inFlight, dialogWait, lastPostRev>>

\* Gone Game name on a Game-bound route: 409, zero mutation, no bump.
StaleRefused(named) ==
    /\ named \in Games \cup {NoGame, "other"}
    /\ (IF named \in Games THEN ~exists[named] ELSE TRUE)
    /\ RejectWrite

\* Rejected or failed write (400, 409 busy, 500 storage error): zero mutation, no bump.
WriteRejected == RejectWrite

\* POST response carries current X-Revision; a committed dialog save waits for a screen showing it.
PostStamp(dialog) ==
    /\ dialog => (rev > 0 /\ lastWriteOK)
    /\ lastPostRev' = rev
    /\ dialogWait' = IF dialog /\ rev > dialogWait THEN rev ELSE dialogWait
    /\ UNCHANGED <<rev, stateVer, revStateVer, pendingBumps, active, exists, busy, pending,
                   lastChanges, inFlight, lastWriteOK>>

Next ==
    \/ \E g \in Games :
         \/ GameSwitchSame(g)
         \/ \E b \in BumpChoices :
              \/ CommitData(g, b)
              \/ GameCreate(g, b)
              \/ GameSwitch(g, b)
              \/ GameDelete(g, b)
              \/ GameReset(g, b)
              \/ \E p \in BOOLEAN : BusyStart(g, b, p)
              \/ PendingClear(g, b)
              \/ BusyEnd(g, b)
    \/ Bump
    \/ Changes
    \/ \E r \in ScreenReqs :
         \/ ScreenBegin(r)
         \/ \E tgt \in Games \cup {NoGame, "other"} : ScreenSnapshot(r, tgt)
         \/ ScreenRespond(r)
         \/ ScreenFail(r)
    \/ ScreenBadQuery
    \/ \E named \in Games \cup {NoGame, "other"} : StaleRefused(named)
    \/ WriteRejected
    \/ \E d \in BOOLEAN : PostStamp(d)

Spec == Init /\ [][Next]_vars

(***************************************************************************)
(* Invariants                                                              *)
(***************************************************************************)
TypeOK ==
    /\ rev \in 0..MaxRev
    /\ stateVer \in 0..MaxVer
    /\ revStateVer \in 0..MaxVer
    /\ pendingBumps \in 0..MaxRev
    /\ active \in Games \cup {NoGame}
    /\ exists \in [Games -> BOOLEAN]
    /\ busy \in [Games -> BOOLEAN]
    /\ pending \in [Games -> BOOLEAN]
    /\ lastChanges \in 0..MaxRev
    /\ dialogWait \in 0..MaxRev
    /\ lastPostRev \in 0..MaxRev
    /\ lastWriteOK \in BOOLEAN
    /\ \A r \in ScreenReqs :
         /\ inFlight[r].open \in BOOLEAN
         /\ inFlight[r].stamp \in 0..MaxRev
         /\ inFlight[r].minVer \in 0..MaxVer
         /\ inFlight[r].hasSnap \in BOOLEAN
         /\ inFlight[r].game \in Games \cup {NoGame}
         /\ inFlight[r].dataVer \in 0..MaxVer
         /\ inFlight[r].snapBusy \in BOOLEAN
         /\ inFlight[r].snapPending \in BOOLEAN

\* S1: Revision never claims state that has not yet committed.
RevNeverAheadOfState == revStateVer <= stateVer

\* S2: GET /changes never moves ahead of the ledger revision or state.
ChangesBounded == lastChanges <= rev /\ revStateVer <= stateVer

\* S3: GET /screen reads X-Revision before data, so stamp is never newer than rendered data.
ScreenStampNotNewerThanData ==
    \A r \in ScreenReqs :
        (inFlight[r].open /\ inFlight[r].hasSnap) =>
            inFlight[r].minVer <= inFlight[r].dataVer

\* S4 / S8: Initial Game (S4) and any busy Game (S8) must exist.
InitialGameExists == active # NoGame => exists[active]
BusyGameExists == \A g \in Games : busy[g] => exists[g]

\* S8: Any non-empty dialogWait is bounded by the current revision.
DialogWaitBounded == dialogWait <= rev

\* S9: A pending typed Input exists only while its Game is busy.
PendingImpliesBusy == \A g \in Games : pending[g] => busy[g]

\* S9: One GET /screen response captures one consistent live state at ScreenSnapshot.
ScreenSnapshotConsistent ==
    \A r \in ScreenReqs :
        (inFlight[r].open /\ inFlight[r].hasSnap) =>
            /\ (inFlight[r].game = NoGame => ~inFlight[r].snapBusy /\ ~inFlight[r].snapPending)
            /\ (inFlight[r].snapPending => inFlight[r].snapBusy)

(***************************************************************************)
(* Temporal action properties                                              *)
(***************************************************************************)
RevNeverDecreases == [][rev' >= rev]_vars
StateNeverDecreases == [][stateVer' >= stateVer]_vars
ChangesNeverDecreases == [][lastChanges' >= lastChanges]_vars

DialogWaitClearsOnlyWhenShown ==
    [][(dialogWait > 0 /\ dialogWait' = 0) =>
        \E r \in ScreenReqs :
            inFlight[r].open /\ inFlight[r].hasSnap /\ inFlight[r].stamp >= dialogWait]_vars

ScreenSnapshotLiveStateFrozen ==
    [][\A r \in ScreenReqs :
        (inFlight[r].open /\ inFlight[r].hasSnap /\ inFlight'[r].open) =>
            /\ inFlight'[r].snapBusy = inFlight[r].snapBusy
            /\ inFlight'[r].snapPending = inFlight[r].snapPending]_vars
=============================================================================
