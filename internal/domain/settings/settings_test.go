package settings_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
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
		{"unknown mode default key", func(s *settings.Settings) {
			s.ModeDefaults = map[world.NarratorMode]settings.ModePresetBundle{"bogus": {System: "s"}}
		}, `unknown narrator mode "bogus"`},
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

func TestZeroConnectionSettingsCheckAndFirstConnectionFillsRoleSlots(t *testing.T) {
	t.Parallel()
	empty := settings.Settings{}
	if !empty.IsZero() {
		t.Fatal("empty Settings should be zero")
	}
	if err := empty.Check(); err != nil {
		t.Fatalf("zero-Connection Settings Check() = %v", err)
	}
	filled := empty.WithConnection(settings.Connection{ID: "first", Name: "First", Provider: settings.ProviderMock, Model: "m"})
	if filled.Slots.Narration != "first" || filled.Slots.Quantifier != "first" {
		t.Fatalf("first Connection slots = %+v", filled.Slots)
	}
	if err := filled.Check(); err != nil {
		t.Fatalf("first Connection Check() = %v", err)
	}
	second := filled.WithConnection(settings.Connection{ID: "second", Name: "Second", Provider: settings.ProviderMock, Model: "m"})
	if second.Slots.Narration != "first" || second.Slots.Quantifier != "first" {
		t.Fatalf("second Connection changed slots to %+v", second.Slots)
	}
	if len(empty.Connections) != 0 {
		t.Fatal("WithConnection mutated the receiver")
	}
	withSlot := settings.Settings{Slots: settings.ConnectionSlots{Narration: "ghost"}}
	if err := withSlot.Check(); err == nil || !strings.Contains(err.Error(), "narration connection") {
		t.Fatalf("zero-Connection Settings with a slot Check() = %v", err)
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

func TestRequiredSlotConnectionDistinguishesNoConnectionFromMissingSlot(t *testing.T) {
	t.Parallel()
	if _, err := (settings.Settings{}).RequiredSlotConnection(preset.System); !errors.Is(err, settings.ErrNoConnection) {
		t.Fatalf("no Connections error = %v, want ErrNoConnection", err)
	}
	missing := settings.Settings{Connections: []settings.Connection{{ID: "a", Name: "A"}}}
	if _, err := missing.RequiredSlotConnection(preset.System); err == nil || err.Error() != "a Role names a Connection that the settings do not hold" {
		t.Fatalf("missing slot error = %v", err)
	}
	ok := settings.Settings{
		Connections: []settings.Connection{{ID: "a", Name: "A"}},
		Slots:       settings.ConnectionSlots{Narration: "a", Quantifier: "a"},
	}
	if c, err := ok.RequiredSlotConnection(preset.Quantifier); err != nil || c.ID != "a" {
		t.Fatalf("RequiredSlotConnection = %+v, %v", c, err)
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
	if !slices.Equal(settings.SelectableProviders, []string{settings.ProviderOpenRouter, settings.ProviderOpenCodeGo, settings.ProviderNanoGPT, settings.ProviderNeuralWatt, settings.ProviderOllama, settings.ProviderCustom}) {
		t.Fatalf("SelectableProviders = %v", settings.SelectableProviders)
	}
	for _, tc := range []struct{ wire, want string }{
		{"openrouter", settings.ProviderOpenRouter},
		{"opencode-go", settings.ProviderOpenCodeGo},
		{"neuralwatt", settings.ProviderNeuralWatt},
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

func TestDeleteConnectionAndModeDefaultDomainRules(t *testing.T) {
	t.Parallel()
	cfg := settings.Settings{
		Connections: []settings.Connection{{ID: "main", Name: "Main"}, {ID: "aux", Name: "Aux"}},
		Slots: settings.ConnectionSlots{
			Narration:      "main",
			Quantifier:     "main",
			ObjectiveCheck: "aux",
			Impersonate:    "aux",
			Options:        "aux",
		},
	}
	if _, err := cfg.DeleteConnection("missing"); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("missing DeleteConnection = %v", err)
	}
	if _, err := cfg.DeleteConnection("main"); !errors.Is(err, errtext.ErrInUse) {
		t.Fatalf("required DeleteConnection = %v", err)
	}
	next, err := cfg.DeleteConnection("aux")
	if err != nil {
		t.Fatalf("valid DeleteConnection = %v", err)
	}
	if len(next.Connections) != 1 || next.Slots.ObjectiveCheck != "" || next.Slots.Impersonate != "" || next.Slots.Options != "" {
		t.Fatalf("DeleteConnection did not clear optional slots: %+v", next)
	}
	if len(cfg.Connections) != 2 || cfg.Slots.Options != "aux" {
		t.Fatalf("DeleteConnection mutated receiver: %+v", cfg)
	}

	both := []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}
	sysNovel := preset.Preset{ID: "sys-n", Name: "Sys N", Type: preset.System, AllowedModes: []world.NarratorMode{world.ModeNovel}}
	quant := preset.Preset{ID: "q-both", Name: "Q Both", Type: preset.Quantifier, AllowedModes: both}
	lookup := settings.PresetLookup([]preset.Preset{sysNovel, quant})

	if _, err := next.WithModeDefault("bogus", sysNovel); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("bad mode WithModeDefault = %v", err)
	}
	if _, err := next.WithModeDefault(world.ModeInteractiveFiction, sysNovel); !errors.Is(err, errtext.ErrPresetModeNotAllowed) || !strings.Contains(err.Error(), "Sys N") {
		t.Fatalf("disallowed WithModeDefault = %v", err)
	}
	badKind := preset.Preset{ID: "bad-kind", Name: "Bad", Type: "bogus", AllowedModes: both}
	if _, err := next.WithModeDefault(world.ModeNovel, badKind); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("bad kind WithModeDefault = %v", err)
	}
	withMD, err := next.WithModeDefault(world.ModeNovel, sysNovel)
	if err != nil {
		t.Fatalf("WithModeDefault = %v", err)
	}
	if !withMD.UsesPreset("sys-n") || withMD.UsesPreset("q-both") {
		t.Fatalf("UsesPreset unexpected on %+v", withMD.ModeDefaults)
	}
	if err := withMD.CheckModeDefaults(lookup); err != nil {
		t.Fatalf("valid CheckModeDefaults = %v", err)
	}
	badType := settings.Settings{
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel: {System: "q-both"},
		},
	}
	if err := badType.CheckModeDefaults(lookup); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("wrong preset type CheckModeDefaults = %v", err)
	}
	missingID := settings.Settings{
		ModeDefaults: map[world.NarratorMode]settings.ModePresetBundle{
			world.ModeNovel: {System: "missing"},
		},
	}
	if err := missingID.CheckModeDefaults(lookup); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("missing preset CheckModeDefaults = %v", err)
	}

	base := settings.ModePresetBundle{System: "missing", Quantifier: "q-both"}
	if err := settings.CheckBundleTransition(base, base, world.ModeNovel, world.ModeNovel, false, lookup); err != nil {
		t.Fatalf("unchanged missing preset should pass when mode unchanged: %v", err)
	}
	if err := settings.CheckBundleTransition(base, base, world.ModeNovel, world.ModeInteractiveFiction, false, lookup); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("unchanged missing preset on mode change = %v", err)
	}
}

