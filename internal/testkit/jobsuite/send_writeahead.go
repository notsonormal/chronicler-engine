package jobsuite

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// The write ahead is a Step whose due time is not the spec's (section 5a, Q1). These scenarios
// play Jobs until the design says that one is due, and skip when it never is.
func writeAheadScenarios() []scenario {
	return []scenario{
		{Name: "an_impersonate_job_holds_send_through_its_write_ahead", Covers: "R7, R13, R24, G39", Opts: []Option{WithSmallHistory()}, Run: func(c *check) {
			g := c.A()
			if !c.ImpersonateWithWriteAhead(false) {
				c.T.Skip("the design never writes ahead for an Impersonate Job")
			}
			c.Thinking(g, jobspec.StepWriteAhead, jobspec.LabelMemory)
			c.Busy("Action during the write ahead", c.Typed("too early"), jobspec.WordsAction)
			c.Held(jobspec.RoleStoryMemory).Default()
			c.Settle()
			c.Idle(g)
			c.Accepted("Action after the write ahead", c.Typed("now"))
			c.Settle()
			c.Idle(g)
		}},
		{Name: "an_impersonate_job_whose_trigger_fired_frees_send_before_its_write_ahead", Covers: "R4, R13, R24, G39", Opts: []Option{WithSmallHistory()}, Run: func(c *check) {
			g := c.A()
			if !c.ImpersonateWithWriteAhead(true) {
				c.T.Skip("the design never writes ahead for an Impersonate Job")
			}
			s := c.Status(g, jobspec.StatusThinking, jobspec.LabelMemory)
			if s.Step != jobspec.StepWriteAhead || !s.Busy || s.SendHeld {
				c.T.Errorf("a tail after an event Narration: want step WriteAhead, busy, send free; got %q busy %v held %v", s.Step, s.Busy, s.SendHeld)
			}
			if kinds := c.StoryKinds(g); !strings.HasSuffix(kinds, "Imp Event") {
				c.T.Errorf("the story is %q, want the Input and the event Narration last", kinds)
			}
			c.Accepted("Action during the tail", c.Typed("go on"))
			c.Held(jobspec.RoleStoryMemory).Default()
			c.Settle()
			c.Idle(g)
		}},
		{Name: "a_stop_during_the_write_ahead_of_an_impersonate_job_keeps_its_input", Covers: "R13, R27, R28, G39", Opts: []Option{WithSmallHistory()}, Run: func(c *check) {
			g := c.A()
			if !c.ImpersonateWithWriteAhead(false) {
				c.T.Skip("the design never writes ahead for an Impersonate Job")
			}
			before := c.StoryKinds(g)
			c.Accepted("Stop", c.Stop())
			c.Settle()
			c.Idle(g)
			if got := c.StoryKinds(g); got != before {
				c.T.Errorf("the Stop changed the story from %q to %q", before, got)
			}
		}},
		{Name: "stop_of_an_idle_game_that_cannot_read_the_dock_answers_500_and_keeps_the_line", Covers: "R27a, G33", Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			line := c.LineOf(g)
			f := c.FailStore(ReadOp(jobspec.RecordDock), Once())
			r := c.Stop()
			if f.Hits() == 0 {
				c.T.Skip("the design does not read the dock at a Stop: R27a cannot be tested")
			}
			c.Refused("Stop", r, 500, jobspec.ReasonFailed, jobspec.StopNotDone)
			c.Settle()
			c.Failed(g, line.Line)
			c.Accepted("Stop", c.Stop())
			c.NoLine(g)
		}},
		{Name: "role_health_survives_a_new_engine", Covers: "R39, G31", Untraced: true, Run: func(c *check) {
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			c.Degraded(jobspec.RoleNarrator, true)
			c.Restart()
			c.Degraded(jobspec.RoleNarrator, true)
			c.SendTyped("again")
			c.Restart()
			c.Degraded(jobspec.RoleNarrator, false)
		}},
	}
}
