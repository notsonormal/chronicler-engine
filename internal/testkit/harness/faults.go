package harness

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Faults makes store methods fail. A fault has the name of its method. A method of GameTx whose
// name Store also has takes the prefix "Tx". "Story" fails every read of the story outside a
// transaction, and "FullStory" only Store.Story.
type Faults struct {
	mu           sync.Mutex
	errs         map[string]error
	skip         map[string]int
	once         map[string]bool
	fired        map[string]int
	pauses       map[string]*Pause
	recording    bool
	calls        []StoreCall
	editSettings func(*settings.Settings)
}

// StoreCall is one call of a store method, under the name of its fault.
type StoreCall struct {
	Name  string
	Write bool
}

func (f *Faults) EditSettings(edit func(*settings.Settings)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.editSettings = edit
}

// Record gives the store calls that run makes, in order.
func (f *Faults) Record(run func()) []StoreCall {
	f.mu.Lock()
	f.recording, f.calls = true, nil
	f.mu.Unlock()
	run()
	f.mu.Lock()
	defer f.mu.Unlock()
	f.recording = false
	return f.calls
}

type Pause struct {
	entered chan struct{}
	release chan struct{}
}

func (p *Pause) Entered() <-chan struct{} { return p.entered }

func (p *Pause) Release() { close(p.release) }

// Single-shot: pauses only the next call until Release.
func (f *Faults) PauseNext(method string) *Pause {
	mustKnow(method)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.pauses == nil {
		f.pauses = map[string]*Pause{}
	}
	p := &Pause{entered: make(chan struct{}), release: make(chan struct{})}
	f.pauses[method] = p
	return p
}

func (f *Faults) Fail(method string, err error) { f.FailAfter(method, 0, err) }

// FailAfter lets n calls pass and fails every later one until Heal.
func (f *Faults) FailAfter(method string, n int, err error) { f.plant(method, n, false, err) }

// FailOnceAfter lets n calls pass and fails only the next one.
func (f *Faults) FailOnceAfter(method string, n int, err error) { f.plant(method, n, true, err) }

func (f *Faults) plant(method string, n int, once bool, err error) {
	mustKnow(method)
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.errs == nil {
		f.errs, f.skip, f.once, f.fired = map[string]error{}, map[string]int{}, map[string]bool{}, map[string]int{}
	}
	f.errs[method], f.skip[method], f.once[method], f.fired[method] = err, n, once, 0
}

// Fired counts the calls that failed since the method was last told to fail.
func (f *Faults) Fired(method string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.fired[method]
}

func (f *Faults) Heal(method string) {
	mustKnow(method)
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.errs, method)
}

var faultNames = sync.OnceValue(func() []string {
	names := []string{"FullStory"}
	store, tx := reflect.TypeFor[ports.Store](), reflect.TypeFor[ports.GameTx]()
	for m := range store.Methods() {
		if m.Name != "Close" && m.Name != "Update" {
			names = append(names, m.Name)
		}
	}
	for m := range tx.Methods() {
		if _, both := store.MethodByName(m.Name); both {
			names = append(names, "Tx"+m.Name)
		} else {
			names = append(names, m.Name)
		}
	}
	return names
})

func mustKnow(method string) {
	if !slices.Contains(faultNames(), method) {
		panic(fmt.Sprintf("harness: no store method has the fault %q", method))
	}
}

type fault struct {
	name string
	// Wraps the error of a read, as the store does. Empty for a write and for a read that the store does not wrap.
	record failure.Record
	write  bool
	story  bool // "Story" fails it too
}

// The harness polls the engine while a test waits. Those reads get no fault and no record, so the
// calls of the code under test keep their order.
type pollKey struct{}

func polling() context.Context { return context.WithValue(context.Background(), pollKey{}, true) }

