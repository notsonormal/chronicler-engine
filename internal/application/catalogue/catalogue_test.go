package catalogue_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

func openTestStore(t *testing.T, shipped ports.Shipped) ports.Store {
	t.Helper()
	s, err := memstore.Open(ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func baseShipped() ports.Shipped {
	return ports.Shipped{
		Worlds: []world.World{
			{
				WorldMeta: world.WorldMeta{
					Key:               "keep",
					Name:              "Alpha Keep",
					Description:       "A cold stone keep.",
					NarratorMode:      world.ModeNovel,
					Perspective:       world.PerspectiveThird,
					Tense:             world.TensePast,
					DefaultScenarioID: "gate",
					Scenarios:         []world.Scenario{{ID: "gate", Name: "Gate", StartingRoomID: "gate"}},
					Map: world.Map{
						ID:   "keep",
						Name: "Keep",
						Regions: []world.Region{{
							ID:    "outer",
							Name:  "Outer",
							Rooms: []world.Room{{ID: "gate", Name: "Gate"}},
						}},
					},
				},
				Triggers:   []world.Trigger{{Key: "t1", Narration: &world.TriggerNarration{Name: "Bell", Direction: "Ring"}}},
				Lorebook:   world.Lorebook{Entries: []world.LoreEntry{{Key: "l1", Name: "Bell Lore", Text: "Old bronze."}}},
				Objectives: []world.Objective{{Key: "o1", Direction: "Enter the keep"}},
			},
			{
				WorldMeta: world.WorldMeta{
					Key:          "harbor",
					Name:         "Mist Harbor",
					NarratorMode: world.ModeInteractiveFiction,
					Perspective:  world.PerspectiveSecond,
					Tense:        world.TensePresent,
				},
			},
		},
		Characters: []world.Character{
			{
				WorldKey: "keep",
				ID:       "aria",
				CardSheet: world.CardSheet{
					Name:          "Aria",
					Description:   "Warden.",
					Relationships: []world.Relationship{{With: "bram", Static: "Partner"}},
				},
			},
			{
				WorldKey:  "keep",
				ID:        "bram",
				CardSheet: world.CardSheet{Name: "Bram"},
			},
		},
		Personas: []world.Persona{
			{Key: "knight", WorldKey: "keep", CardSheet: world.CardSheet{Name: "Knight"}},
			{Key: "drifter", CardSheet: world.CardSheet{Name: "Drifter"}},
		},
	}
}

func TestChooseCopyKeyRulesAndTruncation(t *testing.T) {
	t.Parallel()
	taken := map[string]bool{"aria": true, "aria_2": true}
	key, err := catalogue.ChooseCopyKey("aria", catalogue.KeepBaseIfFree, func(k string) (bool, error) {
		return taken[k], nil
	})
	if err != nil || key != "aria_3" {
		t.Fatalf("KeepBaseIfFree = (%q, %v), want aria_3", key, err)
	}
	key, err = catalogue.ChooseCopyKey("hero", catalogue.AlwaysSuffix, func(string) (bool, error) {
		return false, nil
	})
	if err != nil || key != "hero_2" {
		t.Fatalf("AlwaysSuffix = (%q, %v), want hero_2", key, err)
	}
	longBase := strings.Repeat("a", world.MaxCardKeyLen-2) + "__"
	key, err = catalogue.ChooseCopyKey(longBase, catalogue.AlwaysSuffix, func(string) (bool, error) {
		return false, nil
	})
	if err != nil || len(key) > world.MaxCardKeyLen || strings.Contains(key, "__2") || !strings.HasSuffix(key, "_2") {
		t.Fatalf("truncated key = %q (len=%d, err=%v)", key, len(key), err)
	}
	if got := catalogue.PersonaPlaceLabel("Alpha Keep"); got != "World Persona of Alpha Keep" {
		t.Fatalf("PersonaPlaceLabel = %q", got)
	}
	if got := catalogue.PersonaPlaceLabel(""); got != "Free Persona (no World)" {
		t.Fatalf("PersonaPlaceLabel empty = %q", got)
	}
}

func TestWorldsCatalogueCreateUpdateDeleteAndPreserveSections(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, baseShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))

	err := worlds.Create(ctx, world.WorldMeta{Key: "keep", Name: "Dup"})
	if !errors.Is(err, errtext.ErrDuplicateName) || !strings.Contains(err.Error(), "keep") || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate Create err = %v", err)
	}

	meta := world.WorldMeta{
		Key:              "keep",
		Name:             "Alpha Keep Updated",
		Description:      "New desc",
		DefaultRoomImage: "/r.png",
		Scenarios:        []world.Scenario{{ID: "gate", Name: "Gate", StartingRoomID: "gate"}},
		NarratorMode:     world.ModeNovel,
		Perspective:      world.PerspectiveThird,
		Tense:            world.TensePast,
	}
	if err := worlds.Update(ctx, "keep", meta); err != nil {
		t.Fatal(err)
	}
	got, err := worlds.Get(ctx, "keep")
	if err != nil {
		t.Fatal(err)
	}
	if got.DefaultScenarioID != "gate" || len(got.Triggers) != 1 || len(got.Lorebook.Entries) != 1 || len(got.Objectives) != 1 {
		t.Fatalf("update did not preserve sections: %+v", got)
	}

	meta.Scenarios = []world.Scenario{{ID: "other", Name: "Other"}}
	if err := worlds.Update(ctx, "keep", meta); err != nil {
		t.Fatal(err)
	}
	if got, _ = worlds.Get(ctx, "keep"); got.DefaultScenarioID != "" {
		t.Fatalf("expected DefaultScenarioID cleared, got %q", got.DefaultScenarioID)
	}

	if err := worlds.Delete(ctx, "nonexistent"); err != nil {
		t.Fatalf("delete missing err = %v", err)
	}

	_, err = store.CreateGame(ctx, story.NewGame{WorldKey: "keep", PersonaKey: "knight", Name: "g1", DisplayName: "G1"})
	if err != nil {
		t.Fatal(err)
	}
	if err := worlds.Delete(ctx, "keep"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Cannot delete world with 1 game") || strings.Contains(err.Error(), "1 games") {
		t.Fatalf("delete 1 game err = %v", err)
	}
	_, err = store.CreateGame(ctx, story.NewGame{WorldKey: "keep", PersonaKey: "knight", Name: "g2", DisplayName: "G2"})
	if err != nil {
		t.Fatal(err)
	}
	if err := worlds.Delete(ctx, "keep"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Cannot delete world with 2 games") {
		t.Fatalf("delete 2 games err = %v", err)
	}

	if err := worlds.Delete(ctx, "harbor"); err != nil {
		t.Fatal(err)
	}
	if err := worlds.Create(ctx, world.WorldMeta{Key: "harbor", Name: "Reborn"}); !errors.Is(err, errtext.ErrKeyReserved) {
		t.Fatalf("recreate tombstoned world err = %v", err)
	}
}

