package render

import (
	"html"
	"html/template"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/markdown"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func renderMessageHTML(text string, showsImages bool, speakerParts []views.SpeakerPart) template.HTML {
	images := markdown.NoImages
	if showsImages {
		images = markdown.AllImages
	}
	if len(speakerParts) == 0 {
		return template.HTML(markdown.ToHTML(text, images)) // the converter escapes raw HTML
	}
	var b strings.Builder
	for _, part := range speakerParts {
		if part.IsNarration {
			rendered := markdown.ToHTML(part.Narration, images) // the converter escapes raw HTML
			if rendered == "" {
				continue
			}
			b.WriteString(`<div class="speaker-narration">`)
			b.WriteString(rendered)
			b.WriteString(`</div>`)
			continue
		}
		writeSpeakerRun(&b, part)
	}
	return template.HTML(b.String())
}

func writeSpeakerRun(b *strings.Builder, part views.SpeakerPart) {
	hasAvatar := part.ImageURL != ""
	for idx, line := range part.Lines {
		b.WriteString(`<div class="speaker-line`)
		if !hasAvatar {
			b.WriteString(` no-avatar`)
		} else if idx > 0 {
			b.WriteString(` is-continuation`)
		}
		b.WriteByte('"')
		if part.Colour != "" {
			b.WriteString(` style="--speaker-color: `)
			b.WriteString(html.EscapeString(part.Colour))
			b.WriteByte('"')
		}
		b.WriteByte('>')

		if hasAvatar {
			if idx == 0 {
				b.WriteString(`<span class="avatar-slot"><img class="avatar round" src="`)
				b.WriteString(html.EscapeString(part.ImageURL))
				b.WriteString(`" alt="`)
				b.WriteString(html.EscapeString(part.SpeakerName + " portrait"))
				b.WriteString(`"></span>`)
			} else {
				b.WriteString(`<span class="avatar-slot is-empty" aria-hidden="true"></span>`)
			}
		}

		b.WriteString(`<div class="line-body">`)
		writeLinePieces(b, part.SpeakerName, line.Pieces)
		b.WriteString(`</div></div>`)
	}
}

func writeLinePieces(b *strings.Builder, speakerName string, pieces []story.LinePiece) {
	inSpeechLine := false
	wroteLabel := false
	needSpace := false

	closeSpeechLine := func() {
		if inSpeechLine {
			b.WriteString(`</div>`)
			inSpeechLine = false
			needSpace = false
		}
	}

	for _, piece := range pieces {
		if piece.Kind == story.PieceInnerThought {
			closeSpeechLine()
			b.WriteString(`<div class="thought-box"><div class="thought-text">`)
			b.WriteString(html.EscapeString(piece.Text))
			b.WriteString(`</div></div>`)
			continue
		}
		if !inSpeechLine {
			b.WriteString(`<div class="speech-line">`)
			inSpeechLine = true
			needSpace = false
			if !wroteLabel {
				b.WriteString(`<span class="speaker-label">`)
				b.WriteString(html.EscapeString(speakerName))
				b.WriteString(`:</span>`)
				wroteLabel = true
				needSpace = true
			}
		}
		if needSpace {
			b.WriteByte(' ')
		}
		cls := "action"
		if piece.Kind == story.PieceSpeech {
			cls = "speech"
		}
		b.WriteString(`<span class="`)
		b.WriteString(cls)
		b.WriteString(`">`)
		b.WriteString(html.EscapeString(piece.Text))
		b.WriteString(`</span>`)
		needSpace = true
	}
	closeSpeechLine()
}
