//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use std::collections::HashMap;

use crate::domain::model::objective::Objective;
use crate::domain::model::state::objective_progress::{ObjectiveProgress, ObjectiveState};
use crate::domain::model::template::TemplateVars;

fn is_done_when_askable(objective: &Objective) -> bool {
    objective.done_by.is_none()
        && objective
            .done_when
            .as_deref()
            .is_some_and(|sentence| !sentence.trim().is_empty())
}

fn dependency_ready(
    needed_key: &str,
    by_key: &HashMap<&str, &Objective>,
    progress: &ObjectiveProgress,
) -> bool {
    let Some(needed_objective) = by_key.get(needed_key) else {
        return false;
    };
    match progress.get(needed_key) {
        Some(state) if state.is_ended() => true,
        Some(ObjectiveState::Current { .. }) => is_done_when_askable(needed_objective),
        _ => false,
    }
}

fn is_askable_objective(
    objective: &Objective,
    by_key: &HashMap<&str, &Objective>,
    progress: &ObjectiveProgress,
) -> bool {
    if !is_done_when_askable(objective) {
        return false;
    }
    match progress.get(&objective.key) {
        Some(ObjectiveState::Current { .. }) => true,
        Some(ObjectiveState::Waiting) => {
            !objective.needs.is_empty()
                && objective
                    .needs
                    .iter()
                    .all(|needed| dependency_ready(needed, by_key, progress))
        }
        _ => false,
    }
}

/// Returns every Objective on the active frontier that the Objective check may ask about,
/// in World order.
pub fn askable_objectives<'a>(
    objectives: &'a [Objective],
    progress: &ObjectiveProgress,
) -> Vec<&'a Objective> {
    let by_key: HashMap<&str, &Objective> = objectives
        .iter()
        .map(|objective| (objective.key.as_str(), objective))
        .collect();

    objectives
        .iter()
        .filter(|objective| is_askable_objective(objective, &by_key, progress))
        .collect()
}

pub fn build_objective_check_question(objectives: &[&Objective], vars: &TemplateVars) -> String {
    let list = objectives
        .iter()
        .map(|objective| {
            let done_when = vars.render(objective.done_when.as_deref().unwrap_or_default().trim());
            format!("- key: \"{}\"\n  done_when: {}", objective.key, done_when)
        })
        .collect::<Vec<_>>()
        .join("\n");

    format!(
        "<ObjectiveCheck>\n\
         For each Objective below, decide whether the story prose above (especially recent Messages and <LatestMessage>) shows that its `done_when` outcome has already happened.\n\
         Something planned, promised, attempted, threatened, guessed, refused, or still under way has NOT happened. Do not use a passing mention from many Messages earlier or an unrelated substitute or side track when an Objective names a concrete target.\n\
         For each Objective you mark `true`, quote the exact sentence from the story that shows the outcome happened.\n\n\
         Objectives to check:\n\
         {list}\n\n\
         Respond ONLY with a JSON array of objects, one for each listed Objective:\n\
         [{{\"key\": \"<objective_key>\", \"done\": true|false, \"quote\": \"<exact sentence from the story>\"}}]\n\
         </ObjectiveCheck>"
    )
}
