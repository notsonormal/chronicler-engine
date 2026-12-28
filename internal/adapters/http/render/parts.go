package render

import "slices"

// KnownParts are the part names of the screen, in the order of `docs/specs/screen.md`. The
// template test compares this list with the line of the spec.
var KnownParts = []string{
	"header", "failure-banner", "story-log", "visual-sidebar", "rewrite-panel", "options-dock",
	"more-actions-control", "send-control", "autoplay-start-control", "autoplay-controls",
	"status-display", "settings", "prompt-presets", "worlds", "games", "llm-messages",
}

// IsKnownPart is true for a name that the screen protocol accepts.
func IsKnownPart(name string) bool { return slices.Contains(KnownParts, name) }
