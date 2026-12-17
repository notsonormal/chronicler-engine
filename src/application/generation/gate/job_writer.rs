//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::adapters::driven::storage::Tx;
use crate::application::generation::gate::busy::JobProgress;
use crate::application::generation::gate::game_writer::GameWriter;
use crate::application::generation::gate::holder::{Holder, JobEntry, JobHolder, JobSlotMut};
use crate::application::generation::gate::registry::TxOpener;
use crate::domain::model::agent::Kind;
use crate::domain::model::card_change::CardChange;
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::GameId;
use crate::domain::model::generation::{
    Generation, GenerationOrder, NewSwipe, PendingInput, PendingRow, Place,
};
use crate::domain::model::lorebook::LoreScanner;
use crate::domain::model::memory_entry::MemoryEntry;
use crate::domain::model::message::{Message, Swipe, SwipeAt};
use crate::domain::model::rewrite::UsedDraft;
use crate::domain::model::state::generation_status::{GenerationFailure, Record, Step};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::tail::Tail;
use crate::error::EngineError;

#[derive(Debug)]
pub enum JobFailure {
    /// The Game's Job entry no longer holds this Job's id: a stop or a reset
    /// ended the Job, so its late writes land nowhere.
    EntryMoved,
    /// The Job writes this line and ends.
    Line(GenerationFailure),
}

impl From<GenerationFailure> for JobFailure {
    fn from(failure: GenerationFailure) -> Self {
        Self::Line(failure)
    }
}

