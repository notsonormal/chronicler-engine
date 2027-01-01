package world

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const UploadedImagePrefix = "/images/"

const (
	ImagePNG  = "image/png"
	ImageJPEG = "image/jpeg"
	ImageWebP = "image/webp"
)

type Image struct {
	Hash     string
	MIMEType string
	Data     []byte
}

func (img Image) Validate() error {
	if len(img.Data) == 0 {
		return errors.New("image data is empty")
	}
	switch img.MIMEType {
	case ImagePNG, ImageJPEG, ImageWebP:
	default:
		return fmt.Errorf("unsupported image type %q", img.MIMEType)
	}
	if sum := sha256.Sum256(img.Data); hex.EncodeToString(sum[:]) != img.Hash {
		return errors.New("image hash does not match its data")
	}
	return nil
}

func IsValidImageHash(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func IsValidWorldFolderName(key string) bool {
	if key == "" {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		isLetter := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if !isLetter && !isDigit && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// UploadedImageRefs gives the uploaded images that the portraits of the card name.
func (s CardSheet) UploadedImageRefs() []string {
	var out []string
	for _, ref := range []string{s.ProfileImage, s.HeadshotImage} {
		if strings.HasPrefix(ref, UploadedImagePrefix) {
			out = append(out, ref)
		}
	}
	return out
}

func UploadedImageRefs(w World) []string {
	var out []string
	add := func(ref string) {
		if strings.HasPrefix(ref, UploadedImagePrefix) && !slices.Contains(out, ref) {
			out = append(out, ref)
		}
	}
	addMarkdown := func(text string) {
		_, _ = RewriteMarkdownImages(text, func(url string) (string, error) {
			add(url)
			return url, nil
		})
	}
	add(w.DefaultRoomImage)
	addMarkdown(w.Description)
	for _, reg := range w.Map.Regions {
		for _, rm := range reg.Rooms {
			add(rm.ImagePath)
		}
	}
	for _, sc := range w.Scenarios {
		addMarkdown(sc.Text)
	}
	return out
}

func RewriteMarkdownImages(text string, rewrite func(string) (string, error)) (string, error) {
	if !strings.Contains(text, "![") {
		return text, nil
	}
	var out strings.Builder
	out.Grow(len(text))
	i := 0
	for i < len(text) {
		idx := strings.Index(text[i:], "![")
		if idx < 0 {
			out.WriteString(text[i:])
			break
		}
		start := i + idx
		out.WriteString(text[i:start])
		closeBracket := strings.IndexByte(text[start+2:], ']')
		if closeBracket < 0 {
			out.WriteString(text[start:])
			break
		}
		afterBracket := start + 2 + closeBracket + 1
		if afterBracket >= len(text) || text[afterBracket] != '(' {
			out.WriteString(text[start : start+2])
			i = start + 2
			continue
		}
		urlStart := afterBracket + 1
		closeParen := strings.IndexAny(text[urlStart:], ")\r\n")
		if closeParen < 0 || text[urlStart+closeParen] != ')' {
			out.WriteString(text[start : start+2])
			i = start + 2
			continue
		}
		rawURL := text[urlStart : urlStart+closeParen]
		nextURL, err := rewrite(rawURL)
		if err != nil {
			return "", err
		}
		out.WriteString(text[start : afterBracket+1])
		out.WriteString(nextURL)
		out.WriteByte(')')
		i = urlStart + closeParen + 1
	}
	return out.String(), nil
}
