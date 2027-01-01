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

// FormValues reads text inputs, textareas, and the text of any <p> element with class subClass;
// it ignores checkboxes, radios, and selects.
func FormValues(text, subClass string) (fields map[string]string, sub string, err error) {
	doc, err := html.Parse(strings.NewReader(text))
	if err != nil {
		return nil, "", err
	}
	fields = map[string]string{}
	var textContent func(*html.Node) string
	textContent = func(n *html.Node) string {
		if n.Type == html.TextNode {
			return n.Data
		}
		var b strings.Builder
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			b.WriteString(textContent(c))
		}
		return b.String()
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch n.Data {
			case "p":
				if subClass != "" {
					for _, attr := range n.Attr {
						if attr.Key == "class" && slices.Contains(strings.Fields(attr.Val), subClass) {
							sub = textContent(n)
						}
					}
				}
			case "input":
				var name, val string
				for _, attr := range n.Attr {
					switch attr.Key {
					case "name":
						name = attr.Val
					case "value":
						val = attr.Val
					}
				}
				if name != "" {
					fields[name] = val
				}
			case "textarea":
				for _, attr := range n.Attr {
					if attr.Key == "name" && attr.Val != "" {
						fields[attr.Val] = textContent(n)
						break
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return fields, sub, nil
}
