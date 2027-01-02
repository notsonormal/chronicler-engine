package scenarios_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/harness"
)

func speakerMarkupSeed(openingSpeaker, gameSpeaker bool) harness.Option {
	return harness.WithSeed(func(s *ports.Shipped) {
		s.Presets = append(s.Presets,
			preset.Preset{
				ID:             "sys_speaker_on",
				Name:           "Speaker On",
				Type:           preset.System,
				Role:           "Narrator.",
				AllowedModes:   []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				ResponseLength: preset.LengthModerate,
				SpeakerMarkup:  true,
			},
			preset.Preset{
				ID:             "sys_speaker_off",
				Name:           "Speaker Off",
				Type:           preset.System,
				Role:           "Narrator.",
				AllowedModes:   []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
				ResponseLength: preset.LengthModerate,
				SpeakerMarkup:  false,
			},
		)
		bundle := s.DefaultSettings.ModeDefaults[world.ModeNovel]
		bundle.System = "sys_speaker_off"
		if gameSpeaker {
			bundle.System = "sys_speaker_on"
		}
		s.DefaultSettings.ModeDefaults[world.ModeNovel] = bundle
		w := &s.Worlds[0]
		w.DefaultRoomImage = "data/images/a.png"
		for ri := range w.Map.Regions {
			for rmi := range w.Map.Regions[ri].Rooms {
				if w.Map.Regions[ri].Rooms[rmi].ImagePath != "" {
					w.Map.Regions[ri].Rooms[rmi].ImagePath = "data/images/a.png"
				}
			}
		}
		if openingSpeaker {
			w.SystemPreset = "sys_speaker_on"
		} else {
			w.SystemPreset = "sys_speaker_off"
		}
		w.Scenarios[0].Text = "Aria: \"Welcome to the hall.\"\n\n![Hall](data/images/a.png)"
		w.Characters = []world.Character{
			{
				ID:       "aria",
				WorldKey: w.Key,
				CardSheet: world.CardSheet{
					Name:          "Aria",
					HeadshotImage: "data/images/a.png",
					ProfileImage:  "data/images/a.png",
				},
			},
			{
				ID:       "bram",
				WorldKey: w.Key,
				CardSheet: world.CardSheet{
					Name:         "Bram",
					ProfileImage: "data/images/a.png",
				},
			},
			{
				ID:        "cora",
				WorldKey:  w.Key,
				CardSheet: world.CardSheet{Name: "Cora"},
			},
		}
		for i := range s.Personas {
			if s.Personas[i].WorldKey == w.Key || s.Personas[i].Key == "amy" {
				s.Personas[i].Name = "Julian"
				s.Personas[i].HeadshotImage = "data/images/a.png"
			}
		}
	})
}

var speakerStyleRe = regexp.MustCompile(`<div class="speaker-line[^"]*" style="--speaker-color:\s*([^"]+)">`)

