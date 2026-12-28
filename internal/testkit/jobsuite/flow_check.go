package jobsuite

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

var doorOpened = []story.CompletedObjective{{Key: "open_door", Quote: "The door swings open."}}

// DoneIs asserts the Objectives that the saved reading of the Message at index i ended by the
// Objective check.
func (c *check) DoneIs(g jobspec.GameID, i int, want []story.CompletedObjective) {
	c.T.Helper()
	snap := c.Store.Peek(g)
	if !snap.Analysed(i) {
		c.T.Errorf("Message %d of %s holds no reading", i, g)
	}
	if got := snap.Done(i); !slices.Equal(got, want) {
		c.T.Errorf("Message %d of %s: done %v, want %v", i, g, got, want)
	}
}

// bothHeld sends an Action and leaves the Quantifier and the Objective check waiting.
func (c *check) bothHeld() (quantifier, objective *Held) {
	c.T.Helper()
	c.HoldNext(jobspec.RoleQuantifier)
	c.HoldNext(jobspec.RoleObjectiveCheck)
	c.SendTyped("go")
	c.Thinking(c.A(), jobspec.StepQuantify, jobspec.LabelQuantifier)
	return c.Held(jobspec.RoleQuantifier), c.Held(jobspec.RoleObjectiveCheck)
}

// stillWaiting asserts that the Job waits for the other call with nothing of the reading saved.
func (c *check) stillWaiting() {
	c.T.Helper()
	c.Settle()
	c.Thinking(c.A(), jobspec.StepQuantify, jobspec.LabelQuantifier)
	if c.Store.Peek(c.A()).Analysed(2) {
		c.T.Errorf("the reading is saved while one of its calls still waits")
	}
}

// reportedFailed asserts what the step that saved the reading reported about the two calls.
func (c *check) reportedFailed(quantifier, objective bool) {
	c.T.Helper()
	fields, ok := c.LastStep(jobspec.ActQuantifyOk)
	if !ok {
		c.T.Fatal("the Engine reported no saved reading")
	}
	if got := fields[jobspec.FieldDegraded]; got != quantifier {
		c.T.Errorf("%s = %v, want %v", jobspec.FieldDegraded, got, quantifier)
	}
	if got := fields[jobspec.FieldCheckFailed]; got != objective {
		c.T.Errorf("%s = %v, want %v", jobspec.FieldCheckFailed, got, objective)
	}
}

