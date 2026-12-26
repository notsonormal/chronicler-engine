# Task: create the private repo

Type: task
Status: open
Blocked by: 

## Question

Where do the work records, the skills, the private Worlds and the deployment files live, so that the public Go repo holds only the product?

## Context

- The owner decided on 2026-12-26: a private repo named `chronicler-engine-private`. It can start before the switch.
- This settles the first open point of [the go-port map](../../go-port/map.md). This repo is public today and holds `work/` and `.agents/`. A move does not remove them from its history, so this repo becomes private after the switch.
- `scripts/public_check.sh` in the Go repo refuses tickets, plans and outside paths in tracked files.
- `.git` of this repo is about 220 MB and `work/` about 98 MB.

## Plan

1. The owner creates the empty private repo on GitHub.
2. Find what depends on the place of `work/` and `.agents/`. Look at the scripts for work records, the gate step `validate-work-records`, `AGENTS.md` and the role files. Look also at the trial tools, and at the session tools on both machines.
3. Bring the owner one proposal for how an agent that works in the Go repo finds the skills and the tracker. It must add nothing to the public repo that `public_check.sh` refuses. Say whether the old history moves too.
4. After his answer, move the files. Until the switch, only one of the two repos holds the live tracker.
5. Add folders for private Worlds, with the layout of `data/`, and for the settings files of the instances. No key goes into the repo.

## Done when

- A new session in the Go repo finds a skill and a ticket by itself, on both machines.
- The check of the work records passes in its new place.
- No live link points to the old place.
- A date or an event is recorded for making this repo private.
