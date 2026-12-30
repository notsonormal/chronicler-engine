package llm

import (
	"context"
	"regexp"
	"strings"
	"unicode"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

// Workarounds keeps which model needed a workaround out of the application layer.
type Workarounds struct {
	mergeIntoOneUserMessage bool
}

func WorkaroundsFor(conn settings.Connection) Workarounds {
	return Workarounds{
		mergeIntoOneUserMessage: conn.SingleUserMessage,
	}
}

// single_user_message merges prompts for models that accept only one user message.
func (w Workarounds) ShapePrompt(parts []ports.Message) []ports.Message {
	if !w.mergeIntoOneUserMessage {
		out := make([]ports.Message, len(parts))
		copy(out, parts)
		return out
	}
	return []ports.Message{mergeIntoOneUserMessage(parts)}
}

func mergeIntoOneUserMessage(parts []ports.Message) ports.Message {
	var texts []string
	for _, part := range parts {
		if part.Text == "" {
			continue
		}
		switch part.Role {
		case ports.RoleSystem:
			texts = append(texts, "[SYSTEM]\n"+part.Text)
		case ports.RoleAssistant:
			texts = append(texts, "[ASSISTANT]\n"+part.Text)
		case ports.RoleUser:
			texts = append(texts, part.Text)
		}
	}
	return ports.Message{Role: ports.RoleUser, Text: strings.Join(texts, "\n\n")}
}

// Recorded answer: deepseek-v4.1-flash emitted a literal </br> line-break tag in
// Narration prose (for example, "\"Read it.\"\n</br>"). Replacing each tag variant
// with a space keeps the result safe in both prose and JSON strings.
var lineBreakTag = regexp.MustCompile(`(?i)<\s*/?\s*br\s*/?\s*>`)

func CleanAnswer(text string) string {
	replaced := lineBreakTag.ReplaceAllString(text, " ")
	lines := strings.Split(replaced, "\n")
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		// Prevent leading-space narration paragraphs from rendering as Markdown code blocks.
		lines[i] = strings.TrimLeftFunc(line, unicode.IsSpace)
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

func WithWorkarounds(model ports.Model) ports.Model {
	return workaroundModel{model: model}
}

type workaroundModel struct {
	model ports.Model
}

func (w workaroundModel) Complete(ctx context.Context, req ports.ModelRequest) (ports.ModelReply, error) {
	req.Messages = WorkaroundsFor(req.Connection).ShapePrompt(req.Messages)
	reply, err := w.model.Complete(ctx, req)
	if err != nil {
		return reply, err
	}
	reply.Text = CleanAnswer(reply.Text)
	return reply, nil
}
