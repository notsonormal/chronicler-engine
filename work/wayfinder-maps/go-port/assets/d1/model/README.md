# JobBusy: the TLA+ model of the Job and the busy state

`JobBusy.tla` is the spec-level model for `../spec.md` (version 4). States are what a spec scenario can observe. Actions are what a person or the model does. Each invariant and temporal property names its requirement (`R<n>` of `spec.md`) and its scenarios in the form `[docs/specs/<file>.md] SCENARIO: <n>`.

## The Go repo copy must follow this model

The Go repo keeps a copy of `JobBusy.tla` and its `Trace.tla` in `models/d1/`. Both must follow this model. The copy needs these changes (`JobBusy.tla` here has them all):

- `HoldsSend` holds Send for a Job at its write ahead that has saved no Narration (`j.step = "WriteAhead" /\ ~j.narr`). This replaces the disjunct for a use of a Draft on a typed Input. An Impersonate Job, a used Draft on an Impersonate Input and a used Draft on a typed Input hold Send through the write ahead. The invariant `EarlyFreeNeedsNarration` checks it.
- `EventFails` and `EventOk` leave `health` unchanged.
- `UseAccept` on a typed Input starts a Job at `WriteAhead` (when `wa`), and changes neither the failure line nor the dock.
- `StopFails` needs no Job.
- `DraftAccept` keeps an unused Draft of the chat.
- `FailureClearedOnlyBy` has six events and exempts a removed Game.
- The properties `UseOnInputStartsNoGeneration`, `EventStepMovesNoRole`, `SaveRefusedWhileSendHeld` and `NewRequestKeepsUnusedDraft`, and the invariant `EarlyFreeNeedsNarration`.

`Trace.tla` must replay the same steps: its trace of an Impersonate Job must show Send held through the write ahead, and a new Action refused then. This folder does not touch the Go repo.

## What changed in version 4

The answers G16 to G39 of `spec.md` §6 changed the model in seven places. The other answers change no order of steps and no state that the model holds (a refusal's words, a line's words, the label of a run between two Jobs, the questions of §5a of the spec).

| Answer | Change in `JobBusy.tla` | Property that checks it |
|---|---|---|
| G28 (R11, R39): a failed save in the event Step degrades no Role | `EventFails` no longer sets the Narrator to Degraded. `EventOk` no longer sets it to Healthy: the event call is the Trigger Role, which the model does not hold. | `EventStepMovesNoRole` |
| G35 (R21, rewrite 46): the use of a Draft on a typed Input | It starts a Job at its write ahead (when one is due). The Job holds Send until it ends (`HoldsSend`). It changes neither the failure line nor the dock. | `UseOnInputStartsNoGeneration` (replaces `UseOnInputStartsNoJob`) |
| G38 (R35): six events clear the failure line | `FailureClearedOnlyBy` lists the accept of a Job that starts a generation, a run start, a Stop, a swipe switch, a delete of the last Message and a reset. A removed Game has no line to clear. | `FailureClearedOnlyBy` |
| G34 (R25, R26): a Save during a run | The Save is refused as busy before every other check. The model already guarded the Save with `~SendHeld`. The new property states the rule. | `SaveRefusedWhileSendHeld` |
| G32 (R20b, R21): any unused Draft of the last Message | A new request keeps the unused Draft of the chat until a new Draft is written. | `NewRequestKeepsUnusedDraft` |
| G39 (R24, new scenario: story_memory 44): Send frees early only after a Narration was saved | `HoldsSend` also holds Send for a Job at its write ahead that saved no Narration (an Impersonate Job, a used Draft on an Impersonate Input or on a typed Input). It replaces the disjunct for the typed Input. | invariant `EarlyFreeNeedsNarration` |
| G33 (R27a): a Stop that cannot read the dock on an idle Game | `StopFails` no longer needs a Job. It still changes no variable. | reach check `NR_StopFailsOnIdle` (`ENABLED`) |

