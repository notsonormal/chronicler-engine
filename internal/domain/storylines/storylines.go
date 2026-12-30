// Package storylines works out the order and the picture of the Objectives of a World from what
// they need. It knows no pixels, markup or storage.
package storylines

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// Line is a set of Objectives that needs tie together.
type Line struct {
	Steps []Step
	// First and Last are the two ends of the longest way through the Line.
	First, Last ident.ObjectiveKey
	// Single marks an Objective that nothing ties to another.
	Single bool
}

// Step is one Objective, or a Fork of branches that open at the same time.
type Step struct {
	Objective ident.ObjectiveKey
	// After are the Objectives of several branches that this one waits for.
	After []ident.ObjectiveKey
	Fork  [][]Step
}

// Picture places each Objective on a grid. A box is two columns wide.
type Picture struct {
	Columns, Rows int
	Boxes         []Box
	Links         []Link
}

type Box struct {
	Objective   ident.ObjectiveKey
	Column, Row int
}

type Link struct{ From, To ident.ObjectiveKey }

type graph struct {
	// order lists each Objective after what it needs.
	order []ident.ObjectiveKey
	// needs leaves out a need that another need already waits for, a need that the World lacks,
	// and a need that closes a circle.
	needs map[ident.ObjectiveKey][]ident.ObjectiveKey
	// longest is the number of Objectives on the longest way to this one.
	longest map[ident.ObjectiveKey]int
}

// Lines returns the separate story lines in the order of the World.
func Lines(objectives []world.Objective) []Line {
	return newGraph(objectives).lines()
}

// Unneeded returns the Objectives that nothing waits for, although their Line goes on elsewhere.
func Unneeded(objectives []world.Objective) map[ident.ObjectiveKey]bool {
	g := newGraph(objectives)
	needed := map[ident.ObjectiveKey]bool{}
	for _, needs := range g.needs {
		for _, need := range needs {
			needed[need] = true
		}
	}
	out := map[ident.ObjectiveKey]bool{}
	for _, line := range g.lines() {
		for _, key := range keysOf(line.Steps) {
			if !needed[key] && g.longest[key] < g.longest[line.Last] {
				out[key] = true
			}
		}
	}
	return out
}

// Draw puts each Line beside the one before it, and the single Objectives in columns at the end.
func Draw(objectives []world.Objective) Picture {
	g := newGraph(objectives)
	var p Picture
	var single []ident.ObjectiveKey
	for _, line := range g.lines() {
		if line.Single {
			single = append(single, line.First)
			continue
		}
		width, height := size(line.Steps)
		p.put(line.Steps, p.Columns, 0, width)
		p.Columns += width
		p.Rows = max(p.Rows, height)
	}
	const fewestRows = 4
	rows := max(p.Rows, fewestRows)
	left := p.Columns
	for i, key := range single {
		box := Box{Objective: key, Column: left + 2*(i/rows), Row: i % rows}
		p.Boxes = append(p.Boxes, box)
		p.Columns = max(p.Columns, box.Column+2)
		p.Rows = max(p.Rows, box.Row+1)
	}
	for _, key := range g.order {
		for _, need := range g.needs[key] {
			p.Links = append(p.Links, Link{From: need, To: key})
		}
	}
	return p
}

func (p *Picture) put(steps []Step, column, row, width int) {
	for _, step := range steps {
		if step.Fork == nil {
			p.Boxes = append(p.Boxes, Box{Objective: step.Objective, Column: column + (width-2)/2, Row: row})
			row++
			continue
		}
		forkWidth, height := forkSize(step.Fork)
		at := column + (width-forkWidth)/2
		for _, branch := range step.Fork {
			w, _ := size(branch)
			p.put(branch, at, row, w)
			at += w
		}
		row += height
	}
}

func size(steps []Step) (width, height int) {
	width = 2
	for _, step := range steps {
		w, h := 2, 1
		if step.Fork != nil {
			w, h = forkSize(step.Fork)
		}
		width, height = max(width, w), height+h
	}
	return width, height
}

func forkSize(fork [][]Step) (width, height int) {
	for _, branch := range fork {
		w, h := size(branch)
		width, height = width+w, max(height, h)
	}
	return width, height
}

