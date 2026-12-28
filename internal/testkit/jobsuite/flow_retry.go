package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func retryScenarios() []scenario {
	return []scenario{
		{Name: "retry_adds_a_swipe_not_a_message", Covers: "R14", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			first := c.Text(g, 2)
			c.Accepted("Retry", c.Retry())
			c.Settle()
			m := c.LastMessage(g)
			if m.Swipes != 2 || m.Active != 2 {
				c.T.Errorf("after a Retry: swipes %d active %d, want 2 and 2", m.Swipes, m.Active)
			}
			if c.Text(g, 2) == first {
				c.T.Errorf("the new Swipe holds the old text")
			}
			c.Kinds(g, "Narr Input Narr")
			c.Calls(jobspec.RoleQuantifier, 2)
			c.Idle(g)
		}},
		{Name: "retry_of_an_impersonate", Covers: "R13, R14", Run: func(c *check) {
			g := c.A()
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Accepted("Retry", c.Retry())
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 2 {
				c.T.Errorf("swipes %d, want 2", m.Swipes)
			}
			c.Kinds(g, "Narr Imp")
			c.Idle(g)
		}},
		{Name: "a_typed_input_has_no_retry", Covers: "R14", Untraced: true, Run: func(c *check) {
			c.Store.Seed(c.A(), jobspec.StoryEntry{Kind: jobspec.KindInput, Text: "hi"})
			before := c.Store.Digest()
			c.Refused("Retry", c.Retry(), 400, jobspec.ReasonInvalid)
			c.Same("Retry of a typed Input", before)
			c.Idle(c.A())
		}},
		{Name: "a_failed_retry_adds_no_swipe", Covers: "R15", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.Accepted("Retry", c.Retry())
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 1 {
				c.T.Errorf("a failed Retry left %d Swipes", m.Swipes)
			}
			c.Status(g, jobspec.StatusFailed, "")
		}},
		{Name: "retry_of_the_opening_narration_is_analysed", Covers: "R16, R19", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Accepted("Retry", c.Retry())
			c.Settle()
			m := c.LastMessage(g)
			if m.Swipes != 2 || m.Active != 2 {
				c.T.Errorf("opening Narration after a Retry: swipes %d active %d", m.Swipes, m.Active)
			}
			if !c.Store.Peek(g).Analysed(0) || c.Store.Peek(g).Room(0) != "hall" {
				c.T.Errorf("the Quantifier did not read the new Swipe of the opening Narration")
			}
			c.Offered(g)
			c.FireNext()
			c.Accepted("Retry", c.Retry())
			c.Settle()
			c.Kinds(g, "Narr Event")
		}},
		{Name: "retry_of_the_opening_with_the_toggle_on_offers_options", Covers: "R16, R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.Accepted("Retry", c.Retry())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
		}},
		{Name: "retry_of_an_event_narration_writes_it_again", Covers: "R14, R15", Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.SendTyped("go")
			c.Accepted("Retry of the event", c.Retry())
			c.Settle()
			m := c.LastMessage(g)
			if m.Swipes != 2 {
				c.T.Errorf("event Narration swipes %d, want 2", m.Swipes)
			}
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.Accepted("Retry of the event", c.Retry())
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 2 {
				c.T.Errorf("a failed Retry of an event Narration changed the Swipes to %d", m.Swipes)
			}
			c.Status(g, jobspec.StatusFailed, "")
		}},
		{Name: "retrigger_adds_an_event_narration", Covers: "R17, R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.SendTyped("go")
			c.Kinds(g, "Narr Input Narr Event")
			c.Refused("Retrigger on an event Narration", c.Retrigger(), 400, jobspec.ReasonInvalid)
			c.Accepted("delete", c.Delete())
			c.Kinds(g, "Narr Input Narr")
			if !c.LastMessage(g).HasEvent {
				c.T.Fatalf("the Narration lost its event record")
			}
			c.Accepted("Retrigger", c.Retrigger())
			c.Settle()
			c.Kinds(g, "Narr Input Narr Event")
			c.Offered(g, "Look around", "Wait")
			c.Idle(g)
		}},
		{Name: "retrigger_without_an_event_record_is_refused", Covers: "R17", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			before := c.Store.Digest()
			c.Refused("Retrigger", c.Retrigger(), 400, jobspec.ReasonInvalid)
			c.Same("Retrigger without an event", before)
			c.Idle(g)
		}},
		{Name: "a_failed_retrigger_adds_no_message", Covers: "R17, R11", Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.SendTyped("go")
			c.Accepted("delete", c.Delete())
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.Accepted("Retrigger", c.Retrigger())
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			c.Failed(g, jobspec.LineEventFailed)
		}},
		{Name: "retrigger_after_an_input_is_refused", Covers: "R17", Untraced: true, Run: func(c *check) {
			c.Store.Seed(c.A(), jobspec.StoryEntry{Kind: jobspec.KindInput, Text: "hi"})
			c.Refused("Retrigger on an Input", c.Retrigger(), 400, jobspec.ReasonInvalid)
		}},
	}
}
