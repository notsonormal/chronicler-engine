package jobs

import (
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestCombiningModelCallRecordsPreservesMessagesAndSkipState(t *testing.T) {
	t.Parallel()
	m1 := story.LLMMessage{ID: 1}
	m2 := story.LLMMessage{ID: 2}

	cases := []struct {
		name string
		a    jobspec.CallLog
		b    jobspec.CallLog
		want jobspec.CallLog
	}{
		{
			name: "both empty and both skipped",
			a:    jobspec.CallLog{Skip: true},
			b:    jobspec.CallLog{Skip: true},
			want: jobspec.CallLog{Skip: true},
		},
		{
			name: "both empty and one not skipped",
			a:    jobspec.CallLog{Skip: true},
			b:    jobspec.CallLog{Skip: false},
			want: jobspec.CallLog{Skip: false},
		},
		{
			name: "both empty and neither skipped",
			a:    jobspec.CallLog{Skip: false},
			b:    jobspec.CallLog{Skip: false},
			want: jobspec.CallLog{Skip: false},
		},
		{
			name: "first empty second non-empty",
			a:    jobspec.CallLog{Skip: true},
			b:    jobspec.CallLog{Messages: []story.LLMMessage{m1}},
			want: jobspec.CallLog{Messages: []story.LLMMessage{m1}},
		},
		{
			name: "first non-empty second empty",
			a:    jobspec.CallLog{Messages: []story.LLMMessage{m1}},
			b:    jobspec.CallLog{Skip: true},
			want: jobspec.CallLog{Messages: []story.LLMMessage{m1}},
		},
		{
			name: "both non-empty",
			a:    jobspec.CallLog{Messages: []story.LLMMessage{m1}},
			b:    jobspec.CallLog{Messages: []story.LLMMessage{m2}},
			want: jobspec.CallLog{Messages: []story.LLMMessage{m1, m2}},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := mergeCallLogs(tc.a, tc.b)
			if got.Skip != tc.want.Skip || len(got.Messages) != len(tc.want.Messages) {
				t.Fatalf("mergeCallLogs = %+v, want %+v", got, tc.want)
			}
			for i := range got.Messages {
				if got.Messages[i].ID != tc.want.Messages[i].ID {
					t.Fatalf("mergeCallLogs msg[%d].ID = %d, want %d", i, got.Messages[i].ID, tc.want.Messages[i].ID)
				}
			}
		})
	}
}

func TestTargetingStoryMessageSelectsLastWhenUnsetOrMatchingID(t *testing.T) {
	t.Parallel()
	s := jobspec.Story{{ID: 10}, {ID: 20}}

	if _, ok := pick(nil, 0); ok {
		t.Fatal("pick(nil, 0) = true, want false")
	}
	if m, ok := pick(s, 0); !ok || m.ID != 20 {
		t.Fatalf("pick(s, 0) = (%+v, %v), want ID 20", m, ok)
	}
	if m, ok := pick(s, 10); !ok || m.ID != 10 {
		t.Fatalf("pick(s, 10) = (%+v, %v), want ID 10", m, ok)
	}
	if _, ok := pick(s, 99); ok {
		t.Fatal("pick(s, 99) = true, want false")
	}
}

func TestStagedStoryMemoryIsNonEmptyForEntriesCardChangesOrHistoryCuts(t *testing.T) {
	t.Parallel()
	if hasChunkData(jobspec.MemoryChunk{}) {
		t.Fatal("empty chunk reported data")
	}
	if !hasChunkData(jobspec.MemoryChunk{Entries: []story.NewMemoryEntry{{}}}) {
		t.Fatal("chunk with Entries reported no data")
	}
	if !hasChunkData(jobspec.MemoryChunk{CardChanges: []story.NewCardChange{{}}}) {
		t.Fatal("chunk with CardChanges reported no data")
	}
	if !hasChunkData(jobspec.MemoryChunk{HistoryCuts: []story.NewHistoryCutRecord{{}}}) {
		t.Fatal("chunk with HistoryCuts reported no data")
	}
}