func (f *Faults) check(ctx context.Context, at fault) error {
	if ctx.Value(pollKey{}) != nil {
		return nil
	}
	f.mu.Lock()
	if f.recording {
		f.calls = append(f.calls, StoreCall{Name: at.name, Write: at.write})
	}
	f.mu.Unlock()
	names := []string{at.name}
	if at.story {
		names = []string{"Story", at.name}
	}
	for _, name := range names {
		if err := f.strike(name); err != nil {
			if at.record != "" {
				return &ports.ReadError{Record: at.record, Err: err}
			}
			return err
		}
	}
	return nil
}

func (f *Faults) strike(method string) error {
	f.mu.Lock()
	pause := f.pauses[method]
	delete(f.pauses, method)
	f.mu.Unlock()
	if pause != nil {
		close(pause.entered)
		<-pause.release
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	err := f.errs[method]
	if err == nil {
		return nil
	}
	if f.skip[method] > 0 {
		f.skip[method]--
		return nil
	}
	f.fired[method]++
	if f.once[method] {
		delete(f.errs, method)
	}
	return err
}

func orFault[T any](ctx context.Context, f *Faults, at fault, call func() (T, error)) (T, error) {
	if err := f.check(ctx, at); err != nil {
		var zero T
		return zero, err
	}
	return call()
}

func errOrFault(ctx context.Context, f *Faults, at fault, call func() error) error {
	if err := f.check(ctx, at); err != nil {
		return err
	}
	return call()
}

func (f *Faults) wrap(store ports.Store) ports.Store { return faultyStore{Store: store, f: f} }

type faultyStore struct {
	ports.Store
	f *Faults
}

func (s faultyStore) Update(ctx context.Context, gameID ident.GameID, fn func(ports.GameTx) error) error {
	return s.Store.Update(ctx, gameID, func(tx ports.GameTx) error {
		return fn(faultyTx{GameTx: tx, f: s.f})
	})
}

func (s faultyStore) Worlds(ctx context.Context) ([]world.World, error) {
	return orFault(ctx, s.f, fault{name: "Worlds", record: failure.RecordWorld}, func() ([]world.World, error) { return s.Store.Worlds(ctx) })
}

func (s faultyStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	return orFault(ctx, s.f, fault{name: "World", record: failure.RecordWorld}, func() (world.World, error) { return s.Store.World(ctx, key) })
}

func (s faultyStore) CreateWorld(ctx context.Context, w world.WorldMeta) error {
	return errOrFault(ctx, s.f, fault{name: "CreateWorld", write: true}, func() error { return s.Store.CreateWorld(ctx, w) })
}

func (s faultyStore) SaveWorld(ctx context.Context, w world.WorldMeta) error {
	return errOrFault(ctx, s.f, fault{name: "SaveWorld", write: true}, func() error { return s.Store.SaveWorld(ctx, w) })
}

func (s faultyStore) SaveTriggers(ctx context.Context, worldKey ident.WorldKey, triggers []world.Trigger) error {
	return errOrFault(ctx, s.f, fault{name: "SaveTriggers", write: true}, func() error { return s.Store.SaveTriggers(ctx, worldKey, triggers) })
}

func (s faultyStore) ImportWorld(ctx context.Context, imp ports.WorldImport) error {
	return errOrFault(ctx, s.f, fault{name: "ImportWorld", write: true}, func() error { return s.Store.ImportWorld(ctx, imp) })
}

func (s faultyStore) GameFileRecords(ctx context.Context, id ident.GameID) (ports.GameFileRecords, error) {
	return orFault(ctx, s.f, fault{name: "GameFileRecords"}, func() (ports.GameFileRecords, error) { return s.Store.GameFileRecords(ctx, id) })
}

func (s faultyStore) ImportGame(ctx context.Context, imp ports.GameImport) (ident.GameID, error) {
	return orFault(ctx, s.f, fault{name: "ImportGame", write: true}, func() (ident.GameID, error) { return s.Store.ImportGame(ctx, imp) })
}

func (s faultyStore) DeleteWorld(ctx context.Context, key ident.WorldKey) error {
	return errOrFault(ctx, s.f, fault{name: "DeleteWorld", write: true}, func() error { return s.Store.DeleteWorld(ctx, key) })
}

func (s faultyStore) Characters(ctx context.Context, worldKey ident.WorldKey) ([]world.Character, error) {
	return orFault(ctx, s.f, fault{name: "Characters", record: failure.RecordCharacter}, func() ([]world.Character, error) { return s.Store.Characters(ctx, worldKey) })
}

func (s faultyStore) Character(ctx context.Context, worldKey ident.WorldKey, id ident.CharacterID) (world.Character, error) {
	return orFault(ctx, s.f, fault{name: "Character", record: failure.RecordCharacter}, func() (world.Character, error) { return s.Store.Character(ctx, worldKey, id) })
}

func (s faultyStore) SaveCharacter(ctx context.Context, c world.Character) error {
	return errOrFault(ctx, s.f, fault{name: "SaveCharacter", write: true}, func() error { return s.Store.SaveCharacter(ctx, c) })
}

func (s faultyStore) DeleteCharacter(ctx context.Context, worldKey ident.WorldKey, id ident.CharacterID) error {
	return errOrFault(ctx, s.f, fault{name: "DeleteCharacter", write: true}, func() error { return s.Store.DeleteCharacter(ctx, worldKey, id) })
}

func (s faultyStore) Personas(ctx context.Context) ([]world.Persona, error) {
	return orFault(ctx, s.f, fault{name: "Personas", record: failure.RecordPersona}, func() ([]world.Persona, error) { return s.Store.Personas(ctx) })
}

func (s faultyStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	return orFault(ctx, s.f, fault{name: "Persona", record: failure.RecordPersona}, func() (world.Persona, error) { return s.Store.Persona(ctx, key) })
}

func (s faultyStore) SavePersona(ctx context.Context, p world.Persona) error {
	return errOrFault(ctx, s.f, fault{name: "SavePersona", write: true}, func() error { return s.Store.SavePersona(ctx, p) })
}

func (s faultyStore) DeletePersona(ctx context.Context, key ident.PersonaKey) error {
	return errOrFault(ctx, s.f, fault{name: "DeletePersona", write: true}, func() error { return s.Store.DeletePersona(ctx, key) })
}

func (s faultyStore) Presets(ctx context.Context) ([]preset.Preset, error) {
	return orFault(ctx, s.f, fault{name: "Presets", record: failure.RecordPreset}, func() ([]preset.Preset, error) { return s.Store.Presets(ctx) })
}

func (s faultyStore) Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	return orFault(ctx, s.f, fault{name: "Preset", record: failure.RecordPreset}, func() (preset.Preset, error) { return s.Store.Preset(ctx, id) })
}

