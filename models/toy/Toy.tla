---- MODULE Toy ----
\* The toy model of the trace plumbing: a counter that only goes up.
\* It has one step, `Increment`, and the log of a run reports the value after each step.
EXTENDS Naturals

VARIABLE value

Init == value = 0

Increment == value' = value + 1

Next == Increment

Spec == Init /\ [][Next]_value
====
