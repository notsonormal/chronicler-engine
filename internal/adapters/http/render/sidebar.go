package render

import (
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
)

type sidebarData struct {
	views.Sidebar
	MapSummary    string
	NextPlaces    []roommap.OtherPlace
	OtherPlaces   []roommap.OtherPlace
	PortraitCount int
	PortraitRows  int
}

func (r *Renderer) Sidebar(v views.Sidebar) (string, error) {
	rows := 0
	if n := len(v.Characters); n > 0 {
		rows = (n + 1) / 2
	}
	var next, others []roommap.OtherPlace
	for _, place := range v.RoomMap.OtherPlaces {
		if place.Highlight {
			next = append(next, place)
		} else {
			others = append(others, place)
		}
	}
	return r.run("visual-sidebar", sidebarData{
		Sidebar:       v,
		MapSummary:    roomMapScreenReaderText(v.RoomMap),
		NextPlaces:    next,
		OtherPlaces:   others,
		PortraitCount: len(v.Characters),
		PortraitRows:  rows,
	})
}

func roomMapScreenReaderText(m roommap.Map) string {
	if !m.OnTheRoad && m.Title == "" && len(m.Rooms) == 0 && len(m.OtherPlaces) == 0 {
		return ""
	}
	var b strings.Builder
	if m.OnTheRoad {
		b.WriteString("You are on the Road.")
	} else if m.Title != "" {
		fmt.Fprintf(&b, "Map of %s.", m.Title)
		for _, room := range m.Rooms {
			if room.Here {
				fmt.Fprintf(&b, " You are in %s.", room.Name)
				break
			}
		}
	}
	var points []string
	for _, room := range m.Rooms {
		if room.Highlight {
			points = append(points, room.Name)
		}
	}
	for _, place := range m.OtherPlaces {
		if place.Highlight {
			points = append(points, place.Name)
		}
	}
	if len(points) > 0 {
		fmt.Fprintf(&b, " The story points to %s.", strings.Join(points, " and "))
	}
	names := map[ident.RoomID]string{}
	var rooms []string
	for _, room := range m.Rooms {
		names[room.ID] = room.Name
		if !room.TravelExit {
			rooms = append(rooms, room.Name)
		}
	}
	var steps []string
	for _, way := range m.Ways {
		if way.Route {
			steps = append(steps, names[way.From]+" to "+names[way.To])
		}
	}
	if len(steps) > 0 {
		fmt.Fprintf(&b, " The way there: %s.", strings.Join(steps, ", "))
	}
	if len(rooms) == 0 {
		b.WriteString(" Rooms: none.")
	} else {
		fmt.Fprintf(&b, " Rooms: %s.", strings.Join(rooms, ", "))
	}
	if len(m.OtherPlaces) > 0 {
		places := make([]string, len(m.OtherPlaces))
		for i, place := range m.OtherPlaces {
			places[i] = place.Name
		}
		fmt.Fprintf(&b, " Other places: %s.", strings.Join(places, ", "))
	}
	return b.String()
}
