//! [DOC: docs/diataxis/reference/game_flow.md]

use std::collections::{BTreeMap, BTreeSet};

use serde::{Deserialize, Serialize};

use crate::domain::model::objective::{CompletedObjective, Objective};

/// [TRIVIAL_ENUM]
/// Lifecycle state of one Objective inside a Swipe state.
#[derive(Debug, Clone, PartialEq, Eq, Serialize, Deserialize)]
#[serde(tag = "state", rename_all = "snake_case")]
pub enum ObjectiveState {
    Waiting,
    Current {
        narrations: u32,
        /// Message id where this Objective became current (`0` for opening Objectives).
        started_at: i64,
    },
    Done {
        /// Message id where this Objective became current, or `None` if it started done
        /// (a Scenario dependency) or completed directly from waiting.
        #[serde(default, skip_serializing_if = "Option::is_none")]
        started_at: Option<i64>,
        /// Message id where this Objective ended, or `None` if it started done in a Scenario.
        #[serde(default, skip_serializing_if = "Option::is_none")]
        ended_at: Option<i64>,
        /// Exact sentence quoted by the Objective check when it ended this Objective.
        #[serde(default, skip_serializing_if = "Option::is_none")]
        quote: Option<String>,
    },
    Skipped {
        #[serde(default, skip_serializing_if = "Option::is_none")]
        started_at: Option<i64>,
        ended_at: i64,
    },
}

impl ObjectiveState {
    pub fn is_current(&self) -> bool {
        matches!(self, Self::Current { .. })
    }

    pub fn is_ended(&self) -> bool {
        matches!(self, Self::Done { .. } | Self::Skipped { .. })
    }

    pub fn narrations(&self) -> Option<u32> {
        match self {
            Self::Current { narrations, .. } => Some(*narrations),
            Self::Waiting | Self::Done { .. } | Self::Skipped { .. } => None,
        }
    }

    pub fn started_at(&self) -> Option<i64> {
        match self {
            Self::Waiting => None,
            Self::Current { started_at, .. } => Some(*started_at),
            Self::Done { started_at, .. } | Self::Skipped { started_at, .. } => *started_at,
        }
    }

    pub fn ended_at(&self) -> Option<i64> {
        match self {
            Self::Waiting | Self::Current { .. } => None,
            Self::Done { ended_at, .. } => *ended_at,
            Self::Skipped { ended_at, .. } => Some(*ended_at),
        }
    }

    pub fn quote(&self) -> Option<&str> {
        match self {
            Self::Done { quote, .. } => quote.as_deref(),
            Self::Waiting | Self::Current { .. } | Self::Skipped { .. } => None,
        }
    }
}

/// Per-Objective lifecycle map stored in a Swipe state.
#[derive(Debug, Clone, PartialEq, Eq, Default, Serialize, Deserialize)]
#[serde(transparent)]
pub struct ObjectiveProgress(BTreeMap<String, ObjectiveState>);