func checkScenarios() []scenario {
	done := Answer{Done: doorOpened}
	return []scenario{
		{Name: "the_objective_check_answers_before_the_quantifier", Covers: "R4", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			objective.Answer(done)
			c.stillWaiting()
			quantifier.Default()
			c.Settle()
			c.DoneIs(g, 2, doorOpened)
			if got := c.Store.Peek(g).Room(2); got != "hall" {
				c.T.Errorf("room %q, want hall", got)
			}
			c.Idle(g)
		}},
		{Name: "the_quantifier_answers_before_the_objective_check", Covers: "R4", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			quantifier.Default()
			c.stillWaiting()
			objective.Answer(done)
			c.Settle()
			c.DoneIs(g, 2, doorOpened)
			if got := c.Store.Peek(g).Room(2); got != "hall" {
				c.T.Errorf("room %q, want hall", got)
			}
			c.reportedFailed(false, false)
			c.Idle(g)
		}},
		{Name: "a_failed_quantifier_keeps_the_answer_of_the_objective_check", Covers: "R10, R39", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			quantifier.Fail(jobspec.CallUnreadable)
			c.stillWaiting()
			objective.Answer(done)
			c.Settle()
			c.DoneIs(g, 2, doorOpened)
			c.Degraded(jobspec.RoleQuantifier, true)
			c.Degraded(jobspec.RoleObjectiveCheck, false)
			c.reportedFailed(true, false)
			c.Idle(g)
		}},
		{Name: "a_failed_objective_check_keeps_the_answer_of_the_quantifier", Covers: "R10, R39", Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleObjectiveCheck, jobspec.CallTimedOut)
			c.SendTyped("go")
			c.DoneIs(g, 2, nil)
			if got := c.Store.Peek(g).Room(2); got != "hall" {
				c.T.Errorf("room %q, want hall", got)
			}
			c.Degraded(jobspec.RoleObjectiveCheck, true)
			c.Degraded(jobspec.RoleQuantifier, false)
			c.reportedFailed(false, true)
			c.Idle(g)
		}},
		{Name: "both_calls_of_the_reading_fail", Covers: "R10, R39", Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleQuantifier, jobspec.CallRateLimited)
			c.FailNext(jobspec.RoleObjectiveCheck, jobspec.CallRateLimited)
			c.SendTyped("go")
			c.DoneIs(g, 2, nil)
			c.Degraded(jobspec.RoleQuantifier, true)
			c.Degraded(jobspec.RoleObjectiveCheck, true)
			c.reportedFailed(true, true)
			c.Idle(g)
		}},
		{Name: "a_reading_that_cannot_be_saved_still_waits_for_the_objective_check", Covers: "R9", Run: func(c *check) {
			g := c.A()
			c.Store.Fail(ReadOp(jobspec.RecordSavedState), Once())
			c.FailNext(jobspec.RoleQuantifier, jobspec.CallOther)
			c.HoldNext(jobspec.RoleObjectiveCheck)
			c.SendTyped("go")
			c.stillWaiting()
			c.Held(jobspec.RoleObjectiveCheck).Answer(done)
			c.Settle()
			c.Failed(g, missing(jobspec.RecordSavedState))
			if c.Store.Peek(g).Analysed(2) {
				c.T.Errorf("the Narration holds a reading that could not be saved")
			}
			c.Degraded(jobspec.RoleQuantifier, true)
			c.Degraded(jobspec.RoleObjectiveCheck, false)
			c.NoHeld()
		}},
		{Name: "a_panic_in_the_objective_check_waits_for_the_quantifier", Covers: "R40", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			objective.Panic()
			c.stillWaiting()
			quantifier.Default()
			c.Settle()
			c.Failed(g, jobspec.LineInternal)
			c.Kinds(g, "Narr Input Narr")
			c.NoHeld()
		}},
		{Name: "a_panic_in_the_quantifier_waits_for_the_objective_check", Covers: "R40", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			quantifier.Panic()
			c.stillWaiting()
			objective.Answer(done)
			c.Settle()
			c.Failed(g, jobspec.LineInternal)
			c.Kinds(g, "Narr Input Narr")
			c.NoHeld()
		}},
		{Name: "stop_cancels_the_quantifier_and_the_objective_check", Covers: "R4, R28, R29", Run: func(c *check) {
			g := c.A()
			quantifier, objective := c.bothHeld()
			c.Accepted("Stop", c.Stop())
			c.Settle()
			if !quantifier.Cancelled() || !objective.Cancelled() {
				c.T.Errorf("cancelled: Quantifier %v, Objective check %v, want both", quantifier.Cancelled(), objective.Cancelled())
			}
			if c.Store.Peek(g).Analysed(2) {
				c.T.Errorf("the Narration holds the reading of a stopped Job")
			}
			c.Idle(g)
		}},
		{Name: "an_impersonate_asks_no_objective_check", Covers: "R13", Run: func(c *check) {
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Calls(jobspec.RoleQuantifier, 1)
			c.Calls(jobspec.RoleObjectiveCheck, 0)
			c.Accepted("Retry of the Impersonate", c.Retry())
			c.Settle()
			c.Calls(jobspec.RoleQuantifier, 2)
			c.Calls(jobspec.RoleObjectiveCheck, 0)
			c.Idle(c.A())
		}},
		{Name: "every_job_that_saves_a_narration_asks_the_objective_check", Covers: "R4", Run: func(c *check) {
			g := c.A()
			checked := func(what string, want int) {
				c.T.Helper()
				if got := len(c.Model.CallsOf(jobspec.RoleObjectiveCheck)); got != want {
					c.T.Errorf("after %s: %d Objective check calls, want %d", what, got, want)
				}
			}
			c.Accepted("Retry of the opening", c.Retry())
			c.Settle()
			checked("a Retry of the opening", 1)
			c.SendTyped("go")
			checked("an Action", 2)
			c.Accepted("Guide", c.Guide("slower"))
			c.Settle()
			checked("a Guide", 3)
			c.Accepted("Continue", c.Continue())
			c.Settle()
			checked("a Continue", 4)
			c.Accepted("Retry", c.Retry())
			c.Settle()
			checked("a Retry", 5)
			c.FireNext()
			c.SendTyped("on")
			checked("an Action with an event Narration", 7)
			c.Accepted("Retry of the event", c.Retry())
			c.Settle()
			checked("a Retry of an event Narration", 8)
			c.FireNext()
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.Model.DropPlans(jobspec.RoleNarrator)
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("further")
			checked("an Action whose event Narration failed", 9)
			c.Accepted("Retrigger", c.Retrigger())
			c.Settle()
			checked("a Retrigger", 10)
			c.Accepted("Rewrite", c.Rewrite("shorter"))
			c.Settle()
			checked("a Rewrite, which saves a Draft only", 10)
			c.DraftUse(c.Draft(g))
			c.Settle()
			checked("the use of a Draft", 11)
		}},
		{Name: "the_jobs_of_a_run_ask_the_objective_check_for_their_narrations", Covers: "R4, R13, R23", Run: func(c *check) {
			c.Accepted("run", c.Autoplay(cycles(2)))
			c.Settle()
			c.Kinds(c.A(), "Narr Imp Narr Imp Narr")
			c.Calls(jobspec.RoleQuantifier, 4)
			c.Calls(jobspec.RoleObjectiveCheck, 2)
		}},
	}
}
