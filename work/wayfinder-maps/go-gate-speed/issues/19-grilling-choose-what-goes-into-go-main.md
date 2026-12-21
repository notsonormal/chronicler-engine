# Grilling: choose what goes into Go main

Type: grilling
Status: open
Blocked by: 01, 02, 03, 04, 05, 06, 07, 08, 09, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 21, 22, 23, 24, 25, 26, 27, 28

## Question

Which measured changes go into Go `main`, which coverage trades does the owner accept, and which changes wait for the switch?

## Context

- The coordinator brings the owner one table: each experiment, its saving, its label (same coverage or coverage trade, and what the trade loses), its risk, and the combined time on `speed/integration`.
- Changes that edit `docs/specs/` or `assets/` wait for the switch (owner, 2026-12-21).
- Tickets that graduate from the map's Not yet specified section block this ticket too.

## Done when

The owner has ruled on each experiment, and the final build tickets are filed.
