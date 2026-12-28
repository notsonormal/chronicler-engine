package llm_test

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
)

func TestSingleUserMessageConnectionMergesIntoOneUserMessage(t *testing.T) {
	t.Parallel()
	parts := []ports.Message{
		{Role: ports.RoleSystem, Text: "system rules"},
		{Role: ports.RoleUser, Text: ""},
		{Role: ports.RoleAssistant, Text: "story"},
		{Role: ports.RoleUser, Text: "user text"},
	}
	want := []ports.Message{
		{Role: ports.RoleUser, Text: "[SYSTEM]\nsystem rules\n\n[ASSISTANT]\nstory\n\nuser text"},
	}
	for _, provider := range settings.SelectableProviders {
		conn := settings.Connection{Provider: provider, Model: "m1", SingleUserMessage: true}
		got := llm.WorkaroundsFor(conn).ShapePrompt(parts)
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %+v, want %+v", provider, got, want)
		}
	}
}

func TestConnectionWithoutSingleUserMessageKeepsPromptUnchanged(t *testing.T) {
	t.Parallel()
	parts := []ports.Message{
		{Role: ports.RoleSystem, Text: "system rules"},
		{Role: ports.RoleAssistant, Text: "story"},
		{Role: ports.RoleUser, Text: "user text"},
	}
	conn := settings.Connection{Provider: settings.ProviderOllama, Model: "llama3"}
	got := llm.WorkaroundsFor(conn).ShapePrompt(parts)
	if !slices.Equal(got, parts) {
		t.Fatalf("got %+v, want %+v", got, parts)
	}
	got[0].Text = "mutated"
	if parts[0].Text != "system rules" {
		t.Fatal("ShapePrompt aliased the caller slice")
	}
}

func TestCleanAnswerHandlesBreakTagsAndLineTrimming(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"alone on line", "\"Read it.\"\n</br>", "\"Read it.\""},
		{"br", "A<br>B", "A B"},
		{"self-closing", "A<br/>B", "A B"},
		{"spaced self-closing", "A<br />B", "A B"},
		{"closing", "A</br>B", "A B"},
		{"uppercase", "A<BR>B", "A B"},
		{"leading spaces and ends", "  a\n    b ", "a\nb"},
		{"crlf and unicode space", "\u00a0a<br/>b\r\n\tc  ", "a b\nc"},
		{"only break tag", "\n</br>\n", ""},
	}
	for _, tc := range cases {
		if got := llm.CleanAnswer(tc.in); got != tc.want {
			t.Errorf("%s: CleanAnswer(%q) = %q, want %q", tc.name, tc.in, got, tc.want)
		}
	}
}

func TestWithWorkaroundsShapesPromptAndKeepsRawResponse(t *testing.T) {
	t.Parallel()
	raw := "  \"Read it.\"\n</br>"
	m := mock.New().Queue("narration", mock.Reply{Text: raw})
	wrapped := llm.WithWorkarounds(m)
	req := ports.ModelRequest{
		Connection: settings.Connection{Provider: settings.ProviderOpenCodeGo, Model: "deepseek-v4.1-flash", SingleUserMessage: true},
		Messages: []ports.Message{
			{Role: ports.RoleSystem, Text: "rules"},
			{Role: ports.RoleUser, Text: "look"},
		},
	}
	reply, err := wrapped.Complete(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	sent := m.Requests()[0].Messages
	if len(sent) != 1 || sent[0].Role != ports.RoleUser || sent[0].Text != "[SYSTEM]\nrules\n\nlook" {
		t.Fatalf("unexpected shaped prompt: %+v", sent)
	}
	if reply.Text != "\"Read it.\"" {
		t.Fatalf("reply.Text = %q, want %q", reply.Text, "\"Read it.\"")
	}
	wantRaw, _ := json.Marshal(map[string]string{"content": raw})
	if reply.RawResponse != string(wantRaw) {
		t.Fatalf("reply.RawResponse = %q, want %q", reply.RawResponse, wantRaw)
	}
}
