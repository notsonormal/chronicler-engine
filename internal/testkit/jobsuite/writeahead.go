package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// maxTries is the most Jobs that a scenario plays to make a write ahead due. When is one due is
// not the spec's rule (section 5a, Q1): the design asks the story memory part. A scenario that
// needs one therefore plays Jobs until the Observer says that an accept has one, and skips when
// the design never does.
const maxTries = 16

// LastStep is the fields of the newest step with the name that the Observer reported.
func (c *check) LastStep(name string) (map[string]any, bool) {
	steps := c.Rec.Steps()
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Name == name {
			return steps[i].Fields, true
		}
	}
	return nil, false
}

// HoldMemory holds the next call of the story memory writer, and forgets an earlier hold that no
// call used.
func (c *check) HoldMemory() {
	c.Model.DropPlans(jobspec.RoleStoryMemory)
	c.Model.HoldNext(jobspec.RoleStoryMemory)
}

// ImpersonateWithWriteAhead plays Continue and Impersonate Jobs until an Impersonate Job reports
// a write ahead at its accept. The call of the writer is then held and the Job waits at it. With
// fire, the Trigger fires in that Job. It answers false when the design never writes ahead.
func (c *check) ImpersonateWithWriteAhead(fire bool) bool {
	c.T.Helper()
	for range maxTries {
		c.HoldMemory()
		if fire {
			c.FireNext()
		}
		c.Accepted("/impersonate", c.Impersonate())
		c.Settle()
		if f, ok := c.LastStep(jobspec.ActSendAccept); ok && f[jobspec.FieldWriteAhead] == true {
			return true
		}
		c.Model.DropPlans(jobspec.RoleStoryMemory)
		c.Model.DropPlans(jobspec.RoleTrigger)
		c.Accepted("Continue", c.Continue())
		c.Settle()
	}
	return false
}

// UseOnTypedInputWithWriteAhead plays Actions, a delete of the Narration, a Rewrite request and
// the use of its Draft, until a use on the typed Input reports a Job, which has a write ahead
// due. The call of the writer is held and the Job waits at it. It answers false when the design
// never writes ahead.
func (c *check) UseOnTypedInputWithWriteAhead(g jobspec.GameID) bool {
	c.T.Helper()
	for range maxTries {
		c.SendTyped("go")
		c.Accepted("delete", c.Delete())
		c.RewriteOK("shorter")
		c.HoldMemory()
		c.Accepted("DraftUse", c.DraftUse(c.Draft(g)))
		c.Settle()
		if f, ok := c.LastStep(jobspec.ActUseAccept); ok {
			if _, job := f[jobspec.FieldJob]; job {
				return true
			}
		}
		c.Model.DropPlans(jobspec.RoleStoryMemory)
	}
	return false
}
