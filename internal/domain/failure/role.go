package failure

// Role is a job that a model does for the engine. Each Role has a label and a known
// effect when its newest call failed.
type Role string

const (
	Narrator       Role = "narrator"
	Quantifier     Role = "quantifier"
	ObjectiveCheck Role = "objective_check"
	Options        Role = "options"
	Trigger        Role = "trigger"
	StoryMemory    Role = "memory"
)

func (r Role) Label() string {
	switch r {
	case Narrator:
		return "Narrator"
	case Quantifier:
		return "Quantifier"
	case ObjectiveCheck:
		return "Objective check"
	case Options:
		return "Options"
	case Trigger:
		return "Trigger"
	case StoryMemory:
		return "Story memory"
	}
	return string(r)
}

// Effect is what the engine does while the Role is degraded.
func (r Role) Effect() string {
	switch r {
	case Narrator:
		return "no narration was written"
	case Quantifier:
		return "keeping the Room and the Characters present"
	case ObjectiveCheck:
		return "keeping the Objectives unchanged"
	case Options:
		return "showing no options"
	case Trigger:
		return "skipping the trigger"
	case StoryMemory:
		return "keeping the earlier memory entries"
	}
	return ""
}

// Sentence is the line of the failure banner: `Quantifier failed — keeping the Room…`.
func (r Role) Sentence() string { return r.Label() + " failed — " + r.Effect() }

// AllRoles lists the Roles in the order of the failure banner.
var AllRoles = []Role{Narrator, Quantifier, ObjectiveCheck, Options, Trigger, StoryMemory}
