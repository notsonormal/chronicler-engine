package harness

import (
	"context"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Method names match Store/GameTx, except GameTx.Story uses "TxStory" so "Story" faults spare transactions.
type Faults struct {
	mu           sync.Mutex
	errs         map[string]error
	skip         map[string]int
	pauses       map[string]*Pause
	editSettings func(*settings.Settings)
}

func (f *Faults) EditSettings(edit func(*settings.Settings)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.editSettings = edit
}

type Pause struct {
	entered chan struct{}
	release chan struct{}
}

func (p *Pause) Entered() <-chan struct{} { return p.entered }

func (p *Pause) Release() { close(p.release) }

// Single-shot: pauses only the next call until Release.
func (f *Faults) PauseNext(method string) *Pause {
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

func (f *Faults) FailAfter(method string, n int, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.errs == nil {
		f.errs, f.skip = map[string]error{}, map[string]int{}
	}
	f.errs[method], f.skip[method] = err, n
}

func (f *Faults) Heal(method string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.errs, method)
}

func (f *Faults) check(method string) error {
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
	return err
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

func (s faultyStore) World(ctx context.Context, key ident.WorldKey) (world.World, error) {
	if err := s.f.check("World"); err != nil {
		return world.World{}, &ports.ReadError{Record: failure.RecordWorld, Err: err}
	}
	return s.Store.World(ctx, key)
}

func (s faultyStore) Worlds(ctx context.Context) ([]world.World, error) {
	if err := s.f.check("Worlds"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordWorld, Err: err}
	}
	return s.Store.Worlds(ctx)
}

func (s faultyStore) Persona(ctx context.Context, key ident.PersonaKey) (world.Persona, error) {
	if err := s.f.check("Persona"); err != nil {
		return world.Persona{}, &ports.ReadError{Record: failure.RecordPersona, Err: err}
	}
	return s.Store.Persona(ctx, key)
}

func (s faultyStore) Personas(ctx context.Context) ([]world.Persona, error) {
	if err := s.f.check("Personas"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordPersona, Err: err}
	}
	return s.Store.Personas(ctx)
}

func (s faultyStore) Preset(ctx context.Context, id ident.PresetID) (preset.Preset, error) {
	if err := s.f.check("Preset"); err != nil {
		return preset.Preset{}, &ports.ReadError{Record: failure.RecordPreset, Err: err}
	}
	return s.Store.Preset(ctx, id)
}

func (s faultyStore) Presets(ctx context.Context) ([]preset.Preset, error) {
	if err := s.f.check("Presets"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordPreset, Err: err}
	}
	return s.Store.Presets(ctx)
}

