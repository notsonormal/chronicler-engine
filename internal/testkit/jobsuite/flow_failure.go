package jobsuite

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

const rawText = "raw failure text"

func missing(record jobspec.Record) string {
	return jobspec.LineMissingLead + "the " + string(record) + "."
}

func failureScenarios() []scenario {
	var out []scenario
	for _, row := range []struct {
		kind jobspec.CallFailure
		line string
	}{
		{jobspec.CallKeyRefused, jobspec.LineKeyRefused},
		{jobspec.CallNoCredit, jobspec.LineNoCredit},
		{jobspec.CallRateLimited, jobspec.LineRateLimited},
		{jobspec.CallTimedOut, jobspec.LineTimeout},
	} {
		out = append(out, scenario{Name: "narrator_" + string(row.kind) + "_shows_its_line", Covers: "R8, R28, R34, R37, R39", Real: true, Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleNarrator, row.kind)
			c.SendTyped("go")
			c.Failed(g, row.line)
			c.FailureKind(g, jobspec.FailCall)
			if line := c.LineOf(g); strings.Contains(line.Line, rawText) || !strings.Contains(line.Raw, rawText) {
				c.T.Errorf("the raw text must be in Details only: text %q details %q", line.Line, line.Raw)
			}
			c.Kinds(g, "Narr")
			c.Degraded(jobspec.RoleNarrator, true)
			c.SendTyped("go again")
			c.Idle(g)
			c.Kinds(g, "Narr Input Narr")
			c.Degraded(jobspec.RoleNarrator, false)
		}})
	}
	out = append(out,
		scenario{Name: "empty_answer_stores_nothing", Covers: "R8, R37, R39", Real: true, Run: func(c *check) {
			g := c.A()
			c.Model.Next(jobspec.RoleNarrator, Plan{Answer: ptr(Answer{})})
			c.SendTyped("go")
			c.Status(g, jobspec.StatusFailed, "")
			c.FailureKind(g, jobspec.FailEmpty)
			c.Kinds(g, "Narr")
			c.Degraded(jobspec.RoleNarrator, true)
			c.FailNext(jobspec.RoleNarrator, jobspec.CallEmpty)
			c.SendTyped("go")
			c.FailureKind(g, jobspec.FailEmpty)
			c.Kinds(g, "Narr")
		}},
		scenario{Name: "the_nine_own_lines_are_distinct", Covers: "R37", Real: true, Run: func(c *check) {
			g := c.A()
			seen := map[string]string{}
			note := func(what string) {
				c.T.Helper()
				c.Settle()
				line, ok := c.Eng.Failure(c.T.Context(), g)
				if !ok || line.Line == "" {
					c.T.Errorf("%s: no failure line", what)
					return
				}
				if strings.Contains(line.Line, rawText) {
					c.T.Errorf("%s: the line holds the raw text: %q", what, line.Line)
				}
				if other, dup := seen[line.Line]; dup {
					c.T.Errorf("%s and %s show the same line %q", what, other, line.Line)
				}
				seen[line.Line] = what
			}
			for _, k := range []jobspec.CallFailure{jobspec.CallOther, jobspec.CallEmpty, jobspec.CallUnreadable,
				jobspec.CallBudgetSpent, jobspec.CallPromptTooLong, jobspec.CallMissingKey} {
				c.FailNext(jobspec.RoleNarrator, k)
				c.Accepted(string(k), c.Typed("go"))
				note(string(k))
			}
			// A Room that does not exist stays missing for every read of the start state, so the
			// fault holds until it is cleared. A design may read it at the accept (500, R37) or in the Job.
			room := c.FailStore(ReadOp(jobspec.RecordStartState), With(jobspec.ErrNoRoom))
			if r := c.Typed("go"); r.Refusal != nil && r.Refusal.Status != 500 {
				c.Accepted("room", r)
			}
			note("a Room that does not exist")
			room.Clear()
			c.FailStore(OpSaveText, Once())
			c.Accepted("save", c.Typed("go"))
			note("a text that cannot be saved")
			c.FailStore(OpSaveQuantifierResult, Once())
			c.Accepted("contradiction", c.Typed("go"))
			note("a contradiction")
			for _, line := range []string{jobspec.LineInternal, jobspec.LineEventFailed} {
				if what, dup := seen[line]; dup {
					c.T.Errorf("%s shows the line that is fixed for another failure: %q", what, line)
				}
			}
		}},
		scenario{Name: "room_that_does_not_exist_and_save_failure_store_nothing", Covers: "R8, R37", Real: true, Run: func(c *check) {
			g := c.A()
			// A Room that does not exist stays missing for every read of the start state, so the
			// fault holds until it is cleared. The start state is read at the accept (500, R37 last
			// paragraph) or in the Job (R8).
			room := c.FailStore(ReadOp(jobspec.RecordStartState), With(jobspec.ErrNoRoom))
			if !c.AcceptTimeRead("go", jobspec.FailRoom) {
				c.Settle()
				c.FailureKind(g, jobspec.FailRoom)
				c.Kinds(g, "Narr")
			}
			room.Clear()
			c.FailStore(OpSaveText, Once())
			c.SendTyped("go")
			c.FailureKind(g, jobspec.FailSave)
			c.Kinds(g, "Narr")
		}},
	)
	for _, row := range []struct {
		record jobspec.Record
		kinds  string
	}{
		{jobspec.RecordWorld, "Narr"},
		{jobspec.RecordStartState, "Narr"},
		{jobspec.RecordSavedState, "Narr Input Narr"},
	} {
		out = append(out, scenario{Name: "unreadable_" + strings.ReplaceAll(string(row.record), " ", "_") + "_shows_the_missing_data_line", Covers: "R8, R9, R37", Real: true, Run: func(c *check) {
			g := c.A()
			f := c.FailStore(ReadOp(row.record), Once())
			// R37 (last paragraph) lets a request fail at its accept, with a 500 and no Job, when
			// its start state cannot be read. Any other record is read in the Job (R9 table).
			if row.record == jobspec.RecordStartState {
				if c.AcceptTimeRead("go", jobspec.FailMissing) {
					if line, ok := c.Eng.Failure(c.T.Context(), g); !ok || line.Line != missing(row.record) {
						c.T.Errorf("failure line of %d: want %q, got %q", g, missing(row.record), line.Line)
					}
					return
				}
			} else {
				c.SendTyped("go")
			}
			if f.Hits() == 0 {
				c.T.Fatalf("the design never read the %s during an Action", row.record)
			}
			c.Failed(g, missing(row.record))
			c.FailureKind(g, jobspec.FailMissing)
			c.Kinds(g, row.kinds)
		}})
	}
	out = append(out, scenario{Name: "unreadable_story_at_the_accept_answers_500_and_starts_no_job", Covers: "R9, R37, G40", Real: true, Run: func(c *check) {
		g := c.A()
		f := c.FailStore(ReadOp(jobspec.RecordStory), Once())
		r := c.Typed("go")
		if f.Hits() == 0 {
			c.T.Skip("the design does not read the story at an Action accept")
		}
		c.Refused("Action", r, 500, jobspec.ReasonFailed, missing(jobspec.RecordStory))
		c.Settle()
		c.Failed(g, missing(jobspec.RecordStory))
		c.FailureKind(g, jobspec.FailMissing)
		c.Kinds(g, "Narr")
		c.Calls(jobspec.RoleNarrator, 0)
		if s := c.Eng.Status(c.T.Context(), g); s.Busy || s.SendHeld {
			c.T.Errorf("a Job holds the Game after a 500 at the accept: %+v", s)
		}
	}})
	return append(out, failureMore()...)
}

