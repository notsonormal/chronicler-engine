// Package markdown turns story text into HTML: raw HTML shows as text, a link shows only
// for a web address, an image shows only in text that the World's author wrote, and a curly
// double quote becomes a `<q>` tag. Text from a model or a player can then not make the
// browser fetch an image or run a script.
package markdown

import (
	"bufio"
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/renderer/html"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Images int

const (
	// NoImages is for any text that is not the author's: no image shows, and not its alt text.
	NoImages Images = iota
	// AllImages is for the text of the World's author: every image shows, local or remote.
	AllImages
)

var (
	imagesKey = parser.NewContextKey()
	inlineKey = parser.NewContextKey()
)

var typographer = extension.NewTypographer(
	extension.WithTypographicSubstitutions(extension.TypographicSubstitutions{
		extension.LeftSingleQuote:  []byte("‘"),
		extension.RightSingleQuote: []byte("’"),
		extension.Apostrophe:       []byte("’"),
		extension.LeftDoubleQuote:  []byte("<q>"),
		extension.RightDoubleQuote: []byte("</q>"),
		extension.EnDash:           []byte("–"),
		extension.EmDash:           []byte("—"),
		extension.Ellipsis:         []byte("…"),
		extension.LeftAngleQuote:   []byte("&lt;&lt;"),
		extension.RightAngleQuote:  []byte("&gt;&gt;"),
	}),
)

var converter = goldmark.New(
	goldmark.WithExtensions(typographer),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(sanitizer{}, 100))),
	goldmark.WithRendererOptions(
		html.WithXHTML(),
		renderer.WithNodeRenderers(util.Prioritized(textRenderer{}, 100)),
	),
)

var inlineConverter = goldmark.New(
	goldmark.WithExtensions(typographer),
	goldmark.WithParserOptions(parser.WithASTTransformers(util.Prioritized(sanitizer{}, 100))),
	goldmark.WithRendererOptions(
		html.WithXHTML(),
		renderer.WithNodeRenderers(util.Prioritized(inlineRenderer{}, 100)),
	),
)

// ToHTML ends each block with a newline.
func ToHTML(source string, images Images) string {
	var out bytes.Buffer
	ctx := parser.NewContext()
	ctx.Set(imagesKey, images)
	if err := converter.Convert([]byte(source), &out, parser.WithContext(ctx)); err != nil {
		// goldmark fails only when a writer fails, and a buffer does not.
		panic("markdown: " + err.Error())
	}
	return out.String()
}

func ToInlineHTML(source string) string {
	var out bytes.Buffer
	ctx := parser.NewContext()
	ctx.Set(imagesKey, NoImages)
	ctx.Set(inlineKey, true)
	if err := inlineConverter.Convert([]byte(source), &out, parser.WithContext(ctx)); err != nil {
		panic("markdown: " + err.Error())
	}
	return strings.TrimSpace(out.String())
}

func isWebAddress(address []byte) bool {
	lower := strings.ToLower(string(address))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

type sanitizer struct{}

func (sanitizer) Transform(doc *ast.Document, reader text.Reader, pc parser.Context) {
	images, _ := pc.Get(imagesKey).(Images)
	inline, _ := pc.Get(inlineKey).(bool)
	var drop, unlink []ast.Node
	var paragraphs []*ast.Paragraph
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Image:
			if images == NoImages {
				drop = append(drop, n)
				return ast.WalkSkipChildren, nil
			}
		case *ast.Link:
			if inline || !isWebAddress(n.Destination) {
				unlink = append(unlink, n)
			}
		case *ast.Paragraph:
			paragraphs = append(paragraphs, n)
		}
		return ast.WalkContinue, nil
	})
	for _, n := range unlink {
		parent := n.Parent()
		for child := n.FirstChild(); child != nil; child = n.FirstChild() {
			n.RemoveChild(n, child)
			parent.InsertBefore(parent, n, child)
		}
		parent.RemoveChild(parent, n)
	}
	for _, n := range drop {
		n.Parent().RemoveChild(n.Parent(), n)
	}
	// An image that does not show leaves no empty paragraph and no dangling line break.
	for _, p := range paragraphs {
		for last := p.LastChild(); last != nil; last = p.LastChild() {
			t, ok := last.(*ast.Text)
			if !ok {
				break
			}
			t.SetSoftLineBreak(false)
			if t.Segment.Len() > 0 {
				break
			}
			p.RemoveChild(p, t)
		}
		if p.ChildCount() == 0 && p.Parent() != nil {
			p.Parent().RemoveChild(p.Parent(), p)
		}
	}
}

