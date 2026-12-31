package memstore

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Rolled back atomically on failed Update calls.
type idSeqs struct {
	Game       ident.GameID
	Msg        ident.MessageID
	Req        ident.RequestID
	Draft      ident.DraftID
	Mem        ident.MemoryEntryID
	Card       ident.CardChangeID
	HistoryCut ident.HistoryCutID
	PlayerCard ident.PlayerChangeID
}

type chatKey struct {
	message ident.MessageID
	swipe   int
}

type gameRec struct {
	Game          story.Game
	Dock          story.Dock
	Messages      []story.Message
	Chats         map[chatKey]story.RewriteChat
	Memories      []story.MemoryEntry
	Cards         []story.CardChange
	HistoryCuts   []story.HistoryCutRecord
	PlayerChanges []story.PlayerChange
	bytes         int64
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
	cuts := make([]story.HistoryCutRecord, len(g.HistoryCuts))
	for i, h := range g.HistoryCuts {
		cuts[i] = cloneHistoryCutRecord(h)
	}
	playerChanges := make([]story.PlayerChange, len(g.PlayerChanges))
	for i, p := range g.PlayerChanges {
		playerChanges[i] = clonePlayerChange(p)
	}
	return &gameRec{
		Game:          cloneGame(g.Game),
		Dock:          cloneDock(g.Dock),
		Messages:      msgs,
		Chats:         chats,
		Memories:      mems,
		Cards:         cards,
		HistoryCuts:   cuts,
		PlayerChanges: playerChanges,
		bytes:         g.bytes,
	}
}

type playEngine struct {
	Now       func() time.Time
	HasActive bool
	ActiveID  ident.GameID
	Games     map[ident.GameID]*gameRec
	Seqs      idSeqs
}

func newPlayEngine(now func() time.Time) *playEngine {
	return &playEngine{Now: now, Games: map[ident.GameID]*gameRec{}}
}

func (e *playEngine) Exists(id ident.GameID) bool {
	_, ok := e.Games[id]
	return ok
}

func (e *playEngine) UsesWorld(key ident.WorldKey) bool {
	for _, g := range e.Games {
		if g.Game.WorldKey == key {
			return true
		}
	}
	return false
}

func (e *playEngine) ActiveGameRoomsForWorld(key ident.WorldKey) []story.ActiveGameRoom {
	var out []story.ActiveGameRoom
	for _, g := range e.Games {
		if g.Game.WorldKey != key || len(g.Messages) == 0 {
			continue
		}
		last := g.Messages[len(g.Messages)-1]
		if last.ActiveSwipeIndex < 0 || last.ActiveSwipeIndex >= len(last.Swipes) {
			continue
		}
		name := strings.TrimSpace(g.Game.DisplayName)
		if name == "" {
			name = strings.TrimSpace(g.Game.Name)
		}
		out = append(out, story.ActiveGameRoom{
			GameID:      g.Game.ID,
			DisplayName: name,
			State:       last.Swipes[last.ActiveSwipeIndex].State,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GameID < out[j].GameID })
	return out
}

func (e *playEngine) UsesPersona(key ident.PersonaKey) bool {
	for _, g := range e.Games {
		if g.Game.PersonaKey == key {
			return true
		}
	}
	return false
}

func (e *playEngine) CountGamesUsingPreset(id ident.PresetID) int {
	count := 0
	for _, g := range e.Games {
		if bundleUsesPreset(g.Game.Settings.Presets, id) {
			count++
		}
	}
	return count
}

func (e *playEngine) ActiveGame() (ident.GameID, bool, error) {
	if !e.HasActive {
		return 0, false, nil
	}
	if _, ok := e.Games[e.ActiveID]; !ok {
		return 0, false, &ports.ReadError{Record: failure.RecordGame, Err: errtext.ErrNotFound}
	}
	return e.ActiveID, true, nil
}

func (e *playEngine) SetActiveGame(id ident.GameID) error {
	if _, ok := e.Games[id]; !ok {
		return fmt.Errorf("%w: game %d", errtext.ErrNotFound, id)
	}
	e.ActiveID = id
	e.HasActive = true
	return nil
}

func (e *playEngine) GameRecord(id ident.GameID) (*gameRec, error) {
	g, ok := e.Games[id]
	if !ok {
		return nil, &ports.ReadError{Record: failure.RecordGame, Err: errtext.ErrNotFound}
	}
	return g, nil
}

func (e *playEngine) Game(id ident.GameID) (story.Game, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return story.Game{}, err
	}
	return cloneGame(g.Game), nil
}