func (s faultyStore) SavePreset(ctx context.Context, p preset.Preset) error {
	return errOrFault(ctx, s.f, fault{name: "SavePreset", write: true}, func() error { return s.Store.SavePreset(ctx, p) })
}

func (s faultyStore) DeletePreset(ctx context.Context, id ident.PresetID) error {
	return errOrFault(ctx, s.f, fault{name: "DeletePreset", write: true}, func() error { return s.Store.DeletePreset(ctx, id) })
}

func (s faultyStore) Settings(ctx context.Context) (settings.Settings, error) {
	cfg, err := orFault(ctx, s.f, fault{name: "Settings", record: failure.RecordSettings}, func() (settings.Settings, error) { return s.Store.Settings(ctx) })
	if err != nil {
		return cfg, err
	}
	s.f.mu.Lock()
	edit := s.f.editSettings
	s.f.mu.Unlock()
	if edit != nil {
		edit(&cfg)
	}
	return cfg, nil
}

func (s faultyStore) SaveSettings(ctx context.Context, cfg settings.Settings) error {
	return errOrFault(ctx, s.f, fault{name: "SaveSettings", write: true}, func() error { return s.Store.SaveSettings(ctx, cfg) })
}

func (s faultyStore) DeleteConnection(ctx context.Context, id ident.ConnectionID) error {
	return errOrFault(ctx, s.f, fault{name: "DeleteConnection", write: true}, func() error { return s.Store.DeleteConnection(ctx, id) })
}

