package games

import (
	"testing"
	"time"
)

func TestSemanticEqualHandlesNilContainersTimesAndUnexportedFields(t *testing.T) {
	t.Parallel()

	type nested struct {
		Items []string
		Attrs map[string]int
	}
	if !semanticEqual(nested{}, nested{Items: []string{}, Attrs: map[string]int{}}) {
		t.Fatal("nil and empty slice/map should be equal")
	}
	if semanticEqual(nested{Items: []string{"a"}}, nested{Items: []string{}}) {
		t.Fatal("non-empty and empty slices should not be equal")
	}

	utc := time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC)
	plusTwo := utc.In(time.FixedZone("UTC+2", 2*3600))
	if !semanticEqual(utc, plusTwo) {
		t.Fatal("times representing the same instant in different locations should be equal")
	}
	if semanticEqual(utc, utc.Add(time.Second)) {
		t.Fatal("different instants should not be equal")
	}

	type withUnexported struct {
		Exported string
		count    int
		note     string
		when     time.Time
		fn       func()
	}
	a := withUnexported{Exported: "x", count: 1, note: "n", when: utc}
	b := withUnexported{Exported: "x", count: 1, note: "n", when: utc}
	if !semanticEqual(a, b) {
		t.Fatal("identical structs with unexported fields should be equal")
	}
	b.count = 2
	if semanticEqual(a, b) {
		t.Fatal("structs differing in unexported field should not be equal")
	}
	a.fn = func() {}
	b.count = 1
	b.fn = func() {}
	if semanticEqual(a, b) {
		t.Fatal("structs with non-nil unexported funcs should not panic and should not compare equal")
	}
}
