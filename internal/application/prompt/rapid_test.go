package prompt_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/application/prompt"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

func TestRapidTokenBudgetInvariants(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(rt *rapid.T) {
		b := prompt.Budget{
			MaxContext: rapid.IntRange(0, 32768).Draw(rt, "maxContext"),
			MaxHistory: rapid.IntRange(0, 32768).Draw(rt, "maxHistory"),
			MaxOutput:  rapid.IntRange(0, 16384).Draw(rt, "maxOutput"),
		}
		systemTokens := rapid.IntRange(0, 40000).Draw(rt, "systemTokens")
		afterTokens := rapid.IntRange(0, 40000).Draw(rt, "afterTokens")

		promptTokens := systemTokens + afterTokens
		got, err := b.ResponseTokens(systemTokens, afterTokens)
		var overflow *prompt.OverflowError
		if promptTokens > b.InputLimit() || b.MaxOutput <= 0 || promptTokens+256 >= b.MaxContext {
			if !errors.As(err, &overflow) {
				rt.Fatalf("expected *OverflowError for budget=%+v sys=%d after=%d limit=%d, got (%d, %v)", b, systemTokens, afterTokens, b.InputLimit(), got, err)
			}
			return
		}
		if err != nil {
			if !errors.As(err, &overflow) {
				rt.Fatalf("unexpected error type %T: %v", err, err)
			}
			return
		}
		if got < 1 || got > b.MaxOutput {
			rt.Fatalf("ResponseTokens returned %d outside [1, %d]", got, b.MaxOutput)
		}
		if promptTokens+got+256 > b.MaxContext {
			rt.Fatalf("prompt %d + response %d + margin exceeded MaxContext %d", promptTokens, got, b.MaxContext)
		}
	})
}

var nonEmptyTemplateMarker = regexp.MustCompile(`\{\{(?:[^}]|\}[^}])+\}\}`)

func TestRapidSanitizeAndImageRemovalInvariants(t *testing.T) {
	t.Parallel()
	pieces := []string{
		"plain ", "hello\n", "{{user}}", "{{system}}", "{{}}", "{{a{{b}}c}}", "{{open", "close}}",
		"![alt](data/images/a.png)", "![nested ![in](x.png)](y.png)\n\n", "[link](https://example.com)", "\n\n",
	}
	rapid.Check(t, func(rt *rapid.T) {
		count := rapid.IntRange(0, 12).Draw(rt, "count")
		var sb strings.Builder
		for range count {
			sb.WriteString(rapid.SampledFrom(pieces).Draw(rt, "piece"))
		}
		input := sb.String()

		once := prompt.SanitizeForPrompt(input)
		twice := prompt.SanitizeForPrompt(once)
		if once != twice {
			rt.Fatalf("SanitizeForPrompt not idempotent:\nonce:  %q\ntwice: %q", once, twice)
		}
		if m := nonEmptyTemplateMarker.FindString(once); m != "" {
			rt.Fatalf("SanitizeForPrompt left non-empty template marker %q in %q", m, once)
		}

		imgOnce := prompt.RemoveImages([]ports.Message{{Role: ports.RoleUser, Text: input}})
		imgTwice := prompt.RemoveImages(imgOnce)
		if imgOnce[0].Text != imgTwice[0].Text {
			rt.Fatalf("RemoveImages not idempotent:\nonce:  %q\ntwice: %q", imgOnce[0].Text, imgTwice[0].Text)
		}
		if strings.Contains(imgOnce[0].Text, "![alt](data/images/a.png)") || strings.Contains(imgOnce[0].Text, "![in](x.png)") {
			rt.Fatalf("RemoveImages left image line in %q", imgOnce[0].Text)
		}
	})
}

func TestRapidTemplateRenderDoesNotRecursivelyExpand(t *testing.T) {
	t.Parallel()
	tokens := []string{
		"{{user}}", "{{persona_description}}", "{{persona_personality}}",
		"{{persona_background}}", "{{narrative_perspective}}", "{{narrative_tense}}",
		"{{option_count}}", "{{response_length}}", "WORD", " ",
	}
	rapid.Check(t, func(rt *rapid.T) {
		v := preset.NewVars(rapid.SampledFrom(tokens).Draw(rt, "user"))
		v.PersonaDescription = rapid.SampledFrom(tokens).Draw(rt, "desc")
		v.PersonaPersonality = rapid.SampledFrom(tokens).Draw(rt, "pers")
		v.PersonaBackground = rapid.SampledFrom(tokens).Draw(rt, "bg")
		v.NarrativePerspective = "second"
		v.NarrativeTense = "present"
		v.OptionCount = "4"
		v.ResponseLength = "short"

		values := map[string]string{
			"{{user}}":                  v.User,
			"{{persona_description}}":   v.PersonaDescription,
			"{{persona_personality}}":   v.PersonaPersonality,
			"{{persona_background}}":    v.PersonaBackground,
			"{{narrative_perspective}}": v.NarrativePerspective,
			"{{narrative_tense}}":       v.NarrativeTense,
			"{{option_count}}":          v.OptionCount,
			"{{response_length}}":       v.ResponseLength,
		}
		placeholders := []string{
			"{{user}}", "{{persona_description}}", "{{persona_personality}}",
			"{{persona_background}}", "{{narrative_perspective}}", "{{narrative_tense}}",
			"{{option_count}}", "{{response_length}}",
		}
		count := rapid.IntRange(2, 6).Draw(rt, "placeholderCount")
		var tmplParts, wantParts []string
		for range count {
			ph := rapid.SampledFrom(placeholders).Draw(rt, "placeholder")
			tmplParts = append(tmplParts, ph)
			wantParts = append(wantParts, values[ph])
		}
		tmpl := strings.Join(tmplParts, "|")
		want := strings.Join(wantParts, "|")
		if got := v.Render(tmpl); got != want {
			rt.Fatalf("Render(%q) = %q, want exact %q (no re-expansion)", tmpl, got, want)
		}
	})
}