func TestCharactersPersonasTriggersAndImagesCatalogues(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sh := baseShipped()
	sh.Characters = append(sh.Characters, world.Character{
		WorldKey:  "harbor",
		ID:        "aria",
		CardSheet: world.CardSheet{Name: "Harbor Aria"},
	})
	store := openTestStore(t, sh)
	chars := catalogue.NewCharacters(catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)))
	personas := catalogue.NewPersonas(catalogue.NewWorlds(store, storetest.NewClock(storetest.Now)))
	images := catalogue.NewImages(store)

	if err := chars.Delete(ctx, "harbor", "aria"); err != nil {
		t.Fatal(err)
	}
	ariaCard, err := store.Character(ctx, "keep", "aria")
	if err != nil {
		t.Fatal(err)
	}
	ariaCard.Relationships = append(ariaCard.Relationships, world.Relationship{WithPersona: true, Static: "Trusts the knight."})
	editedAria, err := chars.Update(ctx, "keep", "aria", ariaCard, catalogue.PortraitUploads{})
	if err != nil {
		t.Fatalf("chars.Update with WithPersona: %v", err)
	}
	if len(editedAria.Relationships) != 2 || !editedAria.Relationships[1].WithPersona || editedAria.Relationships[1].Static != "Trusts the knight." {
		t.Fatalf("editedAria.Relationships = %+v", editedAria.Relationships)
	}
	copied, err := chars.Copy(ctx, "keep", "aria", "harbor")
	if err != nil {
		t.Fatalf("chars.Copy: %v", err)
	}
	if copied.ID != "aria_2" || copied.WorldKey != "harbor" {
		t.Fatalf("copied char = (%q, %q), want (aria_2, harbor)", copied.WorldKey, copied.ID)
	}
	if !reflect.DeepEqual(copied.Relationships, editedAria.Relationships) {
		t.Fatalf("copied.Relationships = %+v, want %+v", copied.Relationships, editedAria.Relationships)
	}

	impact, err := chars.DeleteImpact(ctx, "keep", "bram")
	if err != nil {
		t.Fatal(err)
	}
	if len(impact.RelationshipOwners) != 1 || impact.RelationshipOwners[0] != "Aria" {
		t.Fatalf("impact = %+v", impact)
	}

	if _, err := personas.Create(ctx, "", world.Persona{Key: "knight_2", CardSheet: world.CardSheet{Name: "Knight Two"}}, catalogue.PortraitUploads{}); err != nil {
		t.Fatal(err)
	}
	pCopy, err := personas.Copy(ctx, "keep", "knight", "")
	if err != nil {
		t.Fatal(err)
	}
	if pCopy.Key != "knight_3" || pCopy.WorldKey != "" {
		t.Fatalf("copied persona = (%q, %q), want (knight_3, \"\")", pCopy.WorldKey, pCopy.Key)
	}

	if _, err := store.CreateGame(ctx, story.NewGame{WorldKey: "keep", PersonaKey: "drifter", Name: "g-drifter", DisplayName: "Drifter Quest"}); err != nil {
		t.Fatal(err)
	}
	if err := personas.Delete(ctx, "", "drifter"); !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Drifter Quest") {
		t.Fatalf("personas.Delete in use err = %v", err)
	}

	payload := []byte("png-bytes")
	sum := sha256.Sum256(payload)
	hash := hex.EncodeToString(sum[:])
	if err := store.PutImage(ctx, world.Image{Hash: hash, MIMEType: world.ImagePNG, Data: payload}); err != nil {
		t.Fatal(err)
	}
	img, err := images.Get(ctx, hash)
	if err != nil || string(img.Data) != string(payload) {
		t.Fatalf("images.Get = (%+v, %v)", img, err)
	}
	if got := catalogue.PathFor(hash); got != "/images/"+hash {
		t.Fatalf("PathFor = %q", got)
	}

	failing := failingIDsStore{Store: store, err: errors.New("games unreadable")}
	if _, err := catalogue.NewWorlds(failing, storetest.NewClock(storetest.Now)).GamesPerWorld(ctx); err == nil || !strings.Contains(err.Error(), "games unreadable") {
		t.Fatalf("expected GamesPerWorld error, got %v", err)
	}
}

