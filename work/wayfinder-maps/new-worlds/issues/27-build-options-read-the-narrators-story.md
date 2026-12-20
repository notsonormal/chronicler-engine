# Build: Options read the narrator's story

Type: build (AFK)
Status: resolved
Blocked by: none

## Question

Make the Options call read the same story as the narrator, and keep only its own instructions and request. Today Options read a view of their own: the Character cards, every loaded entry, the last 4 history entries, and no story memory. The owner played The PK Girl with Options on, and two sets of Options ran ahead of the story. This ticket is the first of the demo (owner, 2026-12-20).

## Context

- **What the owner saw (known, 2026-12-20).** His database and the prompts are in `~/.local/share/chronicler-evidence/new-worlds/owner-play-2026-12-20/` (`chronicler_3000.db`, `options-20.md`, `options-23.md`, `story.md`).
  - Call 20, during the kidnapping in the ice cream parlor: "Rev the engine and ride west with Laurie toward Langston Bridge." The words come from the direction of the Objective `the_chase`, which became current one Narration before the kidnapping.
  - Call 23, one Narration later, still in the parlor: "Follow Laurie's lead and search the road past the grey office building", "Try the dingy bar by the roadside…", "Tell Laurie to stay by the bike while you scout the dark alleys alone." The words come from the lore entry "The ride to Langston Bridge", which loaded on that Narration. The Options prompt put it under the heading "Still active from earlier in the story:", the narrator's heading for an entry after a history cut. So the prompt told the model that the ride had already happened.
  - The narrator got the same direction and did not run ahead.
- **Decisions.** [Ticket 21](21-grilling-how-a-story-moves-on.md), decision 38: every call that reads the story gets what the narrator gets, unless a written reason removes a part. Decision 45: Options read the narrator's story, and [ticket 25](25-task-check-options-with-the-narrators-text.md) closes without a check. Decision 46: a plan that reads as the story is fixed in the shared part of the prompt, not in one call.
- **The owner's view (2026-12-20).** Give a call the information, and make clear what it may use, instead of hiding information from it.

## What already exists (known, `main` at `30231fd3`)

- **The Options prompt.** `OptionsPromptBuilder` in `src/application/agents/options/prompt.rs` writes the system prompt (the Options preset, else `FALLBACK_SYSTEM_PROMPT`, then `<GlobalRules>`) and the user prompt: `<CharacterCards>`, `<Persona>`, `<WorldLore>`, every loaded entry in one `<LoadedLore>` block, `<CurrentRoom>`, names-only `<CharactersPresent>`, `<RecentHistory>`, `<AuthorsNote>`, `<Objective>`, the `<Direction>` of a guided `/options`, the dramatic-irony line and `CLOSING_LINE`.
- **The wrong heading.** `render_world_knowledge_layers` in `src/application/prompting/builders/sections.rs:135-163` renders every loaded entry under `LOADED_LORE_POST_CUT_HEADER`. Its field `all_loaded_lore` has one production reader: the Options prompt (`options/prompt.rs:76`).
- **The 4 entries.** `options_step` in `src/application/pipeline/job.rs:968-1000` reads `window_before(None, AGENT_HISTORY_WINDOW)`, with `AGENT_HISTORY_WINDOW = 4` (`src/domain/model/agent.rs:91`). It passes a `HookInput` to `agent_runner.end_of_job`, which runs `OptionsGeneratorAgent` (`options/agent.rs`) and `generate_options` (`options/utils/orchestration.rs`).
- **A call with its own preset over the narrator's layers.** Impersonate and the Draft already do this. `Narrator::context` in `src/application/narration/narrator.rs:319-357` builds a `PromptContext` from `NarrationValues` (cards, Persona, history, story memory, card changes, loaded entries, the Author's Note, the Objective), and `PromptAssembler` (`src/application/prompting/assembler.rs`) places the lore where it loaded (`LOADED_LORE_ADDED_HEADER`) and after a cut (`LOADED_LORE_POST_CUT_HEADER`). Each kind takes its own preset through `Writing::preset_type`.
- **The cut and the story memory.** A narrator Step reserves its cut and writes the story memory of the Messages that leave the history (`reserve_cut_and_write_memory`, `job.rs:613`). After a Job, `write_ahead` (`job.rs:797`) writes ahead the memory of the next call's cut. Today the Options step runs before `write_ahead` (`run_tail_steps`, `job.rs:348-368`).
- **What stays as it is.** The reader `read_options` (`options/utils/parser.rs`) and its second try (`LlmCallRecorder::complete_and_read`), the option count of the preset, `CallKind::Options`, the dock record, and the Options Scenarios of `docs/specs/options.md` other than the prompt contents. The Quantifier keeps its 4 entries and `AgentRoomContext` (decision 34).

