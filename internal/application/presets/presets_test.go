package presets_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/presets"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func openTestService(t *testing.T) (*presets.Service, ports.Store, *atomic.Int64) {
	t.Helper()
	var commits atomic.Int64
	st, err := memstore.Open(ports.Options{
		Shipped:  storetest.DefaultShipped(),
		OnCommit: func() { commits.Add(1) },
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return presets.New(st), st, &commits
}

func TestCreateUpdateDuplicateAndDeleteLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc, st, commits := openTestService(t)

	if _, err := svc.Create(ctx, presets.CreateInput{Name: "Bad", Type: "invalid"}); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "Invalid preset type") {
		t.Fatalf("bad type err = %v", err)
	}
	if _, err := svc.Create(ctx, presets.CreateInput{Name: "Bad Len", Type: "system", ResponseLength: "bogus"}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("bad length err = %v", err)
	}
	if _, err := svc.Create(ctx, presets.CreateInput{Name: "Quant Len", Type: "quantifier", ResponseLength: "short"}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("non-system length err = %v", err)
	}
	if _, err := svc.Create(ctx, presets.CreateInput{Name: "Quant Markup", Type: "quantifier", SpeakerMarkup: true}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("non-system speaker_markup err = %v", err)
	}
	if _, err := svc.Create(ctx, presets.CreateInput{Name: "   ", Type: "system"}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("blank name err = %v", err)
	}
	if _, err := svc.Create(ctx, presets.CreateInput{Name: "EmptyModes", Type: "system", AllowedModes: []world.NarratorMode{}}); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "Choose at least one mode") {
		t.Fatalf("empty AllowedModes create err = %v", err)
	}
	if commits.Load() != 0 {
		t.Fatalf("failed creates bumped OnCommit %d times", commits.Load())
	}

	two := 2
	created, err := svc.Create(ctx, presets.CreateInput{
		Name: "Alpha", Type: "system", Instructions: "Narrate.", ResponseLength: "short", SpeakerMarkup: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(created.AllowedModes) != 2 || created.ResponseLength != preset.LengthShort || !created.SpeakerMarkup || created.IsDefault {
		t.Fatalf("created = %+v", created)
	}
	if commits.Load() != 1 {
		t.Fatalf("commits after create = %d, want 1", commits.Load())
	}

	if _, err := svc.Create(ctx, presets.CreateInput{Name: "  alpha  ", Type: "system"}); !errors.Is(err, errtext.ErrDuplicateName) || !strings.Contains(err.Error(), "system preset") {
		t.Fatalf("dup create err = %v", err)
	}
	qSame, err := svc.Create(ctx, presets.CreateInput{Name: "Alpha", Type: "quantifier"})
	if err != nil {
		t.Fatalf("same name in quantifier failed: %v", err)
	}
	if _, err := svc.Update(ctx, qSame.ID, presets.UpdateInput{Name: "Alpha", ResponseLength: "short"}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("non-system response_length update err = %v", err)
	}
	truth := true
	falsity := false
	if _, err := svc.Update(ctx, qSame.ID, presets.UpdateInput{Name: "Alpha", SpeakerMarkup: &truth}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("non-system speaker_markup update err = %v", err)
	}

	updated, err := svc.Update(ctx, created.ID, presets.UpdateInput{Name: "Alpha", Instructions: "Updated."})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ResponseLength != preset.LengthShort || !updated.SpeakerMarkup || len(updated.AllowedModes) != 2 || updated.Type != preset.System {
		t.Fatalf("updated lost preserved fields: %+v", updated)
	}
	if _, err := svc.Update(ctx, created.ID, presets.UpdateInput{Name: "Alpha", AllowedModes: []world.NarratorMode{}}); !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "Choose at least one mode") {
		t.Fatalf("empty AllowedModes update err = %v", err)
	}

	opt, err := svc.Create(ctx, presets.CreateInput{Name: "OptA", Type: "options", OptionCount: &two})
	if err != nil {
		t.Fatal(err)
	}
	optUpd, err := svc.Update(ctx, opt.ID, presets.UpdateInput{Name: "OptA", Instructions: "Updated."})
	if err != nil {
		t.Fatal(err)
	}
	if optUpd.OptionCount == nil || *optUpd.OptionCount != 2 {
		t.Fatalf("OptionCount not preserved: %+v", optUpd)
	}

	if _, err := svc.Editable(ctx, "sys-default"); !errors.Is(err, errtext.ErrReadOnly) || !strings.Contains(err.Error(), "Cannot edit default presets") {
		t.Fatalf("Editable built-in err = %v", err)
	}
	if _, err := svc.Update(ctx, "sys-default", presets.UpdateInput{Name: "Hacked"}); !errors.Is(err, errtext.ErrReadOnly) {
		t.Fatalf("Update built-in err = %v", err)
	}
	if err := svc.Delete(ctx, "sys-default"); !errors.Is(err, errtext.ErrReadOnly) || !strings.Contains(err.Error(), "Cannot delete default presets") {
		t.Fatalf("Delete built-in err = %v", err)
	}

	c1, err := svc.Duplicate(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	c2, err := svc.Duplicate(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	c3, err := svc.Duplicate(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c1.Name != "Alpha (Copy)" || c2.Name != "Alpha (Copy 2)" || c3.Name != "Alpha (Copy 3)" {
		t.Fatalf("copy names = %q, %q, %q", c1.Name, c2.Name, c3.Name)
	}
	if c1.ResponseLength != preset.LengthShort || !c1.SpeakerMarkup {
		t.Fatalf("copy lost response_length or speaker_markup: %+v", c1)
	}
	turnedOff, err := svc.Update(ctx, c1.ID, presets.UpdateInput{Name: c1.Name, SpeakerMarkup: &falsity})
	if err != nil || turnedOff.SpeakerMarkup {
		t.Fatalf("Update SpeakerMarkup=false = (%+v, %v)", turnedOff, err)
	}

	builtInCopy, err := svc.Duplicate(ctx, "sys-default")
	if err != nil {
		t.Fatal(err)
	}
	if builtInCopy.IsDefault || builtInCopy.Name != "Default System (Copy)" {
		t.Fatalf("built-in copy = %+v", builtInCopy)
	}

	if _, err := svc.Update(ctx, c1.ID, presets.UpdateInput{Name: "Alpha"}); !errors.Is(err, errtext.ErrDuplicateName) || !strings.Contains(err.Error(), "Alpha") {
		t.Fatalf("sibling rename err = %v", err)
	}

	ifOnly, err := svc.Create(ctx, presets.CreateInput{
		Name: "IF Only", Type: "system", AllowedModes: []world.NarratorMode{world.ModeInteractiveFiction},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SetModeDefault(ctx, world.ModeInteractiveFiction, ifOnly.ID); err != nil {
		t.Fatal(err)
	}
	var inUse *ports.PresetInUseError
	if err := svc.Delete(ctx, ifOnly.ID); !errors.As(err, &inUse) || !strings.Contains(err.Error(), "Preset is a mode default; change the default before deleting") {
		t.Fatalf("delete mode default err = %v", err)
	}
	if err := st.SetModeDefault(ctx, world.ModeInteractiveFiction, "sys-default"); err != nil {
		t.Fatal(err)
	}

	gs := storetest.SampleGameSettings()
	gs.NarratorMode = world.ModeInteractiveFiction
	gs.Presets.System = ifOnly.ID
	g1, err := st.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g1", DisplayName: "G1", Settings: gs})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, ifOnly.ID); !errors.As(err, &inUse) || err.Error() != "Cannot delete preset used by 1 game" {
		t.Fatalf("delete 1 game err = %v", err)
	}
	g2, err := st.CreateGame(ctx, story.NewGame{WorldKey: "alpha", PersonaKey: "hero-alpha", Name: "g2", DisplayName: "G2", Settings: gs})
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Delete(ctx, ifOnly.ID); !errors.As(err, &inUse) || err.Error() != "Cannot delete preset used by 2 games" {
		t.Fatalf("delete 2 games err = %v", err)
	}

	gs.Presets.System = "sys-default"
	for _, gid := range []ident.GameID{g1, g2} {
		if err := st.Update(ctx, gid, func(tx ports.GameTx) error { return tx.UpdateGameSettings("G", gs) }); err != nil {
			t.Fatal(err)
		}
	}
	beforeDel := commits.Load()
	if err := svc.Delete(ctx, ifOnly.ID); err != nil {
		t.Fatal(err)
	}
	if commits.Load() != beforeDel+1 {
		t.Fatalf("delete commits delta = %d, want 1", commits.Load()-beforeDel)
	}
	all, err := svc.ListByType(ctx, preset.System)
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(all, func(p preset.Preset) bool { return p.ID == ifOnly.ID }) {
		t.Fatalf("deleted preset still listed: %+v", all)
	}

	temp := 0.3
	topP := 0.85
	withParams := preset.Preset{
		ID: "preset-with-params", Name: "Tuned", Type: preset.System,
		AllowedModes: []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
		Parameters: preset.GenerationParameters{
			Temperature: &temp,
			TopP:        &topP,
			Custom:      map[string]any{"top_k": float64(40)},
		},
	}
	if err := st.SavePreset(ctx, withParams); err != nil {
		t.Fatal(err)
	}
	updParams, err := svc.Update(ctx, withParams.ID, presets.UpdateInput{Name: "Tuned Again", Instructions: "New."})
	if err != nil {
		t.Fatal(err)
	}
	if updParams.Parameters.Temperature == nil || *updParams.Parameters.Temperature != 0.3 ||
		updParams.Parameters.TopP == nil || *updParams.Parameters.TopP != 0.85 ||
		updParams.Parameters.Custom["top_k"] != float64(40) {
		t.Fatalf("Update dropped GenerationParameters: %+v", updParams.Parameters)
	}
	dupParams, err := svc.Duplicate(ctx, withParams.ID)
	if err != nil {
		t.Fatal(err)
	}
	if dupParams.Parameters.Temperature == nil || *dupParams.Parameters.Temperature != 0.3 ||
		dupParams.Parameters.Custom["top_k"] != float64(40) {
		t.Fatalf("Duplicate dropped GenerationParameters: %+v", dupParams.Parameters)
	}
}