G40 (R9, R18, R37) has no effect on the model: `Accept500` already is the read that fails at the accept (500, no Job, the Action box keeps its text) and `OptionsMissing` already is the read that fails inside the Options Step (the Job ends with the line). The model holds no record name, so the name of the record is not a state. Only a comment of `OptionsMissing` changed (the Go copy needs no change).

G37 (R26) has no visible effect in the model: a Job reads the toggle when its front steps end, and a Save is refused until then, so the toggle that it reads is the toggle of its accept.

## Run TLC

TLC comes from `mise` (it pins java temurin-25 and tla2tools 1.7.4 in `mise.toml` of the Go repo). From the folder of the Go repo:

```bash
JAR=$(~/.local/bin/mise where http:tla2tools)/tla2tools.jar
M=/workspace/chronicler-engine/work/wayfinder-maps/go-port/assets/d1/model
~/.local/bin/mise exec -- java -XX:+UseParallelGC -Xmx4g -cp "$JAR" tlc2.TLC \
    -workers 3 -terse -config "$M/core.cfg" -metadir /tmp/tlc-core "$M/JobBusy.tla"
```

Replace `core` with the name of another config. `-metadir` must be outside this folder. The machine had 3 cores and 4 GB for TLC. Run one config at a time: two at once ran out of memory.

## What the model holds

- **7 variables:** `G` (one record per Game: story, Swipes, dock set, Options failure, toggle, failure line, Action box, Rewrite chat, Autoplay run, Cycles), `jb` (one record per accepted Job, numbered by its accept), `late` (stopped Jobs whose model answer is still to come), `health` (the Healthy or Degraded state of the Narrator, the Quantifier, the Options Agent and the Story memory writer), `active` (the active Game), `page` (the Game that the open page shows), `next` (the number of the next accept).
- **34 actions** (20 by the person, 14 by the model). Person: `Typing`, `PageLoad`, `StaleRefused`, `SendAccept` (typed Action, Continue, `/guide`, `/impersonate`, `/options`), `Accept500`, `Refused`, `StopFails` (a Stop that cannot read the dock), `RetryAccept`, `RetriggerAccept`, `DraftAccept` (a request, Another Draft), `UseAccept`, `UseAcceptFails`, `SwipeSwitch`, `RemoveLastMessage`, `SaveGameSettings`, `StartRun`, `Stop`, `SwitchGame`, `ResetGame`, `RemoveGame`. Model: `WriteOk`, `WriteFails`, `QuantifyOk`, `QuantifyFails`, `EventOk`, `EventFails`, `OptionsDone`, `OptionsMissing`, `WriteAheadDone`, `Panic`, `LateAnswer`, `RunNext`, `RunAcceptFails`, `RunRelease`.
- The model has **no** code names. A "number" of a Job (its accept number) is only a way to say "the Job that was accepted n-th". A design need not keep it.
- The failure kinds are grouped: `Call` (an unnamed failure, an empty answer, a timeout, the provider causes), `Empty`, `Room`, `Save`, `Missing`, `Contradiction`, `Event`, `Internal`. `LineLost` is the failure line that cannot be saved (R38), `StopFail` is the Stop that cannot read the dock, also on an idle Game (R27a).
- **Not in the model:** the Trigger Role (R39: the event Step moves no Role that the model holds), the six questions of §5a of the spec (when a write ahead is due, which Messages leave the history, the prompt text, the Call timeout, the body of a Stop, the most number of Swipes: the model leaves the write ahead free with `WaChoices`), the race of two accepts at the same moment (R3), the revision (R41 to R43), the words of a failure line (R37), a request that names no Game (R31a), the status codes. A design checks these in its own tests.
- **One chat for each Message** is in the model (R21a, rewrite 33): `G.chats` holds one chat state for each Message of the story. A delete of the last Message brings back the chat of the one before it.

## Bounds and constants

