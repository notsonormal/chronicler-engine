package options_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/options"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

func TestCountUsesPresetOrDefault(t *testing.T) {
	t.Parallel()
	if got := options.Count(preset.Preset{}); got != options.DefaultCount {
		t.Fatalf("unset OptionCount = %d, want %d", got, options.DefaultCount)
	}
	two := 2
	if got := options.Count(preset.Preset{OptionCount: &two}); got != 2 {
		t.Fatalf("OptionCount = %d, want 2", got)
	}
}

func TestParseShapes(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		response string
		count    int
		want     []string
	}{
		{
			name:     "suggestion tags",
			response: "<Suggestion>Search the desk</Suggestion>\n<Suggestion>Question the guard</Suggestion>\n<Suggestion>Leave through the gate</Suggestion>",
			count:    3,
			want:     []string{"Search the desk", "Question the guard", "Leave through the gate"},
		},
		{
			name:     "numbered list",
			response: "1. Attempt to communicate with the forest creatures.\n2. Bribe the corrupt city guard.\n3. Stage a fake ambush.",
			count:    3,
			want:     []string{"Attempt to communicate with the forest creatures.", "Bribe the corrupt city guard.", "Stage a fake ambush."},
		},
		{
			name:     "numbered list with parenthesis delimiter",
			response: "1) Look behind the tapestry\n2) Ask about the heir",
			count:    2,
			want:     []string{"Look behind the tapestry", "Ask about the heir"},
		},
		{
			name:     "suggestion prefix fallback",
			response: "Suggestion 1: Check the cellar\nSuggestion 2: Follow the cat",
			count:    2,
			want:     []string{"Check the cellar", "Follow the cat"},
		},
		{
			name:     "case insensitive and multiline tags",
			response: "<SUGGESTION>First\ncontinued line</SUGGESTION>\n<Suggestion>Second</Suggestion>",
			count:    2,
			want:     []string{"First\ncontinued line", "Second"},
		},
		{
			name:     "first matching strategy wins without mixing",
			response: "<Suggestion>Tag option</Suggestion>\n1. Numbered option",
			count:    3,
			want:     []string{"Tag option"},
		},
		{
			name:     "trims to requested count",
			response: "<Suggestion>One</Suggestion><Suggestion>Two</Suggestion><Suggestion>Three</Suggestion><Suggestion>Four</Suggestion>",
			count:    3,
			want:     []string{"One", "Two", "Three"},
		},
		{
			name:     "accepts fewer than requested",
			response: "1. Only one option",
			count:    3,
			want:     []string{"Only one option"},
		},
		{
			name:     "unparseable response yields empty",
			response: "The model rambled about the weather.",
			count:    3,
			want:     nil,
		},
		{
			name:     "empty response yields empty",
			response: "",
			count:    3,
			want:     nil,
		},
		{
			name:     "empty tag bodies skipped",
			response: "<Suggestion></Suggestion><Suggestion>  </Suggestion><Suggestion>Real option</Suggestion>",
			count:    3,
			want:     []string{"Real option"},
		},
		{
			name:     "zero count still returns one option",
			response: "<Suggestion>Only</Suggestion>",
			count:    0,
			want:     []string{"Only"},
		},
		{
			name: "missing inner closing tags",
			response: "<Suggestion>Strike up a conversation with the girl in the white bow.\n" +
				"<Suggestion>Take a seat by the fountain and watch.\n" +
				"<Suggestion>Ask at the parlor counter about the regulars.</Suggestion>\n" +
				"Trailing commentary",
			count: 3,
			want: []string{
				"Strike up a conversation with the girl in the white bow.",
				"Take a seat by the fountain and watch.",
				"Ask at the parlor counter about the regulars.",
			},
		},
		{
			name: "missing all closing tags",
			response: "Here are your choices:\n" +
				"<Suggestion>First option\n" +
				"<Suggestion>Second option\n" +
				"<Suggestion>Third option",
			count: 3,
			want:  []string{"First option", "Second option", "Third option"},
		},
		{
			name:     "lone unclosed suggestion tag falls back to numbered list",
			response: "Use <Suggestion> tags:\n1. Left\n2. Right",
			count:    3,
			want:     []string{"Left", "Right"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := options.Parse(tc.response, tc.count)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("Parse = %#v, want %#v", got, tc.want)
			}
		})
	}
}

func TestReadRefusesCutAndUnparseableAnswers(t *testing.T) {
	t.Parallel()
	// Even when the cut text contains valid tags, Read refuses it without parsing.
	_, err := options.Read("<Suggestion>Half written</Suggestion><Suggestion>Cut", true, `{"cut":true}`, 3)
	var me *ports.ModelError
	if !errors.As(err, &me) || me.Kind != ports.ErrTooLong || me.RawResponse != `{"cut":true}` {
		t.Fatalf("cut answer err = %#v, want ErrTooLong with raw response", err)
	}

	_, err = options.Read("No shapes here.", false, `{"plain":true}`, 3)
	if !errors.As(err, &me) || me.Kind != ports.ErrParse || me.RawResponse != `{"plain":true}` {
		t.Fatalf("unparseable answer err = %#v, want ErrParse with raw response", err)
	}

	got, err := options.Read("1. Wait\n2. Knock", false, `{"ok":true}`, 2)
	if err != nil || !slices.Equal(got, []string{"Wait", "Knock"}) {
		t.Fatalf("valid Read = %#v, %v", got, err)
	}
}
