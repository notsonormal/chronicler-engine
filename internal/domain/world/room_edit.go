package world

import (
	"maps"
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// Exit is one way out of a Room.
type Exit struct {
	Room ident.RoomID
	Side string
	To   ident.RoomID
}

// The sides of the compass.
const (
	North = "north"
	South = "south"
	East  = "east"
	West  = "west"
)

// CompassSides are the sides on which a Region can lie, and four of the sides of an exit.
var CompassSides = []string{North, South, East, West}

// ExitSides are the sides on which a Room can have an exit.
var ExitSides = []string{North, South, East, West, "up", "down"}

var oppositeSides = map[string]string{
	North: South, South: North, East: West, West: East, "up": "down", "down": "up",
}

// OppositeSide is the side of the way back, or "" for a side that has none.
func OppositeSide(side string) string { return oppositeSides[side] }

// RoomExit is an exit to set: the side of the Room and where it leads.
type RoomExit struct {
	Side string
	To   ident.RoomID
}

// RoomEdit holds the fields to change. A nil or empty field changes nothing, and so does a value
// that the Room already has. An edit names one exit that comes or goes.
type RoomEdit struct {
	Name        *string
	Description *string
	// Navigation is what only the Quantifier reads about leaving the Room.
	Navigation *string
	ImagePath  *string
	Hidden     *bool
	Region     *ident.RegionID

	SetExit    RoomExit
	RemoveExit string

	// AddShownBy and RemoveShownBy name an Objective that shows this Room from its start.
	AddShownBy    ident.ObjectiveKey
	RemoveShownBy ident.ObjectiveKey
}

// AddRoom puts a new Room at the end of the Region.
func (w *World) AddRoom(region ident.RegionID, name, tag string) (ident.RoomID, error) {
	name, key, err := newNamed(name, "Room", tag)
	if err != nil {
		return "", err
	}
	i := w.regionIndex(region)
	if i < 0 {
		return "", partMissing("Region", string(region))
	}
	if w.hasPlace(key) {
		return "", keyTaken("Room", key)
	}
	regions := slices.Clone(w.Map.Regions)
	regions[i].Rooms = append(slices.Clone(regions[i].Rooms), Room{ID: ident.RoomID(key), Name: name})
	w.Map.Regions = regions
	return ident.RoomID(key), nil
}

// AddRoomBeside puts a new Room into the Region of from, with an exit on that side of from to it
// and its way back. The side must be free.
func (w *World) AddRoomBeside(from ident.RoomID, side, name, tag string) (ident.RoomID, AlsoChanged, error) {
	room, ok := w.Map.Room(from)
	if !ok {
		return "", AlsoChanged{}, partMissing("Room", string(from))
	}
	if _, taken := room.Exits[side]; taken {
		return "", AlsoChanged{}, errtext.Errorf("“%s” already has an exit %s.", room.Name, side)
	}
	next := *w
	id, err := next.AddRoom(room.RegionID, name, tag)
	if err != nil {
		return "", AlsoChanged{}, err
	}
	changes, err := next.EditRoom(from, RoomEdit{SetExit: RoomExit{Side: side, To: id}})
	if err != nil {
		return "", AlsoChanged{}, err
	}
	*w = next
	return id, changes, nil
}

// EditRoom changes the fields that edit names. A new exit also gets its way back when that side of
// the other Room is free, and an exit that goes takes its way back with it.
func (w *World) EditRoom(id ident.RoomID, edit RoomEdit) (AlsoChanged, error) {
	var changes AlsoChanged
	next := w.Map.Clone()
	room := mapRoom(next, id)
	if room == nil {
		return changes, partMissing("Room", string(id))
	}
	if err := setName(&room.Name, edit.Name, "Room"); err != nil {
		return changes, err
	}
	setText(&room.Description, edit.Description)
	setText(&room.NavigationDescription, edit.Navigation)
	setText(&room.ImagePath, edit.ImagePath)
	if edit.Hidden != nil {
		room.Hidden = *edit.Hidden
	}
	if edit.RemoveExit != "" {
		removeExit(next, room, edit.RemoveExit, &changes)
	}
	if err := setExit(next, room, edit.SetExit, &changes); err != nil {
		return AlsoChanged{}, err
	}
	// Last, because it moves the Room that room points at.
	if err := moveRoom(&next, id, edit.Region); err != nil {
		return AlsoChanged{}, err
	}
	if err := w.editShownBy(id, edit.AddShownBy, edit.RemoveShownBy, &changes); err != nil {
		return AlsoChanged{}, err
	}
	w.Map = next
	return changes, nil
}

// editShownBy puts the Room into what an Objective shows, or takes it out.
func (w *World) editShownBy(id ident.RoomID, add, remove ident.ObjectiveKey, changes *AlsoChanged) error {
	if add != "" {
		if _, ok := w.Objective(add); !ok {
			return partMissing("Objective", string(add))
		}
	}
	// Only whole lists are replaced, because a version for Undo may share the old ones.
	objectives := slices.Clone(w.Objectives)
	for i, o := range objectives {
		switch {
		case o.Key == add && !slices.Contains(o.Shows, id):
			objectives[i].Shows = with(o.Shows, id)
		case o.Key == remove && slices.Contains(o.Shows, id):
			objectives[i].Shows = without(o.Shows, id)
		default:
			continue
		}
		changes.Objectives = append(changes.Objectives, o.Key)
	}
	w.Objectives = objectives
	return nil
}

// DeleteRoom takes a Room off the map, with the exits to it and what the Objectives say of it.
// A store refuses it while a Game stands there.
func (w *World) DeleteRoom(id ident.RoomID) (AlsoChanged, error) {
	room, ok := w.Map.Room(id)
	if !ok {
		return AlsoChanged{}, partMissing("Room", string(id))
	}
	for _, sc := range w.Scenarios {
		if sc.StartingRoomID == id {
			return AlsoChanged{}, errtext.Errorf("The starting scenario “%s” starts in “%s”. Give it another Room first.", sc.Name, room.Name)
		}
	}
	for _, region := range w.Map.Regions {
		if region.TravelRoom == id {
			return AlsoChanged{}, errtext.Errorf("“%s” is the Travel Room of the Region “%s”. Give the Region another one first.", room.Name, region.Name)
		}
	}
	var changes AlsoChanged
	next := w.Map.Clone()
	for i := range next.Regions {
		next.Regions[i].Rooms = slices.DeleteFunc(next.Regions[i].Rooms, func(r Room) bool { return r.ID == id })
		for _, other := range next.Regions[i].Rooms {
			for _, side := range slices.Sorted(maps.Keys(other.Exits)) {
				if other.Exits[side] == id {
					delete(other.Exits, side)
					changes.GoneExits = append(changes.GoneExits, Exit{Room: other.ID, Side: side, To: id})
				}
			}
		}
	}
	w.Map = next
	w.forgetPlace(string(id), id, &changes)
	for _, t := range w.Triggers {
		if t.RoomID == id {
			changes.Stranded = append(changes.Stranded, t.Key)
		}
	}
	return changes, nil
}

// forgetPlace takes a deleted Room or Region out of what the Objectives say of the map. goneRoom is
// the deleted Room, and "" when a Region went, because Shows names only Rooms. A place stays while
// the map still has a Room or a Region with its id.
func (w *World) forgetPlace(id string, goneRoom ident.RoomID, changes *AlsoChanged) {
	lost := !w.hasPlace(id)
	objectives := slices.Clone(w.Objectives)
	for i, o := range objectives {
		shows := without(o.Shows, goneRoom)
		placeGone := lost && o.Place == id
		if !placeGone && len(shows) == len(o.Shows) {
			continue
		}
		if placeGone {
			objectives[i].Place = ""
		}
		objectives[i].Shows = shows
		changes.Objectives = append(changes.Objectives, o.Key)
	}
	w.Objectives = objectives
}

// mapRoom points at the Room in m, which the caller owns.
func mapRoom(m Map, id ident.RoomID) *Room {
	for _, region := range m.Regions {
		for i := range region.Rooms {
			if region.Rooms[i].ID == id {
				return &region.Rooms[i]
			}
		}
	}
	return nil
}

func setExit(m Map, room *Room, exit RoomExit, changes *AlsoChanged) error {
	if exit == (RoomExit{}) || exit.To != "" && room.Exits[exit.Side] == exit.To {
		return nil
	}
	target := mapRoom(m, exit.To)
	switch {
	case OppositeSide(exit.Side) == "":
		return errtext.Errorf("An exit leads north, south, east, west, up or down, not “%s”.", exit.Side)
	case target == nil:
		return noRoom(exit.To)
	case target == room:
		return errtext.Errorf("An exit of “%s” cannot lead back into it.", room.Name)
	}
	removeExit(m, room, exit.Side, changes)
	room.Exits[exit.Side] = exit.To
	back := OppositeSide(exit.Side)
	switch target.Exits[back] {
	case room.ID:
	case "":
		target.Exits[back] = room.ID
		changes.NewExits = append(changes.NewExits, Exit{Room: target.ID, Side: back, To: room.ID})
	default:
		changes.OneWay = append(changes.OneWay, Exit{Room: room.ID, Side: exit.Side, To: exit.To})
	}
	return nil
}

// removeExit takes away the exit on side, and the way back from the opposite side.
func removeExit(m Map, room *Room, side string, changes *AlsoChanged) {
	to, ok := room.Exits[side]
	if !ok {
		return
	}
	delete(room.Exits, side)
	back := OppositeSide(side)
	if target := mapRoom(m, to); target != nil && back != "" && target.Exits[back] == room.ID {
		delete(target.Exits, back)
		changes.GoneExits = append(changes.GoneExits, Exit{Room: to, Side: back, To: room.ID})
	}
}

func moveRoom(m *Map, id ident.RoomID, to *ident.RegionID) error {
	if to == nil {
		return nil
	}
	target := slices.IndexFunc(m.Regions, func(r Region) bool { return r.ID == *to })
	if target < 0 {
		return errtext.Errorf("The map has no Region '%s'.", *to)
	}
	for i := range m.Regions {
		at := slices.IndexFunc(m.Regions[i].Rooms, func(r Room) bool { return r.ID == id })
		if at < 0 || i == target {
			continue
		}
		room := m.Regions[i].Rooms[at]
		room.RegionID = ""
		m.Regions[i].Rooms = slices.Delete(m.Regions[i].Rooms, at, at+1)
		m.Regions[target].Rooms = append(m.Regions[target].Rooms, room)
		return nil
	}
	return nil
}

// hasPlace says that a Room or a Region has this id. The two share one name space, as an Event and
// an Objective name either.
func (w World) hasPlace(id string) bool {
	_, room := w.Map.Room(ident.RoomID(id))
	return room || w.Map.HasRegion(ident.RegionID(id))
}
