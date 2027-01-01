package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/rules"
)

func sendScenarios() []scenario {
	return []scenario{
		{Name: "typed_action_saves_input_and_narration", Covers: "R1, R3, R4, R5, R7, R42", Real: true, Run: func(c *check) {
			g := c.A()
			rev := c.Revision()
			r := c.Typed("open the door")
			c.Accepted("typed Action", r)
			if r.Revision <= rev {
				c.T.Errorf("the answer of an accept carries revision %d, want one above %d", r.Revision, rev)
			}
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			c.Idle(g)
			c.Calls(jobspec.RoleNarrator, 1)
			c.Calls(jobspec.RoleQuantifier, 1)
			if got := c.Text(g, 1); got != "open the door" {
				c.T.Errorf("the Input is %q", got)
			}
			if got := c.Room(g, 2); got != "hall" {
				c.T.Errorf("the room that the Quantifier gave is %q, want hall", got)
			}
			if _, ok := c.Eng.Pending(c.T.Context(), g); ok {
				c.T.Errorf("a pending row after the text save")
			}
			c.RevisionAbove("the end of the Job", r.Revision)
		}},
		{Name: "continue_and_guide_add_only_a_narration", Covers: "R5, R6", Real: true, Run: func(c *check) {
			g := c.A()
			c.Accepted("Continue", c.Continue())
			c.Settle()
			c.Kinds(g, "Narr Narr")
			c.Accepted("/guide", c.Guide("be brief"))
			c.Settle()
			c.Kinds(g, "Narr Narr Narr")
			c.Idle(g)
			before := c.StateDigest()
			n := c.Rec.Count(jobspec.ActSendAccept)
			c.Refused("blank /guide", c.Guide("  "), 400, jobspec.ReasonInvalid)
			c.Settle()
			c.Same("blank /guide", before)
			if c.Rec.Count(jobspec.ActSendAccept) != n {
				c.T.Errorf("a blank /guide started a Job")
			}
			c.Idle(g)
		}},
		{Name: "impersonate_writes_an_input_only", Covers: "R13, R19", Real: true, Run: func(c *check) {
			g := c.A()
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Kinds(g, "Narr Imp")
			c.Calls(jobspec.RoleQuantifier, 1)
			c.Idle(g)
		}},
		{Name: "step_labels_and_pending_row", Covers: "R5, R7, R24, R32, R32a, R36", Real: true, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.HoldNext(jobspec.RoleQuantifier)
			c.Accepted("Action", c.Typed("look"))
			c.Settle()
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
			if text, ok := c.Eng.Pending(c.T.Context(), g); !ok || text != "look" {
				c.T.Errorf("pending row: %q %v, want the typed Input", text, ok)
			}
			c.Kinds(g, "Narr")
			c.Held(jobspec.RoleNarrator).Text("A long night.")
			c.Settle()
			c.Thinking(g, jobspec.StepQuantify, jobspec.LabelQuantifier)
			if _, ok := c.Eng.Pending(c.T.Context(), g); ok {
				c.T.Errorf("pending row after the text save")
			}
			c.Kinds(g, "Narr Input Narr")
			if c.Analysed(g, 2) {
				c.T.Errorf("the Narration holds a reading before the Quantifier answered")
			}
			c.Held(jobspec.RoleQuantifier).Default()
			c.Settle()
			c.Idle(g)
			c.Status(c.B(), jobspec.StatusIdle, jobspec.LabelReady)
		}},
		{Name: "impersonate_label", Covers: "R7", Real: true, Run: func(c *check) {
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Thinking(c.A(), jobspec.StepWrite, jobspec.LabelImpersonate)
		}},
		{Name: "event_narration_follows_a_fired_trigger", Covers: "R4, R11", Real: true, Run: func(c *check) {
			g := c.A()
			c.FireTrigger()
			c.SendTyped("pull the lever")
			c.Kinds(g, "Narr Input Narr Event")
			c.Calls(jobspec.RoleNarrator, 2)
			c.Calls(jobspec.RoleQuantifier, 2)
			c.Idle(g)
			if !c.Msg(g, 2).HasEvent {
				c.T.Errorf("the Narration that fired the Trigger does not offer Retrigger")
			}
		}},
		{Name: "send_frees_before_the_options_tail", Covers: "R4, R24, R32", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.SendTyped("wait")
			s := c.Status(g, jobspec.StatusThinking, jobspec.LabelOptions)
			if s.Step != jobspec.StepOptions || !s.Busy || s.SendHeld {
				c.T.Errorf("a tail: want step Options, busy, send free; got %q busy %v held %v", s.Step, s.Busy, s.SendHeld)
			}
			c.Offered(g)
			c.Held(jobspec.RoleOptions).Default()
			c.Settle()
			c.Idle(g)
			c.Offered(g, "Look around", "Wait")
		}},
	}
}