// [docs/specs/speaker_lines.md] SCENARIO: 1
func TestSpeakerLinesRenderLayoutAndColorsInStoryLogAndHistory(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, speakerMarkupSeed(true, true))

	narration := "Rain beats against the glass.\n\n" +
		"Aria: *She sets down the cup.* \"Listen closely.\"\n" +
		"Aria: `Did anyone else hear that?`\n" +
		"Bram: \"Holding the door.\"\n" +
		"Cora: \"No portrait on mine.\"\n" +
		"Waitress: \"More tea?\"\n" +
		"Aria: *unclosed action.\n" +
		"![ignored](data/images/ignored.png)\n" +
		"Aria: \"Stay sharp <friend>.\"\n" +
		"Julian: \"Count me in.\"\n\n" +
		"Notice the lantern dimming in the corner."

	a.Model.Queue("narration", mock.Reply{Text: narration})
	a.Run("step inside")

	roomID := a.Rows()[0].State.CurrentRoomID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		_, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageNarration,
			Swipe: story.NewSwipe{Text: "Aria: \"Still the same colour.\"", State: story.SwipeState{CurrentRoomID: roomID}},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	logHTML := a.Screen("story-log")
	histHTML := a.Screen("story-history&history_page=1")

	for label, body := range map[string]string{
		"story-log":     logHTML,
		"story-history": histHTML,
	} {
		for _, want := range []string{
			`<div class="speaker-narration"><p>Rain beats against the glass.</p>`,
			`<img src="data/images/a.png" alt="Hall" />`,
			`<img class="avatar round" src="/data/images/a.png" alt="Aria portrait">`,
			`<img class="avatar round" src="/data/images/a.png" alt="Bram portrait">`,
			`<div class="speaker-line is-continuation" style="--speaker-color:`,
			`<span class="avatar-slot is-empty" aria-hidden="true"></span>`,
			`<div class="speaker-line no-avatar" style="--speaker-color:`,
			`<span class="speaker-label">Aria:</span> <span class="action">She sets down the cup.</span> <span class="speech">&#34;Listen closely.&#34;</span>`,
			`<span class="speaker-label">Bram:</span> <span class="speech">&#34;Holding the door.&#34;</span>`,
			`<div class="thought-box"><div class="thought-text">Did anyone else hear that?</div></div>`,
			`<span class="speech">&#34;Stay sharp &lt;friend&gt;.&#34;</span>`,
			`<img class="avatar round" src="/data/images/a.png" alt="Julian portrait">`,
			`Waitress: <q>More tea?</q>`,
			`Aria: *unclosed action.`,
			`<div class="speaker-narration"><p>Notice the lantern dimming in the corner.</p>`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %s\nin:\n%s", label, want, body)
			}
		}
		for _, forbid := range []string{
			`<img src="data/images/ignored.png"`,
			`<div class="speaker-narration"></div>`,
			`THOUGHTS`,
			`thought-header`,
		} {
			if strings.Contains(body, forbid) {
				t.Errorf("%s must not contain %s", label, forbid)
			}
		}
	}

	logColors := speakerStyleRe.FindAllStringSubmatch(logHTML, -1)
	histColors := speakerStyleRe.FindAllStringSubmatch(histHTML, -1)
	if len(logColors) == 0 || len(logColors) != len(histColors) {
		t.Fatalf("color match count log=%d hist=%d", len(logColors), len(histColors))
	}
	for i := range logColors {
		if logColors[i][1] != histColors[i][1] {
			t.Errorf("line %d color mismatch log=%s hist=%s", i, logColors[i][1], histColors[i][1])
		}
	}
	// First Aria run (opening) and last Aria line share the exact same color.
	if logColors[0][1] != logColors[len(logColors)-1][1] {
		t.Errorf("Aria color drifted from %s to %s", logColors[0][1], logColors[len(logColors)-1][1])
	}
}

// [docs/specs/speaker_lines.md] SCENARIO: 2
func TestSpeakerLinesFollowWorldPresetForOpeningGamePresetForNarrationsAndIgnoreInputs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// World preset OFF, Game preset ON.
	a := harness.New(t, speakerMarkupSeed(false, true))
	roomID := a.Rows()[0].State.CurrentRoomID
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Presets.System = "sys_speaker_on"
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	a.Model.Queue("narration", mock.Reply{Text: "Aria: \"Regular narration.\""})
	a.Run("Aria: \"Typed input.\"")

	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		st := story.SwipeState{CurrentRoomID: roomID}
		if _, err := tx.SaveText(story.NewMessage{
			Kind:  story.MessageImpersonateInput,
			Swipe: story.NewSwipe{Text: "Julian: \"Impersonated.\"", State: st},
		}); err != nil {
			return err
		}
		_, err := tx.AddEvent(story.NewMessage{
			Kind: story.MessageEventNarration,
			Swipe: story.NewSwipe{
				Text:        "Bram: \"Event speech.\"",
				EventRecord: &story.EventRecord{TriggerKey: "ev1", Name: "Bell", Direction: "Ring."},
				State:       st,
			},
		})
		return err
	}); err != nil {
		t.Fatal(err)
	}

	logEntries := entries(a.Screen("story-log"))
	if len(logEntries) != 5 {
		t.Fatalf("entries = %d, want 5", len(logEntries))
	}
	if strings.Contains(logEntries[0], `class="speaker-line"`) {
		t.Errorf("opening narration should be plain when world preset is off:\n%s", logEntries[0])
	}
	if strings.Contains(logEntries[1], `class="speaker-line"`) {
		t.Errorf("typed input must never render speaker lines:\n%s", logEntries[1])
	}
	if !strings.Contains(logEntries[2], `class="speaker-line`) {
		t.Errorf("regular narration should render speaker lines:\n%s", logEntries[2])
	}
	if strings.Contains(logEntries[3], `class="speaker-line"`) {
		t.Errorf("impersonate input must never render speaker lines:\n%s", logEntries[3])
	}
	if !strings.Contains(logEntries[4], `class="speaker-line`) {
		t.Errorf("event narration should render speaker lines:\n%s", logEntries[4])
	}

	// Switch Game preset mid-Game to OFF: stored Narrations immediately render plain.
	if err := a.Store.Update(ctx, a.Game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Presets.System = "sys_speaker_off"
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{a.Screen("story-log"), a.Screen("story-history&history_page=1")} {
		if strings.Contains(body, `class="speaker-line`) {
			t.Errorf("mid-Game switch to off should render plain everywhere:\n%s", body)
		}
	}

	// World preset ON while Game preset OFF: opening uses speaker lines, regular Narration stays plain.
	b := harness.New(t, speakerMarkupSeed(true, false))
	if err := b.Store.Update(ctx, b.Game, func(tx ports.GameTx) error {
		g, err := tx.Game()
		if err != nil {
			return err
		}
		g.Settings.Presets.System = "sys_speaker_off"
		return tx.UpdateGameSettings(g.DisplayName, g.Settings)
	}); err != nil {
		t.Fatal(err)
	}
	b.Model.Queue("narration", mock.Reply{Text: "Aria: \"Regular stays plain.\""})
	b.Run("look")
	bEntries := entries(b.Screen("story-log"))
	if !strings.Contains(bEntries[0], `class="speaker-line`) {
		t.Errorf("opening should use world preset on:\n%s", bEntries[0])
	}
	if strings.Contains(bEntries[2], `class="speaker-line`) {
		t.Errorf("regular narration should stay plain when game preset is off:\n%s", bEntries[2])
	}
}

