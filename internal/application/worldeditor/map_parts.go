package worldeditor

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/domain/worldcheck"
)

// This file holds the fields of the pages of a Room and of a Region.

// RoomFields is what the page of a Room edits.
type RoomFields struct {
	Name        string
	Description string
	Navigation  string
	Image       string
	Hidden      bool
	Region      string
	Regions     []Option
	// Exits has one entry for each of Sides. Others are the Rooms that an exit can lead to.
	Exits  []ExitField
	Others []Option
	// Unmentioned are the exits that the Description says nothing of.
	Unmentioned []ExitField
	// ShownBy are the Objectives that show the Room from their start, and OtherShownBy those that
	// can be added. PlaceOf names those that show it as their Place. HasHidden says that the Room
	// is hidden at first, by itself or by its Region.
	ShownBy, OtherShownBy []Option
	PlaceOf               []string
	HasHidden             bool
}

// ExitField is the exit on one side of a Room, with To empty when there is none.
type ExitField struct {
	// Missing says that the stored exit leads to a Room that is not on the map.
	Missing        bool
	Side, To, Name string
	// NoWayBack marks an exit whose Room has no exit back.
	NoWayBack bool
}

// RegionFields is what the page of a Region edits.
type RegionFields struct {
	Name       string
	Hidden     bool
	TravelRoom string
	// AllRooms are the Rooms that can be the Travel Room, and Rooms are those of the Region.
	AllRooms []Option
	Rooms    []Option
	// Directions has one entry for each other Region, with Side empty when none is said.
	Directions []DirectionField
}

type DirectionField struct {
	Region, Name, Side string
}

func roomFields(w world.World, room world.Room) *RoomFields {
	f := &RoomFields{
		Name: room.Name, Description: room.Description, Navigation: room.NavigationDescription,
		Image: room.ImagePath, Hidden: room.Hidden, Region: string(room.RegionID),
	}
	for _, region := range w.Map.Regions {
		f.Regions = append(f.Regions, Option{string(region.ID), region.Name})
	}
	for _, o := range RoomOptions(w) {
		if o.Key != string(room.ID) {
			f.Others = append(f.Others, o)
		}
	}
	unmentioned := worldcheck.Unmentioned(w.Map, room)
	for _, side := range world.ExitSides {
		exit := ExitField{Side: side}
		if to, ok := room.Exits[side]; ok {
			target, there := w.Map.Room(to)
			exit.To, exit.Name = string(to), target.Name
			back := false
			for _, t := range target.Exits {
				back = back || t == room.ID
			}
			exit.Missing, exit.NoWayBack = !there, there && !back
			if slices.ContainsFunc(unmentioned, func(e worldcheck.Exit) bool { return e.Side == side }) {
				f.Unmentioned = append(f.Unmentioned, exit)
			}
		}
		f.Exits = append(f.Exits, exit)
	}
	f.HasHidden = room.Hidden || slices.ContainsFunc(w.Map.Regions, func(r world.Region) bool {
		return r.ID == room.RegionID && r.Hidden
	})
	for _, key := range inStoryOrder(w.Objectives) {
		o, _ := w.Objective(key)
		option := Option{string(key), o.DisplayName()}
		switch {
		case slices.Contains(o.Shows, room.ID):
			f.ShownBy = append(f.ShownBy, option)
		case f.HasHidden:
			f.OtherShownBy = append(f.OtherShownBy, option)
		}
		if o.Place == string(room.ID) {
			f.PlaceOf = append(f.PlaceOf, o.DisplayName())
		}
	}
	return f
}

func regionFields(w world.World, region world.Region) *RegionFields {
	f := &RegionFields{
		Name: region.Name, Hidden: region.Hidden, TravelRoom: string(region.TravelRoom), AllRooms: RoomOptions(w),
	}
	for _, room := range region.Rooms {
		f.Rooms = append(f.Rooms, Option{string(room.ID), room.Name})
	}
	for _, other := range w.Map.Regions {
		if other.ID != region.ID {
			f.Directions = append(f.Directions, DirectionField{
				Region: string(other.ID), Name: other.Name, Side: region.TravelDirections[ident.RegionID(other.ID)],
			})
		}
	}
	return f
}
