package render

import (
	"net/url"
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

// roomBlocks are the fields of a Room. screen is the screen that they stand on.
func roomBlocks(f *fieldSet, key ident.WorldKey, page worldeditor.PartPage, images []views.PickableImage, screen WorldScreen) {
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
		c := f.choiceOf("exit_"+e.Side, strings.ToUpper(e.Side[:1])+e.Side[1:], "",
			append([]views.ChoiceOption{{Value: "", Label: none, Selected: e.To == ""}}, optionList(r.Others, e.To)...))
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
		blockForm: f.form("hidden"), Name: "hidden", Label: "Hidden until the player visits it or an Objective names it", On: r.Hidden,
	}})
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
	f.choice("travel_room", "Travel Room", "The Room from which the player leaves for other Regions.",
		append([]views.ChoiceOption{{Value: "", Label: "None", Selected: r.TravelRoom == ""}}, optionList(r.AllRooms, r.TravelRoom)...))
	f.blocks = append(f.blocks, block{Check: &checkBlock{
		blockForm: f.form("hidden"), Name: "hidden", Label: "Hidden until the player visits one of its Rooms or an Objective names it", On: r.Hidden,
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
