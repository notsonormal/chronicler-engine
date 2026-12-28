package world_test

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// A new field that holds a list, a map or a pointer fails this test until Clone copies it.
func TestACloneIsEqualAndSharesNothing(t *testing.T) {
	t.Parallel()
	var w world.World
	fill(reflect.ValueOf(&w).Elem())
	clone := w.Clone()
	if !reflect.DeepEqual(w, clone) {
		t.Fatalf("the clone differs:\n%+v\n%+v", w, clone)
	}
	assertNothingShared(t, "World", reflect.ValueOf(w), reflect.ValueOf(clone))

	var p world.Persona
	fill(reflect.ValueOf(&p).Elem())
	assertNothingShared(t, "Persona", reflect.ValueOf(p), reflect.ValueOf(p.Clone()))
}

func TestACloneTurnsAMissingListIntoAnEmptyOne(t *testing.T) {
	t.Parallel()
	w := world.World{WorldMeta: world.WorldMeta{Map: world.Map{Regions: []world.Region{{Rooms: []world.Room{{}}}}}}}.Clone()
	room := w.Map.Regions[0].Rooms[0]
	if w.Triggers == nil || w.GlobalRules == nil || w.Lorebook.Entries == nil || room.Exits == nil || room.Items == nil {
		t.Fatalf("nil list in %+v", w)
	}
	if w.Characters != nil {
		t.Fatalf("Characters = %v, want nil: they are not loaded", w.Characters)
	}
}

// fill sets every field of v to something that is not its zero value.
func fill(v reflect.Value) {
	switch v.Kind() { //nolint:exhaustive // the default names a kind that a World does not have yet
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i))
		}
	case reflect.Slice:
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0))
	case reflect.Map:
		key, value := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
		fill(key)
		fill(value)
		v.Set(reflect.MakeMap(v.Type()))
		v.SetMapIndex(key, value)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem())
	case reflect.String:
		v.SetString("x")
	case reflect.Int:
		v.SetInt(1)
	case reflect.Bool:
		v.SetBool(true)
	default:
		panic("fill: no value for " + v.Type().String())
	}
}

func assertNothingShared(t *testing.T, path string, a, b reflect.Value) {
	t.Helper()
	switch kind := a.Kind(); kind { //nolint:exhaustive // the other kinds hold no reference
	case reflect.Struct:
		for i := range a.NumField() {
			assertNothingShared(t, path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i))
		}
	case reflect.Slice, reflect.Map, reflect.Pointer:
		if a.Pointer() == b.Pointer() {
			t.Errorf("%s is shared with the clone", path)
		}
		if kind == reflect.Slice {
			for i := range a.Len() {
				assertNothingShared(t, path+"[]", a.Index(i), b.Index(i))
			}
		}
	}
}
