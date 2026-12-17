//! [DOC: docs/diataxis/reference/game_flow.md]

use crate::application::generation::gate::game_writer::GameWriter;
use crate::application::generation::gate::holder::{
    AutoplayProgress, AutoplayRunId, Holder, Holders, JobEntry, JobHolder,
};
use crate::application::generation::gate::job_writer::JobWriter;
use crate::application::generation::gate::accept_outcome::{
    AcceptedJob, AutoplayAccept, Decision, NotAccepted,
};
use crate::application::generation::gate::registry::TxOpener;
use crate::domain::model::game::{Game, GameId};
use crate::domain::model::generation::{DraftOrder, JobPlan, JobRequest, StoryEnd};
use crate::domain::model::state::generation_status::Record;

impl GameWriter {
    fn allows_during_send_free(request: &JobRequest) -> bool {
        matches!(
            request,
            JobRequest::Action(_)
                | JobRequest::Guide(_)
                | JobRequest::Impersonate(_)
                | JobRequest::Options(_)
        )
    }

    fn check_accept_slot(
        holders: &Holders,
        game: GameId,
        request: &JobRequest,
    ) -> Result<(), NotAccepted> {
        match holders.get(&game) {
            None => Ok(()),
            Some(Holder::Job(job_holder))
                if Self::allows_during_send_free(request)
                    && match job_holder {
                        JobHolder::Active { entry, .. } => entry.progress.send_free,
                        JobHolder::TailOnly(_) => true,
                    } =>
            {
                Ok(())
            }
            Some(_) => Err(NotAccepted::StillThinking),
        }
    }

    pub fn accept(&self, game: GameId, request: JobRequest) -> Result<AcceptedJob, NotAccepted> {
        self.hold(|holders, opener| {
            Self::check_accept_slot(holders, game, &request)?;
            let job_id = self.next_job_id();
            let story = self.story_end_or_not_accepted(game, opener)?;
            let is_options = matches!(request, JobRequest::Options(_));
            let plan = self.plan_and_start(opener, game, story, request)?;
            let mut tail = match holders.remove(&game) {
                Some(Holder::Job(JobHolder::Active { entry, mut tail })) => {
                    tail.push(entry.into_tail());
                    tail
                }
                Some(Holder::Job(JobHolder::TailOnly(tail))) => tail.into_vec(),
                _ => Vec::new(),
            };
            if is_options {
                for entry in &mut tail {
                    entry.can_write_options = false;
                }
            }
            holders.insert(
                game,
                Holder::Job(JobHolder::Active {
                    entry: JobEntry::of_plan(job_id, &plan),
                    tail,
                }),
            );
            Ok(self.accepted(game, job_id, plan))
        })
    }

    /// `decide` runs under the registry hold, so it must not call `GameWriter`.
    pub fn accept_for_autoplay(
        &self,
        game: GameId,
        run: AutoplayRunId,
        decide: impl FnOnce(&StoryEnd, &[String]) -> Decision,
    ) -> AutoplayAccept {
        self.hold(|holders, opener| {
            let between_jobs = holders
                .get(&game)
                .filter(|holder| holder.is_autoplay_run(run))
                .map(|holder| holder.active_job().is_none());
            match between_jobs {
                None => return AutoplayAccept::Ended,
                // The loop asks for its next Job only after its last Job ended, so this is a
                // guard against a caller that breaks that order. It keeps the holder.
                Some(false) => return AutoplayAccept::NotAccepted(NotAccepted::StillThinking),
                Some(true) => {}
            }
            let accepted = self.accept_in_autoplay_hold(holders, opener, game, run, decide);
            if matches!(accepted, AutoplayAccept::NotAccepted(_)) {
                holders.remove(&game);
            }
            accepted
        })
    }

