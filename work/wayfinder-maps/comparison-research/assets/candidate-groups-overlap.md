# The idea groups against existing work and session problems

Joins three files: [the groups](candidate-groups.md), [the overlap with existing work](overlap-existing-work.md) (ticket 09) and [the overlap with session problems](overlap-session-problems.md) (ticket 10). Read those files for the evidence. "Owner sessions" counts sessions of 2026-09-29 to 2026-11-28 whose owner messages match the group's search; it shows how often the owner met the area, not how bad the problem was. No column ranks the groups. **Caution (owner, 2026-11-28):** the "Strongest session example" column is often one or two quotes, not a recurring pattern. Only a count across many sessions shows a pattern, for example the 237 numbered answers in 79 sessions or the 108 refused commands in 90 sessions. A single quote is not a reason to do or not do a group.

| # | Group | Ideas | Existing work: matches | Strongest relation | Session problems | Owner sessions | Strongest session example |
|---|---|---|---|---|---|---|---|
| 1 | Second opinions on a change | 5 | 6 | Same idea | 2 | 16 | 46 `judge-*` sessions exist across 4 model families, and a review still rests on one family |
| 2 | How the owner reads a change | 4 | 0 | no match found | 3 | 23 | 47 annotation replies in 16 sessions, from a window the owner often cannot see |
| 3 | Agent self-review and review reports | 3 | 4 | Decided against | 3 | 0 | 9 tests that cannot fail, in 8 of 67 reviewer reports |
| 4 | Proof that a change works | 10 | 4 | Same idea | 3 | 8 | "Even if I read it, I'm not sure what you are expecting from me" |
| 5 | Test-first and failing proofs | 5 | 6 | Same idea | 3 | 9 | A test weakened from `repeat(600)` to `repeat(250)` passed both reviews |
| 6 | Session start | 3 | 2 | Related problem | 3 | 5 | A linked worktree could not read `.env`, so it could not start the server |
| 7 | Browser-driven UI testing | 5 | 4 | Same idea | 3 | 19 | The browser tier went from 92 s to 210 s with no single diff to show it |
| 8 | Recorded and replayable runs | 5 | 4 | Same idea | 3 | 26 | The gate deletes the trial evidence that the retro cites |
| 9 | What earns a test its place | 4 | 3 | Related problem | 3 | 17 | 26 of 67 reviewer reports raise test overlap |
| 10 | Property tests | 2 | 2 | Part of it | 2 | 0 | `&error_body[..500]` panics on a multi-byte glyph, and `clippy::string_slice` is off |
| 11 | Untrusted input to the app | 3 | 3 | Same idea | 3 | 8 | The same panic is reachable from any provider's error body |
| 12 | Spec text tied to code and tests | 6 | 4 | Same idea | 3 | 37 | 17 rules quote 28 spec fragments, and one quote has drifted |
| 13 | A record of what the owner signed off | 4 | 4 | Part of it | 3 | 33 | "question one was something we talked about before, so what is the reason you're asking this again?" |
| 14 | Gate model checks | 6 | 4 | Same idea | 3 | 14 | A 5 s TLC run of "a Job always ends" found three faults in the model itself |
| 15 | Modelling techniques | 10 | 4 | Part of it | 2 | 17 | "The new comments state the wrong invariant" |
| 16 | Adopt VibeStack itself | 6 | 2 | Related problem | 2 | 7 | The `/statechart` TypeScript has no type check and no tests |
| 17 | Agent playtests and game balance | 6 | 4 | Same idea | 2 | 9 | `trial.py` already plays a setup through Autoplay and writes a pack |
| 18 | How he builds games | 8 | 3 | Part of it | 2 | 27 | "it would be better if you thought a bit more flexible" |
| 19 | Shape of agent instructions and skills | 10 | 5 | Decided against | 3 | 46 | 321 of 422 lines of `AGENTS.md` are a generated cache of one `rg` |
| 20 | Lessons turned into rules | 5 | 5 | Decided against | 3 | 19 | "85 filed, about 20 dispositioned in three weeks" |
| 21 | Agent conduct rules | 11 | 6 | Part of it | 3 | 73 | "I don't understand why I need to keep running this skill over and over" |
| 22 | When the agent stops and what it reports | 3 | 3 | Related problem | 3 | 20 | "478 tests did not run. I run it again", and it stopped again |
| 23 | Commit history, branches and session records | 11 | 3 | Decided against | 3 | 87 | The same close-out typed in 4 sessions, then "???? do you not know what merge is?" |
| 24 | Release and packaging checks | 5 | 3 | Decided against | 3 | 43 | Every warm-cost value in `AGENTS.md` is 1.5 to 3 times too low |
| 25 | The build runner | 12 | 8 | Same idea | 4 | 100 | The gate ran twice at 3 minutes because only the gate holds one guardrail |
| 26 | Agent-first tools | 7 | 5 | Part of it | 3 | 28 | The `grep * . *` denial reason names no fix |
| 27 | Permissions and safety | 5 | 4 | Same idea | 3 | 18 | 108 denials in 90 sessions, and 4 of them lost a gate run |
| 28 | Models, delegation and cost | 10 | 6 | Same idea | 4 | 60 | A pass stood still for 58 minutes at the 5-hour limit |
| 29 | Plan before code | 10 | 5 | Same idea | 3 | 118 | 11 reviewer reports of a staged plan drifting from its code |
| 30 | The owner's understanding | 7 | 4 | Same idea | 4 | 87 | "What does painted mean?" |

## Problems no group covers

Ticket 10 found six recurring session problems that no group addresses. See [its list](overlap-session-problems.md#problems-no-group-covers): grilling rounds with too many questions, losing track of the state of a map, records that go stale when the harness changes, many efforts sharing one checkout, a growing docs tree, and model workarounds with no exit test.
