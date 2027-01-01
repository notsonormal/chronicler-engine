package render

import (
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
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
		return "Check: " + strconv.Itoa(t.Stops) + " to fix before a Game"
	case t.Look > 0:
		return "Check: " + strconv.Itoa(t.Look) + " to look at"
	default:
		return "Check: all well"
	}
}

type worldCheckData struct {
	Address     string
	Head        frameHead
	Stops, Look []link
	TryHref     string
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
		TryHref: "#" + TryAddress(v.Key, world.PartRef{}).String(),
	}
	fold := func(id string, found []worldcheck.Finding, one, many, hint string) {
		switch {
		case len(found) == 1:
			data.Folds = append(data.Folds, checkFold{ID: id, Title: "1 " + one, Hint: hint, Links: findings(found)})
		case len(found) > 1:
			data.Folds = append(data.Folds, checkFold{ID: id, Title: strconv.Itoa(len(found)) + " " + many, Hint: hint, Links: findings(found)})
		}
	}
	// A hidden Room is put right at the list of its page that names the Objectives that show it.
	shownBy := (&fieldSet{slot: partWords[world.PartRoom]}).input("add_shown_by")
	fold("world-check-exits", v.Exits, "exit that a Description does not mention", "exits that a Description does not mention",
		"The narrator reads only the Description of a Room, so it may not know of these.")
	fold("world-check-hidden", v.Hidden, "hidden Room that no Objective shows", "hidden Rooms that no Objective shows",
		"Each one shows on the map only after a visit.")
	if n := len(data.Folds); len(v.Hidden) > 0 {
		for i := range data.Folds[n-1].Links {
			data.Folds[n-1].Links[i].Focus = shownBy
		}
	}
	return r.run("worlds", worldsData{Check: data})
}
