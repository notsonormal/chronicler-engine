package storylines_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/storylines"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// objectives reads "dinner < park plaza" as: dinner needs park and plaza.
func objectives(lines ...string) []world.Objective {
	var out []world.Objective
	for _, line := range lines {
		key, needs, _ := strings.Cut(line, " < ")
		o := world.Objective{Key: ident.ObjectiveKey(key)}
		for _, need := range strings.Fields(needs) {
			o.Needs = append(o.Needs, ident.ObjectiveKey(need))
		}
		out = append(out, o)
	}
	return out
}

func write(steps []storylines.Step) string {
	parts := make([]string, len(steps))
	for i, step := range steps {
		var branches []string
		for _, branch := range step.Fork {
			branches = append(branches, write(branch))
		}
		switch {
		case step.Fork != nil:
			parts[i] = "(" + strings.Join(branches, " | ") + ")"
		case step.After != nil:
			parts[i] = fmt.Sprintf("%s after%v", step.Objective, step.After)
		default:
			parts[i] = string(step.Objective)
		}
	}
	return strings.Join(parts, " > ")
}

func TestLinesReadInTheOrderOfPlay(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		in   []world.Objective
		want []string
	}{
		"no story": {},
		"one after another, also when the World lists them out of order": {
			objectives("c < b", "a", "b < a"), []string{"a > b > c"},
		},
		"branches that come together": {
			objectives("mall", "park < mall", "plaza < mall", "shop < plaza", "dinner < park shop", "night < dinner"),
			[]string{"mall > (park | plaza > shop) > dinner after[park shop] > night"},
		},
		"a branch that leads nowhere": {
			objectives("mall", "arcade < mall", "home < mall", "bed < home"), []string{"mall > (arcade | home > bed)"},
		},
		"several starts": {
			objectives("a", "b", "c < a b"), []string{"(a | b) > c after[a b]"},
		},
		"separate lines": {
			objectives("war", "love", "peace < war"), []string{"war > peace", "love"},
		},
		"a need that another need already waits for": {
			objectives("a", "b < a", "c < a b"), []string{"a > b > c"},
		},
		"a missing need, a need of itself and a circle": {
			objectives("a < gone a", "b < c", "c < b"), []string{"a", "c > b"},
		},
	} {
		var got []string
		for _, line := range storylines.Lines(c.in) {
			got = append(got, write(line.Steps))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%s: got %q, want %q", name, got, c.want)
		}
	}
}

func TestALineIsNamedAfterTheEndsOfItsLongestWay(t *testing.T) {
	t.Parallel()
	in := objectives("mall", "arcade < mall", "home < mall", "bed < home", "alone")
	lines := storylines.Lines(in)
	if len(lines) != 2 || lines[0].First != "mall" || lines[0].Last != "bed" || lines[0].Single || !lines[1].Single {
		t.Errorf("got %+v", lines)
	}
	if late := storylines.Lines(objectives("a", "b", "x < b", "c < a x"))[0]; late.First != "b" || late.Last != "c" {
		t.Errorf("the longest way goes from %s to %s, want from b to c", late.First, late.Last)
	}
	if got := storylines.Unneeded(in); len(got) != 1 || !got["arcade"] {
		t.Errorf("nothing waits for %v, want the arcade only", got)
	}
}

func TestBranchesStandSideBySideAndLinesNextToEachOther(t *testing.T) {
	t.Parallel()
	p := storylines.Draw(objectives("mall", "park < mall", "plaza < mall", "dinner < park plaza", "war", "peace < war", "alone"))
	want := []storylines.Box{
		{Objective: "mall", Column: 1, Row: 0},
		{Objective: "park", Column: 0, Row: 1},
		{Objective: "plaza", Column: 2, Row: 1},
		{Objective: "dinner", Column: 1, Row: 2},
		{Objective: "war", Column: 4, Row: 0},
		{Objective: "peace", Column: 4, Row: 1},
		{Objective: "alone", Column: 6, Row: 0},
	}
	if !slices.Equal(p.Boxes, want) || p.Columns != 8 || p.Rows != 3 {
		t.Errorf("got %+v", p)
	}
	if len(p.Links) != 5 {
		t.Errorf("links %+v", p.Links)
	}
}

func TestPropertyThePictureShowsEachObjectiveOnceAndEachLinkGoesDown(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(0, 14).Draw(rt, "objectives")
		in := make([]world.Objective, n)
		for i := range in {
			in[i].Key = ident.ObjectiveKey(fmt.Sprintf("o%d", i))
			for _, need := range rapid.SliceOfN(rapid.IntRange(0, n), 0, 3).Draw(rt, "needs") {
				in[i].Needs = append(in[i].Needs, ident.ObjectiveKey(fmt.Sprintf("o%d", need)))
			}
		}
		p := storylines.Draw(in)
		row := map[ident.ObjectiveKey]int{}
		type cell struct{ column, row int }
		taken := map[cell]ident.ObjectiveKey{}
		for _, box := range p.Boxes {
			if _, twice := row[box.Objective]; twice {
				rt.Fatalf("%s is drawn twice", box.Objective)
			}
			row[box.Objective] = box.Row
			if box.Column < 0 || box.Column+2 > p.Columns || box.Row < 0 || box.Row >= p.Rows {
				rt.Fatalf("%+v is outside of %d by %d", box, p.Columns, p.Rows)
			}
			for _, c := range []cell{{box.Column, box.Row}, {box.Column + 1, box.Row}} {
				if other, busy := taken[c]; busy {
					rt.Fatalf("%s covers %s", box.Objective, other)
				}
				taken[c] = box.Objective
			}
		}
		if len(p.Boxes) != n {
			rt.Fatalf("%d boxes for %d Objectives", len(p.Boxes), n)
		}
		for _, link := range p.Links {
			if row[link.From] >= row[link.To] {
				rt.Fatalf("%+v does not go down", link)
			}
		}
	})
}
