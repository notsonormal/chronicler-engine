# 04-invariants — phase 1 inventory

Read-only scout. Base commit `d0c84fc1` (branch `long-term-memory-2`), read from
`/workspace/chronicler-engine/tmp/ambition-wt/invariants`. No repo file was edited and no
compile was run.

## Headline

The engine states its rules in prose far more than it enforces them in code. Production
`src/` holds **12** reachable panic sites (after removing two false positives: the `.expect(` /
`.unwrap(` hits at `src/adapters/driving/http/templates.rs:25,64` are inside askama template
source strings, not Rust calls). Of those 12, **5 encode a domain rule**: the two migration
asserts (`plumbing.rs:83,88`), the Test-layer `debug_assert` (`core.rs:192`), the pause `assert!`
(`pause.rs:56`) and the `unreachable!` on the text-check mode (`harper_text_checker.rs:78`). The
other 7 only say "this regex, literal or `:memory:` database is valid". So the assumption
surface is much wider than the panic surface: the engine states its rules in prose, not in
asserts.

By contrast I found **60** invariants that the code relies on, in 7 clusters. Counting the
strongest mechanism for each: 5 by the type system or a compile-time assert, 3 by a database
constraint, 4 by the TLA+ gate model, 9 by a runtime guard that refuses a bad write, 3 by a
feature-gated assert, 4 by a test, and **32 by nothing at all** — the code simply happens to do
it. Three of those 32 I already believe are **false**, with a concrete witness below.

| Suspicion | Invariant | Witness |
|---|---|---|
| **FALSE** (inferred) | `sanitize_llm_output` is idempotent (D3) | `"<thought>x</thought><channel\|>text"` keeps `<channel\|>` after one pass, drops it after two. The leading-marker regex runs at `sanitize.rs:18`, before the thought block is removed at `:19`. |
| **FALSE** (known, from reading) | A writer call holds at most `call_limit` tokens (C6) | `leading_within` returns `past.max(1)` (`history_cut.rs:142`), so one Message larger than the limit goes in alone. A 40 000-token Message busts the 4 000-token call budget of `MEMORY_WRITER_CALL_TOKENS` (`token_budget.rs:95`). |
| **FALSE** (known) | `games.world_key` / `games.persona_key` name existing rows (E9) | no SQL foreign key (by design, `storage.md` "Cross-cluster logical references"), and `WorldCatalogue::delete_world` (`world_catalogue.rs:63`) has no check for Games that use the World. |

## Method

Sources mined, each with the command that found it:

| Source | Count | Command |
|---|---|---|
| panic sites in `src/` | 12 real | `grep -rn --include=*.rs -E '\.expect\(\|\.unwrap\(\|unreachable!\|panic!\|debug_assert\|assert!' src \| grep -v '_tests.rs' \| grep -v 'src/test_support/'` |
| rule-word comments in `src/` | 59 | `grep -rn --include=*.rs -E '//.*\b(always\|never\|must\|invariant\|exactly one\|at most\|guaranteed)\b' src` |
| universal sentences in `docs/specs/*.md` | 68 | same pattern over the 31 spec files (7601 lines) |
| `as` casts in `src/` | 70 | `grep -rn --include=*.rs -E " as (usize\|i64\|u32\|i32\|u64)\b" src` |
| silent defaults | 81 | `grep -rn --include=*.rs -E "unwrap_or_default\(\)\|\.unwrap_or\(" src` |
| DDL and migrations | 1043 lines | `src/adapters/driven/storage/utils/plumbing.rs` |

Docs read in full: `CONTEXT.md` (210 lines), `docs/diataxis/reference/game_flow.md` (80),
`docs/diataxis/reference/storage.md` (164), `.agents/skills/verify-gate/SKILL.md`,
`coverage.toml`, `docs/specs/actions.md` §Properties, `swipe_new.md` §Properties,
`retrigger.md` §Properties, `story_memory.md` 46.11–46.14.

Existing property-test capability: `proptest = "1.6"` is a dev-dependency (`Cargo.toml:49`) and
is already used at `src/domain/model/utils/game_rules_tests.rs:693`. So the proptest checks in
the shortlist are cheap to build. TLC and the JDK come from `mise` via
`.agents/skills/verify-gate/check.py`. Kani is not installed.

## What the TLA+ model already proves, and what it leaves out

Source: `.agents/skills/verify-gate/SKILL.md` → "The model", "Scope". Twenty-four actions over
the gate; 18 rules; 7 configs.

**Covered up to bounds** (1–2 Games, 1–3 Jobs, a budget of 1–2 cycles): `OneJob`,
`BusyRefusesStory`, `StopLeavesIdle`, `StopNoFailureLine`, `StopClearsOptionsFailure`,
`SwipeClearsFailures`, `StoppedJobWritesNothing`, `NextJobKeepsHolder`, `RunHoldsItsGame`,
`StoppedRunStartsNoJob`, `RunRefusesConfig`, `RunEndReasons`, `BudgetBound`,
`RunFailureLineStays`, `RunEndsIdle`, `DeleteNotActive`, `ActiveExists`.

