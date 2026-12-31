package settings_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestCheckRefusesSettingsThatNoGameCanRunWith(t *testing.T) {
	t.Parallel()
	valid := func() settings.Settings {
		return settings.Settings{
			Connections: []settings.Connection{{ID: "a", Name: "Main"}, {ID: "b", Name: "Second"}},
			Slots:       settings.ConnectionSlots{Narration: "a", Quantifier: "b"},
		}
	}
	if err := valid().Check(); err != nil {
		t.Fatalf("empty optional slots and no text check mode: %v", err)
	}
	for _, tc := range []struct {
		name  string
		spoil func(*settings.Settings)
		want  string
	}{
		{"no connection", func(s *settings.Settings) { s.Connections = nil }, "at least one connection"},
		{"empty id", func(s *settings.Settings) { s.Connections[0].ID = "" }, `connection id ""`},
		{"same id twice", func(s *settings.Settings) { s.Connections[1].ID = "a" }, `connection id "a"`},
		{"blank name", func(s *settings.Settings) { s.Connections[0].Name = "   " }, "empty name"},
		{"same name in another case", func(s *settings.Settings) { s.Connections[1].Name = " MAIN " }, "used twice"},
		{"custom endpoint with no address", func(s *settings.Settings) { s.Connections[0].Provider = settings.ProviderCustom }, "needs a Base URL"},
		{"narration slot", func(s *settings.Settings) { s.Slots.Narration = "ghost" }, `narration connection "ghost"`},
		{"empty quantifier slot", func(s *settings.Settings) { s.Slots.Quantifier = "" }, `quantifier connection ""`},
		{"impersonate slot", func(s *settings.Settings) { s.Slots.Impersonate = "ghost" }, `impersonate connection "ghost"`},
		{"options slot", func(s *settings.Settings) { s.Slots.Options = "ghost" }, `options connection "ghost"`},
		{"text check mode", func(s *settings.Settings) { s.TextCheck.Mode = "bogus" }, "bogus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := valid()
			tc.spoil(&s)
			if err := s.Check(); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Check() = %v, want an error with %q", err, tc.want)
			}
		})
	}
}

func TestPresetsOfFindsTheBundleOfAMode(t *testing.T) {
	t.Parallel()
	s := settings.Settings{ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{world.ModeNovel: {System: "x"}}}
	if b, ok := s.PresetsOf(world.ModeNovel); !ok || b.System != "x" {
		t.Fatal("novel")
	}
	if _, ok := s.PresetsOf("other"); ok {
		t.Fatal("other")
	}
}

func TestSlotConnectionFallsBackToNarrationForOptionalSlots(t *testing.T) {
	t.Parallel()
	s := settings.Settings{
		Connections: []settings.Connection{{ID: "narr"}, {ID: "quant"}, {ID: "imp"}},
		Slots:       settings.ConnectionSlots{Narration: "narr", Quantifier: "quant"},
	}
	if c, ok := s.SlotConnection(preset.Impersonate); !ok || c.ID != "narr" {
		t.Fatalf("empty Impersonate slot = %q (%v), want narr", c.ID, ok)
	}
	if c, ok := s.SlotConnection(preset.Options); !ok || c.ID != "narr" {
		t.Fatalf("empty Options slot = %q (%v), want narr", c.ID, ok)
	}
	if c, ok := s.SlotConnection(preset.Quantifier); !ok || c.ID != "quant" {
		t.Fatalf("Quantifier slot = %q (%v), want quant", c.ID, ok)
	}
	s.Slots.Impersonate = "imp"
	if c, ok := s.SlotConnection(preset.Impersonate); !ok || c.ID != "imp" {
		t.Fatalf("explicit Impersonate slot = %q (%v), want imp", c.ID, ok)
	}
}

