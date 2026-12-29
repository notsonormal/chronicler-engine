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
			name:     "option tags",
			response: "<Option>Search the desk</Option>\n<Option>Question the guard</Option>\n<Option>Leave through the gate</Option>",
			count:    3,
			want:     []string{"Search the desk", "Question the guard", "Leave through the gate"},
		},
		{
			name:     "suggestion tags of a preset that a person wrote",
			response: "<Suggestion>Search the desk</Suggestion>\n<Suggestion>Leave</Suggestion>",
			count:    3,
			want:     []string{"Search the desk", "Leave"},
		},
		{
			name:     "suggestion prefix of a preset that a person wrote",
			response: "Suggestion 1: Check the cellar\nSuggestion 2: Follow the cat",
			count:    2,
			want:     []string{"Check the cellar", "Follow the cat"},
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
			name:     "option prefix fallback",
			response: "Option 1: Check the cellar\nOption 2: Follow the cat",
			count:    2,
			want:     []string{"Check the cellar", "Follow the cat"},
		},
		{
			name:     "case insensitive and multiline tags",
			response: "<OPTION>First\ncontinued line</OPTION>\n<Option>Second</Option>",
			count:    2,
			want:     []string{"First\ncontinued line", "Second"},
		},
		{
			name:     "first matching strategy wins without mixing",
			response: "<Option>Tag option</Option>\n1. Numbered option",
			count:    3,
			want:     []string{"Tag option"},
		},
		{
			name:     "trims to requested count",
			response: "<Option>One</Option><Option>Two</Option><Option>Three</Option><Option>Four</Option>",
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
			response: "<Option></Option><Option>  </Option><Option>Real option</Option>",
			count:    3,
			want:     []string{"Real option"},
		},
		{
			name:     "zero count still returns one option",
			response: "<Option>Only</Option>",
			count:    0,
			want:     []string{"Only"},
		},
		{
			name: "missing inner closing tags",
			response: "<Option>Strike up a conversation with the girl in the white bow.\n" +
				"<Option>Take a seat by the fountain and watch.\n" +
				"<Option>Ask at the parlor counter about the regulars.</Option>\n" +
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
				"<Option>First option\n" +
				"<Option>Second option\n" +
				"<Option>Third option",
			count: 3,
			want:  []string{"First option", "Second option", "Third option"},
		},
		{
			name:     "lone unclosed option tag falls back to numbered list",
			response: "Use <Option> tags:\n1. Left\n2. Right",
			count:    3,
			want:     []string{"Left", "Right"},
		},
		{
			name:     "bulleted option prefixes",
			response: "- Option 1: Left\n- Option 2: Right",
			count:    3,
			want:     []string{"Left", "Right"},
		},
		{
			name:     "option named inside a sentence is not an offered option",
			response: "I think option 2: the gate, is the wisest.",
			count:    3,
			want:     nil,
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
	_, err := options.Read("<Option>Half written</Option><Option>Cut", true, `{"cut":true}`, 3)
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
