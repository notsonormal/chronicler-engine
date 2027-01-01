package jobsuite

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func healthScenarios() []scenario {
	return []scenario{
		{Name: "options_and_trigger_health_follow_their_calls", Covers: "R39", Opts: []Option{toggleOn}, Run: func(c *check) {
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.SendTyped("go")
			c.Degraded(jobspec.RoleOptions, true)
			c.SendTyped("again")
			c.Degraded(jobspec.RoleOptions, false)
			c.FireTrigger()
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("and again")
			c.Degraded(jobspec.RoleTrigger, true)
		}},
		{Name: "role_health_covers_every_game", Covers: "R39", Run: func(c *check) {
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			c.Accepted("switch", c.SwitchGame(c.B()))
			c.Degraded(jobspec.RoleNarrator, true)
		}},
		{Name: "the_late_failure_of_a_stopped_call_moves_no_health", Covers: "R29, R39", Run: func(c *check) {
			c.Model.Next(jobspec.RoleNarrator, Plan{Hold: true, IgnoreCancel: true})
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			held := c.Held(jobspec.RoleNarrator)
			c.Accepted("Stop", c.Stop())
			c.Settle()
			held.Fail(jobspec.CallRateLimited)
			c.Settle()
			c.Degraded(jobspec.RoleNarrator, false)
			c.Idle(c.A())
		}},
		{Name: "a_failed_call_record_keeps_the_original_line_and_calls_are_recorded", Covers: "R39", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			calls, err := c.Mem.ListAllLLMMessages(c.T.Context())
			if err != nil {
				c.T.Fatalf("ListAllLLMMessages: %v", err)
			}
			var roles []string
			for _, rec := range calls {
				roles = append(roles, string(rec.Role))
			}
			if !strings.Contains(strings.Join(roles, " "), string(jobspec.RoleNarrator)) {
				c.T.Errorf("no call record for the Narrator: %v", roles)
			}
			c.FailStore(OpRecordCall)
			c.FailNext(jobspec.RoleNarrator, jobspec.CallKeyRefused)
			c.SendTyped("again")
			c.Failed(g, jobspec.LineKeyRefused)
		}},
	}
}
