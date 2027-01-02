package render

import (
	"strconv"

	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

func CheckAddress(key ident.WorldKey) WorldAddress {
	return WorldAddress{Screen: ScreenCheck, World: key}
}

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
		Head:    newFrameHead(v.Head, ScreenCheck),
		Stops:   findings(v.Stops), Look: findings(v.Look),
		TryHref: "#" + TryAddress(v.Key, world.PartRef{}).String(),
	}
	fold := func(id string, found []worldcheck.Finding, one, many, hint string) {
		if len(found) == 0 {
			return
		}
		title := "1 " + one
		if len(found) > 1 {
			title = strconv.Itoa(len(found)) + " " + many
		}
		links := findings(found)
		for i, f := range found {
			links[i].Name = f.Item
		}
		data.Folds = append(data.Folds, checkFold{ID: id, Title: title, Hint: hint, Links: links})
	}
	// A hidden Room is put right at the list of its page that names the Objectives that show it.
	shownBy := (&fieldSet{slot: partWords[world.PartRoom]}).input("add_shown_by")
	fold("world-check-exits", v.Exits, "exit that a Description does not mention", "exits that a Description does not mention",
		"The narrator reads only the Description of a Room, so it may not know of these.")
	fold("world-check-hidden", v.Hidden, "hidden Room that no Objective shows", "hidden Rooms that no Objective shows",
		"Nothing tells the player about them, so each one shows on the map only after a visit. "+
			"To show one earlier, name it in “Shows hidden Rooms” of an Objective.")
	if n := len(data.Folds); len(v.Hidden) > 0 {
		for i := range data.Folds[n-1].Links {
			data.Folds[n-1].Links[i].Focus = shownBy
		}
	}
	return r.run("worlds", worldsData{Check: data})
}