type textRenderer struct{}

func (textRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindText, renderText)
	reg.Register(ast.KindCodeSpan, renderCodeSpan)
	reg.Register(ast.KindCodeBlock, renderCodeBlock)
	reg.Register(ast.KindFencedCodeBlock, renderFencedCodeBlock)
	reg.Register(ast.KindRawHTML, renderRawHTML)
	reg.Register(ast.KindHTMLBlock, renderHTMLBlock)
	reg.Register(ast.KindAutoLink, renderAutoLink)
}

var plainEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")

func renderTextWithBreak(w util.BufWriter, source []byte, n ast.Node, entering bool, hardBreak string) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	t, ok := n.(*ast.Text)
	if !ok {
		return ast.WalkContinue, nil
	}
	value := t.Segment.Value(source)
	if t.IsRaw() {
		_, _ = w.WriteString(plainEscaper.Replace(string(value)))
	} else {
		// The default writer resolves backslash escapes and entities; its `&quot;` is a plain
		// quote in body text.
		var escaped bytes.Buffer
		buffered := bufio.NewWriter(&escaped)
		html.DefaultWriter.Write(buffered, value)
		_ = buffered.Flush()
		body := strings.ReplaceAll(escaped.String(), "&quot;", `"`)
		_, _ = w.WriteString(replaceCurlyQuotes(body))
	}
	switch {
	case t.HardLineBreak():
		_, _ = w.WriteString(hardBreak)
	case t.SoftLineBreak():
		_ = w.WriteByte('\n')
	}
	return ast.WalkContinue, nil
}

func renderText(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	return renderTextWithBreak(w, source, n, entering, "<br />\n")
}

func replaceCurlyQuotes(s string) string {
	return strings.NewReplacer("“", "<q>", "”", "</q>").Replace(s)
}

func renderRawHTML(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	raw, ok := n.(*ast.RawHTML)
	if !ok {
		return ast.WalkSkipChildren, nil
	}
	for i := 0; i < raw.Segments.Len(); i++ {
		segment := raw.Segments.At(i)
		_, _ = w.WriteString(plainEscaper.Replace(string(segment.Value(source))))
	}
	return ast.WalkSkipChildren, nil
}

func blockLines(source []byte, n ast.Node) string {
	lines := n.Lines()
	var all strings.Builder
	for i := 0; i < lines.Len(); i++ {
		segment := lines.At(i)
		all.Write(segment.Value(source))
	}
	return all.String()
}

func htmlBlockText(source []byte, n ast.Node) string {
	all := blockLines(source, n)
	if block, ok := n.(*ast.HTMLBlock); ok && block.HasClosure() {
		all += string(block.ClosureLine.Value(source))
	}
	return strings.TrimRight(plainEscaper.Replace(all), "\n")
}

func renderHTMLBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	_, _ = w.WriteString(htmlBlockText(source, n) + "\n")
	return ast.WalkSkipChildren, nil
}

