package bootstrap

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/http/visitors"
	"github.com/notsonormal/chronicler-engine/internal/adapters/sealer"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/revision"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type cachedBrowserBlob struct {
	plainHash string
	blob      visitors.SaveBlob
}

type visitorSaveSession struct {
	store    *memstore.Store
	ledger   *revision.Ledger
	baseGen  uint64
	restored bool
	sealer   *sealer.Sealer

	mu         sync.Mutex
	bootVer    uint64
	hasCached  bool
	cachedVer  uint64
	cached     visitors.SaveSnapshot
	stateCache cachedBrowserBlob
	gameCache  map[ident.GameID]cachedBrowserBlob
	imgCache   map[string]visitors.SaveBlob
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
	stateBlob, err := v.sealEncoded(stateEnc, v.stateCache)
	if err != nil {
		return visitors.SaveSnapshot{}, err
	}

	games := make(map[ident.GameID]visitors.SaveBlob, len(snap.Games))
	nextGameCache := make(map[ident.GameID]cachedBrowserBlob, len(snap.Games))
	for gid, gs := range snap.Games {
		gEnc, err := datafiles.EncodeBrowserStorageGame(toDatafilesGame(gs))
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		cached, err := v.sealEncoded(gEnc, v.gameCache[gid])
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		games[gid] = cached.blob
		nextGameCache[gid] = cached
	}

	images := make(map[string]visitors.SaveBlob, len(snap.Images))
	for hash, img := range snap.Images {
		if blob, ok := v.imgCache[hash]; ok && len(blob.Data) > 0 {
			images[hash] = blob
			continue
		}
		raw, err := datafiles.EncodeBrowserStorageImage(img)
		if err != nil {
			return visitors.SaveSnapshot{}, err
		}
		if v.sealer != nil {
			raw, err = v.sealer.Seal(raw)
			if err != nil {
				return visitors.SaveSnapshot{}, err
			}
		}
		sum := sha256.Sum256(raw)
		images[hash] = visitors.SaveBlob{Data: raw, Hash: hex.EncodeToString(sum[:])}
	}

	v.stateCache = stateBlob
	v.gameCache = nextGameCache
	v.imgCache = images
	v.cachedVer = ver
	v.hasCached = true
	v.cached = visitors.SaveSnapshot{
		ServerID:    srv,
		Revision:    rev,
		Generation:  gen,
		Fresh:       fresh,
		State:       stateBlob.blob.Data,
		StateHash:   stateBlob.blob.Hash,
		Games:       games,
		ImageHashes: snap.ImageHashes,
		Images:      images,
	}
	return v.cached, nil
}

func (v *visitorSaveSession) sealEncoded(enc datafiles.EncodedBrowserStorage, prev cachedBrowserBlob) (cachedBrowserBlob, error) {
	if prev.plainHash == enc.Hash && len(prev.blob.Data) > 0 {
		return prev, nil
	}
	if v.sealer == nil {
		return cachedBrowserBlob{
			plainHash: enc.Hash,
			blob:      visitors.SaveBlob{Data: enc.Data, Hash: enc.Hash},
		}, nil
	}
	sealed, err := v.sealer.Seal(enc.Data)
	if err != nil {
		return cachedBrowserBlob{}, err
	}
	sum := sha256.Sum256(sealed)
	return cachedBrowserBlob{
		plainHash: enc.Hash,
		blob:      visitors.SaveBlob{Data: sealed, Hash: hex.EncodeToString(sum[:])},
	}, nil
}

func toDatafilesState(snap memstore.Snapshot) datafiles.BrowserStorageState {
	tombs := make([]datafiles.BrowserStorageTombstone, len(snap.Tombstones))
	for i, t := range snap.Tombstones {
		tombs[i] = datafiles.BrowserStorageTombstone{Kind: t.Kind, Scope: t.Scope, ID: t.ID}
	}
	return datafiles.BrowserStorageState{
		HasInitial:    snap.HasInitial,
		InitialGameID: snap.InitialGameID,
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
		Histories:   snap.Histories,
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

func unsealBrowserStoragePart(raw []byte, slr *sealer.Sealer) ([]byte, error) {
	if !sealer.IsSealed(raw) {
		return raw, nil
	}
	if slr == nil {
		return nil, fmt.Errorf("%w: browser storage is encrypted, but no encryption key is configured", errtext.ErrInvalidInput)
	}
	plain, err := slr.Open(raw)
	if err != nil {
		return nil, fmt.Errorf("%w: browser storage could not be decrypted with the configured encryption key", errtext.ErrInvalidInput)
	}
	return plain, nil
}

func decodeBrowserStorageSnapshot(
	stateRaw []byte,
	gameRaws map[ident.GameID][]byte,
	imageRaws map[string][]byte,
	requireSettings bool,
	slr *sealer.Sealer,
	maxBytes int64,
) (memstore.Snapshot, error) {
	plainState, err := unsealBrowserStoragePart(stateRaw, slr)
	if err != nil {
		return memstore.Snapshot{}, err
	}
	state, err := datafiles.DecodeBrowserStorageState(plainState, maxBytes)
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
		plainImg, err := unsealBrowserStoragePart(raw, slr)
		if err != nil {
			return memstore.Snapshot{}, err
		}
		img, err := datafiles.DecodeBrowserStorageImage(hash, plainImg)
		if err != nil {
			return memstore.Snapshot{}, err
		}
		images[hash] = img
	}

	games := make(map[ident.GameID]memstore.GameSnapshot, len(gameRaws))
	for gid, raw := range gameRaws {
		plainGame, err := unsealBrowserStoragePart(raw, slr)
		if err != nil {
			return memstore.Snapshot{}, err
		}
		g, err := datafiles.DecodeBrowserStorageGame(plainGame)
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
		HasInitial:    state.HasInitial,
		InitialGameID: state.InitialGameID,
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
		Histories:   state.Histories,
		Games:       games,
		Images:      images,
	}, nil
}
