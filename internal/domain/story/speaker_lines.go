package story

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type Speaker struct {
	Key       string
	Name      string
	Image     string
	Colour    string
	IsPersona bool
}

type firstNameEntry struct {
	speaker   Speaker
	ambiguous bool
}

// SpeakerRoster resolves speaker labels against a World's Characters and a Persona.
// Full names always take precedence over bare first names; ambiguous first names are ignored.
type SpeakerRoster struct {
	speakers   []Speaker
	fullNames  map[string]Speaker
	firstNames map[string]firstNameEntry
}

// Speakers returns the roster's speakers in deterministic order (Characters in
// input order, then Persona if present).
func (r SpeakerRoster) Speakers() []Speaker {
	return slices.Clone(r.speakers)
}

func NewSpeakerRoster(chars []world.Character, persona *world.Persona) SpeakerRoster {
	r := SpeakerRoster{
		fullNames:  make(map[string]Speaker, len(chars)+1),
		firstNames: make(map[string]firstNameEntry, len(chars)+1),
	}
	for _, ch := range chars {
		r.add(Speaker{
			Key:       characterSpeakerKey(ch),
			Name:      strings.TrimSpace(ch.Name),
			Image:     ch.PreferredImage(),
			Colour:    ch.Colour,
			IsPersona: false,
		})
	}
	if persona != nil {
		r.add(Speaker{
			Key:       "persona",
			Name:      strings.TrimSpace(persona.Name),
			Image:     persona.PreferredImage(),
			Colour:    persona.Colour,
			IsPersona: true,
		})
	}
	return r
}

func characterSpeakerKey(ch world.Character) string {
	if ch.ID != "" {
		return string(ch.ID)
	}
	return "char:" + normalizeSpeakerName(ch.Name)
}

func (r *SpeakerRoster) add(sp Speaker) {
	full := normalizeSpeakerName(sp.Name)
	if full == "" {
		return
	}
	if _, exists := r.fullNames[full]; !exists {
		r.fullNames[full] = sp
	}
	r.speakers = append(r.speakers, sp)
	fields := strings.Fields(full)
	if len(fields) == 0 {
		return
	}
	first := fields[0]
	if existing, exists := r.firstNames[first]; exists {
		if existing.speaker.Key != sp.Key {
			existing.ambiguous = true
			r.firstNames[first] = existing
		}
		return
	}
	r.firstNames[first] = firstNameEntry{speaker: sp}
}

func (r SpeakerRoster) resolve(rawName string) (Speaker, bool) {
	norm := normalizeSpeakerName(rawName)
	if norm == "" {
		return Speaker{}, false
	}
	if sp, ok := r.fullNames[norm]; ok {
		return sp, true
	}
	if entry, ok := r.firstNames[norm]; ok && !entry.ambiguous {
		return entry.speaker, true
	}
	return Speaker{}, false
}

func normalizeSpeakerName(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), " "))
}

type PieceKind string

const (
	PieceSpeech       PieceKind = "speech"
	PieceAction       PieceKind = "action"
	PieceInnerThought PieceKind = "inner_thought"
)

type LinePiece struct {
	Kind PieceKind
	Text string
}

type SpeakerLine struct {
	Pieces []LinePiece
}

type NarrationPart struct {
	IsNarration bool
	Narration   string
	Speaker     Speaker
	Lines       []SpeakerLine
}

// UseSpeakerMarkup keeps the single rule for when a Message renders as speaker lines.
func UseSpeakerMarkup(msgKind MessageKind, gamePreset, worldPreset *preset.Preset) bool {
	switch msgKind {
	case MessageOpeningNarration:
		return worldPreset != nil && worldPreset.SpeakerMarkup
	case MessageNarration, MessageEventNarration:
		return gamePreset != nil && gamePreset.SpeakerMarkup
	case MessageTypedInput, MessageImpersonateInput:
		return false
	default:
		return false
	}
}