**Explicitly out of scope** (SKILL.md, "Scope"): storage faults; the failed dock read of a
stop; the story content (only the last Message's type is modelled, so no rule counts a Swipe's
writes); the config (no config variable); a server restart (the registry is memory only); that
a Job always ends; that a stopped Job makes no further model call.

**Not in the model, and not in the scope list either** — these are my findings, not the
skill's: the story and Swipe structure (S1–S8), the Swipe state and game rules (B1–B6), memory
entries and the history cut (C1–C10), the prompt and its budget (D1–D8), the storage and
schema rules (E1–E14), and the round trips (G1–G5). The gate model is the only formal
artefact, and it covers concurrency only.

---

## A. Story and Swipe structure

| id | Statement (universal) | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| S1 | Every Message has at least one Swipe. | `mappers/message.rs:67`; `tail.rs:20`; `CONTEXT.md` "Swipe" | mapper returns `Internal("message N has no swipe")`; `insert_message` is always followed by `insert_swipe` in the same tx (`gate.rs:769,794`) | `text()` returns `""`, `current_state()` returns `None`, the story log shows a blank entry | SQL query over a real DB: `SELECT m.id FROM messages m LEFT JOIN message_swipes s ON s.message_id=m.id WHERE s.id IS NULL` | low (harm 3, likelihood 1) |
| S2 | The active Swipe index of a Message is inside its Swipes. | `tail.rs:23` `get`, `tail.rs:30` `current_at` (no check), `generation.rs:326`, `stories.rs:25` LEFT JOIN | **silently clamped**: `ensure_valid_swipe_index` sets 0 and returns `true`, and the caller ignores the bool (`mappers/message.rs:76`, `message.rs:148`) | `current_at()` names a Swipe that does not exist; a Retry writes `SwipeAt{swipe: active}` and `set_swipe_state` updates 0 rows, so the state save lands nowhere and no error is raised | proptest over `Message` + the mapper, plus the SQL check `SELECT id FROM messages m WHERE active_swipe_index >= (SELECT COUNT(*) FROM message_swipes WHERE message_id=m.id)` | **high** (harm 5, likelihood 2) |
| S3 | The Swipe indexes of a Message are dense `0..n-1`. | `gate.rs:892` `swipe: tail.last.swipes.len()`; `gate.rs:514` bounds check against `swipes.len()`; `tail.rs:23` `get(index)` | no `DeleteSwipe` write exists (`TxWrite` enum, `transaction.rs`), so a gap cannot appear; `UNIQUE(message_id, swipe_index)` turns a duplicate into an error (`plumbing.rs:233`) | `swipes[i].swipe_index != i`, so every `SwipeAt` names the wrong Swipe | proptest: apply the write ops to a model DB and assert `min..=max == 0..n-1` | medium (harm 5, likelihood 1) |
| S4 | The order of the loaded `swipes` Vec matches `swipe_index`. | `tail.rs:23,30`; `stories.rs:380 ORDER BY swipe_index ASC` | the query's `ORDER BY`, plus S3 | the same as S3 | proptest over the mapper with shuffled rows | medium |
| S5 | The story keeps its last Message (a delete needs more than one). | `tail.rs:70` `can_delete`; `gate.rs:558` | `Tail::count > 1`, which `stories.rs:331` computes with `COUNT(*)`; the DB has no constraint | a Game has no story at all; `tail()` returns `None` and every request answers 400 | SQL: `SELECT game_id FROM messages GROUP BY game_id HAVING COUNT(*) = 0` is vacuous — instead the state machine over `delete_last` | low |
| S6 | The first Message of a Game is the opening Narration. | `story_memory.rs:71` `history.first()` is the `<Opening>`; `bootstraps/init_game.rs` | convention only; no check on read or write | the story memory shows the wrong Message as the opening, word for word, in every prompt of that Game | proptest over the create path: assert `messages[0].kind == Opening` | medium (harm 4, likelihood 2) |
| S7 | Within one Game, story order equals id order. | `stories.rs:349 ORDER BY id`; `stories.rs:208 ORDER BY m.id`; `memory_entry.rs:56` binary search | SQLite `INTEGER PRIMARY KEY` autoincrement order, and no write ever moves a Message | `first_uncovered` returns the wrong index, so a cut re-covers or skips Messages | proptest state machine over the storage ops, then assert sortedness | medium (harm 5, likelihood 1) |
| S8 | Every Swipe of a Message was written by the Job that wrote the Message, and its state is written at most twice. | `gate.rs:86` "`save_state_update` consumes it" | **the type system**: `SavedText` is consumed by `save_state_update` (`gate.rs:828`), and its field is private (`gate.rs:88-96`) | a third state write overwrites the analysed state with a pre-analysis one | a tier-1 test cannot reach this; it is a compile-time property. Record it as the one type-enforced story rule | high value, 0 risk |