func (s faultyStore) SetModeDefault(ctx context.Context, mode world.NarratorMode, presetID ident.PresetID) error {
	return errOrFault(ctx, s.f, fault{name: "SetModeDefault", write: true}, func() error { return s.Store.SetModeDefault(ctx, mode, presetID) })
}

func (s faultyStore) ActiveGame(ctx context.Context) (ident.GameID, bool, error) {
	if err := s.f.check(ctx, fault{name: "ActiveGame", record: failure.RecordGame}); err != nil {
		return 0, false, err
	}
	return s.Store.ActiveGame(ctx)
}

func (s faultyStore) SetActiveGame(ctx context.Context, id ident.GameID) error {
	return errOrFault(ctx, s.f, fault{name: "SetActiveGame", write: true}, func() error { return s.Store.SetActiveGame(ctx, id) })
}

func (s faultyStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	return orFault(ctx, s.f, fault{name: "Game", record: failure.RecordGame}, func() (story.Game, error) { return s.Store.Game(ctx, id) })
}

func (s faultyStore) ListSavedGames(ctx context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error) {
	return orFault(ctx, s.f, fault{name: "ListSavedGames", record: failure.RecordGame}, func() (story.GamePage, error) { return s.Store.ListSavedGames(ctx, exclude, page, pageSize) })
}

func (s faultyStore) ListAllGameIDs(ctx context.Context) ([]ident.GameID, error) {
	return orFault(ctx, s.f, fault{name: "ListAllGameIDs", record: failure.RecordGame}, func() ([]ident.GameID, error) { return s.Store.ListAllGameIDs(ctx) })
}

func (s faultyStore) CreateGame(ctx context.Context, g story.NewGame) (ident.GameID, error) {
	return orFault(ctx, s.f, fault{name: "CreateGame", write: true}, func() (ident.GameID, error) { return s.Store.CreateGame(ctx, g) })
}

func (s faultyStore) ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error) {
	return orFault(ctx, s.f, fault{name: "ResetGame", write: true}, func() (ident.GameID, error) { return s.Store.ResetGame(ctx, id, newName) })
}

func (s faultyStore) DeleteGame(ctx context.Context, id ident.GameID) error {
	return errOrFault(ctx, s.f, fault{name: "DeleteGame", write: true}, func() error { return s.Store.DeleteGame(ctx, id) })
}

func (s faultyStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	return orFault(ctx, s.f, fault{name: "FullStory", record: failure.RecordStory, story: true}, func() ([]story.Message, error) { return s.Store.Story(ctx, id) })
}

func (s faultyStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	return orFault(ctx, s.f, fault{name: "StoryWindow", record: failure.RecordStory, story: true}, func() (ports.StoryWindow, error) { return s.Store.StoryWindow(ctx, id, query) })
}

func (s faultyStore) StoryOutline(ctx context.Context, id ident.GameID) ([]story.OutlineRow, error) {
	return orFault(ctx, s.f, fault{name: "StoryOutline", record: failure.RecordStory, story: true}, func() ([]story.OutlineRow, error) { return s.Store.StoryOutline(ctx, id) })
}

func (s faultyStore) ActiveSwipeStates(ctx context.Context, id ident.GameID) ([]story.SwipeState, error) {
	return orFault(ctx, s.f, fault{name: "ActiveSwipeStates", record: failure.RecordStory, story: true}, func() ([]story.SwipeState, error) { return s.Store.ActiveSwipeStates(ctx, id) })
}

func (s faultyStore) Dock(ctx context.Context, id ident.GameID) (story.Dock, error) {
	return orFault(ctx, s.f, fault{name: "Dock", record: failure.RecordDock}, func() (story.Dock, error) { return s.Store.Dock(ctx, id) })
}

func (s faultyStore) RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	return orFault(ctx, s.f, fault{name: "RewriteChats", record: failure.RecordStory}, func() (map[ident.MessageID]story.RewriteChat, error) { return s.Store.RewriteChats(ctx, id) })
}

