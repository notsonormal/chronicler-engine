//! [DOC: docs/diataxis/reference/narrative/agent_system.md]

use crate::domain::model::objective::Objective;
use crate::domain::model::state::objective_progress::ObjectiveProgress;
use crate::domain::model::template::TemplateVars;

/// Returns every Objective that has not ended (`Waiting` or `Current`) and defines a
/// non-blank `done_when` sentence.
pub fn askable_objectives<'a>(
    objectives: &'a [Objective],
    progress: &ObjectiveProgress,
) -> Vec<&'a Objective> {
    objectives
        .iter()
        .filter(|objective| {
            let has_done_when = objective
                .done_when
                .as_deref()
                .is_some_and(|sentence| !sentence.trim().is_empty());
            has_done_when && !progress.is_ended(&objective.key)
        })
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
         For each Objective below, decide whether the story prose above shows that its `done_when` outcome has already happened.\n\
         Something planned, promised, attempted, threatened, or still under way has NOT happened.\n\
         For each Objective you mark `true`, quote the exact sentence from the story that shows the outcome happened.\n\n\
         Objectives to check:\n\
         {list}\n\n\
         Respond ONLY with a JSON array of objects, one for each listed Objective:\n\
         [{{\"key\": \"<objective_key>\", \"done\": true|false, \"quote\": \"<exact sentence from the story>\"}}]\n\
         </ObjectiveCheck>"
    )
}
