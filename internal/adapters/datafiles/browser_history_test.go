package datafiles_test

import (
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

func TestAHistoryWithinTheStorageLimitIsReadAndOneAboveItIsNot(t *testing.T) {
	t.Parallel()
	key := ident.WorldKey("a")
	name := world.CardSheet{Name: "Aria", Description: strings.Repeat("d", 1024)}
	back := world.Patch{Characters: map[ident.CharacterID]*world.CardSheet{"aria": &name}}
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	history := world.History{
		Newest: 2, EditedAt: at, LastStep: 1,
		Older: []world.Version{{Number: 1, At: at, Back: back}},
		Undo:  []world.Step{{ID: 1, At: at, Back: back}},
	}
	encoded, err := datafiles.EncodeBrowserStorageState(datafiles.BrowserStorageState{
		Histories: map[ident.WorldKey]world.History{key: history},
	})
	storetest.WantOK(t, "encode", err)
	need := world.HistoryBytes(key) + 2*world.RowBytes(back)
	got, err := datafiles.DecodeBrowserStorageState(encoded.Data, need)
	storetest.WantOK(t, "a history that takes the whole limit", err)
	if len(got.Histories[key].Older) != 1 || len(got.Histories[key].Undo) != 1 {
		t.Fatalf("history = %+v", got.Histories[key])
	}
	_, err = datafiles.DecodeBrowserStorageState(encoded.Data, need-1)
	storetest.WantErr(t, "one byte too many", err, errtext.ErrInvalidInput)
}
