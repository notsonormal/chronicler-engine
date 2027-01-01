package memstore

import (
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type SnapshotSeqs struct {
	Game       ident.GameID
	Msg        ident.MessageID
	Req        ident.RequestID
	Draft      ident.DraftID
	Mem        ident.MemoryEntryID
	Card       ident.CardChangeID
	HistoryCut ident.HistoryCutID
	PlayerCard ident.PlayerChangeID
}

type Tombstone struct {
	Kind  string
	Scope string
	ID    string
}

type RewriteChatKey struct {
	MessageID  ident.MessageID
	SwipeIndex int
}

type GameSnapshot struct {
	Game          story.Game
	Dock          story.Dock
	Messages      []story.Message
	Chats         map[RewriteChatKey]story.RewriteChat
	Memories      []story.MemoryEntry
	Cards         []story.CardChange
	HistoryCuts   []story.HistoryCutRecord
	PlayerChanges []story.PlayerChange
}

type Snapshot struct {
	HasActive   bool
	ActiveID    ident.GameID
	Seqs        SnapshotSeqs
	HasSettings bool
	Settings    settings.Settings
	Worlds      []world.World
	Characters  []world.Character
	Personas    []world.Persona
	Presets     []preset.Preset
	Tombstones  []Tombstone
	ImageHashes []string
	Games       map[ident.GameID]GameSnapshot
	Images      map[string]world.Image
	Histories   map[ident.WorldKey]world.History
}

func (s *Store) DataVersion() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dataVer
}

func (s *Store) Snapshot() (Snapshot, uint64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snap := Snapshot{
		HasActive:   s.games.HasActive,
		ActiveID:    s.games.ActiveID,
		Seqs:        SnapshotSeqs(s.games.Seqs),
		HasSettings: s.hasSettings,
		ImageHashes: cloneSliceOrNil(s.imageOrder),
		Games:       make(map[ident.GameID]GameSnapshot, len(s.games.Games)),
		Images:      make(map[string]world.Image, len(s.images)),
	}
	if s.hasSettings {
		snap.Settings = cloneSettings(s.settings)
	}
	if len(s.worlds) > 0 {
		snap.Worlds = make([]world.World, 0, len(s.worlds))
		for _, w := range s.worlds {
			snap.Worlds = append(snap.Worlds, w.Clone())
		}
		sort.Slice(snap.Worlds, func(i, j int) bool { return snap.Worlds[i].Key < snap.Worlds[j].Key })
	}
	if len(s.chars) > 0 {
		snap.Characters = make([]world.Character, 0, len(s.chars))
		for _, ch := range s.chars {
			snap.Characters = append(snap.Characters, ch.Clone())
		}
		sort.Slice(snap.Characters, func(i, j int) bool {
			if snap.Characters[i].WorldKey != snap.Characters[j].WorldKey {
				return snap.Characters[i].WorldKey < snap.Characters[j].WorldKey
			}
			return snap.Characters[i].ID < snap.Characters[j].ID
		})
	}
	if len(s.personas) > 0 {
		snap.Personas = make([]world.Persona, 0, len(s.personas))
		for _, p := range s.personas {
			snap.Personas = append(snap.Personas, p.Clone())
		}
		sort.Slice(snap.Personas, func(i, j int) bool { return snap.Personas[i].Key < snap.Personas[j].Key })
	}
	if len(s.presets) > 0 {
		snap.Presets = make([]preset.Preset, 0, len(s.presets))
		for _, p := range s.presets {
			snap.Presets = append(snap.Presets, p.Clone())
		}
		sort.Slice(snap.Presets, func(i, j int) bool { return snap.Presets[i].ID < snap.Presets[j].ID })
	}
	if len(s.tombstones) > 0 {
		snap.Tombstones = make([]Tombstone, 0, len(s.tombstones))
		for tk := range s.tombstones {
			snap.Tombstones = append(snap.Tombstones, Tombstone{Kind: tk.kind, Scope: tk.scope, ID: tk.id})
		}
		sort.Slice(snap.Tombstones, func(i, j int) bool {
			if snap.Tombstones[i].Kind != snap.Tombstones[j].Kind {
				return snap.Tombstones[i].Kind < snap.Tombstones[j].Kind
			}
			if snap.Tombstones[i].Scope != snap.Tombstones[j].Scope {
				return snap.Tombstones[i].Scope < snap.Tombstones[j].Scope
			}
			return snap.Tombstones[i].ID < snap.Tombstones[j].ID
		})
	}
	for key, h := range s.histories {
		if snap.Histories == nil {
			snap.Histories = make(map[ident.WorldKey]world.History, len(s.histories))
		}
		snap.Histories[key] = h.Clone()
	}
	for hash, img := range s.images {
		snap.Images[hash] = cloneImage(img)
	}
	for id, g := range s.games.Games {
		snap.Games[id] = cloneGameSnapshot(g)
	}
	return snap, s.dataVer
}

