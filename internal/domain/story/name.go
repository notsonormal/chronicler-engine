package story

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// GenerateName is the stable name of a new Game: `<world>_<date>_<n>`, where n is one
// more than the highest n that a Game of the same World and date already has.
func GenerateName(worldName string, existing []string, now time.Time) string {
	base := fmt.Sprintf("%s_%s", worldName, now.UTC().Format("2006-01-02"))
	highest := 0
	for _, name := range existing {
		rest, ok := strings.CutPrefix(name, base)
		if !ok {
			continue
		}
		if n, err := strconv.Atoi(strings.TrimLeft(rest, "_")); err == nil && n > highest {
			highest = n
		}
	}
	return fmt.Sprintf("%s_%d", base, highest+1)
}

// DefaultDisplayName turns `Redmist Estate_2026-09-29_1` into `Redmist Estate — 29 Sep 2026 (1)`.
// A name of another shape passes through unchanged.
func DefaultDisplayName(stable string) string {
	cut := strings.LastIndex(stable, "_")
	if cut < 0 {
		return stable
	}
	ordinal, err := strconv.Atoi(stable[cut+1:])
	if err != nil || ordinal < 0 {
		return stable
	}
	stem := stable[:cut]
	cut = strings.LastIndex(stem, "_")
	if cut < 0 {
		return stable
	}
	date, err := time.Parse("2006-01-02", stem[cut+1:])
	if err != nil {
		return stable
	}
	return fmt.Sprintf("%s — %s (%d)", stem[:cut], date.Format("02 Jan 2006"), ordinal)
}

// ParseDisplayName trims surrounding whitespace and reports false when empty.
func ParseDisplayName(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	return trimmed, true
}
