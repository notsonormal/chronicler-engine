//! [DOC: docs/diataxis/reference/game_flow.md]

use std::cmp::Reverse;
use std::sync::Arc;

use tracing::instrument;

use crate::adapters::driven::storage::worlds::WorldBundle;
use crate::adapters::driven::storage::stories::STORY_LIMIT;
use crate::adapters::driven::storage::Storage;
use crate::application::prompt_preset_service::PromptPresetService;
use crate::application::agents::objective_check::askable_objectives;
use crate::application::agents::runner::AgentRunner;
use crate::application::agents::trait_def::BeforeNarrationAgent;
use crate::application::generation::gate::{
    AcceptedJob, GameWriter, JobFailure, JobWriter, NarratedText, OptionsResult, NotAccepted,
    SavedText,
};
use crate::application::autoplay::pause::AutoplayPause;
use crate::application::generation::job_tasks::JobTasks;
use crate::application::narration::narrator::{
    NarrationLoad, NarrationValues, Narrated, Narrator, Writing,
};
use crate::application::prompting::{ReservedCut, RewriteBlock};
use crate::application::prompting::token_budget::{TokenBudget, MEMORY_WRITER_CALL_TOKENS};
use crate::domain::model::agent::{
    AgentSettings, Cast, HookInput, Kind, ObjectiveCheckHookInput, OptionsHookInput,
    StoryMemoryHookInput, AGENT_HISTORY_WINDOW,
};
use crate::domain::model::card_change::{CardChange, CardChanges, MemoryWrite};
use crate::domain::model::character::{CharacterCard, PersonaCard};
use crate::domain::model::game::{GameId, GameSettings, PresetSelection};
use crate::domain::model::generation_parameters::CallSettings;
use crate::domain::model::generation::{
    DraftOrder, Generation, GenerationOrder, JobPlan, JobRequest, NextCall, OptionsRun,
    PendingInput, PendingRow, Place, StoryPlan,
};
use crate::domain::model::history_cut::LeavingMessages;
use crate::domain::model::lorebook::{LoreCharacter, LoreScanner, Lorebook};
use crate::domain::model::message::SwipeAt;
use crate::domain::model::prompt_preset::{PresetType, PromptPreset};
use crate::domain::model::quantifier::QuantifierResult;
use crate::domain::model::rewrite::UsedDraft;
use crate::domain::model::settings::AppSettings;
use crate::domain::model::state::generation_status::{
    GenerationFailure, GenerationFailureKind, Record, Step,
};
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::memory_entry::{MemoryEntries, MemoryEntry};
use crate::domain::model::objective::ObjectiveCheckResult;
use crate::domain::model::tail::Tail;
use crate::domain::model::utils::game_rules;
use crate::domain::model::world::WorldCard;
use crate::error::EngineError;

#[derive(Clone)]
pub struct JobDeps {
    pub narrator: Arc<Narrator>,
    pub agent_runner: Arc<AgentRunner>,
    /// Story memory always runs; no setting disables it.
    pub story_memory_writer: Arc<dyn BeforeNarrationAgent>,
    pub storage: Arc<Storage>,
    pub tasks: Arc<JobTasks>,
    pub pause: Arc<AutoplayPause>,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum JobEnd {
    /// Every part ran, and the Job wrote no failure line.
    Done,
    /// A part failed; the Job tried to write its failure line.
    Failed,
    /// A stop, a reset or a delete ended the Job: its writes landed nowhere.
    EntryMoved,
}

/// Sized and sent from one read of the Connection so a concurrent settings edit cannot split them.
struct CallPlan {
    settings: CallSettings,
    budget: TokenBudget,
}

/// Loaded when its Step starts: the story memory Step and the narrator Step each load their
/// own, so neither holds a copy that the other left behind.
struct NarrationStepLoad<'a> {
    writing: Writing<'a>,
    settings: &'a AppSettings,
    preset: &'a PromptPreset,
    call: &'a CallPlan,
    planned: NarrationValues<'a>,
    saved_messages: usize,
    tail_last_id: u64,
    land: EntriesLand,
    pending: Option<PendingInput>,
}

struct WrittenMemory {
    cut: ReservedCut,
    unsaved: MemoryWrite,
}

struct WriterCutInput<'a> {
    world: &'a WorldCard,
    previous_entry: Option<&'a MemoryEntry>,
    card_changes: &'a CardChanges,
    characters: &'a [CharacterCard],
    persona: &'a PersonaCard,
    land: EntriesLand,
}

#[derive(Clone, Copy)]
enum EntriesLand {
    /// In the transaction of the text that the narrate step goes on to save.
    WithTheText,
    /// At once, in a Swipe the Job saved, after the entries it holds.
    InSavedSwipe(SwipeAt),
    /// At once, in the active Swipe of the Message that a Draft rewrites: a Draft saves
    /// no Swipe, and the entries cover only Messages before that one.
    InRewrittenSwipe(SwipeAt),
}

impl EntriesLand {
    fn step(&self) -> Step {
        match self {
            Self::WithTheText | Self::InRewrittenSwipe(_) => Step::WritingStoryMemory,
            Self::InSavedSwipe(_) => Step::WritingAhead,
        }
    }

    fn saves_at_once(&self) -> Option<SwipeAt> {
        match self {
            Self::WithTheText => None,
            Self::InSavedSwipe(at) | Self::InRewrittenSwipe(at) => Some(*at),
        }
    }
}

enum TextSource {
    /// The narrator writes it. The request's Input, if any, saves with its Narration.
    Narrator { input: Option<PendingRow> },
    /// The player uses this Draft as the text.
    UsedDraft(UsedDraft),
}