func (s faultyStore) MemoryEntries(ctx context.Context, id ident.GameID) ([]story.MemoryEntry, error) {
	return orFault(ctx, s.f, fault{name: "MemoryEntries", record: failure.RecordStory}, func() ([]story.MemoryEntry, error) { return s.Store.MemoryEntries(ctx, id) })
}

func (s faultyStore) CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error) {
	return orFault(ctx, s.f, fault{name: "CardChanges", record: failure.RecordStory}, func() ([]story.CardChange, error) { return s.Store.CardChanges(ctx, id) })
}

func (s faultyStore) HistoryCuts(ctx context.Context, id ident.GameID) ([]story.HistoryCutRecord, error) {
	return orFault(ctx, s.f, fault{name: "HistoryCuts", record: failure.RecordStory}, func() ([]story.HistoryCutRecord, error) { return s.Store.HistoryCuts(ctx, id) })
}

func (s faultyStore) PlayerChanges(ctx context.Context, id ident.GameID) ([]story.PlayerChange, error) {
	return orFault(ctx, s.f, fault{name: "PlayerChanges", record: failure.RecordStory}, func() ([]story.PlayerChange, error) { return s.Store.PlayerChanges(ctx, id) })
}

func (s faultyStore) RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error) {
	return orFault(ctx, s.f, fault{name: "RecordCall", write: true}, func() (int64, error) { return s.Store.RecordCall(ctx, msg) })
}

func (s faultyStore) LLMMessage(ctx context.Context, id int64) (story.LLMMessage, error) {
	return orFault(ctx, s.f, fault{name: "LLMMessage"}, func() (story.LLMMessage, error) { return s.Store.LLMMessage(ctx, id) })
}

func (s faultyStore) ListLLMMessages(ctx context.Context, gameFilter *ident.GameID, limit int) ([]story.LLMMessage, error) {
	return orFault(ctx, s.f, fault{name: "ListLLMMessages"}, func() ([]story.LLMMessage, error) { return s.Store.ListLLMMessages(ctx, gameFilter, limit) })
}

func (s faultyStore) ListAllLLMMessages(ctx context.Context) ([]story.LLMMessage, error) {
	return orFault(ctx, s.f, fault{name: "ListAllLLMMessages"}, func() ([]story.LLMMessage, error) { return s.Store.ListAllLLMMessages(ctx) })
}

func (s faultyStore) NewestPerRole(ctx context.Context) (map[failure.Role]story.LLMMessage, error) {
	return orFault(ctx, s.f, fault{name: "NewestPerRole"}, func() (map[failure.Role]story.LLMMessage, error) { return s.Store.NewestPerRole(ctx) })
}

func (s faultyStore) PruneLLMMessages(ctx context.Context, keepPerGame int) (int, error) {
	return orFault(ctx, s.f, fault{name: "PruneLLMMessages", write: true}, func() (int, error) { return s.Store.PruneLLMMessages(ctx, keepPerGame) })
}

func (s faultyStore) PurgeLLMPrompts(ctx context.Context, sanitizeError func(string) string) (int, error) {
	return orFault(ctx, s.f, fault{name: "PurgeLLMPrompts", write: true}, func() (int, error) { return s.Store.PurgeLLMPrompts(ctx, sanitizeError) })
}

func (s faultyStore) PutImage(ctx context.Context, img world.Image) error {
	return errOrFault(ctx, s.f, fault{name: "PutImage", write: true}, func() error { return s.Store.PutImage(ctx, img) })
}

func (s faultyStore) Image(ctx context.Context, hash string) (world.Image, error) {
	return orFault(ctx, s.f, fault{name: "Image"}, func() (world.Image, error) { return s.Store.Image(ctx, hash) })
}

func (s faultyStore) DeleteImage(ctx context.Context, hash string) error {
	return errOrFault(ctx, s.f, fault{name: "DeleteImage", write: true}, func() error { return s.Store.DeleteImage(ctx, hash) })
}

