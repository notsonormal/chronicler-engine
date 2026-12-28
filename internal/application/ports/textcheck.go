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

// TextIssue is one issue reported by a TextChecker.
// SpanStart and SpanEnd are byte offsets into TextCheckResult.Original.
type TextIssue struct {
	SpanStart  int
	SpanEnd    int
	Message    string
	Suggestion *string
	Kind       IssueKind
}

// TextCheckResult holds the checked text, the text with first suggestions applied,
// and the reported issues. An empty Issues slice means no issue was found.
type TextCheckResult struct {
	Original  string
	Corrected string
	Issues    []TextIssue
}

// TextChecker checks a single player Input in an enabled text-check mode.
type TextChecker interface {
	Check(ctx context.Context, text string, mode settings.TextCheckMode, ignoredWords []string) (TextCheckResult, error)
}
