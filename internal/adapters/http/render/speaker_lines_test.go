package render_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
)

func TestRenderSpeakerLinesLayoutAndEscaping(t *testing.T) {
	t.Parallel()
	r := newRenderer(t)

	parts := []views.SpeakerPart{
		{
			IsNarration: true,
			Narration:   `Outside, someone whispered "Look!" <script>alert(1)</script>`,
		},
		{
			IsNarration: true,
			Narration:   `![authored scene](data/images/w/scene.png)`,
		},
		{
			SpeakerKey:  "aria",
			SpeakerName: "Aria <V>",
			ImageURL:    "/data/images/w/aria.png",
			Color:       "#ff9ecb",
			Lines: []story.SpeakerLine{
				{Pieces: []story.LinePiece{
					{Kind: story.PieceAction, Text: "She waves <slowly>."},
					{Kind: story.PieceSpeech, Text: `"Hello & welcome."`},
					{Kind: story.PieceInnerThought, Text: "Keep calm <for now>."},
					{Kind: story.PieceAction, Text: "She steps back."},
				}},
				{Pieces: []story.LinePiece{
					{Kind: story.PieceInnerThought, Text: "Second line thought."},
				}},
			},
		},
		{
			SpeakerKey:  "cora",
			SpeakerName: "Cora",
			Color:       "#8ee6a8",
			Lines: []story.SpeakerLine{
				{Pieces: []story.LinePiece{
					{Kind: story.PieceSpeech, Text: `"No portrait here."`},
				}},
			},
		},
	}

	logHTML, err := r.StoryLog(views.StoryLog{
		GameID: 1,
		Entries: []views.Entry{
			{
				ID:           10,
				Time:         "09:30",
				LogType:      "narration",
				Text:         "RAW <TEXT> \"unchanged\"",
				ShowsImages:  true,
				SpeakerParts: parts,
			},
			{
				ID:           11,
				Time:         "09:31",
				LogType:      "narration",
				Text:         "Plain prose fallback.",
				ShowsImages:  false,
				SpeakerParts: nil,
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Raw text preserved for editor.
	if !strings.Contains(logHTML, `data-raw-text="RAW &lt;TEXT&gt; &#34;unchanged&#34;"`) {
		t.Errorf("data-raw-text altered or missing in:\n%s", logHTML)
	}
	// Authored image kept inside .speaker-narration and script escaped.
	if !strings.Contains(logHTML, `<div class="speaker-narration"><p>Outside, someone whispered <q>Look!</q> &lt;script&gt;alert(1)&lt;/script&gt;</p>`) {
		t.Errorf("narration part missing or raw script unescaped:\n%s", logHTML)
	}
	if !strings.Contains(logHTML, `<div class="speaker-narration"><p><img src="data/images/w/scene.png" alt="authored scene" /></p>`) {
		t.Errorf("authored image missing in:\n%s", logHTML)
	}
	// First line of run has portrait, continuation line has empty avatar slot and no second img.
	if !strings.Contains(logHTML, `<div class="speaker-line" style="--speaker-color: #ff9ecb"><span class="avatar-slot"><img class="avatar round" src="/data/images/w/aria.png" alt="Aria &lt;V&gt; portrait"></span>`) {
		t.Errorf("first speaker line missing portrait markup:\n%s", logHTML)
	}
	if !strings.Contains(logHTML, `<div class="speaker-line is-continuation" style="--speaker-color: #ff9ecb"><span class="avatar-slot is-empty" aria-hidden="true"></span><div class="line-body"><div class="thought-box"><div class="thought-text">Second line thought.</div></div></div></div>`) {
		t.Errorf("continuation thought line mismatch:\n%s", logHTML)
	}
	// First speech/action segment of line 0 has label, second speech/action segment after thought box does not repeat label.
	wantLine0Body := `<div class="line-body">` +
		`<div class="speech-line"><span class="speaker-label">Aria &lt;V&gt;:</span> <span class="action">She waves &lt;slowly&gt;.</span> <span class="speech">&#34;Hello &amp; welcome.&#34;</span></div>` +
		`<div class="thought-box"><div class="thought-text">Keep calm &lt;for now&gt;.</div></div>` +
		`<div class="speech-line"><span class="action">She steps back.</span></div>` +
		`</div>`
	if !strings.Contains(logHTML, wantLine0Body) {
		t.Errorf("line 0 body mismatch:\nwant: %s\nin:\n%s", wantLine0Body, logHTML)
	}
	// Portraitless speaker has .no-avatar and no .avatar-slot.
	if !strings.Contains(logHTML, `<div class="speaker-line no-avatar" style="--speaker-color: #8ee6a8"><div class="line-body"><div class="speech-line"><span class="speaker-label">Cora:</span> <span class="speech">&#34;No portrait here.&#34;</span></div></div></div>`) {
		t.Errorf("portraitless speaker mismatch:\n%s", logHTML)
	}
	// No THOUGHTS header anywhere.
	if strings.Contains(logHTML, "THOUGHTS") || strings.Contains(logHTML, "thought-header") {
		t.Errorf("unexpected thought header in:\n%s", logHTML)
	}
	// Plain fallback entry stays standard Markdown.
	if !strings.Contains(logHTML, `<span class="text"><p>Plain prose fallback.</p>`) {
		t.Errorf("plain prose fallback mismatch:\n%s", logHTML)
	}

	// Non-authored Narration drops standalone image lines without an empty .speaker-narration div.
	histHTML, err := r.StoryHistory(views.StoryHistory{
		GameID:        1,
		Page:          1,
		TotalPages:    1,
		PageSize:      views.StoryWindowSize,
		TotalMessages: 1,
		FirstIndex:    1,
		LastIndex:     1,
		Entries: []views.StoryHistoryEntry{{
			Index:        1,
			ID:           20,
			Time:         "09:32",
			Kind:         story.MessageNarration,
			LogType:      "narration",
			KindLabel:    "Narration",
			Text:         "ignored",
			ShowsImages:  false,
			SpeakerParts: parts,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(histHTML, `<div class="speaker-narration"></div>`) {
		t.Errorf("non-authored image produced empty speaker-narration div:\n%s", histHTML)
	}
	if strings.Contains(histHTML, `data/images/w/scene.png`) {
		t.Errorf("non-authored narration leaked image:\n%s", histHTML)
	}
	if !strings.Contains(histHTML, `class="speaker-line" style="--speaker-color: #ff9ecb"`) {
		t.Errorf("story history missing Layout 2 speaker line:\n%s", histHTML)
	}
}
