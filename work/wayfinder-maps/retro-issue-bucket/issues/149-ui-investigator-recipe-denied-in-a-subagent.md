# The `chronicler-ui-investigator` start recipe is denied in a sub-agent, and the skill has no free Connection for many turns

Type: grilling (HITL)
Status: open
Blocked by: —

## Question

`.agents/skills/chronicler-ui-investigator/SKILL.md:29` says to start the probe server with `nohup … &`. The permission system treats `nohup` and a subshell as an indirection that needs approval, and a sub-agent has no UI to give it. The skill also says to use the real Connections (`:31`), but it gives no recipe for the `mock` provider when a probe needs many turns, such as an Autoplay run. Must the skill change both lines?

## Context

Source: `/retro` 2026-12-06 of the chief-of-staff session `01a24b6a`, the Game tab review reviewer `01a24b6c-bfe1` (a sub-agent).

- **known** 12:57:24 and 12:57:27: `(nohup python build.py run … &)` and `nohup python build.py run … &` were denied: "rule '<indirection-bash-wrapper>' … requires approval, but no interactive UI is available". 12:57:31: `python build.py run -- --world redmist_estate --port 3071 > tmp/game-tab-review/server.out 2>&1 &`, alone in its call, passed.
- **known** `nohup` is in the wrapper list of the permission system (`@gotgenes/pi-permission-system/src/access-intent/bash/wrapper-analysis.ts:783`).
- **known** The reviewer found `MockBackend` in the code by itself (12:56:55 to 12:57:07), then added a Connection with `POST /connections/add` (`conn_provider=mock&conn_model=mock`) and set it on the Narrator and Quantifier slots with `POST /connections/set-narrator` and `/connections/set-quantifier` (13:00:57 to 13:03:15). A 30-Cycle Autoplay run then cost nothing. It made 3 real Narrator turns.
- **inferred** The brief said "prefer a stub/fake Connection if the project has one", against the skill's "Use the real connections". The skill does not say when a mock is the better choice.

## Options to decide

- **A.** `:29` gives the plain form that passes: `python build.py run -- --port <port> > tmp/<name>.out 2>&1 &`, alone in its call. `:31` adds one sentence: for many turns (an Autoplay run, a long log), add a `mock` Connection through `POST /connections/add` and set it on the role slots; use the real Connections for failure shapes.
- **B.** Only the start recipe.
- **C.** Nothing.