| Constant | Meaning |
|---|---|
| `Games`, `JobGames` | the Games (2 at most), and the Games on which a Job or a run may start |
| `MaxJobs` | the most Jobs that one run of the model accepts (2, 3 for `chat.cfg`, `reach-use.base` and `runlive.cfg`) |
| `MaxMsgs`, `MaxSwipes` | the most Messages in a story, the most Swipes of the last Message |
| `Budget` | the Budget of an Autoplay run; 0 means no runs |
| `KindsOn` | which requests the person may send |
| `Faults` | which failures the model may cause |
| `WaChoices` | `{FALSE}`, or `{TRUE, FALSE}` when the write ahead after a Narration is in the run |
| `ToggleInit` | the values of "Generate options after each narration" that a Game may start with, and that a Save may set |
| `GameOps` | which changes of a Game the person makes: `Switch`, `Reset`, `Delete` |

The model checks a Game with up to 5 Messages and up to 2 Swipes. A bigger `MaxJobs` made some configs run more than 20 minutes (`MaxJobs = 4` in `chat.cfg` ran 14 minutes without finishing), so most configs use 2: two Jobs are what the questions of the busy state need (one Job that holds Send, one Job in the tail, one new accept). `chat.cfg` and the reach checks of a Draft use on an Input use 3 Jobs with fewer other requests.

## The configs

All ran on the same machine, one at a time, on the version 4 model (3 workers, one config at a time). The state counts do not change when the run is repeated.

| Config | What it checks | States generated | Distinct states | Depth | Time | Result |
|---|---|---|---|---|---|---|
| `core.cfg` | One Game: typed Action, Continue, `/impersonate`, `/options`, Retry, Retrigger, a swipe switch, a Save, Stop (also a Stop that cannot read the dock), a Quantifier or event failure, a panic, a late answer, the write ahead with the toggle on or off. | 9,407,418 | 1,489,756 | 19 | 460 s | passes |
| `options.cfg` | The Options Step with the toggle on, the write ahead, `/impersonate`, Retry, a swipe switch, an `/options` Job that cannot read the settings. A second Job accepted during the tail: a late set dropped, Send and Stop meet the tail. | 1,763,217 | 396,956 | 20 | 73 s | passes |
| `rewrite.cfg` | The Draft Job, Another Draft, the use of a Draft, Retry, a swipe switch, a delete of the last Message, Stop; a Rewrite chat for each Message; the write ahead after a used Draft. | 5,679,581 | 1,107,848 | 27 | 264 s | passes |
| `chat.cfg` | A Draft on a typed Input (reached after a delete of its Narration), the use of a Draft on it (no generation; a Job at its write ahead that holds Send; the failure line stays), and a delete that brings back the chat of the Message before. It runs with and without a write ahead (`WaChoices` is `{TRUE, FALSE}` since version 4, so it is bigger). | 12,056,811 | 2,725,118 | 38 | 607 s | passes |
| `autoplay.cfg` | An Autoplay run of up to 2 Cycles (Budget 2): Continue, first Option or Impersonate; Stop; a refused write; a failure that ends the run; an accept that cannot read a record; Retrigger; the lost failure line (`LineLost`). | 1,128,909 | 210,776 | 20 | 43 s | passes |
| `rungames.cfg` | An Autoplay run with a Game switch, a reset and a delete of its Game (2 Games, Budget 1, 2 Jobs). | 1,613,181 | 289,759 | 26 | 42 s | passes |
| `games.cfg` | Two Games: a stale page, a Game switch, a reset and a delete of a Game that a Job holds; a late answer after each; a Job that goes on in a Game that is not active. | 6,051,004 | 837,798 | 27 | 184 s | passes |
| `live.cfg` | The temporal property `JobsEnd` with weak fairness of every model step. | 533,857 | 159,614 | 19 | 37 s | passes |
| `runlive.cfg` | The temporal property `RunEnds` (3 Jobs, Budget 1, Continue and Impersonate only). | 245,842 | 55,772 | 28 | 31 s | passes |

