package views

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/application/calls"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

const (
	llmTimeLayout      = "15:04:05"
	maxErrorPreviewLen = 120
)

// UnpromptedEntry describes one keyed World or Character entry named in a Narration without
// being loaded in its prompt.
type UnpromptedEntry struct {
	Kind      string
	KindLabel string
	Key       string
	Name      string
}

// SentPart is one message from a recorded LLM request payload.
type SentPart struct {
	RoleLabel string
	Text      string
}

// LLMMessageRow is one header card in the `llm-messages` screen part.
type LLMMessageRow struct {
	ID                int64
	RoleName          string
	CallKind          string
	BackendName       string
	ModelName         string
	Timestamp         string
	ErrorSummary      string
	UnpromptedEntries []UnpromptedEntry
}

// LLMMessageRecord is the read-only detail dialog for one recorded LLM call.
type LLMMessageRecord struct {
	RoleName          string
	CallKind          string
	BackendName       string
	ModelName         string
	Timestamp         string
	SentParts         []SentPart
	ParsedResponse    string
	ErrorMessage      string
	UnpromptedEntries []UnpromptedEntry
	RawRequestJSON    string
	RawResponseJSON   string
}

// LLMMessagesPanel is the read model of the `llm-messages` screen part.
type LLMMessagesPanel struct {
	GameOptions        []ChoiceOption
	Messages           []LLMMessageRow
	StopStoringPrompts bool
}

// LLMMessages builds the read model of the `llm-messages` screen part.
func (r *Reader) LLMMessages(ctx context.Context, activeGame *ident.GameID, filter *calls.GameFilter) (LLMMessagesPanel, error) {
	cfg, err := r.store.Settings(ctx)
	if err != nil && !errors.Is(err, ports.ErrMissingSettings) {
		return LLMMessagesPanel{}, err
	}
	stopStoringPrompts := r.forceStopStoringPrompts || (err == nil && cfg.StopStoringPrompts)

	page, err := r.store.ListSavedGames(ctx, activeGame, 1, 1_000_000)
	if err != nil {
		return LLMMessagesPanel{}, err
	}
	var active *story.Game
	if activeGame != nil {
		g, err := r.store.Game(ctx, *activeGame)
		if err != nil && !errors.Is(err, errtext.ErrNotFound) {
			return LLMMessagesPanel{}, err
		}
		if err == nil {
			active = &g
		}
	}
	resolved, msgs, err := calls.ListMessages(ctx, r.store, calls.MessageQuery{
		Filter:     filter,
		ActiveGame: activeGame,
		Limit:      ports.DefaultLLMMessagesLimit,
	})
	if err != nil {
		return LLMMessagesPanel{}, err
	}

	opts := make([]ChoiceOption, 0, 2+len(page.Items))
	opts = append(opts, ChoiceOption{
		Value:    "all",
		Label:    "All Games",
		Selected: resolved.All,
	})
	if active != nil {
		opts = append(opts, ChoiceOption{
			Value:    active.ID.String(),
			Label:    active.DisplayName + " (active)",
			Selected: !resolved.All && resolved.GameID == active.ID,
		})
	}
	for _, g := range page.Items {
		if active != nil && g.ID == active.ID {
			continue
		}
		opts = append(opts, ChoiceOption{
			Value:    g.ID.String(),
			Label:    g.DisplayName,
			Selected: !resolved.All && resolved.GameID == g.ID,
		})
	}

	rows := make([]LLMMessageRow, 0, len(msgs))
	for _, m := range msgs {
		rows = append(rows, LLMMessageRow{
			ID:                m.ID,
			RoleName:          m.Role.Label(),
			CallKind:          callKindLabel(m.Kind),
			BackendName:       m.Provider,
			ModelName:         m.Model,
			Timestamp:         m.At.UTC().Format(llmTimeLayout),
			ErrorSummary:      truncatedErrorPreview(m.Error),
			UnpromptedEntries: parseUnpromptedEntries(m.UnpromptedEntries),
		})
	}
	slices.Reverse(rows)
	return LLMMessagesPanel{
		GameOptions:        opts,
		Messages:           rows,
		StopStoringPrompts: stopStoringPrompts,
	}, nil
}

