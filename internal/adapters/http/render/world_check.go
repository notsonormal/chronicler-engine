package render

import (
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// CheckAddress is the screen "Check this World".
func CheckAddress(key ident.WorldKey) WorldAddress {
	return WorldAddress{Screen: ScreenCheck, World: key}
}

// checkLabel is the button of the head that opens the check.
func checkLabel(t worldeditor.Tally) string {
	switch {
	case t.Stops > 0:
		return strconv.Itoa(t.Stops) + " to fix before a Game"
	case t.Look > 0:
		return strconv.Itoa(t.Look) + " to look at"
	default:
		return "Check: all well"
	}
}

type worldCheckData struct {
	Address     string
	Head        frameHead
	Stops, Look []link
	Folds       []checkFold
}

// checkFold is a kind of finding that the screen shows as one line, which opens the list.
type checkFold struct {
	ID, Title, Hint string
	Links           []link
}

// WorldCheck draws the screen "Check this World". Each finding leads to the page of its part.
func (r *Renderer) WorldCheck(v worldeditor.CheckPage) (string, error) {
	findings := func(found []worldcheck.Finding) []link {
		var out []link
		for _, f := range found {
			out = append(out, link{Href: "#" + PartAddress(v.Key, f.Part).String(), Name: f.Text})
		}
		return out
	}
	data := &worldCheckData{
		Address: CheckAddress(v.Key).String(),
		Head:    newFrameHead(v.Key, v.Name, ScreenCheck, v.CanUndo, v.CanRedo, v.Tally),
		Stops:   findings(v.Stops), Look: findings(v.Look),
	}
	fold := func(id string, found []worldcheck.Finding, one, many, hint string) {
		switch {
		case len(found) == 1:
			data.Folds = append(data.Folds, checkFold{ID: id, Title: "1 " + one, Hint: hint, Links: findings(found)})
		case len(found) > 1:
			data.Folds = append(data.Folds, checkFold{ID: id, Title: strconv.Itoa(len(found)) + " " + many, Hint: hint, Links: findings(found)})
		}
	}
	fold("world-check-exits", v.Exits, "exit that a Description does not mention", "exits that a Description does not mention",
		"The narrator reads only the Description of a Room, so it may not know of these.")
	fold("world-check-hidden", v.Hidden, "hidden Room that no Objective shows", "hidden Rooms that no Objective shows",
		"Each one shows on the map only after a visit.")
	return r.run("worlds", worldsData{Check: data})
}