All ran on the final model, one at a time (3 workers on 3 cores). `rungames.cfg` and `runlive.cfg` have small bounds because the larger ones (3 Jobs) ran past 15 minutes. The configs are bigger than in the first version because the opening Narration is now analysed (its Retry and the use of a Draft on it can move the player and fire a Trigger).

Every config checks the invariants `TypeOK`, `OneFrontJob`, `RunHoldsGame`, `RunJobsOnlyInRun`, `GoneGameHoldsNothing`, `StoryKeepsOpening`, `ReadyMeansNothingHolds`, `NoDoubleAction`, `NoWriteAheadAfterFailure` (R12), `EarlyFreeNeedsNarration` (R24) and the action properties `OpeningIsAnalysed` (R16, R21), `OptionsCallFailureGivesActionBack` (R28), `PanicKeepsTextWritesLine` (R40), `InputWithNarration`, `LateOptionsDropped`, `DeleteGivesEarlierChatBack` (R21a), `UseOnInputStartsNoGeneration` (R21), `EventStepMovesNoRole` (R11, R39), `SaveRefusedWhileSendHeld` (R26), `NewRequestKeepsUnusedDraft` (R20b, R21), `FailedWriteAheadShowsNoLine` (R39), `FailureClearedOnlyBy` (R35, six events), `StopLeavesIdle`, `StopClearsOptionsFailure`, `StopGivesActionBack`, `FailedJobGivesActionBack`, `LateAnswerChangesNothing`, `RefusalWritesNothing`, `JobWritesOwnGameOnly`, except `live.cfg` and `runlive.cfg`, which check only `JobsEnd` and `RunEnds`. (Each config lists the properties that apply to it; `rungames.cfg` lists a shorter set. `TypeOK` also checks that a dock set and a chat are real.)

## Is the model empty? The reach checks

`reach.base`, `reach-wa.base`, `reach-use.base` and `run-reach.sh` run 32 "must fail" checks. Each is an invariant `NR_*` (or an action property: `NR_LateSetDropped`, `NR_EarlierChatBack`, `NR_UseOnInput`, `NR_OpeningRetryFires`, `NR_OptionsCallActionBack`, `NR_OpeningUseFires`, `NR_TailPanicAfterAccept`, `NR_PanicAfterSave`, `NR_UseOnInputWritesAhead`, `NR_RequestOverDraft`) or an `ENABLED` check (`NR_StopFailsOnIdle`) that says "this state never happens". TLC must report a violation and show a trace. All 32 do, so each state is reachable: two live Jobs of one Game, a failure line while a tail runs, an Action given back, a late answer still to come, a run that plays its Cycles, a run that ends on a failure, a used Draft, an event Message, a second Swipe, an offered set, an Options failure, a stale page, a stale page after a reset, a removed Game, a late Options set that the dock drops, a failure line that cannot be saved, an event Narration that the Quantifier read, an Options Step after a failed Job, an `/options` Job that cannot read the settings, a delete that brings back an earlier chat, a Draft used on a typed Input, a write ahead after an Impersonate Job and after a used Draft, a Degraded Story memory Role, a Retry of the opening that fires a Trigger, the use of a Draft on the opening that fires a Trigger, an `/options` Job whose Options call fails and gives its Action back, a panic in the tail after a newer Job was accepted, a panic after the text save, a use of a Draft on a typed Input that starts a Job for its write ahead, a new request over an unused Draft, and a Stop that cannot read the dock on an idle Game. The action properties are about steps, so they show a trace of a step. (`StopFails` changes no variable, so only the `ENABLED` check can see it: it is violated by the first state.)

```bash
export TLC_CMD=<a script that takes "reach/<name>" and runs TLC on reach/<name>.cfg as above>
model/run-reach.sh                 # all 32
model/run-reach.sh NR_UseOnInput   # one
```

All 32 run in 247 s together (3 cores). The reach checks write their traces to `model/reach/` (delete it after the run).

