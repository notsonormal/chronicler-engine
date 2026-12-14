//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::domain::model::agent::Kind;
use crate::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::rewrite::{ChatRefusal, DraftOf, RewriteChat, UsedDraft};
use crate::domain::model::state::generation_status::{Record, Step};
use crate::domain::model::state::message_types::{MessageKind, MessageType, StoryRow};
use crate::domain::model::state::swipe_state::SwipeState;
use crate::domain::model::state::event_record::EventRecord;
use crate::domain::model::tail::Tail;
use crate::domain::model::template::TemplateVars;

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
    TypedInputDraft,
}

impl Generation {
    pub fn kind(&self) -> Kind {
        match self {
            Self::Narration { .. } => Kind::Narration,
            Self::Impersonate { .. } => Kind::Impersonate,
            Self::Event(_) => Kind::Event,
            Self::TypedInputDraft => Kind::Draft,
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

    pub fn is_analysed(&self) -> bool {
        !matches!(self.generation, Generation::TypedInputDraft)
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
            Generation::TypedInputDraft => NewSwipe {
                message_type: MessageType::Input,
                kind: MessageKind::TypedInput,
                swipe: Swipe::new(text, Maker::Player, Self::without_context(start)),
            },
        }
    }

    fn without_context(start: &SwipeState) -> SwipeState {
        SwipeState {
            event_record: None,
            ..start.clone()
        }
    }
}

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

    pub fn message(&self) -> Message {
        Message::new(
            MessageType::Input,
            MessageKind::TypedInput,
            self.swipe.clone(),
        )
    }

