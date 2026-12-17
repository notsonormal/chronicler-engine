//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::adapters::driven::storage::Tx;
use crate::application::generation::gate::busy::JobProgress;
use crate::application::generation::gate::game_writer::GameWriter;
use crate::application::generation::gate::holder::{Holder, JobEntry, JobHolder, JobSlotMut};
use crate::application::generation::gate::registry::TxOpener;
use crate::domain::model::agent::Kind;
use crate::domain::model::dock::{DockRecord, OptionsFailure};
use crate::domain::model::game::GameId;
use crate::domain::model::generation::{GenerationOrder, NewSwipe, PendingInput, PendingRow, Place};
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
    /// The entries that the writer before the narrator call wrote.
    Written(&'a [MemoryEntry]),
    /// The text is a used Draft. The Swipe takes the entries of the Swipe `from` that
    /// cover only the Messages before its own, as a Retry would have read them, and the
    /// Draft is marked used.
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
        self.save(
            order,
            narrated.text,
            narrated.input.as_ref(),
            start,
            tail,
            SwipeMemory::Written(&narrated.memory_entries),
        )
    }

    /// `order` must be a Retry of the rewritten Message.
    pub fn save_used_draft(
        &self,
        order: &GenerationOrder,
        draft: &UsedDraft,
        start: &SwipeState,
        tail: &Tail,
    ) -> Result<SavedText, JobFailure> {
        self.save(
            order,
            draft.text.clone(),
            None,
            start,
            tail,
            SwipeMemory::OfUsedDraft {
                draft: draft.id,
                from: tail.current_at(),
            },
        )
    }

    fn save(
        &self,
        order: &GenerationOrder,
        text: String,
        input: Option<&PendingInput>,
        start: &SwipeState,
        tail: &Tail,
        memory: SwipeMemory<'_>,
    ) -> Result<SavedText, JobFailure> {
        self.hold_active(|entry, opener| {
            let empties_the_dock = order.kind().saves_a_narration();
            let NewSwipe {
                message_type,
                kind,
                swipe,
            } = order.write(text, start);
            let new = NewText {
                swipe: &swipe,
                memory,
                empties_the_dock,
            };
            let at = match order.place {
                Place::NewMessage => {
                    let message = Message::new(message_type, kind, swipe.clone());
                    self.write_new_message(input, &message, &new, opener)?
                }
                Place::NewSwipeOnLast => self.write_new_swipe(tail, &new, opener)?,
            };
            entry.progress.pending = None;
            Ok(SavedText { at })
        })
    }

    /// Each writer call saves on its own, so a stop during a later call keeps the entries
    /// of the calls before it, with no gap.
    pub fn save_memory_entries(
        &self,
        at: SwipeAt,
        entries: &[MemoryEntry],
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
            Self::in_tx(opener, self.game, |tx| {
                tx.insert_memory_entries(at, &uncovered)
            })
        })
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
        input: Option<&PendingInput>,
        message: &Message,
        new: &NewText<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        Self::in_tx(opener, self.game, |tx| {
            if let Some(input) = input {
                tx.insert_message_with_swipes(&input.message())?;
            }
            let at = SwipeAt {
                message: tx.insert_message(message)?,
                swipe: 0,
            };
            Self::write_swipe(tx, at, new)?;
            Ok(at)
        })
    }

    fn write_new_swipe(
        &self,
        tail: &Tail,
        new: &NewText<'_>,
        opener: &TxOpener,
    ) -> Result<SwipeAt, JobFailure> {
        let at = SwipeAt {
            message: tail.last.id,
            swipe: tail.last.swipes.len(),
        };
        Self::in_tx(opener, self.game, |tx| {
            Self::write_swipe(tx, at, new)?;
            tx.set_active_swipe(at)
        })?;
        Ok(at)
    }

    fn write_swipe(tx: &mut Tx<'_>, at: SwipeAt, new: &NewText<'_>) -> Result<(), EngineError> {
        tx.insert_swipe(at, new.swipe)?;
        match new.memory {
            SwipeMemory::Written([]) => {}
            SwipeMemory::Written(entries) => tx.insert_memory_entries(at, entries)?,
            SwipeMemory::OfUsedDraft { draft, from } => {
                tx.copy_memory_entries(from, at, at.message)?;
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