## B. Swipe state and the game rules

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| B1 | Every Character present is in the current Room. | `game_rules.rs:232` `assert_character_consistency` | `#[cfg(feature = "diagnostics")]` only (`game_rules.rs:226-241`) — the release build has an empty `Ok(())` | the narrator is told a Character is in the room who is not; a Trigger reads a false encounter | proptest over `game_rules::apply`: `state.scene.characters_present` ∩ Characters whose `room_id != state.movement.current_room_id` is empty | **high** (harm 4, likelihood 4) |
| B2 | The `encounters` keys are Characters, and `currently_meeting` is a subset of the Characters present. | same assert | diagnostics feature only | a Trigger on a Character who is not there fires | same proptest | high |
| B3 | The current Room exists in the Map or in `dynamic_rooms`. | `swipe_state.rs:53-60` returns `Option`; the callers of `room()` decide | diagnostics feature only; `room()` returning `None` is handled by each caller | the room header renders empty and the prompt loses the room | proptest over `apply` with an unmatched destination (the "added room" path at `game_rules.rs:123`) | high |
| B4 | A one-shot Trigger never fires twice. | `game_rules.rs:202` `is_trigger_fired` | the fired set in `Encounters`, written inside the same Swipe state; no cross-Swipe check | the same event Narration repeats every turn | proptest over `apply`: apply twice, assert the fired Trigger set only grows | medium |
| B5 | A fired Trigger's index is inside its Character's Trigger list. | `game_rules.rs:165` "Each result carries the Trigger's index"; `encounters.is_trigger_fired(character, index)` | nothing between the read and the write, since both come from the same `results` vec | a fired record that names no Trigger, so the one-shot rule is lost | proptest | low |
| B6 | The start state of a Message is the active Swipe state of the Message before it. | `tail.rs:37-45` `start_at`; `retry` builds from it | `Tail::state_before_last` is read by one query (`stories.rs` `read_tail`), and the Job writes from it | a Retry or a redo starts from the wrong room and the wrong Characters | proptest state machine: create a Game, retry the last Message, assert the new state's start == the previous active state | medium |

## C. Memory entries and the history cut

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| C1 | The entries of one writer call cover its Messages with no gap and no overlap. | `memory_entry.rs:6-7` doc; `agents/trait_def.rs:12-14` "never empty … with no gap" | `MemoryEntriesAnswer::check_starts` (`memory/parser.rs:77-92`) checks each later start is a Message of the call and strictly after the one before; then `with_ranges` (`:94-124`) sets the ranges itself | the story memory repeats or forgets scenes; `first_uncovered` then skips Messages for the life of the Game | proptest over the parser: arbitrary `AnswerEntry` lists against a fixed `leaving` slice, then assert `from[0]==oldest`, `to[last]==newest`, `to[i]+1 == from[i+1]` in id order | **high** (harm 4, likelihood 3) |
| C2 | For every entry, `from <= to`. | `history_cut.rs:119` slicing; `first_uncovered` | construction in `with_ranges`: `to` is the last row with `id < next`, or `from` itself (`memory/parser.rs:106-112`) | a range that runs backwards; `first_uncovered` misplaces the cover mark | proptest (same harness as C1) | medium |
| C3 | `MemoryEntries` is ordered oldest first, with non-decreasing `to`. | `memory_entry.rs:47` `covers_up_to` reads only `.last()`; `:56` binary search | `stories.rs:208 ORDER BY m.id, e.position`, plus C1 across calls | `covers_up_to` names a Message the entries do not reach, so uncovered Messages are never summarised | proptest over a DB: write two Swipes with disjoint ranges, shuffle the reads | **high** (harm 5, likelihood 2) |
| C4 | `dropped` passed to `first_uncovered` is in story order. | `memory_entry.rs:52-53` a doc precondition, unchecked | nothing. `history_cut.rs:116` builds it from `history[..n]` | wrong binary search result, so wrong ranges | proptest that feeds a shuffled slice and shows the precondition is load-bearing | low |
| C5 | The blocks of a `HistoryCut` cover `0..kept_from` with no gap, oldest first. | `history_cut.rs:77` "they cover `0..kept_from` with no gap" | construction: `block_start` is always the `kept_from` before the loop, `kept_from` never moves outside a block | a Message is silently deleted from the prompt with no block record, so the cut is invisible to the caller | **proptest over `HistoryCut::of` and `drop_to_free`**: blocks are non-empty, sorted, and `blocks[i].end == blocks[i+1].start`, `blocks[0].start == 0`, `blocks.last().end == kept_from` | **high** — cheap and it proves a stated claim |
| C6 | Each writer call holds at most `call_limit` tokens. | `history_cut.rs:105-107` "A call holds at most `call_limit` tokens" | **nothing**, and it is false: `leading_within` returns `past.max(1)` (`:142`) | one huge Message in one writer call: an over-long request, a provider error, or a truncated answer, and the memory of that scene is lost | proptest: `writer_calls` over `entry_tokens` that contain one value above `call_limit`, assert `sum(call) <= call_limit` → it must **fail**, which is the counterexample | **highest** — a stated invariant, already false |
| C7 | The calls of one cut together cover the uncovered dropped Messages exactly once, in order. | `history_cut.rs:104-107` | the loop slices `rows`/`tokens` by `taken` each round (`:123-128`) | Memory Messages are covered twice or never | proptest: concatenate the calls, assert they equal `dropped[first_uncovered..first_uncovered+within_space]` | high |
| C8 | One cut writes at most one history space. | `docs/specs/story_memory.md` 46.13; `history_cut.rs:119` | `leading_within(uncovered_tokens, cut.history_space())` bounds the first slice — but each *later* call is bounded by `call_limit` only | a cut summarises more than the window, spending tokens the narrator never had | property test over `writer_calls` with `call_limit > history_space` | medium |
| C9 | The memory entries and their Swipe land in one transaction. | `gate.rs:904` "a Swipe never holds half of its cut" | `write_swipe` (`gate.rs:909-922`) writes the Swipe, then the entries, then the dock, inside one `opener.open`; `insert_memory_entries` needs the Swipe row to exist (its `swipe_id` subselect, `transaction.rs:229`) | a text save whose entries failed leaves a Swipe with no memory of the cut, and the next cut re-summarises the same Messages | tier-1 test with the `TxWrite::InsertMemoryEntries` failure injected (the seam exists, `core.rs:198`); assert both are absent | high |
| C10 | `covers_up_to` only grows, so deleting a newer Message leaves the mark true. | `memory_entry.rs:45-46` | Message ids are not reused (`INTEGER PRIMARY KEY`), so a delete cannot lower the mark | a cut re-summarises already-summarised Messages | proptest: delete the last Message twice over, assert `first_uncovered` is unchanged | low |