    pub fn story_row(&self, id: u64) -> StoryRow {
        StoryRow::typed_input(id, self.swipe.text.clone())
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
    /// A Retry of the last model-written Message; the id is the last Message shown on the page.
    Retry(u64),
    /// A Retrigger of the Trigger the last Message holds. The id is the Message that
    /// the player's page showed as the last one.
    Retrigger(u64),
    /// A Draft of the last Message. `request` is the text the player typed, which joins
    /// the chat; `None` asks for another Draft of the last request of the chat.
    Rewrite {
        message: u64,
        request: Option<String>,
    },
    /// The use of a Draft of the chat of the last Message: it becomes a new Swipe.
    UseDraft { message: u64, draft: u64 },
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

/// The plan of a Job that writes the story: its Messages, Swipes and Options.
#[derive(Debug, Clone, PartialEq)]
pub struct StoryPlan {
    pub input: Option<String>,
    /// The text of the first order is this Draft, so the first generation makes no
    /// narrator call.
    pub draft: Option<UsedDraft>,
    pub first: Option<GenerationOrder>,
    pub options: OptionsRun,
}

/// The plan of a Draft Job: a Retry of the last Message with no save of the story.
#[derive(Debug, Clone, PartialEq)]
pub struct DraftOrder {
    /// The Message the Draft rewrites: the last one.
    pub message: u64,
    /// The view, the preset and the start state of a Retry of the Message.
    pub order: GenerationOrder,
    pub of: DraftOf,
    /// A new request, which the accept saves in its transaction.
    pub request: Option<String>,
}

#[derive(Debug, Clone, PartialEq)]
pub enum JobPlan {
    /// The Job writes the story.
    Story(StoryPlan),
    /// The Job writes a Draft and nothing of the story.
    Draft(DraftOrder),
}

#[derive(Debug, Clone, PartialEq)]
pub struct StoryEnd {
    pub tail: Option<Tail>,
    pub has_text: bool,
    pub chat: RewriteChat,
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

impl From<ChatRefusal> for PlanError {
    fn from(refusal: ChatRefusal) -> Self {
        Self::BadRequest(refusal.line().to_string())
    }
}

impl JobPlan {
    pub fn for_request(request: &JobRequest, story: StoryEnd) -> Result<Self, PlanError> {
        let StoryEnd {
            tail,
            has_text,
            chat,
        } = story;
        match request {
            JobRequest::Options if !has_text => Err(PlanError::BadRequest(
                "No scene to generate options for yet".to_string(),
            )),
            JobRequest::Options => Ok(Self::Story(StoryPlan {
                input: None,
                draft: None,
                first: None,
                options: OptionsRun::OnDemand,
            })),
            JobRequest::Retry(named) => {
                let tail =
                    tail.ok_or_else(|| PlanError::BadRequest("No input to retry".to_string()))?;
                Self::require_last(&tail, *named)?;
                Ok(Self::Story(Self::of_one(Self::redo(&tail)?, None)))
            }
            JobRequest::Retrigger(named) => {
                let bad_request = || PlanError::BadRequest("No event record available".to_string());
                let tail = tail.ok_or_else(bad_request)?;
                Self::require_last(&tail, *named)?;
                let record = tail.retrigger_record().ok_or_else(bad_request)?.clone();
                Ok(Self::Story(Self::of_one(
                    GenerationOrder::event_after(tail.current_at(), record),
                    None,
                )))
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
            JobRequest::Rewrite { message, request } => {
                let tail = Self::last_named(tail, *message)?;
                let request = match request {
                    Some(text) => Some(RewriteChat::check_request(text)?.to_string()),
                    None => {
                        chat.check_new_draft()?;
                        None
                    }
                };
                Ok(Self::Draft(DraftOrder {
                    message: tail.last.id,
                    order: Self::rewrite_order(&tail),
                    of: DraftOf::of(&tail.last.kind),
                    request,
                }))
            }
            JobRequest::UseDraft { message, draft } => {
                let tail = Self::last_named(tail, *message)?;
                let used = chat.check_use(*draft)?;
                Ok(Self::Story(StoryPlan {
                    draft: Some(UsedDraft {
                        id: used.id,
                        text: used.text.clone(),
                    }),
                    ..Self::of_one(Self::rewrite_order(&tail), None)
                }))
            }
        }
    }

    /// A story with no Message holds no Message that the request names, as a deleted
    /// Message does not.
    fn last_named(tail: Option<Tail>, named: u64) -> Result<Tail, PlanError> {
        let tail = tail.ok_or(PlanError::LastMessageChanged)?;
        Self::require_last(&tail, named)?;
        Ok(tail)
    }

    fn require_last(tail: &Tail, named: u64) -> Result<(), PlanError> {
        if tail.last.id == named {
            Ok(())
        } else {
            Err(PlanError::LastMessageChanged)
        }
    }

    /// A used Draft is on screen as soon as its text is saved, so its Job starts at the
    /// Quantifier and not at a narrator call.
    pub fn first_step(&self) -> Step {
        match self {
            Self::Draft(_) => Kind::Draft.step(),
            Self::Story(StoryPlan {
                first: Some(_),
                draft: Some(_),
                ..
            }) => Step::Quantifying,
            Self::Story(StoryPlan {
                first: Some(order), ..
            }) => order.kind().step(),
            Self::Story(StoryPlan { first: None, .. }) => Step::Options,
        }
    }

    /// The kind of the first generation; `None` for an Options run alone.
    pub fn first_kind(&self) -> Option<Kind> {
        match self {
            Self::Draft(_) => Some(Kind::Draft),
            Self::Story(plan) => plan.first.as_ref().map(GenerationOrder::kind),
        }
    }

    pub fn first_order(&self) -> Option<&GenerationOrder> {
        match self {
            Self::Draft(draft) => Some(&draft.order),
            Self::Story(plan) => plan.first.as_ref(),
        }
    }

    fn of_one(order: GenerationOrder, input: Option<String>) -> StoryPlan {
        StoryPlan {
            input,
            draft: None,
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
        Ok(Self::Story(Self::of_one(
            GenerationOrder::new_message_after(tail, generation),
            input,
        )))
    }

    fn rewrite_order(tail: &Tail) -> GenerationOrder {
        match Self::redo(tail) {
            Ok(order) => order,
            Err(_) => GenerationOrder {
                generation: Generation::TypedInputDraft,
                place: Place::NewSwipeOnLast,
                start: tail.start_at(),
            },
        }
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

    pub fn replace_user_placeholder(&mut self, request: &JobRequest, persona_name: &str) {
        match (self, request) {
            (Self::Story(story), JobRequest::Action(_)) => {
                if let Some(input) = story.input.as_mut() {
                    *input = TemplateVars::replace_user_placeholder(input, persona_name);
                }
            }
            (Self::Story(story), JobRequest::Guide(_)) => {
                if let Some(GenerationOrder {
                    generation: Generation::Narration { guide: Some(guide) },
                    ..
                }) = story.first.as_mut()
                {
                    *guide = TemplateVars::replace_user_placeholder(guide, persona_name);
                }
            }
            (Self::Story(story), JobRequest::Impersonate(Some(_))) => {
                if let Some(GenerationOrder {
                    generation:
                        Generation::Impersonate {
                            direction: Some(direction),
                        },
                    ..
                }) = story.first.as_mut()
                {
                    *direction = TemplateVars::replace_user_placeholder(direction, persona_name);
                }
            }
            (
                Self::Draft(draft),
                JobRequest::Rewrite {
                    request: Some(_), ..
                },
            ) => {
                if let Some(text) = draft.request.as_mut() {
                    *text = TemplateVars::replace_user_placeholder(text, persona_name);
                }
            }
            _ => {}
        }
    }
}
