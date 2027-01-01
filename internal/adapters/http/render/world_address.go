package render

import (
	"net/url"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
)

type WorldScreen string

const (
	ScreenWorlds     WorldScreen = "worlds"
	ScreenQuickSetup WorldScreen = "quick-setup"
	ScreenWorld      WorldScreen = "world"
	// ScreenEdit is a screen of one World, after its key.
	ScreenEdit WorldScreen = "edit"
)

// WorldAddress is a place in the Worlds tab, as the fragment of the dashboard's URL holds it:
//
//	worlds
//	quick-setup
//	world/<key>
//	world/<key>/edit[/<part>...]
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
	if len(segments) > 2 && segments[2] == string(ScreenEdit) {
		address.Screen = ScreenEdit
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
		segments = []string{string(ScreenWorld), string(a.World)}
	case ScreenEdit:
		segments = append([]string{string(ScreenWorld), string(a.World), string(ScreenEdit)}, a.Part...)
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