func failureMore() []scenario {
	return []scenario{
		{Name: "failure_after_the_text_save_keeps_the_text_and_send_until_options_ran", Covers: "R9, R12, R24, R36, G27", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.FailStore(OpSaveQuantifierResult, Once())
			c.HoldNext(jobspec.RoleOptions)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			s := c.Status(g, jobspec.StatusThinking, jobspec.LabelOptions)
			if !s.SendHeld {
				c.T.Errorf("Send must stay held until the Options Step has run after a failure")
			}
			c.Busy("Action while Send is held", c.Typed("again"), jobspec.WordsAction)
			c.Held(jobspec.RoleOptions).Default()
			c.Settle()
			c.Status(g, jobspec.StatusFailed, "")
			c.FailureKind(g, jobspec.FailContradiction)
			c.Calls(jobspec.RoleStoryMemory, 0)
		}},
		{Name: "failed_quantifier_is_not_a_failure_of_the_job", Covers: "R10, R39", Real: true, Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleQuantifier, jobspec.CallUnreadable)
			c.SendTyped("go")
			c.Idle(g)
			c.Kinds(g, "Narr Input Narr")
			if c.Room(g, 2) != "yard" {
				c.T.Errorf("a failed Quantifier moved the player to %q, want yard", c.Room(g, 2))
			}
			c.Degraded(jobspec.RoleQuantifier, true)
			c.SendTyped("again")
			c.Degraded(jobspec.RoleQuantifier, false)
		}},
		{Name: "failed_quantifier_with_a_fallback_reading_still_runs_the_game_rules", Covers: "R4, R10", Real: true, Run: func(c *check) {
			g := c.A()
			fail := &jobspec.CallError{Failure: jobspec.CallUnreadable, Detail: "unreadable"}
			fallback := Answer{Err: fail, QuantifierResult: jobspec.QuantifierResult{Room: "vault", Present: []string{"bram"}}}
			c.Model.Next(jobspec.RoleQuantifier, Plan{Answer: &fallback})
			c.Model.Next(jobspec.RoleQuantifier, Plan{Answer: &fallback})
			c.SendTyped("go")
			c.Idle(g)
			c.Kinds(g, "Narr Input Narr Event")
			if got := c.Present(g, 2); len(got) != 1 || got[0] != "bram" {
				c.T.Errorf("the fallback reading did not save the Characters present: got %v, want [bram]", got)
			}
			c.Degraded(jobspec.RoleQuantifier, true)
		}},
		{Name: "failed_event_narration_keeps_the_narration", Covers: "R11, R17, R37", Real: true, Run: func(c *check) {
			g := c.A()
			c.FireTrigger()
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			c.Failed(g, jobspec.LineEventFailed)
			c.FailureKind(g, jobspec.FailEvent)
			c.Kinds(g, "Narr Input Narr")
			if !c.Msg(g, 2).HasEvent {
				c.T.Errorf("the Narration does not offer Retrigger after a failed event")
			}
			c.Accepted("Retrigger", c.Retrigger())
			c.Settle()
			c.Kinds(g, "Narr Input Narr Event")
			c.Idle(g)
		}},
		{Name: "panic_in_the_write_step", Covers: "R40, R8", Real: true, Run: func(c *check) {
			g := c.A()
			c.PanicNext(jobspec.RoleNarrator)
			c.SendTyped("go")
			c.Failed(g, jobspec.LineInternal)
			c.FailureKind(g, jobspec.FailInternal)
			c.Kinds(g, "Narr")
			c.SendTyped("go")
			c.Idle(g)
		}},
		{Name: "panic_after_the_text_save", Covers: "R40, R9", Real: true, Run: func(c *check) {
			g := c.A()
			c.PanicNext(jobspec.RoleQuantifier)
			c.SendTyped("go")
			c.Failed(g, jobspec.LineInternal)
			c.Kinds(g, "Narr Input Narr")
		}},
		{Name: "panic_in_the_tail", Covers: "R40", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.PanicNext(jobspec.RoleOptions)
			c.SendTyped("go")
			c.Failed(g, jobspec.LineInternal)
			c.Kinds(g, "Narr Input Narr")
		}},
		{Name: "failure_line_that_cannot_be_saved_is_a_silent_end", Covers: "R38", Real: true, Run: func(c *check) {
			g := c.A()
			c.FailStore(OpSetFailure)
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			c.Idle(g)
			c.Kinds(g, "Narr")
		}},
		{Name: "options_failure_is_not_the_failure_line", Covers: "R19, R35", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.SendTyped("go")
			c.Idle(g)
			c.Offered(g)
			c.DockFailure(g, true)
			c.Degraded(jobspec.RoleOptions, true)
		}},
		{Name: "accept_that_cannot_read_a_record_answers_500", Covers: "R20, R34, R37", Untraced: false, Real: true, Run: func(c *check) {
			g := c.A()
			f := c.FailStore(ReadOp(jobspec.RecordGame), Once())
			r := c.Typed("go")
			if f.Hits() == 0 {
				c.T.Skip("the design never reads the Game record at an accept")
			}
			c.Refused("Action", r, 500, jobspec.ReasonFailed, missing(jobspec.RecordGame))
			c.Settle()
			c.Kinds(g, "Narr")
			c.Calls(jobspec.RoleNarrator, 0)
			c.Failed(g, missing(jobspec.RecordGame))
		}},
		{Name: "status_of_an_unreadable_game_is_not_idle", Covers: "R32", Untraced: true, Real: true, Run: func(c *check) {
			f := c.FailStore(ReadOp(jobspec.RecordGame), Once())
			s := c.Eng.Status(c.T.Context(), c.A())
			if f.Hits() == 0 {
				c.T.Skip("the design does not read the Game record for the status")
			}
			if s.State == jobspec.StatusIdle || s.Label != missing(jobspec.RecordGame) {
				c.T.Errorf("status of an unreadable Game: %+v, want the missing-data line and not idle", s)
			}
		}},
		{Name: "a_failure_line_of_an_earlier_tail_shows_after_a_newer_job", Covers: "R35, R36, G1", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.SendTyped("one")
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("second Action in the tail", c.Typed("two"))
			c.Settle()
			c.Held(jobspec.RoleOptions).Panic()
			c.Settle()
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Failed(g, jobspec.LineInternal)
			c.Kinds(g, "Narr Input Narr Input Narr")
		}},
	}
}

