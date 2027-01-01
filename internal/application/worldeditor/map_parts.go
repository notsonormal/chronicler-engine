package worldeditor

import (
	"slices"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// This file holds the fields of the pages of a Room and of a Region.

// Sides are the sides on which a Room can have an exit.
var Sides = append(slices.Clone(world.CompassSides), "up", "down")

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
	for _, side := range Sides {
		exit := ExitField{Side: side}
		if to, ok := room.Exits[side]; ok {
			target, _ := w.Map.Room(to)
			exit.To, exit.Name = string(to), target.Name
			back := false
			for _, t := range target.Exits {
				back = back || t == room.ID
			}
			exit.NoWayBack = !back
			if !mentions(room.Description, side, target.Name) {
				f.Unmentioned = append(f.Unmentioned, exit)
			}
		}
		f.Exits = append(f.Exits, exit)
	}
	if strings.TrimSpace(room.Description) == "" {
		f.Unmentioned = nil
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

// sideWords are the words, as they begin, by which a Description can speak of a side.
var sideWords = map[string][]string{
	world.North: {"north"}, world.South: {"south"}, world.East: {"east"}, world.West: {"west"},
	"up":   {"up", "above", "stair", "ladder", "climb"},
	"down": {"down", "below", "beneath", "stair", "ladder", "descend"},
}

// fillerWords are words of a name that say nothing of which Room is meant.
var fillerWords = []string{"the", "a", "an", "of", "and", "to", "in", "on", "at", "room"}

// mentions says that a text can be read to speak of the exit: it has a word for the side, or a
// word of the name of the Room that the exit leads to. It is generous on purpose, because a
// warning that is wrong is worse than none.
func mentions(text, side, name string) bool {
	words := wordsOf(text)
	begins := slices.Clone(sideWords[side])
	named := wordsOf(name)
	for _, part := range named {
		if !slices.Contains(fillerWords, part) || len(named) == 1 {
			// A plural or an ending in -y does not hide the word: "stable(s)", "galler(y|ies)".
			if len(part) > 3 {
				part = strings.TrimSuffix(strings.TrimSuffix(part, "s"), "y")
			}
			begins = append(begins, part)
		}
	}
	return slices.ContainsFunc(words, func(word string) bool {
		return slices.ContainsFunc(begins, func(b string) bool { return strings.HasPrefix(word, b) })
	})
}

func wordsOf(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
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