func newGraph(objectives []world.Objective) graph {
	g := graph{needs: map[ident.ObjectiveKey][]ident.ObjectiveKey{}, longest: map[ident.ObjectiveKey]int{}}
	byKey := make(map[ident.ObjectiveKey]world.Objective, len(objectives))
	for _, o := range objectives {
		byKey[o.Key] = o
	}
	seen := map[ident.ObjectiveKey]bool{}
	before := map[ident.ObjectiveKey]map[ident.ObjectiveKey]bool{}
	var visit func(o world.Objective)
	visit = func(o world.Objective) {
		if seen[o.Key] {
			return
		}
		seen[o.Key] = true
		for _, need := range o.Needs {
			if needed, known := byKey[need]; known {
				visit(needed)
			}
		}
		before[o.Key] = map[ident.ObjectiveKey]bool{}
		var kept []ident.ObjectiveKey
		for _, need := range o.Needs {
			if before[need] == nil || need == o.Key || slices.Contains(kept, need) {
				continue
			}
			kept = append(kept, need)
			before[o.Key][need] = true
			for key := range before[need] {
				before[o.Key][key] = true
			}
		}
		for _, need := range kept {
			implied := slices.ContainsFunc(kept, func(other ident.ObjectiveKey) bool { return before[other][need] })
			if !implied {
				g.needs[o.Key] = append(g.needs[o.Key], need)
				g.longest[o.Key] = max(g.longest[o.Key], g.longest[need])
			}
		}
		g.longest[o.Key]++
		g.order = append(g.order, o.Key)
	}
	for _, o := range objectives {
		visit(o)
	}
	return g
}

func (g graph) lines() []Line {
	group := map[ident.ObjectiveKey]int{}
	for i, key := range g.order {
		group[key] = i
		for _, need := range g.needs[key] {
			from, to := group[need], group[key]
			for k, at := range group {
				if at == from {
					group[k] = to
				}
			}
		}
	}
	follows := g.follows()
	var lines []Line
	done := map[int]bool{}
	for _, key := range g.order {
		id := group[key]
		if done[id] {
			continue
		}
		done[id] = true
		line := Line{First: key, Last: key}
		var starts []ident.ObjectiveKey
		members := 0
		for _, k := range g.order {
			if group[k] != id {
				continue
			}
			members++
			if follows[k] == "" {
				starts = append(starts, k)
			}
			if g.longest[k] > g.longest[line.Last] {
				line.Last = k
			}
		}
		line.Single = members == 1
		line.First = line.Last
		for len(g.needs[line.First]) > 0 {
			line.First = slices.MaxFunc(g.needs[line.First], func(a, b ident.ObjectiveKey) int { return g.longest[a] - g.longest[b] })
		}
		line.Steps = g.steps(follows, starts, "")
		lines = append(lines, line)
	}
	return lines
}

// follows names, for each Objective, the last one that every way to it goes through. It is empty
// for one that a player can reach without any single Objective in common.
func (g graph) follows() map[ident.ObjectiveKey]ident.ObjectiveKey {
	above := map[ident.ObjectiveKey]ident.ObjectiveKey{}
	depth := map[ident.ObjectiveKey]int{"": 0}
	for _, key := range g.order {
		var common ident.ObjectiveKey
		for i, need := range g.needs[key] {
			if i == 0 {
				common = need
				continue
			}
			for common != need {
				if depth[common] >= depth[need] {
					common = above[common]
				} else {
					need = above[need]
				}
			}
		}
		above[key], depth[key] = common, depth[common]+1
	}
	return above
}

// steps orders the Objectives of list, which all follow from: first those that open as soon as
// from has ended, then each one that waits for several branches.
func (g graph) steps(follows map[ident.ObjectiveKey]ident.ObjectiveKey, list []ident.ObjectiveKey, from ident.ObjectiveKey) []Step {
	next := func(key ident.ObjectiveKey) []Step {
		var after []ident.ObjectiveKey
		for _, k := range g.order {
			if follows[k] == key {
				after = append(after, k)
			}
		}
		return g.steps(follows, after, key)
	}
	var branches [][]Step
	var joins []Step
	for _, key := range list {
		opens := !slices.ContainsFunc(g.needs[key], func(need ident.ObjectiveKey) bool { return need != from })
		if opens {
			branches = append(branches, append([]Step{{Objective: key}}, next(key)...))
			continue
		}
		joins = append(joins, Step{Objective: key, After: g.needs[key]})
		joins = append(joins, next(key)...)
	}
	switch len(branches) {
	case 0:
		return joins
	case 1:
		return append(branches[0], joins...)
	default:
		return append([]Step{{Fork: branches}}, joins...)
	}
}

func keysOf(steps []Step) []ident.ObjectiveKey {
	var keys []ident.ObjectiveKey
	for _, step := range steps {
		if step.Fork == nil {
			keys = append(keys, step.Objective)
		}
		for _, branch := range step.Fork {
			keys = append(keys, keysOf(branch)...)
		}
	}
	return keys
}
