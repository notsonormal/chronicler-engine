package world

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// UploadedImagePrefix is the URL prefix for content-addressed uploaded portraits.
const UploadedImagePrefix = "/images/"

// Allowed MIME types for uploaded and shipped images.
const (
	ImagePNG  = "image/png"
	ImageJPEG = "image/jpeg"
	ImageWebP = "image/webp"
)

// Image holds one content-addressed portrait image. Hash is the lowercase hex SHA-256 of Data.
type Image struct {
	Hash     string
	MIMEType string
	Data     []byte
}

// Validate fails on an image with no data, with a type that the engine does not serve, or with a
// Hash that is not the hash of its Data.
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
