package presets_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type presetRefModel struct {
	builtIns map[ident.PresetID]preset.Preset
	custom   map[ident.PresetID]preset.Preset
	defaults map[world.NarratorMode]settings.ModePresetBundle
	games    map[ident.GameID]story.GameSettings
	gameSeq  int
}

func newPresetRefModel(shipped ports.Shipped) *presetRefModel {
	m := &presetRefModel{
		builtIns: make(map[ident.PresetID]preset.Preset, len(shipped.Presets)),
		custom:   map[ident.PresetID]preset.Preset{},
		defaults: maps.Clone(shipped.DefaultSettings.ModeDefaults),
		games:    map[ident.GameID]story.GameSettings{},
	}
	for _, p := range shipped.Presets {
		cp := p
		cp.IsDefault = true
		cp.AllowedModes = slices.Clone(p.AllowedModes)
		m.builtIns[p.ID] = cp
	}
	return m
}

func (m *presetRefModel) lookup(id ident.PresetID) (preset.Preset, bool) {
	if p, ok := m.builtIns[id]; ok {
		return p, true
	}
	p, ok := m.custom[id]
	return p, ok
}

func (m *presetRefModel) nameAvailable(kind preset.Type, name string, except ident.PresetID) bool {
	key := strings.ToLower(strings.TrimSpace(name))
	check := func(p preset.Preset) bool {
		if p.Type != kind || (except != "" && p.ID == except) {
			return true
		}
		return strings.ToLower(strings.TrimSpace(p.Name)) != key
	}
	for _, p := range m.builtIns {
		if !check(p) {
			return false
		}
	}
	for _, p := range m.custom {
		if !check(p) {
			return false
		}
	}
	return true
}

func (m *presetRefModel) isModeDefault(id ident.PresetID) bool {
	for _, b := range m.defaults {
		if b.System == id || b.Quantifier == id || b.ObjectiveCheck == id || b.Impersonate == id || b.Options == id {
			return true
		}
	}
	return false
}

func (m *presetRefModel) modeDefaultUsesInMode(id ident.PresetID, mode world.NarratorMode) bool {
	b, ok := m.defaults[mode]
	return ok && (b.System == id || b.Quantifier == id || b.ObjectiveCheck == id || b.Impersonate == id || b.Options == id)
}

func (m *presetRefModel) gameCount(id ident.PresetID) int {
	n := 0
	for _, gs := range m.games {
		b := gs.Presets
		if b.System == id || b.Quantifier == id || b.ObjectiveCheck == id || b.Impersonate == id || b.Options == id {
			n++
		}
	}
	return n
}

func (m *presetRefModel) gameUsesInMode(id ident.PresetID, mode world.NarratorMode) bool {
	for _, gs := range m.games {
		b := gs.Presets
		if gs.NarratorMode == mode && (b.System == id || b.Quantifier == id || b.ObjectiveCheck == id || b.Impersonate == id || b.Options == id) {
			return true
		}
	}
	return false
}

func (m *presetRefModel) nextCopyName(src preset.Preset) string {
	base := src.Name + " (Copy)"
	if m.nameAvailable(src.Type, base, "") {
		return base
	}
	for n := 2; ; n++ {
		cand := fmt.Sprintf("%s (Copy %d)", src.Name, n)
		if m.nameAvailable(src.Type, cand, "") {
			return cand
		}
	}
}

func slotID(b settings.ModePresetBundle, kind preset.Type) ident.PresetID {
	switch kind {
	case preset.System:
		return b.System
	case preset.Quantifier:
		return b.Quantifier
	case preset.ObjectiveCheck:
		return b.ObjectiveCheck
	case preset.Impersonate:
		return b.Impersonate
	case preset.Options:
		return b.Options
	default:
		return ""
	}
}

func setSlot(b *settings.ModePresetBundle, kind preset.Type, id ident.PresetID) {
	switch kind {
	case preset.System:
		b.System = id
	case preset.Quantifier:
		b.Quantifier = id
	case preset.ObjectiveCheck:
		b.ObjectiveCheck = id
	case preset.Impersonate:
		b.Impersonate = id
	case preset.Options:
		b.Options = id
	}
}

