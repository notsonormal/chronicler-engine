package worldeditor

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// Tally counts what "Check this World" lists. The findings of a common kind count as one.
type Tally struct {
	Stops, Look int
}

// CheckPage is the screen "Check this World".
type CheckPage struct {
	Key     ident.WorldKey
	Name    string
	CanUndo bool
	CanRedo bool
	Tally   Tally

	// Stops keep a Game from being played, and Look is what to look at. Exits and Hidden are kinds
	// that a World often has many of, which the screen shows as one line.
	Stops, Look, Exits, Hidden []worldcheck.Finding
}

// fewHidden is the number of hidden Rooms up to which each one has its own line.
const fewHidden = 3

func checked(c world.Contents) (page CheckPage) {
	for _, finding := range worldcheck.Check(c) {
		switch {
		case finding.Stops:
			page.Stops = append(page.Stops, finding)
		case finding.Group == worldcheck.GroupExits:
			page.Exits = append(page.Exits, finding)
		case finding.Group == worldcheck.GroupHidden:
			page.Hidden = append(page.Hidden, finding)
		default:
			page.Look = append(page.Look, finding)
		}
	}
	if len(page.Hidden) <= fewHidden {
		page.Look, page.Hidden = append(page.Look, page.Hidden...), nil
	}
	page.Tally = Tally{Stops: len(page.Stops), Look: len(page.Look) + min(1, len(page.Exits)) + min(1, len(page.Hidden))}
	return page
}

// Check reads the screen "Check this World". found is false when there is no such World.
func (r *Reader) Check(ctx context.Context, key ident.WorldKey) (page CheckPage, found bool, err error) {
	c, found, err := r.contents(ctx, key)
	if err != nil || !found {
		return CheckPage{}, found, err
	}
	undo, redo, err := r.worlds.Steps(ctx, key)
	if err != nil {
		return CheckPage{}, false, err
	}
	page = checked(c)
	page.Key, page.Name, page.CanUndo, page.CanRedo = c.World.Key, c.World.Name, undo, redo
	return page, true, nil
}
