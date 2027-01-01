package world

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

// TravelDirection says on which compass side another Region lies.
type TravelDirection struct {
	To   ident.RegionID
	Side string
}

// RegionEdit holds the fields to change. A nil or empty field changes nothing, and so does a value
// that the Region already has. An edit names one travel direction that comes or goes.
type RegionEdit struct {
	Name   *string
	Hidden *bool
	// TravelRoom is a Room of any Region, or "" for none.
	TravelRoom *ident.RoomID

	SetDirection    TravelDirection
	RemoveDirection ident.RegionID
}

// AddRegion puts a new Region without Rooms at the end of the map.
func (w *World) AddRegion(name, tag string) (ident.RegionID, error) {
	name, key, err := newNamed(name, "Region", tag)
	if err != nil {
		return "", err
	}
	if w.hasPlace(key) {
		return "", keyTaken("Region", key)
	}
	w.Map.Regions = append(slices.Clone(w.Map.Regions), Region{ID: ident.RegionID(key), Name: name})
	return ident.RegionID(key), nil
}

// EditRegion changes the fields that edit names.
func (w *World) EditRegion(id ident.RegionID, edit RegionEdit) (AlsoChanged, error) {
	i := w.regionIndex(id)
	if i < 0 {
		return AlsoChanged{}, partMissing("Region", string(id))
	}
	region := w.Map.Regions[i].Clone()
	if err := setName(&region.Name, edit.Name, "Region"); err != nil {
		return AlsoChanged{}, err
	}
	if edit.Hidden != nil {
		region.Hidden = *edit.Hidden
	}
	if room := edit.TravelRoom; room != nil && *room != region.TravelRoom {
		if _, ok := w.Map.Room(*room); !ok && *room != "" {
			return AlsoChanged{}, errtext.Errorf("The map has no Room '%s'.", *room)
		}
		region.TravelRoom = *room
	}
	delete(region.TravelDirections, edit.RemoveDirection)
	if d := edit.SetDirection; d != (TravelDirection{}) && region.TravelDirections[d.To] != d.Side {
		switch {
		case d.To == id || !w.Map.HasRegion(d.To):
			return AlsoChanged{}, errtext.Errorf("A travel direction names another Region, and '%s' is none.", d.To)
		case d.Side != "north" && d.Side != "south" && d.Side != "east" && d.Side != "west":
			return AlsoChanged{}, errtext.Errorf("A travel direction is north, south, east or west, not “%s”.", d.Side)
		}
		region.TravelDirections[d.To] = d.Side
	}
	regions := slices.Clone(w.Map.Regions)
	regions[i] = region
	w.Map.Regions = regions
	return AlsoChanged{}, nil
}

// DeleteRegion takes a Region without Rooms off the map.
func (w *World) DeleteRegion(id ident.RegionID) (AlsoChanged, error) {
	i := w.regionIndex(id)
	if i < 0 {
		return AlsoChanged{}, partMissing("Region", string(id))
	}
	if r := w.Map.Regions[i]; len(r.Rooms) > 0 {
		return AlsoChanged{}, errtext.Errorf("The Region “%s” still has Rooms. Delete them or move them first.", r.Name)
	}
	var changes AlsoChanged
	next := w.Map.Clone()
	next.Regions = slices.Delete(next.Regions, i, i+1)
	for _, r := range next.Regions {
		if _, ok := r.TravelDirections[id]; ok {
			delete(r.TravelDirections, id)
			changes.Regions = append(changes.Regions, r.ID)
		}
	}
	w.Map = next
	w.forgetPlace(string(id), &changes)
	for _, t := range w.Triggers {
		if t.RegionID == id {
			changes.Stranded = append(changes.Stranded, t.Key)
		}
	}
	return changes, nil
}

func (w World) regionIndex(id ident.RegionID) int {
	return slices.IndexFunc(w.Map.Regions, func(r Region) bool { return r.ID == id })
}
