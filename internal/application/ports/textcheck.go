package ports

import (
	"context"

	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

// IssueKind classifies a text-check issue for preview tag styling.
type IssueKind string

const (
	IssueSpell          IssueKind = "spell"
	IssueGrammar        IssueKind = "grammar"
	IssueCapitalization IssueKind = "capitalization"
	IssueStyle          IssueKind = "style"
	IssueFormatting     IssueKind = "formatting"
	IssueOther          IssueKind = "other"
)

// SpanStart and SpanEnd are byte offsets into TextCheckResult.Original.
type TextIssue struct {
	SpanStart  int
	SpanEnd    int
	Message    string
	Suggestion *string
	Kind       IssueKind
}

// An empty Issues slice means no issue was found.
type TextCheckResult struct {
	Original  string
	Corrected string
	Issues    []TextIssue
}

type TextChecker interface {
	Check(ctx context.Context, text string, mode settings.TextCheckMode, ignoredWords []string) (TextCheckResult, error)
}
