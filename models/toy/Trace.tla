---- MODULE Trace ----
\* Trace validation. TraceLog defines `Log`: the steps of one log, in order. It is written by
\* scripts/trace_to_tla.py. TLC accepts the log when the model can make the same steps in the
\* same order, with the values that the log reports. A log that the model refuses stops at the
\* first step that it cannot make, and `Accepted` fails.
EXTENDS Toy, TraceLog, Sequences, Naturals

VARIABLE pos

vars == <<value, pos>>

Matches(entry) ==
    CASE entry.step = "Increment" -> Increment /\ value' = entry.fields.value
      [] OTHER -> FALSE

TraceInit == Init /\ pos = 0

TraceNext == pos < Len(Log) /\ pos' = pos + 1 /\ Matches(Log[pos + 1])

TraceSpec == TraceInit /\ [][TraceNext]_vars /\ WF_vars(TraceNext)

Accepted == <>[](pos = Len(Log))
====
