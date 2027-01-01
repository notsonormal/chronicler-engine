package render

import (
	"net/url"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file makes the blocks of the pages of a Room and of a Region, which also stand in the drawer
// of the map.

// exitBlock is the exit on one side of a Room: the choice of where it leads, and while it leads
// nowhere a button that adds a Room there.
type exitBlock struct {
	Choice choiceBlock
	Add    *partAction
	Note   string
}

// newRoomURL opens the dialog that adds a Room with an exit from another one.
func newRoomURL(key ident.WorldKey, values url.Values) string {
	return "/fragment/worlds/" + url.PathEscape(string(key)) + "/rooms/new?" + values.Encode()
}

func exitNames(exits []worldeditor.ExitField) string {
	names := make([]string, len(exits))
	for i, e := range exits {
		names[i] = e.Side + " to “" + e.Name + "”"
	}
	return worldeditor.AndList(names)
}

// missingRoom is the choice that shows a stored key of a Room that is not on the map.
func missingRoom(key string) views.ChoiceOption {
	return views.ChoiceOption{Value: key, Label: "“" + key + "”, which is not on the map", Selected: true}
}

// roomBlocks are the fields of a Room. screen is the screen that they stand on.
func roomBlocks(f *fieldSet, key ident.WorldKey, page worldeditor.PartPage, images []views.PickableImage, href func(world.PartKind) func(string) string, screen WorldScreen) {
	r := page.Room
	f.text("name", "Name", "", r.Name, 0)
	if len(r.Unmentioned) > 0 {
		exit := "the exit "
		if len(r.Unmentioned) > 1 {
			exit = "the exits "
		}
		f.warnings([]worldeditor.Warning{{
			Text:  "The Description does not seem to mention " + exit + exitNames(r.Unmentioned) + ". The narrator reads only the Description.",
			Field: "description", Link: "Go to the Description",
		}})
	}
	f.text("description", "Description",
		"The narrator reads only this text about the Room, so mention the exits in it.", r.Description, 6)

	f.blocks = append(f.blocks, block{Heading: "Exits"})
	for _, e := range r.Exits {
		none := "No exit"
		options := append([]views.ChoiceOption{{Value: "", Label: none, Selected: e.To == ""}}, optionList(r.Others, e.To)...)
		if e.Missing {
			options = append(options, missingRoom(e.To))
		}
		c := f.choiceOf("exit_"+e.Side, strings.ToUpper(e.Side[:1])+e.Side[1:], "", options)
		exit := &exitBlock{Choice: c}
		if e.To == "" {
			exit.Add = &partAction{
				ID: f.form("add_" + e.Side).ID, Label: "+ Room " + e.Side, Class: "btn-cyan",
				Dialog: newRoomURL(key, url.Values{"from": {page.Ref.Key}, "side": {e.Side}, "screen": {string(screen)}}),
			}
		}
		if e.NoWayBack {
			exit.Note = "No way back: “" + e.Name + "” has no exit to here."
		}
		f.blocks = append(f.blocks, block{Exit: exit})
	}

	f.blocks = append(f.blocks, block{Check: &checkBlock{
		blockForm: f.form("hidden"), Name: "hidden", Label: "Hidden at first", On: r.Hidden,
		Hint: "It shows once the player has visited it, or once an Objective starts that has it as its “Place” or " +
			"under “Shows hidden Rooms”. Writing its name in a Direction does not show it.",
	}})
	if len(r.ShownBy) > 0 || r.HasHidden {
		f.parts("add_shown_by", "remove_shown_by", "Shown by Objectives",
			"Each of these has this Room under “Shows hidden Rooms”.", "+ Objective",
			r.ShownBy, r.OtherShownBy, href(world.PartObjective))
		if r.HasHidden && len(r.PlaceOf) > 0 {
			f.sentence("It is also shown by " + quoted(r.PlaceOf) + ", which has it as its “Place”.")
		}
	}
	if len(r.Regions) > 1 {
		f.choice("region", "Region", "", optionList(r.Regions, r.Region))
	}
	f.text("navigation", "Navigation", "Only the Quantifier reads this, about leaving the Room.", r.Navigation, 3)
	image := f.form("image")
	image.SaveURL += "/image"
	f.blocks = append(f.blocks, block{Images: []imageBlock{{blockForm: image, Picture: views.RoomSlot(r.Image, images)}}})
}

func regionBlocks(f *fieldSet, key ident.WorldKey, page worldeditor.PartPage, href func(world.PartKind) func(string) string, screen WorldScreen) {
	r := page.Region
	f.text("name", "Name", "", r.Name, 0)
	rooms := &eventList{Label: "Rooms", Empty: "No Room yet.", Actions: []partAction{{
		ID: f.form("add_room").ID, Label: "+ Room", Class: "btn-cyan",
		Dialog: newRoomURL(key, url.Values{"region": {page.Ref.Key}, "screen": {string(screen)}}),
	}}}
	for _, room := range r.Rooms {
		rooms.Items = append(rooms.Items, link{Href: href(world.PartRoom)(room.Key), Name: room.Name})
	}
	f.blocks = append(f.blocks, block{Events: rooms})
	travel := append([]views.ChoiceOption{{Value: "", Label: "None", Selected: r.TravelRoom == ""}}, optionList(r.AllRooms, r.TravelRoom)...)
	if r.TravelRoom != "" && !slices.ContainsFunc(r.AllRooms, func(o worldeditor.Option) bool { return o.Key == r.TravelRoom }) {
		travel = append(travel, missingRoom(r.TravelRoom))
	}
	f.choice("travel_room", "Travel Room", "The Room from which the player leaves for other Regions.", travel)
	f.blocks = append(f.blocks, block{Check: &checkBlock{
		blockForm: f.form("hidden"), Name: "hidden", Label: "Hidden at first", On: r.Hidden,
		Hint: "It shows once the player has visited one of its Rooms, or once an Objective starts that has the " +
			"Region or one of its Rooms as its “Place”, or one of its Rooms under “Shows hidden Rooms”. " +
			"Writing its name in a Direction does not show it.",
	}})
	if len(r.Directions) > 0 {
		f.blocks = append(f.blocks, block{Heading: "Travel directions"},
			block{Hint: "Optional: on which side another Region lies."})
		for _, d := range r.Directions {
			sides := []views.ChoiceOption{{Value: "", Label: "Not said", Selected: d.Side == ""}}
			for _, side := range world.CompassSides {
				sides = append(sides, views.ChoiceOption{Value: side, Label: side, Selected: side == d.Side})
			}
			f.choice("direction_"+d.Region, d.Name, "", sides)
		}
	}
}
