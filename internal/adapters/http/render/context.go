package render

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

type contextMeterData struct {
	UsedFmt   string
	BudgetFmt string
	LeftFmt   string
	Pct       int
	Active    bool
	Over      bool
}

type contextFieldData struct {
	Label          string
	Value          string
	CardChange     bool
	CardChangeNote string
	PlayerChange   bool
}

type contextItemData struct {
	DomID                string
	Name                 string
	StatusNote           string
	EditURL              string
	EditButtonID         string
	HasCardChange        bool
	HasPlayerChange      bool
	ChangedSinceCall     bool
	ChangedSinceCallNote string
	TokensFmt            string
	Fields               []contextFieldData
}

type contextSliceData struct {
	Kind             string
	Label            string
	TokensFmt        string
	Count            int
	CountLabel       string
	TooLarge         bool
	ChangedSinceCall bool
	ChangedCount     int
	FlexGrow         int
	DefaultActive    bool
	Items            []contextItemData
}

type contextSentRawMessageData struct {
	RoleLabel string
	Text      string
}

type contextExcludedItemData struct {
	DomID        string
	Name         string
	Reason       string
	EditURL      string
	EditButtonID string
	Tokens       int
	TokensFmt    string
	Fields       []contextFieldData
}

type contextExcludedGroupData struct {
	Kind  string
	Label string
	Count int
	Items []contextExcludedItemData
}

type contextData struct {
	HasGame                 bool
	MissingGame             bool
	IsSentMode              bool
	GameDisplayName         string
	ConnectionName          string
	IsBusy                  bool
	BusyNotice              string
	HasMissing              bool
	MissingLine             string
	MissingRaw              string
	ForecastNotice          string
	Overflow                bool
	OverflowLine            string
	MaxContextFmt           string
	InputLimitFmt           string
	UsedTokensFmt           string
	FreeTokensFmt           string
	OverflowByFmt           string
	ReservedForReplyFmt     string
	FreeFlexGrow            int
	ReplyFlexGrow           int
	HistorySpace            contextMeterData
	StoryMemory             contextMeterData
	Slices                  []contextSliceData
	NotInPromptTotal        int
	NotInPromptLabel        string
	NotInPromptGroups       []contextExcludedGroupData
	SentUnavailable         bool
	SentUnavailableReason   string
	SentNotice              string
	SentEdited              bool
	SentEditedNotice        string
	SentCallKind            string
	SentProvider            string
	SentModel               string
	SentTimestamp           string
	HasSentMeta             bool
	HasProviderInputTokens  bool
	ProviderInputTokensFmt  string
	HasProviderOutputTokens bool
	ProviderOutputTokensFmt string
	TotalPartTokensFmt      string
	RawMessages             []contextSentRawMessageData
}

func (r *Renderer) ContextEmpty(missingGame bool) (string, error) {
	return r.run("context", contextData{
		HasGame:     false,
		MissingGame: missingGame,
	})
}

