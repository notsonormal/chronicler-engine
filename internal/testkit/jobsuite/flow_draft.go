package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func draftScenarios() []scenario {
	return []scenario{
		{Name: "rewrite_writes_a_draft_into_the_chat_and_the_story_stays", Covers: "R1, R20, R7", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			before := c.Store.Peek(g).Kinds()
			c.Model.Next(RoleDraft, Plan{Hold: true})
			c.Accepted("Rewrite", c.Rewrite("shorter"))
			c.Settle()
			c.Thinking(g, jobspec.StepWrite, jobspec.LabelDraft)
			c.Busy("Action", c.Typed("x"), jobspec.WordsAction)
			c.Held(RoleDraft).Text("A short night.")
			c.Settle()
			c.Idle(g)
			c.Kinds(g, before)
			m := c.LastMessage(g)
			if len(m.Chat) != 1 || m.Chat[0].Text != "shorter" || len(m.Chat[0].Drafts) != 1 || c.DraftOf(m).Text != "A short night." {
				c.T.Errorf("chat after a Rewrite: %+v", m.Chat)
			}
			if m.Swipes != 1 {
				c.T.Errorf("a Draft is not a Swipe: swipes %d", m.Swipes)
			}
			c.Accepted("Another Draft", c.AnotherDraft())
			c.Settle()
			if got := c.Drafts(g); len(got) != 2 {
				c.T.Errorf("Another Draft: %d Drafts, want 2 in the last request", len(got))
			}
			c.Accepted("DraftShow", c.DraftShow(c.Draft(g)))
			c.RewriteOK("longer")
			if c.ChatRequests(g) != 2 {
				c.T.Errorf("chat holds %d requests, want 2", c.ChatRequests(g))
			}
		}},
		{Name: "what_is_refused_for_a_rewrite", Covers: "R20b", Run: func(c *check) {
			g := c.A()
			before := c.Store.Digest()
			c.Refused("empty request", c.Rewrite(""), 400, jobspec.ReasonInvalid, jobspec.DraftRequestEmpty)
			c.Refused("Another Draft with no request", c.AnotherDraft(), 400, jobspec.ReasonInvalid, jobspec.DraftNoRequest)
			c.Refused("show of an unknown Draft", c.DraftShow(99999), 400, jobspec.ReasonInvalid, jobspec.DraftNotShown)
			c.Refused("use of an unknown Draft", c.DraftUse(99999), 400, jobspec.ReasonInvalid, jobspec.DraftNotUsed)
			c.Same("refused Rewrite requests", before)
			c.RewriteOK("first")
			old := c.Draft(g)
			c.RewriteOK("second")
			c.Refused("show of an earlier request", c.DraftShow(old), 400, jobspec.ReasonInvalid, jobspec.DraftOldRequest)
			current := c.Draft(g)
			c.Accepted("use", c.DraftUse(current))
			c.Settle()
			c.Refused("use of a used Draft", c.DraftUse(current), 400, jobspec.ReasonInvalid, jobspec.DraftAlreadySwipe)
		}},
		{Name: "a_failed_or_empty_draft_keeps_the_request_and_writes_no_draft", Covers: "R20, R20a", Run: func(c *check) {
			g := c.A()
			c.Model.Next(RoleDraft, Plan{Answer: ptr(Fail(jobspec.CallRateLimited))})
			c.RewriteOK("shorter")
			if c.ChatRequests(g) != 1 || len(c.Drafts(g)) != 0 {
				c.T.Errorf("after a failed Draft: %d requests, %d Drafts, want 1 and 0", c.ChatRequests(g), len(c.Drafts(g)))
			}
			c.Failed(g, jobspec.LineRateLimited)
			c.Model.Next(RoleDraft, Plan{Answer: ptr(Answer{})})
			c.Accepted("Another Draft", c.AnotherDraft())
			c.Settle()
			if len(c.Drafts(g)) != 0 {
				c.T.Errorf("an empty Draft answer wrote a Draft")
			}
			c.Kinds(g, "Narr")
		}},
		{Name: "a_rewrite_that_cannot_read_the_start_state_answers_500", Covers: "R20, R37", Run: func(c *check) {
			g := c.A()
			f := c.Store.Fail(ReadOp(jobspec.RecordStartState), Once())
			r := c.Rewrite("shorter")
			if f.Hits() == 0 {
				c.T.Skip("the design does not read the start state at a Rewrite")
			}
			c.Refused("Rewrite", r, 500, jobspec.ReasonFailed, missing(jobspec.RecordStartState))
			c.Settle()
			if c.ChatRequests(g) != 0 {
				c.T.Errorf("the chat holds a request after a 500")
			}
			c.Failed(g, missing(jobspec.RecordStartState))
		}},
		{Name: "use_of_a_draft_on_a_narration_makes_a_swipe_and_a_job", Covers: "R21, R19", Opts: []Option{toggleOn}, Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.RewriteOK("shorter")
			d := c.Draft(g)
			text := c.DraftOf(c.LastMessage(g)).Text
			c.HoldNext(jobspec.RoleQuantifier)
			c.Accepted("DraftUse", c.DraftUse(d))
			c.Settle()
			m := c.LastMessage(g)
			if m.Swipes != 2 || m.Active != 2 || !c.DraftOf(m).Used {
				c.T.Errorf("after a use: swipes %d active %d used %v", m.Swipes, m.Active, c.DraftOf(m).Used)
			}
			if got := c.Text(g, 2); got != text {
				c.T.Errorf("the Swipe holds %q, want the Draft %q", got, text)
			}
			c.Thinking(g, jobspec.StepQuantify, jobspec.LabelQuantifier)
			c.Held(jobspec.RoleQuantifier).Default()
			c.Settle()
			c.Idle(g)
			c.Offered(g, "Look around", "Wait")
		}},
		{Name: "use_of_a_draft_on_the_opening_narration", Covers: "R21", Run: func(c *check) {
			g := c.A()
			c.RewriteOK("shorter")
			c.Accepted("DraftUse", c.DraftUse(c.Draft(g)))
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 2 || m.Active != 2 {
				c.T.Errorf("opening Narration: swipes %d active %d", m.Swipes, m.Active)
			}
			if !c.Store.Peek(g).Analysed(0) {
				c.T.Errorf("the Quantifier did not read the used Draft of the opening Narration")
			}
			c.Idle(g)
		}},
		{Name: "use_of_a_draft_on_a_typed_input_starts_no_job_and_keeps_the_line", Covers: "R21, R35, R18, G40", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.Accepted("delete", c.Delete())
			c.Kinds(g, "Narr Input")
			c.RewriteOK("shorter")
			f := c.Store.Fail(ReadOp(jobspec.RecordGame), Once())
			if !c.Options500(g, jobspec.RecordGame, f.Hits) {
				c.T.Skip("the design does not read the game record at an /options accept: no failure line to keep")
			}
			line := c.LineOf(g)
			quant := len(c.Model.CallsOf(jobspec.RoleQuantifier))
			c.Accepted("DraftUse", c.DraftUse(c.Draft(g)))
			c.Settle()
			if m := c.LastMessage(g); m.Swipes != 2 || m.Active != 2 {
				c.T.Errorf("typed Input after a use: swipes %d active %d", m.Swipes, m.Active)
			}
			if got := len(c.Model.CallsOf(jobspec.RoleQuantifier)); got != quant {
				c.T.Errorf("the use of a Draft on a typed Input ran the Quantifier")
			}
			c.Failed(g, line.Line)
		}},
		{Name: "use_of_a_draft_that_fails_before_its_save_adds_no_swipe", Covers: "R21", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.RewriteOK("shorter")
			c.Store.Fail(OpDraftUse, Once())
			r := c.DraftUse(c.Draft(g))
			c.Settle()
			if r.Refusal == nil {
				c.T.Errorf("a use that failed before its save was accepted")
			}
			m := c.LastMessage(g)
			if m.Swipes != 1 || c.DraftOf(m).Used {
				c.T.Errorf("after a failed use: swipes %d used %v", m.Swipes, c.DraftOf(m).Used)
			}
			c.Status(g, jobspec.StatusFailed, "")
		}},
		{Name: "a_rewrite_chat_belongs_to_its_message", Covers: "R21a", Run: func(c *check) {
			g := c.A()
			c.SendTyped("go")
			c.RewriteOK("shorter")
			c.Accepted("Retry", c.Retry())
			c.Settle()
			if c.ChatRequests(g) != 1 {
				c.T.Errorf("a Retry dropped the chat")
			}
			c.Accepted("Edit", c.Edit(c.Last(), "changed text"))
			if c.ChatRequests(g) != 1 {
				c.T.Errorf("an edit dropped the chat")
			}
			c.Accepted("delete", c.Delete())
			c.Kinds(g, "Narr Input")
			if c.ChatRequests(g) != 0 {
				c.T.Errorf("the Message before gets a chat that it never had")
			}
			c.RewriteOK("again")
			c.Accepted("Reset", c.Reset())
			c.Load()
			active, _, _ := c.Store.Active(c.T.Context())
			if c.ChatRequests(active) != 0 || c.Store.Peek(active).Kinds() != "Narr" {
				c.T.Errorf("a reset leaves a chat or a story: %q", c.Store.Peek(active).Kinds())
			}
		}},
	}
}

func writeAheadDraftScenarios() []scenario {
	return []scenario{
		{Name: "use_of_a_draft_on_a_typed_input_holds_send_through_a_write_ahead", Covers: "R7, R21, R24, G35", Run: func(c *check) {
			g := c.A()
			if !c.UseOnTypedInputWithWriteAhead(g) {
				c.T.Skip("the design never writes ahead for the use of a Draft on a typed Input")
			}
			narr := len(c.Model.CallsOf(jobspec.RoleNarrator))
			c.Thinking(g, jobspec.StepWriteAhead, jobspec.LabelMemory)
			c.Busy("Action during the write ahead", c.Typed("too early"), jobspec.WordsAction)
			c.Held(jobspec.RoleStoryMemory).Default()
			c.Settle()
			c.Idle(g)
			if got := len(c.Model.CallsOf(jobspec.RoleNarrator)); got != narr {
				c.T.Errorf("the use of a Draft on a typed Input made a Narrator call")
			}
		}},
	}
}
