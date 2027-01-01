package datafiles

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// fieldPath leads from the patch of a row to a list or a map in it.
type fieldPath struct {
	names []string
	typ   reflect.Type
}

// collections gives every list and map that the text of a patch can hold.
func collections(typ reflect.Type, names []string) []fieldPath {
	//nolint:exhaustive // the types of a patch use no other kind
	switch typ.Kind() {
	case reflect.Pointer:
		return collections(typ.Elem(), names)
	case reflect.Slice, reflect.Map:
		return append([]fieldPath{{names, typ}}, collections(typ.Elem(), append(slices.Clone(names), "[]"))...)
	case reflect.Struct:
		var out []fieldPath
		for i := range typ.NumField() {
			f := typ.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if !f.IsExported() || name == "-" || typ == reflect.TypeFor[time.Time]() {
				continue
			}
			inner := names
			if !f.Anonymous {
				inner = append(slices.Clone(names), name)
			}
			out = append(out, collections(f.Type, inner)...)
		}
		return out
	default:
		return nil
	}
}

func (p fieldPath) String() string { return strings.Join(p.names, ".") }

// around gives the text of a patch before and after the elements of the collection p.
func (p fieldPath) around(root reflect.Type) (open, closed string) {
	typ := root
	open, closed = "{", "}"
	step := func(name string) {
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		switch {
		case name != "[]":
			f, _ := fieldByJSONName(typ, name)
			typ = f
			open += `"` + name + `":`
		case typ.Kind() == reflect.Map:
			typ = typ.Elem()
			open += `"k":`
		default:
			typ = typ.Elem()
		}
		for typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
	}
	bracket := func() {
		//nolint:exhaustive // the types of a patch use no other kind
		switch typ.Kind() {
		case reflect.Slice:
			open, closed = open+"[", "]"+closed
		case reflect.Map, reflect.Struct:
			open, closed = open+"{", "}"+closed
		default:
		}
	}
	for _, name := range p.names {
		step(name)
		bracket()
	}
	return open, closed
}

func fieldByJSONName(typ reflect.Type, want string) (reflect.Type, bool) {
	for i := range typ.NumField() {
		f := typ.Field(i)
		if name, _, _ := strings.Cut(f.Tag.Get("json"), ","); name == want && !f.Anonymous {
			return f.Type, true
		}
		if f.Anonymous {
			if found, ok := fieldByJSONName(f.Type, want); ok {
				return found, true
			}
		}
	}
	return nil, false
}

// cheapest is the shortest text of the element i of a collection.
func (p fieldPath) cheapest(i int) string {
	elem := p.typ.Elem()
	for elem.Kind() == reflect.Pointer {
		elem = elem.Elem()
	}
	value := `""`
	switch {
	case p.typ.Elem().Kind() == reflect.Pointer && p.typ.Kind() == reflect.Map:
		value = "null"
	case elem.Kind() == reflect.Struct:
		value = "{}"
	}
	if p.typ.Kind() == reflect.Map {
		return fmt.Sprintf(`"%d":%s`, i, value)
	}
	return value
}

const (
	shapeHead = `[{"world_key":"a","newest":1,"last_step":1,"undo":[{"id":1,"at":"2026-01-01T00:00:00Z","patch":`
	shapeTail = `}]}]`
)

