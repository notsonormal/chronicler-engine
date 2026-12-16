//! [DOC: docs/diataxis/reference/game_flow.md]

use chrono::{DateTime, Utc};

use crate::domain::model::agent::Kind;
use crate::domain::model::message::{Maker, Message, Swipe, SwipeAt};
use crate::domain::model::prompt_preset::PresetType;
use crate::domain::model::rewrite::{ChatRefusal, DraftOf, RewriteChat, UsedDraft};
use crate::domain::model::state::generation_status::{Record, Step};
use crate::domain::model::state::message_types::{MessageKind, MessageType, StoryRow};
use crate::domain::model::state::movement::ChosenRoom;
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
    Event(Box<EventRecord>),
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
    pub chosen_room: Option<Box<ChosenRoom>>,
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
            chosen_room: None,
        }
    }

    pub fn event_after(saved: SwipeAt, record: EventRecord) -> Self {
        Self {
            generation: Generation::Event(Box::new(record)),
            place: Place::NewMessage,
            start: saved,
            chosen_room: None,
        }
    }

    pub fn write(&self, text: String, start: &SwipeState) -> NewSwipe {
        match &self.generation {
            Generation::Narration { guide } => NewSwipe {
                message_type: MessageType::Narration,
                kind: MessageKind::Narration,
                swipe: Swipe {
                    guide_text: guide.clone(),
                    ..Swipe::new(text, Maker::Narrator, self.base_state(start))
                },
            },
            Generation::Impersonate { direction } => NewSwipe {
                message_type: MessageType::Input,
                kind: MessageKind::ImpersonateInput,
                swipe: Swipe {
                    impersonated: true,
                    impersonate_direction: direction.clone(),
                    ..Swipe::new(text, Maker::Player, self.base_state(start))
                },
            },
            Generation::Event(record) => {
                let mut state = self.base_state(start);
                if !record.trigger.trigger_repeat {
                    state.encounters.mark_trigger_fired(
                        &record.trigger.character_id,
                        record.trigger.trigger_idx,
                    );
                }
                NewSwipe {
                    message_type: MessageType::Narration,
                    kind: MessageKind::EventNarration((**record).clone()),
                    swipe: Swipe {
                        event_header: Some(record.header_name.clone()),
                        ..Swipe::new(text, Maker::Narrator, state)
                    },
                }
            }
            Generation::TypedInputDraft => NewSwipe {
                message_type: MessageType::Input,
                kind: MessageKind::TypedInput,
                swipe: Swipe::new(text, Maker::Player, self.base_state(start)),
            },
        }
    }

    /// A new Message starts fresh from the previous Message's Room, so it clears the
    /// player-chosen flag; a new Swipe on the last Message keeps it so consecutive
    /// Retries or Rewrites stay in the Room the player chose.
    fn base_state(&self, start: &SwipeState) -> SwipeState {
        let mut state = SwipeState {
            event_record: None,
            ..start.clone()
        };
        if self.place == Place::NewMessage {
            state.movement.player_chosen_room = false;
        }
        state
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct PendingRow {
    pub text: String,
    pub timestamp: DateTime<Utc>,
}

impl PendingRow {
    pub fn new(text: impl Into<String>) -> Self {
        Self {
            text: text.into(),
            timestamp: Utc::now(),
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct PendingInput {
    swipe: Swipe,
    timestamp: DateTime<Utc>,
}

impl PendingInput {
    pub fn new(pending: &PendingRow, start: &SwipeState) -> Self {
        let mut state = start.clone();
        state.movement.player_chosen_room = false;
        Self {
            swipe: Swipe::new(&pending.text, Maker::Player, state),
            timestamp: pending.timestamp,
        }
    }

    pub fn message(&self) -> Message {
        Message::new_at(
            MessageType::Input,
            MessageKind::TypedInput,
            self.swipe.clone(),
            self.timestamp,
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
    /// `/options`: the Options run alone. The optional payload steers them.
    Options(Option<String>),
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
    pub fn with_user_placeholder_replaced(self, persona_name: &str) -> Self {
        let replace = |text: &str| TemplateVars::replace_user_placeholder(text, persona_name);
        match self {
            Self::Action(text) => Self::Action(replace(&text)),
            Self::Guide(text) => Self::Guide(replace(&text)),
            Self::Impersonate(direction) => Self::Impersonate(direction.as_deref().map(replace)),
            Self::Options(direction) => Self::Options(direction.as_deref().map(replace)),
            Self::Rewrite { message, request } => Self::Rewrite {
                message,
                request: request.as_deref().map(replace),
            },
            other => other,
        }
    }

    /// An unanswered Input is answered first. Then the first offered Option goes in as an
    /// ordinary Action, as the dashboard sends it on a click; with no Option offered,
    /// the Persona is impersonated.
    pub fn next_in_autoplay(story: &StoryEnd) -> Self {
        match (&story.tail, story.offered_options.first()) {
            (Some(tail), _) if tail.awaits_narration() => Self::Action(String::new()),
            (_, Some(first_option)) => Self::Action(first_option.clone()),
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

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum OptionsRun {
    /// The run follows the Job's last Narration, when the toggle is on.
    AfterNarration,
    /// The run is the whole Job: `/options`, with an optional steering direction.
    OnDemand(Option<String>),
}

impl OptionsRun {
    pub fn follows(&self, narration_saved: bool, entry_moved: bool) -> bool {
        match self {
            Self::OnDemand(_) => true,
            Self::AfterNarration => narration_saved && !entry_moved,
        }
    }

    pub fn is_after_narration(&self) -> bool {
        matches!(self, Self::AfterNarration)
    }

    pub fn direction(&self) -> Option<&str> {
        match self {
            Self::OnDemand(direction) => direction.as_deref(),
            Self::AfterNarration => None,
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub struct StoryPlan {
    pub input: Option<PendingRow>,
    /// The text of the first order is this Draft, so the first generation makes no
    /// narrator call.
    pub draft: Option<UsedDraft>,
    pub first: Option<GenerationOrder>,
    pub options: OptionsRun,
}

#[derive(Debug, Clone, PartialEq)]
pub struct DraftOrder {
    pub message: u64,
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
    /// The raw text of the Options that the dock offers for the last Narration.
    pub offered_options: Vec<String>,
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
            offered_options: _,
        } = story;
        match request {
            JobRequest::Options(_) if !has_text => Err(PlanError::BadRequest(
                "No scene to generate options for yet".to_string(),
            )),
            JobRequest::Options(direction) => Ok(Self::Story(StoryPlan {
                input: None,
                draft: None,
                first: None,
                options: OptionsRun::OnDemand(direction.clone()),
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
                let input = (!text.is_empty()).then(|| PendingRow::new(text));
                Self::narration_like(tail.as_ref(), Generation::Narration { guide: None }, input)
            }
            JobRequest::Guide(guide) if guide.trim().is_empty() => Err(PlanError::BadRequest(
                "Enter a direction after /guide".to_string(),
            )),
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

    fn of_one(order: GenerationOrder, input: Option<PendingRow>) -> StoryPlan {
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
        input: Option<PendingRow>,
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
                chosen_room: tail.chosen_room().map(Box::new),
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
            MessageKind::EventNarration(record) => Generation::Event(Box::new(record.clone())),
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
            chosen_room: tail.chosen_room().map(Box::new),
        })
    }
}