/// Where a Job panicked, for the log line.
#[derive(Clone, Copy)]
enum PanicSite {
    /// In the Steps that save the texts, or in a Draft Job.
    Steps,
    /// In the tail steps. `text_saved` tells whether the Job had saved a text before.
    Tail { text_saved: bool },
}

impl PanicSite {
    fn log_line(self) -> &'static str {
        match self {
            Self::Steps => "job panicked",
            Self::Tail { text_saved: true } => "post-narration job work panicked",
            Self::Tail { text_saved: false } => "job tail panicked before it saved a text",
        }
    }
}

#[derive(Default)]
struct SavedTexts {
    narration: bool,
    last: Option<SwipeAt>,
}

#[derive(Clone, Copy)]
enum CutFloor {
    /// No history cut ran (`kept_from == 0`), so even Scenario openings at `0` stay active.
    NoCut,
    /// Kept history starts at this stored Message id (or after `load.tail.last.id` for a kept Input).
    Message(i64),
    /// Even the newest history (including any pending Input) was cut; only the saved Message stays.
    CurrentMessage,
}

impl CutFloor {
    fn from_step(kept_from: usize, inputs: &NarrationStepLoad) -> Self {
        let first_kept_id = inputs.planned.history[..inputs.saved_messages]
            .get(kept_from)
            .map(|row| row.id);
        Self::from_cut(
            kept_from,
            first_kept_id,
            inputs.saved_messages,
            inputs.tail_last_id,
            inputs.pending.is_some(),
        )
    }

    fn from_cut(
        kept_from: usize,
        first_kept_id: Option<u64>,
        history_len: usize,
        tail_last_id: u64,
        has_pending_input: bool,
    ) -> Self {
        if kept_from == 0 {
            return Self::NoCut;
        }
        if let Some(id) = first_kept_id {
            return Self::Message(id as i64);
        }
        if has_pending_input && kept_from == history_len {
            return Self::Message((tail_last_id + 1) as i64);
        }
        Self::CurrentMessage
    }

    fn resolve(self, current_message: u64) -> i64 {
        match self {
            Self::NoCut => 0,
            Self::Message(id) => id,
            Self::CurrentMessage => current_message as i64,
        }
    }
}

pub struct Job {
    writer: JobWriter,
    /// The settings of the Game as the accept read them: a Save of the Game settings during
    /// the Job changes nothing in it. The plan's `OptionsRun` holds the Options toggle.
    game_settings: GameSettings,
    narrator: Arc<Narrator>,
    agent_runner: Arc<AgentRunner>,
    story_memory_writer: Arc<dyn BeforeNarrationAgent>,
    presets: PromptPresetService,
    storage: Arc<Storage>,
}