impl JobFailure {
    pub fn of_generation(self, kind: Kind) -> Self {
        match self {
            Self::Line(line) => Self::Line(line.of_generation(kind)),
            Self::EntryMoved => Self::EntryMoved,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum OptionsResult {
    /// The set the dock shows as pickable options.
    Offered(Vec<String>),
    /// The run wrote no set: the dock shows an Options failure with the reason, and the raw
    /// text behind its disclosure.
    Unavailable { reason: String, raw: String },
}

#[derive(Debug, Clone, Copy)]
enum SwipeMemory<'a> {
    /// The entries and card changes that the writer before the narrator call wrote.
    Written {
        entries: &'a [MemoryEntry],
        card_changes: &'a [CardChange],
    },
    /// The text is a used Draft. The Swipe takes the entries and card changes of the Swipe
    /// `from` that cover only the Messages before its own, as a Retry would have read them,
    /// and the Draft is marked used.
    OfUsedDraft { draft: u64, from: SwipeAt },
}

/// `save_state_update` consumes it, so a Swipe's state is written at most twice:
/// the pre-analysis state, then the analysed one.
#[derive(Debug, PartialEq, Eq)]
pub struct SavedText {
    at: SwipeAt,
}

impl SavedText {
    pub fn at(&self) -> SwipeAt {
        self.at
    }
}

pub struct JobWriter {
    pub(super) writer: GameWriter,
    pub(super) game: GameId,
    pub(super) id: u64,
}

impl JobWriter {
    pub fn game(&self) -> GameId {
        self.game
    }

    pub fn job_id(&self) -> u64 {
        self.id
    }

    fn hold_active<T>(
        &self,
        f: impl FnOnce(&mut JobEntry, &TxOpener) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer.hold(|holders, opener| {
            match holders.get_mut(&game).and_then(Holder::active_job_mut) {
                Some(entry) if entry.id == id => f(entry, opener),
                _ => Err(JobFailure::EntryMoved),
            }
        })
    }

    fn hold_any<T>(
        &self,
        f: impl FnOnce(JobSlotMut<'_>, &TxOpener) -> Result<T, JobFailure>,
    ) -> Result<T, JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer.hold(|holders, opener| {
            match holders
                .get_mut(&game)
                .and_then(|holder| holder.slot_mut(id))
            {
                Some(slot) => f(slot, opener),
                None => Err(JobFailure::EntryMoved),
            }
        })
    }

    pub fn release_send(&self) -> Result<(), JobFailure> {
        let (game, id) = (self.game, self.id);
        self.writer
            .hold(|holders, _opener| match holders.get_mut(&game) {
                Some(Holder::Job(JobHolder::Active { entry, .. })) if entry.id == id => {
                    entry.progress.send_free = true;
                    Ok(())
                }
                Some(Holder::Autoplay {
                    job: Some(entry), ..
                }) if entry.id == id => Ok(()),
                _ => Err(JobFailure::EntryMoved),
            })
    }

    fn in_tx<T>(
        opener: &TxOpener,
        game: GameId,
        f: impl FnOnce(&mut Tx<'_>) -> Result<T, EngineError>,
    ) -> Result<T, JobFailure> {
        opener
            .open(game, f)
            .map_err(|error| GenerationFailure::save_failed(&error).into())
    }

    pub fn save_text(
        &self,
        order: &GenerationOrder,
        narrated: NarratedText,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        let write = SaveWrite {
            order,
            text: narrated.text,
            start,
            scanner: &narrated.scanner,
        };
        self.save(
            write,
            narrated.input.as_ref(),
            tail,
            SwipeMemory::Written {
                entries: &narrated.memory_entries,
                card_changes: &narrated.card_changes,
            },
        )
    }

    /// `order` must be a Retry of the rewritten Message.
    pub fn save_used_draft(
        &self,
        order: &GenerationOrder,
        draft: &UsedDraft,
        scanner: &LoreScanner,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        let write = SaveWrite {
            order,
            text: draft.text.clone(),
            start,
            scanner,
        };
        self.save(
            write,
            None,
            tail,
            SwipeMemory::OfUsedDraft {
                draft: draft.id,
                from: tail.current_at(),
            },
        )
    }

    fn save(
        &self,
        write: SaveWrite<'_>,
        input: Option<&PendingInput>,
        tail: &Tail,
        memory: SwipeMemory<'_>,
    ) -> Result<SavedText, JobFailure> {
        self.hold_active(|entry, opener| {
            let at = match write.order.place {
                Place::NewMessage => self.write_new_message(write, input, memory, opener)?,
                Place::NewSwipeOnLast => self.write_new_swipe(write, tail, memory, opener)?,
            };
            entry.progress.pending = None;
            Ok(SavedText { at })
        })
    }

    /// Each writer call saves on its own, so a stop during a later call keeps the entries
    /// and card changes of the calls before it, with no gap.
    pub fn save_memory_entries(
        &self,
        at: SwipeAt,
        entries: &[MemoryEntry],
        card_changes: &[CardChange],
    ) -> Result<(), JobFailure> {
        self.hold_any(|_slot, opener| {
            let covered = self
                .writer
                .storage
                .stories()
                .memory_entries(self.game, None)
                .map_err(|error| JobFailure::Line(GenerationFailure::save_failed(&error)))?;
            let uncovered: Vec<MemoryEntry> = entries
                .iter()
                .filter(|entry| {
                    !covered
                        .entries()
                        .iter()
                        .any(|existing| existing.from <= entry.to && existing.to >= entry.from)
                })
                .cloned()
                .collect();
            if uncovered.is_empty() {
                return Ok(());
            }
            let uncovered_changes = Self::uncovered_card_changes(card_changes, &uncovered);
            Self::in_tx(opener, self.game, |tx| {
                tx.insert_memory_entries(at, &uncovered)?;
                if !uncovered_changes.is_empty() {
                    tx.insert_card_changes(at, &uncovered_changes)?;
                }
                Ok(())
            })
        })
    }

    fn uncovered_card_changes(
        card_changes: &[CardChange],
        uncovered: &[MemoryEntry],
    ) -> Vec<CardChange> {
        card_changes
            .iter()
            .filter(|change| {
                change.source_message.is_some_and(|msg| {
                    uncovered
                        .iter()
                        .any(|entry| entry.from <= msg && msg <= entry.to)
                })
            })
            .cloned()
            .collect()
    }

    pub fn save_draft(&self, message: u64, text: &str) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| {
                tx.add_draft(message, text).map(|_| ())
            })
        })
    }

    pub fn save_state_update(&self, saved: SavedText, state: SwipeState) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            opener
                .open(self.game, |tx| tx.set_swipe_state(saved.at, &state))
                .map_err(|error| GenerationFailure::contradiction(error.to_string()).into())
        })
    }

    pub fn save_failure(&self, failure: GenerationFailure) -> Result<(), JobFailure> {
        self.hold_active(|_entry, opener| {
            Self::in_tx(opener, self.game, |tx| tx.set_game_failure(Some(&failure)))
        })
    }

    pub fn save_options(
        &self,
        target_at: SwipeAt,
        result: OptionsResult,
    ) -> Result<(), JobFailure> {
        self.hold_any(|slot, opener| {
            if matches!(slot, JobSlotMut::Tail(tail) if !tail.can_write_options) {
                return Ok(());
            }
            let current_at = self
                .writer
                .storage
                .stories()
                .tail(self.game)
                .map_err(|error| GenerationFailure::unreadable(Record::Story, &error))?
                .map(|tail| tail.current_at());
            if current_at != Some(target_at) {
                return Ok(());
            }
            match result {
                OptionsResult::Offered(offered) => Self::in_tx(opener, self.game, |tx| {
                    tx.put_dock(&DockRecord {
                        offered,
                        failure: None,
                    })
                }),
                OptionsResult::Unavailable { reason, raw } => {
                    Self::in_tx(opener, self.game, |tx| {
                        tx.put_options_failure(&OptionsFailure { reason, raw })
                    })
                }
            }
        })
    }

    pub fn step(&self, step: Step) -> Result<(), JobFailure> {
        self.hold_any(|slot, _opener| {
            match slot {
                JobSlotMut::Active(entry) => entry.progress.step = step,
                JobSlotMut::Tail(tail) => tail.step = step,
            }
            Ok(())
        })
    }

    pub fn start_generation(
        &self,
        kind: Kind,
        input: Option<&PendingRow>,
    ) -> Result<(), JobFailure> {
        self.hold_active(|entry, _opener| {
            entry.progress = JobProgress {
                step: kind.step(),
                pending: input.cloned(),
                send_free: entry.progress.send_free,
            };
            Ok(())
        })
    }

    fn write_new_message(
        &self,
        write: SaveWrite<'_>,
        input: Option<&PendingInput>,
        memory: SwipeMemory<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let SaveWrite {
            order,
            text,
            start,
            scanner,
        } = write;
        let empties_the_dock = order.kind().saves_a_narration();
        Self::in_tx(opener, self.game, |tx| {
            let mut swipe_start = start.clone();
            if let Some(input) = input {
                let mut input_message = input.message();
                let input_msg_id = tx.insert_message(&input_message)?;
                let input_swipe = &mut input_message.swipes[0];
                scanner.record_matches_at(
                    &input_swipe.text,
                    input_msg_id as i64,
                    &mut input_swipe.state.loaded_entries,
                );
                tx.insert_swipe(
                    SwipeAt {
                        message: input_msg_id,
                        swipe: 0,
                    },
                    input_swipe,
                )?;
                swipe_start = input_swipe.state.clone();
            }
            let NewSwipe {
                message_type,
                kind,
                swipe,
            } = Self::build_order_swipe(scanner, order, text, &swipe_start);
            let message = Message::new(message_type, kind, swipe.clone());
            let at = SwipeAt {
                message: tx.insert_message(&message)?,
                swipe: 0,
            };
            Self::write_scanned_swipe(tx, scanner, at, swipe, memory, empties_the_dock)?;
            Ok(at)
        })
    }

    fn write_new_swipe(
        &self,
        write: SaveWrite<'_>,
        tail: &Tail,
        memory: SwipeMemory<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let empties_the_dock = write.order.kind().saves_a_narration();
        let scanner = write.scanner;
        let NewSwipe { swipe, .. } =
            Self::build_order_swipe(scanner, write.order, write.text, write.start);
        let at = SwipeAt {
            message: tail.last.id,
            swipe: tail.last.swipes.len(),
        };
        Self::in_tx(opener, self.game, |tx| {
            Self::write_scanned_swipe(tx, scanner, at, swipe, memory, empties_the_dock)?;
            tx.set_active_swipe(at)
        })?;
        Ok(at)
    }

    fn build_order_swipe(
        scanner: &LoreScanner,
        order: &GenerationOrder,
        text: String,
        start: &SwipeState,
    ) -> NewSwipe {
        let mut swipe_start = start.clone();
        if let Some(dir) = Self::pre_narration_text(order) {
            scanner.record_matches_at(
                dir,
                order.start.message as i64,
                &mut swipe_start.loaded_entries,
            );
        }
        order.write(text, &swipe_start)
    }

    fn write_scanned_swipe(
        tx: &mut Tx<'_>,
        scanner: &LoreScanner,
        at: SwipeAt,
        mut swipe: Swipe,
        memory: SwipeMemory<'_>,
        empties_the_dock: bool,
    ) -> Result<(), EngineError> {
        scanner.record_matches_at(
            &swipe.text,
            at.message as i64,
            &mut swipe.state.loaded_entries,
        );
        let new = NewText {
            swipe: &swipe,
            memory,
            empties_the_dock,
        };
        Self::write_swipe(tx, at, &new)
    }

    fn pre_narration_text(order: &GenerationOrder) -> Option<&str> {
        match &order.generation {
            Generation::Narration { guide } => guide.as_deref(),
            Generation::Impersonate { direction } => direction.as_deref(),
            Generation::Event(_) | Generation::TypedInputDraft => None,
        }
    }

    fn write_swipe(tx: &mut Tx<'_>, at: SwipeAt, new: &NewText<'_>) -> Result<(), EngineError> {
        tx.insert_swipe(at, new.swipe)?;
        match new.memory {
            SwipeMemory::Written {
                entries,
                card_changes,
            } => {
                if !entries.is_empty() {
                    tx.insert_memory_entries(at, entries)?;
                }
                if !card_changes.is_empty() {
                    tx.insert_card_changes(at, card_changes)?;
                }
            }
            SwipeMemory::OfUsedDraft { draft, from } => {
                tx.copy_memory_entries(from, at, at.message)?;
                tx.copy_card_changes(from, at, at.message)?;
                tx.mark_draft_used(draft)?;
            }
        }
        if new.empties_the_dock {
            tx.put_dock(&DockRecord::default())?;
        }
        Ok(())
    }
}

pub struct NarratedText {
    pub text: String,
    pub input: Option<PendingInput>,
    pub memory_entries: Vec<MemoryEntry>,
    pub card_changes: Vec<CardChange>,
    pub scanner: LoreScanner,
}

struct SaveWrite<'a> {
    order: &'a GenerationOrder,
    text: String,
    start: &'a SwipeState,
    scanner: &'a LoreScanner,
}

struct NewText<'a> {
    swipe: &'a Swipe,
    memory: SwipeMemory<'a>,
    empties_the_dock: bool,
}

impl Drop for JobWriter {
    fn drop(&mut self) {
        let (game, id) = (self.game, self.id);
        self.writer
            .hold(|holders, _opener| match holders.get_mut(&game) {
                Some(Holder::Autoplay { job, .. }) => {
                    if job.as_ref().is_some_and(|entry| entry.id == id) {
                        *job = None;
                    }
                }
                Some(Holder::Job(job_holder)) => {
                    if job_holder.remove_job(id) {
                        holders.remove(&game);
                    }
                }
                None => {}
            });
    }
}