## The build

1. **Options use the narrator's prompt path.** Build the Options prompt through `PromptAssembler` from the same values as the next Narration: the cards, the Persona, the World lore, the lore placed where it loaded, the story memory, the history after the cut, the Author's Note and the `<Objective>` block. The system prompt is the Options preset, else the fallback, then `<GlobalRules>`, as today. Where the narrator gets `<PlayerInput>`, Options get their request: the `<Direction>` of a guided `/options`, and the closing request with the option count. Follow the Impersonate kind of `Narrator::context`. A new `Writing` or `Generation` kind is the expected shape, but the builder chooses it.
2. **The cut.** Options never start a story memory writer call. Their history never leaves out a Message that no story memory entry covers. The builder chooses how. Two ways are known: run the Options step after `write_ahead`, or give Options the cut of the narrator call that wrote the newest Narration. Say in the report which way, and what it changes for the timing of the Options in the dock.
3. **Remove the Options view.** Delete the parts that only Options used: `OptionsPromptBuilder`'s own layers, `WorldKnowledgeLayers::all_loaded_lore` and whatever else has no production caller left. `AgentRoomContext` stays for the Quantifier.
4. **The docs.** `docs/specs/options.md` (at least Scenarios 29, 30 and 31, which describe the prompt), the Options section of `docs/diataxis/reference/narrative/agent_system.md`, "Per-call card views" in `docs/diataxis/explanation/prompt_system_design.md`, and any table of `docs/diataxis/reference/narrative/prompt_system.md` that lists which call gets which layer.

## Checks

- **Tests.** The tests of `src/application/agents/options/prompt_tests.rs` move to the new path. New tests show:
  - an Options prompt holds the story memory and a history entry older than the last 4.
  - a lore entry that loaded at a Message sits after that Message under "Added to the story here:", as in the narrator's prompt, and no entry is under "Still active from earlier in the story:" unless a cut left out the Message where it loaded.
  - the Options prompt and the next narrator prompt hold the same history and the same story memory.
  - no Options call starts a story memory writer call.
