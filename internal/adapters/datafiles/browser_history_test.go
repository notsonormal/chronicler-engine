package datafiles_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

// stateWithHistory is a browser save whose history is the text that write gives, compressed.
func stateWithHistory(t *testing.T, write func(w io.Writer)) []byte {
	t.Helper()
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	write(zw)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(map[string]any{"schema_version": 1, "has_active": false, "history": packed.Bytes()})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func repeat(w io.Writer, n int, text string) {
	chunk := []byte(strings.Repeat(text, 1024))
	for range n / 1024 {
		_, _ = w.Write(chunk)
	}
}

// The memory is that of the whole process, so the bound leaves room for the tests that run beside
// this one. Each input would take more than that if it were decoded whole.
func TestACraftedHistoryIsRefusedBeforeItTakesMemory(t *testing.T) {
	t.Parallel()
	const limit = 64 * 1024
	const open = `[{"world_key":"a","newest":1,"edited_at":"2026-01-01T00:00:00Z","last_step":1,`
	row := `{"id":1,"at":"2026-01-01T00:00:00Z","patch":`
	for name, write := range map[string]func(io.Writer){
		"a row of very many empty objects": func(w io.Writer) {
			_, _ = io.WriteString(w, open+`"undo":[`+row+`{"scenarios":[`)
			repeat(w, 16<<20, "{},")
			_, _ = io.WriteString(w, `{}]}}]}]`)
		},
		"a row of very many nulls": func(w io.Writer) {
			_, _ = io.WriteString(w, open+`"undo":[`+row+`{"scenarios":[`)
			repeat(w, 16<<20, "null,")
			_, _ = io.WriteString(w, `null]}}]}]`)
		},
		"one endless text": func(w io.Writer) {
			_, _ = io.WriteString(w, open+`"undo":[`+row+`{"details":{"Description":"`)
			repeat(w, 256<<20, "a")
			_, _ = io.WriteString(w, `"}}}]}]`)
		},
		"very many rows": func(w io.Writer) {
			_, _ = io.WriteString(w, `[{"world_key":"a","newest":2000000,"versions":[`)
			for id := 1; id < 1<<20; id++ {
				_, _ = fmt.Fprintf(w, `{"id":%d,"at":"2026-01-01T00:00:00Z","patch":{}},`, id)
			}
			_, _ = io.WriteString(w, `]}]`)
		},
		"very many worlds": func(w io.Writer) {
			_, _ = io.WriteString(w, "[")
			repeat(w, 1<<20, `{"world_key":"a","newest":1},`)
			_, _ = io.WriteString(w, `{}]`)
		},
	} {
		raw := stateWithHistory(t, write)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		_, err := datafiles.DecodeBrowserStorageState(raw, limit)
		runtime.ReadMemStats(&after)
		if !errors.Is(err, errtext.ErrInvalidInput) {
			t.Errorf("%s: err = %v, want a refusal", name, err)
		}
		if taken := after.TotalAlloc - before.TotalAlloc; taken > 128<<20 {
			t.Errorf("%s: %d bytes of save took %d bytes of memory", name, len(raw), taken)
		}
	}
}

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
	need := 2 * world.RowBytes(back)
	got, err := datafiles.DecodeBrowserStorageState(encoded.Data, need)
	storetest.WantOK(t, "a history that takes the whole limit", err)
	if len(got.Histories[key].Older) != 1 || len(got.Histories[key].Undo) != 1 {
		t.Fatalf("history = %+v", got.Histories[key])
	}
	_, err = datafiles.DecodeBrowserStorageState(encoded.Data, need-1)
	storetest.WantErr(t, "one byte too many", err, errtext.ErrInvalidInput)
}
