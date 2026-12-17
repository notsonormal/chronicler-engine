//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

use crate::domain::model::trigger::{ComparisonOperator, Trigger};

/// A reason a Trigger never fires: it names a Character or a Room that its World lacks.
pub struct TriggerFlagView {
    pub kind_label: &'static str,
    pub missing_key: String,
    pub place_label: &'static str,
}

impl TriggerFlagView {
    /// The flags of `trigger`, with the Character first. `has_character` and `has_room` tell
    /// whether the World of the Trigger holds that Character or Room.
    pub fn for_trigger(
        trigger: &Trigger,
        has_character: impl Fn(&str) -> bool,
        has_room: impl Fn(&str) -> bool,
    ) -> Vec<Self> {
        let mut flags = Vec::new();
        if let Some(character_id) = trigger.character_id.as_deref()
            && !has_character(character_id)
        {
            flags.push(Self {
                kind_label: "Character",
                missing_key: character_id.to_string(),
                place_label: "is not in this World",
            });
        }
        if let Some(room_id) = trigger.room_id.as_deref()
            && !has_room(room_id)
        {
            flags.push(Self {
                kind_label: "Room",
                missing_key: room_id.to_string(),
                place_label: "is not on this World’s map",
            });
        }
        flags
    }
}

/// How one `ComparisonOperator` reads in the Trigger form and in a Trigger sentence.
pub struct OperatorWords {
    pub operator: ComparisonOperator,
    pub form_value: &'static str,
    pub phrase: &'static str,
}

const EQ_WORDS: OperatorWords = OperatorWords {
    operator: ComparisonOperator::Eq,
    form_value: "Eq",
    phrase: "exactly",
};
const LT_WORDS: OperatorWords = OperatorWords {
    operator: ComparisonOperator::Lt,
    form_value: "Lt",
    phrase: "fewer than",
};
const GTE_WORDS: OperatorWords = OperatorWords {
    operator: ComparisonOperator::Gte,
    form_value: "Gte",
    phrase: "at least",
};

/// Every operator, in the order of the form's select.
pub const OPERATOR_WORDS: [OperatorWords; 3] = [EQ_WORDS, LT_WORDS, GTE_WORDS];

fn phrase_of(operator: ComparisonOperator) -> &'static str {
    match operator {
        ComparisonOperator::Eq => EQ_WORDS.phrase,
        ComparisonOperator::Lt => LT_WORDS.phrase,
        ComparisonOperator::Gte => GTE_WORDS.phrase,
    }
}

pub fn operator_from_form_value(value: &str) -> Option<ComparisonOperator> {
    OPERATOR_WORDS
        .iter()
        .find(|words| words.form_value == value)
        .map(|words| words.operator)
}

/// The condition of a Trigger sentence. An exact count reads as the plain count.
pub fn comparison_text(operator: ComparisonOperator, times: &str) -> String {
    match operator {
        ComparisonOperator::Eq => times.to_string(),
        _ => format!("{} {times}", phrase_of(operator)),
    }
}
