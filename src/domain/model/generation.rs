//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::agent::Kind;
use crate::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::state::generation_status::{Record, Step};
use crate::domain::model::state::message_types::{MessageKind, MessageType, StoryRow};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::state::event_record::EventRecord;
use crate::domain::model::tail::Tail;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Place {
    /// A new Message at the end of the story.
    NewMessage,
    /// A new Swipe on the last Message.
    NewSwipeOnLast,
}

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, PartialEq)]
pub enum Generation {
    Narration { guide: Option<String> },
    Impersonate { direction: Option<String> },
    Event(EventRecord),
}

impl Generation {
    pub fn kind(&self) -> Kind {
        match self {
            Self::Narration { .. } => Kind::Narration,
            Self::Impersonate { .. } => Kind::Impersonate,
            Self::Event(_) => Kind::Event,
        }
    }

    pub fn preset_type(&self) -> PresetType {
        match self {
            Self::Impersonate { .. } => PresetType::Impersonate,
            _ => PresetType::System,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct GenerationOrder {
    pub generation: Generation,
    pub place: Place,
    pub start: SwipeAt,
}

/// `message_type` and `kind` apply only when the order places a new Message.
#[derive(Debug, Clone, PartialEq)]
pub struct NewSwipe {
    pub message_type: MessageType,
    pub kind: MessageKind,
    pub swipe: Swipe,
}

impl GenerationOrder {
    pub fn kind(&self) -> Kind {
        self.generation.kind()
    }

    pub fn new_message_after(tail: &Tail, generation: Generation) -> Self {
        Self {
            generation,
            place: Place::NewMessage,
            start: tail.current_at(),
        }
    }

    pub fn event_after(saved: SwipeAt, record: EventRecord) -> Self {
        Self {
            generation: Generation::Event(record),
            place: Place::NewMessage,
            start: saved,
        }
    }

    /// The one home of the Message kind, type, maker, stored inputs and event header.
    pub fn write(&self, text: String, start: &SwipeState) -> NewSwipe {
        match &self.generation {
            Generation::Narration { guide } => NewSwipe {
                message_type: MessageType::Narration,
                kind: MessageKind::Narration,
                swipe: Swipe {
                    guide_text: guide.clone(),
                    ..Swipe::new(text, Maker::Narrator, Self::without_context(start))
                },
            },
            Generation::Impersonate { direction } => NewSwipe {
                message_type: MessageType::Input,
                kind: MessageKind::ImpersonateInput,
                swipe: Swipe {
                    impersonated: true,
                    impersonate_direction: direction.clone(),
                    ..Swipe::new(text, Maker::Player, Self::without_context(start))
                },
            },
            Generation::Event(record) => {
                let mut state = Self::without_context(start);
                if !record.trigger.trigger_repeat {
                    state.encounters.mark_trigger_fired(
                        &record.trigger.character_id,
                        record.trigger.trigger_idx,
                    );
                }
                NewSwipe {
                    message_type: MessageType::Narration,
                    kind: MessageKind::EventNarration(record.clone()),
                    swipe: Swipe {
                        event_header: Some(record.header_name.clone()),
                        ..Swipe::new(text, Maker::Narrator, state)
                    },
                }
            }
        }
    }

    fn without_context(start: &SwipeState) -> SwipeState {
        SwipeState {
            event_record: None,
            ..start.clone()
        }
    }
}

/// A typed Action that its Job holds in memory until the text save stores it with its
/// Narration, so a failed or stopped Job stores nothing of the Action.
#[derive(Debug, Clone, PartialEq)]
pub struct PendingInput {
    swipe: Swipe,
}

impl PendingInput {
    pub fn new(text: &str, start: &SwipeState) -> Self {
        Self {
            swipe: Swipe::new(text, Maker::Player, start.clone()),
        }
    }

    pub fn text(&self) -> &str {
        &self.swipe.text
    }

    pub fn swipe(&self) -> &Swipe {
        &self.swipe
    }

    pub fn message(&self) -> Message {
        Message::new(
            MessageType::Input,
            MessageKind::TypedInput,
            self.swipe.clone(),
        )
    }

    /// The prompt reads a history row by its place, its text and its type only, so an id
    /// after the last Message stands for the id that the save gives.
    pub fn story_row(&self, id: u64) -> StoryRow {
        StoryRow {
            id,
            kind: MessageKind::TypedInput,
            message_type: MessageType::Input,
            timestamp: chrono::Utc::now(),
            text: self.swipe.text.clone(),
            maker: Maker::Player,
            event_header: None,
            swipe_count: 1,
            active_swipe_index: 0,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum JobRequest {
    /// Free text the player typed. Empty text is a Continue.
    Action(String),
    /// `/guide`: a steering direction that shapes the next Narration.
    Guide(String),
    /// `/impersonate`: the narrator writes the player's next Message as the Persona,
    /// following the optional direction.
    Impersonate(Option<String>),
    /// `/options`: the Options run alone.
    Options,
    /// A Retry of the last Message, of the kind the last Message holds. Only a Message
    /// that the model wrote has a Retry. The id is the Message that the player's page
    /// showed as the last one.
    Retry(u64),
    /// A Retrigger of the Trigger the last Message holds. The id is the Message that
    /// the player's page showed as the last one.
    Retrigger(u64),
}

impl JobRequest {
    pub fn next_in_autoplay(tail: Option<&Tail>) -> Self {
        match tail {
            Some(tail) if tail.awaits_narration() => Self::Action(String::new()),
            _ => Self::Impersonate(None),
        }
    }
}

/// A history cut drops a prefix of the story, so the write ahead writes for the candidate
/// whose cut drops the most Messages: that drop covers the others.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum NextCall {
    /// A Narration of a typed Input that is not known yet: the plan puts a stand-in
    /// Input in its place.
    NarrationOfANewInput,
    /// An Impersonate that writes the Persona's next Input. Its call holds no new Input.
    Impersonate,
    /// A Narration of the Input that ends the story. Autoplay makes it after an
    /// Impersonate.
    Continue,
}

impl NextCall {
    pub fn candidates(tail: &Tail) -> &'static [NextCall] {
        if tail.awaits_narration() {
            &[Self::Continue]
        } else {
            &[Self::NarrationOfANewInput, Self::Impersonate]
        }
    }

    pub fn takes_a_new_input(self) -> bool {
        matches!(self, Self::NarrationOfANewInput)
    }

    pub fn preset_type(self) -> PresetType {
        self.generation().preset_type()
    }

    pub fn order_after(self, tail: &Tail) -> GenerationOrder {
        GenerationOrder::new_message_after(tail, self.generation())
    }

    pub fn generation(self) -> Generation {
        match self {
            Self::Impersonate => Generation::Impersonate { direction: None },
            Self::NarrationOfANewInput | Self::Continue => Generation::Narration { guide: None },
        }
    }
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum OptionsRun {
    /// The run follows the Job's last Narration, when the toggle is on.
    AfterNarration,
    /// The run is the whole Job: `/options`.
    OnDemand,
}

impl OptionsRun {
    pub fn follows(self, narration_saved: bool, entry_moved: bool) -> bool {
        match self {
            Self::OnDemand => true,
            Self::AfterNarration => narration_saved && !entry_moved,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct JobPlan {
    pub input: Option<String>,
    pub first: Option<GenerationOrder>,
    pub options: OptionsRun,
}

#[derive(Debug, Clone, PartialEq)]
pub struct StoryEnd {
    pub tail: Option<Tail>,
    pub has_text: bool,
}

impl StoryEnd {
    pub fn ends_a_cycle(&self) -> bool {
        self.tail
            .as_ref()
            .is_some_and(|tail| !tail.awaits_narration())
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum PlanError {
    /// The request is wrong; the line says why.
    BadRequest(String),
    /// A record the request needs is missing; the failure line names it.
    Missing(Record),
    /// The Message that the request names is no longer the last one.
    LastMessageChanged,
}

impl JobPlan {
    pub fn for_request(request: &JobRequest, story: StoryEnd) -> Result<Self, PlanError> {
        let StoryEnd { tail, has_text } = story;
        match request {
            JobRequest::Options if !has_text => Err(PlanError::BadRequest(
                "No scene to generate options for yet".to_string(),
            )),
            JobRequest::Options => Ok(Self {
                input: None,
                first: None,
                options: OptionsRun::OnDemand,
            }),
            JobRequest::Retry(named) => {
                let tail =
                    tail.ok_or_else(|| PlanError::BadRequest("No input to retry".to_string()))?;
                Self::require_last(&tail, *named)?;
                Ok(Self::of_one(Self::redo(&tail)?, None))
            }
            JobRequest::Retrigger(named) => {
                let bad_request = || PlanError::BadRequest("No event record available".to_string());
                let tail = tail.ok_or_else(bad_request)?;
                Self::require_last(&tail, *named)?;
                let record = tail.retrigger_record().ok_or_else(bad_request)?.clone();
                Ok(Self::of_one(
                    GenerationOrder::event_after(tail.current_at(), record),
                    None,
                ))
            }
            JobRequest::Action(text) => {
                let input = (!text.is_empty()).then(|| text.clone());
                Self::narration_like(tail.as_ref(), Generation::Narration { guide: None }, input)
            }
            JobRequest::Guide(guide) => Self::narration_like(
                tail.as_ref(),
                Generation::Narration {
                    guide: Some(guide.clone()),
                },
                None,
            ),
            JobRequest::Impersonate(direction) => Self::narration_like(
                tail.as_ref(),
                Generation::Impersonate {
                    direction: direction.clone(),
                },
                None,
            ),
        }
    }

    fn require_last(tail: &Tail, named: u64) -> Result<(), PlanError> {
        if tail.last.id == named {
            Ok(())
        } else {
            Err(PlanError::LastMessageChanged)
        }
    }

    pub fn first_step(&self) -> Step {
        match &self.first {
            Some(order) => order.kind().step(),
            None => Step::Options,
        }
    }

    fn of_one(order: GenerationOrder, input: Option<String>) -> Self {
        Self {
            input,
            first: Some(order),
            options: OptionsRun::AfterNarration,
        }
    }

    fn narration_like(
        tail: Option<&Tail>,
        generation: Generation,
        input: Option<String>,
    ) -> Result<Self, PlanError> {
        let tail = tail.ok_or(PlanError::Missing(Record::Story))?;
        Ok(Self::of_one(
            GenerationOrder::new_message_after(tail, generation),
            input,
        ))
    }

    fn redo(tail: &Tail) -> Result<GenerationOrder, PlanError> {
        let last_swipe = tail.last.swipes.get(tail.last.active_swipe_index);
        let generation = match &tail.last.kind {
            // The opening re-applies nothing the player asked for.
            MessageKind::Narration if tail.state_before_last.is_none() => {
                Generation::Narration { guide: None }
            }
            MessageKind::Narration => Generation::Narration {
                guide: last_swipe.and_then(|swipe| swipe.guide_text.clone()),
            },
            MessageKind::EventNarration(record) => Generation::Event(record.clone()),
            MessageKind::ImpersonateInput => Generation::Impersonate {
                direction: last_swipe.and_then(|swipe| swipe.impersonate_direction.clone()),
            },
            MessageKind::TypedInput => {
                return Err(PlanError::BadRequest(
                    "Only a Message that the model wrote has a Retry".to_string(),
                ));
            }
        };
        Ok(GenerationOrder {
            generation,
            place: Place::NewSwipeOnLast,
            start: tail.start_at(),
        })
    }
}