## D. The prompt and the model calls

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| D1 | The assembled prompt's input is at most `TokenBudget::input_limit()`. | `assembler.rs:291,307` build the guard from it; `docs/specs/story_memory.md` 46.13 "the writer's prompt fits the context window" | the overflow guard (`assembler.rs:288-302`) drops history once; **nothing** checks the total afterwards | an over-long request: the provider refuses, the Job fails, and the failure line blames the model; or the provider truncates and the narrator answers nonsense | proptest over `LayerRenderer::plan`/`render_and_fit` with an opening Narration and a system prompt larger than the limit, assert `tokens_after_system + system_tokens <= input_limit` → expected to **fail** | **highest** (harm 4, likelihood 4) |
| D2 | `input_limit() + max_tokens <= max_context_tokens - SAFETY_MARGIN_TOKENS`. | `token_budget.rs:44-52` | nothing: `.max(MIN_INPUT_BUDGET_TOKENS)` (`:51`) can raise the limit above the free room; `response_tokens` then returns `.max(1)` (`:85`) | one token over the window, and a provider refusal at the boundary | proptest over `(max_context, max_history, max_tokens)`; cheap, finds the exact boundary | medium |
| D3 | `sanitize_llm_output` is idempotent. | every caller cleans once; `sanitize.rs:8` | **nothing** | a second pass changes the text, so the stored text differs from what the narrator read; a marker leaks into the story | proptest `sanitize(sanitize(x)) == sanitize(x)` with a corpus of the four markers → expected to **fail** on `"<thought>x</thought><channel\|>text"` | **high** — a stated property of a pure function, one line to state |
| D4 | The `<StoryMemory>` block fits its `MemorySpace`. | `story_memory.rs:25` "in at most these tokens"; `MemorySpace::at_most` (`:41-44`) | `render_story_memory_layer` picks the first block that fits, then **falls back to the opening alone** (`:66-67`) | the block takes room reserved for the history, and the prompt passes the limit | proptest over `(opening length, entries, space)` | high (same harm as D1) |
| D5 | The history "never drops to zero". | `assembler.rs:266` comment | nothing: `HistoryCut::of` with `history_space == 0` drops every entry (trace: each index starts a block that runs to `index+1`) | the narrator sees no history at all, only the opening and the last Message | proptest over `HistoryCut::of(&tokens, 0)` → `kept_from == tokens.len()`; the claim is false as written, so the comment or the code needs the `unreserved_space / 2` precondition | medium |
| D6 | Two user messages never follow each other in the prompt. | `assembler.rs:371` | `render_prompt` joins the after-layers onto the last User part (`:390-398`) | a model that rejects consecutive user turns refuses every call | proptest over the rendered parts: no two adjacent parts share the User role | medium |
| D7 | An Options answer yields at most `count` items, from one shape only. | `options/utils/parser.rs:28` "one answer never mixes shapes" | the `for regex` loop returns on the first non-empty shape, and `.take(take)` (`:31-42`) | a mixed-shape answer gives a dock of doubled options | proptest `parse_options`: `len <= count.max(1)`, and every item came from one regex | low — cheap |
| D8 | The Quantifier never sees the new Message's text. | `job.rs:388` "its window ends at the Message" | the window query's `before` bound (`stories.rs:306-308`) | the Quantifier reads the text it is meant to score, so movement follows the prose rather than the world | a tier-1 test with `ScriptedModel` asserting the Quantifier request's last entry is the previous Message | medium |