func (r *Renderer) Context(v views.ContextView) (string, error) {
	data := contextData{
		HasGame:         true,
		GameDisplayName: v.GameDisplayName,
		ConnectionName:  v.Window.ConnectionName,
		IsBusy:          v.IsBusy,
		BusyNotice:      v.BusyNotice,
		ForecastNotice:  v.ForecastNotice,
	}
	if v.Missing != nil {
		data.HasMissing = true
		data.MissingLine = v.Missing.Line
		data.MissingRaw = v.Missing.Raw
		if len(v.Slices) > 0 {
			seenIDs := make(map[string]int)
			seenEditIDs := make(map[string]int)
			data.Slices = buildContextSlices(seenIDs, seenEditIDs, "ctx", v.Slices)
		}
		return r.run("context", data)
	}
	data.Overflow = v.Window.Overflow
	data.OverflowLine = v.Window.OverflowLine
	data.MaxContextFmt = formatTokenCount(v.Window.MaxContextTokens)
	data.InputLimitFmt = formatTokenCount(v.Window.InputLimitTokens)
	data.UsedTokensFmt = formatTokenCount(v.Window.UsedTokens)
	data.FreeTokensFmt = formatTokenCount(v.Window.FreeTokens)
	data.OverflowByFmt = formatTokenCount(v.Window.OverflowByTokens)
	data.ReservedForReplyFmt = formatTokenCount(v.Window.ReservedForReplyTokens)
	data.FreeFlexGrow = min(max(v.Window.FreeTokens, 240), 1600)
	data.ReplyFlexGrow = min(max(v.Window.ReservedForReplyTokens, 240), 950)
	data.HistorySpace = contextMeterData{
		UsedFmt:   formatTokenCount(v.HistorySpace.UsedTokens),
		BudgetFmt: formatTokenCount(v.HistorySpace.BudgetTokens),
		LeftFmt:   formatTokenCount(v.HistorySpace.LeftTokens),
		Pct:       meterPct(v.HistorySpace.UsedTokens, v.HistorySpace.BudgetTokens),
		Active:    v.HistorySpace.Active,
		Over:      v.HistorySpace.BudgetTokens > 0 && v.HistorySpace.UsedTokens > v.HistorySpace.BudgetTokens,
	}
	data.StoryMemory = contextMeterData{
		UsedFmt:   formatTokenCount(v.StoryMemory.UsedTokens),
		BudgetFmt: formatTokenCount(v.StoryMemory.BudgetTokens),
		LeftFmt:   formatTokenCount(v.StoryMemory.LeftTokens),
		Pct:       meterPct(v.StoryMemory.UsedTokens, v.StoryMemory.BudgetTokens),
		Active:    v.StoryMemory.Active,
		Over:      v.StoryMemory.BudgetTokens > 0 && v.StoryMemory.UsedTokens > v.StoryMemory.BudgetTokens,
	}

	seenIDs := make(map[string]int)
	seenEditIDs := make(map[string]int)
	data.Slices = buildContextSlices(seenIDs, seenEditIDs, "ctx", v.Slices)

	data.NotInPromptTotal = v.NotInPrompt.TotalCount
	data.NotInPromptLabel = countExcludedLabel(v.NotInPrompt.TotalCount)
	for _, g := range v.NotInPrompt.Groups {
		if g.Count == 0 {
			continue
		}
		items := make([]contextExcludedItemData, 0, len(g.Items))
		for _, it := range g.Items {
			editURL, editBtnID := contextEditAction(seenEditIDs, it.EditTargetKind, it.EditTargetID)
			items = append(items, contextExcludedItemData{
				DomID:        uniqueContextDomID(seenIDs, "ctx-out", g.Kind, it.ID),
				Name:         it.Name,
				Reason:       it.Reason,
				EditURL:      editURL,
				EditButtonID: editBtnID,
				Tokens:       it.Tokens,
				TokensFmt:    formatTokenCount(it.Tokens),
				Fields:       toContextFields(it.Fields),
			})
		}
		data.NotInPromptGroups = append(data.NotInPromptGroups, contextExcludedGroupData{
			Kind:  g.Kind,
			Label: g.Label,
			Count: g.Count,
			Items: items,
		})
	}
	return r.run("context", data)
}

func (r *Renderer) ContextSent(v views.ContextSentView) (string, error) {
	data := contextData{
		HasGame:               true,
		IsSentMode:            true,
		GameDisplayName:       v.GameDisplayName,
		IsBusy:                v.IsBusy,
		BusyNotice:            v.BusyNotice,
		SentUnavailable:       v.Unavailable,
		SentUnavailableReason: v.UnavailableReason,
		SentNotice:            v.Notice,
		SentEdited:            v.Edited,
		SentEditedNotice:      v.EditedNotice,
		SentCallKind:          v.CallKind,
		SentProvider:          v.Provider,
		SentModel:             v.Model,
		TotalPartTokensFmt:    formatTokenCount(v.TotalPartTokens),
	}
	if !v.At.IsZero() {
		data.SentTimestamp = v.At.UTC().Format("2006-01-02 15:04:05 UTC")
	}
	if v.ProviderInputTokens != nil {
		data.HasProviderInputTokens = true
		data.ProviderInputTokensFmt = formatTokenCount(int(*v.ProviderInputTokens))
	}
	if v.ProviderOutputTokens != nil {
		data.HasProviderOutputTokens = true
		data.ProviderOutputTokensFmt = formatTokenCount(int(*v.ProviderOutputTokens))
	}
	data.HasSentMeta = data.SentProvider != "" || data.SentModel != "" || data.SentTimestamp != "" ||
		data.HasProviderInputTokens || data.HasProviderOutputTokens || data.SentCallKind != ""
	if len(v.Slices) > 0 {
		seenIDs := make(map[string]int)
		data.Slices = buildContextSlices(seenIDs, nil, "ctx-sent", v.Slices)
	}
	if len(v.RawMessages) > 0 {
		data.RawMessages = make([]contextSentRawMessageData, 0, len(v.RawMessages))
		for _, m := range v.RawMessages {
			data.RawMessages = append(data.RawMessages, contextSentRawMessageData{
				RoleLabel: m.RoleLabel,
				Text:      m.Text,
			})
		}
	}
	return r.run("context", data)
}

