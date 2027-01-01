package render_test

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/render"
)

func TestAWorldAddressReadsBackAsWritten(t *testing.T) {
	t.Parallel()
	for _, want := range []render.WorldAddress{
		{Screen: render.ScreenWorlds},
		{Screen: render.ScreenQuickSetup},
		{Screen: render.ScreenWorld, World: "keep"},
		{Screen: render.ScreenEdit, World: "a/b:c #%"},
		{Screen: render.ScreenEdit, World: "keep", Part: []string{"character", "a/b c"}},
	} {
		if got := render.ParseWorldAddress(want.String()); !reflect.DeepEqual(got, want) {
			t.Errorf("ParseAddress(%q) = %+v, want %+v", want.String(), got, want)
		}
	}
}

func TestAWorldAddressThatNamesNothingGivesTheNearestScreen(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]string{
		"": "worlds", "bogus": "worlds", "world": "worlds", "world/": "worlds", "world/%zz": "worlds",
		"world/keep/bogus": "world/keep", "world:": "worlds",
	} {
		if got := render.ParseWorldAddress(raw).String(); got != want {
			t.Errorf("ParseAddress(%q) = %q, want %q", raw, got, want)
		}
	}
}

// A tab of the browser can still hold an address of the "world:<key>" form.
func TestASelectionOfTheFormerTreeReadsAsAnAddress(t *testing.T) {
	t.Parallel()
	for old, want := range map[string]string{
		"world:keep":                        "world/keep",
		"world:keep:story":                  "world/keep/lines",
		"world:keep:characters":             "world/keep/edit",
		"world:a%2Fb:character:c%20d":       "world/a%2Fb/edit/character/c%20d",
		"world:keep:objective:find_the_key": "world/keep/edit/objective/find_the_key",
		"free:persona:nobody":               "worlds",
	} {
		if got := render.ParseWorldAddress(old).String(); got != want {
			t.Errorf("ParseWorldAddress(%q) = %q, want %q", old, got, want)
		}
	}
}