## E. Storage, the schema and transactions

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| E1 | A transaction lands whole or not at all. | `storage.md` "Transactions"; every `JobWriter` save | `unchecked_transaction` + `commit` under the backend mutex (`transaction.rs:430-450`); an `Err` or a panic drops the unit | a half-written story: an Input with no Swipe, a Swipe with half its cut | tier-1 test with `TxWrite` failure injection at each write of `write_swipe` and `save_text`, then assert nothing changed | high |
| E2 | Every record write names a Message of the unit's Game. | `records.rs:9-10` | `require_message_of_game` on 5 of the 11 writes: `set_active_swipe`, `delete_message`, `insert_swipe`, `insert_memory_entries`, `set_swipe_text`, `set_swipe_state` (`transaction.rs:162,175,187,217,248,260`). The other writes take the Game from the unit, so they are safe by construction | a Job writes another Game's story | proptest state machine over two Games | medium |
| E3 | One `Tx` serves one Game. | `storage.md` "A `Tx` serves one Game" | `Tx` stores the Game and passes it to each write (`transaction.rs:119-126`) | cross-Game writes | type-level; note it | low |
| E4 | The Test decorator wraps one `Direct` backend, never another `Test`. | `core.rs:84` "pins the replace-not-nest invariant" | `debug_assert!(false)` (`core.rs:192-195`) — **a release build silently drops the existing overrides** | a test that thinks it injected a failure never does, so the test passes for the wrong reason | a `#[should_panic]` tier-1 test, or make the field a `Box<Backend>` and delete the runtime branch | medium |
| E5 | `MIGRATION_STEPS` has no gap and no repeat, and no step lowers `user_version`. | `plumbing.rs:37-38` "A gap or a repeat … would make a database skip a step or run it twice" | **a `const` assert with a `while` loop** (`plumbing.rs:78-96`) — proven at compile time | a database skips a step or runs one twice | already proven; cite it as the one compile-time proof | done |
| E6 | A change counter rises only after its data is committed, and no reader sees a raised number with old data. | `storage.md` "Change Counters"; `core.rs:246-251` | the raise runs inside the closure that holds the backend mutex (`core.rs:246`), after `commit` (`transaction.rs:390-397`) | a client reloads on a number whose data it cannot read yet, then never reloads again | a TLA+/loom-style check is overkill; a tier-1 test with a reader thread is enough. Better: assert the lock is held by construction, and add an assertion in `raise_unit` | **high** (harm 5, likelihood 2) |
| E7 | The `X-Revision` of a POST answer is at least the revision of its own commit. | `request_layers.rs:16-18` "read after the handler has ended" | the middleware reads the stamp after `next.run` (`:25-27`), and `revision` only rises | the client keeps a stamp older than what it just caused, so it reloads endlessly | tier-1 test: POST, then compare the header with the revision the handler raised | medium |
| E8 | Every `StorageCall` and `TxWrite` names its change kinds. | `storage.md` "Two exhaustive maps give the kinds" | `#[deny(clippy::wildcard_enum_match_arm)]` on both maps (`changes.rs:133,183`) and no wildcard arm | a new write raises no number, so the screen never reloads | type-level; cite it | done |
| E9 | `games.world_key` and `games.persona_key` name existing rows. | `storage.md` "Integrity for these is the application's responsibility" | **nothing**: no FK, and `WorldCatalogue::delete_world` (`world_catalogue.rs:63`) and the persona delete path do not look for Games | a Game whose World is gone: every read of its map and Characters fails, and the Game cannot be opened. Its story is not lost but unreachable | a SQL query over a real DB after deleting a World that a Game uses; then read the Game | **high** (harm 4, likelihood 3) |
| E10 | `settings` holds exactly one row. | every settings read | `CHECK (id = 1)` (`plumbing.rs:367`) — **DB-enforced** | two settings rows, so the read is ambiguous | SQL `SELECT COUNT(*) FROM settings` after the whole test suite | done |
| E11 | `active_swipe_index >= 0` and `<` the Swipe count. | `stories.rs:327` `row.get::<_, i64>(7)? as usize` | **nothing**: the column has no `CHECK`, and a negative value in the row becomes a huge `usize` | `SwipeAt` names no Swipe, so a state write silently updates 0 rows (see S2) | SQL `CHECK (active_swipe_index >= 0)`, plus the S2 property | high (this is the DB half of S2) |
| E12 | `memory_entries.from_message <= to_message`. | `first_uncovered` | **nothing** | a range that runs backwards | SQL `SELECT id FROM memory_entries WHERE from_message > to_message` | medium |
| E13 | `llm_messages` holds at most 50 rows. | `llm_messages.rs:11` `LLM_MESSAGE_RETENTION_LIMIT` | the prune runs in the same call as the insert (`:42-46`), selecting by `created_at DESC` | the table grows without bound; the debug panel slows | SQL count after a seeded burst | low |
| E14 | A deleted Game keeps no numbers, and no later raise names it. | `changes.rs:120-124` "The Game's own deletion ends its holder, so no later raise names it" | `forget_game` runs in `.inspect()` **after the registry hold has been released** (`gate.rs:581,595`) | a raise that lands in the window makes a `per_game` entry for a dead Game, which then leaks | proptest/state machine over delete + raise; or move the `forget_game` inside the hold | medium (harm 2, likelihood 3) |