## Does the model catch a mistake? Mutation checks

Twenty-four single-change mutations of the model. Each one is caught by the invariant or property named here, on the config named here. (The mutations are not kept: apply the change to a copy of the model.)

| Mutation | Config | Caught by |
|---|---|---|
| Send is held by a run only, not by a Job | `core` | `OneFrontJob` |
| A Stop gives no Action back | `core` | `StopGivesActionBack` |
| A Stop keeps the failure line | `core` | `StopLeavesIdle` |
| A Stop keeps the Options failure | `options` | `StopClearsOptionsFailure` |
| A late Options set is not dropped | `options` | `LateOptionsDropped` |
| A failed Job gives no Action back | `core` | `FailedJobGivesActionBack` |
| The write ahead runs after a failed Job | `options` | `NoWriteAheadAfterFailure` |
| A failed write ahead writes a failure line | `options` | `FailedWriteAheadShowsNoLine` |
| The use of a Draft on a typed Input clears the failure line | `chat` | `UseOnInputStartsNoGeneration` |
| The Job of a use of a Draft on a typed Input does not hold Send | `chat` | `UseOnInputStartsNoGeneration` |
| The use of a Draft on a typed Input starts no Job at all (the version 3 rule) | `reach-use` | the reach check `NR_UseOnInputWritesAhead` stops failing (it must fail) |
| A failed event Step degrades the Narrator (the version 3 rule) | `core` | `EventStepMovesNoRole` |
| A Save of the Game settings is accepted while Send is held | `core` | `SaveRefusedWhileSendHeld` |
| A Save of the Game settings clears the failure line | `games` | `FailureClearedOnlyBy` |
| Send frees early for a Job that saved no Narration (an Impersonate Job at its write ahead) | `core` | `EarlyFreeNeedsNarration` |
| A new request takes an unused Draft away from the chat (the version 3 rule) | `rewrite` | `NewRequestKeepsUnusedDraft` |
| A Stop that cannot read the dock needs a Job (the version 3 rule) | a one-Job config | the `ENABLED` check `NR_StopFailsOnIdle` stops failing (it must fail) |
| A delete of the last Message wipes the chat of the Message before | `chat` | `DeleteGivesEarlierChatBack` |
| An accept clears the failure line of every Game | `games` | `FailureClearedOnlyBy` |
| The Retry of the opening Narration is not analysed (the old rule) | `options` | `OpeningIsAnalysed` |
| The use of a Draft on the opening Narration is not analysed | `rewrite` | `OpeningIsAnalysed` |
| An `/options` Job whose Options call fails gives no Action back | `options` | `OptionsCallFailureGivesActionBack` |
| The end of a Job clears a failure line that an earlier Job's tail wrote | `options` | `FailureClearedOnlyBy` |
| A panic writes no failure line | `options` | `PanicKeepsTextWritesLine` |

## What the checks do not prove

- `LateAnswerChangesNothing` and `RefusalWritesNothing` hold because the model defines a late answer and a refusal as steps that write nothing. They restate requirements R29 and R25 as tests for the design. The model cannot check that a design guards its writes.
- R41 to R43 (the revision) are not in the model. A design checks them in its own tests: every step of the model that changes `G` or `jb` is a write that raises the revision.
- The bounds are small (2 or 3 Jobs, 2 Games, 5 Messages). A bug that needs more Jobs at once is not found.
- The model checks an unused Draft of the chat as one state ("draft"). It does not count the Drafts: after a use it holds "used", although an older unused Draft may remain.
- Two checks need two config runs of a different shape (`chat.cfg` for the Rewrite chats, `rungames.cfg` for a run with a Game change), because one config with every request on is too big for TLC in minutes.
- No TLC run found two spec scenarios that cannot both hold. The questions that §6 of `spec.md` lists came from reading the scenarios against each other and from the interleavings that the model reaches. The owner answered all of them, and the model builds the answers.