// hostileShapes gives texts of histories that hold far more than their bytes say.
func hostileShapes() map[string]func(w *bufferedText) {
	const many = 2 << 20
	shapes := map[string]func(w *bufferedText){}
	root := reflect.TypeFor[browserStoragePatchDTO]()
	for _, p := range collections(root, nil) {
		shapes["a row of very many of "+p.String()] = func(w *bufferedText) {
			open, closed := p.around(root)
			w.text(shapeHead + open)
			for i := range many {
				w.text(p.cheapest(i) + ",")
			}
			w.text(p.cheapest(many) + closed + shapeTail)
		}
	}
	repeated := func(head, element, tail string, n int) func(w *bufferedText) {
		return func(w *bufferedText) {
			w.text(head)
			chunk := strings.Repeat(element, 1024)
			for range n / 1024 {
				w.text(chunk)
			}
			w.text(tail)
		}
	}
	row := shapeHead
	shapes["a row of very many nulls"] = repeated(row+`{"scenarios":[`, "null,", "null]}"+shapeTail, many)
	shapes["a row that gives one list very often"] = repeated(row+`{`, `"scenarios":[{}],`, `"map":{}}`+shapeTail, many)
	shapes["very many worlds without rows"] = func(w *bufferedText) {
		w.text("[")
		for i := range many {
			w.text(fmt.Sprintf(`{"world_key":"%d","newest":1},`, i))
		}
		w.text(`{"world_key":"z","newest":1}]`)
	}
	shapes["very many rows"] = func(w *bufferedText) {
		w.text(fmt.Sprintf(`[{"world_key":"a","newest":%d,"versions":[`, many+1))
		for i := 1; i < many; i++ {
			w.text(fmt.Sprintf(`{"id":%d,"patch":{}},`, i))
		}
		w.text(fmt.Sprintf(`{"id":%d,"patch":{}}]}]`, many))
	}
	endless := 96 << 20
	shapes["one endless text"] = repeated(row+`{"details":{"story_frame":"`, "a", `"}}`+shapeTail, endless)
	shapes["one endless text of escapes"] = repeated(row+`{"details":{"story_frame":"`, `\u0001`, `"}}`+shapeTail, endless/6)
	shapes["one endless key"] = repeated(row+`{"characters":{"`, "a", `":null}}`+shapeTail, endless)
	shapes["one endless field name"] = repeated(`[{"`, "a", `":1}]`, endless)
	shapes["one endless number"] = repeated(`[{"newest":`, "1", `}]`, endless)
	shapes["endless space"] = repeated(`[`, " ", `]`, endless)
	shapes["endless nested lists"] = repeated(`[{"newest":`, "[", ``, many)
	return shapes
}

// bufferedText writes a long text in few calls.
type bufferedText struct {
	dst io.Writer
	buf []byte
}

func (w *bufferedText) text(s string) {
	w.buf = append(w.buf, s...)
	if len(w.buf) >= 1<<16 {
		w.flush()
	}
}

func (w *bufferedText) flush() {
	// The reader may stop before the end; what it did not take does not matter.
	_, _ = w.dst.Write(w.buf)
	w.buf = w.buf[:0]
}

var hostileShape = flag.String("hostile-shape", "", "the shape that a run of this test binary reads")

const (
	shapeLimit = 1 << 20
	// shapeMemory is the most that reading a shape may allocate. A shape that is decoded as it is
	// takes many times this.
	shapeMemory = 48 << 20
)

// Each shape is read in a process of its own, so that the count of the memory is its own.
func TestAHostileHistoryIsRefusedBeforeItTakesMemory(t *testing.T) {
	t.Parallel()
	shapes := hostileShapes()
	if name := *hostileShape; name != "" {
		readHostileShape(t, shapes[name])
		return
	}
	for name := range shapes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			cmd := exec.CommandContext(t.Context(), os.Args[0],
				"-test.run=^TestAHostileHistoryIsRefusedBeforeItTakesMemory$", "-hostile-shape="+name)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v\n%s", err, out)
			}
		})
	}
}

func readHostileShape(t *testing.T, write func(w *bufferedText)) {
	t.Helper()
	var packed bytes.Buffer
	zw, err := gzip.NewWriterLevel(&packed, gzip.BestSpeed)
	if err != nil {
		t.Fatal(err)
	}
	w := &bufferedText{dst: zw}
	write(w)
	w.flush()
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	raw := packed.Bytes()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	_, err = decodeHistories(raw, shapeLimit)
	runtime.ReadMemStats(&after)
	if !errors.Is(err, errtext.ErrInvalidInput) {
		t.Errorf("err = %v, want a refusal", err)
	}
	if taken := after.TotalAlloc - before.TotalAlloc; taken > shapeMemory {
		t.Errorf("%d bytes of history took %d bytes of memory", len(raw), taken)
	}
}