func cloneGameSnapshot(g *gameRec) GameSnapshot {
	chats := make(map[RewriteChatKey]story.RewriteChat, len(g.Chats))
	for k, c := range g.Chats {
		chats[RewriteChatKey{MessageID: k.message, SwipeIndex: k.swipe}] = cloneRewriteChat(c)
	}
	var mems []story.MemoryEntry
	if len(g.Memories) > 0 {
		mems = make([]story.MemoryEntry, len(g.Memories))
		for i, m := range g.Memories {
			mems[i] = cloneMemoryEntry(m)
		}
	}
	var cards []story.CardChange
	if len(g.Cards) > 0 {
		cards = make([]story.CardChange, len(g.Cards))
		for i, c := range g.Cards {
			cards[i] = cloneCardChange(c)
		}
	}
	var cuts []story.HistoryCutRecord
	if len(g.HistoryCuts) > 0 {
		cuts = make([]story.HistoryCutRecord, len(g.HistoryCuts))
		for i, h := range g.HistoryCuts {
			cuts[i] = cloneHistoryCutRecord(h)
		}
	}
	var playerChanges []story.PlayerChange
	if len(g.PlayerChanges) > 0 {
		playerChanges = make([]story.PlayerChange, len(g.PlayerChanges))
		for i, p := range g.PlayerChanges {
			playerChanges[i] = clonePlayerChange(p)
		}
	}
	return GameSnapshot{
		Game:          cloneGame(g.Game),
		Dock:          cloneDock(g.Dock),
		Messages:      g.StoryCopy(),
		Chats:         chats,
		Memories:      mems,
		Cards:         cards,
		HistoryCuts:   cuts,
		PlayerChanges: playerChanges,
	}
}

func OpenFromSnapshot(cfg Config, snap Snapshot) (*Store, error) {
	shipped := cfg.Shipped
	if shipped == nil {
		var err error
		shipped, err = PrepareShipped(cfg.Options.Shipped)
		if err != nil {
			return nil, err
		}
	}
	clockFn := cfg.Options.Clock
	if clockFn == nil {
		clockFn = func() time.Time { return time.Now().UTC() }
	}
	s := &memStore{
		clock:           clockFn,
		onCommit:        cfg.Options.OnCommit,
		onStoryCommit:   cfg.Options.OnStoryCommit,
		maxBytes:        cfg.MaxBytes,
		shippedWorlds:   shipped.worlds,
		shippedChars:    shipped.chars,
		shippedPersonas: shipped.personas,
		shippedPresets:  shipped.presets,
		worlds:          map[ident.WorldKey]world.World{},
		chars:           map[charKey]world.Character{},
		personas:        map[ident.PersonaKey]world.Persona{},
		presets:         map[ident.PresetID]preset.Preset{},
		tombstones:      map[tombKey]bool{},
		images:          map[string]world.Image{},
		histories:       map[ident.WorldKey]world.History{},
	}
	s.games = newPlayEngine(s.now)

	if err := s.restoreImages(snap); err != nil {
		return nil, err
	}
	if err := s.restoreCatalog(snap); err != nil {
		return nil, err
	}
	if err := s.restoreSettings(cfg, snap, shipped.defaultSettings); err != nil {
		return nil, err
	}
	if err := s.restoreGames(snap); err != nil {
		return nil, err
	}
	if s.maxBytes > 0 && s.usedBytesLocked() > s.maxBytes {
		return nil, fmt.Errorf("%w: visitor storage limit reached", ports.ErrStorageLimit)
	}
	return &Store{memStore: s}, nil
}

