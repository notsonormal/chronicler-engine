package catalogue_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

type mapStaticImageReader map[string][]byte

func (m mapStaticImageReader) ReadStaticImage(storedPath string) ([]byte, bool, error) {
	b, ok := m[storedPath]
	if !ok {
		return nil, false, nil
	}
	return b, true, nil
}

func makeValidImage(mimeType string, suffix string) world.Image {
	var raw []byte
	switch mimeType {
	case world.ImagePNG:
		raw = testimages.PNG(suffix)
	case world.ImageJPEG:
		raw = testimages.JPEG(suffix)
	case world.ImageWebP:
		raw = testimages.WebP(suffix)
	default:
		panic("unsupported mime: " + mimeType)
	}
	sum := sha256.Sum256(raw)
	return world.Image{
		Hash:     hex.EncodeToString(sum[:]),
		MIMEType: mimeType,
		Data:     raw,
	}
}

func newWorldsService(store ports.Store, staticImgs map[string][]byte) *catalogue.Worlds {
	var reader catalogue.StaticImageReader
	if staticImgs != nil {
		reader = mapStaticImageReader(staticImgs)
	}
	return catalogue.NewWorlds(store).WithWorldFiles(datafiles.WorldFileCodec{}, reader)
}

func TestWorldExportFailsOnMissingOrEscapingStaticImage(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ImportWorld(ctx, ports.WorldImport{
		World: world.World{
			WorldMeta: world.WorldMeta{
				Key:              "broken_static",
				Name:             "Broken Static",
				DefaultRoomImage: "data/images/broken_static/missing.png",
				NarratorMode:     world.ModeNovel,
				Perspective:      world.PerspectiveThird,
				Tense:            world.TensePast,
			},
		},
	}); err != nil {
		t.Fatal(err)
	}

	// Non-nil staticImages checks the files, so a missing one errors instead of emitting a dangling data/images/... reference.
	if _, err := newWorldsService(store, map[string][]byte{}).Export(ctx, "broken_static"); !errors.Is(err, errtext.ErrNotFound) {
		t.Fatalf("Export with missing static image = %v, want ErrNotFound", err)
	}
	// Nil staticImages skips static-image existence checks in unit tests.
	if _, err := newWorldsService(store, nil).Export(ctx, "broken_static"); err != nil {
		t.Fatalf("Export with nil staticImages = %v, want nil", err)
	}
}

