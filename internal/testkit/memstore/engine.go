package memstore

import (
	"fmt"
	"sort"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// idSeqs tracks monotonic ID counters rolled back atomically on failed Update calls.
type idSeqs struct {
	Game  ident.GameID
	Msg   ident.MessageID
	Req   ident.RequestID
	Draft ident.DraftID
	Mem   ident.MemoryEntryID
	Card  ident.CardChangeID
}

type chatKey struct {
	message ident.MessageID
	swipe   int
}

// gameRec stores one Game with its Story, Dock, Rewrite chats, Memory entries and Card changes.
type gameRec struct {
	Game     story.Game
	Dock     story.Dock
	Messages []story.Message
	Chats    map[chatKey]story.RewriteChat
	Memories []story.MemoryEntry
	Cards    []story.CardChange
}

func cloneGameRec(g *gameRec) *gameRec {
	msgs := make([]story.Message, len(g.Messages))
	for i, m := range g.Messages {
		msgs[i] = cloneMessage(m)
	}
	chats := make(map[chatKey]story.RewriteChat, len(g.Chats))
	for k, c := range g.Chats {
		chats[k] = cloneRewriteChat(c)
	}
	mems := make([]story.MemoryEntry, len(g.Memories))
	for i, e := range g.Memories {
		mems[i] = cloneMemoryEntry(e)
	}
	cards := make([]story.CardChange, len(g.Cards))
	for i, c := range g.Cards {
		cards[i] = cloneCardChange(c)
	}
	return &gameRec{
		Game:     cloneGame(g.Game),
		Dock:     cloneDock(g.Dock),
		Messages: msgs,
		Chats:    chats,
		Memories: mems,
		Cards:    cards,
	}
}

// playEngine holds all in-memory Game records and the active Game pointer.
type playEngine struct {
	Now       func() time.Time
	HasActive bool
	ActiveID  ident.GameID
	Games     map[ident.GameID]*gameRec
	Seqs      idSeqs
}

// newPlayEngine creates an empty playEngine using now for UTC timestamps.
func newPlayEngine(now func() time.Time) *playEngine {
	return &playEngine{Now: now, Games: map[ident.GameID]*gameRec{}}
}

// Exists reports whether id names a stored Game.
func (e *playEngine) Exists(id ident.GameID) bool {
	_, ok := e.Games[id]
	return ok
}

// UsesWorld reports whether any Game references worldKey.
func (e *playEngine) UsesWorld(key ident.WorldKey) bool {
	for _, g := range e.Games {
		if g.Game.WorldKey == key {
			return true
		}
	}
	return false
}

// UsesPersona reports whether any Game references personaKey.
func (e *playEngine) UsesPersona(key ident.PersonaKey) bool {
	for _, g := range e.Games {
		if g.Game.PersonaKey == key {
			return true
		}
	}
	return false
}

// CountGamesUsingPreset returns the number of distinct Games referencing id in any preset slot.
func (e *playEngine) CountGamesUsingPreset(id ident.PresetID) int {
	count := 0
	for _, g := range e.Games {
		if bundleUsesPreset(g.Game.Settings.Presets, id) {
			count++
		}
	}
	return count
}

// ActiveGame returns the active Game ID, or *ReadError{RecordGame, ErrNotFound} when dangling.
func (e *playEngine) ActiveGame() (ident.GameID, bool, error) {
	if !e.HasActive {
		return 0, false, nil
	}
	if _, ok := e.Games[e.ActiveID]; !ok {
		return 0, false, &ports.ReadError{Record: failure.RecordGame, Err: errtext.ErrNotFound}
	}
	return e.ActiveID, true, nil
}

// SetActiveGame points the active pointer at an existing Game.
func (e *playEngine) SetActiveGame(id ident.GameID) error {
	if _, ok := e.Games[id]; !ok {
		return fmt.Errorf("%w: game %d", errtext.ErrNotFound, id)
	}
	e.ActiveID = id
	e.HasActive = true
	return nil
}

// GameRecord returns the internal gameRec or *ReadError{RecordGame, ErrNotFound}.
func (e *playEngine) GameRecord(id ident.GameID) (*gameRec, error) {
	g, ok := e.Games[id]
	if !ok {
		return nil, &ports.ReadError{Record: failure.RecordGame, Err: errtext.ErrNotFound}
	}
	return g, nil
}

// Game reads a deep copy of one Game.
func (e *playEngine) Game(id ident.GameID) (story.Game, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return story.Game{}, err
	}
	return cloneGame(g.Game), nil
}

// ListSavedGames pages all Games except the active one, ordered by UpdatedAt desc then ID desc.
func (e *playEngine) ListSavedGames(page, pageSize int) (story.GamePage, error) {
	active, hasActive, err := e.ActiveGame()
	if err != nil {
		return story.GamePage{}, err
	}
	all := make([]story.Game, 0, len(e.Games))
	for id, g := range e.Games {
		if hasActive && id == active {
			continue
		}
		all = append(all, cloneGame(g.Game))
	}
	sort.Slice(all, func(i, j int) bool {
		if cmp := all[i].UpdatedAt.Compare(all[j].UpdatedAt); cmp != 0 {
			return cmp > 0
		}
		return all[i].ID > all[j].ID
	})
	out := story.NewGamePage(page, len(all), pageSize)
	out.Items = all[out.Offset():min(out.Offset()+out.PageSize, len(all))]
	return out, nil
}