func (s *memStore) restoreImages(snap Snapshot) error {
	for hash, img := range snap.Images {
		if hash == "" || img.Hash != hash {
			return bad("snapshot image hash mismatch %q vs %q", hash, img.Hash)
		}
		if err := img.Validate(); err != nil {
			return bad("snapshot image %q: %v", hash, err)
		}
		cp := cloneImage(img)
		s.images[hash] = cp
		s.imagesBytes += imageBytes(cp)
	}
	seenOrder := make(map[string]bool, len(snap.ImageHashes))
	for _, hash := range snap.ImageHashes {
		if _, ok := s.images[hash]; !ok {
			return bad("snapshot image_hashes references missing image %q", hash)
		}
		if seenOrder[hash] {
			return bad("snapshot duplicate image hash %q", hash)
		}
		seenOrder[hash] = true
		s.imageOrder = append(s.imageOrder, hash)
	}
	if len(s.imageOrder) != len(s.images) {
		return bad("snapshot image_hashes count %d does not match images count %d", len(s.imageOrder), len(s.images))
	}
	return nil
}

func (s *memStore) restoreCatalog(snap Snapshot) error {
	for _, t := range snap.Tombstones {
		tk := tombKey{kind: t.Kind, scope: t.Scope, id: t.ID}
		if s.tombstones[tk] {
			return bad("snapshot duplicate tombstone %+v", t)
		}
		switch t.Kind {
		case "world":
			if t.Scope != "" || t.ID == "" {
				return bad("snapshot invalid world tombstone %+v", t)
			}
			if _, shipped := s.shippedWorlds[ident.WorldKey(t.ID)]; !shipped {
				return bad("snapshot world tombstone %q is not shipped", t.ID)
			}
		case "character":
			if t.Scope == "" || t.ID == "" {
				return bad("snapshot invalid character tombstone %+v", t)
			}
			if _, shipped := s.shippedChars[ident.WorldKey(t.Scope)][ident.CharacterID(t.ID)]; !shipped {
				return bad("snapshot character tombstone %q/%q is not shipped", t.Scope, t.ID)
			}
		case "persona":
			if t.Scope != "" || t.ID == "" {
				return bad("snapshot invalid persona tombstone %+v", t)
			}
			if _, shipped := s.shippedPersonas[ident.PersonaKey(t.ID)]; !shipped {
				return bad("snapshot persona tombstone %q is not shipped", t.ID)
			}
		default:
			return bad("snapshot invalid tombstone kind %q", t.Kind)
		}
		s.tombstones[tk] = true
	}

	for _, w := range snap.Worlds {
		if w.Key == "" {
			return bad("snapshot world key is empty")
		}
		if _, dup := s.worlds[w.Key]; dup {
			return bad("snapshot duplicate world %q", w.Key)
		}
		if s.tombstones[tombKey{"world", "", string(w.Key)}] {
			return bad("snapshot world %q is tombstoned", w.Key)
		}
		cp := w.Clone()
		cp.Characters = nil
		s.worlds[cp.Key] = cp
		s.worldsBytes += cp.Bytes()
	}

	for _, ch := range snap.Characters {
		if ch.WorldKey == "" || ch.ID == "" {
			return bad("snapshot character needs a world key and an id")
		}
		ck := charKey{world: ch.WorldKey, id: ch.ID}
		if _, dup := s.chars[ck]; dup {
			return bad("snapshot duplicate character %q in world %q", ch.ID, ch.WorldKey)
		}
		if err := s.requireWorldLocked(ch.WorldKey); err != nil {
			return err
		}
		if s.tombstones[tombKey{"character", string(ch.WorldKey), string(ch.ID)}] {
			return bad("snapshot character %q in world %q is tombstoned", ch.ID, ch.WorldKey)
		}
		cp := ch.Clone()
		s.chars[ck] = cp
		s.charsBytes += charBytes(cp)
	}

	for _, p := range snap.Personas {
		if p.Key == "" {
			return bad("snapshot persona key is empty")
		}
		if _, dup := s.personas[p.Key]; dup {
			return bad("snapshot duplicate persona %q", p.Key)
		}
		if p.WorldKey != "" {
			if err := s.requireWorldLocked(p.WorldKey); err != nil {
				return err
			}
		}
		if s.tombstones[tombKey{"persona", "", string(p.Key)}] {
			return bad("snapshot persona %q is tombstoned", p.Key)
		}
		cp := p.Clone()
		s.personas[cp.Key] = cp
		s.personasBytes += personaBytes(cp)
	}

	for key, h := range snap.Histories {
		if err := s.requireWorldLocked(key); err != nil {
			return err
		}
		s.histories[key] = h.Clone()
	}
	s.historyBytes = historiesBytes(s.histories)

	for _, p := range snap.Presets {
		if p.ID == "" {
			return bad("snapshot preset id is empty")
		}
		if _, shipped := s.shippedPresets[p.ID]; shipped || p.IsDefault {
			return bad("snapshot custom preset %q conflicts with default preset", p.ID)
		}
		if _, dup := s.presets[p.ID]; dup {
			return bad("snapshot duplicate preset %q", p.ID)
		}
		if err := p.Validate(); err != nil {
			return bad("snapshot preset %q: %v", p.ID, err)
		}
		if err := s.ensurePresetNameAvailableLocked(p); err != nil {
			return err
		}
		cp := p.Clone()
		cp.IsDefault = false
		s.presets[cp.ID] = cp
		s.presetsBytes += presetBytes(cp)
	}
	return nil
}

