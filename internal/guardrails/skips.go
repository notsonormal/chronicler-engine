package guardrails

import "slices"

// Skips are the scenarios that no test covers, with the reason. An entry with an empty
// Scenario covers every scenario of the spec that no test tags; an entry with a Scenario
// number covers that scenario. The check fails on an entry that has gone stale. This is Go
// data, so a typo does not compile.
var Skips = []Skip{}

// AllSkips returns a copy of `Skips`.
func AllSkips() []Skip {
	return slices.Clone(Skips)
}
