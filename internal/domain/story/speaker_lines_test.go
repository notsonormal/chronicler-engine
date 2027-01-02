package story_test

import (
	"reflect"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func testRoster() story.SpeakerRoster {
	chars := []world.Character{
		{
			ID: "aria",
			CardSheet: world.CardSheet{
				Name:          "Aria",
				ProfileImage:  "/images/aria_profile.png",
				HeadshotImage: "/images/aria_head.png",
			},
		},
		{
			ID: "bram",
			CardSheet: world.CardSheet{
				Name:         "Bram Thorne",
				ProfileImage: "/images/bram_profile.png",
			},
		},
		{
			ID: "claire_v",
			CardSheet: world.CardSheet{
				Name: "Claire Vance",
			},
		},
		{
			ID: "claire_w",
			CardSheet: world.CardSheet{
				Name: "Claire Ward",
			},
		},
	}
	persona := &world.Persona{
		Key: "hero",
		CardSheet: world.CardSheet{
			Name:          "RowanVale",
			HeadshotImage: "/images/rowan_head.png",
		},
	}
	return story.NewSpeakerRoster(chars, persona)
}

func TestUseSpeakerMarkup(t *testing.T) {
	t.Parallel()
	on := &preset.Preset{Type: preset.System, SpeakerMarkup: true}
	off := &preset.Preset{Type: preset.System, SpeakerMarkup: false}

	cases := []struct {
		name        string
		kind        story.MessageKind
		gamePreset  *preset.Preset
		worldPreset *preset.Preset
		want        bool
	}{
		{"opening uses world preset on", story.MessageOpeningNarration, off, on, true},
		{"opening ignores game preset when world off", story.MessageOpeningNarration, on, off, false},
		{"opening nil world preset", story.MessageOpeningNarration, on, nil, false},
		{"narration uses game preset on", story.MessageNarration, on, off, true},
		{"narration ignores world preset when game off", story.MessageNarration, off, on, false},
		{"narration nil game preset", story.MessageNarration, nil, on, false},
		{"event narration uses game preset", story.MessageEventNarration, on, off, true},
		{"typed input always false", story.MessageTypedInput, on, on, false},
		{"impersonate input always false", story.MessageImpersonateInput, on, on, false},
	}
	for _, tc := range cases {
		if got := story.UseSpeakerMarkup(tc.kind, tc.gamePreset, tc.worldPreset); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSpeakerRosterSpeakersOrder(t *testing.T) {
	t.Parallel()
	chars := []world.Character{
		{ID: "a", CardSheet: world.CardSheet{Name: "Aria"}},
		{ID: "empty", CardSheet: world.CardSheet{Name: "   "}},
		{ID: "b", CardSheet: world.CardSheet{Name: "Bram"}},
	}
	persona := &world.Persona{Key: "p", CardSheet: world.CardSheet{Name: "Rowan"}}
	roster := story.NewSpeakerRoster(chars, persona)
	got := roster.Speakers()
	want := []story.Speaker{
		{Key: "a", Name: "Aria"},
		{Key: "b", Name: "Bram"},
		{Key: "persona", Name: "Rowan", IsPersona: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Speakers() = %#v, want %#v", got, want)
	}
	got[0].Name = "Mutated"
	if roster.Speakers()[0].Name != "Aria" {
		t.Fatal("Speakers() did not return a defensive copy")
	}
}

func TestParseSpeakerLinesShapesAndPieces(t *testing.T) {
	t.Parallel()
	roster := testRoster()

	ariaSpeaker := story.Speaker{Key: "aria", Name: "Aria", Image: "/images/aria_head.png"}
	bramSpeaker := story.Speaker{Key: "bram", Name: "Bram Thorne", Image: "/images/bram_profile.png"}
	personaSpeaker := story.Speaker{Key: "persona", Name: "RowanVale", Image: "/images/rowan_head.png", IsPersona: true}

	t.Run("speech action and thought shapes", func(t *testing.T) {
		input := "Aria: \"Hello there.\"\n" +
			"Aria: She sets the lantern down.\n" +
			"Aria: `Wait until he notices.`\n" +
			"Aria: “Curly quotes work too.”\n" +
			"Aria: ``Double backtick thought.``"
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{{
			Speaker: ariaSpeaker,
			Lines: []story.SpeakerLine{
				{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Hello there."`}}},
				{Pieces: []story.LinePiece{{Kind: story.PieceAction, Text: "She sets the lantern down."}}},
				{Pieces: []story.LinePiece{{Kind: story.PieceInnerThought, Text: "Wait until he notices."}}},
				{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: "“Curly quotes work too.”"}}},
				{Pieces: []story.LinePiece{{Kind: story.PieceInnerThought, Text: "Double backtick thought."}}},
			},
		}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("mixed lines", func(t *testing.T) {
		input := "Aria: \"Listen,\" *she taps the map,* \"we leave at dawn.\"\n" +
			"Bram: *He folds his arms.* \"Not without horses.\" `She is hiding something.`"
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{
				Speaker: ariaSpeaker,
				Lines: []story.SpeakerLine{{
					Pieces: []story.LinePiece{
						{Kind: story.PieceSpeech, Text: `"Listen,"`},
						{Kind: story.PieceAction, Text: "she taps the map,"},
						{Kind: story.PieceSpeech, Text: `"we leave at dawn."`},
					},
				}},
			},
			{
				Speaker: bramSpeaker,
				Lines: []story.SpeakerLine{{
					Pieces: []story.LinePiece{
						{Kind: story.PieceAction, Text: "He folds his arms."},
						{Kind: story.PieceSpeech, Text: `"Not without horses."`},
						{Kind: story.PieceInnerThought, Text: "She is hiding something."},
					},
				}},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("consecutive lines across blank lines merge into one run", func(t *testing.T) {
		input := "Aria: \"First line.\"\n\n" +
			"aria: `Second line.`\n\n" +
			"ARIA: She nods once.\n\n" +
			"Bram Thorne: \"My turn.\"\n\n" +
			"RowanVale: \"Heading out.\""
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{
				Speaker: ariaSpeaker,
				Lines: []story.SpeakerLine{
					{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"First line."`}}},
					{Pieces: []story.LinePiece{{Kind: story.PieceInnerThought, Text: "Second line."}}},
					{Pieces: []story.LinePiece{{Kind: story.PieceAction, Text: "She nods once."}}},
				},
			},
			{
				Speaker: bramSpeaker,
				Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"My turn."`}}}},
			},
			{
				Speaker: personaSpeaker,
				Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Heading out."`}}}},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})
}

func TestSpeakerRosterAmbiguityAndFullNamePrecedence(t *testing.T) {
	t.Parallel()

	chars := []world.Character{
		{ID: "elena_short", CardSheet: world.CardSheet{Name: "Elena"}},
		{ID: "elena_full", CardSheet: world.CardSheet{Name: "Elena Vance"}},
		{ID: "claire_a", CardSheet: world.CardSheet{Name: "Claire Ash"}},
		{ID: "claire_b", CardSheet: world.CardSheet{Name: "Claire Birch"}},
		{ID: "sam_c", CardSheet: world.CardSheet{Name: "Sam Carter"}},
	}
	persona := &world.Persona{
		Key:       "p",
		CardSheet: world.CardSheet{Name: "Sam Mercer"},
	}
	roster := story.NewSpeakerRoster(chars, persona)

	input := "Elena: \"Exact full name wins.\"\n" +
		"Elena Vance: \"Full name works.\"\n" +
		"Claire: \"Ambiguous first name.\"\n" +
		"Claire Ash: \"Disambiguated.\"\n" +
		"Sam: \"Shared with persona.\"\n" +
		"Sam Mercer: \"Persona full name.\""

	got := story.ParseSpeakerLines(input, roster)
	want := []story.NarrationPart{
		{
			Speaker: story.Speaker{Key: "elena_short", Name: "Elena"},
			Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Exact full name wins."`}}}},
		},
		{
			Speaker: story.Speaker{Key: "elena_full", Name: "Elena Vance"},
			Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Full name works."`}}}},
		},
		{IsNarration: true, Narration: `Claire: "Ambiguous first name."`},
		{
			Speaker: story.Speaker{Key: "claire_a", Name: "Claire Ash"},
			Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Disambiguated."`}}}},
		},
		{IsNarration: true, Narration: `Sam: "Shared with persona."`},
		{
			Speaker: story.Speaker{Key: "persona", Name: "Sam Mercer", IsPersona: true},
			Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Persona full name."`}}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
	}
}

func TestParseSpeakerLinesNonCharacterLabelsLegacyAsterisksImagesAndProse(t *testing.T) {
	t.Parallel()
	roster := testRoster()

	t.Run("non-character colon labels stay narration", func(t *testing.T) {
		input := "Later: the bell rang.\n\n" +
			"Waitress: \"Here is your tea.\"\n\n" +
			"???: \"Did you hear that?\""
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{IsNarration: true, Narration: "Later: the bell rang."},
			{IsNarration: true, Narration: `Waitress: "Here is your tea."`},
			{IsNarration: true, Narration: `???: "Did you hear that?"`},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("legacy outer asterisks stripped cleanly without touching inline emphasis or bold", func(t *testing.T) {
		input := "*Rain patters against the shuttered window.*\n\n" +
			"She spots *the* brass key on the floor.\n\n" +
			"**Warning** — *first* and *second*\n\n" +
			"***\n\n" +
			"Aria: *She leans over the rail.* \"Look down.\""
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{IsNarration: true, Narration: "Rain patters against the shuttered window."},
			{IsNarration: true, Narration: "She spots *the* brass key on the floor."},
			{IsNarration: true, Narration: "**Warning** — *first* and *second*"},
			{IsNarration: true, Narration: "***"},
			{
				Speaker: story.Speaker{Key: "aria", Name: "Aria", Image: "/images/aria_head.png"},
				Lines: []story.SpeakerLine{{
					Pieces: []story.LinePiece{
						{Kind: story.PieceAction, Text: "She leans over the rail."},
						{Kind: story.PieceSpeech, Text: `"Look down."`},
					},
				}},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("standalone image line stays in position and breaks speaker run", func(t *testing.T) {
		input := "Aria: \"Before.\"\n" +
			"![Aria: portrait](data/images/w/pic.png)\n" +
			"Aria: \"After.\""
		got := story.ParseSpeakerLines(input, roster)
		aria := story.Speaker{Key: "aria", Name: "Aria", Image: "/images/aria_head.png"}
		want := []story.NarrationPart{
			{Speaker: aria, Lines: []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"Before."`}}}}},
			{IsNarration: true, Narration: "![Aria: portrait](data/images/w/pic.png)"},
			{Speaker: aria, Lines: []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceSpeech, Text: `"After."`}}}}},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("single-newline narration lines emit separate paragraphs", func(t *testing.T) {
		input := "First line of prose.\nWaitress: \"More tea?\"\n\nA narrator asks \"Why?\" in quotes."
		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{IsNarration: true, Narration: "First line of prose."},
			{IsNarration: true, Narration: `Waitress: "More tea?"`},
			{IsNarration: true, Narration: `A narrator asks "Why?" in quotes.`},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("multi-asterisk and bold wrappers stripped in action pieces", func(t *testing.T) {
		input := "Aria: *smiles* *waves* \"Hello.\"\n" +
			"Aria: **scowls** \"Wait.\"\n" +
			"Aria: *She leans in, **really** close.* \"Listen.\"\n" +
			"Aria: *unclosed **bold \"Falls back.\"\n" +
			"Aria: *** \"Falls back.\""
		got := story.ParseSpeakerLines(input, roster)
		aria := story.Speaker{Key: "aria", Name: "Aria", Image: "/images/aria_head.png"}
		want := []story.NarrationPart{
			{
				Speaker: aria,
				Lines: []story.SpeakerLine{
					{Pieces: []story.LinePiece{
						{Kind: story.PieceAction, Text: "smiles waves"},
						{Kind: story.PieceSpeech, Text: `"Hello."`},
					}},
					{Pieces: []story.LinePiece{
						{Kind: story.PieceAction, Text: "scowls"},
						{Kind: story.PieceSpeech, Text: `"Wait."`},
					}},
					{Pieces: []story.LinePiece{
						{Kind: story.PieceAction, Text: "She leans in, really close."},
						{Kind: story.PieceSpeech, Text: `"Listen."`},
					}},
				},
			},
			{IsNarration: true, Narration: `Aria: *unclosed **bold "Falls back."`},
			{IsNarration: true, Narration: `Aria: *** "Falls back."`},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})
}

func TestParseSpeakerLinesMalformedFallbacksNeverDropText(t *testing.T) {
	t.Parallel()
	roster := testRoster()

	cases := []struct {
		name  string
		input string
		want  []story.NarrationPart
	}{
		{
			name:  "unclosed quote falls back",
			input: `Aria: "Hello there`,
			want:  []story.NarrationPart{{IsNarration: true, Narration: `Aria: "Hello there`}},
		},
		{
			name:  "unclosed inner quote before action falls back",
			input: `Aria: "The cheapest thing?! *Her boot taps the stone* "Unbelievable!"`,
			want:  []story.NarrationPart{{IsNarration: true, Narration: `Aria: "The cheapest thing?! *Her boot taps the stone* "Unbelievable!"`}},
		},
		{
			name:  "unclosed backtick falls back",
			input: "Aria: `What if nobody came",
			want:  []story.NarrationPart{{IsNarration: true, Narration: "Aria: `What if nobody came"}},
		},
		{
			name:  "stray unclosed asterisk in action falls back",
			input: `Aria: *She grabs the table to steady herself." "Watch out!"`,
			want:  []story.NarrationPart{{IsNarration: true, Narration: `Aria: *She grabs the table to steady herself." "Watch out!"`}},
		},
		{
			name:  "empty speaker body falls back",
			input: "Aria:",
			want:  []story.NarrationPart{{IsNarration: true, Narration: "Aria:"}},
		},
		{
			name:  "bare thought without speaker label stays narration",
			input: "`I am not nervous, just cold.`",
			want:  []story.NarrationPart{{IsNarration: true, Narration: "`I am not nervous, just cold.`"}},
		},
		{
			name:  "unclosed leading asterisk on narration stays narration",
			input: "*This is not a conversation, it is an order.",
			want:  []story.NarrationPart{{IsNarration: true, Narration: "*This is not a conversation, it is an order."}},
		},
		{
			name:  "empty input returns nil",
			input: "   \r\n  ",
			want:  nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := story.ParseSpeakerLines(tc.input, roster)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got:\n%#v\nwant:\n%#v", got, tc.want)
			}
		})
	}
}

func TestParseSpeakerLinesGoldenStructures(t *testing.T) {
	t.Parallel()
	roster := testRoster()
	aria := story.Speaker{Key: "aria", Name: "Aria", Image: "/images/aria_head.png"}
	bram := story.Speaker{Key: "bram", Name: "Bram Thorne", Image: "/images/bram_profile.png"}

	t.Run("double-spaced mixed conversation with legacy narration and background speaker", func(t *testing.T) {
		input := "*Aria pulls you through the crowded tavern toward the counter.*\r\n\r\n" +
			"Aria: \"Okay, so, plan!\" *She spins to face you and sets both palms on the wood.* \"Step one is tea. Step two is *not* getting noticed.\"\r\n\r\n" +
			"Aria: `Is it smart to drag him in here? Probably not. Too late now.`\r\n\r\n" +
			"Bartender: \"What'll it be, travelers?\"\r\n\r\n" +
			"Aria: \"Two mugs of cider.\" *She lowers her voice.* \"And a quiet booth.\"\r\n\r\n" +
			"Notice how the lantern flickers beside her shoulder."

		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{IsNarration: true, Narration: "Aria pulls you through the crowded tavern toward the counter."},
			{
				Speaker: aria,
				Lines: []story.SpeakerLine{
					{Pieces: []story.LinePiece{
						{Kind: story.PieceSpeech, Text: `"Okay, so, plan!"`},
						{Kind: story.PieceAction, Text: "She spins to face you and sets both palms on the wood."},
						{Kind: story.PieceSpeech, Text: `"Step one is tea. Step two is *not* getting noticed."`},
					}},
					{Pieces: []story.LinePiece{
						{Kind: story.PieceInnerThought, Text: "Is it smart to drag him in here? Probably not. Too late now."},
					}},
				},
			},
			{IsNarration: true, Narration: `Bartender: "What'll it be, travelers?"`},
			{
				Speaker: aria,
				Lines: []story.SpeakerLine{{Pieces: []story.LinePiece{
					{Kind: story.PieceSpeech, Text: `"Two mugs of cider."`},
					{Kind: story.PieceAction, Text: "She lowers her voice."},
					{Kind: story.PieceSpeech, Text: `"And a quiet booth."`},
				}}},
			},
			{IsNarration: true, Narration: "Notice how the lantern flickers beside her shoulder."},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})

	t.Run("crowd labels divider and malformed fallback keep surrounding runs intact", func(t *testing.T) {
		input := "???: \"Look at his coat.\" *A tall guard whispers to the clerk.*\n\n" +
			"Bram: *leaning against the doorframe* \"Enough chatter.\" *He taps his boot.* \"Check the ledger.\"\n\n" +
			"Bram: *reaching for the inkwell\" \"Where is the seal?\"\n\n" +
			"Bram: `I told them to lock the side gate.`\n\n" +
			"---\n\n" +
			"`No label on this thought at all.`"

		got := story.ParseSpeakerLines(input, roster)
		want := []story.NarrationPart{
			{IsNarration: true, Narration: `???: "Look at his coat." *A tall guard whispers to the clerk.*`},
			{
				Speaker: bram,
				Lines: []story.SpeakerLine{{Pieces: []story.LinePiece{
					{Kind: story.PieceAction, Text: "leaning against the doorframe"},
					{Kind: story.PieceSpeech, Text: `"Enough chatter."`},
					{Kind: story.PieceAction, Text: "He taps his boot."},
					{Kind: story.PieceSpeech, Text: `"Check the ledger."`},
				}}},
			},
			{IsNarration: true, Narration: `Bram: *reaching for the inkwell" "Where is the seal?"`},
			{
				Speaker: bram,
				Lines:   []story.SpeakerLine{{Pieces: []story.LinePiece{{Kind: story.PieceInnerThought, Text: "I told them to lock the side gate."}}}},
			},
			{IsNarration: true, Narration: "---"},
			{IsNarration: true, Narration: "`No label on this thought at all.`"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got:\n%#v\nwant:\n%#v", got, want)
		}
	})
}

func TestNewSpeakerRosterCarriesColour(t *testing.T) {
	t.Parallel()
	roster := story.NewSpeakerRoster(
		[]world.Character{
			{ID: "aria", CardSheet: world.CardSheet{Name: "Aria", Colour: "#ff9ecb"}},
			{ID: "bram", CardSheet: world.CardSheet{Name: "Bram"}},
		},
		&world.Persona{Key: "hero", CardSheet: world.CardSheet{Name: "Rowan", Colour: "#7fd9ff"}},
	)
	speakers := roster.Speakers()
	if len(speakers) != 3 {
		t.Fatalf("speakers = %d, want 3", len(speakers))
	}
	if speakers[0].Colour != "#ff9ecb" || speakers[1].Colour != "" || speakers[2].Colour != "#7fd9ff" {
		t.Fatalf("speaker colours = [%q %q %q], want [#ff9ecb \"\" #7fd9ff]",
			speakers[0].Colour, speakers[1].Colour, speakers[2].Colour)
	}
}