type failingIDsStore struct {
	ports.Store
	err error
}

func (f failingIDsStore) ListAllGameIDs(context.Context) ([]ident.GameID, error) {
	return nil, f.err
}

func TestWorldCreateAndUpdateErrorsUseDomainSentinels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, baseShipped())
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))

	if err := worlds.Create(ctx, world.WorldMeta{Key: ""}); !errors.Is(err, errtext.ErrInvalidInput) {
		t.Fatalf("empty key err = %v", err)
	}
	for _, badKey := range []ident.WorldKey{
		"bad/key", "bad?key", "bad#key", "bad%key", "bad key", "BadKey", "1abc", "bad-key",
		ident.WorldKey(strings.Repeat("a", world.MaxCardKeyLen+1)),
	} {
		if err := worlds.Create(ctx, world.WorldMeta{Key: badKey, Name: "Bad"}); !errors.Is(err, errtext.ErrInvalidInput) {
			t.Fatalf("unsafe key %q err = %v, want ErrInvalidInput", badKey, err)
		}
	}
	if err := worlds.Update(ctx, "missing", world.WorldMeta{Name: "X"}); !errors.Is(err, errtext.ErrNotFound) || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("update missing err = %v", err)
	}
	if _, err := worlds.Get(ctx, "missing"); !errors.Is(err, errtext.ErrNotFound) || !strings.Contains(err.Error(), "missing") {
		t.Fatalf("get missing err = %v", err)
	}
	details, err := worlds.ListDetails(ctx)
	if err != nil || len(details) != 2 {
		t.Fatalf("ListDetails = (%d, %v)", len(details), err)
	}
	if err := worlds.Create(ctx, world.WorldMeta{Key: "valid_key_1", Name: "Valid"}); err != nil {
		t.Fatalf("valid key Create err = %v", err)
	}
	if string(details[0].World.Key) == "" {
		t.Fatal("missing world key in details")
	}
}

type faultPortraitStore struct {
	ports.Store
	putCalls        int
	failPutOnCall   int
	failWorldErr    error
	failSavePersErr error
	putErr          error
}

func (f *faultPortraitStore) PutImage(ctx context.Context, img world.Image) error {
	f.putCalls++
	if f.failPutOnCall > 0 && f.putCalls == f.failPutOnCall {
		return f.putErr
	}
	return f.Store.PutImage(ctx, img)
}

