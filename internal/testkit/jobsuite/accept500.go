package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

func missingLine(record jobspec.Record) string {
	return jobspec.LineMissingLead + "the " + string(record) + "."
}

// settle500 checks what a request that fails at its accept leaves: no Job (Send free, nothing
// busy) and the missing-data line that names the record on the Game (R9, R18, R37, G40).
func (c *check) settle500(g jobspec.GameID, r jobspec.Reply, what string, record jobspec.Record) {
	c.T.Helper()
	c.Refused(what, r, 500, jobspec.ReasonFailed, missingLine(record))
	c.Settle()
	c.Failed(g, missingLine(record))
	c.FailureKind(g, jobspec.FailMissing)
	if s := c.Eng.Status(c.T.Context(), g); s.Busy || s.SendHeld {
		c.T.Errorf("%s: a Job holds the Game after a 500 at the accept: %+v", what, s)
	}
}

// Options500 sends /options while a read of the record fails, and checks the 500 of an accept
// that cannot read it: the line names the record, no Job runs, Send is free. It answers false
// when the design never reads the record at an /options accept (the scenario then skips).
func (c *check) Options500(g jobspec.GameID, record jobspec.Record, hits func() int) bool {
	c.T.Helper()
	before := c.Store.Peek(g).Kinds()
	r := c.Options()
	if hits() == 0 {
		return false
	}
	c.settle500(g, r, "/options", record)
	c.Calls(jobspec.RoleOptions, 0)
	c.Kinds(g, before)
	return true
}