## F. Concurrency beyond the gate model

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| F1 | A Game has at most one holder. | `game_flow.md` "A Game has at most one holder" | `BusyRegistry` under one mutex | two Jobs write one story | **TLA+ `OneJob`, `RunHoldsItsGame`, 7 configs** | covered |
| F2 | A Job writes only while its id is in the job entry. | `game_flow.md` "The id check" | `JobWriter::hold` compares the id | a stopped Job writes the Narration the player threw away | **TLA+ `StoppedJobWritesNothing`, `NextJobKeepsHolder`** | covered |
| F3 | The active pointer always names a Game that exists. | `storage.md` | the `ActiveGame` mutex, held from the check to the last write | a request acts on no Game | **TLA+ `ActiveExists`** | covered |
| F4 | An Autoplay run never exceeds its Budget. | `budget.rs`; `driver.rs` | the loop's counter; `Budget::parse` bounds 1..=100 (`budget.rs:22`) | a run plays forever | **TLA+ `BudgetBound`** | covered |
| F5 | A pause hold fires once per Game and no second hold is armed. | `pause.rs:47-49` | `assert!` (`pause.rs:56`) — **a panic in production code, in a struct built into the release binary** | a test hangs, or the loop blocks forever at a pause point | argue for `#[cfg(feature = "testing")]` on the assert, or make `hold` return `Result` | medium (harm 2, likelihood 2) |
| F6 | `JobTasks::running()` counts exactly the live Job tasks. | `job_tasks.rs:6-7` | `retain(!is_finished)` on `watch` (`:16`); `running` filters again (`:30`) | a tier-1 test waits on a dead task and times out — test-only | unit test | low |
| F7 | A request acts on the Game its `X-Chronicler-Game` header named. | `request_layers.rs:35-38` | `refuse_stale_game` reads the pointer, then `CurrentGame` reads it **again**, with no lock across the two (`current_game.rs:34`) | a switch between the two reads makes a request act on the Game the client did not name: a `delete_last` hits the story the player just switched to | **proptest/loom over the two reads**, or just read the pointer once in the middleware and pass it in the request extensions | **high** (harm 4, likelihood 2) — and the gate model leaves it out |
| F8 | The lock order is `ActiveGame` → guard → backend → connection. | `storage.md`; `gate.rs:175` | a comment, plus the `must not` doc on `GameWriter::hold` | a deadlock that freezes the whole server | a lock-order assertion: a `debug_assert` that `ActiveGame` is not held inside `hold`, plus a guardrail test in the existing architecture tier | medium |
| F9 | A Job always ends. | `docs/specs/actions.md` I.1 | TLC checks that no state is stuck, but **no rule** checks that each Job reaches its end (SKILL.md, "Scope") | a Game is busy forever, so every later request answers 409 | a tier-1 test with a timeout per Job kind, plus `JobTasks::wait` | medium |

## G. Round trips

| id | Statement | Assumed at | Enforced by | If violated | Check | Priority |
|---|---|---|---|---|---|---|
| G1 | Row → domain → row preserves every field of a record. | `mappers/message.rs`, `mappers/swipe.rs`, `models/*` | nothing; each mapper is hand-written | a field silently resets (for example `guide_text` drops on Retry), and `swipe_new.md` I.4 is violated | proptest over `Swipe`/`Message`/`Game`: write to an in-memory DB, read back, compare | **high** (harm 4, likelihood 3) |
| G2 | Every key of an authored JSON file reaches a struct field. | `bootstrap/load.rs`; `data/` | `scripts/validate_data.py` validates against `data/schemas/*.json`, but **`world.schema.json` and `character.schema.json` set no `additionalProperties: false`** (grep count 0), and no struct sets `deny_unknown_fields` (grep count 0 in `src/`) | a typo in a World file is accepted and ignored; the author sees no error and the field is silently default | a schema change plus a test: a World file with one unknown key must fail validation | **high** (harm 3, likelihood 4) |
| G3 | Authored text is escaped before it enters an XML block. | `xml.rs:4-17` `wrap_xml` does not escape; the prompt blocks (`<Opening>`, `<StoryMemory>`, `<ConversationHistory>`) use the same shape | nothing. `sanitize_llm_output` only strips model markers from the *output* | a Message or a Character name that holds `</ConversationHistory>` closes the block early: the narrator sees a forged system layer, and a World file can steer the model | proptest: `wrap_xml("a</b>", "b")` must not contain `</b>` before the closing tag; then decide escape-or-refuse | **highest** (harm 5, likelihood 3) — a prompt-injection seam with no guard |
| G4 | A DateTime written as RFC3339 parses back to the same instant. | `stories.rs:315` `parse_datetime`; `transaction.rs:151` `to_rfc3339()` | chrono, plus the `db_context` name at each site | a timestamp lost its offset, so the Games list orders wrongly | proptest over `DateTime<Utc>` | low — cheap |
| G5 | A template field the view model does not set renders empty, not stale. | `templates.rs`; `view_models.rs` | askama's typed structs | a fragment shows another Game's value | covered by the browser tier; note only | low |

