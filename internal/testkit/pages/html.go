package pages

import (
	"regexp"
	"strings"

	"golang.org/x/net/html"
)

// Token is one token of an HTML text.
type Token struct {
	html.Token
	// Raw is the source of the token.
	Raw  string
	Line int
}

// Attr is the value of an attribute, and whether the token has it.
func (t Token) Attr(name string) (string, bool) {
	for _, a := range t.Token.Attr {
		if a.Key == name {
			return a.Val, true
		}
	}
	return "", false
}

var templateComment = regexp.MustCompile(`(?s)\{\{-?\s*/\*.*?\*/\s*-?\}\}`)

// WithoutTemplateComments blanks the comments of a Go template and keeps the line numbers.
func WithoutTemplateComments(text string) string {
	return templateComment.ReplaceAllStringFunc(text, blankLines)
}

// Tokens reads HTML text without its template comments: the markup in them never reaches the
// page.
func Tokens(text string) []Token {
	z := html.NewTokenizer(strings.NewReader(WithoutTemplateComments(text)))
	var out []Token
	line := 1
	// The reader of a string cannot fail and the buffer has no limit, so the only error is the end.
	for z.Next() != html.ErrorToken {
		raw := string(z.Raw())
		out = append(out, Token{Token: z.Token(), Raw: raw, Line: line})
		line += strings.Count(raw, "\n")
	}
	return out
}