impl Job {
    #[instrument(
        skip(writer, deps, request),
        fields(
            game = %game,
            job = tracing::field::Empty,
            kind = tracing::field::Empty,
            step = tracing::field::Empty
        )
    )]
    pub fn start(
        writer: &GameWriter,
        deps: JobDeps,
        game: GameId,
        request: JobRequest,
    ) -> Result<(), NotAccepted> {
        let AcceptedJob {
            writer: job_writer,
            plan,
            settings,
        } = writer.accept(game, request)?;
        Self::record_on_span(&job_writer, &plan);
        let span = tracing::Span::current();
        let job = Self::new(job_writer, settings, &deps);
        let handle = tokio::task::spawn_blocking(move || {
            let _entered = span.enter();
            job.run(plan);
        });
        deps.tasks.watch(handle);
        Ok(())
    }

    #[instrument(
        skip(accepted, deps),
        fields(
            game = %accepted.writer.game(),
            job = tracing::field::Empty,
            kind = tracing::field::Empty,
            step = tracing::field::Empty
        )
    )]
    pub fn run_accepted(accepted: AcceptedJob, deps: &JobDeps) -> JobEnd {
        Self::record_on_span(&accepted.writer, &accepted.plan);
        let job = Self::new(accepted.writer, accepted.settings, deps);
        job.run(accepted.plan)
    }

    fn new(writer: JobWriter, game_settings: GameSettings, deps: &JobDeps) -> Self {
        Self {
            writer,
            game_settings,
            narrator: Arc::clone(&deps.narrator),
            agent_runner: Arc::clone(&deps.agent_runner),
            story_memory_writer: Arc::clone(&deps.story_memory_writer),
            presets: PromptPresetService::new(Arc::clone(&deps.storage)),
            storage: Arc::clone(&deps.storage),
        }
    }

    fn record_on_span(writer: &JobWriter, plan: &JobPlan) {
        let span = tracing::Span::current();
        span.record("job", writer.job_id());
        span.record("kind", tracing::field::debug(plan.first_kind()));
        span.record("step", tracing::field::debug(plan.first_step()));
    }

    /// Each step commits its own transaction; later step failures leave earlier commits in place.
    fn run(&self, plan: JobPlan) -> JobEnd {
        match std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| match plan {
            JobPlan::Story(plan) => self.run_story(plan),
            JobPlan::Draft(order) => {
                let failure = self
                    .write_draft(&order)
                    .err()
                    .map(|error| error.of_generation(Kind::Draft));
                self.end(failure)
            }
        })) {
            Ok(end) => end,
            Err(payload) => self.end(Some(self.panicked(PanicSite::Steps, &*payload))),
        }
    }

    /// The text that the Job saved before the panic stays: the line is the only effect.
    fn panicked(&self, site: PanicSite, payload: &(dyn std::any::Any + Send)) -> JobFailure {
        let message = Self::panic_message(payload);
        tracing::error!(
            job = self.writer.job_id(),
            game = %self.writer.game(),
            "{}: {message}",
            site.log_line()
        );
        JobFailure::Line(GenerationFailure::new(
            GenerationFailureKind::Other,
            message,
        ))
    }

    fn run_story(&self, plan: StoryPlan) -> JobEnd {
        let StoryPlan {
            mut input,
            mut draft,
            first,
            options,
        } = plan;
        let mut saved = SavedTexts::default();
        let mut failure = None;
        let mut next = first;
        while let Some(order) = next.take() {
            let source = match draft.take() {
                Some(used) => TextSource::UsedDraft(used),
                None => TextSource::Narrator {
                    input: input.take(),
                },
            };
            match self.generate(&order, source, &mut saved) {
                Ok(event) => next = event,
                Err(error) => failure = Some(error.of_generation(order.kind())),
            }
        }
        let entry_moved = matches!(failure, Some(JobFailure::EntryMoved));
        let runs_options = options.follows(saved.narration, entry_moved);
        let runs_write_ahead = failure.is_none() && saved.last.is_some();
        if failure.is_none() && saved.narration && (runs_options || runs_write_ahead) {
            if let Err(JobFailure::EntryMoved) = self.writer.release_send() {
                failure = Some(JobFailure::EntryMoved);
            }
        }
        if let Err(payload) = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            self.run_tail_steps(&options, &saved, &mut failure);
        })) {
            let site = PanicSite::Tail {
                text_saved: saved.last.is_some(),
            };
            let panicked = self.panicked(site, &*payload);
            failure.get_or_insert(panicked);
        }
        self.end(failure)
    }

    fn run_tail_steps(
        &self,
        options: &OptionsRun,
        saved: &SavedTexts,
        failure: &mut Option<JobFailure>,
    ) {
        let entry_moved = matches!(failure, Some(JobFailure::EntryMoved));
        if options.follows(saved.narration, entry_moved) {
            if let Err(error) = self.options_step(options) {
                match failure {
                    None => *failure = Some(error),
                    Some(_) => tracing::warn!(
                        "job {}: the Options run after a failed step ended: {error:?}",
                        self.writer.job_id()
                    ),
                }
            }
        }
        if let (None, Some(at)) = (&*failure, saved.last) {
            *failure = self.write_ahead(at).err();
        }
    }

    /// A used Draft is the text already, so its steps before the save run under the step of
    /// the Quantifier that follows them.
    fn generate(
        &self,
        order: &GenerationOrder,
        source: TextSource,
        saved_texts: &mut SavedTexts,
    ) -> Result<Option<GenerationOrder>, JobFailure> {
        let kind = order.kind();
        let step = match source {
            TextSource::UsedDraft(_) => Step::Quantifying,
            TextSource::Narrator { .. } => kind.step(),
        };

        if let TextSource::Narrator { input } = &source {
            self.writer.start_generation(kind, input.as_ref())?;
        }
        self.run_step(step.clone(), Some(kind), || self.room_check(order))?;

        let (saved, text, cut_floor) = match source {
            TextSource::Narrator { input } => {
                let memory = self.write_story_memory(order, input.as_ref())?;
                let (narrated, cut_floor) = self.run_step(step.clone(), Some(kind), || {
                    self.narrate(order, input.as_ref(), memory)
                })?;
                let text = narrated.text.clone();
                let saved = self.run_step(step, Some(kind), || self.save_text(order, narrated))?;
                (saved, text, Some(cut_floor))
            }
            TextSource::UsedDraft(draft) => {
                let saved =
                    self.run_step(step, Some(kind), || self.save_used_draft(order, &draft))?;
                (saved, draft.text, None)
            }
        };
        let at = saved.at();
        saved_texts.narration |= kind.saves_a_narration();
        saved_texts.last = Some(at);

        if !order.is_analysed() {
            return Ok(None);
        }
        let (quantified, objective_checked) = self.analyse(order, at, &text)?;
        self.run_step(Step::Quantifying, Some(kind), || {
            self.update_state(order, saved, &quantified, &objective_checked, cut_floor)
        })
    }

    #[instrument(
        skip(self, run),
        fields(game = %self.writer.game(), job = self.writer.job_id(), kind = ?kind, step = ?step)
    )]
    fn run_step<T>(
        &self,
        step: Step,
        kind: Option<Kind>,
        run: impl FnOnce() -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        self.writer.step(step)?;
        run()
    }

    fn room_check(&self, order: &GenerationOrder) -> Result<(), JobFailure> {
        let bundle = self.world_bundle()?;
        let start = self.start_state(order)?;
        start
            .room(&bundle.map)
            .map(|_| ())
            .ok_or_else(|| Self::invalid_room(&start.movement.current_room_id))
    }

    fn lore_scanner<'a>(
        lorebook: &Lorebook,
        characters: impl Iterator<Item = &'a CharacterCard>,
    ) -> LoreScanner {
        LoreScanner::new(
            lorebook.clone(),
            characters
                .map(|c| LoreCharacter {
                    id: c.id.clone(),
                    name: c.sheet.name.clone(),
                })
                .collect(),
        )
    }

    fn cut_floor_for(&self, order: &GenerationOrder) -> Result<CutFloor, JobFailure> {
        self.with_generation_load(order, None, |inputs| {
            let reserved = self.narrator.reserve_cut(
                inputs.writing,
                &inputs.planned,
                inputs.preset,
                inputs.call.budget,
            );
            Ok(CutFloor::from_step(reserved.cut().kept_from(), &inputs))
        })
    }

    /// Each writer call is a Step of its own, so a generation with nothing to write never
    /// shows the story memory line.
    fn write_story_memory(
        &self,
        order: &GenerationOrder,
        input: Option<&PendingRow>,
    ) -> Result<WrittenMemory, JobFailure> {
        self.with_generation_load(order, input, |inputs| {
            self.reserve_cut_and_write_memory(&inputs)
        })
    }

    fn narrate(
        &self,
        order: &GenerationOrder,
        input: Option<&PendingRow>,
        memory: WrittenMemory,
    ) -> Result<(NarratedText, CutFloor), JobFailure> {
        self.with_generation_load(order, input, |inputs| {
            let narrated = self.call_narrator(&inputs, &memory)?;
            let cut_floor = CutFloor::from_step(memory.cut.cut().kept_from(), &inputs);
            let scanner = Self::lore_scanner(
                &inputs.planned.world.lorebook,
                inputs.planned.characters.all_characters.iter(),
            );
            Ok((
                NarratedText {
                    text: narrated.text,
                    memory_entries: memory.unsaved.entries,
                    card_changes: memory.unsaved.card_changes,
                    input: inputs.pending,
                    scanner,
                },
                cut_floor,
            ))
        })
    }

    fn with_generation_load<T>(
        &self,
        order: &GenerationOrder,
        input: Option<&PendingRow>,
        run: impl FnOnce(NarrationStepLoad) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let settings = Self::read(Record::Settings, self.storage.get_settings())?;
        let writing = Writing::Generation(&order.generation);
        let (preset, call) = self.preset_and_plan(
            &settings,
            &self.game_settings.presets,
            writing.preset_type(),
        )?;
        let load = self.load_narration(order, &self.game_settings)?;
        let pending = match input {
            Some(row) => Some(PendingInput::new(row, &self.start_state(order)?)),
            None => None,
        };
        let pending_row = pending
            .as_ref()
            .map(|input| input.story_row(load.tail.last.id + 1));
        let history = load.history_with_input(pending_row.as_ref());
        let planned = NarrationValues {
            history: &history,
            ..load.values(input.map(|row| row.text.as_str()))
        };
        run(NarrationStepLoad {
            writing,
            settings: &settings,
            preset: &preset,
            call: &call,
            planned,
            saved_messages: load.history.len(),
            tail_last_id: load.tail.last.id,
            land: EntriesLand::WithTheText,
            pending,
        })
    }

    fn write_draft(&self, order: &DraftOrder) -> Result<(), JobFailure> {
        let step = Kind::Draft.step();
        self.run_step(step.clone(), Some(Kind::Draft), || {
            self.room_check(&order.order)
        })?;
        let memory =
            self.with_draft_load(order, |inputs| self.reserve_cut_and_write_memory(&inputs))?;
        let text = self.run_step(step.clone(), Some(Kind::Draft), || {
            self.narrate_draft(order, memory)
        })?;
        self.run_step(step, Some(Kind::Draft), || {
            self.writer.save_draft(order.message, &text)
        })
    }

    fn narrate_draft(
        &self,
        order: &DraftOrder,
        memory: WrittenMemory,
    ) -> Result<String, JobFailure> {
        self.with_draft_load(order, |inputs| {
            Ok(self.call_narrator(&inputs, &memory)?.text)
        })
    }

    fn with_draft_load<T>(
        &self,
        order: &DraftOrder,
        run: impl FnOnce(NarrationStepLoad) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let settings = Self::read(Record::Settings, self.storage.get_settings())?;
        let mut load = self.load_narration(&order.order, &self.game_settings)?;
        let rewritten = load.tail.current_at();
        let held = self.memory_entries_of_swipe(rewritten, load.tail.last.id)?;
        load.memory_entries = load.memory_entries.with_written(&held);
        let held_changes = self.card_changes_of_swipe(rewritten, load.tail.last.id)?;
        load.card_changes = load.card_changes.with_written(&held_changes);
        let chat = Self::present(
            Record::Message,
            self.storage
                .rewrite()
                .chat(self.writer.game(), order.message),
        )?;
        let chat_so_far = chat.so_far();
        let writing = Writing::Draft(RewriteBlock {
            of: order.of,
            current_text: load.tail.last.text(),
            chat: &chat_so_far,
        });
        let (preset, call) = self.preset_and_plan(
            &settings,
            &self.game_settings.presets,
            writing.preset_type(),
        )?;
        run(NarrationStepLoad {
            writing,
            settings: &settings,
            preset: &preset,
            call: &call,
            planned: load.values(None),
            saved_messages: load.history.len(),
            tail_last_id: load.tail.last.id,
            land: EntriesLand::InRewrittenSwipe(rewritten),
            pending: None,
        })
    }

    /// Reserve the cut before the writer runs, so the entries that it adds do not shift the
    /// cut that the narrator reads.
    fn reserve_cut_and_write_memory(
        &self,
        inputs: &NarrationStepLoad,
    ) -> Result<WrittenMemory, JobFailure> {
        let planned = &inputs.planned;
        let reserved =
            self.narrator
                .reserve_cut(inputs.writing, planned, inputs.preset, inputs.call.budget);
        let saved = inputs.saved_messages.min(reserved.entry_tokens().len());
        let leaving_calls = LeavingMessages::writer_calls(
            &planned.history[..saved],
            &reserved.entry_tokens()[..saved],
            reserved.cut(),
            planned.memory_entries,
            MEMORY_WRITER_CALL_TOKENS,
        );
        let first_kept = planned
            .history
            .get(reserved.cut().kept_from())
            .map(|row| row.id);
        let initial_changes = planned.card_changes.shown_before(first_kept);
        let cut_input = WriterCutInput {
            world: planned.world,
            previous_entry: planned.memory_entries.last(),
            card_changes: &initial_changes,
            characters: planned.characters.all_characters,
            persona: planned.persona,
            land: inputs.land,
        };
        let written = self.write_entries(inputs.settings, &leaving_calls, &cut_input)?;
        let unsaved = match inputs.land.saves_at_once() {
            None => written,
            Some(_) => MemoryWrite::default(),
        };
        Ok(WrittenMemory {
            cut: reserved,
            unsaved,
        })
    }

    fn call_narrator(
        &self,
        inputs: &NarrationStepLoad,
        memory: &WrittenMemory,
    ) -> Result<Narrated, JobFailure> {
        let shown = inputs
            .planned
            .memory_entries
            .with_written(&memory.unsaved.entries);
        let shown_changes = inputs
            .planned
            .card_changes
            .with_written(&memory.unsaved.card_changes);
        Ok(self.narrator.narrate(
            inputs.writing,
            &NarrationValues {
                memory_entries: &shown,
                card_changes: &shown_changes,
                ..inputs.planned
            },
            inputs.preset,
            &inputs.call.settings,
            inputs.call.budget,
            &memory.cut,
        )?)
    }

    fn load_narration(
        &self,
        order: &GenerationOrder,
        game_settings: &GameSettings,
    ) -> Result<NarrationLoad, JobFailure> {
        let bundle = self.world_bundle()?;
        let start = self.start_state(order)?;
        let view = bundle.view(&start);
        let room = view
            .room
            .cloned()
            .ok_or_else(|| Self::invalid_room(&start.movement.current_room_id))?;
        let current_objectives: Vec<_> = view.current_objectives.into_iter().cloned().collect();
        let due_nudges: Vec<String> = game_rules::due_nudges(&start, &bundle.game_world())
            .into_iter()
            .filter_map(|trigger| trigger.nudge.clone())
            .collect();
        let characters_present = view.present;
        let tail = self.tail()?;
        let before = match order.place {
            Place::NewMessage => None,
            Place::NewSwipeOnLast => Some(tail.last.id),
        };
        let history = self.window_before(before, STORY_LIMIT)?;
        let memory_entries = self.memory_entries_before(before)?;
        let card_changes = self.card_changes_before(before)?;
        Ok(NarrationLoad {
            world: bundle.world,
            narrative_perspective: game_settings.narrative_perspective,
            narrative_tense: game_settings.narrative_tense,
            room,
            all_characters: bundle.characters.into_values().collect(),
            characters_present,
            persona: bundle.persona,
            history,
            tail,
            memory_entries,
            card_changes,
            loaded_entries: start.loaded_entries,
            held_by_repeating_triggers: start.held_by_repeating_triggers,
            authors_note: game_settings.authors_note.clone(),
            current_objectives,
            objective_progress: start.objectives,
            due_nudges,
        })
    }

    fn write_entries(
        &self,
        settings: &AppSettings,
        leaving_calls: &[LeavingMessages],
        cut_input: &WriterCutInput<'_>,
    ) -> Result<MemoryWrite, JobFailure> {
        if leaving_calls.is_empty() {
            return Ok(MemoryWrite::default());
        }
        match self.story_memory_call(settings) {
            Ok(call) => self.run_writer_calls(leaving_calls, &call, cut_input),
            Err(error) => {
                tracing::warn!(
                    "The Connection of the story memory writer gives no call settings: {error}"
                );
                Ok(MemoryWrite::default())
            }
        }
    }

    /// A failed call ends the run: its Messages and the later ones stay uncovered, so the
    /// next cut gives them to the writer again and the entries keep covering with no gap.
    fn run_writer_calls(
        &self,
        leaving_calls: &[LeavingMessages],
        call: &CallPlan,
        cut_input: &WriterCutInput<'_>,
    ) -> Result<MemoryWrite, JobFailure> {
        let mut written = MemoryWrite::default();
        for leaving in leaving_calls {
            let current_changes = cut_input.card_changes.with_written(&written.card_changes);
            let current_cards = current_changes.apply(cut_input.characters, cut_input.persona);
            let cast = Cast::new(&current_cards.persona.sheet.name, &current_cards.characters);
            let hook_input = StoryMemoryHookInput::new(
                written.entries.last().or(cut_input.previous_entry),
                &cast,
                &current_cards.characters,
                &current_cards.persona,
                &cut_input.world.story_frame,
                &cut_input.world.writing_style,
                *leaving,
            );
            let answered = self.run_step(cut_input.land.step(), None, || {
                self.run_writer_call(&hook_input, call, cut_input.land)
            })?;
            match answered {
                Some(outcome) => {
                    written.entries.extend(outcome.entries);
                    written.card_changes.extend(outcome.card_changes);
                }
                None => break,
            }
        }
        Ok(written)
    }

    fn run_writer_call(
        &self,
        hook_input: &StoryMemoryHookInput,
        call: &CallPlan,
        land: EntriesLand,
    ) -> Result<Option<MemoryWrite>, JobFailure> {
        match self.story_memory_writer.run(hook_input, &call.settings) {
            Ok(outcome) => {
                if let Some(at) = land.saves_at_once() {
                    self.writer
                        .save_memory_entries(at, &outcome.entries, &outcome.card_changes)?;
                }
                Ok(Some(outcome))
            }
            Err(error) => {
                tracing::warn!("Agent {} failed: {error}", self.story_memory_writer.name());
                Ok(None)
            }
        }
    }

    /// What the write ahead leaves uncovered, the writer before the next narrator call writes.
    /// So a failed read or save ends it with no failure line under the saved text, and only a
    /// moved entry ends the Job.
    fn write_ahead(&self, at: SwipeAt) -> Result<(), JobFailure> {
        match self.write_ahead_of_the_next_cut(at) {
            Err(JobFailure::Line(line)) => {
                tracing::warn!(
                    "job {}: the write ahead ended: {line:?}",
                    self.writer.job_id()
                );
                Ok(())
            }
            other => other,
        }
    }

    fn write_ahead_of_the_next_cut(&self, at: SwipeAt) -> Result<(), JobFailure> {
        let tail = self.tail()?;
        if tail.current_at() != at {
            return Ok(());
        }
        let candidates = NextCall::candidates(&tail);
        let Some(first) = candidates.first() else {
            return Ok(());
        };
        let settings = Self::read(Record::Settings, self.storage.get_settings())?;
        // Every candidate places a new Message after the same Swipe, so one load serves
        // the plans of them all.
        let load = self.load_narration(&first.order_after(&tail), &self.game_settings)?;

        let plan_the_cut = |next: NextCall| -> Result<ReservedCut, JobFailure> {
            let preset_type = next.preset_type();
            let (preset, call) =
                self.preset_and_plan(&settings, &self.game_settings.presets, preset_type)?;
            let stand_in = next
                .takes_a_new_input()
                .then(|| NarrationLoad::stand_in_input(load.tail.last.id + 1));
            let history = load.history_with_input(stand_in.as_ref());
            let planned = NarrationValues {
                history: &history,
                input: stand_in.as_ref().map(|row| row.text.as_str()),
                ..load.values(None)
            };
            Ok(self.narrator.reserve_cut(
                Writing::Generation(&next.generation()),
                &planned,
                &preset,
                call.budget,
            ))
        };
        let plans = candidates
            .iter()
            .map(|next| plan_the_cut(*next))
            .collect::<Result<Vec<_>, _>>()?;
        // `min_by_key(Reverse)` breaks ties toward the first candidate.
        let Some(reserved) = plans
            .into_iter()
            .min_by_key(|plan| Reverse(plan.cut().kept_from()))
        else {
            return Ok(());
        };

        let leaving_calls = load.saved_leaving_calls(&reserved, MEMORY_WRITER_CALL_TOKENS);
        let first_kept = load
            .history
            .get(reserved.cut().kept_from())
            .map(|row| row.id);
        let initial_changes = load.card_changes.shown_before(first_kept);
        let cut_input = WriterCutInput {
            world: &load.world,
            previous_entry: load.memory_entries.last(),
            card_changes: &initial_changes,
            characters: &load.all_characters,
            persona: &load.persona,
            land: EntriesLand::InSavedSwipe(at),
        };
        self.write_entries(&settings, &leaving_calls, &cut_input)
            .map(|_| ())
    }

    /// Story memory has no Connection slot: it uses the Narration slot (`PresetType::System`).
    fn story_memory_call(&self, settings: &AppSettings) -> Result<CallPlan, EngineError> {
        let connection = settings.connection_for(PresetType::System)?;
        let budget = TokenBudget::of(&connection);
        let max_tokens = budget.max_output_tokens;
        Ok(CallPlan {
            settings: CallSettings {
                game: Some(self.writer.game()),
                job: Some(self.writer.job_id()),
                ..CallSettings::new(connection, max_tokens)
            },
            budget,
        })
    }

    fn save_text(
        &self,
        order: &GenerationOrder,
        narrated: NarratedText,
    ) -> Result<SavedText, JobFailure> {
        let start = self.start_state(order)?;
        let tail = self.tail()?;
        self.writer.save_text(order, narrated, &start, &tail)
    }

    fn save_used_draft(
        &self,
        order: &GenerationOrder,
        draft: &UsedDraft,
    ) -> Result<SavedText, JobFailure> {
        let bundle = self.world_bundle()?;
        let scanner = Self::lore_scanner(&bundle.world.lorebook, bundle.characters.values());
        let start = self.start_state(order)?;
        let tail = self.tail()?;
        self.writer
            .save_used_draft(order, draft, &scanner, &start, &tail)
    }

    fn analyse(
        &self,
        order: &GenerationOrder,
        saved: SwipeAt,
        text: &str,
    ) -> Result<(QuantifierResult, ObjectiveCheckResult), JobFailure> {
        let kind = order.kind();
        if !kind.saves_a_narration() {
            let quantified = self.run_step(Step::Quantifying, Some(kind), || {
                self.run_quantifier(order, saved, text)
            })?;
            return Ok((quantified, ObjectiveCheckResult::default()));
        }
        let span = tracing::Span::current();
        let (quantified, objective_checked) = std::thread::scope(|scope| {
            let quantifier = scope.spawn(|| {
                let _entered = span.enter();
                self.run_step(Step::Quantifying, Some(kind), || {
                    self.run_quantifier(order, saved, text)
                })
            });
            let objective_check = scope.spawn(|| {
                let _entered = span.enter();
                self.run_step(Step::Quantifying, Some(kind), || self.run_objective_check())
            });
            let quantified = quantifier
                .join()
                .unwrap_or_else(|payload| std::panic::resume_unwind(payload));
            let objective_checked = objective_check
                .join()
                .unwrap_or_else(|payload| std::panic::resume_unwind(payload));
            (quantified, objective_checked)
        });
        let objective_checked = match objective_checked {
            Ok(result) => result,
            Err(JobFailure::EntryMoved) => return Err(JobFailure::EntryMoved),
            Err(error) => {
                tracing::warn!("Objective check failed, marking no Objectives done: {error:?}");
                ObjectiveCheckResult::default()
            }
        };
        Ok((quantified?, objective_checked))
    }

    fn run_quantifier(
        &self,
        order: &GenerationOrder,
        saved: SwipeAt,
        text: &str,
    ) -> Result<QuantifierResult, JobFailure> {
        let settings = self.hook_settings(PresetType::Quantifier)?;
        let mut bundle = self.world_bundle()?;
        bundle.apply_card_changes(&self.card_changes_before(None)?);
        let start = self.start_state(order)?;
        let history = self.window_before(Some(saved.message), AGENT_HISTORY_WINDOW)?;
        let world = bundle.view(&start);
        let hook_input = HookInput {
            text: Some(text),
            story: &history,
            world: &world,
        };
        Ok(self.agent_runner.after_narration(&hook_input, &settings))
    }

    fn run_objective_check(&self) -> Result<ObjectiveCheckResult, JobFailure> {
        let tail = self.tail()?;
        let load = self.load_narration(
            &GenerationOrder::new_message_after(&tail, Generation::Narration { guide: None }),
            &self.game_settings,
        )?;
        if askable_objectives(&load.world.objectives, &load.objective_progress).is_empty() {
            return Ok(ObjectiveCheckResult::default());
        }
        let app_settings = Self::read(Record::Settings, self.storage.get_settings())?;
        let (preset, call) = self.preset_and_plan(
            &app_settings,
            &self.game_settings.presets,
            PresetType::ObjectiveCheck,
        )?;
        let input = ObjectiveCheckHookInput {
            world: &load.world,
            narrative_perspective: load.narrative_perspective,
            narrative_tense: load.narrative_tense,
            room: &load.room,
            all_characters: &load.all_characters,
            characters_present: &load.characters_present,
            persona: &load.persona,
            history: &load.history,
            memory_entries: &load.memory_entries,
            card_changes: &load.card_changes,
            loaded_entries: &load.loaded_entries,
            held_by_repeating_triggers: &load.held_by_repeating_triggers,
            authors_note: &load.authors_note,
            objective_progress: &load.objective_progress,
        };
        Ok(self
            .agent_runner
            .check_objectives(&input, &preset, &call.settings))
    }

    fn update_state(
        &self,
        order: &GenerationOrder,
        saved: SavedText,
        quantified: &QuantifierResult,
        objective_checked: &ObjectiveCheckResult,
        cut_floor: Option<CutFloor>,
    ) -> Result<Option<GenerationOrder>, JobFailure> {
        let at = saved.at();
        let cut_floor = match cut_floor {
            Some(floor) => floor,
            None => self.cut_floor_for(order)?,
        };
        let bundle = self.world_bundle()?;
        let state = self.swipe_state_of(at, Record::SavedState)?;
        let mut done_objectives = objective_checked.done.clone();
        if let Generation::Event(record) = &order.generation {
            done_objectives.extend(game_rules::objectives_done_by(
                &state,
                &record.trigger_key,
                &bundle.world.objectives,
            ));
        }
        let outcome = game_rules::apply(
            state,
            quantified,
            &done_objectives,
            &bundle.game_world(),
            order.kind(),
            at.message as i64,
            cut_floor.resolve(at.message),
        )
        .map_err(|error| GenerationFailure::contradiction(error.to_string()))?;
        self.writer.save_state_update(saved, outcome.state)?;
        Ok(outcome
            .fired
            .map(|record| GenerationOrder::event_after(at, record)))
    }

    fn options_step(&self, run: &OptionsRun) -> Result<(), JobFailure> {
        self.run_step(Step::Options, None, || {
            let settings = Self::read(Record::Settings, self.storage.get_settings())?;
            let (preset, call) =
                self.preset_and_plan(&settings, &self.game_settings.presets, PresetType::Options)?;
            let tail = self.tail()?;
            let target_at = tail.current_at();
            let load = self.load_narration(
                &GenerationOrder::new_message_after(&tail, Generation::Narration { guide: None }),
                &self.game_settings,
            )?;
            let hook_input = OptionsHookInput {
                world: &load.world,
                narrative_perspective: load.narrative_perspective,
                narrative_tense: load.narrative_tense,
                room: &load.room,
                all_characters: &load.all_characters,
                characters_present: &load.characters_present,
                persona: &load.persona,
                history: &load.history,
                memory_entries: &load.memory_entries,
                card_changes: &load.card_changes,
                loaded_entries: &load.loaded_entries,
                held_by_repeating_triggers: &load.held_by_repeating_triggers,
                authors_note: &load.authors_note,
                current_objectives: &load.current_objectives,
                objective_progress: &load.objective_progress,
                due_nudges: &load.due_nudges,
                direction: run.direction(),
            };

            let outcome = match self
                .agent_runner
                .end_of_job(&hook_input, &preset, &call.settings)
            {
                Ok(Some(offered)) => OptionsResult::Offered(offered),
                Ok(None) => OptionsResult::Unavailable {
                    reason: "Options agent is not available".to_string(),
                    raw: "no Options Agent is registered".to_string(),
                },
                Err(error) => OptionsResult::Unavailable {
                    reason: "Options generation failed".to_string(),
                    raw: error.to_string(),
                },
            };
            self.writer.save_options(target_at, outcome)
        })
    }

    fn memory_entries_before(&self, before: Option<u64>) -> Result<MemoryEntries, JobFailure> {
        Self::read(
            Record::Story,
            self.storage
                .stories()
                .memory_entries(self.writer.game(), before),
        )
    }

    fn memory_entries_of_swipe(
        &self,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<MemoryEntry>, JobFailure> {
        Self::read(
            Record::Story,
            self.storage
                .stories()
                .memory_entries_of_swipe(self.writer.game(), at, before),
        )
    }

    fn card_changes_before(&self, before: Option<u64>) -> Result<CardChanges, JobFailure> {
        Self::read(
            Record::Story,
            self.storage
                .stories()
                .card_changes(self.writer.game(), before),
        )
    }

    fn card_changes_of_swipe(
        &self,
        at: SwipeAt,
        before: u64,
    ) -> Result<Vec<CardChange>, JobFailure> {
        Self::read(
            Record::Story,
            self.storage
                .stories()
                .card_changes_of_swipe(self.writer.game(), at, before),
        )
    }

    fn window_before(
        &self,
        before: Option<u64>,
        limit: usize,
    ) -> Result<Vec<StoryRow>, JobFailure> {
        Self::read(
            Record::Story,
            self.storage
                .stories()
                .entries(self.writer.game(), before, limit),
        )
    }

    fn end(&self, failure: Option<JobFailure>) -> JobEnd {
        match failure {
            None => JobEnd::Done,
            Some(JobFailure::Line(line)) => {
                tracing::warn!("job {}: {line:?}", self.writer.job_id());
                match self.writer.save_failure(line) {
                    Ok(()) => JobEnd::Failed,
                    Err(JobFailure::EntryMoved) => {
                        tracing::warn!(
                            "job {}: the failure line was refused: the entry moved on",
                            self.writer.job_id()
                        );
                        JobEnd::EntryMoved
                    }
                    Err(refused) => {
                        tracing::warn!(
                            "job {}: the failure line was refused: {refused:?}",
                            self.writer.job_id()
                        );
                        JobEnd::Failed
                    }
                }
            }
            Some(JobFailure::EntryMoved) => {
                tracing::warn!(
                    "job {}: the entry moved on; the Job ends",
                    self.writer.job_id()
                );
                JobEnd::EntryMoved
            }
        }
    }

    fn invalid_room(room_id: &str) -> JobFailure {
        GenerationFailure::invalid_room(room_id).into()
    }

    fn read<T>(record: Record, result: Result<T, EngineError>) -> Result<T, JobFailure> {
        result.map_err(|error| GenerationFailure::unreadable(record, &error).into())
    }

    fn present<T>(record: Record, result: Result<Option<T>, EngineError>) -> Result<T, JobFailure> {
        Self::read(record, result)?.ok_or_else(|| GenerationFailure::missing(record).into())
    }

    fn world_bundle(&self) -> Result<WorldBundle, JobFailure> {
        let game = Self::read(
            Record::Game,
            self.storage.require_game(self.writer.game().0),
        )?;
        Self::read(Record::World, self.storage.world_bundle_of(&game))
    }

    fn tail(&self) -> Result<Tail, JobFailure> {
        Self::present(
            Record::Story,
            self.storage.stories().tail(self.writer.game()),
        )
    }

    fn start_state(&self, order: &GenerationOrder) -> Result<SwipeState, JobFailure> {
        let mut state = self.swipe_state_of(order.start, Record::StartState)?;
        if let Some(chosen) = &order.chosen_room {
            state.apply_chosen_room(chosen);
        }
        Ok(state)
    }

    fn swipe_state_of(&self, at: SwipeAt, record: Record) -> Result<SwipeState, JobFailure> {
        Self::present(
            record,
            self.storage.stories().swipe_state(self.writer.game(), at),
        )
    }

    fn preset_and_plan(
        &self,
        settings: &AppSettings,
        presets: &PresetSelection,
        preset_type: PresetType,
    ) -> Result<(PromptPreset, CallPlan), JobFailure> {
        let preset_id = presets.preset_id(preset_type);
        let preset = Self::read(Record::Preset, self.presets.require_preset(preset_id))?;
        let call = self.call_plan(settings, preset_type, &preset)?;
        Ok((preset, call))
    }

    /// No check ties a Game's stored preset id to a preset of the same type, so the Connection
    /// comes from the type of the call and not from `preset.preset_type`.
    fn call_plan(
        &self,
        settings: &AppSettings,
        preset_type: PresetType,
        preset: &PromptPreset,
    ) -> Result<CallPlan, JobFailure> {
        let connection = Self::read(Record::Settings, settings.connection_for(preset_type))?;
        let budget = TokenBudget::of(&connection);
        let max_tokens = budget.max_output_tokens;
        let mut settings = CallSettings::of(
            connection,
            &preset.parameters,
            max_tokens,
            self.writer.game(),
        );
        settings.job = Some(self.writer.job_id());
        Ok(CallPlan { settings, budget })
    }

    fn hook_settings(&self, preset_type: PresetType) -> Result<AgentSettings, JobFailure> {
        let settings = Self::read(Record::Settings, self.storage.get_settings())?;
        let (preset, plan) =
            self.preset_and_plan(&settings, &self.game_settings.presets, preset_type)?;
        Ok(AgentSettings {
            preset: Some(preset.assemble_text(&[], None)),
            call: plan.settings,
        })
    }

    fn panic_message(payload: &(dyn std::any::Any + Send)) -> String {
        if let Some(msg) = payload.downcast_ref::<&str>() {
            if !msg.trim().is_empty() {
                return (*msg).to_string();
            }
        } else if let Some(msg) = payload.downcast_ref::<String>() {
            if !msg.trim().is_empty() {
                return msg.clone();
            }
        }
        "job panicked".to_string()
    }
}