// filler makes values of the types of a patch. pick gives a number below its argument.
type filler struct {
	pick func(n int) int
	text func() string
}

func (f filler) fill(v reflect.Value) {
	//nolint:exhaustive // the types of a patch use no other kind
	switch v.Kind() {
	case reflect.Pointer:
		if f.pick(4) > 0 {
			v.Set(reflect.New(v.Type().Elem()))
			f.fill(v.Elem())
		}
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if field.IsExported() && field.Tag.Get("json") != "-" {
				f.fill(v.Field(i))
			}
		}
	case reflect.Slice:
		n := f.pick(4)
		v.Set(reflect.MakeSlice(v.Type(), n, n))
		for i := range n {
			f.fill(v.Index(i))
		}
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		for range f.pick(4) {
			key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			f.fill(key)
			f.fill(value)
			v.SetMapIndex(key, value)
		}
	case reflect.String:
		v.SetString(f.text())
	case reflect.Bool:
		v.SetBool(f.pick(2) == 1)
	case reflect.Int:
		v.SetInt(int64(f.pick(1000)) - 500)
	default:
		panic("no filler for " + v.Kind().String())
	}
}

// wantOpensAtItsCharge saves histories and reads them with a storage limit of just what they take.
func wantOpensAtItsCharge(t interface{ Fatalf(string, ...any) }, histories map[ident.WorldKey]world.History) {
	var charge int64
	for key, h := range histories {
		charge += world.HistoryBytes(key)
		for _, v := range h.Older {
			charge += world.RowBytes(v.Back)
		}
		for _, s := range slices.Concat(h.Undo, h.Redo) {
			charge += world.RowBytes(s.Back)
		}
	}
	raw, err := encodeHistories(histories)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := decodeHistories(raw, charge)
	if err != nil {
		t.Fatalf("a history of %d bytes does not open with that limit: %v", charge, err)
	}
	again, err := encodeHistories(got)
	if err != nil {
		t.Fatalf("encode again: %v", err)
	}
	if !bytes.Equal(unpacked(t, raw), unpacked(t, again)) {
		t.Fatalf("the history reads back differently")
	}
}

func unpacked(t interface{ Fatalf(string, ...any) }, raw []byte) []byte {
	zr, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	out, err := io.ReadAll(zr)
	if err != nil {
		t.Fatalf("gzip: %v", err)
	}
	return out
}

// oneStep is a history that holds back as its one Undo step.
func oneStep(back world.Patch) map[ident.WorldKey]world.History {
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return map[ident.WorldKey]world.History{"a": {
		Newest: 1, EditedAt: at, LastStep: 1, Undo: []world.Step{{ID: 1, At: at, Back: back}},
	}}
}

// Elements with every field given and next to no text are those that the charge of a record covers
// least well.
func TestAHistoryOfTheEmptiestRecordsOpensWithinItsOwnCharge(t *testing.T) {
	t.Parallel()
	const many = 300
	root := reflect.TypeFor[browserStoragePatchDTO]()
	for _, p := range collections(root, nil) {
		open, closed := p.around(root)
		elements := make([]string, many)
		for i := range elements {
			element := reflect.New(p.typ.Elem()).Elem()
			emptiest(element)
			raw, err := json.Marshal(element.Interface())
			if err != nil {
				t.Fatal(err)
			}
			if p.typ.Kind() == reflect.Map {
				raw = fmt.Appendf(nil, `"%d":%s`, i, raw)
			}
			elements[i] = string(raw)
		}
		var patch browserStoragePatchDTO
		if err := json.Unmarshal([]byte(open+strings.Join(elements, ",")+closed), &patch); err != nil {
			t.Fatalf("%s: %v", p, err)
		}
		t.Run(p.String(), func(t *testing.T) {
			t.Parallel()
			wantOpensAtItsCharge(t, oneStep(patch.patch()))
		})
	}
}