func TestAnEmptyObjectiveCheckSlotUsesTheQuantifierConnection(t *testing.T) {
	t.Parallel()
	s := settings.Settings{
		Connections: []settings.Connection{{ID: "narr"}, {ID: "quant"}, {ID: "check"}},
		Slots:       settings.ConnectionSlots{Narration: "narr", Quantifier: "quant"},
	}
	if c, ok := s.SlotConnection(preset.ObjectiveCheck); !ok || c.ID != "quant" {
		t.Fatalf("empty Objective check slot = %q (%v), want quant", c.ID, ok)
	}
	s.Slots.ObjectiveCheck = "check"
	if c, ok := s.SlotConnection(preset.ObjectiveCheck); !ok || c.ID != "check" {
		t.Fatalf("explicit Objective check slot = %q (%v), want check", c.ID, ok)
	}
}

func TestParseTextCheckModeIsStrict(t *testing.T) {
	t.Parallel()
	for _, mode := range settings.AllTextCheckModes {
		got, err := settings.ParseTextCheckMode(string(mode))
		if err != nil || got != mode {
			t.Fatalf("ParseTextCheckMode(%q) = (%q, %v)", mode, got, err)
		}
	}
	for _, bad := range []string{"", "off", "Disabled", "bogus"} {
		if _, err := settings.ParseTextCheckMode(bad); err == nil {
			t.Fatalf("ParseTextCheckMode(%q) succeeded, want error", bad)
		}
	}
}

func TestProviderAndReasoningEffortParsing(t *testing.T) {
	t.Parallel()
	if !slices.Equal(settings.SelectableProviders, []string{settings.ProviderOpenRouter, settings.ProviderOpenCodeGo, settings.ProviderNanoGPT, settings.ProviderOllama, settings.ProviderCustom}) {
		t.Fatalf("SelectableProviders = %v", settings.SelectableProviders)
	}
	for _, tc := range []struct{ wire, want string }{
		{"openrouter", settings.ProviderOpenRouter},
		{"opencode-go", settings.ProviderOpenCodeGo},
		{"ollama", settings.ProviderOllama},
		{"mock", settings.ProviderMock},
	} {
		got, err := settings.ParseProvider(tc.wire)
		if err != nil || got != tc.want {
			t.Fatalf("ParseProvider(%q) = (%q, %v)", tc.wire, got, err)
		}
		if back := settings.ProviderWireID(got); back != tc.wire {
			t.Fatalf("ProviderWireID(%q) = %q, want %q", got, back, tc.wire)
		}
	}
	if _, err := settings.ParseProvider("bogus_provider"); err == nil || !strings.Contains(err.Error(), "bogus_provider") {
		t.Fatalf("unexpected error: %v", err)
	}
	if got, err := settings.ParseReasoningEffort("  "); err != nil || got != "" {
		t.Fatalf("blank effort = (%q, %v)", got, err)
	}
	if got, err := settings.ParseReasoningEffort("high"); err != nil || got != settings.EffortHigh {
		t.Fatalf("high effort = (%q, %v)", got, err)
	}
	if _, err := settings.ParseReasoningEffort("turbo"); err == nil || !strings.Contains(err.Error(), "listed values") {
		t.Fatalf("unexpected reasoning effort error: %v", err)
	}
	order := settings.ParseProviderOrder("deepinfra, , novita ")
	if !slices.Equal(order, []string{"deepinfra", "novita"}) {
		t.Fatalf("order = %v", order)
	}
	if n, err := settings.ParseOptionalPositiveInt(" 42 ", "bad"); err != nil || n != 42 {
		t.Fatalf("positive int = (%d, %v)", n, err)
	}
	for _, bad := range []string{"abc", "0", "-5", "1.5"} {
		if _, err := settings.ParseOptionalPositiveInt(bad, "bad number"); err == nil || err.Error() != "bad number" {
			t.Fatalf("ParseOptionalPositiveInt(%q) = %v", bad, err)
		}
	}
}

