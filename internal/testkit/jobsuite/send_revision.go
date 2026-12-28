package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func revisionScenarios() []scenario {
	return []scenario{
		{Name: "revision_rises_with_every_change_of_the_busy_state", Covers: "R41, R42", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.HoldNext(jobspec.RoleQuantifier)
			r0 := c.Revision()
			r := c.Typed("go")
			c.Accepted("Action", r)
			c.Settle()
			if r.Revision <= r0 {
				c.T.Errorf("accept: answer revision %d, before %d", r.Revision, r0)
			}
			r1 := c.Revision()
			if r1 < r.Revision {
				c.T.Errorf("the revision fell below the answer of the request: %d < %d", r1, r.Revision)
			}
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			r2 := c.Revision()
			if r2 <= r1 {
				c.T.Errorf("the next Step did not raise the revision (%d, %d)", r1, r2)
			}
			c.Held(jobspec.RoleQuantifier).Default()
			c.Settle()
			r3 := c.Revision()
			if r3 <= r2 {
				c.T.Errorf("the end of the Job did not raise the revision (%d, %d)", r2, r3)
			}
			c.Idle(g)
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("again"))
			c.Settle()
			before := c.Revision()
			c.Accepted("Stop", c.Stop())
			if c.Revision() <= before {
				c.T.Errorf("a Stop did not raise the revision")
			}
		}},
		{Name: "a_refusal_and_a_late_answer_do_not_move_the_revision", Covers: "R42, R43", Run: func(c *check) {
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			rev := c.Revision()
			r := c.Typed("again")
			c.Busy("Action", r, jobspec.WordsAction)
			if r.Revision != rev || c.Revision() != rev {
				c.T.Errorf("busy refusal: answer %d now %d, want %d", r.Revision, c.Revision(), rev)
			}
			c.Accepted("Stop", c.Stop())
			c.Settle()
			rev = c.Revision()
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.RevisionIs("a late answer", rev)
		}},
		{Name: "a_run_raises_the_revision_at_its_start_and_its_end", Covers: "R41", Run: func(c *check) {
			c.HoldNext(jobspec.RoleNarrator)
			r0 := c.Revision()
			r := c.Autoplay(cycles(1))
			c.Accepted("run", r)
			c.Settle()
			if r.Revision <= r0 {
				c.T.Errorf("start of a Run: %d, before %d", r.Revision, r0)
			}
			r1 := c.Revision()
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			if c.Revision() <= r1 {
				c.T.Errorf("the end of the run did not raise the revision")
			}
		}},
		{Name: "a_job_of_another_game_raises_the_revision", Covers: "R41", Run: func(c *check) {
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Accepted("switch", c.SwitchGame(c.B()))
			before := c.Revision()
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.RevisionAbove("the end of a Job of another Game", before)
		}},
		{Name: "a_chat_write_raises_the_revision", Covers: "R41", Run: func(c *check) {
			c.SendTyped("go")
			before := c.Revision()
			c.RewriteOK("shorter")
			c.RevisionAbove("a Draft", before)
		}},
	}
}
