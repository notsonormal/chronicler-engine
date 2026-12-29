package objectivecheck

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func Read(answer string, stoppedAtLimit bool, rawResponse string, asked []world.Objective) ([]story.CompletedObjective, error) {
	if stoppedAtLimit {
		return nil, &ports.ModelError{Kind: ports.ErrTooLong, RawResponse: rawResponse}
	}
	refuse := func(detail string) error {
		return &ports.ModelError{Kind: ports.ErrParse, ExpectedFormat: ports.ParseFormatObjectiveChecks, RawResponse: rawResponse, Detail: detail}
	}
	items, err := list(answer)
	if err != nil {
		return nil, refuse(err.Error())
	}
	var done []story.CompletedObjective
	for _, item := range items {
		object, ok := item.(map[string]any)
		if !ok {
			return nil, refuse("each list item must be a JSON object")
		}
		text, ok := object["key"].(string)
		if !ok {
			return nil, refuse("each list item must hold a string `key`")
		}
		key := ident.ObjectiveKey(text)
		if object["done"] != true ||
			!slices.ContainsFunc(asked, func(o world.Objective) bool { return o.Key == key }) ||
			slices.ContainsFunc(done, func(c story.CompletedObjective) bool { return c.Key == key }) {
			continue
		}
		quote, _ := object["quote"].(string)
		done = append(done, story.CompletedObjective{Key: key, Quote: strings.TrimSpace(quote)})
	}
	return done, nil
}

func list(answer string) ([]any, error) {
	candidates := []string{strings.TrimSpace(answer)}
	if fenced, ok := calls.JSONFence(answer); ok {
		candidates = append(candidates, fenced)
	}
	if inside, ok := calls.JSONArrayIn(answer); ok {
		candidates = append(candidates, inside)
	}
	last := errors.New("the answer contains no JSON list")
	for _, text := range candidates {
		var value any
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			last = err
			continue
		}
		if items, ok := value.([]any); ok {
			return items, nil
		}
		last = errors.New("expected a JSON array")
	}
	return nil, last
}