func (f *faultPortraitStore) UpdateWorld(ctx context.Context, key ident.WorldKey, edit func(*world.Contents, *world.History) error) error {
	if f.failWorldErr != nil {
		return f.failWorldErr
	}
	return f.Store.UpdateWorld(ctx, key, edit)
}

func (f *faultPortraitStore) SavePersona(ctx context.Context, p world.Persona) error {
	if f.failSavePersErr != nil {
		return f.failSavePersErr
	}
	return storetest.SavePersona(ctx, f.Store, p)
}

func TestFailedCardSaveOrPartialUploadLeavesImageHashesUnchanged(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	pngHead := testimages.PNG("headshot-1")
	pngProf := testimages.PNG("profile-2")
	pngShared := testimages.PNG("shared-existing")

	base := openTestStore(t, baseShipped())
	sharedSum := sha256.Sum256(pngShared)
	sharedHash := hex.EncodeToString(sharedSum[:])
	if err := base.PutImage(ctx, world.Image{Hash: sharedHash, MIMEType: world.ImagePNG, Data: pngShared}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SaveCharacter(ctx, base, world.Character{
		WorldKey: "keep",
		ID:       "bram",
		CardSheet: world.CardSheet{
			Name:          "Bram",
			HeadshotImage: catalogue.PathFor(sharedHash),
		},
	}); err != nil {
		t.Fatal(err)
	}
	wantHashes := []string{sharedHash}

	fake := &faultPortraitStore{Store: base, failWorldErr: errors.New("save char failed")}
	chars := catalogue.NewCharacters(catalogue.NewWorlds(fake, storetest.NewClock(storetest.Now)))
	if _, err := chars.Create(ctx, "keep", world.Character{
		ID:        "new_char",
		CardSheet: world.CardSheet{Name: "New Char"},
	}, catalogue.PortraitUploads{
		Headshot: &catalogue.PortraitUpload{Data: pngShared},
		Profile:  &catalogue.PortraitUpload{Data: pngProf},
	}); err == nil {
		t.Fatal("expected a failed write on Create")
	}
	if got, err := base.ListImageHashes(ctx); err != nil || !slices.Equal(got, wantHashes) {
		t.Fatalf("ListImageHashes after failed char Create = (%v, %v), want %v", got, err, wantHashes)
	}

	if _, err := chars.Update(ctx, "keep", "aria", world.Character{
		CardSheet: world.CardSheet{Name: "Aria Updated"},
	}, catalogue.PortraitUploads{
		Headshot: &catalogue.PortraitUpload{Data: pngHead},
	}); err == nil {
		t.Fatal("expected a failed write on Update")
	}
	if got, err := base.ListImageHashes(ctx); err != nil || !slices.Equal(got, wantHashes) {
		t.Fatalf("ListImageHashes after failed char Update = (%v, %v), want %v", got, err, wantHashes)
	}

	fake = &faultPortraitStore{Store: base, failWorldErr: errors.New("save persona failed"), failSavePersErr: errors.New("save persona failed")}
	personas := catalogue.NewPersonas(catalogue.NewWorlds(fake, storetest.NewClock(storetest.Now)))
	if _, err := personas.Create(ctx, "keep", world.Persona{
		Key:       "new_p",
		CardSheet: world.CardSheet{Name: "New Persona"},
	}, catalogue.PortraitUploads{
		Headshot: &catalogue.PortraitUpload{Data: pngHead},
	}); err == nil {
		t.Fatal("expected a failed write on Create")
	}
	if _, err := personas.Update(ctx, "", "drifter", world.Persona{
		CardSheet: world.CardSheet{Name: "Drifter Updated"},
	}, catalogue.PortraitUploads{
		Profile: &catalogue.PortraitUpload{Data: pngProf},
	}); err == nil {
		t.Fatal("expected a failed write on Update")
	}
	if got, err := base.ListImageHashes(ctx); err != nil || !slices.Equal(got, wantHashes) {
		t.Fatalf("ListImageHashes after failed persona Create/Update = (%v, %v), want %v", got, err, wantHashes)
	}

	fake = &faultPortraitStore{Store: base, failPutOnCall: 2, putErr: errors.New("second put failed")}
	chars = catalogue.NewCharacters(catalogue.NewWorlds(fake, storetest.NewClock(storetest.Now)))
	if _, err := chars.Create(ctx, "keep", world.Character{
		ID:        "partial_char",
		CardSheet: world.CardSheet{Name: "Partial Char"},
	}, catalogue.PortraitUploads{
		Headshot: &catalogue.PortraitUpload{Data: pngHead},
		Profile:  &catalogue.PortraitUpload{Data: pngProf},
	}); err == nil {
		t.Fatal("expected second PutImage error")
	}
	if got, err := base.ListImageHashes(ctx); err != nil || !slices.Equal(got, wantHashes) {
		t.Fatalf("ListImageHashes after partial PutImage failure = (%v, %v), want %v", got, err, wantHashes)
	}
}

func TestWorldsCreateIsAtomicUnderConcurrency(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	store := openTestStore(t, baseShipped())
	svc := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))

	if err := svc.Create(ctx, world.WorldMeta{Key: "keep", Name: "Overwrite"}); !errors.Is(err, errtext.ErrDuplicateName) {
		t.Fatalf("Create shipped key err = %v, want ErrDuplicateName", err)
	}
	if err := svc.Delete(ctx, "harbor"); err != nil {
		t.Fatal(err)
	}
	if err := svc.Create(ctx, world.WorldMeta{Key: "harbor", Name: "Revive"}); !errors.Is(err, errtext.ErrKeyReserved) {
		t.Fatalf("Create reserved key err = %v, want ErrKeyReserved", err)
	}

	const workers = 16
	errs := make([]error, workers)
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(i int) {
			defer wg.Done()
			<-start
			errs[i] = svc.Create(ctx, world.WorldMeta{
				Key:  "new_world",
				Name: fmt.Sprintf("World %d", i),
			})
		}(i)
	}
	close(start)
	wg.Wait()

	winner := -1
	for i, err := range errs {
		if err == nil {
			if winner != -1 {
				t.Fatalf("multiple Create winners: %d and %d", winner, i)
			}
			winner = i
		} else if !errors.Is(err, errtext.ErrDuplicateName) {
			t.Fatalf("worker %d unexpected err: %v", i, err)
		}
	}
	if winner < 0 {
		t.Fatal("expected one winner")
	}
	got, err := svc.Get(ctx, "new_world")
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("World %d", winner); got.Name != want {
		t.Fatalf("stored Name = %q, want %q", got.Name, want)
	}
}