// [docs/specs/speaker_lines.md] SCENARIO: 3
func TestSpeakerLinesPreserveRawTextAcrossEditRewriteImpersonateExportAndPrompt(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := harness.New(t, speakerMarkupSeed(true, true))

	rawNarration := "Aria: \"First words.\" `Secret thought.`"
	a.Model.Queue("narration", mock.Reply{Text: rawNarration})
	a.Run("ask Aria")
	narr := a.Last()

	logHTML := a.Screen("story-log")
	if !strings.Contains(logHTML, "data-raw-text=\"Aria: &#34;First words.&#34; `Secret thought.`\"") {
		t.Fatalf("story log missing raw text attr:\n%s", logHTML)
	}

	// Rewrite sees the unchanged stored text.
	a.Model.Queue("narration", mock.Reply{Text: "Aria: \"Rewritten words.\""})
	postExpectEmpty200(t, a, "/rewrite", url.Values{
		"message": {fmt.Sprint(narr.ID)},
		"request": {"Adjust tone"},
	})
	a.Done()
	var sawRewriteSource bool
	for _, req := range a.Model.Requests() {
		if strings.Contains(reqAllPrompts(req), rawNarration) {
			sawRewriteSource = true
		}
	}
	if !sawRewriteSource {
		t.Fatalf("rewrite prompt did not receive raw stored text %q", rawNarration)
	}

	// Edit saves raw text directly.
	editedRaw := "Aria: *She smiles.* \"Edited words.\" `New thought.`"
	postExpectEmpty200(t, a, fmt.Sprintf("/history/%d", narr.ID), url.Values{"text": {editedRaw}})
	if got := a.Last().Text; got != editedRaw {
		t.Fatalf("edited text = %q, want %q", got, editedRaw)
	}

	// Narrator prompt context receives raw stored text.
	nextPrompt, err := a.StoryView.NextNarratorPrompt(ctx, a.Game, "reply")
	if err != nil {
		t.Fatal(err)
	}
	var promptTexts strings.Builder
	for _, m := range nextPrompt.Narration.History {
		promptTexts.WriteString(m.Text)
		promptTexts.WriteByte('\n')
	}
	if !strings.Contains(promptTexts.String(), editedRaw) {
		t.Fatalf("narrator prompt history missing raw text %q:\n%s", editedRaw, promptTexts.String())
	}

	// Impersonate sees raw stored text in history.
	beforeReqs := len(a.Model.Requests())
	a.Model.Queue("narration", mock.Reply{Text: "I nod and step closer."})
	a.Run("/impersonate")
	var sawInImpersonate bool
	for _, req := range a.Model.Requests()[beforeReqs:] {
		if req.Purpose == "narrator" && strings.Contains(reqAllPrompts(req), editedRaw) {
			sawInImpersonate = true
		}
	}
	if !sawInImpersonate {
		t.Fatalf("impersonate prompt did not receive raw stored text %q", editedRaw)
	}

	// Export preserves raw stored text.
	expRec := a.Get(fmt.Sprintf("/games/%d/export", a.Game))
	if expRec.Code != 200 {
		t.Fatalf("GET export = %d %s", expRec.Code, expRec.Body)
	}
	zr, err := zip.NewReader(bytes.NewReader(expRec.Body.Bytes()), int64(expRec.Body.Len()))
	if err != nil {
		t.Fatal(err)
	}
	var exportedRaw bool
	for _, f := range zr.File {
		if f.Name != "game.json" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		var gf struct {
			Messages []struct {
				Swipes []struct {
					Text string `json:"text"`
				} `json:"swipes"`
			} `json:"messages"`
		}
		if err := json.Unmarshal(b, &gf); err != nil {
			t.Fatal(err)
		}
		for _, m := range gf.Messages {
			for _, sw := range m.Swipes {
				if sw.Text == editedRaw {
					exportedRaw = true
				}
			}
		}
	}
	if !exportedRaw {
		t.Fatalf("exported game.json missing raw text %q", editedRaw)
	}
}

