package jobsuite

import (
	"fmt"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func autoplayScenarios() []scenario {
	return []scenario{
		{Name: "run_plays_its_budget_and_holds_the_game", Covers: "R22, R23, R23d, R26, R32a, R33a, G34", Run: func(c *check) {
			g := c.A()
			// A Cycle is one Input and the Narration that answers it (the glossary of the spec, R23):
			// an Impersonate Job writes the Input and a Continue Job the Narration. A Cycle of the
			// label ends when the story ends on a Narration.
			for range 4 {
				c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true})
			}
			c.Accepted("run", c.Autoplay(cycles(2)))
			c.Settle()
			c.AutoplayLabel(g, 1, 2, jobspec.LabelImpersonate)
			c.BusyAll("during a Run: ", writeCalls())
			c.Busy("Game settings save", c.Save("First", false), jobspec.WordsSaveSettings)
			c.Busy("empty Display name during a run (G34)", c.Save("", false), jobspec.WordsSaveSettings)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.AutoplayLabel(g, 1, 2, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.AutoplayLabel(g, 2, 2, jobspec.LabelImpersonate)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.AutoplayLabel(g, 2, 2, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(g, "Narr Imp Narr Imp Narr")
			c.Idle(g)
		}},
		{Name: "run_with_no_cycles_field_plays_ten", Covers: "R23", Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("run", c.Autoplay(nil))
			c.Settle()
			c.AutoplayLabel(g, 1, jobspec.DefaultAutoplayRun, jobspec.LabelImpersonate)
			c.Accepted("Stop", c.Stop())
			c.Settle()
			c.Idle(g)
		}},
		{Name: "a_budget_outside_1_to_100_answers_400_before_the_busy_check", Covers: "R23, R25", Run: func(c *check) {
			g := c.A()
			before := c.StateDigest()
			for _, n := range []int{0, 101, -3} {
				c.Refused(fmt.Sprint("Budget ", n), c.Autoplay(cycles(n)), 400, jobspec.ReasonInvalid)
			}
			c.Same("a bad Budget", before)
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Refused("Budget 0 while busy", c.Autoplay(cycles(0)), 400, jobspec.ReasonInvalid)
			c.Busy("Budget 5 while busy", c.Autoplay(cycles(5)), "")
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
		}},
		{Name: "run_starts_the_first_offered_option_as_an_action", Covers: "R23", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Accepted("run", c.Autoplay(cycles(1)))
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			if got := c.Text(g, 1); got != "Look around" {
				c.T.Errorf("the Input of the run is %q, want the first Option", got)
			}
			c.Idle(g)
		}},
		{Name: "a_failed_job_ends_the_run_and_keeps_its_line", Covers: "R23a, R28", Run: func(c *check) {
			g := c.A()
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallRateLimited)
			c.Accepted("run", c.Autoplay(cycles(4)))
			c.Settle()
			c.Kinds(g, "Narr Imp")
			c.Failed(g, jobspec.LineRateLimited)
			c.Calls(jobspec.RoleNarrator, 2)
		}},
		{Name: "a_failed_quantifier_does_not_end_the_run", Covers: "R10, R23a", Run: func(c *check) {
			g := c.A()
			c.Model.Default(jobspec.RoleQuantifier, Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther}})
			c.Accepted("run", c.Autoplay(cycles(2)))
			c.Settle()
			c.Kinds(g, "Narr Imp Narr Imp Narr")
			c.Idle(g)
		}},
		{Name: "a_failed_options_step_does_not_end_the_run", Covers: "R23a, R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.Model.Default(jobspec.RoleOptions, Answer{Err: &jobspec.CallError{Failure: jobspec.CallOther}})
			c.Accepted("run", c.Autoplay(cycles(3)))
			c.Settle()
			c.Kinds(g, "Narr Imp Narr Imp Narr Imp Narr")
			c.Idle(g)
			c.DockFailure(g, true)
		}},
		{Name: "a_stop_ends_the_run_and_the_late_answer_releases_no_later_run", Covers: "R23b, R27, R29", Run: func(c *check) {
			g := c.A()
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true})
			c.Accepted("run", c.Autoplay(cycles(5)))
			c.Settle()
			old := c.Held(jobspec.RoleNarrator)
			c.Accepted("Stop", c.Stop())
			c.Settle()
			c.Idle(g)
			c.Accepted("second run", c.Autoplay(cycles(2)))
			c.Settle()
			c.AutoplayLabel(g, 1, 2, jobspec.LabelImpersonate)
			old.Default()
			c.Settle()
			c.AutoplayLabel(g, 1, 2, jobspec.LabelImpersonate)
			c.Kinds(g, "Narr")
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(g, "Narr Imp Narr Imp Narr")
			c.Idle(g)
		}},
		{Name: "a_run_survives_a_game_switch", Covers: "R23c, R30", Run: func(c *check) {
			a := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("run", c.Autoplay(cycles(3)))
			c.Settle()
			c.Accepted("switch", c.SwitchGame(c.B()))
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(a, "Narr Imp Narr Imp Narr Imp Narr")
			c.Idle(a)
			c.Kinds(c.B(), "Narr")
		}},
		{Name: "a_reset_ends_the_run", Covers: "R23c, R29, R30", Run: func(c *check) {
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Accepted("run", c.Autoplay(cycles(3)))
			c.Settle()
			held := c.Held(jobspec.RoleNarrator)
			c.Accepted("Reset", c.Reset())
			c.Settle()
			now, _, _ := c.JobStore().Initial(c.T.Context())
			c.Idle(now)
			held.Default()
			c.Settle()
			c.Kinds(now, "Narr")
			c.Idle(now)
			c.Calls(jobspec.RoleNarrator, 1)
		}},
		{Name: "a_delete_of_the_game_ends_its_run", Covers: "R23c, R30", Run: func(c *check) {
			a, b := c.A(), c.B()
			c.Accepted("switch", c.SwitchGame(b))
			c.Load()
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Accepted("run on B", c.Autoplay(cycles(3)))
			c.Settle()
			held := c.Held(jobspec.RoleNarrator)
			c.Accepted("switch", c.SwitchGame(a))
			c.Load()
			c.Accepted("delete B", c.RemoveGame(b))
			c.Settle()
			held.Default()
			c.Settle()
			if exists, err := c.JobStore().Exists(c.T.Context(), b); err != nil || exists {
				c.T.Errorf("Game B is stored again (exists=%v, err=%v)", exists, err)
			}
			c.Calls(jobspec.RoleNarrator, 1)
			c.Idle(a)
		}},
	}
}