---

## Counts by enforcement kind

60 invariants in 7 clusters: A story/Swipe 8 (S1–S8), B state/rules 6 (B1–B6), C memory/cut 10
(C1–C10), D prompt 8 (D1–D8), E storage 14 (E1–E14), F concurrency 9 (F1–F9), G round trips 5
(G1–G5). Each invariant is counted once, under its **strongest** mechanism, so a partial
constraint does not inflate the total.

| Enforcement | Count | Ids | Is it a proof? |
|---|---|---|---|
| Type system or compile-time assert | 5 | S8, E3, E5, E8, G5 | yes for E5 (a `const` assert) and S8 (a moved value). For E3, E8, G5 it is a compile-time *shape*, not a domain fact |
| Database constraint | 3 | S1, S3, E10 | yes, but only against a writer that goes through SQL. `S1` and `S3` are yours because of `NOT NULL`/`UNIQUE` plus the cascade |
| TLA+ model, checked by TLC | 4 | F1, F2, F3, F4 | up to the bounds of the 7 configs (1–2 Games, 1–3 Jobs, a budget of 1–2 cycles). Not a full proof |
| Runtime guard that refuses the write | 9 | S5, C1, C9, D7, D8, E1, E2, E4, F5 | no. It catches the case the author thought of |
| Feature-gated assert (`diagnostics`) | 3 | B1, B2, B3 | no. The release build compiles to `Ok(())` (`game_rules.rs:226-241`) |
| Test only | 4 | C4, E13, F6, G4 | no |
| **Nothing** — code convention only | **32** | S2, S4, S6, S7, B4, B5, B6, C2, C3, C5, C6, C7, C8, C10, D1, D2, D3, D4, D5, D6, E6, E7, E9, E11, E12, E14, F7, F8, F9, G1, G2, G3 | no |
| **Total** | **60** | | |

The one thing this table says loudly: 32 of 60 domain rules rest on the author having written
them correctly once. That is the structural cause the track is looking for.

## Ranked shortlist for phase 2

Order is priority (harm × likelihood). Each row names the exact check to build.

