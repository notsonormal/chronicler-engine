package datafiles_test

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/testimages"
)

var minimalValidPNG = testimages.PNG("minimal")

func TestWorldFileRoundTripsEveryField(t *testing.T) {
	t.Parallel()

	afterVal := 2
	everyVal := 3
	inWorld := world.World{
		WorldMeta: world.WorldMeta{
			Key:              "field_world",
			Name:             "Field World",
			Description:      "World description",
			StoryFrame:       "Story frame text",
			WritingStyle:     "Writing style text",
			SystemPreset:     "system_default",
			DefaultRoomImage: "data/images/field_world/default.png",
			Scenarios: []world.Scenario{{
				ID:             "s1",
				Name:           "Opening Scene",
				Description:    "Scenario description",
				StartingRoomID: "room_1",
				Text:           "Opening text",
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
					ID:               "reg_1",
					Name:             "Region 1",
					Hidden:           true,
					TravelRoom:       "room_1",
					TravelDirections: map[ident.RegionID]string{"reg_2": "east"},
					Rooms: []world.Room{{
						ID:                    "room_1",
						Name:                  "Room 1",
						Description:           "Room description",
						Exits:                 map[string]ident.RoomID{"north": "room_2"},
						NavigationDescription: "Through the arch",
						Items:                 []string{"lantern"},
						ImagePath:             "data/images/field_world/room.png",
						RegionID:              "reg_1",
						Hidden:                true,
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
			RegionID:    "reg_1",
			Loads: world.TriggerLoads{
				Characters: []ident.CharacterID{"char_a"},
				Lore:       []ident.LoreKey{"lore_1"},
			},
			Objective: "obj_1",
			After:     &afterVal,
			Name:      "Bell reminder",
			Nudge:     "Mention the bell.",
			Every:     &everyVal,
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
			Name:      "The key",
			Direction: "Find the key.",
			DoneWhen:  "The Persona found the key.",
			DoneBy:    "trig_1",
			Place:     "reg_1",
			Shows:     []ident.RoomID{"room_1"},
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
			ProfileImage:    "data/images/field_world/char_p.png",
			HeadshotImage:   "data/images/field_world/char_h.png",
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
			ProfileImage:    "data/images/field_world/pers_p.png",
			HeadshotImage:   "data/images/field_world/pers_h.png",
			Colour:          "#7fd9ff",
		},
	}

	assertAllFieldsNonZero(t, "World", reflect.ValueOf(inWorld), map[string]bool{"World.Characters": true})
	assertAllFieldsNonZero(t, "Character", reflect.ValueOf(inChar), map[string]bool{"Character.Relationships[].WithPersona": true})
	assertAllFieldsNonZero(t, "Persona", reflect.ValueOf(inPersona), map[string]bool{"Persona.Relationships[].WithPersona": true})

	codec := datafiles.WorldFileCodec{}
	wf := catalogue.WorldFile{
		FormatVersion: catalogue.WorldFileFormatVersion,
		World:         inWorld,
		Characters:    []world.Character{inChar},
		Personas:      []world.Persona{inPersona},
		Images: map[string][]byte{
			"images/field_world/default.png": minimalValidPNG,
			"images/field_world/room.png":    minimalValidPNG,
			"images/field_world/char_p.png":  minimalValidPNG,
			"images/field_world/char_h.png":  minimalValidPNG,
			"images/field_world/pers_p.png":  minimalValidPNG,
			"images/field_world/pers_h.png":  minimalValidPNG,
		},
	}
	zipBytes, err := codec.EncodeWorldFile(wf)
	if err != nil {
		t.Fatalf("EncodeWorldFile: %v", err)
	}

	unpackedDir := t.TempDir()
	unpackZip(t, zipBytes, unpackedDir)
	shipped, err := datafiles.LoadShipped(os.DirFS(unpackedDir))
	if err != nil {
		t.Fatalf("LoadShipped(unpacked): %v", err)
	}
	if !shipped.DefaultSettings.IsZero() {
		t.Fatalf("expected zero DefaultSettings without settings.json, got %+v", shipped.DefaultSettings)
	}
	if _, err := memstore.Open(ports.Options{Shipped: shipped}); err != nil {
		t.Fatalf("memstore.Open(unpacked LoadShipped): %v", err)
	}
	if len(shipped.Worlds) != 1 || len(shipped.Characters) != 1 || len(shipped.Personas) != 1 {
		t.Fatalf("unpacked counts: worlds=%d chars=%d personas=%d", len(shipped.Worlds), len(shipped.Characters), len(shipped.Personas))
	}
	if !reflect.DeepEqual(shipped.Worlds[0], inWorld) {
		t.Fatalf("unpacked World mismatch:\n got: %#v\nwant: %#v", shipped.Worlds[0], inWorld)
	}
	if !reflect.DeepEqual(shipped.Characters[0], inChar) {
		t.Fatalf("unpacked Character mismatch:\n got: %#v\nwant: %#v", shipped.Characters[0], inChar)
	}
	if !reflect.DeepEqual(shipped.Personas[0], inPersona) {
		t.Fatalf("unpacked Persona mismatch:\n got: %#v\nwant: %#v", shipped.Personas[0], inPersona)
	}

	decoded, err := codec.DecodeWorldFile(zipBytes)
	if err != nil {
		t.Fatalf("DecodeWorldFile: %v", err)
	}
	if !reflect.DeepEqual(decoded.World, inWorld) {
		t.Fatalf("decoded World mismatch:\n got: %#v\nwant: %#v", decoded.World, inWorld)
	}
	if !reflect.DeepEqual(decoded.Characters[0], inChar) {
		t.Fatalf("decoded Character mismatch:\n got: %#v\nwant: %#v", decoded.Characters[0], inChar)
	}
	if !reflect.DeepEqual(decoded.Personas[0], inPersona) {
		t.Fatalf("decoded Persona mismatch:\n got: %#v\nwant: %#v", decoded.Personas[0], inPersona)
	}
}

func assertAllFieldsNonZero(t *testing.T, path string, v reflect.Value, ignore map[string]bool) {
	t.Helper()
	if ignore[path] {
		return
	}
	for v.Kind() == reflect.Pointer {
		if v.IsNil() {
			t.Errorf("%s is nil pointer; populate it in the field-completeness fixture", path)
			return
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Struct {
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			sf := typ.Field(i)
			if !sf.IsExported() {
				continue
			}
			fieldPath := path + "." + sf.Name
			if sf.Anonymous {
				assertAllFieldsNonZero(t, path, v.Field(i), ignore)
				continue
			}
			assertAllFieldsNonZero(t, fieldPath, v.Field(i), ignore)
		}
		return
	}
	if v.Kind() == reflect.Slice {
		if v.Len() == 0 {
			t.Errorf("%s is empty slice; populate at least one element", path)
			return
		}
		for i := 0; i < v.Len(); i++ {
			assertAllFieldsNonZero(t, path+"[]", v.Index(i), ignore)
		}
		return
	}
	if v.Kind() == reflect.Map {
		if v.Len() == 0 {
			t.Errorf("%s is empty map; populate at least one entry", path)
			return
		}
		for _, k := range v.MapKeys() {
			assertAllFieldsNonZero(t, path+"[key]", k, ignore)
			assertAllFieldsNonZero(t, path+"[val]", v.MapIndex(k), ignore)
		}
		return
	}
	if v.IsZero() {
		t.Errorf("%s is zero; populate it in the field-completeness fixture", path)
	}
}

func unpackZip(t *testing.T, raw []byte, dir string) {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/") {
			continue
		}
		if !fs.ValidPath(f.Name) {
			t.Fatalf("invalid zip path %q", f.Name)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		_, err = buf.ReadFrom(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		dst := filepath.Join(dir, filepath.FromSlash(f.Name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAWorldFileWithoutATriggerNameLoadsAsBefore(t *testing.T) {
	t.Parallel()
	old := world.World{
		WorldMeta: world.WorldMeta{Key: "old_world", Name: "Old World", Scenarios: []world.Scenario{{ID: "s", Name: "S", Text: "T"}}},
		Triggers:  []world.Trigger{{Key: "bell_reminder", Nudge: "Mention the bell."}},
	}
	zipBytes, err := datafiles.WorldFileCodec{}.EncodeWorldFile(catalogue.WorldFile{FormatVersion: catalogue.WorldFileFormatVersion, World: old})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	unpackZip(t, zipBytes, dir)
	files, err := filepath.Glob(filepath.Join(dir, "worlds", "*", "triggers.json"))
	if err != nil || len(files) != 1 {
		t.Fatalf("triggers.json files = %v, %v", files, err)
	}
	raw, err := os.ReadFile(files[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"name"`) {
		t.Fatalf("a Trigger without a name must be written as before:\n%s", raw)
	}

	shipped, err := datafiles.LoadShipped(os.DirFS(dir))
	if err != nil {
		t.Fatal(err)
	}

	got := shipped.Worlds[0].Triggers[0]
	if got.Name != "" || got.Nudge != "Mention the bell." || got.DisplayName() != "Bell reminder" {
		t.Fatalf("trigger = %+v", got)
	}
}

func TestDecodeWorldFileRejectsHostileInputs(t *testing.T) {
	t.Parallel()
	codec := datafiles.WorldFileCodec{}

	makeZip := func(entries map[string][]byte) []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, data := range entries {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write(data); err != nil {
				t.Fatal(err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	makeSymlinkZip := func() []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for name, data := range map[string]string{
			"format.json":         `{"format_version":1}`,
			"worlds/a/world.json": `{"id":"a","name":"A","description":"D"}`,
		} {
			w, err := zw.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(data)); err != nil {
				t.Fatal(err)
			}
		}
		fh := &zip.FileHeader{Name: "images/link.png"}
		fh.SetMode(fs.ModeSymlink | 0o777)
		w, err := zw.CreateHeader(fh)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("/etc/passwd")); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}

	validWorldJSON := []byte(`{"id":"a","name":"A","description":"D"}`)
	validFormatJSON, _ := json.Marshal(map[string]int{"format_version": 1})

	cases := []struct {
		name string
		raw  []byte
		want string
	}{
		{"non-zip", []byte("not a zip"), "not a valid zip"},
		{"damaged zip", append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0xff}, 40)...), "not a valid zip"},
		{"empty zip", makeZip(nil), "empty"},
		{"missing format.json", makeZip(map[string][]byte{"worlds/a/world.json": validWorldJSON}), "missing format.json"},
		{"newer format version", makeZip(map[string][]byte{
			"format.json":         []byte(`{"format_version":2}`),
			"worlds/a/world.json": validWorldJSON,
		}), "format version 2"},
		{"missing world.json", makeZip(map[string][]byte{
			"format.json":       validFormatJSON,
			"worlds/a/map.json": []byte(`{"overworld":{"id":"o","name":"O","regions":[]}}`),
		}), "world.json"},
		{"symlink entry", makeSymlinkZip(), "unsafe link entry"},
		{"path traversal dotdot", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"../evil.txt":         []byte("x"),
		}), "unsafe path"},
		{"path traversal backslash", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			`images\..\evil.png`:  minimalValidPNG,
		}), "unsafe path"},
		{"leading slash", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"/etc/passwd":         []byte("root"),
		}), "unsafe path"},
		{"multiple worlds", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"worlds/b/world.json": []byte(`{"id":"b","name":"B"}`),
		}), "exactly one World"},
		{"free persona inside file", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"personas/free.json":  []byte(`{"name":"Free"}`),
		}), "Free Personas"},
		{"settings inside file", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"settings.json":       []byte(`{}`),
		}), "settings"},
		{"unexpected file inside world file", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": validWorldJSON,
			"extra.txt":           []byte("surprise"),
		}), "unexpected entry"},
		{"json entry exceeds 4MB", makeZip(map[string][]byte{
			"format.json":         validFormatJSON,
			"worlds/a/world.json": append([]byte(`{"id":"a","name":"A","description":"`), append(bytes.Repeat([]byte("a"), catalogue.MaxWorldJSONEntryBytes+10), []byte(`"}`)...)...),
		}), "entry limit"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := codec.DecodeWorldFile(tc.raw); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("DecodeWorldFile(%s) = %v, want error containing %q", tc.name, err, tc.want)
			}
		})
	}

	many := map[string][]byte{
		"format.json":         validFormatJSON,
		"worlds/a/world.json": validWorldJSON,
	}
	for i := 0; i < catalogue.MaxWorldZipEntries+1; i++ {
		many[filepath.ToSlash(filepath.Join("images", "i"+fmtNum(i)+".png"))] = minimalValidPNG
	}
	if _, err := codec.DecodeWorldFile(makeZip(many)); err == nil || !strings.Contains(err.Error(), "too many files") {
		t.Fatalf("too-many-entries err = %v", err)
	}

	// The entries hold no data, so any other error means that one was unpacked before the refusal.
	var bomb bytes.Buffer
	zw := zip.NewWriter(&bomb)
	for i := range 15 {
		addZipEntryWithListedSize(t, zw, "images/b"+fmtNum(i)+".png", nil, 9*1024*1024)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := codec.DecodeWorldFile(bomb.Bytes()); err == nil || !strings.Contains(err.Error(), "unpacked World file exceeds") {
		t.Fatalf("zip-bomb err = %v", err)
	}

	var liar bytes.Buffer
	zw = zip.NewWriter(&liar)
	addZipEntryWithListedSize(t, zw, "format.json", validFormatJSON, 1)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := codec.DecodeWorldFile(liar.Bytes()); err == nil || !strings.Contains(err.Error(), "the zip is damaged") {
		t.Fatalf("entry larger than its listed size: err = %v", err)
	}
}

func addZipEntryWithListedSize(t *testing.T, zw *zip.Writer, name string, data []byte, listed uint64) {
	t.Helper()
	w, err := zw.CreateRaw(&zip.FileHeader{
		Name:               name,
		Method:             zip.Store,
		CompressedSize64:   uint64(len(data)),
		UncompressedSize64: listed,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(data); err != nil {
		t.Fatal(err)
	}
}

func fmtNum(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func TestAllShippedWorldsUnpackAndLoadViaLoadShipped(t *testing.T) {
	t.Parallel()
	shipped, err := datafiles.LoadShipped(os.DirFS("../../../data"))
	if err != nil {
		t.Fatal(err)
	}
	if len(shipped.Worlds) != 3 {
		t.Fatalf("shipped worlds = %d, want 3", len(shipped.Worlds))
	}

	codec := datafiles.WorldFileCodec{}
	imgReader := datafiles.NewStaticImageReader([]string{"../../../data"})

	for _, w := range shipped.Worlds {
		t.Run(string(w.Key), func(t *testing.T) {
			t.Parallel()
			var chars []world.Character
			for _, c := range shipped.Characters {
				if c.WorldKey == w.Key {
					chars = append(chars, c)
				}
			}
			var personas []world.Persona
			for _, p := range shipped.Personas {
				if p.WorldKey == w.Key {
					personas = append(personas, p)
				}
			}

			images := map[string][]byte{}
			collect := func(ref string) {
				rel, ok := strings.CutPrefix(ref, "data/images/")
				if !ok {
					return
				}
				data, found, err := imgReader.ReadStaticImage(ref)
				if err != nil || !found {
					t.Fatalf("ReadStaticImage(%q): found=%v err=%v", ref, found, err)
				}
				images["images/"+rel] = data
			}
			collect(w.DefaultRoomImage)
			_, _ = world.RewriteMarkdownImages(w.Description, func(u string) (string, error) {
				collect(u)
				return u, nil
			})
			for _, sc := range w.Scenarios {
				_, _ = world.RewriteMarkdownImages(sc.Text, func(u string) (string, error) {
					collect(u)
					return u, nil
				})
			}
			for _, reg := range w.Map.Regions {
				for _, rm := range reg.Rooms {
					collect(rm.ImagePath)
				}
			}
			for _, c := range chars {
				collect(c.ProfileImage)
				collect(c.HeadshotImage)
			}
			for _, p := range personas {
				collect(p.ProfileImage)
				collect(p.HeadshotImage)
			}

			zipBytes, err := codec.EncodeWorldFile(catalogue.WorldFile{
				FormatVersion: catalogue.WorldFileFormatVersion,
				World:         w,
				Characters:    chars,
				Personas:      personas,
				Images:        images,
			})
			if err != nil {
				t.Fatalf("EncodeWorldFile: %v", err)
			}

			unpackedDir := t.TempDir()
			unpackZip(t, zipBytes, unpackedDir)
			reloaded, err := datafiles.LoadShipped(os.DirFS(unpackedDir))
			if err != nil {
				t.Fatalf("LoadShipped(unpacked %s): %v", w.Key, err)
			}
			if _, err := memstore.Open(ports.Options{Shipped: reloaded}); err != nil {
				t.Fatalf("memstore.Open(unpacked %s): %v", w.Key, err)
			}
			if len(reloaded.Worlds) != 1 {
				t.Fatalf("reloaded worlds = %d, want 1", len(reloaded.Worlds))
			}
			if !reflect.DeepEqual(reloaded.Worlds[0].Clone(), w.Clone()) {
				t.Fatalf("reloaded World %s mismatch:\n got: %#v\nwant: %#v", w.Key, reloaded.Worlds[0].Clone(), w.Clone())
			}
			for i := range chars {
				chars[i] = chars[i].Clone()
			}
			for i := range reloaded.Characters {
				reloaded.Characters[i] = reloaded.Characters[i].Clone()
			}
			if len(reloaded.Characters) != len(chars) || !reflect.DeepEqual(reloaded.Characters, chars) {
				t.Fatalf("reloaded Characters mismatch for %s", w.Key)
			}
			for i := range personas {
				personas[i] = personas[i].Clone()
			}
			for i := range reloaded.Personas {
				reloaded.Personas[i] = reloaded.Personas[i].Clone()
			}
			if len(reloaded.Personas) != len(personas) || !reflect.DeepEqual(reloaded.Personas, personas) {
				t.Fatalf("reloaded Personas mismatch for %s", w.Key)
			}
		})
	}
}

func TestStaticImageReaderReadsAcrossDataDirsInOrder(t *testing.T) {
	t.Parallel()
	dir1 := t.TempDir()
	dir2 := t.TempDir()
	for _, d := range []struct {
		root, rel, body string
	}{
		{dir1, "images/shared.png", "FIRST"},
		{dir2, "images/shared.png", "SECOND"},
		{dir2, "images/extra.png", "EXTRA"},
	} {
		full := filepath.Join(d.root, filepath.FromSlash(d.rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(d.body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	reader := datafiles.NewStaticImageReader([]string{dir1, dir2})
	if data, ok, err := reader.ReadStaticImage("data/images/shared.png"); err != nil || !ok || string(data) != "FIRST" {
		t.Fatalf("shared.png = (%q, %v, %v), want FIRST", data, ok, err)
	}
	if data, ok, err := reader.ReadStaticImage("data/images/extra.png"); err != nil || !ok || string(data) != "EXTRA" {
		t.Fatalf("extra.png = (%q, %v, %v), want EXTRA", data, ok, err)
	}

	outside := t.TempDir()
	secret := filepath.Join(outside, "secret.png")
	if err := os.WriteFile(secret, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(secret, filepath.Join(dir1, "images", "escape.png")); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := reader.ReadStaticImage("data/images/escape.png"); err == nil || ok {
		t.Fatalf("escape.png = (ok=%v, err=%v), want error", ok, err)
	}
}

func testZipBytes(t *testing.T, entries map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range entries {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWorldFileRefusesConnectionsJSON(t *testing.T) {
	t.Parallel()
	raw := testZipBytes(t, map[string][]byte{
		"format.json":         []byte(`{"format_version":1}`),
		"worlds/a/world.json": []byte(`{"id":"a","name":"A","description":"D"}`),
		"connections.json":    []byte(`{}`),
	})
	const want = "invalid input: a World file cannot include settings, connections or prompt presets"
	if _, err := (datafiles.WorldFileCodec{}).DecodeWorldFile(raw); err == nil || err.Error() != want {
		t.Fatalf("DecodeWorldFile with connections.json = %v, want %q", err, want)
	}
}
