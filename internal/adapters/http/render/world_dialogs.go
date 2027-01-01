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
	// Regions are offered to a Room that is added beside no other one.
	Regions []views.ChoiceOption
	// Screen is the screen that asks, and From and Side the Room beside which a new one comes.
	Screen, From, Side string
}

// NewPartForm is what the dialog of a new part is drawn from.
type NewPartForm struct {
	Kind world.PartKind
	// Rooms are offered to a starting scenario.
	Rooms []worldeditor.Option
	// Regions are offered to a Room, unless From names the Room beside which it comes, on Side.
	Regions      []worldeditor.Option
	Region       string
	From, Side   string
	FromRoomName string
	// Screen is the screen that asks, which then shows the new part.
	Screen WorldScreen
}

// NewPart draws the dialog that asks for the name of a new part.
func (r *Renderer) NewPart(key ident.WorldKey, form NewPartForm) (string, error) {
	data := newPartData{
		Title:     "New " + worldeditor.PartNoun(form.Kind),
		Action:    "/worlds/" + url.PathEscape(string(key)) + "/" + partPaths[form.Kind],
		WantsRoom: form.Kind == world.PartScenario,
		Rooms:     optionList(form.Rooms, ""),
		Hint:      newPartHints[form.Kind],
	}
	data.Screen = string(form.Screen)
	switch {
	case form.From != "":
		data.Title += " " + form.Side + " of “" + form.FromRoomName + "”"
		data.Hint = "The two Rooms get an exit to each other."
		data.From, data.Side = form.From, form.Side
	case form.Kind == world.PartRoom:
		data.Regions = optionList(form.Regions, form.Region)
		if len(form.Regions) == 0 {
			data.Hint = "Add a Region first: every Room lies in one."
		}
	}
	return r.run("part-new", data)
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
