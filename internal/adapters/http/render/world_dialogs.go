package render

import (
	"net/url"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type newPartData struct {
	Title, Action string
	WantsRoom     bool
	Rooms         []views.ChoiceOption
	// TextLabel names the second field of a part that cannot be without a text.
	TextLabel string
	// Objective is the one that a new Event or Nudge belongs to.
	Objective string
	// Hint says what a part of the kind is for, where two kinds are easy to mix up.
	Hint string
}

// NewPart draws the dialog that asks for the name of a new part. rooms are offered to a starting
// scenario.
func (r *Renderer) NewPart(key ident.WorldKey, kind world.PartKind, rooms []worldeditor.Option) (string, error) {
	return r.run("part-new", newPartData{
		Title:     "New " + worldeditor.PartNoun(kind),
		Action:    "/worlds/" + url.PathEscape(string(key)) + "/" + partPaths[kind],
		WantsRoom: kind == world.PartScenario,
		Rooms:     optionList(rooms, ""),
		Hint:      newPartHints[kind],
	})
}

var newPartHints = map[world.PartKind]string{
	world.PartCharacter: "For a person in the World whom the player can meet and does not play.",
	world.PartLoreEntry: "For background such as places, history and customs. A person whom the player can meet is a Character.",
}

// NewTrigger draws the dialog of a new Event or Nudge.
func (r *Renderer) NewTrigger(key ident.WorldKey, kind world.TriggerKind, objective string) (string, error) {
	path := "/events"
	if kind == world.TriggerNudge {
		path = "/nudges"
	}
	return r.run("part-new", newPartData{
		Title: "New " + kind.String(), Action: "/worlds/" + url.PathEscape(string(key)) + path, TextLabel: kind.String(),
		Objective: objective,
	})
}

// MapForm draws the dialog of the Map JSON box.
func (r *Renderer) MapForm(key ident.WorldKey, name, mapJSON string) (string, error) {
	return r.run("map-form", struct{ Action, Name, JSON string }{"/worlds/" + url.PathEscape(string(key)) + "/map", name, mapJSON})
}

type versionRow struct {
	Number  int
	At      versionStamp
	Href    string
	Changed string
}

// versionStamp is the time of a version. The browser shows Text in the time zone of the person.
type versionStamp struct{ Machine, Text string }

// Versions draws the list of the versions of a World. The newest one is the World as it is.
func (r *Renderer) Versions(v worldeditor.VersionList) (string, error) {
	rows := make([]versionRow, len(v.Versions))
	for i, mark := range v.Versions {
		changed := mark.Changed
		switch {
		case mark.Oldest && mark.Number == 1:
			changed = "The World before its first edit"
		case mark.Oldest:
			changed = ""
		case changed == "":
			changed = "The same as the version before"
		}
		rows[i] = versionRow{Number: mark.Number, At: versionTime(mark.At), Changed: changed}
		if i > 0 {
			rows[i].Href = "#" + VersionAddress(v.Key, mark.Number).String()
		}
	}
	return r.run("version-list", rows)
}

func versionTime(at time.Time) versionStamp {
	return versionStamp{Machine: at.UTC().Format(time.RFC3339), Text: at.UTC().Format("2006-01-02 15:04 UTC")}
}