func TestWorldExportImportCoversEveryDomainField(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	roomImg := makeValidImage(world.ImagePNG, "room")
	defaultImg := makeValidImage(world.ImageJPEG, "default")
	charProf := makeValidImage(world.ImageWebP, "char-prof")
	charHead := makeValidImage(world.ImagePNG, "char-head")
	persProf := makeValidImage(world.ImageJPEG, "pers-prof")
	persHead := makeValidImage(world.ImageWebP, "pers-head")
	sceneImg := makeValidImage(world.ImagePNG, "scene")

	staticImgs := map[string][]byte{
		"data/images/field_world/default.jpg": defaultImg.Data,
		"data/images/field_world/scene.png":   sceneImg.Data,
	}
	afterVal := 2
	everyVal := 3
	inWorld := world.World{
		WorldMeta: world.WorldMeta{
			Key:              "field_world",
			Name:             "Field World",
			Description:      "World description ![Scene](data/images/field_world/scene.png)",
			StoryFrame:       "Story frame text",
			WritingStyle:     "Writing style text",
			SystemPreset:     "system_default",
			DefaultRoomImage: "data/images/field_world/default.jpg",
			Scenarios: []world.Scenario{{
				ID:             "s1",
				Name:           "Opening Scene",
				Description:    "Scenario description",
				StartingRoomID: "room_1",
				Text:           "Opening ![Room](data/images/field_world/scene.png)",
				StartPremise:   "Start premise text",
				Characters:     []ident.CharacterID{"char_a"},
				FiredTriggers:  []ident.TriggerKey{"trig_1"},
				Objectives:     []ident.ObjectiveKey{"obj_1"},
			}},
			DefaultScenarioID: "s1",
			NarratorMode:      world.ModeInteractiveFiction,
			Perspective:       world.PerspectiveSecond,
			Tense:             world.TensePresent,
			OptionsAlwaysOn:   true,
			Map: world.Map{
				ID:   "overworld",
				Name: "Overworld",
				Regions: []world.Region{{
					ID:   "reg_1",
					Name: "Region 1",
					Rooms: []world.Room{{
						ID:                    "room_1",
						Name:                  "Room 1",
						Description:           "Room description",
						Exits:                 map[string]ident.RoomID{"north": "room_2"},
						NavigationDescription: "Through the arch",
						Items:                 []string{"lantern"},
						ImagePath:             catalogue.PathFor(roomImg.Hash),
						RegionID:              "reg_1",
					}},
				}},
			},
		},
		Triggers: []world.Trigger{{
			Key:         "trig_1",
			CharacterID: "char_a",
			Requirement: &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 2},
			Narration:   &world.TriggerNarration{Name: "Bell", Direction: "Ring the bell."},
			Repeat:      true,
			RoomID:      "room_1",
			Loads: world.TriggerLoads{
				Characters: []ident.CharacterID{"char_a"},
				Lore:       []ident.LoreKey{"lore_1"},
			},
			Objective: "obj_1",
			After:     &afterVal,
		}},
		Lorebook: world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{{
				CharacterID: "char_a",
				Mode:        world.LoadKeyed,
				Keys:        []string{"warden"},
			}},
			Entries: []world.LoreEntry{{
				Key:  "lore_1",
				Name: "Bell Lore",
				Text: "Bronze bell.",
				Mode: world.LoadAlwaysOn,
				Keys: []string{"bell"},
			}},
		},
		Objectives: []world.Objective{{
			Key:       "obj_1",
			Direction: "Find the key.",
			DoneWhen:  "The Persona found the key.",
			Needs:     []ident.ObjectiveKey{"obj_0"},
			Material:  []ident.LoreKey{"lore_1"},
		}},
	}
	inChar := world.Character{
		WorldKey: "field_world",
		ID:       "char_a",
		CardSheet: world.CardSheet{
			Name:            "Char A",
			Description:     "Char desc",
			Personality:     "Char pers",
			Scenario:        "Char scen",
			Secrets:         "Char sec",
			ExampleDialogue: "Hello!",
			Inventory:       []string{"key"},
			Relationships:   []world.Relationship{{With: "char_b", Static: "Rival"}},
			ProfileImage:    catalogue.PathFor(charProf.Hash),
			HeadshotImage:   catalogue.PathFor(charHead.Hash),
			Colour:          "#ff9ecb",
		},
	}
	inPersona := world.Persona{
		Key:      "pers_a",
		WorldKey: "field_world",
		CardSheet: world.CardSheet{
			Name:            "Persona A",
			Description:     "Pers desc",
			Personality:     "Pers pers",
			Scenario:        "Pers scen",
			Secrets:         "Pers sec",
			ExampleDialogue: "Hi!",
			Inventory:       []string{"map"},
			Relationships:   []world.Relationship{{With: "char_a", Static: "Ally"}},
			ProfileImage:    catalogue.PathFor(persProf.Hash),
			HeadshotImage:   catalogue.PathFor(persHead.Hash),
			Colour:          "#7fd9ff",
		},
	}
	nudgeTrigger := world.Trigger{
		Key:      "trig_nudge",
		RegionID: "reg_1",
		Nudge:    "Mention the bell.",
		Every:    &everyVal,
		Loads:    world.TriggerLoads{Characters: []ident.CharacterID{}, Lore: []ident.LoreKey{}},
	}
	inWorld.Triggers = append(inWorld.Triggers, nudgeTrigger)

	srcStore, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, img := range []world.Image{roomImg, charProf, charHead, persProf, persHead} {
		if err := storetest.PutImage(ctx, srcStore, img); err != nil {
			t.Fatal(err)
		}
	}
	if err := srcStore.ImportWorld(ctx, ports.WorldImport{
		World:      inWorld,
		Characters: []world.Character{inChar},
		Personas:   []world.Persona{inPersona},
	}); err != nil {
		t.Fatal(err)
	}
	if err := storetest.SavePersona(ctx, srcStore, world.Persona{
		Key:       "free_ignored",
		CardSheet: world.CardSheet{Name: "Free Ignored"},
	}); err != nil {
		t.Fatal(err)
	}

	srcSvc := newWorldsService(srcStore, staticImgs)
	exp, err := srcSvc.Export(ctx, "field_world")
	if err != nil {
		t.Fatalf("Export: %v", err)
	}

	dstStore, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	dstSvc := newWorldsService(dstStore, nil)
	imported, err := dstSvc.Import(ctx, exp.Data)
	if err != nil {
		t.Fatalf("Import: %v", err)
	}

	wantWorld := inWorld.Clone()
	wantWorld.DefaultRoomImage = catalogue.PathFor(defaultImg.Hash)
	wantWorld.Description = "World description ![Scene](" + catalogue.PathFor(sceneImg.Hash) + ")"
	wantWorld.Scenarios[0].Text = "Opening ![Room](" + catalogue.PathFor(sceneImg.Hash) + ")"

	if !reflect.DeepEqual(imported, wantWorld) {
		t.Fatalf("imported World mismatch:\n got: %#v\nwant: %#v", imported, wantWorld)
	}
	gotChars, err := dstStore.Characters(ctx, "field_world")
	if err != nil || len(gotChars) != 1 || !reflect.DeepEqual(gotChars[0], inChar) {
		t.Fatalf("imported Characters = (%#v, %v), want %#v", gotChars, err, inChar)
	}
	gotPersonas, err := dstStore.Personas(ctx)
	if err != nil || len(gotPersonas) != 1 || !reflect.DeepEqual(gotPersonas[0], inPersona) {
		t.Fatalf("imported Personas = (%#v, %v), want %#v", gotPersonas, err, inPersona)
	}
	for _, wantImg := range []world.Image{roomImg, defaultImg, charProf, charHead, persProf, persHead, sceneImg} {
		gotImg, err := dstStore.Image(ctx, wantImg.Hash)
		if err != nil {
			t.Fatalf("Image(%s): %v", wantImg.Hash, err)
		}
		if !bytes.Equal(gotImg.Data, wantImg.Data) || gotImg.MIMEType != wantImg.MIMEType {
			t.Fatalf("Image(%s) bytes/mime mismatch", wantImg.Hash)
		}
	}
}

