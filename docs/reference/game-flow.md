# Game Flow

## Jobs and the lock

A request that generates text starts a background **Job** in `jobs.Engine` (`internal/application/jobs`). The HTTP handler returns as soon as the request is accepted or refused. `models/d1/JobBusy.tla`, `models/screen/ScreenSync.tla` and `models/game_life/GameLife.tla` hold the order of the steps of Jobs, screen loads and the life of a Game.

`jobs.Engine` guards the busy state of all Games under one lock. Every request that changes a stored Game goes through the engine, with a `jobspec.GameRef` that names the Game or names nothing. Model calls and the reads of a Step run outside the lock. Each commit of a Job takes the lock, checks that the Job is still live, writes through `Store.Update` and raises the revision. A late answer of a Job that a Stop, a Reset or a delete ended therefore writes nothing. The `jobsteps.Steps` adapter holds no state of a Game or of a Job.

The lock order is `jobs.Engine.mu -> store -> revision.Ledger.mu`.

## The initial Game

The **initial Game** is stored behind `ports.Store` as `active_game`: in SQLite, or in memory in `browser` storage mode. It answers one question: which Game a tab opens when it names none. When it is unset, the newest saved Game answers. The engine keeps no second record of an active Game.

## Swipe state

Every Swipe owns one complete `story.SwipeState`: the state of play that it holds, such as the Room, the Characters present and the Objective states. The current Swipe state is that of the active Swipe of the last Message, and no other record holds it. Memory entries and the Card changes of the Story memory writer are not part of it, and belong to the Swipe that saved them. A Memory entry never changes after it is written. A Swipe switch or a delete of the last Message therefore takes back the Swipe state, the Memory entries and those Card changes together.

A new Swipe of the last Message starts from `story.StartStateOf`: the state of the active Swipe of the Message before it. For Message 1 it is the state of the `Authored` Swipe at or before the active one. A Room that the player chose for the Message stays chosen across a Retry and a Rewrite. A new Message or a move by the Quantifier ends that choice.

`story.NewOpening` alone builds the opening Narration, for a new Game and for a Reset, in both stores: one Swipe for each Scenario of the World, with the starting state of that Scenario.

## Game rules

`internal/domain/rules` holds pure functions that call no model.

### Added Rooms

The Region of an added Room decides which Triggers of a Region apply there. It comes from `movement.new_room_region`:

| `new_room_region` | Region of the added Room |
|---|---|
| `null` | None: the place lies outside every Region. |
| A Region id of the map | That Region. |
| Left out, blank, or not a text | The Region of the Room that the player leaves. |
| Another text | The same, and the Job logs a warning. |

The destination "On the Road" gives the fixed Room `story.OnTheRoad`, unless a Room of that name exists. The engine ignores the other `new_room` fields there: a model that leaves the Region out would keep the Region of the Room before the ride, and the Triggers of that Region would fire on the way.

### Order of `rules.Apply`

`rules.Apply` runs for each Narration, event Narration and Impersonate Input, in this order:

1. The Objective states are brought in line with the World, which the author can edit while the Game runs.
2. On a Narration, the due nudges are read from the state before the movement according to the Game's Nudges setting (`off` reads none, `normal` checks `after`, and `instant` ignores `after`).
3. The player moves, to a Room of the map or to an added Room.
4. The Characters present are replaced with those of the Quantifier's reading.
5. On a Narration, the Narration count of the Game and of each current Objective rises by 1.
6. The done Objectives end: those that the Objective check found and, on an event Narration, those whose `DoneBy` is its Trigger. The next Objectives become current.
7. On a Narration and an Impersonate Input, the Triggers are evaluated against that state. The Game's Events setting governs event Triggers (`manual` skips automatic evaluation so the player fires them via `rules.ReadyEvents`, `normal` checks `after`, and `instant` ignores `after`); load-only Triggers are unaffected. The `DoneBy` Trigger of an Objective that became current in step 6 waits for a later run.
8. The matching Triggers and the due nudges load their entries. The first matching Trigger with a `Narration` direction gives the event. A Trigger that does not repeat counts as fired when its event Narration commits (including manual events, whose entries are loaded by `rules.ApplyEventLoads`), or at once when it has no `Narration` direction.
9. A matching Trigger that only loads entries ends the Objective that names it in `DoneBy`. A `DoneBy` Trigger with a `Narration` ends its Objective only in step 6 of the event Narration, so a failed event call ends nothing.
10. The encounters of the Characters are updated. This step is last, so that a condition of a first meeting sees the count before this visit.

## Document References

- [Job and busy-state spec](../../models/d1/spec.md): the rules that the model of the Job checks.
- [Model Diagrams](../diagrams/README.md): generated diagrams of the three models.
- [Storage Reference](storage.md): `Store.Update`, the stored initial Game and the delete of a Game.