func (s faultyStore) Settings(ctx context.Context) (settings.Settings, error) {
	if err := s.f.check("Settings"); err != nil {
		return settings.Settings{}, &ports.ReadError{Record: failure.RecordSettings, Err: err}
	}
	cfg, err := s.Store.Settings(ctx)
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

func (s faultyStore) SetActiveGame(ctx context.Context, id ident.GameID) error {
	if err := s.f.check("SetActiveGame"); err != nil {
		return err
	}
	return s.Store.SetActiveGame(ctx, id)
}

func (s faultyStore) Game(ctx context.Context, id ident.GameID) (story.Game, error) {
	if err := s.f.check("Game"); err != nil {
		return story.Game{}, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	return s.Store.Game(ctx, id)
}

func (s faultyStore) ListSavedGames(ctx context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error) {
	if err := s.f.check("ListSavedGames"); err != nil {
		return story.GamePage{}, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	return s.Store.ListSavedGames(ctx, exclude, page, pageSize)
}

func (s faultyStore) ListAllGameIDs(ctx context.Context) ([]ident.GameID, error) {
	if err := s.f.check("ListAllGameIDs"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordGame, Err: err}
	}
	return s.Store.ListAllGameIDs(ctx)
}

func (s faultyStore) Story(ctx context.Context, id ident.GameID) ([]story.Message, error) {
	if err := s.f.check("Story"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	if err := s.f.check("FullStory"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.Story(ctx, id)
}

func (s faultyStore) StoryWindow(ctx context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	if err := s.f.check("Story"); err != nil {
		return ports.StoryWindow{}, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	if err := s.f.check("StoryWindow"); err != nil {
		return ports.StoryWindow{}, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.StoryWindow(ctx, id, query)
}

func (s faultyStore) StoryOutline(ctx context.Context, id ident.GameID) ([]story.OutlineRow, error) {
	if err := s.f.check("Story"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	if err := s.f.check("StoryOutline"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.StoryOutline(ctx, id)
}

func (s faultyStore) ActiveSwipeStates(ctx context.Context, id ident.GameID) ([]story.SwipeState, error) {
	if err := s.f.check("Story"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	if err := s.f.check("ActiveSwipeStates"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.ActiveSwipeStates(ctx, id)
}

func (s faultyStore) Dock(ctx context.Context, id ident.GameID) (story.Dock, error) {
	if err := s.f.check("Dock"); err != nil {
		return story.Dock{}, &ports.ReadError{Record: failure.RecordDock, Err: err}
	}
	return s.Store.Dock(ctx, id)
}

func (s faultyStore) RewriteChats(ctx context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	if err := s.f.check("RewriteChats"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.RewriteChats(ctx, id)
}

func (s faultyStore) MemoryEntries(ctx context.Context, id ident.GameID) ([]story.MemoryEntry, error) {
	if err := s.f.check("MemoryEntries"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.MemoryEntries(ctx, id)
}

func (s faultyStore) CardChanges(ctx context.Context, id ident.GameID) ([]story.CardChange, error) {
	if err := s.f.check("CardChanges"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.CardChanges(ctx, id)
}

func (s faultyStore) HistoryCuts(ctx context.Context, id ident.GameID) ([]story.HistoryCutRecord, error) {
	if err := s.f.check("HistoryCuts"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.HistoryCuts(ctx, id)
}

func (s faultyStore) PlayerChanges(ctx context.Context, id ident.GameID) ([]story.PlayerChange, error) {
	if err := s.f.check("PlayerChanges"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return s.Store.PlayerChanges(ctx, id)
}

func (s faultyStore) CreateGame(ctx context.Context, g story.NewGame) (ident.GameID, error) {
	if err := s.f.check("CreateGame"); err != nil {
		return 0, err
	}
	return s.Store.CreateGame(ctx, g)
}

func (s faultyStore) ImportWorld(ctx context.Context, imp ports.WorldImport) error {
	if err := s.f.check("ImportWorld"); err != nil {
		return err
	}
	return s.Store.ImportWorld(ctx, imp)
}

func (s faultyStore) GameFileRecords(ctx context.Context, id ident.GameID) (ports.GameFileRecords, error) {
	if err := s.f.check("GameFileRecords"); err != nil {
		return ports.GameFileRecords{}, err
	}
	return s.Store.GameFileRecords(ctx, id)
}

func (s faultyStore) ImportGame(ctx context.Context, imp ports.GameImport) (ident.GameID, error) {
	if err := s.f.check("ImportGame"); err != nil {
		return 0, err
	}
	return s.Store.ImportGame(ctx, imp)
}

func (s faultyStore) ResetGame(ctx context.Context, id ident.GameID, newName string) (ident.GameID, error) {
	if err := s.f.check("ResetGame"); err != nil {
		return 0, err
	}
	return s.Store.ResetGame(ctx, id, newName)
}

func (s faultyStore) RecordCall(ctx context.Context, msg story.LLMMessage) (int64, error) {
	if err := s.f.check("RecordCall"); err != nil {
		return 0, err
	}
	return s.Store.RecordCall(ctx, msg)
}

func (s faultyStore) NewestPerRole(ctx context.Context) (map[failure.Role]story.LLMMessage, error) {
	if err := s.f.check("NewestPerRole"); err != nil {
		return nil, err
	}
	return s.Store.NewestPerRole(ctx)
}

func (s faultyStore) SaveSettings(ctx context.Context, cfg settings.Settings) error {
	if err := s.f.check("SaveSettings"); err != nil {
		return err
	}
	return s.Store.SaveSettings(ctx, cfg)
}

func (s faultyStore) DeleteConnection(ctx context.Context, id ident.ConnectionID) error {
	if err := s.f.check("DeleteConnection"); err != nil {
		return err
	}
	return s.Store.DeleteConnection(ctx, id)
}

func (s faultyStore) SavePreset(ctx context.Context, p preset.Preset) error {
	if err := s.f.check("SavePreset"); err != nil {
		return err
	}
	return s.Store.SavePreset(ctx, p)
}

func (s faultyStore) SetModeDefault(ctx context.Context, mode world.NarratorMode, id ident.PresetID) error {
	if err := s.f.check("SetModeDefault"); err != nil {
		return err
	}
	return s.Store.SetModeDefault(ctx, mode, id)
}

func (s faultyStore) CreateWorld(ctx context.Context, meta world.WorldMeta) error {
	if err := s.f.check("CreateWorld"); err != nil {
		return err
	}
	return s.Store.CreateWorld(ctx, meta)
}

func (s faultyStore) DeleteWorld(ctx context.Context, key ident.WorldKey) error {
	if err := s.f.check("DeleteWorld"); err != nil {
		return err
	}
	return s.Store.DeleteWorld(ctx, key)
}

func (s faultyStore) LLMMessage(ctx context.Context, id int64) (story.LLMMessage, error) {
	if err := s.f.check("LLMMessage"); err != nil {
		return story.LLMMessage{}, err
	}
	return s.Store.LLMMessage(ctx, id)
}

func (s faultyStore) ListLLMMessages(ctx context.Context, gameFilter *ident.GameID, limit int) ([]story.LLMMessage, error) {
	if err := s.f.check("ListLLMMessages"); err != nil {
		return nil, err
	}
	return s.Store.ListLLMMessages(ctx, gameFilter, limit)
}

func (s faultyStore) ListAllLLMMessages(ctx context.Context) ([]story.LLMMessage, error) {
	if err := s.f.check("ListAllLLMMessages"); err != nil {
		return nil, err
	}
	return s.Store.ListAllLLMMessages(ctx)
}

type faultyTx struct {
	ports.GameTx
	f *Faults
}

func (t faultyTx) SaveText(entries ...story.NewMessage) ([]ident.MessageID, error) {
	if err := t.f.check("SaveText"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveText(entries...)
}

func (t faultyTx) Story() ([]story.Message, error) {
	if err := t.f.check("TxStory"); err != nil {
		return nil, &ports.ReadError{Record: failure.RecordStory, Err: err}
	}
	return t.GameTx.Story()
}

func (t faultyTx) RewriteChats() (map[ident.MessageID]story.RewriteChat, error) {
	if err := t.f.check("RewriteChats"); err != nil {
		return nil, err
	}
	return t.GameTx.RewriteChats()
}

func (t faultyTx) AddEvent(msg story.NewMessage) (ident.MessageID, error) {
	if err := t.f.check("AddEvent"); err != nil {
		return 0, err
	}
	return t.GameTx.AddEvent(msg)
}

func (t faultyTx) SaveSwipeState(msgID ident.MessageID, state story.SwipeState) error {
	if err := t.f.check("SaveSwipeState"); err != nil {
		return err
	}
	return t.GameTx.SaveSwipeState(msgID, state)
}

func (t faultyTx) EditMessage(msgID ident.MessageID, text string) error {
	if err := t.f.check("EditMessage"); err != nil {
		return err
	}
	return t.GameTx.EditMessage(msgID, text)
}

func (t faultyTx) DeleteLast() error {
	if err := t.f.check("DeleteLast"); err != nil {
		return err
	}
	return t.GameTx.DeleteLast()
}

func (t faultyTx) SwitchSwipe(msgID ident.MessageID, swipeIndex int) error {
	if err := t.f.check("SwitchSwipe"); err != nil {
		return err
	}
	return t.GameTx.SwitchSwipe(msgID, swipeIndex)
}

func (t faultyTx) SetFailure(line *failure.Failure) error {
	if err := t.f.check("SetFailure"); err != nil {
		return err
	}
	return t.GameTx.SetFailure(line)
}

func (t faultyTx) SaveMemoryEntries(msgID ident.MessageID, swipeIndex int, entries []story.NewMemoryEntry) ([]ident.MemoryEntryID, error) {
	if err := t.f.check("SaveMemoryEntries"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveMemoryEntries(msgID, swipeIndex, entries)
}

func (t faultyTx) SaveCardChanges(msgID ident.MessageID, swipeIndex int, changes []story.NewCardChange) ([]ident.CardChangeID, error) {
	if err := t.f.check("SaveCardChanges"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveCardChanges(msgID, swipeIndex, changes)
}

func (t faultyTx) SaveHistoryCuts(msgID ident.MessageID, swipeIndex int, cuts []story.NewHistoryCutRecord) ([]ident.HistoryCutID, error) {
	if err := t.f.check("SaveHistoryCuts"); err != nil {
		return nil, err
	}
	return t.GameTx.SaveHistoryCuts(msgID, swipeIndex, cuts)
}

func (t faultyTx) HistoryCuts() ([]story.HistoryCutRecord, error) {
	if err := t.f.check("TxHistoryCuts"); err != nil {
		return nil, err
	}
	return t.GameTx.HistoryCuts()
}

func (t faultyTx) CardChanges() ([]story.CardChange, error) {
	if err := t.f.check("TxCardChanges"); err != nil {
		return nil, err
	}
	return t.GameTx.CardChanges()
}

func (t faultyTx) PlayerChanges() ([]story.PlayerChange, error) {
	if err := t.f.check("TxPlayerChanges"); err != nil {
		return nil, err
	}
	return t.GameTx.PlayerChanges()
}

func (t faultyTx) SetCardChangeUndone(id ident.CardChangeID, undone bool) error {
	if err := t.f.check("SetCardChangeUndone"); err != nil {
		return err
	}
	return t.GameTx.SetCardChangeUndone(id, undone)
}

func (t faultyTx) SavePlayerChanges(changes ...story.NewPlayerChange) error {
	if err := t.f.check("SavePlayerChanges"); err != nil {
		return err
	}
	return t.GameTx.SavePlayerChanges(changes...)
}

func (t faultyTx) UpdateGameSettings(displayName string, s story.GameSettings) error {
	if err := t.f.check("UpdateGameSettings"); err != nil {
		return err
	}
	return t.GameTx.UpdateGameSettings(displayName, s)
}