func buildContextSlices(seenIDs, seenEditIDs map[string]int, domPrefix string, slices []views.ContextSlice) []contextSliceData {
	out := make([]contextSliceData, 0, len(slices))
	for i, s := range slices {
		items := make([]contextItemData, 0, len(s.Items))
		changedCount := 0
		for _, it := range s.Items {
			if it.ChangedSinceCall {
				changedCount++
			}
			var editURL, editBtnID string
			if seenEditIDs != nil {
				editURL, editBtnID = contextEditAction(seenEditIDs, it.EditTargetKind, it.EditTargetID)
			}
			items = append(items, contextItemData{
				DomID:                uniqueContextDomID(seenIDs, domPrefix, it.Kind, it.ID),
				Name:                 it.Name,
				StatusNote:           it.StatusNote,
				EditURL:              editURL,
				EditButtonID:         editBtnID,
				HasCardChange:        it.HasCardChange,
				HasPlayerChange:      it.HasPlayerChange,
				ChangedSinceCall:     it.ChangedSinceCall,
				ChangedSinceCallNote: it.ChangedSinceCallNote,
				TokensFmt:            formatTokenCount(it.Tokens),
				Fields:               toContextFields(it.Fields),
			})
		}
		out = append(out, contextSliceData{
			Kind:             string(s.Kind),
			Label:            s.Label,
			TokensFmt:        formatTokenCount(s.Tokens),
			Count:            s.Count,
			CountLabel:       countItemsLabel(s.Count),
			TooLarge:         s.TooLarge,
			ChangedSinceCall: s.ChangedSinceCall,
			ChangedCount:     changedCount,
			FlexGrow:         max(s.Tokens, 260),
			DefaultActive:    i == 0,
			Items:            items,
		})
	}
	return out
}

func toContextFields(fields []views.ContextField) []contextFieldData {
	if len(fields) == 0 {
		return nil
	}
	out := make([]contextFieldData, 0, len(fields))
	for _, f := range fields {
		out = append(out, contextFieldData{
			Label:          f.Label,
			Value:          f.Value,
			CardChange:     f.CardChange,
			CardChangeNote: f.CardChangeNote,
			PlayerChange:   f.PlayerChange,
		})
	}
	return out
}

func countItemsLabel(n int) string {
	if n == 1 {
		return "1 item"
	}
	return fmt.Sprintf("%d items", n)
}

func countExcludedLabel(n int) string {
	if n == 1 {
		return "1 excluded item"
	}
	return fmt.Sprintf("%d excluded items", n)
}

func meterPct(used, budget int) int {
	if budget <= 0 || used <= 0 {
		return 0
	}
	pct := (used * 100) / budget
	if pct == 0 {
		return 1
	}
	return min(pct, 100)
}

func formatTokenCount(n int) string {
	if n < 0 {
		return "-" + formatTokenCount(-n)
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
	}
	for i := rem; i < len(s); i += 3 {
		if out.Len() > 0 {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return out.String()
}

func contextEditAction(seen map[string]int, kind story.CardTargetKind, targetID string) (editURL, editButtonID string) {
	switch kind {
	case story.CardPersona:
		return "/fragment/game/persona", uniqueSlugID(seen, "context-edit-persona")
	case story.CardCharacter:
		if targetID == "" {
			return "", ""
		}
		slug := slugContextID(targetID)
		if slug == "" {
			slug = "item"
		}
		return "/fragment/game/characters/" + url.PathEscape(targetID), uniqueSlugID(seen, "context-edit-character-"+slug)
	default:
		return "", ""
	}
}

func uniqueSlugID(seen map[string]int, base string) string {
	n := seen[base] + 1
	seen[base] = n
	if n == 1 {
		return base
	}
	return fmt.Sprintf("%s-%d", base, n)
}

func uniqueContextDomID(seen map[string]int, prefix, kind, id string) string {
	base := prefix + "-" + slugContextID(kind)
	if s := slugContextID(id); s != "" {
		base += "-" + s
	}
	return uniqueSlugID(seen, base)
}

func slugContextID(raw string) string {
	var out strings.Builder
	prevDash := false
	for _, r := range raw {
		isAlnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_'
		if isAlnum {
			out.WriteRune(r)
			prevDash = false
		} else if !prevDash && out.Len() > 0 {
			out.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(out.String(), "-")
}
