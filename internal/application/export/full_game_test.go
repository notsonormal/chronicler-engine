package export_test

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"reflect"
	"testing"
	"time"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

//go:embed testdata/full_game.json
var fullGame []byte

// Every field of the records holds its own path, so the golden file shows where each one goes. A
// field that is lost, swapped or renamed changes the file.
func TestTheExportOfAFullGame(t *testing.T) {
	t.Parallel()
	var rec ports.GameRecords
	fillWithPaths("", reflect.ValueOf(&rec).Elem())
	message := &rec.Story[0]
	message.ActiveSwipeIndex, message.Swipes[0].Index = 0, 0
	rec.MemoryEntries[0].OwningMessageID, rec.MemoryEntries[0].OwningSwipeIndex = message.ID, 0
	*rec.CardChanges[0].OwningMessageID, *rec.CardChanges[0].OwningSwipeIndex = message.ID, 0
	rec.HistoryCuts[0].OwningMessageID, rec.HistoryCuts[0].OwningSwipeIndex = message.ID, 0
	chosen := rec.Game.Settings.Presets
	rec.Presets = make([]preset.Preset, 5)
	for i := range rec.Presets {
		fillWithPaths(fmt.Sprintf("Presets[%d]", i), reflect.ValueOf(&rec.Presets[i]).Elem())
	}
	rec.Presets[0].ID, rec.Presets[1].ID = chosen.System, chosen.Quantifier
	rec.Presets[2].ID, rec.Presets[3].ID = chosen.Impersonate, chosen.Options
	rec.Presets[4].ID = chosen.ObjectiveCheck

	_, raw := build(t, rec)
	var got bytes.Buffer
	if err := json.Indent(&got, raw, "", "  "); err != nil {
		t.Fatal(err)
	}
	got.WriteByte('\n')
	if !bytes.Equal(got.Bytes(), fullGame) {
		t.Fatalf("the export differs from testdata/full_game.json. When that is intended, put this text there and read the diff:\n%s", got.Bytes())
	}
}

func fillWithPaths(path string, v reflect.Value) {
	number := func() uint32 {
		h := fnv.New32a()
		_, _ = h.Write([]byte(path))
		return h.Sum32() % 10_000
	}
	switch target := v.Addr().Interface().(type) {
	case *time.Time:
		*target = time.Date(2026, 1, 1, 0, 0, int(number()), 0, time.UTC)
		return
	case *[]byte:
		*target = fmt.Appendf(nil, "%q", path)
		return
	case *any:
		*target = path
		return
	}
	switch v.Kind() { //nolint:exhaustive // the default names a kind that the records do not have yet
	case reflect.Struct:
		for i := range v.NumField() {
			name := v.Type().Field(i).Name
			if path != "" {
				name = path + "." + name
			}
			fillWithPaths(name, v.Field(i))
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fillWithPaths(path+"[0]", v.Index(0))
	case reflect.Map:
		key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fillWithPaths(path+".key", key)
		fillWithPaths(path+".value", value)
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(key, value)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fillWithPaths(path, v.Elem())
	case reflect.String:
		v.SetString(path)
	case reflect.Int, reflect.Int64:
		v.SetInt(int64(number()))
	case reflect.Float64:
		v.SetFloat(float64(number()))
	case reflect.Bool:
		v.SetBool(true)
	default:
		panic("fillWithPaths: no value for " + v.Type().String())
	}
}