func assertMatchesModel(ctx context.Context, t *rapid.T, st ports.Store, m *presetRefModel) {
	t.Helper()
	gotPresets, err := st.Presets(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wantCount := len(m.builtIns) + len(m.custom)
	if len(gotPresets) != wantCount {
		t.Fatalf("preset count = %d, want %d", len(gotPresets), wantCount)
	}
	seenNames := map[string]ident.PresetID{}
	byID := make(map[ident.PresetID]preset.Preset, len(gotPresets))
	for _, p := range gotPresets {
		byID[p.ID] = p
		key := string(p.Type) + "\x00" + strings.ToLower(strings.TrimSpace(p.Name))
		if prev, dup := seenNames[key]; dup {
			t.Fatalf("duplicate preset name %q in %s: %s and %s", p.Name, p.Type, prev, p.ID)
		}
		seenNames[key] = p.ID
		if wantB, ok := m.builtIns[p.ID]; ok {
			if !p.IsDefault || p.Name != wantB.Name || p.Type != wantB.Type || p.Instructions != wantB.Instructions || !slices.Equal(p.AllowedModes, wantB.AllowedModes) {
				t.Fatalf("built-in %s mutated: got %+v, want %+v", p.ID, p, wantB)
			}
		}
	}
	cfg, err := st.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction} {
		b := cfg.ModeDefaults[mode]
		for _, kind := range preset.AllTypes {
			pid := slotID(b, kind)
			p, ok := byID[pid]
			if !ok || p.Type != kind || !p.Allows(mode) {
				t.Fatalf("mode default (%s, %s) -> %q invalid (ok=%v preset=%+v)", mode, kind, pid, ok, p)
			}
		}
	}
	gameIDs, err := st.ListAllGameIDs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, gid := range gameIDs {
		g, err := st.Game(ctx, gid)
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range preset.AllTypes {
			pid := slotID(g.Settings.Presets, kind)
			p, ok := byID[pid]
			if !ok || p.Type != kind || !p.Allows(g.Settings.NarratorMode) {
				t.Fatalf("game %d (%s, %s) -> %q invalid (ok=%v preset=%+v)", gid, g.Settings.NarratorMode, kind, pid, ok, p)
			}
		}
	}
}

