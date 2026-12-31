package catalogue

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"

	_ "golang.org/x/image/webp"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	MaxImageBytes       = 10 * 1024 * 1024
	MaxImageColorBytes  = 1024 * 1024
	MaxImagePixels      = 40_000_000
	MaxImageLongestSide = 2048
	imageJPEGQuality    = 85
)

func IntakeImage(data []byte, label string) (world.Image, error) {
	if len(data) > MaxImageBytes {
		return world.Image{}, invalid(fmt.Sprintf("The %s is larger than %d MB", label, MaxImageBytes/(1024*1024)))
	}
	mimeType, ok := DetectImageMIMEType(data)
	if !ok {
		return world.Image{}, invalid(fmt.Sprintf("The %s must be a PNG, JPEG or WebP file", label))
	}
	if isAnimatedImage(data, mimeType) {
		return world.Image{}, invalid(fmt.Sprintf("The %s is animated; animated images are not supported yet", label))
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || format != imageFormatForMIME(mimeType) || config.Width <= 0 || config.Height <= 0 {
		return world.Image{}, imageDamaged(label)
	}
	if uint64(config.Width)*uint64(config.Height) > MaxImagePixels {
		return world.Image{}, invalid(fmt.Sprintf("The %s has more than %d million pixels", label, MaxImagePixels/1_000_000))
	}

	orientation := imageOrientation(data, mimeType)
	decoded, format, err := image.Decode(bytes.NewReader(data))
	if err != nil || format != imageFormatForMIME(mimeType) {
		return world.Image{}, imageDamaged(label)
	}
	if orientation >= 2 && orientation <= 8 {
		decoded = orientImage(decoded, orientation)
	}
	needsResize := longestSide(decoded.Bounds()) > MaxImageLongestSide
	var final []byte
	var finalMIME string
	if needsResize || (orientation >= 2 && orientation <= 8) {
		if _, err := stripImageMetadata(data, mimeType, label); err != nil {
			return world.Image{}, imageFormatError(err, label)
		}
		if needsResize {
			decoded = scaleToLongestSide(decoded, MaxImageLongestSide)
		}
		final, finalMIME, err = encodeImage(decoded)
		if err != nil {
			return world.Image{}, invalid(fmt.Sprintf("The %s could not be processed", label))
		}
		final, err = stripImageMetadata(final, finalMIME, label)
		if err != nil {
			return world.Image{}, imageFormatError(err, label)
		}
	} else {
		final, err = stripImageMetadata(data, mimeType, label)
		if err != nil {
			return world.Image{}, imageFormatError(err, label)
		}
		finalMIME = mimeType
	}
	if len(final) > MaxImageBytes {
		return world.Image{}, invalid(fmt.Sprintf("The %s is too large even after shrinking", label))
	}
	sum := sha256.Sum256(final)
	return world.Image{
		Hash:     hex.EncodeToString(sum[:]),
		MIMEType: finalMIME,
		Data:     final,
	}, nil
}

// Unlike IntakeImage, the bytes are hashed as they stand and never cleaned or encoded.
func HashImage(data []byte, label string) (world.Image, error) {
	if len(data) > MaxImageBytes {
		return world.Image{}, invalid(fmt.Sprintf("The %s is larger than %d MB", label, MaxImageBytes/(1024*1024)))
	}
	mimeType, ok := DetectImageMIMEType(data)
	if !ok {
		return world.Image{}, invalid(fmt.Sprintf("The %s must be a PNG, JPEG or WebP file", label))
	}
	sum := sha256.Sum256(data)
	return world.Image{
		Hash:     hex.EncodeToString(sum[:]),
		MIMEType: mimeType,
		Data:     data,
	}, nil
}

func DetectImageMIMEType(data []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return world.ImagePNG, true
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8:
		return world.ImageJPEG, true
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return world.ImageWebP, true
	default:
		return "", false
	}
}

func imageFormatForMIME(mimeType string) string {
	switch mimeType {
	case world.ImagePNG:
		return "png"
	case world.ImageJPEG:
		return "jpeg"
	case world.ImageWebP:
		return "webp"
	default:
		return ""
	}
}

func imageDamaged(label string) error {
	return invalid(fmt.Sprintf("The %s is damaged or not a valid image", label))
}

func imageFormatError(err error, label string) error {
	if errors.Is(err, errInvalidImage) {
		return imageDamaged(label)
	}
	return err
}
