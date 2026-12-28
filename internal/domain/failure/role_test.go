package failure_test

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/failure"
)

func TestSentenceNamesTheRoleAndItsEffect(t *testing.T) {
	t.Parallel()
	want := map[failure.Role]string{
		failure.Narrator:       "Narrator failed — no narration was written",
		failure.Quantifier:     "Quantifier failed — keeping the Room and the Characters present",
		failure.ObjectiveCheck: "Objective check failed — keeping the Objectives unchanged",
		failure.Options:        "Options failed — showing no options",
		failure.Trigger:        "Trigger failed — skipping the trigger",
		failure.StoryMemory:    "Story memory failed — keeping the earlier memory entries",
	}
	for role, sentence := range want {
		if role.Sentence() != sentence {
			t.Errorf("%s: %q", role, role.Sentence())
		}
	}
}

func TestEachKindHasItsOwnLine(t *testing.T) {
	t.Parallel()
	want := map[failure.Kind]string{
		failure.AuthRefused:      "The API key was refused. Check it in Settings.",
		failure.NoCredit:         "The provider reports no credit left.",
		failure.RateLimited:      "Too many requests. Wait a moment and try again.",
		failure.TimedOut:         "The language model took too long to answer.",
		failure.Unreachable:      "The language model could not be reached.",
		failure.EmptyText:        "The language model gave an empty answer.",
		failure.Contradiction:    "The text was saved, but the game state could not be updated.",
		failure.Other:            "The engine failed with an internal error.",
		failure.InvalidRoom:      "The room x is not on the map.",
		failure.MissingData:      "The data for this request is missing: x.",
		failure.MissingAPIKey:    "No key: x.",
		failure.PromptTooLong:    "The story was too long for the language model.",
		failure.UnreadableAnswer: "The language model's answer could not be read.",
		failure.SaveFailed:       "The new text could not be saved.",
		failure.TokenBudgetSpent: "The model spent its whole token budget on reasoning and wrote no answer.",
	}
	for kind, line := range want {
		if got := kind.Line("x."); got != line {
			t.Errorf("kind %d: %q, want %q", kind, got, line)
		}
	}
	if got := failure.Named(failure.MissingData, "the story", "db down"); got.Line != "The data for this request is missing: the story." || got.Raw != "db down" {
		t.Fatalf("%+v", got)
	}
}

func TestClassifyLineRoundTripsAllKinds(t *testing.T) {
	t.Parallel()
	cases := []struct {
		line      string
		wantKind  string
		wantNamed string
	}{
		{failure.Unreachable.Line(""), "Unreachable", ""},
		{failure.TimedOut.Line(""), "TimedOut", ""},
		{failure.AuthRefused.Line(""), "AuthRefused", ""},
		{failure.NoCredit.Line(""), "NoCredit", ""},
		{failure.RateLimited.Line(""), "RateLimited", ""},
		{failure.PromptTooLong.Line(""), "PromptTooLong", ""},
		{failure.UnreadableAnswer.Line(""), "UnreadableAnswer", ""},
		{failure.TokenBudgetSpent.Line(""), "TokenBudgetSpent", ""},
		{failure.EmptyText.Line(""), "EmptyText", ""},
		{failure.SaveFailed.Line(""), "SaveFailed", ""},
		{failure.InvalidRoom.Line("attic"), "InvalidRoom", "attic"},
		{failure.MissingData.Line("the game"), "MissingData", "the game"},
		{failure.Contradiction.Line(""), "Contradiction", ""},
		{failure.MissingAPIKey.Line("OpenRouter"), "MissingApiKey", "OpenRouter"},
		{"No key: OpenAI Main (set in Settings).", "MissingApiKey", "OpenAI Main"},
		{"No key: openai (export OPENAI_API_KEY).", "MissingApiKey", "openai"},
		{"No key: My (Custom) Conn (export MY_KEY).", "MissingApiKey", "My (Custom) Conn"},
		{"The Narrator connection has no API key. Add the key to that connection in Settings.", "MissingApiKey", ""},
		{failure.Other.Line(""), "Other", ""},
		{"The event narration failed.", "EventNarrationFailed", ""},
	}
	for _, tc := range cases {
		kind, named := failure.ClassifyLine(tc.line)
		if kind != tc.wantKind || named != tc.wantNamed {
			t.Errorf("ClassifyLine(%q) = (%q, %q), want (%q, %q)", tc.line, kind, named, tc.wantKind, tc.wantNamed)
		}
	}
}
