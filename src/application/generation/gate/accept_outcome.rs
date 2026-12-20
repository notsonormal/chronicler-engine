//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::application::errors::MissingRecord;
use crate::application::generation::gate::holder::AutoplayProgress;
use crate::application::generation::gate::job_writer::JobWriter;
use crate::domain::model::game::GameSettings;
use crate::domain::model::generation::{JobPlan, JobRequest};
use crate::domain::model::state::generation_status::GenerationFailure;
use crate::domain::model::tail::LastMessageRefusal;

#[derive(Debug, Clone, PartialEq)]
pub enum NotAccepted {
    /// The Game is busy: `409` "Still thinking...".
    StillThinking,
    /// The Message that the request names is no longer the last one: `409`.
    LastMessageChanged,
    /// The Game that the request names is no longer the active Game: `409`.
    GameChanged,
    /// A record that the request named does not exist: `400`.
    NotFound(MissingRecord),
    /// The request itself is wrong: `400`, with the reason line.
    BadRequest(String),
    /// The request could not run: `500`, carrying the failure's own line. The accept wrote
    /// the Game's failure line from the same failure, so the answer and the status agree.
    Failed(GenerationFailure),
}

impl From<LastMessageRefusal> for NotAccepted {
    fn from(refusal: LastMessageRefusal) -> Self {
        match refusal.bad_request_line() {
            Some(line) => Self::BadRequest(line.to_string()),
            None => Self::LastMessageChanged,
        }
    }
}

impl NotAccepted {
    pub fn line(&self) -> String {
        match self {
            Self::StillThinking => "Still thinking...".to_string(),
            Self::LastMessageChanged => {
                "The page showed a Message that is no longer the last one.".to_string()
            }
            Self::GameChanged => "The request named a Game that is no longer active.".to_string(),
            Self::NotFound(record) => record.to_string(),
            Self::BadRequest(line) => line.clone(),
            Self::Failed(failure) => failure.line(),
        }
    }
}

#[derive(Debug, Clone, PartialEq)]
pub enum Decision {
    /// The run goes on: this request becomes its next Job.
    Next(AutoplayProgress, JobRequest),
    /// The Autoplay run is over: the gate removes the holder.
    Finish(AutoplayProgress),
}

pub enum AutoplayAccept {
    /// The Job runs, and the holder keeps this progress.
    Accepted(Box<AcceptedJob>, AutoplayProgress),
    /// The loop decided to finish: the holder is gone.
    Finished(AutoplayProgress),
    /// The holder of the Game is gone or holds another run's id: a stop, a reset or
    /// a delete ended the run. Nothing is written.
    Ended,
    /// The failure line is written when the outcome is `Failed`. A plan error or a failed
    /// story read removed the holder; a refusal because the run's own Job is still in
    /// flight leaves it for `end_autoplay`.
    NotAccepted(NotAccepted),
}

pub struct AcceptedJob {
    pub writer: JobWriter,
    pub plan: JobPlan,
    /// The settings of the Game, read in the hold of the accept. The Job keeps them to its end.
    pub settings: GameSettings,
}