func renderCodeSpan(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString("<code>")
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch node := c.(type) {
		case *ast.Text:
			text := string(node.Segment.Value(source))
			if strings.HasSuffix(text, "\n") {
				text = text[:len(text)-1] + " "
			}
			_, _ = w.WriteString(plainEscaper.Replace(text))
			if node.SoftLineBreak() {
				_ = w.WriteByte(' ')
			}
		case *ast.String:
			_, _ = w.WriteString(plainEscaper.Replace(string(node.Value)))
		}
	}
	_, _ = w.WriteString("</code>")
	return ast.WalkSkipChildren, nil
}

func renderCodeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString("<pre><code>")
	_, _ = w.WriteString(plainEscaper.Replace(blockLines(source, n)))
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

func renderFencedCodeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	block, ok := n.(*ast.FencedCodeBlock)
	if !ok {
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString("<pre><code")
	if lang := block.Language(source); len(lang) > 0 {
		_, _ = w.WriteString(` class="language-` + string(util.EscapeHTML(lang)) + `"`)
	}
	_, _ = w.WriteString(">")
	_, _ = w.WriteString(plainEscaper.Replace(blockLines(source, block)))
	_, _ = w.WriteString("</code></pre>\n")
	return ast.WalkSkipChildren, nil
}

func renderAutoLink(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	link, ok := n.(*ast.AutoLink)
	if !ok {
		return ast.WalkContinue, nil
	}
	url := link.URL(source)
	label := plainEscaper.Replace(string(link.Label(source)))
	if link.AutoLinkType == ast.AutoLinkURL && isWebAddress(url) {
		_, _ = w.WriteString(`<a href="` + string(util.EscapeHTML(util.URLEscape(url, false))) + `">` + label + `</a>`)
	} else {
		_, _ = w.WriteString(label)
	}
	return ast.WalkContinue, nil
}

type inlineRenderer struct{}

func (inlineRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindText, func(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
		return renderTextWithBreak(w, source, n, entering, " ")
	})
	reg.Register(ast.KindRawHTML, renderRawHTML)
	reg.Register(ast.KindCodeSpan, renderCodeSpan)
	reg.Register(ast.KindHTMLBlock, renderInlineHTMLBlock)
	reg.Register(ast.KindAutoLink, renderInlineAutoLink)
	reg.Register(ast.KindParagraph, renderInlineLeafBlock)
	reg.Register(ast.KindHeading, renderInlineLeafBlock)
	reg.Register(ast.KindTextBlock, renderInlineLeafBlock)
	reg.Register(ast.KindThematicBreak, renderInlineRule)
	reg.Register(ast.KindCodeBlock, renderInlineCodeBlock)
	reg.Register(ast.KindFencedCodeBlock, renderInlineCodeBlock)
	reg.Register(ast.KindBlockquote, renderInlineContainer)
	reg.Register(ast.KindList, renderInlineContainer)
	reg.Register(ast.KindListItem, renderInlineContainer)
}

func renderInlineLeafBlock(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_ = w.WriteByte(' ')
	}
	return ast.WalkContinue, nil
}

func renderInlineContainer(_ util.BufWriter, _ []byte, _ ast.Node, _ bool) (ast.WalkStatus, error) {
	return ast.WalkContinue, nil
}

func renderInlineRule(w util.BufWriter, _ []byte, _ ast.Node, entering bool) (ast.WalkStatus, error) {
	if entering {
		_ = w.WriteByte(' ')
	}
	return ast.WalkContinue, nil
}

func renderInlineCodeBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString(plainEscaper.Replace(strings.TrimRight(blockLines(source, n), "\n")) + " ")
	return ast.WalkSkipChildren, nil
}

func renderInlineHTMLBlock(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	_, _ = w.WriteString(htmlBlockText(source, n) + " ")
	return ast.WalkSkipChildren, nil
}

func renderInlineAutoLink(w util.BufWriter, source []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}
	if link, ok := n.(*ast.AutoLink); ok {
		_, _ = w.WriteString(plainEscaper.Replace(string(link.Label(source))))
	}
	return ast.WalkContinue, nil
}
