package render

import (
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/roommap"
)

// sidebarData is the sidebar's read model plus the presentation values that the template
// needs: the text for a screen reader and the row count that sizes the portraits.
type sidebarData struct {
	views.Sidebar
	MapSummary    string
	PortraitCount int
	PortraitRows  int
}

// Sidebar renders the visual sidebar: the Room map and picture box, and the portraits.
func (r *Renderer) Sidebar(v views.Sidebar) (string, error) {
	rows := 0
	if n := len(v.Characters); n > 0 {
		rows = (n + 1) / 2
	}
	return r.run("visual-sidebar", sidebarData{
		Sidebar:       v,
		MapSummary:    roomMapSummary(v.RoomMap),
		PortraitCount: len(v.Characters),
		PortraitRows:  rows,
	})
}

// roomMapSummary is the map's text for a screen reader: where the Persona is, where the
// story points, the Rooms and the other places.
func roomMapSummary(m roommap.Map) string {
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
	names := make([]string, len(m.Rooms))
	for i, room := range m.Rooms {
		names[i] = room.Name
	}
	if len(names) == 0 {
		b.WriteString(" Rooms: none.")
	} else {
		fmt.Fprintf(&b, " Rooms: %s.", strings.Join(names, ", "))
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
