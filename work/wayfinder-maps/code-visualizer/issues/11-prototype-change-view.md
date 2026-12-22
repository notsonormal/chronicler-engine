# Prototype: change view

Type: prototype
Status: claimed
Blocked by: 02, 03, 04

## Question

Can the owner see what a branch did to the types, functions and connections faster than from the diff?

## Context

- Read the map's [Notes](../map.md#notes) first.
- Use the comparison of [ticket 02](02-task-compare-two-indexes.md). This view serves task 1, which counts most.
- Try at least two structurally different forms, and keep both in the prototype.
- It must work for the small `5e63213` (23 files) and for the large `f4670ce` (90 files). Both are in the working set.
- Start from the affected requests as well as from the changed code. Give the source diff of each changed function.
- Let the agent walk through the change with highlights and notes. Its explanation stays visibly separate from the facts.

## Done when

The prototype runs with one command, it is scored on the working set of ticket 04, and the Answer follows the map's Answer rules.