// ParseSpeakerLines splits a Narration into narration paragraphs and merged speaker runs.
// Malformed lines fall back to narration without dropping text.
func ParseSpeakerLines(text string, roster SpeakerRoster) []NarrationPart {
	normalized := strings.ReplaceAll(text, "\r\n", "\n")
	rawLines := strings.Split(normalized, "\n")

	var parts []NarrationPart
	var activeRun *NarrationPart

	flushRun := func() {
		if activeRun == nil {
			return
		}
		parts = append(parts, *activeRun)
		activeRun = nil
	}

	for _, rawLine := range rawLines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		if isStandaloneImageLine(line) {
			flushRun()
			parts = append(parts, NarrationPart{
				IsNarration: true,
				Narration:   line,
			})
			continue
		}
		if sp, sl, ok := parseSpeakerLine(line, roster); ok {
			if activeRun != nil && activeRun.Speaker.Key == sp.Key {
				activeRun.Lines = append(activeRun.Lines, sl)
			} else {
				flushRun()
				activeRun = &NarrationPart{
					Speaker: sp,
					Lines:   []SpeakerLine{sl},
				}
			}
			continue
		}
		flushRun()
		parts = append(parts, NarrationPart{
			IsNarration: true,
			Narration:   stripOuterSingleAsterisks(line),
		})
	}

	flushRun()
	return parts
}

func parseSpeakerLine(line string, roster SpeakerRoster) (Speaker, SpeakerLine, bool) {
	rawName, rawBody, hasColon := strings.Cut(line, ":")
	if !hasColon {
		return Speaker{}, SpeakerLine{}, false
	}
	sp, known := roster.resolve(rawName)
	if !known {
		return Speaker{}, SpeakerLine{}, false
	}
	body := strings.TrimSpace(rawBody)
	if body == "" {
		return Speaker{}, SpeakerLine{}, false
	}
	pieces, ok := parseSpeakerBody(body)
	if !ok || len(pieces) == 0 {
		return Speaker{}, SpeakerLine{}, false
	}
	return sp, SpeakerLine{Pieces: pieces}, true
}

func parseSpeakerBody(body string) ([]LinePiece, bool) {
	var pieces []LinePiece
	actionStart := 0
	i := 0

	appendAction := func(raw string) bool {
		cleaned, ok := parseActionPiece(raw)
		if !ok {
			return false
		}
		if cleaned != "" {
			pieces = append(pieces, LinePiece{Kind: PieceAction, Text: cleaned})
		}
		return true
	}

	for i < len(body) {
		r, size := utf8.DecodeRuneInString(body[i:])
		switch r {
		case '"', '“':
			if !appendAction(body[actionStart:i]) {
				return nil, false
			}
			closing := "\""
			if r == '“' {
				closing = "”"
			}
			contentStart := i + size
			closeRel := strings.Index(body[contentStart:], closing)
			if closeRel < 0 {
				return nil, false
			}
			inner := body[contentStart : contentStart+closeRel]
			if strings.TrimSpace(inner) == "" {
				return nil, false
			}
			closeEnd := contentStart + closeRel + len(closing)
			pieces = append(pieces, LinePiece{Kind: PieceSpeech, Text: body[i:closeEnd]})
			i = closeEnd
			actionStart = i
		case '”':
			return nil, false
		case '`':
			if !appendAction(body[actionStart:i]) {
				return nil, false
			}
			marks := 1
			if strings.HasPrefix(body[i:], "``") {
				marks = 2
			}
			delim := body[i : i+marks]
			contentStart := i + marks
			closeRel := strings.Index(body[contentStart:], delim)
			if closeRel < 0 {
				return nil, false
			}
			inner := strings.TrimSpace(body[contentStart : contentStart+closeRel])
			if inner == "" {
				return nil, false
			}
			pieces = append(pieces, LinePiece{Kind: PieceInnerThought, Text: inner})
			i = contentStart + closeRel + marks
			actionStart = i
		default:
			i += size
		}
	}

	if !appendAction(body[actionStart:]) {
		return nil, false
	}
	if len(pieces) == 0 {
		return nil, false
	}
	return pieces, true
}