    fn accept_in_autoplay_hold(
        &self,
        holders: &mut Holders,
        opener: &TxOpener,
        game: GameId,
        run: AutoplayRunId,
        decide: impl FnOnce(&StoryEnd, &[String]) -> Decision,
    ) -> AutoplayAccept {
        let job_id = self.next_job_id();
        let story = match self.story_end_or_not_accepted(game, opener) {
            Ok(story) => story,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        let offered = match self.dock_of(game) {
            Ok(dock) => dock.offered,
            Err(error) => {
                return AutoplayAccept::NotAccepted(self.unreadable(
                    game,
                    Record::Story,
                    &error,
                    opener,
                ));
            }
        };
        let (progress, request) = match decide(&story, &offered) {
            Decision::Finish(progress) => {
                holders.remove(&game);
                return AutoplayAccept::Finished(progress);
            }
            Decision::Next(progress, request) => (progress, request),
        };
        let plan = match self.plan_and_start(opener, game, story, request) {
            Ok(plan) => plan,
            Err(not_accepted) => return AutoplayAccept::NotAccepted(not_accepted),
        };
        holders.insert(
            game,
            Holder::Autoplay {
                run,
                progress,
                job: Some(JobEntry::of_plan(job_id, &plan)),
            },
        );
        AutoplayAccept::Accepted(Box::new(self.accepted(game, job_id, plan)), progress)
    }

    fn plan_and_start(
        &self,
        opener: &TxOpener,
        game: GameId,
        story: StoryEnd,
        request: JobRequest,
    ) -> Result<JobPlan, NotAccepted> {
        let row = self.require_game_and_persona(game, opener)?;
        let request = request.with_user_placeholder_replaced(&row.persona_name);
        let plan = JobPlan::for_request(&request, story)
            .map_err(|plan_error| self.plan_refused(game, plan_error, opener))?;
        self.require_start_state(game, &plan, opener)?;
        self.accept_in_tx(game, &plan, opener)?;
        Ok(plan)
    }

    fn accepted(&self, game: GameId, job_id: u64, plan: JobPlan) -> AcceptedJob {
        AcceptedJob {
            writer: JobWriter {
                writer: self.clone(),
                game,
                id: job_id,
            },
            plan,
        }
    }

    pub fn reserve_for_autoplay(
        &self,
        game: GameId,
        progress: AutoplayProgress,
    ) -> Result<AutoplayRunId, NotAccepted> {
        let run = self.next_autoplay_run_id();
        self.hold(|holders, _opener| {
            Self::require_idle(holders, game)?;
            holders.insert(
                game,
                Holder::Autoplay {
                    run,
                    progress,
                    job: None,
                },
            );
            Ok(run)
        })
    }

    pub fn end_autoplay(&self, game: GameId, run: AutoplayRunId) {
        self.hold(|holders, _opener| {
            if holders
                .get(&game)
                .is_some_and(|holder| holder.is_autoplay_run(run))
            {
                holders.remove(&game);
            }
        });
    }

    fn require_game_and_persona(
        &self,
        game: GameId,
        opener: &TxOpener,
    ) -> Result<Game, NotAccepted> {
        let row = match self.storage.get_game(game.0) {
            Ok(Some(row)) => row,
            Ok(None) => return Err(self.missing(game, Record::Game, opener)),
            Err(error) => return Err(self.unreadable(game, Record::Game, &error, opener)),
        };
        if let Err(error) = self.storage.require_persona(&row.persona_key) {
            return Err(self.unreadable(game, Record::Persona, &error, opener));
        }
        Ok(row)
    }

    fn require_start_state(
        &self,
        game: GameId,
        plan: &JobPlan,
        opener: &TxOpener,
    ) -> Result<(), NotAccepted> {
        let Some(order) = plan.first_order() else {
            return Ok(());
        };
        match self.storage.stories().swipe_state(game, order.start) {
            Ok(Some(_)) => Ok(()),
            Ok(None) => Err(self.missing(game, Record::StartState, opener)),
            Err(error) => Err(self.unreadable(game, Record::StartState, &error, opener)),
        }
    }

    fn accept_in_tx(
        &self,
        game: GameId,
        plan: &JobPlan,
        opener: &TxOpener,
    ) -> Result<(), NotAccepted> {
        opener
            .open(game, |tx| {
                tx.set_game_failure(None)?;
                if let JobPlan::Draft(DraftOrder {
                    message,
                    request: Some(text),
                    ..
                }) = plan
                {
                    tx.add_rewrite_request(*message, text)?;
                }
                Ok(())
            })
            .map_err(|error| self.save_failed(game, &error, opener))
    }
}