func TestWithInitialConnectionsFillsOnlySettingsWithoutConnections(t *testing.T) {
	t.Parallel()
	defaults := settings.Settings{
		Connections: []settings.Connection{{ID: "file", Name: "File"}},
		Slots:       settings.ConnectionSlots{Narration: "file", Quantifier: "file"},
	}
	stored := settings.Settings{TextCheck: settings.TextCheck{Mode: settings.TextCheckSpell}}
	filled, changed := stored.WithInitialConnections(defaults)
	if !changed {
		t.Fatal("WithInitialConnections reported no change")
	}
	if len(filled.Connections) != 1 || filled.Connections[0].ID != "file" {
		t.Fatalf("Connections = %+v", filled.Connections)
	}
	if filled.Slots.Narration != "file" || filled.Slots.Quantifier != "file" {
		t.Fatalf("Slots = %+v", filled.Slots)
	}
	if filled.TextCheck.Mode != settings.TextCheckSpell {
		t.Fatalf("stored TextCheck changed: %+v", filled.TextCheck)
	}
	if len(stored.Connections) != 0 {
		t.Fatal("WithInitialConnections mutated its receiver")
	}

	existing := settings.Settings{
		Connections: []settings.Connection{{ID: "stored", Name: "Stored"}},
		Slots:       settings.ConnectionSlots{Narration: "stored", Quantifier: "stored"},
	}
	kept, changed := existing.WithInitialConnections(defaults)
	if changed {
		t.Fatal("WithInitialConnections reported a change for existing Connections")
	}
	if len(kept.Connections) != 1 || kept.Connections[0].ID != "stored" || kept.Slots.Narration != "stored" {
		t.Fatalf("WithInitialConnections changed existing Connections: %+v", kept)
	}
	noDefaults, changed := stored.WithInitialConnections(settings.Settings{})
	if changed {
		t.Fatal("WithInitialConnections reported a change with no defaults")
	}
	if len(noDefaults.Connections) != 0 || noDefaults.Slots != (settings.ConnectionSlots{}) {
		t.Fatalf("WithInitialConnections with no defaults = %+v", noDefaults)
	}
}