func (s *memStore) restoreSettings(cfg Config, snap Snapshot, defaults settings.Settings) error {
	if !snap.HasSettings {
		if !snap.Settings.IsZero() {
			return bad("snapshot carries settings with has_settings false")
		}
		return nil
	}
	initial, _ := snap.Settings.WithInitialConnections(defaults)
	if err := initial.Check(); err != nil {
		return bad("snapshot settings: %v", err)
	}
	cp := normalizedSettings(initial)
	if cfg.ForceStopStoringPrompts {
		cp.StopStoringPrompts = true
	}
	if err := cp.CheckModeDefaults(s.presetLookup(nil)); err != nil {
		return err
	}
	s.settings = cp
	s.hasSettings = true
	s.settingsBytes = settingsBytes(cp)
	return nil
}

func (s *memStore) restoreGames(snap Snapshot) error {
	if snap.Seqs.Game < 0 || snap.Seqs.Msg < 0 || snap.Seqs.Req < 0 || snap.Seqs.Draft < 0 ||
		snap.Seqs.Mem < 0 || snap.Seqs.Card < 0 || snap.Seqs.HistoryCut < 0 || snap.Seqs.PlayerCard < 0 {
		return bad("snapshot seqs must be non-negative")
	}

	gameIDs := make([]ident.GameID, 0, len(snap.Games))
	for gid := range snap.Games {
		gameIDs = append(gameIDs, gid)
	}
	slices.Sort(gameIDs)

	seenNames := make(map[string]bool, len(gameIDs))
	seenMsg := map[ident.MessageID]bool{}
	seenReq := map[ident.RequestID]bool{}
	seenDraft := map[ident.DraftID]bool{}
	seenMem := map[ident.MemoryEntryID]bool{}
	seenCard := map[ident.CardChangeID]bool{}
	seenCut := map[ident.HistoryCutID]bool{}
	seenPlayer := map[ident.PlayerChangeID]bool{}

	var maxGame ident.GameID
	var maxMsg ident.MessageID
	var maxReq ident.RequestID
	var maxDraft ident.DraftID
	var maxMem ident.MemoryEntryID
	var maxCard ident.CardChangeID
	var maxCut ident.HistoryCutID
	var maxPlayer ident.PlayerChangeID

	for _, gid := range gameIDs {
		gs := snap.Games[gid]
		if gid <= 0 || gs.Game.ID != gid {
			return bad("snapshot game id mismatch key=%d game.id=%d", gid, gs.Game.ID)
		}
		if gid > maxGame {
			maxGame = gid
		}
		if strings.TrimSpace(gs.Game.Name) == "" || strings.TrimSpace(gs.Game.DisplayName) == "" {
			return bad("snapshot game %d needs non-empty name and display name", gid)
		}
		if seenNames[gs.Game.Name] {
			return bad("snapshot duplicate game name %q", gs.Game.Name)
		}
		seenNames[gs.Game.Name] = true
		if _, err := s.worldLocked(gs.Game.WorldKey); err != nil {
			return err
		}
		per, err := s.personaLocked(gs.Game.PersonaKey)
		if err != nil {
			return err
		}
		if !per.FitsWorld(gs.Game.WorldKey) {
			return fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, gs.Game.PersonaKey, gs.Game.WorldKey)
		}
		if err := gs.Game.Settings.Presets.Check(gs.Game.Settings.NarratorMode, s.presetLookup(nil)); err != nil {
			return err
		}
		var normErr error
		if gs.Game.Settings, normErr = gs.Game.Settings.NormalizeAndCheck(); normErr != nil {
			return bad("%s", normErr)
		}
		if len(gs.Messages) == 0 {
			return bad("snapshot game %d has no messages", gid)
		}

		swipeExists := map[chatKey]bool{}
		msgs := make([]story.Message, len(gs.Messages))
		var lastMsgID ident.MessageID
		for i, m := range gs.Messages {
			if m.ID <= 0 || m.ID <= lastMsgID {
				return bad("snapshot game %d message id %d is out of order", gid, m.ID)
			}
			if seenMsg[m.ID] {
				return bad("snapshot duplicate message id %d", m.ID)
			}
			seenMsg[m.ID] = true
			lastMsgID = m.ID
			if m.ID > maxMsg {
				maxMsg = m.ID
			}
			if m.GameID != gid {
				return bad("snapshot message %d has game_id %d, want %d", m.ID, m.GameID, gid)
			}
			if !story.ValidMessageKind(m.Kind) {
				return bad("snapshot message %d has invalid kind %q", m.ID, m.Kind)
			}
			if len(m.Swipes) == 0 || m.ActiveSwipeIndex < 0 || m.ActiveSwipeIndex >= len(m.Swipes) {
				return bad("snapshot message %d has invalid swipes or active_swipe_index", m.ID)
			}
			for j, sw := range m.Swipes {
				if sw.Index != j {
					return bad("snapshot message %d swipe %d has index %d", m.ID, j, sw.Index)
				}
				swipeExists[chatKey{message: m.ID, swipe: j}] = true
			}
			msgs[i] = cloneMessage(m)
		}

		chats := make(map[chatKey]story.RewriteChat, len(gs.Chats))
		for k, c := range gs.Chats {
			ck := chatKey{message: k.MessageID, swipe: k.SwipeIndex}
			if !swipeExists[ck] {
				return bad("snapshot game %d rewrite chat (%d, %d) references missing swipe", gid, k.MessageID, k.SwipeIndex)
			}
			if c.MessageID != k.MessageID {
				return bad("snapshot game %d rewrite chat message_id %d != %d", gid, c.MessageID, k.MessageID)
			}
			for _, req := range c.Requests {
				if req.ID <= 0 || seenReq[req.ID] {
					return bad("snapshot game %d invalid or duplicate request id %d", gid, req.ID)
				}
				seenReq[req.ID] = true
				if req.ID > maxReq {
					maxReq = req.ID
				}
				if len(req.Drafts) == 0 {
					if req.ShownDraft != -1 {
						return bad("snapshot request %d has empty drafts with shown_draft %d", req.ID, req.ShownDraft)
					}
				} else if req.ShownDraft < 0 || req.ShownDraft >= len(req.Drafts) {
					return bad("snapshot request %d has out-of-range shown_draft %d", req.ID, req.ShownDraft)
				}
				for _, d := range req.Drafts {
					if d.ID <= 0 || seenDraft[d.ID] {
						return bad("snapshot game %d invalid or duplicate draft id %d", gid, d.ID)
					}
					seenDraft[d.ID] = true
					if d.ID > maxDraft {
						maxDraft = d.ID
					}
				}
			}
			chats[ck] = cloneRewriteChat(c)
		}

		var mems []story.MemoryEntry
		if len(gs.Memories) > 0 {
			mems = make([]story.MemoryEntry, len(gs.Memories))
			for i, me := range gs.Memories {
				if me.ID <= 0 || seenMem[me.ID] {
					return bad("snapshot game %d invalid or duplicate memory entry id %d", gid, me.ID)
				}
				if !swipeExists[chatKey{message: me.OwningMessageID, swipe: me.OwningSwipeIndex}] {
					return bad("snapshot memory entry %d references missing swipe (%d, %d)", me.ID, me.OwningMessageID, me.OwningSwipeIndex)
				}
				seenMem[me.ID] = true
				if me.ID > maxMem {
					maxMem = me.ID
				}
				mems[i] = cloneMemoryEntry(me)
			}
		}

		var cards []story.CardChange
		if len(gs.Cards) > 0 {
			cards = make([]story.CardChange, len(gs.Cards))
			for i, cc := range gs.Cards {
				if cc.ID <= 0 || seenCard[cc.ID] {
					return bad("snapshot game %d invalid or duplicate card change id %d", gid, cc.ID)
				}
				if cc.GameID != gid || cc.OwningMessageID == nil || cc.OwningSwipeIndex == nil {
					return bad("snapshot card change %d has invalid ownership", cc.ID)
				}
				if !swipeExists[chatKey{message: *cc.OwningMessageID, swipe: *cc.OwningSwipeIndex}] {
					return bad("snapshot card change %d references missing swipe (%d, %d)", cc.ID, *cc.OwningMessageID, *cc.OwningSwipeIndex)
				}
				if err := cc.Validate(); err != nil {
					return bad("snapshot card change %d: %v", cc.ID, err)
				}
				seenCard[cc.ID] = true
				if cc.ID > maxCard {
					maxCard = cc.ID
				}
				cards[i] = cloneCardChange(cc)
			}
		}

		var cuts []story.HistoryCutRecord
		if len(gs.HistoryCuts) > 0 {
			cuts = make([]story.HistoryCutRecord, len(gs.HistoryCuts))
			for i, hc := range gs.HistoryCuts {
				if hc.ID <= 0 || seenCut[hc.ID] {
					return bad("snapshot game %d invalid or duplicate history cut id %d", gid, hc.ID)
				}
				if hc.GameID != gid || !swipeExists[chatKey{message: hc.OwningMessageID, swipe: hc.OwningSwipeIndex}] {
					return bad("snapshot history cut %d has invalid ownership", hc.ID)
				}
				if err := hc.Validate(); err != nil {
					return bad("snapshot history cut %d: %v", hc.ID, err)
				}
				seenCut[hc.ID] = true
				if hc.ID > maxCut {
					maxCut = hc.ID
				}
				cuts[i] = cloneHistoryCutRecord(hc)
			}
		}

		type playerSlotKey struct {
			targetKind  story.CardTargetKind
			targetID    ident.CharacterID
			field       story.CardField
			partnerKind story.CardTargetKind
			partnerID   ident.CharacterID
		}
		var playerChanges []story.PlayerChange
		if len(gs.PlayerChanges) > 0 {
			playerChanges = make([]story.PlayerChange, len(gs.PlayerChanges))
			seenSlots := make(map[playerSlotKey]bool, len(gs.PlayerChanges))
			for i, pc := range gs.PlayerChanges {
				if pc.ID <= 0 || seenPlayer[pc.ID] {
					return bad("snapshot game %d invalid or duplicate player change id %d", gid, pc.ID)
				}
				if pc.GameID != gid {
					return bad("snapshot player change %d has game_id %d, want %d", pc.ID, pc.GameID, gid)
				}
				if err := pc.Validate(); err != nil {
					return bad("snapshot player change %d: %v", pc.ID, err)
				}
				sk := playerSlotKey{pc.TargetKind, pc.TargetID, pc.Field, pc.PartnerKind, pc.PartnerID}
				if seenSlots[sk] {
					return bad("snapshot game %d duplicate player change slot %+v", gid, sk)
				}
				seenSlots[sk] = true
				seenPlayer[pc.ID] = true
				if pc.ID > maxPlayer {
					maxPlayer = pc.ID
				}
				playerChanges[i] = clonePlayerChange(pc)
			}
		}

		g := cloneGame(gs.Game)
		g.DisplayName = strings.TrimSpace(g.DisplayName)
		rec := &gameRec{
			Game:          g,
			Dock:          cloneDock(gs.Dock),
			Messages:      msgs,
			Chats:         chats,
			Memories:      mems,
			Cards:         cards,
			HistoryCuts:   cuts,
			PlayerChanges: playerChanges,
		}
		rec.bytes = gameRecBytes(rec)
		s.games.Games[gid] = rec
		s.gamesBytes += rec.bytes
	}

	if snap.HasActive {
		if _, ok := s.games.Games[snap.ActiveID]; !ok {
			return bad("snapshot active_id %d does not exist in games", snap.ActiveID)
		}
		s.games.HasActive = true
		s.games.ActiveID = snap.ActiveID
	} else if snap.ActiveID != 0 {
		return bad("snapshot active_id %d must be zero when has_active is false", snap.ActiveID)
	}

	if snap.Seqs.Game < maxGame || snap.Seqs.Msg < maxMsg || snap.Seqs.Req < maxReq ||
		snap.Seqs.Draft < maxDraft || snap.Seqs.Mem < maxMem || snap.Seqs.Card < maxCard ||
		snap.Seqs.HistoryCut < maxCut || snap.Seqs.PlayerCard < maxPlayer {
		return bad("snapshot seqs are below existing record IDs")
	}
	s.games.Seqs = idSeqs(snap.Seqs)
	return nil
}