// [docs/specs/speaker_lines.md] SCENARIO: 4
func TestSpeakerLinesUseReadableCardColourAndFallBackToPalette(t *testing.T) {
	t.Parallel()
	a := harness.New(t, harness.WithSeed(func(s *ports.Shipped) {
		s.Presets = append(s.Presets, preset.Preset{
			ID:             "sys_speaker_on",
			Name:           "Speaker On",
			Type:           preset.System,
			Role:           "Narrator.",
			AllowedModes:   []world.NarratorMode{world.ModeNovel, world.ModeInteractiveFiction},
			ResponseLength: preset.LengthModerate,
			SpeakerMarkup:  true,
		})
		bundle := s.DefaultSettings.ModeDefaults[world.ModeNovel]
		bundle.System = "sys_speaker_on"
		s.DefaultSettings.ModeDefaults[world.ModeNovel] = bundle
		w := &s.Worlds[0]
		w.SystemPreset = "sys_speaker_on"
		w.Scenarios[0].Text = "Aria: \"Opening line.\""
		w.Characters = []world.Character{
			{
				ID:        "aria",
				WorldKey:  w.Key,
				CardSheet: world.CardSheet{Name: "Aria", Colour: "#aabbcc"},
			},
			{
				ID:        "bram",
				WorldKey:  w.Key,
				CardSheet: world.CardSheet{Name: "Bram", Colour: "#222244"},
			},
			{
				ID:        "cora",
				WorldKey:  w.Key,
				CardSheet: world.CardSheet{Name: "Cora"},
			},
		}
		for i := range s.Personas {
			if s.Personas[i].WorldKey == w.Key || s.Personas[i].Key == "amy" {
				s.Personas[i].Name = "Julian"
				s.Personas[i].Colour = "#ffd17a"
			}
		}
	}))

	a.Model.Queue("narration", mock.Reply{
		Text: "Aria: \"Card colour.\"\nBram: \"Dark fallback.\"\nCora: \"Empty fallback.\"\nJulian: \"Persona card colour.\"",
	})
	a.Run("speak")

	for label, body := range map[string]string{
		"story-log":     a.Screen("story-log"),
		"story-history": a.Screen("story-history&history_page=1"),
	} {
		if !strings.Contains(body, `--speaker-color: #aabbcc`) {
			t.Errorf("%s missing Aria readable card colour #aabbcc:\n%s", label, body)
		}
		if !strings.Contains(body, `--speaker-color: #ffd17a`) {
			t.Errorf("%s missing Julian persona card colour #ffd17a:\n%s", label, body)
		}
		if strings.Contains(body, `#222244`) {
			t.Errorf("%s must not use low-contrast dark colour #222244:\n%s", label, body)
		}
		matches := speakerStyleRe.FindAllStringSubmatch(body, -1)
		// Opening (Aria) + 4 lines in Narration = 5 speaker-line blocks.
		if len(matches) != 5 {
			t.Fatalf("%s speaker-line count = %d, want 5\n%s", label, len(matches), body)
		}
		bramColor := matches[2][1]
		coraColor := matches[3][1]
		if !world.HasReadableDarkContrast(bramColor) || !world.HasReadableDarkContrast(coraColor) || bramColor == coraColor {
			t.Errorf("%s fallback colours bram=%q cora=%q invalid or colliding", label, bramColor, coraColor)
		}
	}
}
