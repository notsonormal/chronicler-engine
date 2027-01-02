package world

import (
	"math"
	"strconv"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

const (
	// darkNarrationBg matches --color-log-narration (#1f1f1f) in assets/styles.css.
	darkNarrationR = 0x1f
	darkNarrationG = 0x1f
	darkNarrationB = 0x1f

	// MinReadableContrast is the WCAG 2.1 AA threshold for normal text.
	MinReadableContrast = 4.5
)

var darkNarrationLuminance = relativeLuminance(darkNarrationR, darkNarrationG, darkNarrationB)

// ParseCardColour trims raw, allows empty, and requires a 6-digit hex colour (#rrggbb),
// normalizing letters to lowercase.
func ParseCardColour(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) != 7 || trimmed[0] != '#' {
		return "", errtext.New("Colour must be empty or a 6-digit hex value like #ff9ecb")
	}
	for i := 1; i < len(trimmed); i++ {
		c := trimmed[i]
		isHex := (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
		if !isHex {
			return "", errtext.New("Colour must be empty or a 6-digit hex value like #ff9ecb")
		}
	}
	return strings.ToLower(trimmed), nil
}

// ReadableDarkColour validates hex like ParseCardColour and returns the normalized
// lowercase #rrggbb value when its WCAG 2.1 contrast ratio against #1f1f1f is at least 4.5:1.
func ReadableDarkColour(hex string) (string, bool) {
	norm, err := ParseCardColour(hex)
	if err != nil || norm == "" {
		return "", false
	}
	r, errR := strconv.ParseUint(norm[1:3], 16, 8)
	g, errG := strconv.ParseUint(norm[3:5], 16, 8)
	b, errB := strconv.ParseUint(norm[5:7], 16, 8)
	if errR != nil || errG != nil || errB != nil {
		return "", false
	}
	fg := relativeLuminance(uint8(r), uint8(g), uint8(b))
	hi, lo := max(fg, darkNarrationLuminance), min(fg, darkNarrationLuminance)
	if (hi+0.05)/(lo+0.05) < MinReadableContrast {
		return "", false
	}
	return norm, true
}

// HasReadableDarkContrast reports whether hex is a valid 6-digit hex colour whose
// WCAG 2.1 contrast ratio against the dark narration background (#1f1f1f) is at least 4.5:1.
func HasReadableDarkContrast(hex string) bool {
	_, ok := ReadableDarkColour(hex)
	return ok
}

func relativeLuminance(r, g, b uint8) float64 {
	return 0.2126*srgbChannelLuminance(r) + 0.7152*srgbChannelLuminance(g) + 0.0722*srgbChannelLuminance(b)
}

func srgbChannelLuminance(v uint8) float64 {
	c := float64(v) / 255.0
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}
