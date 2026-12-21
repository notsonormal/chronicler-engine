//! [DOC: docs/diataxis/reference/narrative/prompt_system.md]

use std::collections::BTreeSet;

use crate::application::prompting::builders::sections::{
    render_objective_ended, render_objective_started, OBJECTIVE_POST_CUT_HEADER,
    OBJECTIVE_STARTED_HEADER,
};
use crate::domain::model::lorebook::LoadedEntryKey;
use crate::domain::model::objective::Objective;
use crate::domain::model::state::message_types::StoryRow;
use crate::domain::model::state::objective_progress::{ObjectiveProgress, ObjectiveState};
use crate::domain::model::template::TemplateVars;
use crate::domain::model::world::WorldCard;

pub(crate) struct ObjectiveStreamPlacements {
    pub at_opening: Vec<String>,
    pub post_cut: Vec<String>,
    pub per_kept: Vec<String>,
    pub prompted_entries: BTreeSet<LoadedEntryKey>,
}

pub(crate) struct ObjectiveStreamPlacer<'a> {
    pub world: &'a WorldCard,
    pub history: &'a [StoryRow],
    pub progress: &'a ObjectiveProgress,
    pub template_vars: &'a TemplateVars,
}

struct StreamAccumulator {
    at_opening: Vec<String>,
    post_cut: Vec<String>,
    per_kept_ends: Vec<Vec<String>>,
    per_kept_starts: Vec<Vec<String>>,
    prompted_entries: BTreeSet<LoadedEntryKey>,
}

struct StartPlacement<'a> {
    started_at: i64,
    start_target: Option<usize>,
    end_target: Option<usize>,
    end_status: Option<&'a str>,
    kept_from: usize,
    first_kept: Option<u64>,
}

impl ObjectiveStreamPlacer<'_> {
    pub(crate) fn resolve(
        &self,
        kept_from: usize,
        first_kept: Option<u64>,
    ) -> ObjectiveStreamPlacements {
        let kept_rows = &self.history[kept_from..];
        let mut acc = StreamAccumulator {
            at_opening: Vec::new(),
            post_cut: Vec::new(),
            per_kept_ends: vec![Vec::new(); kept_rows.len()],
            per_kept_starts: vec![Vec::new(); kept_rows.len()],
            prompted_entries: BTreeSet::new(),
        };

        for objective in &self.world.objectives {
            let Some(state) = self.progress.get(&objective.key) else {
                continue;
            };
            self.place_objective(objective, state, kept_from, first_kept, kept_rows, &mut acc);
        }

        let per_kept = acc
            .per_kept_ends
            .into_iter()
            .zip(acc.per_kept_starts)
            .map(|(mut ends, starts)| {
                ends.extend(starts);
                ends.join("\n")
            })
            .collect();

        ObjectiveStreamPlacements {
            at_opening: acc.at_opening,
            post_cut: acc.post_cut,
            per_kept,
            prompted_entries: acc.prompted_entries,
        }
    }

    fn place_objective(
        &self,
        objective: &Objective,
        state: &ObjectiveState,
        kept_from: usize,
        first_kept: Option<u64>,
        kept_rows: &[StoryRow],
        acc: &mut StreamAccumulator,
    ) {
        let end_status = match state {
            ObjectiveState::Waiting | ObjectiveState::Current { .. } => None,
            ObjectiveState::Done { .. } => Some("done"),
            ObjectiveState::Skipped { .. } => Some("skipped"),
        };
        let start_target = state
            .started_at()
            .and_then(|at| Self::anchor_for(at, first_kept, kept_rows));
        let end_target = state
            .ended_at()
            .and_then(|at| Self::anchor_for(at, first_kept, kept_rows));

        if let Some(started_at) = state.started_at() {
            let ended_same_anchor = self.place_start(
                objective,
                state,
                StartPlacement {
                    started_at,
                    start_target,
                    end_target,
                    end_status,
                    kept_from,
                    first_kept,
                },
                acc,
            );
            if ended_same_anchor {
                return;
            }
        }

        if let (Some(pos), Some(status)) = (end_target, end_status) {
            acc.per_kept_ends[pos].push(render_objective_ended(&objective.key, status));
        }
    }

    fn place_start(
        &self,
        objective: &Objective,
        state: &ObjectiveState,
        placement: StartPlacement<'_>,
        acc: &mut StreamAccumulator,
    ) -> bool {
        if let Some(pos) = placement.start_target {
            let block = self.render_and_record_start(objective, OBJECTIVE_STARTED_HEADER, acc);
            acc.per_kept_starts[pos].push(block);
            // A same-anchor end goes after `<ObjectiveStarted>` because `per_kept_ends` precedes `per_kept_starts`.
            if placement.end_target == Some(pos) {
                if let Some(status) = placement.end_status {
                    acc.per_kept_starts[pos].push(render_objective_ended(&objective.key, status));
                }
                return true;
            }
            return false;
        }
        if placement
            .first_kept
            .is_some_and(|fk| placement.started_at >= fk as i64)
        {
            return false;
        }
        if placement.kept_from == 0 {
            let block = self.render_and_record_start(objective, OBJECTIVE_STARTED_HEADER, acc);
            acc.at_opening.push(block);
        } else if state.is_current() && self.has_keyed_material(objective) {
            let block = self.render_and_record_start(objective, OBJECTIVE_POST_CUT_HEADER, acc);
            acc.post_cut.push(block);
        }
        false
    }

    fn render_and_record_start(
        &self,
        objective: &Objective,
        header: &str,
        acc: &mut StreamAccumulator,
    ) -> String {
        let (block, keys) =
            render_objective_started(self.world, objective, header, self.template_vars);
        acc.prompted_entries.extend(keys);
        block
    }

    fn anchor_for(
        at_message: i64,
        first_kept: Option<u64>,
        kept_rows: &[StoryRow],
    ) -> Option<usize> {
        let fk = first_kept?;
        if at_message < fk as i64 {
            return None;
        }
        kept_rows
            .iter()
            .position(|row| row.id as i64 >= at_message)
            .or_else(|| kept_rows.len().checked_sub(1))
    }

    fn has_keyed_material(&self, objective: &Objective) -> bool {
        objective.material.iter().any(|lore_key| {
            self.world
                .lorebook
                .is_keyed_entry(&LoadedEntryKey::Lore(lore_key.clone()))
        })
    }
}