func TestOrderedConnectionsNameAvailableAndDeleteRefusal(t *testing.T) {
	t.Parallel()
	s := settings.Settings{
		Connections: []settings.Connection{
			{ID: "a", Name: "Alpha"},
			{ID: "b", Name: "Beta"},
			{ID: "c", Name: "Gamma"},
			{ID: "d", Name: "Delta"},
		},
		Slots: settings.ConnectionSlots{Narration: "d", Quantifier: "b"},
	}
	ordered := s.OrderedConnections()
	var ids []string
	for _, c := range ordered {
		ids = append(ids, string(c.ID))
	}
	if !slices.Equal(ids, []string{"d", "b", "a", "c"}) {
		t.Fatalf("ordered = %v, want [d b a c]", ids)
	}
	if settings.NameAvailable(s.Connections, "  alpha ", "") {
		t.Fatal("duplicate case-insensitive name should not be available")
	}
	if !settings.NameAvailable(s.Connections, "alpha", "a") {
		t.Fatal("editing a Connection with its own name should be allowed")
	}
	if r := s.DeleteRefusal("d"); r == nil || !slices.Equal(r.Roles, []failure.Role{failure.Narrator}) || !strings.Contains(r.Message(), "Narrator") {
		t.Fatalf("narrator refusal = %+v", r)
	}
	if r := s.DeleteRefusal("b"); r == nil || !slices.Equal(r.Roles, []failure.Role{failure.Quantifier}) || !strings.Contains(r.Message(), "Quantifier") {
		t.Fatalf("quantifier refusal = %+v", r)
	}
	if r := s.DeleteRefusal("a"); r != nil {
		t.Fatalf("unused connection refusal = %+v", r)
	}
	s.Slots.Quantifier = "d"
	if r := s.DeleteRefusal("d"); r == nil || !strings.Contains(r.Message(), "Narrator and Quantifier") {
		t.Fatalf("shared refusal = %+v", r)
	}
	one := settings.Settings{
		Connections: []settings.Connection{{ID: "only", Name: "Only"}},
		Slots:       settings.ConnectionSlots{Narration: "only", Quantifier: "only"},
	}
	if r := one.DeleteRefusal("only"); r == nil || r.Message() != "Cannot delete the last connection" {
		t.Fatalf("last refusal = %+v", r)
	}
	if len(s.SlotConnections()) != 1 {
		t.Fatalf("SlotConnections should deduplicate: %+v", s.SlotConnections())
	}
}

func TestTheConnectionsInUseIncludeTheOneOfTheObjectiveCheck(t *testing.T) {
	t.Parallel()
	s := settings.Settings{
		Connections: []settings.Connection{{ID: "main", Name: "Main"}, {ID: "check", Name: "Check"}},
		Slots:       settings.ConnectionSlots{Narration: "main", Quantifier: "main", ObjectiveCheck: "check"},
	}
	var ids []ident.ConnectionID
	for _, c := range s.SlotConnections() {
		ids = append(ids, c.ID)
	}
	if !slices.Equal(ids, []ident.ConnectionID{"main", "check"}) {
		t.Fatalf("SlotConnections = %v, want main and check", ids)
	}
}

func TestAPresetBundleListsAPresetOfEveryType(t *testing.T) {
	t.Parallel()
	bundle := settings.ModePresetBundle{System: "s", Quantifier: "q", ObjectiveCheck: "c", Impersonate: "i", Options: "o"}
	want := []settings.PresetSlot{
		{Type: preset.System, ID: "s"}, {Type: preset.Quantifier, ID: "q"}, {Type: preset.ObjectiveCheck, ID: "c"},
		{Type: preset.Impersonate, ID: "i"}, {Type: preset.Options, ID: "o"},
	}
	if got := bundle.Slots(); !slices.Equal(got, want) || len(got) != len(preset.AllTypes) {
		t.Fatalf("Slots = %v, want %v", got, want)
	}
}