func TestWorldImportValidatesImagesWithPortraitChecks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	store, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	svc := newWorldsService(store, nil)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	write("format.json", `{"format_version":1}`)
	write("worlds/bad_img/world.json", `{"id":"bad_img","name":"Bad Image World","description":"D","default_room_image":"data/images/bad.png"}`)
	write("worlds/bad_img/map.json", `{"overworld":{"id":"o","name":"O","regions":[]}}`)
	write("images/bad.png", "not-actually-a-png-file")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	_, err = svc.Import(ctx, buf.Bytes())
	if !errors.Is(err, errtext.ErrInvalidInput) || !strings.Contains(err.Error(), "PNG, JPEG or WebP") {
		t.Fatalf("Import bad image err = %v", err)
	}
	if ws, _ := store.Worlds(ctx); len(ws) != 0 {
		t.Fatalf("failed import left Worlds behind: %+v", ws)
	}
	if hashes, _ := store.ListImageHashes(ctx); len(hashes) != 0 {
		t.Fatalf("failed import left Images behind: %+v", hashes)
	}
}

func TestWorldImportCollisionRetriesOnlyCollidingKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("tombstoned_persona_key_with_free_world_key", func(t *testing.T) {
		t.Parallel()
		srcStore, err := memstore.Open(ports.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err := srcStore.ImportWorld(ctx, ports.WorldImport{
			World:    world.World{WorldMeta: world.WorldMeta{Key: "fresh_world", Name: "Fresh World", NarratorMode: world.ModeNovel, Perspective: world.PerspectiveThird, Tense: world.TensePast}},
			Personas: []world.Persona{{Key: "tomb_hero", WorldKey: "fresh_world", CardSheet: world.CardSheet{Name: "Hero"}}},
		}); err != nil {
			t.Fatal(err)
		}
		exp, err := newWorldsService(srcStore, nil).Export(ctx, "fresh_world")
		if err != nil {
			t.Fatal(err)
		}

		dstStore, err := memstore.Open(ports.Options{
			Shipped: ports.Shipped{
				Worlds:   []world.World{{WorldMeta: world.WorldMeta{Key: "other", Name: "Other"}}},
				Personas: []world.Persona{{Key: "tomb_hero", WorldKey: "other", CardSheet: world.CardSheet{Name: "Old Hero"}}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := storetest.DeletePersona(ctx, dstStore, "tomb_hero"); err != nil {
			t.Fatal(err)
		}
		got, err := newWorldsService(dstStore, nil).Import(ctx, exp.Data)
		if err != nil {
			t.Fatalf("Import: %v", err)
		}
		if got.Key != "fresh_world" || got.Name != "Fresh World" {
			t.Fatalf("free World key was renamed unnecessarily: got (%q, %q)", got.Key, got.Name)
		}
		p, err := dstStore.Persona(ctx, "tomb_hero_2")
		if err != nil || p.WorldKey != "fresh_world" {
			t.Fatalf("expected tombstoned Persona to rename to tomb_hero_2 under fresh_world, got (%+v, %v)", p, err)
		}
	})

	t.Run("tombstoned_world_key_with_free_persona_key", func(t *testing.T) {
		t.Parallel()
		srcStore, err := memstore.Open(ports.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if err := srcStore.ImportWorld(ctx, ports.WorldImport{
			World:    world.World{WorldMeta: world.WorldMeta{Key: "tomb_world", Name: "Tomb World", NarratorMode: world.ModeNovel, Perspective: world.PerspectiveThird, Tense: world.TensePast}},
			Personas: []world.Persona{{Key: "free_hero", WorldKey: "tomb_world", CardSheet: world.CardSheet{Name: "Free Hero"}}},
		}); err != nil {
			t.Fatal(err)
		}
		exp, err := newWorldsService(srcStore, nil).Export(ctx, "tomb_world")
		if err != nil {
			t.Fatal(err)
		}

		dstStore, err := memstore.Open(ports.Options{
			Shipped: ports.Shipped{
				Worlds: []world.World{{WorldMeta: world.WorldMeta{Key: "tomb_world", Name: "Original Tomb World"}}},
			},
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := dstStore.DeleteWorld(ctx, "tomb_world"); err != nil {
			t.Fatal(err)
		}
		got, err := newWorldsService(dstStore, nil).Import(ctx, exp.Data)
		if err != nil {
			t.Fatalf("Import: %v", err)
		}
		if got.Key != "tomb_world_2" || got.Name != "Tomb World (Copy)" {
			t.Fatalf("expected tombstoned World to import as tomb_world_2 / Tomb World (Copy), got (%q, %q)", got.Key, got.Name)
		}
		p, err := dstStore.Persona(ctx, "free_hero")
		if err != nil || p.WorldKey != "tomb_world_2" {
			t.Fatalf("free Persona key was renamed unnecessarily or had wrong WorldKey: got (%+v, %v)", p, err)
		}
	})
}

func TestWorldExportImportRapidRoundTrip(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(rt *rapid.T) {
		ctx := context.Background()
		keyGen := rapid.StringMatching(`^[a-z][a-z0-9_]{1,12}$`)

		wKey := ident.WorldKey(keyGen.Draw(rt, "world_key"))
		wName := rapid.StringMatching(`^[A-Z][a-zA-Z0-9 ]{2,20}$`).Draw(rt, "world_name")
		mode := rapid.SampledFrom([]world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction}).Draw(rt, "mode")
		persp := rapid.SampledFrom([]world.Perspective{world.PerspectiveSecond, world.PerspectiveThird}).Draw(rt, "perspective")
		tense := rapid.SampledFrom([]world.Tense{world.TensePresent, world.TensePast}).Draw(rt, "tense")

		uploadedImgs := []world.Image{
			makeValidImage(world.ImagePNG, fmt.Sprintf("u1-%s", wKey)),
			makeValidImage(world.ImageJPEG, fmt.Sprintf("u2-%s", wKey)),
			makeValidImage(world.ImageWebP, fmt.Sprintf("u3-%s", wKey)),
		}
		staticImg := makeValidImage(world.ImagePNG, fmt.Sprintf("s1-%s", wKey))
		staticPath := "data/images/" + string(wKey) + "/banner.png"
		staticMap := map[string][]byte{staticPath: staticImg.Data}

		pickImgRef := func(label string, allowStatic bool) string {
			choices := []string{"", catalogue.PathFor(uploadedImgs[0].Hash), catalogue.PathFor(uploadedImgs[1].Hash), catalogue.PathFor(uploadedImgs[2].Hash)}
			if allowStatic {
				choices = append(choices, staticPath)
			}
			return rapid.SampledFrom(choices).Draw(rt, label)
		}

		numRegions := rapid.IntRange(1, 2).Draw(rt, "num_regions")
		regions := make([]world.Region, numRegions)
		var roomIDs []ident.RoomID
		for ri := 0; ri < numRegions; ri++ {
			regID := ident.RegionID(fmt.Sprintf("reg_%d", ri))
			numRooms := rapid.IntRange(1, 2).Draw(rt, fmt.Sprintf("num_rooms_%d", ri))
			rooms := make([]world.Room, numRooms)
			for rmi := 0; rmi < numRooms; rmi++ {
				rmID := ident.RoomID(fmt.Sprintf("room_%d_%d", ri, rmi))
				roomIDs = append(roomIDs, rmID)
				rooms[rmi] = world.Room{
					ID:                    rmID,
					Name:                  fmt.Sprintf("Room %d-%d", ri, rmi),
					Description:           rapid.StringMatching(`^[A-Za-z0-9 .,]{1,40}$`).Draw(rt, fmt.Sprintf("room_desc_%d_%d", ri, rmi)),
					Exits:                 map[string]ident.RoomID{},
					NavigationDescription: rapid.StringMatching(`^[A-Za-z0-9 ]{0,20}$`).Draw(rt, fmt.Sprintf("room_nav_%d_%d", ri, rmi)),
					Items:                 rapid.SliceOfN(rapid.StringMatching(`^[a-z]{3,8}$`), 0, 2).Draw(rt, fmt.Sprintf("room_items_%d_%d", ri, rmi)),
					ImagePath:             pickImgRef(fmt.Sprintf("room_img_%d_%d", ri, rmi), true),
					RegionID:              regID,
				}
			}
			regions[ri] = world.Region{ID: regID, Name: fmt.Sprintf("Region %d", ri), Rooms: rooms}
		}
		if len(roomIDs) >= 2 {
			regions[0].Rooms[0].Exits["north"] = roomIDs[1]
		}

		numChars := rapid.IntRange(0, 3).Draw(rt, "num_chars")
		chars := make([]world.Character, numChars)
		for ci := 0; ci < numChars; ci++ {
			cid := ident.CharacterID(fmt.Sprintf("char_%d", ci))
			var rels []world.Relationship
			if ci > 0 && rapid.Bool().Draw(rt, fmt.Sprintf("has_rel_%d", ci)) {
				rels = []world.Relationship{{With: chars[0].ID, Static: "Acquaintance"}}
			} else {
				rels = []world.Relationship{}
			}
			chars[ci] = world.Character{
				WorldKey: wKey,
				ID:       cid,
				CardSheet: world.CardSheet{
					Name:            fmt.Sprintf("Character %d", ci),
					Description:     rapid.StringMatching(`^[A-Za-z0-9 .,]{0,30}$`).Draw(rt, fmt.Sprintf("cdesc_%d", ci)),
					Personality:     rapid.StringMatching(`^[A-Za-z0-9 .,]{0,20}$`).Draw(rt, fmt.Sprintf("cpers_%d", ci)),
					Scenario:        rapid.StringMatching(`^[A-Za-z0-9 .,]{0,20}$`).Draw(rt, fmt.Sprintf("cscen_%d", ci)),
					Secrets:         rapid.StringMatching(`^[A-Za-z0-9 .,]{0,20}$`).Draw(rt, fmt.Sprintf("csec_%d", ci)),
					ExampleDialogue: rapid.StringMatching(`^[A-Za-z0-9 .,]{0,20}$`).Draw(rt, fmt.Sprintf("cex_%d", ci)),
					Inventory:       rapid.SliceOfN(rapid.StringMatching(`^[a-z]{3,8}$`), 0, 2).Draw(rt, fmt.Sprintf("cinv_%d", ci)),
					Relationships:   rels,
					ProfileImage:    pickImgRef(fmt.Sprintf("cprof_%d", ci), true),
					HeadshotImage:   pickImgRef(fmt.Sprintf("chead_%d", ci), true),
				},
			}
		}

		numPersonas := rapid.IntRange(0, 2).Draw(rt, "num_personas")
		personas := make([]world.Persona, numPersonas)
		for pi := 0; pi < numPersonas; pi++ {
			personas[pi] = world.Persona{
				Key:      ident.PersonaKey(fmt.Sprintf("wp_%s_%d", wKey, pi)),
				WorldKey: wKey,
				CardSheet: world.CardSheet{
					Name:          fmt.Sprintf("Hero %d", pi),
					Description:   rapid.StringMatching(`^[A-Za-z0-9 .,]{0,30}$`).Draw(rt, fmt.Sprintf("pdesc_%d", pi)),
					Inventory:     rapid.SliceOfN(rapid.StringMatching(`^[a-z]{3,8}$`), 0, 2).Draw(rt, fmt.Sprintf("pinv_%d", pi)),
					Relationships: []world.Relationship{},
					ProfileImage:  pickImgRef(fmt.Sprintf("pprof_%d", pi), true),
					HeadshotImage: pickImgRef(fmt.Sprintf("phead_%d", pi), true),
				},
			}
		}

		var triggers []world.Trigger
		if rapid.Bool().Draw(rt, "has_narr_trig") {
			var charID ident.CharacterID
			var req *world.TriggerRequirement
			if len(chars) > 0 && rapid.Bool().Draw(rt, "trig_has_char") {
				charID = chars[0].ID
				req = &world.TriggerRequirement{Operator: world.OperatorGte, Threshold: 1}
			}
			triggers = append(triggers, world.Trigger{
				Key:         "t_narr",
				CharacterID: charID,
				Requirement: req,
				Narration:   &world.TriggerNarration{Name: "Event", Direction: "Something happens."},
				Repeat:      rapid.Bool().Draw(rt, "trig_repeat"),
				RoomID:      roomIDs[0],
				Loads:       world.TriggerLoads{Characters: []ident.CharacterID{}, Lore: []ident.LoreKey{"l1"}},
			})
		}
		if rapid.Bool().Draw(rt, "has_nudge_trig") {
			every := 2
			triggers = append(triggers, world.Trigger{
				Key:      "t_nudge",
				RegionID: regions[0].ID,
				Nudge:    "Keep tension high.",
				Every:    &every,
				Loads:    world.TriggerLoads{Characters: []ident.CharacterID{}, Lore: []ident.LoreKey{}},
			})
		}
		if triggers == nil {
			triggers = []world.Trigger{}
		}

		objectives := []world.Objective{{
			Key:       "obj_start",
			Direction: "Begin the journey.",
			DoneWhen:  "The journey began.",
			Needs:     []ident.ObjectiveKey{},
			Material:  []ident.LoreKey{"l1"},
		}}
		lorebook := world.Lorebook{
			CharacterModes: []world.CharacterLoadRule{},
			Entries: []world.LoreEntry{{
				Key:  "l1",
				Name: "Entry 1",
				Text: "Lore text.",
				Mode: world.LoadKeyed,
				Keys: []string{"clue"},
			}},
		}
		if len(chars) > 0 {
			lorebook.CharacterModes = append(lorebook.CharacterModes, world.CharacterLoadRule{
				CharacterID: chars[0].ID,
				Mode:        world.LoadAlwaysOn,
				Keys:        []string{},
			})
		}

		bannerSuffix := ""
		if rapid.Bool().Draw(rt, "desc_has_banner") {
			bannerSuffix = "\n\n![Banner](" + staticPath + ")"
		}
		inWorld := world.World{
			WorldMeta: world.WorldMeta{
				Key:              wKey,
				Name:             wName,
				Description:      rapid.StringMatching(`^[A-Za-z0-9 .,]{1,30}$`).Draw(rt, "wdesc") + bannerSuffix,
				StoryFrame:       rapid.StringMatching(`^[A-Za-z0-9 .,]{0,30}$`).Draw(rt, "wframe"),
				WritingStyle:     rapid.StringMatching(`^[A-Za-z0-9 .,]{0,30}$`).Draw(rt, "wstyle"),
				SystemPreset:     ident.PresetID(rapid.SampledFrom([]string{"", "system_if_plain", "custom_preset"}).Draw(rt, "wsys")),
				DefaultRoomImage: pickImgRef("default_room_img", true),
				Scenarios: []world.Scenario{{
					ID:             "start_scn",
					Name:           "Start",
					Description:    "Opening scenario.",
					StartingRoomID: roomIDs[0],
					Text:           "You arrive." + bannerSuffix,
					StartPremise:   rapid.StringMatching(`^[A-Za-z0-9 .,]{0,30}$`).Draw(rt, "spremise"),
					Characters:     []ident.CharacterID{},
					FiredTriggers:  []ident.TriggerKey{},
					Objectives:     []ident.ObjectiveKey{"obj_start"},
				}},
				DefaultScenarioID: "start_scn",
				NarratorMode:      mode,
				Perspective:       persp,
				Tense:             tense,
				OptionsAlwaysOn:   rapid.Bool().Draw(rt, "opts_always"),
				Map:               world.Map{ID: "overworld", Name: "Overworld", Regions: regions},
			},
			Triggers:   triggers,
			Lorebook:   lorebook,
			Objectives: objectives,
		}

		srcStore, err := memstore.Open(ports.Options{})
		if err != nil {
			rt.Fatal(err)
		}
		for _, img := range uploadedImgs {
			if err := storetest.PutImage(ctx, srcStore, img); err != nil {
				rt.Fatal(err)
			}
		}
		if err := srcStore.ImportWorld(ctx, ports.WorldImport{
			World:      inWorld,
			Characters: chars,
			Personas:   personas,
		}); err != nil {
			rt.Fatal(err)
		}
		if err := storetest.SavePersona(ctx, srcStore, world.Persona{Key: "free_other", CardSheet: world.CardSheet{Name: "Free Other"}}); err != nil {
			rt.Fatal(err)
		}
		if err := srcStore.CreateWorld(ctx, world.WorldMeta{Key: "other_world", Name: "Other"}); err != nil {
			rt.Fatal(err)
		}

		srcSvc := newWorldsService(srcStore, staticMap)
		exp, err := srcSvc.Export(ctx, wKey)
		if err != nil {
			rt.Fatalf("Export: %v", err)
		}

		dstStore, err := memstore.Open(ports.Options{})
		if err != nil {
			rt.Fatal(err)
		}
		dstSvc := newWorldsService(dstStore, nil)
		gotWorld, err := dstSvc.Import(ctx, exp.Data)
		if err != nil {
			rt.Fatalf("Import into fresh store: %v", err)
		}

		wantWorld := normalizeStaticRefsWorld(inWorld, staticPath, catalogue.PathFor(staticImg.Hash))
		if !reflect.DeepEqual(gotWorld, wantWorld) {
			rt.Fatalf("round-tripped World mismatch:\n got: %#v\nwant: %#v", gotWorld, wantWorld)
		}
		gotChars, err := dstStore.Characters(ctx, wKey)
		if err != nil {
			rt.Fatal(err)
		}
		wantChars := make([]world.Character, len(chars))
		for i, c := range chars {
			wantChars[i] = c.Clone()
			wantChars[i].CardSheet = normalizeStaticRefsSheet(wantChars[i].CardSheet, staticPath, catalogue.PathFor(staticImg.Hash))
		}
		slices.SortFunc(wantChars, func(a, b world.Character) int { return strings.Compare(string(a.ID), string(b.ID)) })
		if !reflect.DeepEqual(gotChars, wantChars) {
			rt.Fatalf("round-tripped Characters mismatch:\n got: %#v\nwant: %#v", gotChars, wantChars)
		}
		gotPersonas, err := dstStore.Personas(ctx)
		if err != nil {
			rt.Fatal(err)
		}
		wantPersonas := make([]world.Persona, len(personas))
		for i, p := range personas {
			wantPersonas[i] = p.Clone()
			wantPersonas[i].CardSheet = normalizeStaticRefsSheet(wantPersonas[i].CardSheet, staticPath, catalogue.PathFor(staticImg.Hash))
		}
		slices.SortFunc(wantPersonas, func(a, b world.Persona) int { return strings.Compare(string(a.Key), string(b.Key)) })
		if !reflect.DeepEqual(gotPersonas, wantPersonas) {
			rt.Fatalf("round-tripped Personas mismatch:\n got: %#v\nwant: %#v", gotPersonas, wantPersonas)
		}

		copyWorld, err := srcSvc.Import(ctx, exp.Data)
		if err != nil {
			rt.Fatalf("Import collision copy: %v", err)
		}
		if copyWorld.Key == wKey || copyWorld.Name == wName || !strings.Contains(copyWorld.Name, "(Copy)") {
			rt.Fatalf("collision copy = (%q, %q), want distinct key and (Copy) name", copyWorld.Key, copyWorld.Name)
		}
		copyChars, err := srcStore.Characters(ctx, copyWorld.Key)
		if err != nil || len(copyChars) != len(chars) {
			rt.Fatalf("copy chars = (%d, %v), want %d", len(copyChars), err, len(chars))
		}
		for _, c := range copyChars {
			if c.WorldKey != copyWorld.Key {
				rt.Fatalf("copy char WorldKey = %q, want %q", c.WorldKey, copyWorld.Key)
			}
		}
		allSrcPersonas, err := srcStore.Personas(ctx)
		if err != nil {
			rt.Fatal(err)
		}
		copyPersonaCount := 0
		for _, p := range allSrcPersonas {
			if p.WorldKey == copyWorld.Key {
				copyPersonaCount++
			}
		}
		if copyPersonaCount != len(personas) {
			rt.Fatalf("copy World Personas = %d, want %d", copyPersonaCount, len(personas))
		}
		origPersonaCount := 0
		for _, p := range allSrcPersonas {
			if p.WorldKey == wKey {
				origPersonaCount++
			}
		}
		if origPersonaCount != len(personas) {
			rt.Fatalf("original World Personas mutated: got %d, want %d", origPersonaCount, len(personas))
		}
	})
}

func normalizeStaticRefsWorld(w world.World, staticPath, uploadedPath string) world.World {
	out := w.Clone()
	swap := func(s string) string {
		if s == staticPath {
			return uploadedPath
		}
		return s
	}
	out.DefaultRoomImage = swap(out.DefaultRoomImage)
	out.Description = strings.ReplaceAll(out.Description, staticPath, uploadedPath)
	for ri := range out.Map.Regions {
		for rmi := range out.Map.Regions[ri].Rooms {
			out.Map.Regions[ri].Rooms[rmi].ImagePath = swap(out.Map.Regions[ri].Rooms[rmi].ImagePath)
		}
	}
	for si := range out.Scenarios {
		out.Scenarios[si].Text = strings.ReplaceAll(out.Scenarios[si].Text, staticPath, uploadedPath)
	}
	return out
}

func normalizeStaticRefsSheet(s world.CardSheet, staticPath, uploadedPath string) world.CardSheet {
	out := s.Clone()
	if out.ProfileImage == staticPath {
		out.ProfileImage = uploadedPath
	}
	if out.HeadshotImage == staticPath {
		out.HeadshotImage = uploadedPath
	}
	return out
}

func TestNormalizeStaticRefForCompareUsesTheCleanedHash(t *testing.T) {
	t.Parallel()
	base := testimages.PNG("static-compare")
	dirty := testimages.InsertPNGChunk(base, "IDAT", "tEXt", []byte("Comment\x00STATIC-SECRET"))
	dirty = append(dirty, []byte("TRAILING-AFTER-PNG")...)
	cleaned, err := catalogue.IntakeImage(dirty, "static image")
	if err != nil {
		t.Fatalf("IntakeImage: %v", err)
	}
	if bytes.Equal(cleaned.Data, dirty) {
		t.Fatal("fixture dirty image was not changed by IntakeImage")
	}
	static := mapStaticImageReader{"data/images/room.png": dirty}
	got, err := catalogue.NormalizeStaticRefForCompare(static, "data/images/room.png")
	if err != nil {
		t.Fatalf("NormalizeStaticRefForCompare: %v", err)
	}
	if want := catalogue.PathFor(cleaned.Hash); got != want {
		t.Fatalf("NormalizeStaticRefForCompare = %q, want cleaned hash %q", got, want)
	}
	bad := mapStaticImageReader{"data/images/bad.png": []byte("not an image")}
	got, err = catalogue.NormalizeStaticRefForCompare(bad, "data/images/bad.png")
	if err != nil || got != "data/images/bad.png" {
		t.Fatalf("refused static image = (%q, %v), want raw ref fallback", got, err)
	}
}

func TestWorldImportChecksContextAndSkipsUnreferencedImages(t *testing.T) {
	t.Parallel()
	buildZip := func(t *testing.T, worldJSON string, extra string) []byte {
		t.Helper()
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		write := func(name, content string) {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		write("format.json", `{"format_version":1}`)
		write("worlds/x/world.json", worldJSON)
		write("worlds/x/map.json", `{"overworld":{"id":"o","name":"O","regions":[]}}`)
		if extra != "" {
			write(extra, "not a png")
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	ctx := context.Background()
	store, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	svc := newWorldsService(store, nil)
	unusedBad := buildZip(t, `{"id":"x","name":"Skip Image","description":"D"}`, "images/unused.png")
	if _, err := svc.Import(ctx, unusedBad); err != nil {
		t.Fatalf("import with unreferenced bad image failed: %v", err)
	}
	if hashes, _ := store.ListImageHashes(ctx); len(hashes) != 0 {
		t.Fatalf("unreferenced image was stored: %v", hashes)
	}

	store2, err := memstore.Open(ports.Options{})
	if err != nil {
		t.Fatal(err)
	}
	svc2 := newWorldsService(store2, nil)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	write := func(name, content string) {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	write("format.json", `{"format_version":1}`)
	write("worlds/ctx_world/world.json", `{"id":"ctx_world","name":"Context World","description":"D","default_room_image":"data/images/used.png"}`)
	write("worlds/ctx_world/map.json", `{"overworld":{"id":"o","name":"O","regions":[]}}`)
	write("images/used.png", string(testimages.PNG("ctx-used")))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := svc2.Import(canceled, buf.Bytes()); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled import err = %v, want context.Canceled", err)
	}
	if ws, _ := store2.Worlds(ctx); len(ws) != 0 {
		t.Fatalf("canceled import left Worlds behind: %+v", ws)
	}
}
