package pages

import (
	"slices"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type Element struct {
	Tag    string
	Attrs  map[string]string
	Parent *Element // nil at the top
}

func (e *Element) HasClass(name string) bool {
	return slices.Contains(strings.Fields(e.Attrs["class"]), name)
}

// Elements gives the elements of rendered HTML in document order. The content of a template
// element has that element as its parent.
func Elements(text string) ([]*Element, error) {
	nodes, err := html.ParseFragment(strings.NewReader(text), &html.Node{Type: html.ElementNode, Data: "body", DataAtom: atom.Body})
	if err != nil {
		return nil, err
	}
	var out []*Element
	var visit func(n *html.Node, parent *Element)
	visit = func(n *html.Node, parent *Element) {
		if n.Type == html.ElementNode {
			e := &Element{Tag: n.Data, Attrs: map[string]string{}, Parent: parent}
			for _, a := range n.Attr {
				e.Attrs[a.Key] = a.Val
			}
			out = append(out, e)
			parent = e
		}
		for c := range n.ChildNodes() {
			visit(c, parent)
		}
	}
	for _, n := range nodes {
		visit(n, nil)
	}
	return out, nil
}
