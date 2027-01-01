package bootstrap_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/sqlite"
	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/shippeddata"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func writeDataFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestShippedWorldDirectoryLoadsIntoSQLiteAndEditsAsCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dataDir := t.TempDir()

	writeDataFile(t, dataDir, "worlds/harbor_mystery/world.json", `{
  "id": "harbor_mystery",
  "name": "Harbor Mystery",
  "description": "Fog hangs over the old pier.",
  "narrative_perspective": "second",
  "map_file": "map.json",
  "characters_dir": "harbor_mystery",
  "scenarios": [
    {
      "id": "pier_arrival",
      "name": "Pier Arrival",
      "description": "You step onto the wet timber.",
      "starting_room_id": "pier",
      "text": "The bell tolls once.",
      "characters": ["captain"]
    }
  ]
}`)
	writeDataFile(t, dataDir, "worlds/harbor_mystery/map.json", `{
  "overworld": {
    "id": "harbor_mystery",
    "name": "Harbor Mystery",
    "regions": [
      {
        "id": "docks",
        "name": "The Docks",
        "rooms": [
          {
            "id": "pier",
            "name": "Old Pier",
            "description": "Salt-bleached planks.",
            "exits": {},
            "items": ["rope"]
          }
        ]
      }
    ]
  }
}`)
	writeDataFile(t, dataDir, "characters/harbor_mystery/captain.json", `{
  "id": "captain",
  "name": "Captain Mirek",
  "description": "Watches the lantern buoys.",
  "personality": "Guarded",
  "scenario": "",
  "secrets": "Hid the manifest.",
  "example_dialogue": "",
  "inventory": ["brass whistle"],
  "relationships": []
}`)
	writeDataFile(t, dataDir, "personas/harbor_mystery/inspector.json", `{
  "name": "Inspector Hale",
  "description": "Sent from the capital.",
  "personality": "Methodical",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": ["notebook"]
}`)
	writeDataFile(t, dataDir, "personas/drifter.json", `{
  "name": "Drifter",
  "description": "Travels light.",
  "personality": "Quiet",
  "scenario": "",
  "secrets": "",
  "example_dialogue": "",
  "inventory": []
}`)
	writeDataFile(t, dataDir, "prompt_presets/system/sys.json", `{
  "id": "sys_default",
  "name": "Default System",
  "preset_type": "System",
  "role": "Narrator",
  "instructions": "Write clearly.",
  "allowed_modes": ["novel", "interactive_fiction"],
  "is_default": true
}`)
	writeDataFile(t, dataDir, "settings.json", `{}`)
	shippeddata.WriteMockConnections(t, dataDir, "")

	shipped, err := datafiles.LoadShipped(os.DirFS(dataDir))
	if err != nil {
		t.Fatalf("LoadShipped: %v", err)
	}
	if len(shipped.Worlds) != 1 || len(shipped.Characters) != 1 || len(shipped.Personas) != 2 {
		t.Fatalf("loaded counts: worlds=%d chars=%d personas=%d", len(shipped.Worlds), len(shipped.Characters), len(shipped.Personas))
	}
	if shipped.Worlds[0].NarratorMode != world.ModeNovel || shipped.Worlds[0].Tense != world.TensePast {
		t.Fatalf("shipped world defaults missing: %+v", shipped.Worlds[0].WorldMeta)
	}

	dbPath := filepath.Join(t.TempDir(), "engine.db")
	store, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	worlds := catalogue.NewWorlds(store, storetest.NewClock(storetest.Now))
	loaded, err := worlds.Get(ctx, "harbor_mystery")
	if err != nil {
		t.Fatalf("catalogue.Get: %v", err)
	}
	if _, ok := loaded.Map.Room("pier"); !ok {
		t.Fatalf("pier room missing from map: %+v", loaded.Map)
	}
	updatedMeta := loaded.WorldMeta
	updatedMeta.Name = "Harbor Mystery (Edited)"
	updatedMeta.Description = "Fog hangs over the old pier at midnight."
	if err := worlds.Update(ctx, "harbor_mystery", updatedMeta); err != nil {
		t.Fatalf("catalogue.Update: %v", err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}

	reopened, err := sqlite.OpenSQLite(ctx, dbPath, ports.Options{Shipped: shipped})
	if err != nil {
		t.Fatalf("reopen OpenSQLite: %v", err)
	}
	defer func() { _ = reopened.Close() }()

	got, err := catalogue.NewWorlds(reopened, storetest.NewClock(storetest.Now)).Get(ctx, "harbor_mystery")
	if err != nil {
		t.Fatalf("reopened Get: %v", err)
	}
	if got.Name != "Harbor Mystery (Edited)" || got.Description != "Fog hangs over the old pier at midnight." {
		t.Fatalf("reopened world = %+v", got.WorldMeta)
	}
	if shipped.Worlds[0].Name != "Harbor Mystery" {
		t.Fatalf("shipped data was mutated: %q", shipped.Worlds[0].Name)
	}
	chars, err := reopened.Characters(ctx, "harbor_mystery")
	if err != nil || len(chars) != 1 || chars[0].ID != "captain" {
		t.Fatalf("reopened chars = (%+v, %v)", chars, err)
	}
	personas, err := reopened.Personas(ctx)
	if err != nil || len(personas) != 2 {
		t.Fatalf("reopened personas = (%+v, %v)", personas, err)
	}
}