func TestWorldsUpdateGuardsActiveGameRooms(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	sh := baseShipped()
	sh.Worlds[0].Map.Regions[0].Rooms = append(sh.Worlds[0].Map.Regions[0].Rooms, world.Room{ID: "tower", Name: "Watchtower"})
	store := openTestStore(t, sh)
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))

	gid, err := store.CreateGame(ctx, story.NewGame{
		WorldKey: "keep", PersonaKey: "knight", Name: "g-gate", DisplayName: "Gate Watch",
	})
	if err != nil {
		t.Fatal(err)
	}

	meta := sh.Worlds[0].WorldMeta.Clone()
	meta.Map.Regions[0].Rooms = []world.Room{{ID: "tower", Name: "Watchtower"}}
	err = worlds.Update(ctx, "keep", meta)
	if !errors.Is(err, errtext.ErrInUse) || !strings.Contains(err.Error(), "Gate Watch") || !strings.Contains(err.Error(), "gate") {
		t.Fatalf("Update removing active room err = %v", err)
	}
	if canUndo(t, worlds, "keep") {
		t.Fatal("refused Update polluted Undo history")
	}

	meta.Map.Regions[0].Rooms = []world.Room{{ID: "gate", Name: "Gate"}}
	if err := worlds.Update(ctx, "keep", meta); err != nil {
		t.Fatalf("Update keeping active room err = %v", err)
	}

	if err := store.Update(ctx, gid, func(tx ports.GameTx) error {
		_, e := tx.SaveText(story.NewMessage{
			Kind: story.MessageNarration,
			Swipe: story.NewSwipe{
				Text: "Went to the shed.",
				State: story.SwipeState{
					CurrentRoomID: "added_shed",
					AddedRooms: map[ident.RoomID]story.AddedRoom{
						"added_shed": {ID: "added_shed", Name: "Old Shed"},
					},
				},
			},
		})
		return e
	}); err != nil {
		t.Fatal(err)
	}
	meta.Map.Regions[0].Rooms = []world.Room{{ID: "cellar", Name: "Cellar"}}
	if err := worlds.Update(ctx, "keep", meta); err != nil {
		t.Fatalf("Update with Game in added Room err = %v", err)
	}
}