func (e *playEngine) ListSavedGames(exclude *ident.GameID, page, pageSize int) (story.GamePage, error) {
	all := make([]story.Game, 0, len(e.Games))
	for id, g := range e.Games {
		if exclude != nil && id == *exclude {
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

func (e *playEngine) ListAllGameIDs() []ident.GameID {
	ids := make([]ident.GameID, 0, len(e.Games))
	for id := range e.Games {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// The World must carry its Characters.
func (e *playEngine) StartGame(g story.Game, w world.World, per world.Persona, checkLimit func(int64) error) (ident.GameID, int64, error) {
	gid, sz, err := e.InsertGame(g, w, per, checkLimit)
	if err != nil {
		return 0, 0, err
	}
	e.ActiveID = gid
	e.HasActive = true
	return gid, sz, nil
}

func (e *playEngine) InsertGame(g story.Game, w world.World, per world.Persona, checkLimit func(int64) error) (ident.GameID, int64, error) {
	for _, existing := range e.Games {
		if existing.Game.Name == g.Name {
			return 0, 0, fmt.Errorf("%w: game name %q", errtext.ErrDuplicateName, g.Name)
		}
	}
	now := e.Now()
	gid := e.Seqs.Game + 1
	g.ID = gid
	g.CreatedAt = now
	g.UpdatedAt = now
	g.Failure = nil

	mid := e.Seqs.Msg + 1
	opening, active := story.NewOpening(w, per, g.Settings.Perspective, g.Settings.Tense)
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
	rec := &gameRec{
		Game:     cloneGame(g),
		Dock:     story.Dock{},
		Messages: []story.Message{msg},
		Chats:    map[chatKey]story.RewriteChat{},
	}
	rec.bytes = gameRecBytes(rec)
	if checkLimit != nil {
		if err := checkLimit(rec.bytes); err != nil {
			return 0, 0, err
		}
	}
	e.Seqs.Game = gid
	e.Seqs.Msg = mid
	e.Games[gid] = rec
	return gid, rec.bytes, nil
}

func (e *playEngine) DeleteGame(id ident.GameID) (bool, error) {
	if _, ok := e.Games[id]; !ok {
		return false, nil
	}
	if e.HasActive && e.ActiveID == id {
		e.HasActive = false
		e.ActiveID = 0
	}
	delete(e.Games, id)
	return true, nil
}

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

func (t *playTx) Commit() bool {
	if !t.mutated {
		return false
	}
	t.engine.Games[t.id] = t.game
	t.engine.Seqs = t.seqs
	return true
}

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
			continue
		}
		if idx, ok := active[*c.OwningMessageID]; ok && c.OwningSwipeIndex != nil && idx == *c.OwningSwipeIndex {
			out = append(out, cloneCardChange(c))
		}
	}
	sortCards(out)
	return out
}

func (g *gameRec) activeHistoryCuts() []story.HistoryCutRecord {
	active := g.activeSwipeMap()
	out := []story.HistoryCutRecord{}
	for _, h := range g.HistoryCuts {
		if idx, ok := active[h.OwningMessageID]; ok && idx == h.OwningSwipeIndex {
			out = append(out, cloneHistoryCutRecord(h))
		}
	}
	sortHistoryCuts(out, true)
	return out
}

func (g *gameRec) storyOutlineCopy() []story.OutlineRow {
	out := make([]story.OutlineRow, len(g.Messages))
	for i, m := range g.Messages {
		sw := m.Swipes[m.ActiveSwipeIndex]
		out[i] = story.OutlineRow{
			ID:               m.ID,
			Kind:             m.Kind,
			ActiveSwipeIndex: m.ActiveSwipeIndex,
			EventRecord:      story.CloneEventRecord(sw.EventRecord),
			State:            cloneSwipeState(sw.State),
		}
	}
	return out
}

func (g *gameRec) StoryWindow(query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	if query.FromID < 0 || query.BeforeID < 0 || query.Limit < 0 {
		return ports.StoryWindow{}, bad("invalid story window query")
	}
	total := len(g.Messages)
	if total == 0 {
		return ports.StoryWindow{Messages: []story.Message{}}, nil
	}
	start := 0
	if query.FromID > 0 {
		for start < total && g.Messages[start].ID < query.FromID {
			start++
		}
	}
	end := total
	if query.BeforeID > 0 {
		end = 0
		for end < total && g.Messages[end].ID < query.BeforeID {
			end++
		}
	}
	if start >= end {
		hasEarlier := false
		if query.FromID > 0 || query.BeforeID > 0 {
			boundary := query.FromID
			if query.BeforeID > 0 && (boundary == 0 || query.BeforeID < boundary) {
				boundary = query.BeforeID
			}
			hasEarlier = g.Messages[0].ID < boundary
		}
		return ports.StoryWindow{Messages: []story.Message{}, Total: total, HasEarlier: hasEarlier}, nil
	}
	if query.Limit > 0 && end-start > query.Limit {
		if query.FromID == 0 {
			start = end - query.Limit
		} else {
			end = start + query.Limit
		}
	}
	msgs := make([]story.Message, end-start)
	for i := start; i < end; i++ {
		msgs[i-start] = cloneMessage(g.Messages[i])
	}
	return ports.StoryWindow{
		Messages:   msgs,
		Total:      total,
		HasEarlier: start > 0,
	}, nil
}

func (g *gameRec) activeStatesCopy() []story.SwipeState {
	out := make([]story.SwipeState, len(g.Messages))
	for i, m := range g.Messages {
		out[i] = cloneSwipeState(m.Swipes[m.ActiveSwipeIndex].State)
	}
	return out
}

func (g *gameRec) playerChangesCopy() []story.PlayerChange {
	out := make([]story.PlayerChange, 0, len(g.PlayerChanges))
	for _, p := range g.PlayerChanges {
		out = append(out, clonePlayerChange(p))
	}
	sortPlayerChanges(out)
	return out
}

func (e *playEngine) Story(id ident.GameID) ([]story.Message, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.StoryCopy(), nil
}

func (e *playEngine) StoryWindow(id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return ports.StoryWindow{}, err
	}
	return g.StoryWindow(query)
}

func (e *playEngine) StoryOutline(id ident.GameID) ([]story.OutlineRow, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.storyOutlineCopy(), nil
}

func (e *playEngine) ActiveSwipeStates(id ident.GameID) ([]story.SwipeState, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeStatesCopy(), nil
}

func (e *playEngine) Dock(id ident.GameID) (story.Dock, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return story.Dock{}, err
	}
	return cloneDock(g.Dock), nil
}

func (e *playEngine) RewriteChats(id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.chatsCopy(), nil
}

func (e *playEngine) MemoryEntries(id ident.GameID) ([]story.MemoryEntry, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeMemories(), nil
}

func (e *playEngine) CardChanges(id ident.GameID) ([]story.CardChange, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeCards(), nil
}

func (e *playEngine) HistoryCuts(id ident.GameID) ([]story.HistoryCutRecord, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.activeHistoryCuts(), nil
}

func (e *playEngine) PlayerChanges(id ident.GameID) ([]story.PlayerChange, error) {
	g, err := e.GameRecord(id)
	if err != nil {
		return nil, err
	}
	return g.playerChangesCopy(), nil
}