func drawPresetID(t *rapid.T, m *presetRefModel) ident.PresetID {
	ids := make([]ident.PresetID, 0, len(m.builtIns)+len(m.custom)+1)
	for id := range m.builtIns {
		ids = append(ids, id)
	}
	for id := range m.custom {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	ids = append(ids, "missing-preset")
	return rapid.SampledFrom(ids).Draw(t, "presetID")
}

func drawModes(t *rapid.T, allowNil bool) []world.NarratorMode {
	choices := [][]world.NarratorMode{
		{world.ModeNovel},
		{world.ModeInteractiveFiction},
		{world.ModeNovel, world.ModeInteractiveFiction},
	}
	if allowNil {
		choices = append(choices, nil)
	}
	return rapid.SampledFrom(choices).Draw(t, "modes")
}

func TestPresetSequenceMatchesReferenceModelRapid(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		ctx := context.Background()
		shipped := storetest.DefaultShipped()
		st, err := memstore.Open(ports.Options{Shipped: shipped})
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = st.Close() }()
		svc := presets.New(st)
		model := newPresetRefModel(shipped)

		namePool := []string{"Alpha", "  alpha  ", "Beta", "Gamma", "Default System", "  "}
		typePool := []string{"system", "quantifier", "impersonate", "options", "bogus"}
		lenPool := []string{"", "flexible", "short", "moderate", "long", "bogus"}

		// Seed one Game using the initial mode default so mode-use and delete rules are exercised immediately.
		createGame := func(t *rapid.T) {
			mode := rapid.SampledFrom([]world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}).Draw(t, "gameMode")
			b := model.defaults[mode]
			for _, kind := range preset.AllTypes {
				cands := []ident.PresetID{slotID(b, kind)}
				for id, p := range model.custom {
					if p.Type == kind && p.Allows(mode) {
						cands = append(cands, id)
					}
				}
				slices.Sort(cands)
				setSlot(&b, kind, rapid.SampledFrom(cands).Draw(t, "slot-"+string(kind)))
			}
			model.gameSeq++
			gs := story.GameSettings{
				NarratorMode: mode, Perspective: world.PerspectiveThird, Tense: world.TensePast, Presets: b,
			}
			gid, err := st.CreateGame(ctx, story.NewGame{
				WorldKey: "alpha", PersonaKey: "hero-alpha",
				Name: fmt.Sprintf("rapid-g-%d", model.gameSeq), DisplayName: "Rapid Game", Settings: gs,
			})
			if err != nil {
				t.Fatalf("CreateGame failed: %v", err)
			}
			model.games[gid] = gs
		}
		createGame(t)

		t.Repeat(map[string]func(*rapid.T){
			"create": func(t *rapid.T) {
				in := presets.CreateInput{
					Name:           rapid.SampledFrom(namePool).Draw(t, "name"),
					Type:           rapid.SampledFrom(typePool).Draw(t, "type"),
					Instructions:   rapid.SampledFrom([]string{"A.", "B."}).Draw(t, "inst"),
					AllowedModes:   drawModes(t, true),
					ResponseLength: rapid.SampledFrom(lenPool).Draw(t, "len"),
					SpeakerMarkup:  rapid.Bool().Draw(t, "speakerMarkup"),
				}
				got, err := svc.Create(ctx, in)
				kind, kindErr := preset.ParseType(in.Type)
				_, lenErr := preset.ParseResponseLength(in.ResponseLength)
				switch {
				case kindErr != nil || lenErr != nil || strings.TrimSpace(in.Name) == "" || (in.ResponseLength != "" && kind != preset.System) || (in.SpeakerMarkup && kind != preset.System):
					if !errors.Is(err, errtext.ErrInvalidInput) {
						t.Fatalf("invalid Create(%+v) = %v, want ErrInvalidInput", in, err)
					}
				case !model.nameAvailable(kind, in.Name, ""):
					if !errors.Is(err, errtext.ErrDuplicateName) {
						t.Fatalf("dup Create(%+v) = %v, want ErrDuplicateName", in, err)
					}
				default:
					if err != nil {
						t.Fatalf("valid Create(%+v) failed: %v", in, err)
					}
					model.custom[got.ID] = got
				}
				assertMatchesModel(ctx, t, st, model)
			},
			"update": func(t *rapid.T) {
				id := drawPresetID(t, model)
				var speakerMarkup *bool
				switch rapid.IntRange(0, 2).Draw(t, "speakerMarkupOpt") {
				case 1:
					v := true
					speakerMarkup = &v
				case 2:
					v := false
					speakerMarkup = &v
				}
				in := presets.UpdateInput{
					Name:           rapid.SampledFrom(namePool).Draw(t, "name"),
					Instructions:   rapid.SampledFrom([]string{"U1.", "U2."}).Draw(t, "inst"),
					AllowedModes:   drawModes(t, true),
					ResponseLength: rapid.SampledFrom(lenPool).Draw(t, "len"),
					SpeakerMarkup:  speakerMarkup,
				}
				got, err := svc.Update(ctx, id, in)
				_, lenErr := preset.ParseResponseLength(in.ResponseLength)
				cur, exists := model.lookup(id)
				newModes := cur.AllowedModes
				if in.AllowedModes != nil {
					newModes = in.AllowedModes
				}
				dropsActiveMode := func() bool {
					for _, m := range []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction} {
						if !slices.Contains(newModes, m) && (model.modeDefaultUsesInMode(id, m) || model.gameUsesInMode(id, m)) {
							return true
						}
					}
					return false
				}
				switch {
				case lenErr != nil || strings.TrimSpace(in.Name) == "":
					if !errors.Is(err, errtext.ErrInvalidInput) {
						t.Fatalf("invalid Update(%q, %+v) = %v", id, in, err)
					}
				case !exists:
					if !errors.Is(err, errtext.ErrNotFound) {
						t.Fatalf("missing Update(%q) = %v", id, err)
					}
				case cur.IsDefault:
					if !errors.Is(err, errtext.ErrReadOnly) {
						t.Fatalf("built-in Update(%q) = %v", id, err)
					}
				case (in.ResponseLength != "" && cur.Type != preset.System) || (in.SpeakerMarkup != nil && *in.SpeakerMarkup && cur.Type != preset.System):
					if !errors.Is(err, errtext.ErrInvalidInput) {
						t.Fatalf("non-system field Update(%q) = %v", id, err)
					}
				case dropsActiveMode():
					if !errors.Is(err, errtext.ErrInUse) {
						t.Fatalf("mode-dropping Update(%q) = %v, want ErrInUse", id, err)
					}
				case !model.nameAvailable(cur.Type, in.Name, id):
					if !errors.Is(err, errtext.ErrDuplicateName) {
						t.Fatalf("dup Update(%q, %q) = %v", id, in.Name, err)
					}
				default:
					if err != nil {
						t.Fatalf("valid Update(%q, %+v) failed: %v", id, in, err)
					}
					model.custom[id] = got
				}
				assertMatchesModel(ctx, t, st, model)
			},
			"duplicate": func(t *rapid.T) {
				id := drawPresetID(t, model)
				got, err := svc.Duplicate(ctx, id)
				src, exists := model.lookup(id)
				if !exists {
					if !errors.Is(err, errtext.ErrNotFound) {
						t.Fatalf("missing Duplicate(%q) = %v", id, err)
					}
				} else {
					if err != nil {
						t.Fatalf("Duplicate(%q) failed: %v", id, err)
					}
					wantName := model.nextCopyName(src)
					if got.Name != wantName || got.IsDefault || got.Type != src.Type {
						t.Fatalf("Duplicate(%q) = %+v, want name %q", id, got, wantName)
					}
					model.custom[got.ID] = got
				}
				assertMatchesModel(ctx, t, st, model)
			},
			"set_mode_default": func(t *rapid.T) {
				id := drawPresetID(t, model)
				mode := rapid.SampledFrom([]world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}).Draw(t, "mode")
				err := st.SetModeDefault(ctx, mode, id)
				p, exists := model.lookup(id)
				switch {
				case !exists:
					if !errors.Is(err, errtext.ErrNotFound) {
						t.Fatalf("missing SetModeDefault(%q, %q) = %v", id, mode, err)
					}
				case !p.Allows(mode):
					if !errors.Is(err, errtext.ErrPresetModeNotAllowed) {
						t.Fatalf("disallowed SetModeDefault(%q, %q) = %v", id, mode, err)
					}
				default:
					if err != nil {
						t.Fatalf("valid SetModeDefault(%q, %q) failed: %v", id, mode, err)
					}
					b := model.defaults[mode]
					setSlot(&b, p.Type, id)
					model.defaults[mode] = b
				}
				assertMatchesModel(ctx, t, st, model)
			},
			"delete": func(t *rapid.T) {
				id := drawPresetID(t, model)
				err := svc.Delete(ctx, id)
				p, exists := model.lookup(id)
				var inUse *ports.PresetInUseError
				switch {
				case !exists:
					if !errors.Is(err, errtext.ErrNotFound) {
						t.Fatalf("missing Delete(%q) = %v", id, err)
					}
				case p.IsDefault:
					if !errors.Is(err, errtext.ErrReadOnly) {
						t.Fatalf("built-in Delete(%q) = %v", id, err)
					}
				case model.isModeDefault(id):
					if !errors.As(err, &inUse) || !inUse.ModeDefault {
						t.Fatalf("mode-default Delete(%q) = %v", id, err)
					}
				case model.gameCount(id) > 0:
					if !errors.As(err, &inUse) || inUse.GameCount != model.gameCount(id) {
						t.Fatalf("in-use Delete(%q) = %v, want count %d", id, err, model.gameCount(id))
					}
				default:
					if err != nil {
						t.Fatalf("valid Delete(%q) failed: %v", id, err)
					}
					delete(model.custom, id)
				}
				assertMatchesModel(ctx, t, st, model)
			},
			"create_game": createGame,
		})
	})
}