func busyScenarios() []scenario {
	return []scenario{
		{Name: "busy_refuses_every_write_request", Covers: "R22, R25, R26, R33a", Real: true, Run: func(c *check) {
			g := c.A()
			c.SendTyped("first")
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("second"))
			c.Settle()
			c.BusyAll("while Send is held: ", writeCalls())
			c.Busy("Game settings save", c.Save("First", false), jobspec.WordsSaveSettings)
			c.Kinds(g, "Narr Input Narr")
		}},
		{Name: "one_request_is_accepted_at_a_time", Covers: "R3, R25", Real: true, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			r1 := c.Typed("one")
			r2 := c.Typed("two")
			c.Settle()
			c.Accepted("first Action", r1)
			c.Busy("second Action", r2, jobspec.WordsAction)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(g, "Narr Input Narr")
			if got := c.Text(g, 1); got != "one" {
				c.T.Errorf("the Input is %q, want the accepted Action", got)
			}
		}},
		{Name: "tail_accepts_actions_and_saves_only", Covers: "R12, R24, R26, R32", Opts: []Option{Toggles(true, false)}, Real: true, Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleOptions)
			c.SendTyped("one")
			c.Status(g, jobspec.StatusThinking, jobspec.LabelOptions)
			before := c.StateDigest()
			c.Busy("Retry", c.Retry(), jobspec.WordsRetry)
			c.Busy("Edit", c.Edit(c.Last(), "x"), jobspec.WordsEdit)
			c.Busy("Delete", c.Delete(), "")
			c.Busy("SwitchSwipe", c.SwitchSwipe(1), "")
			c.Busy("Rewrite", c.Rewrite("again"), jobspec.WordsDraftStart)
			c.Busy("StartAutoplay", c.Autoplay(nil), "")
			c.Busy("Retrigger", c.Retrigger(), "")
			c.Same("refusals in a tail", before)
			c.Accepted("Game settings save", c.Save("First", false))
			c.Settle()
			c.Status(g, jobspec.StatusThinking, jobspec.LabelOptions)
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action in a tail", c.Typed("two"))
			c.Settle()
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelNarration)
			c.Held(jobspec.RoleOptions).Default()
			c.Settle()
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(g, "Narr Input Narr Input Narr")
			c.Idle(g)
			if len(c.Model.CallsOf(jobspec.RoleOptions)) != 1 {
				c.T.Errorf("the saved toggle off still started an Options Step for the second Job")
			}
		}},
		{Name: "a_request_for_an_older_message_is_refused", Covers: "R25a", Real: true, Run: func(c *check) {
			g := c.A()
			c.SendTyped("one")
			old := c.Msg(g, 1).ID
			before := c.StateDigest()
			ctx := c.T.Context()
			ref := c.Ref()
			lead := jobspec.LastChangedLead
			for _, rc := range []struct {
				name, words string
				r           jobspec.Reply
			}{
				{"Retry", jobspec.WordsRetry, c.Eng.Retry(ctx, ref, old)},
				{"Rewrite", jobspec.WordsDraftStart, c.Eng.Rewrite(ctx, ref, old, "x")},
				{"AnotherDraft", jobspec.WordsDraftStart, c.Eng.AnotherDraft(ctx, ref, old)},
				{"DraftShow", jobspec.WordsDraftShow, c.Eng.DraftShow(ctx, ref, old, 1)},
				{"DraftUse", jobspec.WordsDraftUse, c.Eng.DraftUse(ctx, ref, old, 1)},
				{"RemoveChatRequest", jobspec.WordsChatRemove, c.Eng.RemoveChatRequest(ctx, ref, old, 1)},
				{"ChangeRoom", jobspec.WordsChangeRoom, c.Eng.ChangeRoom(ctx, ref, old, rules.RoomChoice{ExistingRoomID: "hall"})},
			} {
				c.Refused(rc.name, rc.r, 409, jobspec.ReasonLastChanged, lead+rc.words+".", jobspec.LastChangedWhy)
			}
			c.Refused("Delete", c.Eng.Delete(ctx, ref, old), 409, jobspec.ReasonLastChanged, "~"+lead, jobspec.LastChangedWhy)
			c.Refused("SwitchSwipe", c.Eng.SwitchSwipe(ctx, ref, old, 1), 409, jobspec.ReasonLastChanged, "~"+lead, jobspec.LastChangedWhy)
			c.Refused("Retrigger", c.Eng.Retrigger(ctx, ref, old), 409, jobspec.ReasonLastChanged, "~"+lead, jobspec.LastChangedWhy)
			c.Same("requests on an older Message", before)
			r := c.Eng.Retry(ctx, ref, 0)
			c.Refused("Retry with no Message", r, 400, jobspec.ReasonNoMessage)
			if r.Refusal != nil && (len(r.Refusal.Lines) != 1 || !endsWith(r.Refusal.Lines[0], jobspec.WordsRetry+jobspec.NoMessageTail)) {
				c.T.Errorf("no-Message body %q, want one line ending in the words of the request and %q", r.Refusal.Lines, jobspec.NoMessageTail)
			}
			c.Same("a request with no Message", before)
			c.Idle(g)
		}},
		{Name: "stale_page_is_refused", Covers: "R31, R42", Real: true, Run: func(c *check) {
			a, b := c.A(), c.B()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("one"))
			c.Settle()
			c.Accepted("delete B from A", c.RemoveGame(b))
			before := c.StateDigest()
			rev := c.Revision()
			gone := jobspec.GameRef{Kind: jobspec.NamesGame, Game: b}
			r := c.Eng.Send(c.T.Context(), gone, jobspec.Action{Kind: jobspec.Typed, Text: "two"})
			c.Refused("Action of a gone Game", r, 409, jobspec.ReasonStaleGame, jobspec.StaleLead+jobspec.WordsAction+".", jobspec.StaleWhy)
			c.Refused("Retry of a gone Game", c.Eng.Retry(c.T.Context(), gone, 1), 409, jobspec.ReasonStaleGame, jobspec.StaleLead+jobspec.WordsRetry+".", jobspec.StaleWhy)
			c.Refused("Room change of a gone Game", c.Eng.ChangeRoom(c.T.Context(), gone, 1, rules.RoomChoice{ExistingRoomID: "hall"}), 409, jobspec.ReasonStaleGame, jobspec.StaleLead+jobspec.WordsChangeRoom+".", jobspec.StaleWhy)
			c.Refused("Stop of a gone Game", c.Eng.Stop(c.T.Context(), gone), 409, jobspec.ReasonStaleGame, "~"+jobspec.StaleLead, jobspec.StaleWhy)
			c.Same("gone Game requests", before)
			c.RevisionIs("gone Game requests", rev)
			if r.Revision != rev {
				c.T.Errorf("a stale refusal carries revision %d, want the current %d", r.Revision, rev)
			}
			c.Thinking(a, jobspec.StepWrite, jobspec.LabelNarration)
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			c.Kinds(a, "Narr Input Narr")
		}},
		{Name: "after_a_reset_the_page_names_no_game", Covers: "R31", Real: true, Run: func(c *check) {
			c.Accepted("reset", c.Reset())
			c.Refused("Action with no Game name", c.Typed("one"), 409, jobspec.ReasonStaleGame, jobspec.StaleLead+jobspec.WordsAction+".", jobspec.StaleWhy)
			c.Load()
			c.SendTyped("two")
			initial, _, _ := c.JobStore().Initial(c.T.Context())
			c.Kinds(initial, "Narr Input Narr")
		}},
		{Name: "a_request_with_no_game_name_acts_on_the_initial_game", Covers: "R31a", Untraced: true, Real: true, Run: func(c *check) {
			r := c.Eng.Send(c.T.Context(), jobspec.GameRef{Kind: jobspec.NamesNothing}, jobspec.Action{Kind: jobspec.Typed, Text: "one"})
			c.Accepted("Action naming nothing", r)
			c.Settle()
			c.Kinds(c.A(), "Narr Input Narr")
		}},
		{Name: "no_initial_game", Covers: "R31b, R32", Untraced: true, Real: true, Run: func(c *check) {
			if err := c.JobStore().Delete(c.T.Context(), c.A()); err != nil {
				c.T.Fatal(err)
			}
			if err := c.JobStore().Delete(c.T.Context(), c.B()); err != nil {
				c.T.Fatal(err)
			}
			ctx := c.T.Context()
			ref := jobspec.GameRef{Kind: jobspec.NamesNothing}
			reset, _ := c.Eng.Reset(ctx, ref)
			for name, r := range map[string]jobspec.Reply{
				"Send":    c.Eng.Send(ctx, ref, jobspec.Action{Kind: jobspec.Continue}),
				"Retry":   c.Eng.Retry(ctx, ref, 1),
				"Stop":    c.Eng.Stop(ctx, ref),
				"Reset":   reset,
				"Run":     c.Eng.StartAutoplay(ctx, ref, nil),
				"Rewrite": c.Eng.Rewrite(ctx, ref, 1, "x"),
			} {
				c.Refused(name, r, 400, jobspec.ReasonNoGame)
				if r.Refusal != nil && !contains(r.Refusal.Lines, jobspec.NoInitialGame) {
					c.T.Errorf("%s: body %q does not hold %q", name, r.Refusal.Lines, jobspec.NoInitialGame)
				}
			}
			s := c.Eng.Status(ctx, 0)
			if s.State != jobspec.StatusIdle || s.Label != jobspec.LabelReady {
				c.T.Errorf("status with no Initial Game: %+v, want Ready", s)
			}
		}},
	}
}

func sendGroups() []group {
	return []group{
		{Name: "Send", Scenarios: sendScenarios()},
		{Name: "WriteAhead", Scenarios: writeAheadScenarios()},
		{Name: "Busy", Scenarios: busyScenarios()},
		{Name: "Stop", Scenarios: stopScenarios()},
		{Name: "Revision", Scenarios: revisionScenarios()},
		{Name: "Health", Scenarios: healthScenarios()},
	}
}