// LLMMessageRecord builds the read-only detail view for one recorded LLM call.
func (r *Reader) LLMMessageRecord(ctx context.Context, id int64) (LLMMessageRecord, error) {
	m, err := calls.MessageDetail(ctx, r.store, id)
	if err != nil {
		return LLMMessageRecord{}, err
	}
	rawParts := calls.SentParts(m.RawRequest)
	parts := make([]SentPart, 0, len(rawParts))
	for _, p := range rawParts {
		parts = append(parts, SentPart{
			RoleLabel: chatRoleLabel(p.Role),
			Text:      p.Text,
		})
	}
	return LLMMessageRecord{
		RoleName:          m.Role.Label(),
		CallKind:          callKindLabel(m.Kind),
		BackendName:       m.Provider,
		ModelName:         m.Model,
		Timestamp:         m.At.UTC().Format(llmTimeLayout),
		SentParts:         parts,
		ParsedResponse:    m.ParsedText,
		ErrorMessage:      m.Error,
		UnpromptedEntries: parseUnpromptedEntries(m.UnpromptedEntries),
		RawRequestJSON:    prettyJSON(m.RawRequest),
		RawResponseJSON:   prettyJSON(m.RawResponse),
	}, nil
}

func callKindLabel(k story.CallKind) string {
	if k == "" {
		return ""
	}
	return k.Label()
}

func chatRoleLabel(role ports.ChatRole) string {
	switch role {
	case ports.RoleSystem:
		return "System"
	case ports.RoleUser:
		return "User"
	case ports.RoleAssistant:
		return "Assistant"
	default:
		return string(role)
	}
}

func prettyJSON(raw []byte) string {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return ""
	}
	var buf bytes.Buffer
	if err := json.Indent(&buf, []byte(trimmed), "", "  "); err == nil {
		return buf.String()
	}
	return trimmed
}

func truncatedErrorPreview(text string) string {
	single := strings.TrimSpace(strings.ReplaceAll(text, "\n", " "))
	if single == "" {
		return ""
	}
	if utf8.RuneCountInString(single) <= maxErrorPreviewLen {
		return single
	}
	runes := []rune(single)
	head := string(runes[:maxErrorPreviewLen])
	if before, _, ok := cutLast(head, " "); ok {
		head = before
	}
	head = strings.TrimRight(head, " \t\r\n.,;:!?")
	return head + "…"
}

func cutLast(s, sep string) (string, string, bool) {
	idx := strings.LastIndex(s, sep)
	if idx < 0 {
		return "", "", false
	}
	return s[:idx], s[idx+len(sep):], true
}

func parseUnpromptedEntries(raw []string) []UnpromptedEntry {
	if len(raw) == 0 {
		return nil
	}
	out := make([]UnpromptedEntry, 0, len(raw))
	for _, item := range raw {
		if strings.HasPrefix(strings.TrimSpace(item), "{") {
			var parsed struct {
				Kind string `json:"kind"`
				Key  string `json:"key"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal([]byte(item), &parsed); err == nil && (parsed.Key != "" || parsed.Name != "") {
				kind := parsed.Kind
				if kind == "" {
					kind = "lore"
				}
				label := "Lore entry"
				if kind == "character" {
					label = "Character"
				}
				name := parsed.Name
				if name == "" {
					name = parsed.Key
				}
				out = append(out, UnpromptedEntry{Kind: kind, KindLabel: label, Key: parsed.Key, Name: name})
				continue
			}
		}
		out = append(out, UnpromptedEntry{
			Kind:      "lore",
			KindLabel: "Lore entry",
			Key:       item,
			Name:      item,
		})
	}
	return out
}
