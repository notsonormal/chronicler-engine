# Game Flow

## Overview

Any request that generates text starts a background **Job** inside `jobs.Engine` (`internal/application/jobs`), implementing the `jobspec.Engine` contract (`internal/application/jobspec`). The HTTP handler returns as soon as the request is accepted or refused; the Job runs on its own context (`e.root` child) and commits each state change atomically via `Store.Update`. While any Job or Autoplay run holds a Game, that Game is busy.

Three TLA+ models under `models/` verify the concurrency rules: `models/d1/JobBusy.tla` (Job and busy state), `models/screen/ScreenSync.tla` (revision and screen polling), and `models/game_life/GameLife.tla` (create, switch, reset, delete, and late-answer drop). Generated Mermaid diagrams sit in [docs/diagrams/README.md](../diagrams/README.md).

## The Job

Actions (free text, Continue, `/guide`, `/impersonate`, `/options`), Retry, Retrigger, Rewrite, and Draft Use start Jobs. An Autoplay run starts sequential Jobs inside one Game hold until its `Budget` (1–100 Cycles) finishes, a Job fails, Stop/Reset/Delete interrupts it, or accept cannot read a required record.

- A Job targets the Game named at accept and snapshots `GameSettings` once (`jobspec.Settings`, with the preset of each type). Later Game settings Saves do not affect the running Job.
- A Job writes at most two generations: the main generation (Narration, Impersonate Input, or Retry Swipe) and one event Narration if a Trigger fires.
- After `StepQuantify` succeeds cleanly without a fired Trigger (or after the event Narration's `StepQuantify`), a Narration Job whose `OptionsAlwaysOn` or `writeAhead` flag is set transitions to tail work (`StepOptions` or `StepWriteAhead`) and **releases Send**. `StepWriteAhead` frees Send only when `j.narr` is true (an Impersonate-only Job keeps Send held). Story-mutating requests and Autoplay runs wait until all live and tail Jobs finish.
- **Options dock tail fence**: each Narration Job stamps `g.narrSeq = j.seq` when it saves, and each Options save stamps `g.dockSeq = j.seq`. A finishing Options Step drops its result (or failure) whenever `g.narrSeq > j.seq || g.dockSeq > j.seq`.
- **Write ahead**: a Job that saved text with no failure line inspects the next planned history cut (`WriteAheadDue` returns `true` so post-save sizes are always checked) and commits any uncovered chunks onto the saved Swipe.
- Failures end the Job and store a `FailureLine`, except for failed State writers (Quantifier, Objective check, Story memory writer) and failed Options, which preserve prior state and continue (Options records its failure on the dock).
- A stored `FailureLine` persists until cleared by: accepting any Job other than Draft Use on a typed Input, starting an Autoplay run, Stop, Reset, Swipe switch, or Delete of the last Message.
- A **Draft Job** (`StepWrite` via `model.Draft`) runs `memoryBefore`, stores only a Draft on the Rewrite chat, and leaves Messages, Swipes, and Swipe state untouched.
- **Draft Use** (`Engine.DraftUse`) promotes the Draft into a Swipe synchronously under `e.mu`. For a typed Input with no write ahead due, it finishes immediately; otherwise it starts a Job at `StepQuantify` (or `StepWriteAhead` for a typed Input).

## Single-Lock Engine and Active Game

`jobs.Engine` guards all in-memory busy state for all Games under a single mutex (`e.mu`), mapping `GameID -> *gameState`. Each `gameState` tracks `live` Jobs (at most one holding Send plus any tail Jobs), an optional Autoplay `run` pointer, `narrSeq`, `dockSeq`, `gone`, and `resetInto`. Model calls and step reads run outside `e.mu`; every state commit checks `!j.dead` under `e.mu`, executes `Store.Update`, reports to any attached observer, and bumps `revision.Ledger`.

The **initial Game** pointer persists in storage (`active_game` in SQLite, or in memory in `browser` mode; see [storage-spec.md](../storage-spec.md)), read and written through `ports.Store`. It answers which Game a tab opens when it names none, falling back to the newest saved Game when unset. `games.Service` sets it at boot and on create, and the Job engine updates it on a switch, clears it on delete when matching, and updates it on Reset only when the reset Game was initial or none was set. There is no separate in-memory active-Game mutex. Lock order is acyclic: `jobs.Engine.mu -> store -> revision.Ledger.mu`.

- Every request that writes a Game goes through the engine, passing a `jobspec.GameRef` (`NamesNothing` or `NamesGame`). `SaveGameSettings` takes any stored Game by id and is refused with `409` while `sendHeld()` is true. `ChangeRoom`, an edit, a delete, and a Swipe switch act on the tab's named (or initial) Game and are refused while `busy()` is true.
- `games.Service.Create` runs its steps inside `HoldGameCreate`, so no other request comes between them.
- `Stop`, `Reset`, and `RemoveGame` call `e.kill(g, reason)`, setting `j.dead = true`, canceling each Job context, and clearing `g.live` and `g.run`. The browser puts an unsaved Action back into the Action box. Late answers hit `lockLive`, emit `DropLate`, and write neither game data nor `llm_messages`.
- `SwitchGame` updates the stored `active_game` initial Game pointer without stopping Jobs on any Game.
- `RemoveGame(ctx, requester, game)` refuses (`400`) only when `game` is open in the requesting tab (`requester`), and otherwise deletes `game` (even if open in another tab or pointed to by `active_game`), killing any background Jobs on it.

## Job Pipeline

The stateless `jobsteps.Steps` adapter implements `jobspec.Store`, `jobspec.Model`, and `jobspec.StoryMemory` with no per-Game or per-Job fields.

```mermaid
flowchart TD
    Start(["Request accepted (jobs.Engine)"]) --> Kind{"Job kind"}
    Kind -->|"/options"| Opts["StepOptions (end-of-Job hook)"]
    Kind -->|"Draft Use on Narration"| Quant
    Kind -->|"Draft Use on Input"| WA
    Kind -->|"Action, Retry, Draft"| Mem["memoryBefore (Story memory writer)"]
    Kind -->|"Retrigger, Event Retry"| Event
    Mem --> Write["StepWrite (Narrator or Draft call)"]
    Write -->|"Draft"| DraftSave["StoreDraft (Rewrite chat)"]
    DraftSave --> End(["Job ends"])
    Write -->|"Text saved + staged memory"| Quant["StepQuantify (Quantifier and Objective check at once)"]
    Quant --> Rules["Trigger step (pure rules.Apply)"]
    Rules -->|"SaveQuantifierResult + Event fired"| Event["StepEvent (Trigger Role call)"]
    Event -->|"AddEvent / AddSwipe"| Quant
    Rules -->|"No event"| Tail{"After-front transition"}
    Tail -->|"Narration + OptionsAlwaysOn"| OptsFree["StepOptions (Send released)"]
    Tail -->|"writeAhead + no failure"| WAFree["StepWriteAhead (Send released if Narration)"]
    Tail -->|"Otherwise"| End
    OptsFree -->|"writeAhead + no failure"| WAFree
    OptsFree -->|"Otherwise"| End
    Opts --> End
    WAFree --> WA["Write ahead chunks saved to Swipe"]
    WA --> End
```

Typed Actions stay in memory (`front.action.Text` shown as the pending row) until `SaveText` commits both the Input and Narration together in one transaction. Before saving, `jobsteps` includes the Action as the tail history entry and scans it in memory for keyed Lorebook entries; `SaveText` then anchors Input matches on the Input Message, Narration matches on the Narration Message, and Guide/Impersonate direction matches on the preceding Message.

## Swipe State and Scenarios

Every Swipe owns one complete `story.SwipeState`:

- `CurrentRoomID`, `AddedRooms` (`added_rooms` JSON map), and `PlayerChosenRoom`
- `CharactersPresent` and `Encounters` (`TimesMet`, `CurrentlyMeeting`)
- `FiredTriggers` and `EventRecord` (when an event Trigger fired)
- `LoadedEntries` (`Characters` and `Lore` maps of entry key to anchor `MessageID`) and `HeldByRepeatingTriggers`
- `Objectives`: for each Objective its status (`waiting`, `current`, `done`, `skipped`), its Narration count while current, the Messages at which it started and ended, and the quote the Objective check gave when it ended the Objective
- `NarrationCount`: ordinary Narrations completed in the Game; an authored opening, event Narration and Impersonate add none
- `NudgeFirstShown`: for each repeating nudge Trigger, the starting count at which it first showed

No separate "current state" record exists; the current state is the active Swipe's state on the last Message. `story.StartStateOf` returns the previous Message's active Swipe state (or, for Message 1, the state of the `Authored` Swipe at or before the active one), preserving `PlayerChosenRoom` and its Room (including an added Room) across Retries and Rewrites of that Message. Starting a new Message or a Quantifier move clears `PlayerChosenRoom`.

At Game creation (and Reset), `story.NewOpening` builds the opening Narration with one Swipe per Scenario (or one empty Swipe when a World has none). The default Scenario is active. Each Scenario sets its starting Room, opening text, optional Start premise (both rendered with `{{user}}`), starting Characters (each starting with `TimesMet: 1`, `CurrentlyMeeting: true`), pre-fired Triggers, and the state of each Objective (`story.StartingObjectives`): the Objectives that the Scenario names are current, everything that they need is done and the rest waits; with none named, each Objective that needs nothing is current. It skips a Character or a Trigger that the World does not have. It anchors at Message `0` each keyed Character that is present, and the keyed entries that the opening text, the Start premise, or the `Direction` of a starting Objective names. Both stores call it, with a World that carries its Characters.

Memory entries and writer Card changes belong to the Swipe that saved them. Switching Swipes or deleting the last Message automatically reverts Swipe state, Loaded entries, Memory entries, and writer Card changes together.

## Game Rules

`internal/domain/rules` contains pure, model-free functions (`Apply`, `ApplyRoomChoice`, `MarkEventFired`).

### Rooms and Added Rooms

A Quantifier destination matches an existing Room first by exact id, then by spelling-normalized `nameKey` (lowercased, punctuation collapsed, leading `"the"` stripped). Authored map Rooms take precedence over added Rooms. If no Room matches and the destination is not "On the Road" (below), `addRoom` creates an added Room with id `added_<slug>` (appending `_2`, `_3`, ... on collision) and the Quantifier's description (or a fallback sentence). A Region that the reading gives beside an existing Room changes nothing.

The Region of an added Room comes from `movement.new_room_region`:

| `new_room_region` | Region of the added Room |
|---|---|
| `null` | None: the place lies outside every Region. |
| A Region id of the map | That Region. |
| Left out, blank, or not a text | The Region of the Room that the player leaves. |
| Another text | The same, and the Job logs a warning. |

The other fields of the answer count in every case.

`movement.new_room_joins` names the Room that the new Room joins, a map Room or an earlier added Room, by id or by name. Left out, `null` or not a text, the Room stands on its own; a Room that does not exist gives the same, and the Job logs a warning. `movement.new_room_direction` is kept in the words of the answer, because the exits of a World have no fixed list of directions.

The destination "On the Road" gives the fixed Room `story.OnTheRoad`, unless a Room of that name exists. The engine ignores the other `new_room` fields there: a model that leaves the Region out would keep the Region of the Room before the ride, and the Triggers of that Region would fire on the way.

A Region's or Room's `hidden` mark, a Region's `travel_room` and `travel_directions`, and an Objective's `place` and `shows` change no game rule and no prompt. Only the Room map reads them.

The player's Room form (`rules.ApplyRoomChoice`) either picks an existing Room id or always creates a new added Room with validated name (max 120 chars) and description (max 2000 chars), setting `PlayerChosenRoom = true` without calling a model or evaluating Triggers.

### Order of `rules.Apply`

For each analyzed Message (`KindNarration`, `KindImpersonate`, or `KindEvent`), `rules.Apply` first brings the Objective states in line with the World, which the author can edit while the Game runs (`story.ObjectiveProgress.Join`). An unended Objective that the World no longer has loses its state. An Objective without a state gets `skipped` when an Objective that needs it has started, or when an Objective that waits for at least the same Objectives has ended and no current Objective waits for exactly the same ones. Otherwise it gets `waiting`. Then `rules.Apply` runs in this exact order:

1. **Movement**: resolves `Destination` or creates an added Room, clearing `PlayerChosenRoom` if the Room changed.
2. **Consistency check**: verifies the Room, Characters present, and Encounters reference valid entries.
3. **Characters present**: replaces `CharactersPresent` with deduplicated known Character ids from the Quantifier result.
4. **Narration count** (`KindNarration` only): adds 1 to each current Objective's count and to the Game's `NarrationCount`.
5. **Objectives that end before the Triggers**: the Objectives that the Objective check found done end. On an event Narration, each current Objective whose `DoneBy` is the narrated Trigger ends too. Ending is one step, `ObjectiveProgress.MarkDoneAndPromote`: the named Objectives become `done`, every unended Objective that one of them needs is `skipped`, and then each waiting Objective whose needs have all ended becomes `current`. Each new current Objective loads the keyed entries that its `Direction` names, without its `Material`.
6. **Trigger evaluation** (`KindNarration` and `KindImpersonate` only): checks every Trigger in World order, skipping nudge Triggers, non-repeating Triggers in `FiredTriggers`, invalid Room+Region pairings, missing references, and the `DoneBy` Triggers of Objectives that became current in this apply. A Trigger matches when its `Objective`/`After` threshold, Character encounter comparison (`Eq`, `Gte`, `Lte`, `Lt`, `Gt`), and Room or Region condition all hold.
7. **Apply matching Triggers**: loads each matching Trigger's keyed `Loads` (updating `HeldByRepeatingTriggers` for repeating Triggers). Non-repeating load-only Triggers mark themselves fired immediately. The first matching Trigger with a `Narration` direction produces `Fired` (`EventRecord`); `MarkEventFired` adds it to `FiredTriggers` when the event Narration commits (if non-repeating).
   - **Nudges on a Narration only**: nudges due from the state before movement load their `Loads`. A one-shot nudge adds its key to `FiredTriggers`. A repeating nudge records its first starting count in `NudgeFirstShown`. Neither produces an event. An event Narration shows due nudges without recording them; Impersonate omits them from its prompt and records none.
8. **`DoneBy` without a Narration**: each current Objective whose `DoneBy` names a matching load-only Trigger ends, as in step 5. A `DoneBy` Trigger with a Narration ends its Objective only in the event Narration, so a failed event call ends nothing.
9. **Encounter transitions**: updates `CurrentlyMeeting` and increments `TimesMet` for newly present Characters. Running this last ensures first-encounter Triggers observe prior `TimesMet` values.

## Related Documents

- [Model Diagrams](../diagrams/README.md) — Statecharts and scenario sequence diagrams generated from `JobBusy.tla`, `ScreenSync.tla`, and `GameLife.tla`.
- [Storage Specification](../storage-spec.md) — Atomic `Store.Update`, `active_game`, and Game deletion contracts.
- [Agent System Reference](agent-system.md) — Quantifier, Objective check, Options, and Story memory writer Hooks and retry behavior.
- [Narration System Reference](narration-system.md) — Connection slots, Narrator Mode, and Objective call matrix.
- [Dashboard Reference](dashboard.md) — How the UI observes busy state, pending rows, Options dock, and failures.