impl ObjectiveProgress {
    pub fn none() -> &'static Self {
        static EMPTY: ObjectiveProgress = ObjectiveProgress(BTreeMap::new());
        &EMPTY
    }

    pub fn new() -> Self {
        Self(BTreeMap::new())
    }

    pub fn get(&self, key: &str) -> Option<&ObjectiveState> {
        self.0.get(key)
    }

    pub fn is_empty(&self) -> bool {
        self.0.is_empty()
    }

    pub fn iter(&self) -> impl Iterator<Item = (&str, &ObjectiveState)> {
        self.0.iter().map(|(key, state)| (key.as_str(), state))
    }

    pub fn insert(&mut self, key: String, state: ObjectiveState) {
        self.0.insert(key, state);
    }

    pub fn is_current(&self, key: &str) -> bool {
        self.0.get(key).is_some_and(ObjectiveState::is_current)
    }

    pub fn is_ended(&self, key: &str) -> bool {
        self.0.get(key).is_some_and(ObjectiveState::is_ended)
    }

    pub fn current_narrations(&self, key: &str) -> Option<u32> {
        self.0.get(key).and_then(ObjectiveState::narrations)
    }

    /// Starting state of a new Game at Message 0.
    /// Named Objectives start `Current` with their transitive `needs` `Done`; an empty
    /// list starts every Objective without `needs`.
    pub fn starting(objectives: &[Objective], named: &[String]) -> Self {
        let mut progress = Self::new();
        if objectives.is_empty() {
            return progress;
        }
        let by_key: BTreeMap<&str, &Objective> = objectives
            .iter()
            .map(|objective| (objective.key.as_str(), objective))
            .collect();

        let mut starting_current: BTreeSet<&str> = BTreeSet::new();
        for key in named {
            if let Some((&known_key, _)) = by_key.get_key_value(key.as_str()) {
                starting_current.insert(known_key);
            } else {
                tracing::warn!(
                    objective_key = %key,
                    reason = "missing_objective",
                    "Scenario starts at an Objective that the World lacks; ignoring"
                );
            }
        }
        if starting_current.is_empty() {
            for objective in objectives {
                if objective.needs.is_empty() {
                    starting_current.insert(objective.key.as_str());
                }
            }
        }

        let starting_done = Self::transitive_needs(objectives, starting_current.iter().copied());
        for objective in objectives {
            let key = objective.key.as_str();
            let state = if starting_current.contains(key) {
                ObjectiveState::Current {
                    narrations: 0,
                    started_at: 0,
                }
            } else if starting_done.contains(key) {
                ObjectiveState::Done {
                    started_at: None,
                    ended_at: None,
                    quote: None,
                }
            } else {
                ObjectiveState::Waiting
            };
            progress.insert(objective.key.clone(), state);
        }
        progress
    }

    /// Every `Current` Objective in the order of the World's list.
    pub fn current_objectives<'a>(&self, objectives: &'a [Objective]) -> Vec<&'a Objective> {
        objectives
            .iter()
            .filter(|objective| self.is_current(&objective.key))
            .collect()
    }

    /// Adds 1 to the Narration count of every `Current` Objective.
    pub fn count_narration(&mut self) {
        for state in self.0.values_mut() {
            if let ObjectiveState::Current { narrations, .. } = state {
                *narrations = narrations.saturating_add(1);
            }
        }
    }

    /// Marks unended `done` Objectives `Done` (with optional quote), skips their unended
    /// transitive `needs`, and promotes ready `Waiting` Objectives to `Current`.
    /// Unknown or already-ended keys are ignored with a warning.
    pub fn mark_done_and_promote<'a>(
        &mut self,
        objectives: &'a [Objective],
        done: &[CompletedObjective],
        current_message: i64,
    ) -> Vec<&'a Objective> {
        let mut seen: BTreeSet<&str> = BTreeSet::new();
        let valid_done: Vec<(&str, Option<String>)> = done
            .iter()
            .filter_map(|entry| {
                let exists = objectives
                    .iter()
                    .any(|objective| objective.key == entry.key);
                if !exists {
                    tracing::warn!(
                        objective_key = %entry.key,
                        reason = "missing_objective",
                        "Objective done key ignored: the World lacks this Objective"
                    );
                    return None;
                }
                if self.is_ended(&entry.key) {
                    tracing::warn!(
                        objective_key = %entry.key,
                        reason = "already_ended",
                        "Objective done key ignored: Objective already ended"
                    );
                    return None;
                }
                if !seen.insert(entry.key.as_str()) {
                    return None;
                }
                let quote = entry
                    .quote
                    .as_deref()
                    .map(str::trim)
                    .filter(|text| !text.is_empty())
                    .map(str::to_string);
                Some((entry.key.as_str(), quote))
            })
            .collect();

        // Mark all newly done Objectives before skipping dependencies so that completing
        // both a dependent and its dependency in the same apply leaves both `Done`.
        for (key, quote) in &valid_done {
            let quote = quote.clone();
            self.end_if_active(key, |started_at| ObjectiveState::Done {
                started_at,
                ended_at: Some(current_message),
                quote,
            });
        }

        let to_skip = Self::transitive_needs(objectives, valid_done.iter().map(|(key, _)| *key));
        for key in to_skip {
            self.end_if_active(key, |started_at| ObjectiveState::Skipped {
                started_at,
                ended_at: current_message,
            });
        }

        self.promote_ready(objectives, current_message)
    }

    fn end_if_active(&mut self, key: &str, make_state: impl FnOnce(Option<i64>) -> ObjectiveState) {
        if self.is_ended(key) {
            return;
        }
        let started_at = self.0.get(key).and_then(ObjectiveState::started_at);
        self.0.insert(key.to_string(), make_state(started_at));
    }

    fn promote_ready<'a>(
        &mut self,
        objectives: &'a [Objective],
        current_message: i64,
    ) -> Vec<&'a Objective> {
        let known: BTreeSet<&str> = objectives
            .iter()
            .map(|objective| objective.key.as_str())
            .collect();
        let mut promoted_keys: BTreeSet<&str> = BTreeSet::new();
        loop {
            let mut changed = false;
            for objective in objectives {
                let key = objective.key.as_str();
                if !matches!(self.0.get(key), Some(ObjectiveState::Waiting)) {
                    continue;
                }
                let all_needs_ended = objective
                    .needs
                    .iter()
                    .all(|needed| self.need_ended(key, needed, &known));
                if all_needs_ended {
                    self.0.insert(
                        objective.key.clone(),
                        ObjectiveState::Current {
                            narrations: 0,
                            started_at: current_message,
                        },
                    );
                    promoted_keys.insert(key);
                    changed = true;
                }
            }
            if !changed {
                break;
            }
        }
        objectives
            .iter()
            .filter(|objective| promoted_keys.contains(objective.key.as_str()))
            .collect()
    }

    fn need_ended(&self, objective_key: &str, needed: &str, known: &BTreeSet<&str>) -> bool {
        if !known.contains(needed) {
            tracing::warn!(
                objective_key = %objective_key,
                needed_key = %needed,
                reason = "missing_needed_objective",
                "Objective stays waiting: needs an Objective that the World lacks"
            );
            return false;
        }
        self.is_ended(needed)
    }

    /// Every Objective transitively listed in `needs` of `seeds`, excluding `seeds` themselves.
    /// Guarded with a visited set so malformed cyclic data cannot loop.
    fn transitive_needs<'a>(
        objectives: &'a [Objective],
        seeds: impl IntoIterator<Item = &'a str>,
    ) -> BTreeSet<&'a str> {
        let by_key: BTreeMap<&str, &Objective> = objectives
            .iter()
            .map(|objective| (objective.key.as_str(), objective))
            .collect();
        let seed_set: BTreeSet<&str> = seeds.into_iter().collect();
        let mut stack: Vec<&str> = seed_set.iter().copied().collect();
        let mut visited: BTreeSet<&str> = BTreeSet::new();
        while let Some(current) = stack.pop() {
            let Some(objective) = by_key.get(current) else {
                continue;
            };
            for needed in &objective.needs {
                let Some((&needed_key, _)) = by_key.get_key_value(needed.as_str()) else {
                    continue;
                };
                if visited.insert(needed_key) {
                    stack.push(needed_key);
                }
            }
        }
        visited.retain(|key| !seed_set.contains(key));
        visited
    }
}