// emptiest sets every field, with lists and maps that are there and hold nothing, and texts of one
// byte.
func emptiest(v reflect.Value) {
	//nolint:exhaustive // the types of a patch use no other kind
	switch v.Kind() {
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		emptiest(v.Elem())
	case reflect.Struct:
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if field.IsExported() && field.Tag.Get("json") != "-" {
				emptiest(v.Field(i))
			}
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 0, 0))
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int:
		v.SetInt(1)
	default:
		panic("no value for " + v.Kind().String())
	}
}

func TestRapidEveryHistoryOpensWithinItsOwnCharge(t *testing.T) {
	t.Parallel()
	// Characters that the text of a save writes longer than they are, or with a meaning of their own.
	odd := []string{"a", "\x00", "\x01", "\x1f", "\n", `"`, `\`, "{", "[", ",", ":", "}", "<", "&", "é", "\u2028", "😀", " "}
	rapid.Check(t, func(rt *rapid.T) {
		f := filler{
			pick: func(n int) int { return rapid.IntRange(0, n-1).Draw(rt, "pick") },
			text: func() string {
				unit := strings.Join(rapid.SliceOfN(rapid.SampledFrom(odd), 0, 4).Draw(rt, "unit"), "")
				return strings.Repeat(unit, rapid.SampledFrom([]int{1, 2, 9, 40, 500}).Draw(rt, "times"))
			},
		}
		patch := func() world.Patch {
			var dto browserStoragePatchDTO
			f.fill(reflect.ValueOf(&dto).Elem())
			return dto.patch()
		}
		at := time.Date(2026, 1, 1, 0, 0, 0, 123456789, time.UTC)
		histories := map[ident.WorldKey]world.History{}
		for range rapid.IntRange(1, 3).Draw(rt, "worlds") {
			h := world.History{Newest: 100, EditedAt: at, LastStep: 100}
			for i := range rapid.IntRange(0, 3).Draw(rt, "versions") {
				h.Older = append(h.Older, world.Version{Number: i + 1, At: at, Back: patch()})
			}
			for i := range rapid.IntRange(0, 2).Draw(rt, "steps") {
				h.Undo = append(h.Undo, world.Step{ID: i + 1, At: at, Back: patch()})
			}
			histories[ident.WorldKey(f.text()+"w")] = h
		}
		wantOpensAtItsCharge(rt, histories)
	})
}

// A control character takes six bytes of the text of a save.
func TestAHistoryOfControlCharactersOpensWithinItsOwnCharge(t *testing.T) {
	t.Parallel()
	wantOpensAtItsCharge(t, oneStep(world.Patch{Details: &world.WorldMeta{Description: strings.Repeat("\x01", 1<<20)}}))
}

// The text of a save that fills the storage limit with control characters is far longer than the
// limit. No other bound than that on what it charges may refuse it.
func TestALongTextOfASaveIsReadWhenItsChargeFits(t *testing.T) {
	t.Parallel()
	const limit = 32 << 20
	escape := `\u0001`
	text := io.MultiReader(strings.NewReader(`["`), &repeated{text: escape, left: limit}, strings.NewReader(`"]`))
	n, err := io.Copy(io.Discard, newBoundedText(text, limit))
	if err != nil || n != int64(len(escape))*limit+4 {
		t.Fatalf("read %d bytes, err %v", n, err)
	}
}

// repeated gives text, left times.
type repeated struct {
	text      string
	left, pos int
}

func (r *repeated) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) && r.left > 0 {
		c := copy(p[n:], r.text[r.pos:])
		n, r.pos = n+c, r.pos+c
		if r.pos == len(r.text) {
			r.pos, r.left = 0, r.left-1
		}
	}
	if n == 0 {
		return 0, io.EOF
	}
	return n, nil
}
