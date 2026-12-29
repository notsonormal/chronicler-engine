package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// stopRow is a row of the table of R27: where the Job is held, and what the Records are after a
// Stop.
type stopRow struct {
	name   string
	covers string
	opts   []Option
	// hold names the Role whose call is held and which call of that Role (1 is the first).
	hold  jobspec.Role
	nth   int
	setup func(c *check) // before the held request
	start func(c *check) // the held request
	after func(c *check) // asserts after the Stop and the late answer
}

func (r stopRow) scenarios() []scenario {
	var out []scenario
	for _, late := range []bool{false, true} {
		mode := "cancelled"
		if late {
			mode = "late_answer"
		}
		out = append(out, scenario{Name: "stop_" + r.name + "_" + mode, Covers: "R27, R29, R43, " + r.covers, Opts: r.opts, Run: func(c *check) {
			if r.setup != nil {
				r.setup(c)
			}
			for i := 1; i < r.nth; i++ {
				c.Model.Next(r.hold, Plan{})
			}
			c.Model.Next(r.hold, Plan{Hold: true, IgnoreCancel: late})
			r.start(c)
			c.Settle()
			held := c.Held(r.hold)
			c.Accepted("Stop", c.Stop())
			c.Settle()
			c.Idle(c.A())
			stopped := c.Store.Digest()
			rev := c.Revision()
			calls := len(c.Store.Calls())
			if late {
				held.Default()
				c.Settle()
			}
			c.NoHeld()
			if c.Rec.Count(jobspec.ActLateAnswer) != 1 {
				c.T.Errorf("the ended Job reported LateAnswer %d times, want once", c.Rec.Count(jobspec.ActLateAnswer))
			}
			c.Same("the late answer", stopped)
			c.RevisionIs("the late answer", rev)
			if got := len(c.Store.Calls()); got != calls {
				c.T.Errorf("the late answer recorded %d calls: it can move the health of a Role", got-calls)
			}
			c.Idle(c.A())
			r.after(c)
		}})
	}
	return out
}

func stopScenarios() []scenario {
	typedAfter := func(c *check) { c.Typed("go north") }
	rows := []stopRow{
		{name: "narrator_of_an_action", covers: "R8, R28", hold: jobspec.RoleNarrator, nth: 1, start: typedAfter,
			after: func(c *check) { c.Kinds(c.A(), "Narr") }},
		{name: "narrator_of_an_impersonate", covers: "R13", hold: jobspec.RoleNarrator, nth: 1,
			start: func(c *check) { c.Impersonate() },
			after: func(c *check) { c.Kinds(c.A(), "Narr") }},
		{name: "quantifier_of_a_narration", covers: "R4", hold: jobspec.RoleQuantifier, nth: 1, start: typedAfter,
			after: func(c *check) {
				c.Kinds(c.A(), "Narr Input Narr")
				if c.Store.Peek(c.A()).Analysed(2) {
					c.T.Errorf("the Narration holds the reading of a stopped Quantifier")
				}
			}},
		{name: "objective_check_of_a_narration", covers: "R4", hold: jobspec.RoleObjectiveCheck, nth: 1, start: typedAfter,
			after: func(c *check) {
				c.Kinds(c.A(), "Narr Input Narr")
				if c.Store.Peek(c.A()).Analysed(2) {
					c.T.Errorf("the Narration holds the reading of a stopped Job")
				}
			}},
		{name: "objective_check_of_the_event_narration", covers: "R4", hold: jobspec.RoleObjectiveCheck, nth: 2,
			setup: func(c *check) { c.FireNext() }, start: typedAfter,
			after: func(c *check) { c.Kinds(c.A(), "Narr Input Narr Event") }},
		{name: "quantifier_of_an_impersonate", covers: "R13", hold: jobspec.RoleQuantifier, nth: 1,
			start: func(c *check) { c.Impersonate() },
			after: func(c *check) { c.Kinds(c.A(), "Narr Imp") }},
		{name: "event_narrator_call", covers: "R4, R11", hold: jobspec.RoleNarrator, nth: 2,
			setup: func(c *check) { c.FireNext() }, start: typedAfter,
			after: func(c *check) { c.Kinds(c.A(), "Narr Input Narr") }},
		{name: "quantifier_of_the_event_narration", covers: "R4", hold: jobspec.RoleQuantifier, nth: 2,
			setup: func(c *check) { c.FireNext() }, start: typedAfter,
			after: func(c *check) { c.Kinds(c.A(), "Narr Input Narr Event") }},
		{name: "options_call", covers: "R19", opts: []Option{Toggles(true, false)}, hold: jobspec.RoleOptions, nth: 1, start: typedAfter,
			after: func(c *check) {
				c.Kinds(c.A(), "Narr Input Narr")
				if got := c.Store.Peek(c.A()).Room(2); got != "hall" {
					c.T.Errorf("room after a Stop in the Options call: %q, want hall", got)
				}
				c.Offered(c.A())
				c.DockFailure(c.A(), false)
			}},
		{name: "draft_call", covers: "R20, R20a", hold: RoleDraft, nth: 1,
			start: func(c *check) { c.Rewrite("shorter") },
			after: func(c *check) {
				if c.ChatRequests(c.A()) != 1 || len(c.Drafts(c.A())) != 0 {
					c.T.Errorf("after a Stop in the Draft call: %d requests, %d Drafts; want 1 and 0", c.ChatRequests(c.A()), len(c.Drafts(c.A())))
				}
				c.Kinds(c.A(), "Narr")
			}},
		{name: "quantifier_of_a_used_draft", covers: "R21", hold: jobspec.RoleQuantifier, nth: 1,
			setup: func(c *check) {
				c.Accepted("Rewrite", c.Rewrite("shorter"))
				c.Settle()
			},
			start: func(c *check) { c.DraftUse(c.Draft(c.A())) },
			after: func(c *check) {
				m := c.LastMessage(c.A())
				if m.Swipes != 2 || m.Active != 2 {
					c.T.Errorf("after a Stop in the Quantifier of a used Draft: swipes %d active %d, want 2 and 2", m.Swipes, m.Active)
				}
				if len(m.Chat) != 0 {
					c.T.Errorf("the new Swipe got the chat: %+v", m.Chat)
				}
				c.Accepted("switch back", c.SwitchSwipe(1))
				if !c.DraftOf(c.LastMessage(c.A())).Used {
					c.T.Errorf("the Draft is not marked used")
				}
			}},
	}
	var out []scenario
	for _, r := range rows {
		out = append(out, r.scenarios()...)
	}
	return append(out, stopOther()...)
}