func parseActionPiece(raw string) (string, bool) {
	gap := strings.TrimSpace(raw)
	if gap == "" {
		return "", true
	}
	cleaned, ok := stripActionAsterisks(gap)
	if !ok {
		return "", false
	}
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "", false
	}
	return cleaned, true
}

func stripOuterSingleAsterisks(line string) string {
	if isWrappedSingleAsterisk(line) {
		inner := strings.TrimSpace(line[1 : len(line)-1])
		if inner != "" {
			return inner
		}
	}
	return line
}

func isWrappedSingleAsterisk(s string) bool {
	return len(s) > 2 &&
		s[0] == '*' && s[len(s)-1] == '*' &&
		!strings.HasPrefix(s, "**") && !strings.HasSuffix(s, "**") &&
		strings.Count(s, "*") == 2
}

func stripActionAsterisks(s string) (string, bool) {
	if !strings.ContainsRune(s, '*') {
		return s, true
	}
	var b strings.Builder
	b.Grow(len(s))
	i := 0
	for i < len(s) {
		if s[i] != '*' {
			b.WriteByte(s[i])
			i++
			continue
		}
		if strings.HasPrefix(s[i:], "***") {
			return "", false
		}
		if strings.HasPrefix(s[i:], "**") {
			inner, next, ok := readPairedBoldAsteriskSpan(s, i+2)
			if !ok {
				return "", false
			}
			b.WriteString(inner)
			i = next
			continue
		}
		inner, next, ok := readPairedSingleAsteriskSpan(s, i+1)
		if !ok {
			return "", false
		}
		b.WriteString(inner)
		i = next
	}
	return b.String(), true
}

func readPairedBoldAsteriskSpan(s string, start int) (string, int, bool) {
	closeRel := strings.Index(s[start:], "**")
	if closeRel <= 0 {
		return "", 0, false
	}
	innerRaw := s[start : start+closeRel]
	if strings.TrimSpace(innerRaw) == "" {
		return "", 0, false
	}
	inner, ok := stripActionAsterisks(innerRaw)
	if !ok {
		return "", 0, false
	}
	return inner, start + closeRel + 2, true
}

func readPairedSingleAsteriskSpan(s string, start int) (string, int, bool) {
	j := start
	for j < len(s) {
		if s[j] != '*' {
			j++
			continue
		}
		if strings.HasPrefix(s[j:], "***") {
			return "", 0, false
		}
		if strings.HasPrefix(s[j:], "**") {
			_, next, ok := readPairedBoldAsteriskSpan(s, j+2)
			if !ok {
				return "", 0, false
			}
			j = next
			continue
		}
		innerRaw := s[start:j]
		if strings.TrimSpace(innerRaw) == "" {
			return "", 0, false
		}
		inner, ok := stripActionAsterisks(innerRaw)
		if !ok {
			return "", 0, false
		}
		return inner, j + 1, true
	}
	return "", 0, false
}

func isStandaloneImageLine(line string) bool {
	i := 0
	count := 0
	for i < len(line) {
		for i < len(line) && (line[i] == ' ' || line[i] == '\t') {
			i++
		}
		if i >= len(line) {
			break
		}
		if !strings.HasPrefix(line[i:], "![") {
			return false
		}
		closeBracket := strings.IndexByte(line[i+2:], ']')
		if closeBracket < 0 {
			return false
		}
		afterBracket := i + 2 + closeBracket + 1
		if afterBracket >= len(line) || line[afterBracket] != '(' {
			return false
		}
		urlStart := afterBracket + 1
		closeParen := strings.IndexByte(line[urlStart:], ')')
		if closeParen < 0 {
			return false
		}
		if strings.TrimSpace(line[urlStart:urlStart+closeParen]) == "" {
			return false
		}
		i = urlStart + closeParen + 1
		count++
	}
	return count > 0
}
