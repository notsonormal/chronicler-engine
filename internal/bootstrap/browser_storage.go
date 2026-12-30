package bootstrap

import (
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type visitorSaveSession struct {
	store    *memstore.Store
	ledger   *revision.Ledger
	baseGen  uint64
	restored bool

	mu        sync.Mutex
	bootVer   uint64
	hasCached bool
	cachedVer uint64
	cached    visitors.SaveSnapshot
	imgCache  map[string][]byte
}

func (v *visitorSaveSession) setBootVersion(ver uint64) {
	v.mu.Lock()
	v.bootVer = ver
	v.mu.Unlock()
}

func (v *visitorSaveSession) Revision() uint32 {
	return v.ledger.Revision()
}

func (v *visitorSaveSession) DataVersion() uint64 {
	return v.store.DataVersion()
}

func (v *visitorSaveSession) ServerID() string {
	srv, _ := v.ledger.StoryVersion()
	return srv
}

func (v *visitorSaveSession) SaveSnapshot() (visitors.SaveSnapshot, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	verNow := v.store.DataVersion()
	if v.hasCached && v.cachedVer == verNow {
		out := v.cached
		out.Revision = v.ledger.Revision()
		return out, nil
	}

	snap, ver := v.store.Snapshot()
	srv, _ := v.ledger.StoryVersion()
	rev := v.ledger.Revision()

	var gen uint64
	var fresh bool
	if !v.restored && ver <= v.bootVer {
		fresh = true
		gen = 0
	} else {
		fresh = false
		var delta uint64
		if ver > v.bootVer {
			delta = ver - v.bootVer
		}
		gen = v.baseGen + delta
	}

	stateEnc, err := datafiles.EncodeBrowserStorageState(toDatafilesState(snap))
	if err != nil {
		return visitors.SaveSnapshot{}, err
	}

	games := make(map[ident.GameID]visitors.SaveBlob, len(snap.Games))
	for gid, gs := range snap.Games {
		gEnc, err := datafiles.EncodeBrowserStorageGame(toDatafilesGame(gs))
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		games[gid] = visitors.SaveBlob{Data: gEnc.Data, Hash: gEnc.Hash}
	}

	images := make(map[string][]byte, len(snap.Images))
	for hash, img := range snap.Images {
		if raw, ok := v.imgCache[hash]; ok {
			images[hash] = raw
			continue
		}
		raw, err := datafiles.EncodeBrowserStorageImage(img)
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		images[hash] = raw
	}

	v.imgCache = images
	v.cachedVer = ver
	v.hasCached = true
	v.cached = visitors.SaveSnapshot{
		ServerID:    srv,
		Revision:    rev,
		Generation:  gen,
		Fresh:       fresh,
		State:       stateEnc.Data,
		StateHash:   stateEnc.Hash,
		Games:       games,
		ImageHashes: snap.ImageHashes,
		Images:      images,
	}
	return v.cached, nil
}

func toDatafilesState(snap memstore.Snapshot) datafiles.BrowserStorageState {
	tombs := make([]datafiles.BrowserStorageTombstone, len(snap.Tombstones))
	for i, t := range snap.Tombstones {
		tombs[i] = datafiles.BrowserStorageTombstone{Kind: t.Kind, Scope: t.Scope, ID: t.ID}
	}
	return datafiles.BrowserStorageState{
		HasActive: snap.HasActive,
		ActiveID:  snap.ActiveID,
		Seqs: datafiles.BrowserStorageSeqs{
			Game:       snap.Seqs.Game,
			Msg:        snap.Seqs.Msg,
			Req:        snap.Seqs.Req,
			Draft:      snap.Seqs.Draft,
			Mem:        snap.Seqs.Mem,
			Card:       snap.Seqs.Card,
			HistoryCut: snap.Seqs.HistoryCut,
			PlayerCard: snap.Seqs.PlayerCard,
		},
		HasSettings: snap.HasSettings,
		Settings:    snap.Settings,
		Worlds:      snap.Worlds,
		Characters:  snap.Characters,
		Personas:    snap.Personas,
		Presets:     snap.Presets,
		Tombstones:  tombs,
		ImageHashes: snap.ImageHashes,
	}
}

func toDatafilesGame(gs memstore.GameSnapshot) datafiles.BrowserStorageGame {
	chats := make(map[datafiles.BrowserStorageChatKey]story.RewriteChat, len(gs.Chats))
	for k, c := range gs.Chats {
		chats[datafiles.BrowserStorageChatKey{MessageID: k.MessageID, SwipeIndex: k.SwipeIndex}] = c
	}
	return datafiles.BrowserStorageGame{
		Game:          gs.Game,
		Dock:          gs.Dock,
		Messages:      gs.Messages,
		Chats:         chats,
		Memories:      gs.Memories,
		Cards:         gs.Cards,
		HistoryCuts:   gs.HistoryCuts,
		PlayerChanges: gs.PlayerChanges,
	}
}

func decodeBrowserStorageSnapshot(
	stateRaw []byte,
	gameRaws map[ident.GameID][]byte,
	imageRaws map[string][]byte,
	requireSettings bool,
) (memstore.Snapshot, error) {
	state, err := datafiles.DecodeBrowserStorageState(stateRaw)
	if err != nil {
		return memstore.Snapshot{}, err
	}
	if requireSettings && !state.HasSettings {
		return memstore.Snapshot{}, fmt.Errorf("%w: browser storage is missing settings", errtext.ErrInvalidInput)
	}

	expectedImages := make(map[string]bool, len(state.ImageHashes))
	for _, hash := range state.ImageHashes {
		expectedImages[hash] = true
	}
	if len(imageRaws) != len(expectedImages) {
		return memstore.Snapshot{}, fmt.Errorf("%w: browser storage image count %d does not match state image_hashes count %d",
			errtext.ErrInvalidInput, len(imageRaws), len(expectedImages))
	}
	images := make(map[string]world.Image, len(imageRaws))
	for hash, raw := range imageRaws {
		if !expectedImages[hash] {
			return memstore.Snapshot{}, fmt.Errorf("%w: unexpected image %q not listed in state", errtext.ErrInvalidInput, hash)
		}
		img, err := datafiles.DecodeBrowserStorageImage(hash, raw)
		if err != nil {
			return memstore.Snapshot{}, err
		}
		images[hash] = img
	}

	games := make(map[ident.GameID]memstore.GameSnapshot, len(gameRaws))
	for gid, raw := range gameRaws {
		g, err := datafiles.DecodeBrowserStorageGame(raw)
		if err != nil {
			return memstore.Snapshot{}, err
		}
		if g.Game.ID != gid {
			return memstore.Snapshot{}, fmt.Errorf("%w: game part %d holds game id %d", errtext.ErrInvalidInput, gid, g.Game.ID)
		}
		chats := make(map[memstore.RewriteChatKey]story.RewriteChat, len(g.Chats))
		for k, c := range g.Chats {
			chats[memstore.RewriteChatKey{MessageID: k.MessageID, SwipeIndex: k.SwipeIndex}] = c
		}
		games[gid] = memstore.GameSnapshot{
			Game:          g.Game,
			Dock:          g.Dock,
			Messages:      g.Messages,
			Chats:         chats,
			Memories:      g.Memories,
			Cards:         g.Cards,
			HistoryCuts:   g.HistoryCuts,
			PlayerChanges: g.PlayerChanges,
		}
	}

	tombs := make([]memstore.Tombstone, len(state.Tombstones))
	for i, t := range state.Tombstones {
		tombs[i] = memstore.Tombstone{Kind: t.Kind, Scope: t.Scope, ID: t.ID}
	}

	return memstore.Snapshot{
		HasActive: state.HasActive,
		ActiveID:  state.ActiveID,
		Seqs: memstore.SnapshotSeqs{
			Game:       state.Seqs.Game,
			Msg:        state.Seqs.Msg,
			Req:        state.Seqs.Req,
			Draft:      state.Seqs.Draft,
			Mem:        state.Seqs.Mem,
			Card:       state.Seqs.Card,
			HistoryCut: state.Seqs.HistoryCut,
			PlayerCard: state.Seqs.PlayerCard,
		},
		HasSettings: state.HasSettings,
		Settings:    state.Settings,
		Worlds:      state.Worlds,
		Characters:  state.Characters,
		Personas:    state.Personas,
		Presets:     state.Presets,
		Tombstones:  tombs,
		ImageHashes: state.ImageHashes,
		Games:       games,
		Images:      images,
	}, nil
}
