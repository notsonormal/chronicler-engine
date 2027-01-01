package render

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type WorldScreen string

const (
	ScreenWorlds     WorldScreen = "worlds"
	ScreenQuickSetup WorldScreen = "quick-setup"
	ScreenWorld      WorldScreen = "world"
	// ScreenEdit is a screen of one World, after its key.
	ScreenEdit WorldScreen = "edit"
	// ScreenLines is the screen "Story lines" of one World.
	ScreenLines WorldScreen = "lines"
	// ScreenMap is the screen "Map" of one World.
	ScreenMap WorldScreen = "map"
	// ScreenCheck is the screen "Check this World".
	ScreenCheck WorldScreen = "check"
	// ScreenTry is the screen "Try it".
	ScreenTry WorldScreen = "try"
)

// partWords is the word of the address for each kind of part, after the term of the glossary. The
// World settings have none: they are the edit screen itself.
var partWords = map[world.PartKind]string{
	world.PartScenario:  "scenario",
	world.PartObjective: "objective",
	world.PartTrigger:   "trigger",
	world.PartRegion:    "region",
	world.PartRoom:      "room",
	world.PartCharacter: "character",
	world.PartPersona:   "persona",
	world.PartLoreEntry: "lore",
}

// PartAddress is the one address of a part of a World.
func PartAddress(key ident.WorldKey, part world.PartRef) WorldAddress {
	address := WorldAddress{Screen: ScreenEdit, World: key}
	if word, ok := partWords[part.Kind]; ok {
		address.Part = []string{word, part.Key}
	}
	return address
}

// LinesAddress is the screen "Story lines", with an Objective selected if objective is not empty.
func LinesAddress(key ident.WorldKey, objective ident.ObjectiveKey) WorldAddress {
	address := WorldAddress{Screen: ScreenLines, World: key}
	if objective != "" {
		address.Part = []string{partWords[world.PartObjective], string(objective)}
	}
	return address
}

// MapAddress is the screen "Map", with a Room or a Region selected if part is one.
func MapAddress(key ident.WorldKey, part world.PartRef) WorldAddress {
	address := WorldAddress{Screen: ScreenMap, World: key}
	if part.Kind == world.PartRoom || part.Kind == world.PartRegion {
		address.Part = []string{partWords[part.Kind], part.Key}
	}
	return address
}

// MomentAddress is the screen "Map" as the player sees it at an Objective, an Event or a Nudge.
func MomentAddress(key ident.WorldKey, moment world.PartRef) WorldAddress {
	address := MapAddress(key, world.PartRef{})
	address.Part = []string{partWords[moment.Kind], moment.Key}
	return address
}

const versionWord = "version"

// VersionAddress is the World page as an earlier version of the World holds it.
func VersionAddress(key ident.WorldKey, number int) WorldAddress {
	return WorldAddress{Screen: ScreenWorld, World: key, Part: []string{versionWord, strconv.Itoa(number)}}
}

// Version is the number of the version that the address names.
func (a WorldAddress) Version() (int, bool) {
	if len(a.Part) != 2 || a.Part[0] != versionWord {
		return 0, false
	}
	number, err := strconv.Atoi(a.Part[1])
	return number, err == nil
}

// SelectedPart is the part that the address names, and the World settings when it names none.
func (a WorldAddress) SelectedPart() world.PartRef {
	if len(a.Part) == 2 && a.Part[1] != "" {
		for kind, word := range partWords {
			if word == a.Part[0] {
				return world.PartRef{Kind: kind, Key: a.Part[1]}
			}
		}
	}
	return world.PartRef{Kind: world.PartSettings}
}

// WorldAddress is a place in the Worlds tab, as the fragment of the dashboard's URL holds it:
//
//	worlds
//	quick-setup
//	world/<key>[/version/<number>]
//	world/<key>/edit[/<kind>/<part>]
//	world/<key>/check
//	world/<key>/try[/scenario|objective/<part>]
//	world/<key>/lines[/objective/<part>]
//	world/<key>/map[/<room or region>/<part> | /<objective or trigger>/<part>]
//
// Each part of a path is escaped, so a key can hold any character.
type WorldAddress struct {
	Screen WorldScreen
	World  ident.WorldKey
	// Part names what is selected on the screen. It is empty for the screen as a whole.
	Part []string
}

// ParseWorldAddress never fails: an address that names no screen gives the nearest one that exists.
func ParseWorldAddress(raw string) WorldAddress {
	if rest, old := strings.CutPrefix(raw, oldAddressPrefix); old {
		raw = fromOldAddress(rest)
	}
	segments := strings.Split(raw, "/")
	for i, segment := range segments {
		decoded, err := url.PathUnescape(segment)
		if err != nil {
			return WorldAddress{Screen: ScreenWorlds}
		}
		segments[i] = decoded
	}
	switch {
	case segments[0] == string(ScreenQuickSetup):
		return WorldAddress{Screen: ScreenQuickSetup}
	case segments[0] != string(ScreenWorld) || len(segments) < 2 || segments[1] == "":
		return WorldAddress{Screen: ScreenWorlds}
	}
	address := WorldAddress{Screen: ScreenWorld, World: ident.WorldKey(segments[1])}
	if len(segments) > 3 && segments[2] == versionWord {
		address.Part = segments[2:4]
	}
	if len(segments) > 2 && slices.Contains([]WorldScreen{ScreenEdit, ScreenLines, ScreenMap, ScreenCheck, ScreenTry}, WorldScreen(segments[2])) {
		address.Screen = WorldScreen(segments[2])
		if len(segments) > 3 {
			address.Part = segments[3:]
		}
	}
	return address
}

func (a WorldAddress) String() string {
	var segments []string
	switch a.Screen {
	case ScreenWorld:
		segments = append([]string{string(ScreenWorld), string(a.World)}, a.Part...)
	case ScreenEdit, ScreenLines, ScreenMap, ScreenCheck, ScreenTry:
		segments = append([]string{string(ScreenWorld), string(a.World), string(a.Screen)}, a.Part...)
	case ScreenQuickSetup, ScreenWorlds:
		segments = []string{string(a.Screen)}
	default:
		segments = []string{string(ScreenWorlds)}
	}
	for i, segment := range segments {
		segments[i] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

// oldAddressPrefix starts a selection of the tree that the editor replaced. A tab of the browser
// can still hold one: "world:<key>", "world:<key>:<group or story>" or "world:<key>:<kind>:<part>".
const oldAddressPrefix = "world:"

func fromOldAddress(rest string) string {
	parts := strings.Split(rest, ":")
	address := string(ScreenWorld) + "/" + parts[0]
	switch {
	case len(parts) == 2 && parts[1] == "story":
		return address + "/" + string(ScreenLines)
	case len(parts) == 2:
		return address + "/" + string(ScreenEdit)
	case len(parts) == 3:
		return address + "/" + string(ScreenEdit) + "/" + parts[1] + "/" + parts[2]
	}
	return address
}
