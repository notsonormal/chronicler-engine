package jobsuite

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// Scenarios for the rules that version 4 of the spec added (G16 to G39).
func gapScenarios() []scenario {
	return []scenario{
		{Name: "failed_event_narration_still_runs_the_options_step_and_writes_nothing_ahead", Covers: "R11, R12, R19, G26", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.HoldNext(jobspec.RoleOptions)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			c.Thinking(g, jobspec.StepOptions, jobspec.LabelOptions)
			c.Held(jobspec.RoleOptions).Default()
			c.Settle()
			c.Failed(g, jobspec.LineEventFailed)
			c.Offered(g, "Look around", "Wait")
			c.Calls(jobspec.RoleOptions, 1)
			c.Calls(jobspec.RoleStoryMemory, 0)
		}},
		{Name: "failed_event_call_degrades_the_trigger_role_and_not_the_narrator", Covers: "R11, R17, R39, G26, G28", Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.Model.Next(jobspec.RoleNarrator, Plan{})
			c.FailNext(jobspec.RoleNarrator, jobspec.CallOther)
			c.SendTyped("go")
			c.FailureKind(g, jobspec.FailEvent)
			c.Degraded(jobspec.RoleTrigger, true)
			c.Degraded(jobspec.RoleNarrator, false)
			c.Accepted("Retrigger", c.Retrigger())
			c.Settle()
			c.Degraded(jobspec.RoleTrigger, false)
			c.Degraded(jobspec.RoleNarrator, false)
		}},
		{Name: "failed_save_of_the_event_narration_moves_no_health", Covers: "R11, R39, G28", Run: func(c *check) {
			g := c.A()
			c.FireNext()
			c.Store.Fail(OpAddEvent, Once())
			c.SendTyped("go")
			c.Failed(g, jobspec.LineEventFailed)
			c.Kinds(g, "Narr Input Narr")
			for _, role := range Roles {
				c.Degraded(role, false)
			}
		}},
		{Name: "failure_after_the_text_save_of_an_impersonate_job_keeps_the_input", Covers: "R9, R13, G16", Run: func(c *check) {
			g := c.A()
			c.Store.Fail(OpSaveQuantifierResult, Once())
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Kinds(g, "Narr Imp")
			c.FailureKind(g, jobspec.FailContradiction)
		}},
		{Name: "failed_quantifier_of_an_impersonate_job_is_no_failure_of_the_job", Covers: "R10, R13, G16", Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleQuantifier, jobspec.CallUnreadable)
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Kinds(g, "Narr Imp")
			c.Idle(g)
			c.Degraded(jobspec.RoleQuantifier, true)
		}},
		{Name: "failure_before_the_text_save_of_an_impersonate_job_stores_nothing", Covers: "R13, R28, G16", Run: func(c *check) {
			g := c.A()
			c.Store.Fail(OpSaveText, Once())
			c.Accepted("/impersonate", c.Impersonate())
			c.Settle()
			c.Kinds(g, "Narr")
			c.FailureKind(g, jobspec.FailSave)
		}},
		{Name: "unreadable_world_after_the_narrator_call_keeps_the_text", Covers: "R9, G36", Run: func(c *check) {
			g := c.A()
			c.HoldNext(jobspec.RoleNarrator)
			c.Accepted("Action", c.Typed("go"))
			c.Settle()
			f := c.Store.Fail(ReadOp(jobspec.RecordWorld))
			c.Held(jobspec.RoleNarrator).Default()
			c.Settle()
			hits := f.Hits()
			f.Clear()
			if hits == 0 {
				c.T.Skip("the design does not read the World after the narrator call")
			}
			c.Failed(g, missing(jobspec.RecordWorld))
			c.FailureKind(g, jobspec.FailMissing)
			c.Kinds(g, "Narr Input Narr")
		}},
		{Name: "a_job_that_fails_replaces_the_line_of_the_job_before", Covers: "R35, G38", Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleNarrator, jobspec.CallKeyRefused)
			c.SendTyped("one")
			c.Failed(g, jobspec.LineKeyRefused)
			c.FailNext(jobspec.RoleNarrator, jobspec.CallNoCredit)
			c.SendTyped("two")
			c.Failed(g, jobspec.LineNoCredit)
		}},
		{Name: "an_options_answer_with_no_readable_option_is_a_failed_call", Covers: "R18, R19, G21", Run: func(c *check) {
			g := c.A()
			c.Accepted("/options", c.Options())
			c.Settle()
			c.Offered(g, "Look around", "Wait")
			c.OptionsAnswer()
			c.Accepted("/options", c.Options())
			c.Settle()
			d := c.Offered(g, "Look around", "Wait")
			if d.Failure == nil || !strings.Contains(d.Failure.Line, "Options generation failed") {
				c.T.Errorf("the dock failure after an empty set: %+v, want the words %q", d.Failure, "Options generation failed")
			}
			c.Degraded(jobspec.RoleOptions, true)
			c.Idle(g)
		}},
		{Name: "options_failure_after_a_narration_has_the_words_of_a_failed_call_and_the_status_stays_ready", Covers: "R18, R19, G21", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.FailNext(jobspec.RoleOptions, jobspec.CallOther)
			c.SendTyped("go")
			d := c.Offered(g)
			if d.Failure == nil || !strings.Contains(d.Failure.Line, "Options generation failed") {
				c.T.Errorf("the dock failure of a failed Options call: %+v, want the words %q", d.Failure, "Options generation failed")
			}
			c.Idle(g)
		}},
		{Name: "options_action_on_a_game_with_no_text_answers_400", Covers: "R18, G19", Untraced: true, Run: func(c *check) {
			c.Store.ClearStory(c.A())
			r := c.Options()
			if r.Refusal == nil || r.Refusal.Status != 400 || !strings.Contains(strings.Join(r.Refusal.Lines, "\n"), "No scene to generate options for yet") {
				c.T.Errorf("/options on a Game with no text: want 400 with %q, got %+v", "No scene to generate options for yet", r.Refusal)
			}
			c.Settle()
			c.Calls(jobspec.RoleOptions, 0)
			c.Idle(c.A())
		}},
		{Name: "an_older_unused_draft_of_the_last_message_may_be_used", Covers: "R20b, R21, G32", Run: func(c *check) {
			g := c.A()
			c.RewriteOK("one")
			c.RewriteOK("two")
			chat := c.LastMessage(g).Chat
			if len(chat) != 2 || len(chat[0].Drafts) == 0 {
				c.T.Fatalf("the chat holds %d requests, want 2 with a Draft in the first", len(chat))
			}
			c.Accepted("DraftUse of the Draft of the first request", c.DraftUse(chat[0].Drafts[0].ID))
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 2 || m.Active != 2 {
				c.T.Errorf("after the use: swipes %d active %d", m.Swipes, m.Active)
			}
			c.Idle(g)
		}},
		{Name: "a_message_has_no_most_number_of_swipes", Covers: "R14, G30", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			for i := range 12 {
				c.Accepted("Retry", c.Retry())
				c.Settle()
				if m := c.LastMessage(g); m.Swipes != i+2 {
					c.T.Fatalf("after %d Retries the Message has %d Swipes, want %d", i+1, m.Swipes, i+2)
				}
			}
			c.Idle(g)
		}},
	}
}