- `python build.py --no-browser` passes, then `python build.py browser`, because the dock is a browser surface.
- **The outside check, on the owner's case.** Start a probe server on its own port and a new database, never the dashboard's. Play The PK Girl from the mall with Options on, with Actions that reach the kidnapping. `scripts/trial_setups/pk_girl_objectives.json` with `scripts/trial.py run` is one way, with a copy of the setup that sets `options_always_on` to true and another `out` folder. About 10 Cycles cost under $0.05 (inferred from ticket 23's 8 calls at $0.006). Show three things from the stored calls:
  1. the Options request of the Narration after the kidnapping holds the same story memory and history as the next narrator request.
  2. the entry "The ride to Langston Bridge" is not under "Still active from earlier in the story:".
  3. each set of Options, quoted next to the Narration before it. Say for each set whether an Option takes for granted something that the story has not shown. This is evidence, not a pass rule: [ticket 31](31-task-the-demo-check.md) judges the Options.

## Not in scope

- The wording of the `<Objective>` block ([ticket 28](28-build-the-objective-block-says-that-it-is-a-plan.md)).
- The Quantifier's view, and the Objective call of the design.
- Who the Persona knows at the start ([ticket 29](29-task-jake-knows-no-one-at-the-mall.md), issue 108).
- The Options presets' wording, apart from text that names a block that no longer exists.
- Where an Objective's own lore entries sit (point 10 of [the design](../assets/how-a-story-moves-on-design.md), still open).

## Failure modes

- **A cut with no memory entry.** If Options read a cut that the story memory does not cover yet, the model sees a gap in the story. Step 2 rules this out, and a test proves it.
- **A slower dock.** The Options prompt grows from about 1,000 tokens to about 14,000 (inferred from the median narrator prompt of the stored calls). Options calls share their prefix with the Options call before them, so most of it is cached (inferred, not measured). The report gives the prompt tokens, the cached tokens and the time of the Options calls in the outside check.
- **A late Options run.** Scenarios 25 and 26 of `docs/specs/options.md` drop Options that arrive after a newer Narration. They keep passing.

## Answer

Options now build their prompt through `PromptAssembler` from the same story values as the next Narration (`NarrationLoad`), keeping `AgentRunner::end_of_job`, `OptionsGeneratorAgent`, `Role::Options`, `CallKind::Options`, `read_options`, and the second try through `LlmCallRecorder::complete_and_read`.

### Key choices

- **Shared prompt path.** Added `OptionsBlock<'a>` (`direction`, `option_count`) to `PromptContext` and `OptionsHookInput<'a>` to `src/domain/model/agent.rs`. `EndOfJobAgent::run` and `AgentRunner::end_of_job` take `(&OptionsHookInput, &PromptPreset, &CallSettings)`. Options presets with no text fall back to the built-in Options system instructions (`PromptPreset::has_text`), `<WritingStyle>` and `<OutputFormat>` move to the post-history splice after `<Objective>`, and the closing request keeps no count while `{{option_count}}` renders across preset and `<GlobalRules>` text. `options_step` loads via `load_narration`, so Options also share the card-change hold-back gate.
- **Step 2 (cut and dock timing).** Chose **Way B**: `options_step` stays before `write_ahead` in `run_tail_steps`, starts no story memory writer call, and caps its cut with `PromptAssembler::reserve_cut_within(..., input.memory_entries.first_uncovered(input.history))` backed by `HistoryCut::clamp_kept_from`. Dock timing stays unchanged on cut turns, no uncovered Message can leave the prompt even after a failed `write_ahead` or a smaller Options Connection window, and `VerifyGate.tla` keeps its modelled order (`Job::options_step` hash recorded after confirming only prompt-data reads changed). Tradeoff: on the single boundary turn where the newest Narration pushes history past `history_space` before `write_ahead` runs, Options keep the previous cut while the next Narration uses the newly written cut.
- **Removed Options-only code.** Deleted `src/application/agents/options/prompt.rs`, `src/application/agents/options/types.rs`, and `src/application/agents/options/prompt_tests.rs`; removed `WorldKnowledgeLayers::all_loaded_lore`, the unused `loaded_entries` parameter of `render_world_knowledge_layers`, `HookInput::direction`, and the four Options-only fields of `AgentSettings`; made `AgentRoomContext::render_current_room` and `render_recent_history` private while keeping `AgentRoomContext` for the Quantifier.
- **Tests and docs.** Moved and expanded the Options prompt tests in `src/application/agents/options/utils/orchestration_tests.rs`, added `clamp_kept_from` coverage in `history_cut_tests.rs`, added `options_job_reads_story_memory_and_older_history_without_calling_memory_writer` in `job_tests.rs`, updated `tests/http/options.rs` (Scenario 30 of `docs/specs/options.md`) and `tests/http/games_authors_note.rs`, and updated the prompt, agent, narration, storage, and spec docs.

### Outside check evidence

Run against probe server port `3061` with fresh `db/chronicler_3061.db` using `scripts/trial.py run` (`the_pk_girl`, `jake_calloway`, `an_evening_at_the_mall`, `options_always_on: true`, 10 Cycles, `opencode-go-deepseek-v4.1-flash`, empty Options slot). Evidence: `~/.local/share/chronicler-evidence/new-worlds/ticket-27-check/trial-1/` (34 calls, 173,088 tokens, `$0.01356` list cost; no history cut occurred at `max_history_tokens = 16000`).

- **Options calls (tokens, cache, elapsed from preceding call's `created_at`):**
  - Call 5: 4,021 prompt, 0 cached (0.0%), 83 out (29 reason), `$0.00065`, 2.51s
  - Call 8: 4,285 prompt, 3,328 cached (77.7%), 76 out (18 reason), `$0.00020`, 2.63s
  - Call 11: 4,462 prompt, 3,584 cached (80.3%), 98 out (28 reason), `$0.00020`, 5.91s
  - Call 14: 4,667 prompt, 3,840 cached (82.3%), 197 out (137 reason), `$0.00025`, 4.55s
  - Call 17: 4,833 prompt, 3,968 cached (82.1%), 101 out (40 reason), `$0.00020`, 2.84s
  - Call 22: 5,696 prompt, 4,224 cached (74.2%), 162 out (93 reason), `$0.00033`, 3.69s
  - Call 25: 6,625 prompt, 4,608 cached (69.6%), 113 out (41 reason), `$0.00038`, 2.94s
  - Call 28: 7,076 prompt, 5,248 cached (74.2%), 106 out (43 reason), `$0.00035`, 3.13s
  - Call 31: 7,227 prompt, 6,144 cached (85.0%), 89 out (27 reason), `$0.00023`, 2.99s
  - Call 34: 7,388 prompt, 6,656 cached (90.1%), 396 out (337 reason), `$0.00037`, 7.68s
- **1. Story memory and history match next narrator request.** All 9 pairs (5→6, 8→9, 11→12, 14→15, 17→18, 22→23, 25→26, 28→29, 31→32) had `story_memory_equal=True (both_none=True)`. After stripping moving `<ConversationHistory>` / `<LatestMessage>` wrapper tags, 5→6, 8→9, 11→12, 14→15, 17→18, 22→23 (after kidnapping event call 20), 28→29, and 31→32 are exact prefixes with the narrator appending only the next player Input. For 25→26 (after Narration 23), messages `[1..=15]` are byte-for-byte identical, `[16]` and `[17]` differ only in wrapper tags, and `[18]` opens with the identical `<LoadedLore>` block (`The bar by Langston Bridge`) before call 26 appends the new Input.
- **2. `"The ride to Langston Bridge"` not under `"Still active from earlier in the story:"`.** `"Still active from earlier in the story:"` appeared in 0 calls. `"The ride to Langston Bridge"` did not load in this run; `"The bar by Langston Bridge"` loaded on Narration 23 and sat under `"Added to the story here:"` in Options calls 25, 28, 31, and 34 and Narration 26.
- **3. Unshown assumptions across the 10 Options sets (judged in [ticket 31](31-task-the-demo-check.md)).**
  - Calls 8, 11, 28, 31: none spotted.
  - Call 5 (mall entrance): minor — woman in blue already rose from the bench and turned away.
  - Call 14 (parlor): `"sister"` not yet stated in story prose (from cards).
  - Call 17 (parlor): `"Rittersburg"` not yet stated in story prose (from world lore).
  - Call 22 (after kidnapping event 20): `"the bar by the bridge"` not yet mentioned in story prose (from `<Objective>`).
  - Call 25 (arriving outside the bar): `"R.O.S.A."` (from `<GlobalRules>`) and `"the grey building"` / `"its dark alleys"` (from `<GameState>` / `<LoadedLore>` / `<Objective>`) not yet in story prose.
  - Call 34 (in the bar): minor — `"side alleys"` not yet in story prose (from `<GameState>`).
