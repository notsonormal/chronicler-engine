package guardrails

import "slices"

// Skips are the scenarios that no test covers, with the reason. An entry with an empty
// Scenario covers every scenario of the spec that no test tags; an entry with a Scenario
// number covers that scenario. The check fails on an entry that has gone stale.
var Skips = []Skip{}

func AllSkips() []Skip {
	return slices.Clone(Skips)
}