func clearingScenarios() []scenario {
	setup := func(c *check) {
		c.SendTyped("one")
		c.Accepted("Retry", c.Retry())
		c.Settle()
		c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
		c.Accepted("Continue", c.Continue())
		c.Settle()
		c.LineOf(c.A())
	}
	var out []scenario
	for _, row := range []struct {
		name string
		do   func(c *check) jobspec.Reply
	}{
		{"an_accepted_action", func(c *check) jobspec.Reply { return c.Typed("two") }},
		{"a_start_of_a_run", func(c *check) jobspec.Reply { n := 1; return c.Autoplay(&n) }},
		{"a_stop", func(c *check) jobspec.Reply { return c.Stop() }},
		{"a_swipe_switch", func(c *check) jobspec.Reply { return c.SwitchSwipe(1) }},
		{"a_delete", func(c *check) jobspec.Reply { return c.Delete() }},
	} {
		out = append(out, scenario{Name: "failure_line_is_cleared_by_" + row.name, Covers: "R35, G38", Real: true, Run: func(c *check) {
			setup(c)
			c.Accepted(row.name, row.do(c))
			c.Settle()
			c.NoLine(c.A())
			c.Idle(c.A())
		}})
	}
	out = append(out, scenario{Name: "failure_line_stays_after_a_refusal_and_a_save", Covers: "R35", Real: true, Run: func(c *check) {
		setup(c)
		line := c.LineOf(c.A())
		c.Accepted("Game settings save", c.Save("First", false))
		c.Accepted("Edit", c.Edit(c.Last(), "changed"))
		c.Settle()
		if now := c.LineOf(c.A()); now.Line != line.Line {
			c.T.Errorf("a save or an edit changed the failure line from %q to %q", line.Line, now.Line)
		}
		c.Failed(c.A(), line.Line)
	}})
	return out
}

func flowGroups() []group {
	return []group{
		{Name: "Failure", Scenarios: append(failureScenarios(), clearingScenarios()...)},
		{Name: "Gaps", Scenarios: gapScenarios()},
		{Name: "ObjectiveCheck", Scenarios: checkScenarios()},
		{Name: "OptionsDock", Scenarios: optionsScenarios()},
		{Name: "RetryRetrigger", Scenarios: retryScenarios()},
		{Name: "Draft", Scenarios: append(draftScenarios(), writeAheadDraftScenarios()...)},
		{Name: "Autoplay", Scenarios: autoplayScenarios()},
		{Name: "Games", Scenarios: gameScenarios()},
	}
}
