package prompt

import (
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

// Rewrite configures prompt assembly for a Rewrite Draft call.
type Rewrite struct {
	Of          story.DraftOf
	CurrentText string
	Chat        []story.ChatLine
}

func renderRewriteParts(rw Rewrite, vars preset.Vars) []Part {
	message := "a Narration"
	if rw.Of == story.DraftOfInput {
		message = "an Input of {{user}}, written as {{user}}"
	}
	task := vars.Render("Write a new text of the last Message of the story. That Message is " + message +
		". Keep what happens in it. Change only what the request asks for, and keep the rest word for word. " +
		"A request about the whole text, such as a new tone or style, may change every sentence.")
	lines := make([]string, len(rw.Chat))
	for i, line := range rw.Chat {
		if line.IsDraft {
			lines[i] = "<Draft>" + line.Text + "</Draft>"
		} else {
			lines[i] = "<Request>" + SanitizeForPrompt(line.Text) + "</Request>"
		}
	}
	return []Part{{
		Kind: PartRewrite,
		Item: string(rw.Of),
		Text: "<Rewrite>\n" + task +
			"\n<CurrentText>\n" + rw.CurrentText + "\n</CurrentText>\n<Chat>\n" +
			strings.Join(lines, "\n") +
			"\n</Chat>\nFollow the last Request. If a Draft comes before it, revise that Draft. " +
			"Answer with the new text only, with no title and no comment.\n</Rewrite>\n",
	}}
}
