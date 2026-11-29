---- MODULE F7OneRead ----
\* F7: a request names Game h in its X-Chronicler-Game header. refuse_stale_game
\* (request_layers.rs:46) reads the active pointer; CurrentGame (current_game.rs:34)
\* reads it again. FIX VARIANT: the handler uses the value the layer read. A switch may run between the two reads (no lock spans them).
\* Invariant: a handler acts only on the Game the request named.
EXTENDS Naturals, FiniteSets
CONSTANTS Games, Requests
VARIABLES active, pc, named, acted, seen
vars == <<active, pc, named, acted, seen>>
None == "none"
Init == /\ active \in Games
        /\ named \in [Requests -> Games]
        /\ pc = [r \in Requests |-> "layer"]
        /\ acted = [r \in Requests |-> None]
        /\ seen = [r \in Requests |-> None]
Layer(r) == /\ pc[r] = "layer"
            /\ pc' = [pc EXCEPT ![r] = IF named[r] = active THEN "extract" ELSE "refused"]
            /\ seen' = [seen EXCEPT ![r] = active]
            /\ UNCHANGED <<active, named, acted>>
Extract(r) == /\ pc[r] = "extract"
              /\ acted' = [acted EXCEPT ![r] = seen[r]]
              /\ pc' = [pc EXCEPT ![r] = "done"]
              /\ UNCHANGED <<active, named, seen>>
Switch(g) == /\ active' = g /\ UNCHANGED <<pc, named, acted, seen>>
Next == \/ \E r \in Requests : Layer(r) \/ Extract(r)
        \/ \E g \in Games : Switch(g)
Spec == Init /\ [][Next]_vars
ActsOnNamedGame == \A r \in Requests : acted[r] \in {None, named[r]}
====