func stopOther() []scenario {
	return []scenario{
		{Name: "stop_clears_the_failure_line_of_an_idle_game", Covers: "R27, R35", Run: func(c *check) {
			g := c.A()
			c.Model.Next(jobspec.RoleNarrator, Plan{Answer: ptr(Fail(jobspec.CallOther))})
			c.Accepted("Action", c.Typed("one"))
			c.Settle()
			if _, ok := c.Eng.Failure(c.T.Context(), g); !ok {
				c.T.Fatalf("no failure line after a failed Narrator call")
			}
			c.Accepted("Stop of an idle Game", c.Stop())
			c.Settle()
			c.Idle(g)
		}},
		{Name: "stop_acts_on_the_active_game_only", Covers: "R27, R30", Run: func(c *check) {
			a, b := c.A(), c.B()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("one"))
			c.Settle()
			c.Accepted("switch", c.SwitchGame(b))
			c.Load()
			c.Accepted("Stop of Game B", c.Stop())
			c.Settle()
			c.Thinking(a, jobspec.StepWrite, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Text("Night falls.")
			c.Settle()
			c.Kinds(a, "Narr Input Narr")
			c.Idle(a)
			c.Kinds(b, "Narr")
			c.Accepted("switch back", c.SwitchGame(a))
			c.Load()
			c.Accepted("Stop", c.Stop())
			c.Settle()
			c.Idle(a)
		}},
		{Name: "stop_that_cannot_read_the_dock_answers_500", Covers: "R27a", Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("one"))
			c.Settle()
			f := c.Store.Fail(ReadOp(jobspec.RecordDock), Once())
			r := c.Stop()
			if f.Hits() == 0 {
				c.T.Skip("the design does not read the dock at a Stop: R27a cannot be tested")
			}
			c.Refused("Stop", r, 500, jobspec.ReasonFailed, jobspec.StopNotDone)
			c.Settle()
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Text("The wind rises.")
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			c.Idle(g)
			c.NoLine(g)
		}},
		{Name: "stop_during_a_tail_cancels_it", Covers: "R24, R26, R27", Opts: []Option{Toggles(true, false)}, Run: func(c *check) {
			g := c.A()
			c.Model.Next(jobspec.RoleOptions, Plan{Hold: true})
			c.SendTyped("one")
			c.Accepted("Stop in a tail", c.Stop())
			c.Settle()
			c.Idle(g)
			c.Kinds(g, "Narr Input Narr")
			c.Offered(g)
			c.NoHeld()
		}},
	}
}
