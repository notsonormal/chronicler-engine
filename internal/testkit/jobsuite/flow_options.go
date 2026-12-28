package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func optionsScenarios() []scenario {
	return []scenario{
		{Name: "options_action_replaces_the_set_and_holds_send", Covers: "R18, R24, R19", Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.Accepted("/options", c.Options())
			c.Settle()
			s := c.Status(g, jobspec.StatusThinking, jobspec.LabelOptions)
			if !s.SendHeld || s.Step != jobspec.StepOptions {
				c.T.Errorf("an /options Job holds Send until it ends: %+v", s)
			}
			c.Busy("Action", c.Typed("go"), jobspec.WordsAction)
			c.Held(jobspec.RoleOptions).Answer(Answer{Options: []string{"North", "South"}})
			c.Settle()
			c.Idle(g)
			c.Offered(g, "North", "South")
			c.Kinds(g, "Narr")
		}},
		{Name: "options_action_that_fails_keeps_the_set_and_shows_the_failure", Covers: "R18, R19", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.Accepted("/options", c.Options())
			c.Settle()
			c.DockFailure(g, true)
			c.NoLine(g)
			c.Idle(g)
		}},
		{Name: "options_that_cannot_read_the_settings_at_the_accept_answers_500_and_starts_no_job", Covers: "R9, R18, R37, G40", Run: func(c *check) {
			g := c.A()
			f := c.Store.Fail(ReadOp(jobspec.RecordGame), Once())
			if !c.Options500(g, jobspec.RecordGame, f.Hits) {
				c.T.Skip("the design does not read the game record at an /options accept")
			}
			c.Accepted("/options after the fault", c.Options())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
		}},
		{Name: "options_step_that_cannot_read_the_settings_ends_the_job_with_the_line", Covers: "R18, R26, R37, G40", Run: func(c *check) {
			g := c.A()
			// R26: a Job reads the settings of its Game once, at its accept. A design that reads
			// app-wide settings inside the Options Step meets this fault there. The contract has no
			// "missing" kind of a model call, so the Model cannot fault the Step instead.
			f := c.Store.Fail(ReadOp(jobspec.RecordSettings), Once())
			c.HoldNext(jobspec.RoleOptions)
			r := c.Options()
			c.Settle()
			if r.Refusal != nil {
				c.T.Skip("the design reads the settings more than once at the /options accept: no read of the Options Step alone can be faulted")
			}
			if f.Hits() == 0 {
				c.T.Skip("the design reads the settings once, at the accept (R26): the Options Step has no read of its own")
			}
			if h := c.Model.Pending(jobspec.RoleOptions); len(h) != 0 {
				h[0].Default()
				c.Settle()
			}
			c.Failed(g, missing(jobspec.RecordSettings))
			c.FailureKind(g, jobspec.FailMissing)
			if s := c.Eng.Status(c.T.Context(), g); s.Busy || s.SendHeld {
				c.T.Errorf("the Job still holds the Game: %+v", s)
			}
		}},
		{Name: "dock_is_empty_when_the_toggle_is_off_and_the_failure_is_gone", Covers: "R19", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.SendTyped("go")
			c.Offered(g)
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.Accepted("/options", c.Options())
			c.Settle()
			c.DockFailure(g, true)
			c.SendTyped("go again")
			c.Offered(g)
			c.DockFailure(g, false)
		}},
		{Name: "dock_after_a_narration_with_the_toggle_on", Covers: "R4, R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.Offered(g, "Look around", "Wait")
			c.Calls(jobspec.RoleOptions, 1)
		}},
		{Name: "impersonate_and_failed_jobs_keep_the_set", Covers: "R19", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.Accepted("Continue", c.Continue())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
		}},
		{Name: "options_failure_after_a_narration_empties_the_set", Covers: "R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.Offered(g, "Look around", "Wait")
			c.FailNext(jobspec.RoleOptions, jobspec.CallMissingKey)
			c.SendTyped("go on")
			c.Offered(g)
			c.DockFailure(g, true)
			c.Idle(g)
		}},
		{Name: "swipe_switch_and_delete_empty_the_dock_and_clear_the_failure", Covers: "R19, R35", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.Accepted("Retry", c.Retry())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.Accepted("swipe switch", c.SwitchSwipe(1))
			c.Offered(g)
			c.DockFailure(g, false)
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.Accepted("Retry", c.Retry())
			c.Settle()
			c.DockFailure(g, true)
			c.Accepted("delete", c.Delete())
			c.Offered(g)
			c.DockFailure(g, false)
			c.Kinds(g, "Narr Input")
			c.NoLine(g)
		}},
		{Name: "a_late_options_set_is_dropped_after_a_newer_narration", Covers: "R19a", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.OptionsAnswer("B1")
			c.SendTyped("one")
			late := c.Held(jobspec.RoleOptions)
			c.SendTyped("two")
			c.Offered(g, "B1")
			late.Answer(Answer{Options: []string{"A1"}})
			c.Settle()
			c.Offered(g, "B1")
			c.DockFailure(g, false)
		}},
		{Name: "a_late_options_failure_is_dropped_after_a_newer_narration", Covers: "R19a", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.OptionsAnswer("B1")
			c.SendTyped("one")
			late := c.Held(jobspec.RoleOptions)
			c.SendTyped("two")
			late.Fail(jobspec.CallOther)
			c.Settle()
			c.Offered(g, "B1")
			c.DockFailure(g, false)
		}},
		{Name: "a_late_options_set_shows_until_the_newer_narration_saves", Covers: "R19a", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.OptionsAnswer("B1")
			c.SendTyped("one")
			late := c.Held(jobspec.RoleOptions)
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("second Action", c.Typed("two"))
			c.Settle()
			late.Answer(Answer{Options: []string{"A1"}})
			c.Settle()
			c.Offered(g, "A1")
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Offered(g, "B1")
			c.Idle(g)
		}},
		{Name: "a_save_during_the_options_step_changes_nothing_of_the_job", Covers: "R26", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.SendTyped("one")
			c.Accepted("save", c.Save("Renamed", false))
			c.Held(jobspec.RoleOptions).Default()
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.SendTyped("two")
			c.Calls(jobspec.RoleOptions, 1)
			c.Offered(g)
		}},
	}
}