func (s faultyStore) ListImageHashes(ctx context.Context) ([]string, error) {
	return orFault(ctx, s.f, fault{name: "ListImageHashes"}, func() ([]string, error) { return s.Store.ListImageHashes(ctx) })
}

func (s faultyStore) GameRecords(ctx context.Context, id ident.GameID) (ports.GameRecords, error) {
	return orFault(ctx, s.f, fault{name: "GameRecords", record: failure.RecordGame}, func() (ports.GameRecords, error) { return s.Store.GameRecords(ctx, id) })
}

type faultyTx struct {
	ports.GameTx
	f *Faults
}

func (t faultyTx) Game() (story.Game, error) {
	return orFault(context.Background(), t.f, fault{name: "TxGame", record: failure.RecordGame}, func() (story.Game, error) { return t.GameTx.Game() })
}

func (t faultyTx) Story() ([]story.Message, error) {
	return orFault(context.Background(), t.f, fault{name: "TxStory", record: failure.RecordStory}, func() ([]story.Message, error) { return t.GameTx.Story() })
}

func (t faultyTx) Dock() (story.Dock, error) {
	return orFault(context.Background(), t.f, fault{name: "TxDock", record: failure.RecordDock}, func() (story.Dock, error) { return t.GameTx.Dock() })
}

func (t faultyTx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	return orFault(context.Background(), t.f, fault{name: "TxRewriteChats", record: failure.RecordStory}, func() (map[ident.MessageID]story.RewriteChat, error) { return t.GameTx.RewriteChats() })
}

func (t faultyTx) MemoryEntries() ([]story.MemoryEntry, error) {
	return orFault(context.Background(), t.f, fault{name: "TxMemoryEntries", record: failure.RecordStory}, func() ([]story.MemoryEntry, error) { return t.GameTx.MemoryEntries() })
}

func (t faultyTx) CardChanges() ([]story.CardChange, error) {
	return orFault(context.Background(), t.f, fault{name: "TxCardChanges", record: failure.RecordStory}, func() ([]story.CardChange, error) { return t.GameTx.CardChanges() })
}

func (t faultyTx) HistoryCuts() ([]story.HistoryCutRecord, error) {
	return orFault(context.Background(), t.f, fault{name: "TxHistoryCuts", record: failure.RecordStory}, func() ([]story.HistoryCutRecord, error) { return t.GameTx.HistoryCuts() })
}

func (t faultyTx) PlayerChanges() ([]story.PlayerChange, error) {
	return orFault(context.Background(), t.f, fault{name: "TxPlayerChanges", record: failure.RecordStory}, func() ([]story.PlayerChange, error) { return t.GameTx.PlayerChanges() })
}

func (t faultyTx) SaveText(entries ...story.NewMessage) ([]ident.MessageID, error) {
	return orFault(context.Background(), t.f, fault{name: "SaveText", write: true}, func() ([]ident.MessageID, error) { return t.GameTx.SaveText(entries...) })
}

func (t faultyTx) AddSwipe(msgID ident.MessageID, swipe story.NewSwipe) (int, error) {
	return orFault(context.Background(), t.f, fault{name: "AddSwipe", write: true}, func() (int, error) { return t.GameTx.AddSwipe(msgID, swipe) })
}

func (t faultyTx) AddEvent(msg story.NewMessage) (ident.MessageID, error) {
	return orFault(context.Background(), t.f, fault{name: "AddEvent", write: true}, func() (ident.MessageID, error) { return t.GameTx.AddEvent(msg) })
}

func (t faultyTx) SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error {
	return errOrFault(context.Background(), t.f, fault{name: "SaveSwipeState", write: true}, func() error { return t.GameTx.SaveSwipeState(msgID, state) })
}

func (t faultyTx) EditMessage(msgID ident.MessageID, text string) error {
	return errOrFault(context.Background(), t.f, fault{name: "EditMessage", write: true}, func() error { return t.GameTx.EditMessage(msgID, text) })
}

