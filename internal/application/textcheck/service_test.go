package textcheck_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/textcheck"
	"github.com/notsonormal/chronicler-engine/internal/domain/action"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

type spyChecker struct {
	calls   int
	text    string
	mode    settings.TextCheckMode
	ignored []string
	result  ports.TextCheckResult
	err     error
}

func (s *spyChecker) Check(_ context.Context, text string, mode settings.TextCheckMode, ignored []string) (ports.TextCheckResult, error) {
	s.calls++
	s.text = text
	s.mode = mode
	s.ignored = slices.Clone(ignored)
	return s.result, s.err
}

type failingSettingsStore struct {
	ports.Store
	settingsErr error
	gameErr     error
}

func (f *failingSettingsStore) Settings(ctx context.Context) (settings.Settings, error) {
	if f.settingsErr != nil {
		return settings.Settings{}, f.settingsErr
	}
	return f.Store.Settings(ctx)
}

func (f *failingSettingsStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	if f.gameErr != nil {
		return story.Game{}, f.gameErr
	}
	return f.Store.Game(ctx, id)
}

func openSpellGame(t *testing.T, personaName string) (ports.Store, ident.GameID) {
	t.Helper()
	shipped := storetest.SampleShipped()
	shipped.DefaultSettings.TextCheck = settings.TextCheck{
		Mode:         settings.TextCheckSpell,
		IgnoredWords: []string{"loreword"},
	}
	for i := range shipped.Personas {
		if shipped.Personas[i].Key == "amy" {
			shipped.Personas[i].Name = personaName
		}
	}
	store, err := memstore.Open(ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatal(err)
	}
	g, err := store.CreateGame(context.Background(), story.NewGame{
		WorldKey: "tower", PersonaKey: "amy", Name: "g1", DisplayName: "Game 1",
		Settings: story.GameSettings{
			NarratorMode: world.ModeNovel,
			Perspective:  world.PerspectiveThird,
			Tense:        world.TensePast,
			Presets:      shipped.DefaultSettings.ModeDefaults[world.ModeNovel],
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return store, g
}

func TestBeforeSendSkipsBlankEngineCommandsAndDisabled(t *testing.T) {
	t.Parallel()
	store, g := openSpellGame(t, "Thrandil")
	spy := &spyChecker{}
	svc := textcheck.New(store, spy, nil)

	for _, cmd := range []string{"", "   ", "/guide casle", "/impersonate casle", "/options", "/options casle"} {
		dec, err := svc.BeforeSend(context.Background(), g, cmd)
		if err != nil || dec.Preview != nil {
			t.Fatalf("cmd %q: got (%+v, %v), want send without preview", cmd, dec, err)
		}
	}
	if spy.calls != 0 {
		t.Fatalf("checker called %d times for skipped commands, want 0", spy.calls)
	}

	if _, err := svc.BeforeSend(context.Background(), g, "/dance casle"); err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 || spy.text != "/dance casle" {
		t.Fatalf("unknown slash command: calls=%d text=%q", spy.calls, spy.text)
	}

	cfg, _ := store.Settings(context.Background())
	cfg.TextCheck.Mode = settings.TextCheckDisabled
	_ = store.SaveSettings(context.Background(), cfg)
	if _, err := svc.BeforeSend(context.Background(), g, "look at the casle"); err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 {
		t.Fatalf("disabled mode called checker: calls=%d", spy.calls)
	}
}

func TestBeforeSendSubstitutesUserButPreservesOriginalParsedAction(t *testing.T) {
	t.Parallel()
	store, g := openSpellGame(t, "/guide")
	spy := &spyChecker{}
	svc := textcheck.New(store, spy, nil)

	dec, err := svc.BeforeSend(context.Background(), g, "{{user}} waves.")
	if err != nil || dec.Preview != nil {
		t.Fatalf("got (%+v, %v), want send", dec, err)
	}
	if spy.text != "/guide waves." {
		t.Fatalf("checked text = %q, want %q", spy.text, "/guide waves.")
	}
	if dec.Action.Kind != action.Typed || dec.Action.Text != "{{user}} waves." {
		t.Fatalf("returned action = %+v, want free action with original template", dec.Action)
	}
	if !slices.Contains(spy.ignored, "loreword") || !slices.Contains(spy.ignored, "/guide") {
		t.Fatalf("ignored words missing expected entries: %v", spy.ignored)
	}
}

func TestBeforeSendHandlesSettingsAndGameReadFailuresAndCheckerError(t *testing.T) {
	t.Parallel()
	store, g := openSpellGame(t, "Thrandil")
	spy := &spyChecker{}

	svc := textcheck.New(&failingSettingsStore{Store: store, settingsErr: errors.New("db locked")}, spy, nil)
	dec, err := svc.BeforeSend(context.Background(), g, "look at the casle")
	if err != nil || dec.Preview != nil || spy.calls != 0 {
		t.Fatalf("settings error: dec=%+v err=%v calls=%d", dec, err, spy.calls)
	}

	svc = textcheck.New(&failingSettingsStore{Store: store, gameErr: errors.New("missing game")}, spy, nil)
	if _, err := svc.BeforeSend(context.Background(), g, "look at the casle"); err != nil {
		t.Fatal(err)
	}
	if spy.calls != 1 || spy.text != "look at the casle" || !slices.Contains(spy.ignored, "loreword") {
		t.Fatalf("game read fallback: calls=%d text=%q ignored=%v", spy.calls, spy.text, spy.ignored)
	}

	boom := errors.New("helper down")
	svc = textcheck.New(store, &spyChecker{err: boom}, nil)
	if _, err := svc.BeforeSend(context.Background(), g, "look at the casle"); !errors.Is(err, boom) {
		t.Fatalf("checker error: got %v, want %v", err, boom)
	}
}

func TestBeforeSendMapsNonEmptyPreviewAndPreservesAction(t *testing.T) {
	t.Parallel()
	store, g := openSpellGame(t, "Thrandil")
	spy := &spyChecker{
		result: ports.TextCheckResult{
			Original:  "Thrandil walks to the casle.",
			Corrected: "Thrandil walks to the castle.",
			Issues: []ports.TextIssue{
				{SpanStart: 22, SpanEnd: 27, Message: "Did you mean `castle`?", Kind: ports.IssueSpell},
				{SpanStart: 0, SpanEnd: 8, Message: "Check grammar", Kind: ports.IssueGrammar},
			},
		},
	}
	svc := textcheck.New(store, spy, nil)

	dec, err := svc.BeforeSend(context.Background(), g, "{{user}} walks to the casle.")
	if err != nil {
		t.Fatalf("BeforeSend: %v", err)
	}
	if dec.Preview == nil {
		t.Fatal("Preview = nil, want mapped preview")
	}
	if dec.Preview.Original != "Thrandil walks to the casle." || dec.Preview.Corrected != "Thrandil walks to the castle." {
		t.Fatalf("Preview text = %+v", dec.Preview)
	}
	wantIssues := []textcheck.Issue{
		{Kind: "spell", Message: "Did you mean `castle`?"},
		{Kind: "grammar", Message: "Check grammar"},
	}
	if !slices.Equal(dec.Preview.Issues, wantIssues) {
		t.Fatalf("Preview.Issues = %+v, want %+v", dec.Preview.Issues, wantIssues)
	}
	if dec.Action.Kind != action.Typed || dec.Action.Text != "{{user}} walks to the casle." {
		t.Fatalf("Action = %+v, want typed original command", dec.Action)
	}
}

func TestBeforeSendBrowserStorageModeRefusesEnabledTextCheck(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store, g := openSpellGame(t, "Thrandil")
	spy := &spyChecker{}
	svc := textcheck.New(store, spy, nil).WithBrowserStorageMode(true)

	if _, err := svc.BeforeSend(ctx, g, "look at the casle"); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("enabled browser mode BeforeSend err = %v, want ErrInvalidInput", err)
	}
	if spy.calls != 0 {
		t.Fatalf("browser mode called checker %d times, want 0", spy.calls)
	}
	if dec, err := svc.BeforeSend(ctx, g, "/options"); err != nil || dec.Action.Kind != action.Options {
		t.Fatalf("engine command in browser mode = (%+v, %v), want Options without error", dec, err)
	}

	cfg, err := store.Settings(ctx)
	if err != nil {
		t.Fatal(err)
	}
	cfg.TextCheck.Mode = settings.TextCheckDisabled
	if err := store.SaveSettings(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	dec, err := svc.BeforeSend(ctx, g, "look at the casle")
	if err != nil || dec.Preview != nil || dec.Action.Text != "look at the casle" {
		t.Fatalf("disabled browser mode BeforeSend = (%+v, %v)", dec, err)
	}
}
