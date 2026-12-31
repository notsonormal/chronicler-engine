package prompt

import (
	"regexp"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/preset"
)

// imageLine matches a Markdown image with its trailing blank lines, so removing an image between
// two paragraphs leaves one blank line between them.
var imageLine = regexp.MustCompile(`!\[[^\]\n]*\]\([^\s()]+\)[ \t]*(\r?\n[ \t]*)*`)

func RemoveImages(parts []ports.Message) []ports.Message {
	clean := make([]ports.Message, len(parts))
	for i, part := range parts {
		text := imageLine.ReplaceAllString(part.Text, "")
		for strings.Contains(text, "![") {
			next := imageLine.ReplaceAllString(text, "")
			if next == text {
				break
			}
			text = next
		}
		clean[i] = ports.Message{Role: part.Role, Text: text}
	}
	return clean
}

// Strips Markdown images from msgs and parts while keeping each message's parts concatenating to its cleaned text.
func RemoveImagesWithParts(msgs []ports.Message, parts []Part) ([]ports.Message, []Part) {
	cleanMsgs := RemoveImages(msgs)
	if len(parts) == 0 {
		return cleanMsgs, nil
	}
	byMsg := make([][]int, len(msgs))
	for i, p := range parts {
		if p.Message >= 0 && p.Message < len(msgs) {
			byMsg[p.Message] = append(byMsg[p.Message], i)
		}
	}
	cleanParts := make([]Part, len(parts))
	copy(cleanParts, parts)
	for msgIdx, partIndices := range byMsg {
		if len(partIndices) == 0 || !strings.Contains(msgs[msgIdx].Text, "![") {
			continue
		}
		joinedLen := 0
		for _, pi := range partIndices {
			joinedLen += len(parts[pi].Text)
		}
		if joinedLen != len(msgs[msgIdx].Text) {
			continue
		}
		var joined strings.Builder
		joined.Grow(joinedLen)
		owners := make([]int, 0, joinedLen)
		for localIdx, pi := range partIndices {
			t := parts[pi].Text
			joined.WriteString(t)
			for range len(t) {
				owners = append(owners, localIdx)
			}
		}
		text := joined.String()
		if text != msgs[msgIdx].Text {
			continue
		}
		cleanedText, cleanOwners := removeImagesWithOwners(text, owners)
		pos := 0
		for localIdx, pi := range partIndices {
			start := pos
			for pos < len(cleanOwners) && cleanOwners[pos] == localIdx {
				pos++
			}
			cleanParts[pi].Text = cleanedText[start:pos]
		}
	}
	return cleanMsgs, cleanParts
}

func removeImagesWithOwners(text string, owners []int) (string, []int) {
	for {
		locs := imageLine.FindAllStringIndex(text, -1)
		if len(locs) == 0 {
			return text, owners
		}
		var nextText strings.Builder
		nextOwners := make([]int, 0, len(owners))
		prev := 0
		for _, loc := range locs {
			if loc[0] > prev {
				nextText.WriteString(text[prev:loc[0]])
				nextOwners = append(nextOwners, owners[prev:loc[0]]...)
			}
			prev = loc[1]
		}
		if prev < len(text) {
			nextText.WriteString(text[prev:])
			nextOwners = append(nextOwners, owners[prev:]...)
		}
		text = nextText.String()
		owners = nextOwners
		if !strings.Contains(text, "![") {
			return text, owners
		}
	}
}

var (
	xmlTextReplacer = strings.NewReplacer("<", "&lt;", ">", "&gt;")
	xmlAttrReplacer = strings.NewReplacer("<", "&lt;", ">", "&gt;", "\"", "&quot;")
)

// EscapeXML escapes angle brackets in text placed inside XML prompt tags without altering stored story text.
func EscapeXML(s string) string {
	return xmlTextReplacer.Replace(s)
}

// EscapeXMLAttr escapes angle brackets and double quotes for XML attribute values in prompts.
func EscapeXMLAttr(s string) string {
	return xmlAttrReplacer.Replace(s)
}

// EscapeVars returns a copy of v with all interpolated text fields escaped for XML prompt tags.
func EscapeVars(v preset.Vars) preset.Vars {
	v.User = EscapeXML(v.User)
	v.PersonaDescription = EscapeXML(v.PersonaDescription)
	v.PersonaPersonality = EscapeXML(v.PersonaPersonality)
	v.PersonaBackground = EscapeXML(v.PersonaBackground)
	v.NarrativePerspective = EscapeXML(v.NarrativePerspective)
	v.NarrativeTense = EscapeXML(v.NarrativeTense)
	v.StoryFrame = EscapeXML(v.StoryFrame)
	v.WritingStyle = EscapeXML(v.WritingStyle)
	v.ResponseLength = EscapeXML(v.ResponseLength)
	v.OptionCount = EscapeXML(v.OptionCount)
	return v
}

// Player input must not inject template variables into the outgoing prompt.
func SanitizeForPrompt(s string) string {
	runes := []rune(s)
	var out strings.Builder
	for i := 0; i < len(runes); {
		if runes[i] == '{' && i+1 < len(runes) && runes[i+1] == '{' {
			if next, ok := scanFilteredBlock(runes, i+2); ok {
				out.WriteString("[FILTERED]")
				i = next
				continue
			}
			out.WriteString("{{")
			i += 2
			continue
		}
		out.WriteRune(runes[i])
		i++
	}
	return out.String()
}

func scanFilteredBlock(runes []rune, start int) (int, bool) {
	for k := start; k+1 < len(runes); k++ {
		if runes[k] == '}' && runes[k+1] == '}' {
			return k + 2, k > start
		}
	}
	return 0, false
}
