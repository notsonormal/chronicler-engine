package render

import (
	"net/url"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type worldMapData struct {
	Address string
	Head    frameHead

	NewRoomURL, NewRegionURL string
	// Rooms and Moments lead to a Room of the map and to the map as the player sees it. Each value is
	// an address.
	Rooms, Moments []views.ChoiceOption
	// AtMoment says that the map is shown at a moment, and At how its Place was taken.
	AtMoment bool
	At       []sentencePart
	Areas    []mapAreaData
	Player   *playerMapData

	Drawer *mapDrawer
}

type mapAreaData struct {
	Regions []link
	Rooms   []mapRoomData
	Ways    []roommap.Way
}

type mapRoomData struct {
	worldeditor.MapRoom
	Href     string
	Selected bool
	Plus     []partAction
}

type playerMapData struct {
	roommap.Map
	// Next and Elsewhere are the areas off the drawn map, those that the story points to first.
	Next, Elsewhere []roommap.OtherPlace
}

type mapDrawer struct {
	Close string
	Part  *partData
	Links []linkGroup
}

// WorldMap draws the screen "Map" of one World under the head of the editor. images are the pictures
// that the image of the selected Room can be picked from.
func (r *Renderer) WorldMap(v worldeditor.MapScreen, images []views.PickableImage) (string, error) {
	address := MapAddress(v.Key, v.Selected)
	if v.Moment != (world.PartRef{}) {
		address = MomentAddress(v.Key, v.Moment)
	}
	base := "/fragment/worlds/" + url.PathEscape(string(v.Key))
	data := &worldMapData{
		Address:      address.String(),
		Head:         newFrameHead(v.Key, v.Name, ScreenMap, v.CanUndo, v.CanRedo, v.Tally),
		NewRegionURL: base + "/regions/new?screen=map",
	}
	if len(v.Regions) > 0 {
		data.NewRoomURL = base + "/rooms/new?screen=map"
	}
	href := func(ref world.PartRef) string { return "#" + MapAddress(v.Key, ref).String() }
	for _, room := range v.Rooms {
		ref := world.PartRef{Kind: world.PartRoom, Key: room.Key}
		data.Rooms = append(data.Rooms, views.ChoiceOption{Value: MapAddress(v.Key, ref).String(), Label: room.Name, Selected: ref == v.Selected})
	}
	for _, m := range v.Moments {
		label := "At “" + m.Name + "”"
		switch {
		case m.Ref.Kind == world.PartScenario:
			label = "At the start: “" + m.Name + "”"
		case m.Tag != "":
			label = "At the " + m.Tag + " “" + m.Name + "”"
		}
		data.Moments = append(data.Moments, views.ChoiceOption{Value: MomentAddress(v.Key, m.Ref).String(), Label: label, Selected: m.Ref == v.Moment})
	}
	if len(data.Moments) > 0 {
		all := views.ChoiceOption{Value: MapAddress(v.Key, v.Selected).String(), Label: "Every Room", Selected: v.Player == nil}
		data.Moments = append([]views.ChoiceOption{all}, data.Moments...)
	}
	for _, area := range v.Areas {
		drawn := mapAreaData{Ways: area.Ways}
		for _, region := range area.Regions {
			drawn.Regions = append(drawn.Regions, link{Href: href(world.PartRef{Kind: world.PartRegion, Key: region.Key}), Name: region.Name})
		}
		for _, room := range area.Rooms {
			ref := world.PartRef{Kind: world.PartRoom, Key: string(room.ID)}
			out := mapRoomData{MapRoom: room, Href: href(ref), Selected: ref == v.Selected}
			if out.Selected {
				for _, side := range room.FreeSides {
					out.Plus = append(out.Plus, partAction{
						ID: "world-map-add-" + side, Label: "Add a Room " + side + " of " + room.Name, Class: side,
						Dialog: newRoomURL(v.Key, url.Values{"from": {string(room.ID)}, "side": {side}, "screen": {string(ScreenMap)}}),
					})
				}
			}
			drawn.Rooms = append(drawn.Rooms, out)
		}
		data.Areas = append(data.Areas, drawn)
	}
	if v.At != nil {
		data.At = placeSentence(v.Key, *v.At)
	}
	data.AtMoment = v.Moment != (world.PartRef{})
	if v.Player != nil {
		player := &playerMapData{Map: *v.Player}
		for _, place := range v.Player.OtherPlaces {
			if place.Highlight {
				player.Next = append(player.Next, place)
			} else {
				player.Elsewhere = append(player.Elsewhere, place)
			}
		}
		data.Player = player
	}
	if v.Part != nil {
		part := partView(v.Key, *v.Part, images, ScreenMap)
		drawer := &mapDrawer{Close: href(world.PartRef{}), Part: part}
		for _, g := range v.Links {
			group := linkGroup{Title: g.Title}
			for _, l := range g.Links {
				// A Room and a Region are shown here, and the rest on their pages.
				to := PartAddress(v.Key, l.Ref)
				if l.Ref.Kind == world.PartRoom || l.Ref.Kind == world.PartRegion {
					to = MapAddress(v.Key, l.Ref)
				}
				group.Links = append(group.Links, link{Href: "#" + to.String(), Name: l.Name, Note: l.Note})
			}
			drawer.Links = append(drawer.Links, group)
		}
		data.Drawer = drawer
	}
	return r.run("worlds", worldsData{Map: data})
}