func (t faultyTx) SwitchSwipe(msgID ident.MessageID, swipeIndex int) error {
	return errOrFault(context.Background(), t.f, fault{name: "SwitchSwipe", write: true}, func() error { return t.GameTx.SwitchSwipe(msgID, swipeIndex) })
}

func (t faultyTx) DeleteLast() error {
	return errOrFault(context.Background(), t.f, fault{name: "DeleteLast", write: true}, func() error { return t.GameTx.DeleteLast() })
}

func (t faultyTx) SetFailure(line *failure.Failure) error {
	return errOrFault(context.Background(), t.f, fault{name: "SetFailure", write: true}, func() error { return t.GameTx.SetFailure(line) })
}

func (t faultyTx) SetDock(dock story.Dock) error {
	return errOrFault(context.Background(), t.f, fault{name: "SetDock", write: true}, func() error { return t.GameTx.SetDock(dock) })
}

func (t faultyTx) UpdateGameSettings(displayName string, settings story.GameSettings) error {
	return errOrFault(context.Background(), t.f, fault{name: "UpdateGameSettings", write: true}, func() error { return t.GameTx.UpdateGameSettings(displayName, settings) })
}

func (t faultyTx) AddChatRequest(msgID ident.MessageID, text string) (ident.RequestID, error) {
	return orFault(context.Background(), t.f, fault{name: "AddChatRequest", write: true}, func() (ident.RequestID, error) { return t.GameTx.AddChatRequest(msgID, text) })
}

func (t faultyTx) StoreDraft(msgID ident.MessageID, reqID ident.RequestID, text string, llmMessageID *int64) (ident.DraftID, error) {
	return orFault(context.Background(), t.f, fault{name: "StoreDraft", write: true}, func() (ident.DraftID, error) { return t.GameTx.StoreDraft(msgID, reqID, text, llmMessageID) })
}

func (t faultyTx) ShowDraft(msgID ident.MessageID, reqID ident.RequestID, draftIndex int) error {
	return errOrFault(context.Background(), t.f, fault{name: "ShowDraft", write: true}, func() error { return t.GameTx.ShowDraft(msgID, reqID, draftIndex) })
}

func (t faultyTx) UseDraft(msgID ident.MessageID, draftID ident.DraftID) (int, error) {
	return orFault(context.Background(), t.f, fault{name: "UseDraft", write: true}, func() (int, error) { return t.GameTx.UseDraft(msgID, draftID) })
}

func (t faultyTx) RemoveChatRequest(msgID ident.MessageID, reqID ident.RequestID) error {
	return errOrFault(context.Background(), t.f, fault{name: "RemoveChatRequest", write: true}, func() error { return t.GameTx.RemoveChatRequest(msgID, reqID) })
}

func (t faultyTx) SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error) {
	return orFault(context.Background(), t.f, fault{name: "SaveMemoryEntries", write: true}, func() ([]ident.MemoryEntryID, error) { return t.GameTx.SaveMemoryEntries(msgID, swipeIndex, entries) })
}

func (t faultyTx) SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error) {
	return orFault(context.Background(), t.f, fault{name: "SaveCardChanges", write: true}, func() ([]ident.CardChangeID, error) { return t.GameTx.SaveCardChanges(msgID, swipeIndex, changes) })
}

func (t faultyTx) SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error) {
	return orFault(context.Background(), t.f, fault{name: "SaveHistoryCuts", write: true}, func() ([]ident.HistoryCutID, error) { return t.GameTx.SaveHistoryCuts(msgID, swipeIndex, cuts) })
}

func (t faultyTx) SetCardChangeUndone(id ident.CardChangeID, undone bool) error {
	return errOrFault(context.Background(), t.f, fault{name: "SetCardChangeUndone", write: true}, func() error { return t.GameTx.SetCardChangeUndone(id, undone) })
}

func (t faultyTx) SavePlayerChanges(changes ...story.NewPlayerChange) error {
	return errOrFault(context.Background(), t.f, fault{name: "SavePlayerChanges", write: true}, func() error { return t.GameTx.SavePlayerChanges(changes...) })
}