// ListAllGameIDs returns every stored Game ID ordered ascending.
func (e *playEngine) ListAllGameIDs() []ident.GameID {
	ids := make([]ident.GameID, 0, len(e.Games))
	for id := range e.Games {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// StartGame inserts a Game with its opening Message and empty dock and marks it active. The World
// must carry its Characters.
func (e *playEngine) StartGame(g story.Game, w world.World, per world.Persona) (ident.GameID, error) {
	for _, existing := range e.Games {
		if existing.Game.Name == g.Name {
			return 0, fmt.Errorf("%w: game name %q", errtext.ErrDuplicateName, g.Name)
		}
	}
	now := e.Now()
	e.Seqs.Game++
	gid := e.Seqs.Game
	g.ID = gid
	g.CreatedAt = now
	g.UpdatedAt = now
	g.Failure = nil

	e.Seqs.Msg++
	mid := e.Seqs.Msg
	opening, active := story.NewOpening(w, per.Name)
	swipes := make([]story.Swipe, len(opening))
	for i, sw := range opening {
		swipes[i] = storedSwipe(i, sw)
	}
	msg := story.Message{
		ID:               mid,
		GameID:           gid,
		Kind:             story.MessageOpeningNarration,
		Timestamp:        now,
		ActiveSwipeIndex: active,
		Swipes:           swipes,
	}
	e.Games[gid] = &gameRec{
		Game:     cloneGame(g),
		Dock:     story.Dock{},
		Messages: []story.Message{msg},
		Chats:    map[chatKey]story.RewriteChat{},
	}
	e.ActiveID = gid
	e.HasActive = true
	return gid, nil
}

// DeleteGame deletes an inactive Game and returns deleted=true, or deleted=false if missing.
func (e *playEngine) DeleteGame(id ident.GameID) (bool, error) {
	if _, ok := e.Games[id]; !ok {
		return false, nil
	}
	if e.HasActive && e.ActiveID == id {
		return false, fmt.Errorf("%w: game %d", ports.ErrActiveGame, id)
	}
	delete(e.Games, id)
	return true, nil
}

// BeginTx clones gameID for an isolated GameTx; Commit applies changes only when mutated.
func (e *playEngine) BeginTx(gameID ident.GameID) (*playTx, error) {
	g, err := e.GameRecord(gameID)
	if err != nil {
		return nil, err
	}
	return &playTx{
		engine: e,
		id:     gameID,
		game:   cloneGameRec(g),
		seqs:   e.Seqs,
	}, nil
}

// Commit stores tx's cloned gameRec and ID counters if mutated and reports whether it mutated.
func (t *playTx) Commit() bool {
	if !t.mutated {
		return false
	}
	t.engine.Games[t.id] = t.game
	t.engine.Seqs = t.seqs
	return true
}

// StoryCopy returns a deep copy of g's Messages oldest-first.
func (g *gameRec) StoryCopy() []story.Message {
	out := make([]story.Message, len(g.Messages))
	for i, m := range g.Messages {
		out[i] = cloneMessage(m)
	}
	return out
}

func (g *gameRec) chatsCopy() map[ident.MessageID]story.RewriteChat {
	out := make(map[ident.MessageID]story.RewriteChat)
	for _, m := range g.Messages {
		c, ok := g.Chats[chatKey{m.ID, m.ActiveSwipeIndex}]
		if !ok || len(c.Requests) == 0 {
			continue
		}
		c.MessageID = m.ID
		c.SwipeIndex = m.ActiveSwipeIndex
		out[m.ID] = cloneRewriteChat(c)
	}
	return out
}

func (g *gameRec) activeSwipeMap() map[ident.MessageID]int {
	m := make(map[ident.MessageID]int, len(g.Messages))
	for _, msg := range g.Messages {
		m[msg.ID] = msg.ActiveSwipeIndex
	}
	return m
}

func (g *gameRec) activeMemories() []story.MemoryEntry {
	active := g.activeSwipeMap()
	out := []story.MemoryEntry{}
	for _, e := range g.Memories {
		if idx, ok := active[e.OwningMessageID]; ok && idx == e.OwningSwipeIndex {
			out = append(out, cloneMemoryEntry(e))
		}
	}
	sortMemories(out)
	return out
}

func (g *gameRec) activeCards() []story.CardChange {
	active := g.activeSwipeMap()
	out := []story.CardChange{}
	for _, c := range g.Cards {
		if c.OwningMessageID == nil {
			out = append(out, cloneCardChange(c))
			continue
		}
		if idx, ok := active[*c.OwningMessageID]; ok && c.OwningSwipeIndex != nil && idx == *c.OwningSwipeIndex {
			out = append(out, cloneCardChange(c))
		}
	}
	sortCards(out)
	return out
}

// Story reads all Messages of gameID oldest-first.
func (e *playEngine) Story(id ident.GameID) ([]story.Message, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.StoryCopy(), nil
}

// Dock reads the dock of gameID.
func (e *playEngine) Dock(id ident.GameID) (story.Dock, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return story.Dock{}, err
	}
	return cloneDock(g.Dock), nil
}

// RewriteChats reads the Rewrite chat of each Message's active Swipe of gameID.
func (e *playEngine) RewriteChats(id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.chatsCopy(), nil
}

// MemoryEntries reads active-Swipe Memory entries of gameID.
func (e *playEngine) MemoryEntries(id ident.GameID) ([]story.MemoryEntry, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeMemories(), nil
}

// CardChanges reads unowned and active-Swipe Card changes of gameID.
func (e *playEngine) CardChanges(id ident.GameID) ([]story.CardChange, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeCards(), nil
}