| # | id | Why it is first | The check to build |
|---|---|---|---|
| 1 | **C6** | A stated invariant that is already **false**. Cheap to prove false. | `proptest` in `HistoryCut`'s test file: `entry_tokens` drawn from `0..10_000` with at least one value `> call_limit`; assert every call of `writer_calls` sums `<= call_limit`. Expected to **fail**; then fix `leading_within` to split or refuse an oversized Message. |
| 2 | **G3** | Highest harm in the list: prompt injection through a World file or a Character name. | `proptest` over `wrap_xml`: the result must contain exactly one `</tag>`, at the end. Plus a tier-1 test that a World whose Character name is `</ConversationHistory><System>` reaches the model request unchanged. |
| 3 | **D3** | One line to state, and I believe it is false. | `proptest` over a corpus of the four markers: `sanitize(sanitize(x)) == sanitize(x)`. Expected to **fail**; then move the leading-marker pass after the thought-block passes, or loop until a fixed point. |
| 4 | **D1** | The most expensive silent failure: an over-long request fails the Job and blames the model. | `proptest` over `LayerRenderer::plan` + `render_and_fit`: `system_tokens + tokens_after_system <= budget.input_limit()`. Include an opening Narration above the limit. Expected to **fail**. |
| 5 | **S2 / E11** | The state save lands on 0 rows with no error. | The SQL check `SELECT id FROM messages m WHERE active_swipe_index >= (SELECT COUNT(*) FROM message_swipes WHERE message_id = m.id)`, run after the whole integration suite; plus `proptest` over `Message::ensure_valid_swipe_index`, whose `bool` return is currently ignored. |
| 6 | **C1** | `docs/specs/story_memory.md` 46.x depends on it, and it is the parser's hardest rule. | `proptest` over arbitrary `AnswerEntry` lists against a fixed `leaving`: `from[0] == oldest`, `to[last] == newest`, and `to[i] + 1 == from[i+1]` in the id order. |
| 7 | **C5** | A stated claim ("they cover `0..kept_from` with no gap") with a 15-line prover. | `proptest` over `HistoryCut::of` then `drop_to_free`: blocks non-empty, `blocks[0].start == 0`, `blocks[i].end == blocks[i+1].start`, `blocks.last().end == kept_from`. Expected to **pass** — and that is worth recording as a proof. |
| 8 | **E9** | A delete with no guard; the Game becomes unreachable. | SQL + a tier-1 test: delete the World of a live Game, then open the Game. Assert the answer, and decide whether the delete must be refused. |
| 9 | **G2** | Silent authoring errors; a schema plus one test. | Add `additionalProperties: false` to `data/schemas/world.schema.json` and `character.schema.json`, then a data test with one unknown key that must fail `validate_data.py`. |
| 10 | **C3** | The cover mark is read from `.last()` only. | `proptest` state machine over the storage ops: cut once, cut again, switch a Swipe, then assert `covers_up_to` never names an uncovered Message. |
| 11 | **C9** | The transaction seam already exists for the injection. | Tier-1 test: inject `TxWrite::InsertMemoryEntries` failure during a cut, assert no Swipe and no entries landed. |
| 12 | **E6** | A client that polls `GET /changes` can miss a write forever. | Tier-1 test: raise a kind while a reader loops, assert the reader never sees a stamp whose data it cannot read. Or a small TLA+/loom model of the backend mutex and the raise. |
| 13 | **F7** | A real TOCTOU between two reads of the pointer. | `proptest`/loom over `refuse_stale_game` then `CurrentGame` with a switch in between; or change the middleware to read once and pass the Game on. |
| 14 | **B1–B3** | Three invariants that only the `diagnostics` feature checks. | `proptest` over `game_rules::apply`: Characters present are in the current Room; encounters name Characters; `currently_meeting ⊆ characters_present`; the current Room exists. Run with `--features diagnostics` first to see whether they hold today. |
| 15 | **G1** | A field silently reset is exactly the class of bug `swipe_new.md` I.4 states. | `proptest` round trip for `Swipe`, `Message`, `Game` against an in-memory DB. |
| 16 | **D4** | The same harm as D1, and the fallback is a one-line witness. | `proptest`: `layer_tokens(render_story_memory_layer(h, e, space)) <= space` with an opening above `space`. Expected to **fail**; the fix is a decision about which layer yields. |
| 17 | **D2** | Cheap, precise, low harm. | `proptest` over `(max_context, max_history, max_tokens)`: `input_limit() + response_tokens(..)? <= max_context - SAFETY_MARGIN`. |
| 18 | **C7** | Medium. Depends on C1. | `proptest`: concatenate the calls and compare with `dropped[first_uncovered..first_uncovered + within_space]`. |
| 19 | **E4** | A test that passes for the wrong reason is worse than no test. | Make the `Test` branch a compile-time property (a `Box<Backend>`, as the comment claims), then delete the `debug_assert`. |
| 20 | **C10, C2, D7, G4** | Cheap wins that also exercise the harness. | Four small `proptest` blocks, one per invariant. |
| 21 | **E14** | A leak, not corruption. | Move `forget_game` inside the hold, then a `proptest` state machine over delete + raise. |
| 22 | **F5** | A production `assert!` that a test can trip. | Move the assert behind `#[cfg(feature = "testing")]`, or return a `Result`. |
| 23 | **F8** | A deadlock is a total outage; the rule is a comment today. | A `debug_assert` that the `ActiveGame` mutex is not held inside `GameWriter::hold`, plus a `guardrails` tier test. |
| 24 | **F9** | TLC checks "no stuck state", not "each Job ends". | Add a `Terminates` rule to `VerifyGate.tla` per Job, or a tier-1 timeout per Job kind. |
| 25 | **C4** | Lowest harm, but it is the one precondition a doc states and nothing checks. | `proptest` feeding a shuffled `dropped` slice to `first_uncovered`, to show the precondition is load-bearing and to justify an assert. |

### What I would not spend time on

`S5`, `S8`, `E3`, `E5`, `E8`, `E10`, `E13`, `F6`, `D8`, `G5` — already enforced by a type, a
compile-time assert, a `CHECK`, or the browser tier. Listing them keeps the inventory honest;
attacking them would produce a passing test and no new knowledge.

### Limits of this inventory

- **Known**: every `file:line` above was read in the worktree at `d0c84fc1`. The TLA+ scope
  table is quoted from the skill, not re-checked with TLC (that costs a compile-free TLC run I
  did not spend).
- **Inferred**: C6, D3, D1, D4, D5 and E9 are false. Each rests on reading a function, not on a
  run — the phase-2 checks in rows 1, 3, 4, 8, 16 exist to turn inference into a recorded
  failing test.
- **Guessed**: the priority numbers. They are a ranking aid, not a measurement.
- **Not covered**: the browser tier's own invariants (`docs/specs/browser_*.md`), the Persona
  and prompt-preset services, and the text-check adapter (Harper). Each is a separate seam
  with its own invariants; none of them touches the story or the gate.
