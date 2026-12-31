package jobsuite

import (
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
)

// maxTries is the most Jobs that a scenario plays to make a write ahead due. When is one due is
// not the spec's rule (section 5a, Q1): the design asks the story memory part. A scenario that
// needs one therefore plays Jobs until the Observer says that an accept has one, and skips when
// the design never does. Kept <= 10 so at most 30 Jobs run, within Trace.cfg's MaxJobs = 40.
const maxTries = 10

func (c *check) LastStep(name string) (map[string]any, bool) {
	steps := c.Rec.Steps()
	for i := len(steps) - 1; i >= 0; i-- {
		if steps[i].Name == name {
			return steps[i].Fields, true
		}
	}
	return nil, false
}

func (c *check) HoldMemory() {
	c.Model.DropPlans(jobspec.RoleStoryMemory)
	c.Model.HoldNext(jobspec.RoleStoryMemory)
}

// It answers false when the design never writes ahead.
func (c *check) ImpersonateWithWriteAhead(fire bool) bool {
	c.T.Helper()
	for range maxTries {
		c.HoldMemory()
		if fire {
			c.FireNext()
		}
		c.Accepted("/impersonate", c.Impersonate())
		c.Settle()
		if len(c.Model.Pending(jobspec.RoleStoryMemory)) == 1 {
			return true
		}
		c.Model.DropPlans(jobspec.RoleStoryMemory)
		c.Store.DropFired()
		c.Accepted("Continue", c.Continue())
		c.Settle()
	}
	return false
}

// It answers false when the design never writes ahead.
func (c *check) UseOnTypedInputWithWriteAhead(g jobspec.GameID) bool {
	c.T.Helper()
	for range maxTries {
		c.SendTyped("go")
		c.Accepted("delete", c.Delete())
		c.RewriteOK("shorter")
		c.HoldMemory()
		c.Accepted("DraftUse", c.DraftUse(c.Draft(g)))
		c.Settle()
		if len(c.Model.Pending(jobspec.RoleStoryMemory)) == 1 {
			return true
		}
		c.Model.DropPlans(jobspec.RoleStoryMemory)
	}
	return false
}
