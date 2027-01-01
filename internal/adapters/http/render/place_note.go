package render

import (
	"github.com/notsonormal/chronicler-engine/internal/application/worldeditor"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

// sentencePart is a piece of a sentence: words, or the name of a part with the link to its page.
type sentencePart struct {
	Text, Href string
}

// partHref leads to the page of a part. A Room and a Region are shown on the Map.
func partHref(key ident.WorldKey, ref world.PartRef) string {
	if ref.Kind == world.PartRoom || ref.Kind == world.PartRegion {
		return "#" + MapAddress(key, ref).String()
	}
	return "#" + PartAddress(key, ref).String()
}

func placeSentence(key ident.WorldKey, n worldeditor.PlaceNote) []sentencePart {
	if n.Place == nil {
		return []sentencePart{{Text: "The World does not say where the player is at “" + n.Objective + "”: neither it, its Events, a starting scenario nor an Objective that it needs names a Place."}}
	}
	named := func(p *worldeditor.NamedPart) sentencePart {
		return sentencePart{Text: p.Name, Href: partHref(key, p.Ref)}
	}
	out := []sentencePart{{Text: "“" + n.Objective + "” has no Place. The player is put in "}, named(n.Place)}
	switch {
	case n.Scenario != nil && n.Needed != nil:
		out = append(out, sentencePart{Text: ", where the starting scenario "}, named(n.Scenario), sentencePart{Text: " begins with "}, named(n.Needed),
			sentencePart{Text: ", which it needs."})
	case n.Scenario != nil:
		out = append(out, sentencePart{Text: ", where the starting scenario "}, named(n.Scenario), sentencePart{Text: " begins with it."})
	case n.Event != nil && n.Needed != nil:
		out = append(out, sentencePart{Text: ", where the Event "}, named(n.Event), sentencePart{Text: " of "}, named(n.Needed),
			sentencePart{Text: " happens, an Objective that it needs."})
	case n.Event != nil:
		out = append(out, sentencePart{Text: ", where its Event "}, named(n.Event), sentencePart{Text: " happens."})
	case n.Needed != nil:
		out = append(out, sentencePart{Text: ", the Place of "}, named(n.Needed), sentencePart{Text: ", which it needs."})
	default:
		out = append(out, sentencePart{Text: "."})
	}
	return out
}
