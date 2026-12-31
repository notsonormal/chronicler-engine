package render

import "slices"

// In the order of docs/specs/screen.md; a test compares this list with the spec.
var KnownParts = []string{
	"header", "failure-banner", "story-log", "visual-sidebar", "rewrite-panel", "options-dock", "ready-events",
	"more-actions-control", "send-control", "autoplay-start-control", "autoplay-controls",
	"status-display", "context", "story-history", "settings", "prompt-presets", "worlds", "games", "llm-messages",
}

func IsKnownPart(name string) bool { return slices.Contains(KnownParts, name) }
