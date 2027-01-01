package worldeditor

import (
	"slices"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// HitGroup is the parts of one kind that have what the person looks for.
type HitGroup struct {
	Title string
	Hits  []Hit
}

// Hit is one found part. Before, Match and After are the words around the match, and are empty when
// the name has it.
type Hit struct {
	Ref    world.PartRef
	Name   string
	Before string
	Match  string
	After  string
}

// search finds query in the name and the written fields of every part. In each group the parts whose
// name has it come first.
func search(c world.Contents, query string) []HitGroup {
	var out []HitGroup
	w := c.World
	if hit, ok := find(query, world.PartRef{Kind: world.PartSettings}, w.Name,
		[]string{w.Description, w.StoryFrame, w.WritingStyle}); ok {
		hit.Name = "World settings"
		out = append(out, HitGroup{Title: "World", Hits: []Hit{hit}})
	}
	items := flatten(groups(c))
	for _, g := range partGroups {
		var named, written []Hit
		for _, item := range items {
			if item.Ref.Kind != g.kind {
				continue
			}
			page := partPage(c, item.Ref)
			hit, ok := find(query, item.Ref, page.Name, page.written())
			switch {
			case !ok:
			case hit.Match == "":
				named = append(named, hit)
			default:
				written = append(written, hit)
			}
		}
		if hits := slices.Concat(named, written); len(hits) > 0 {
			out = append(out, HitGroup{Title: g.title, Hits: hits})
		}
	}
	return out
}

func find(query string, part world.PartRef, name string, texts []string) (Hit, bool) {
	hit := Hit{Ref: part, Name: name}
	if _, _, _, ok := Match(name, query); ok {
		return hit, true
	}
	for _, text := range texts {
		if before, match, after, ok := Match(oneLine(text), query); ok {
			hit.Before, hit.Match, hit.After = before, match, after
			return hit, true
		}
	}
	return Hit{}, false
}

// written gives every text of the page that an author wrote.
func (p *PartPage) written() []string {
	var out []string
	if r := p.Room; r != nil {
		out = append(out, r.Description, r.Navigation)
	}
	if e := p.Event; e != nil {
		out = append(out, e.Text)
	}
	if s := p.Scenario; s != nil {
		out = append(out, s.Description, s.Text, s.Premise)
	}
	if c := p.Card; c != nil {
		out = append(out, c.Description, c.Personality, c.Scenario, c.ExampleDialogue, c.Secrets)
		out = append(out, c.Inventory...)
		if ch := c.Character; ch != nil {
			out = append(out, ch.Loading.Keys...)
			for _, r := range ch.Relationships {
				out = append(out, r.Text)
			}
		}
	}
	if l := p.Lore; l != nil {
		out = append(out, l.Text)
		out = append(out, l.Loading.Keys...)
	}
	return out
}
