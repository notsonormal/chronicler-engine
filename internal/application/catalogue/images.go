package catalogue

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	MaxPortraitBytes = 10 * 1024 * 1024
	// Two max-size images plus 1 MB for the remaining card form fields.
	CardFormBodyLimitBytes = 2*MaxPortraitBytes + 1024*1024
)

// A non-nil pointer with empty Data represents an empty file that did have a filename.
type PortraitUpload struct {
	Data []byte
}

type PortraitUploads struct {
	Headshot *PortraitUpload
	Profile  *PortraitUpload
}

// AttachTo validates every upload before mutating sheet so a refused file leaves nothing changed.
func (u PortraitUploads) AttachTo(sheet *world.CardSheet) ([]world.Image, error) {
	var headshot, profile *world.Image
	if u.Headshot != nil {
		img, err := checkPortraitBytes(u.Headshot.Data, "headshot")
		if err != nil {
			return nil, err
		}
		headshot = &img
	}
	if u.Profile != nil {
		img, err := checkPortraitBytes(u.Profile.Data, "profile picture")
		if err != nil {
			return nil, err
		}
		profile = &img
	}
	var out []world.Image
	if headshot != nil {
		sheet.HeadshotImage = PathFor(headshot.Hash)
		out = append(out, *headshot)
	}
	if profile != nil {
		sheet.ProfileImage = PathFor(profile.Hash)
		out = append(out, *profile)
	}
	return out, nil
}

func checkPortraitBytes(data []byte, slot string) (world.Image, error) {
	if len(data) > MaxPortraitBytes {
		return world.Image{}, invalid(fmt.Sprintf("The %s image is larger than %d MB", slot, MaxPortraitBytes/(1024*1024)))
	}
	mimeType, ok := DetectImageMIMEType(data)
	if !ok {
		return world.Image{}, invalid(fmt.Sprintf("The %s image must be a PNG, JPEG or WebP file", slot))
	}
	sum := sha256.Sum256(data)
	return world.Image{
		Hash:     hex.EncodeToString(sum[:]),
		MIMEType: mimeType,
		Data:     data,
	}, nil
}

// The type comes from magic bytes, never from the file name or the multipart Content-Type
// header.
func DetectImageMIMEType(data []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n")):
		return world.ImagePNG, true
	case bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}):
		return world.ImageJPEG, true
	case len(data) >= 12 && bytes.HasPrefix(data, []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return world.ImageWebP, true
	default:
		return "", false
	}
}

func portraitSlots(sheet world.CardSheet) [2]struct {
	slot string
	path string
} {
	return [2]struct {
		slot string
		path string
	}{
		{slot: "headshot", path: sheet.HeadshotImage},
		{slot: "profile picture", path: sheet.ProfileImage},
	}
}

func missingUploadError(slot string) error {
	return invalid(fmt.Sprintf("The %s image is no longer stored. Choose a file or another image again", slot))
}

func verifyAndStorePortraits(ctx context.Context, store ports.Store, sheet *world.CardSheet, uploads PortraitUploads) ([]string, error) {
	newImages, err := uploads.AttachTo(sheet)
	if err != nil {
		return nil, err
	}
	uploaded := make(map[string]bool, len(newImages))
	for _, img := range newImages {
		uploaded[img.Hash] = true
	}
	// Check every referenced existing upload before writing any new upload so a missing reference leaves nothing stored.
	for _, entry := range portraitSlots(*sheet) {
		hash, ok := strings.CutPrefix(entry.path, world.UploadedImagePrefix)
		if !ok || uploaded[hash] {
			continue
		}
		if _, err := store.Image(ctx, hash); err != nil {
			if errors.Is(err, errtext.ErrNotFound) {
				return nil, missingUploadError(entry.slot)
			}
			return nil, err
		}
	}
	var inserted []string
	for _, img := range newImages {
		_, getErr := store.Image(ctx, img.Hash)
		if getErr != nil && !errors.Is(getErr, errtext.ErrNotFound) {
			gcImages(ctx, store, inserted)
			return nil, getErr
		}
		if err := store.PutImage(ctx, img); err != nil {
			gcImages(ctx, store, inserted)
			return nil, err
		}
		if errors.Is(getErr, errtext.ErrNotFound) && !slices.Contains(inserted, img.Hash) {
			inserted = append(inserted, img.Hash)
		}
	}
	return inserted, nil
}

func gcImages(ctx context.Context, store ports.Store, hashes []string) {
	if len(hashes) == 0 {
		return
	}
	referenced := make(map[string]bool)
	worlds, err := store.Worlds(ctx)
	if err != nil {
		return
	}
	for _, w := range worlds {
		for _, ref := range world.UploadedImageRefs(w) {
			if h, ok := strings.CutPrefix(ref, world.UploadedImagePrefix); ok {
				referenced[h] = true
			}
		}
		chars, err := store.Characters(ctx, w.Key)
		if err != nil {
			return
		}
		for _, c := range chars {
			for _, entry := range portraitSlots(c.CardSheet) {
				if h, ok := strings.CutPrefix(entry.path, world.UploadedImagePrefix); ok {
					referenced[h] = true
				}
			}
		}
	}
	personas, err := store.Personas(ctx)
	if err != nil {
		return
	}
	for _, p := range personas {
		for _, entry := range portraitSlots(p.CardSheet) {
			if h, ok := strings.CutPrefix(entry.path, world.UploadedImagePrefix); ok {
				referenced[h] = true
			}
		}
	}
	seen := make(map[string]bool, len(hashes))
	for _, hash := range hashes {
		if seen[hash] || referenced[hash] {
			continue
		}
		seen[hash] = true
		_ = store.DeleteImage(ctx, hash)
	}
}

func mapUnknownImageError(sheet world.CardSheet, err error) error {
	if !errors.Is(err, ports.ErrUnknownImage) {
		return err
	}
	msg := err.Error()
	for _, entry := range portraitSlots(sheet) {
		if strings.HasPrefix(entry.path, world.UploadedImagePrefix) && strings.Contains(msg, entry.path) {
			return missingUploadError(entry.slot)
		}
	}
	return invalid("The image is no longer stored. Choose a file or another image again")
}

type Images struct {
	store ports.Store
}

func NewImages(store ports.Store) *Images {
	return &Images{store: store}
}

func (s *Images) Get(ctx context.Context, hash string) (world.Image, error) {
	return s.store.Image(ctx, hash)
}

// The paths are ordered oldest upload first.
func (s *Images) ListUploadPaths(ctx context.Context) ([]string, error) {
	hashes, err := s.store.ListImageHashes(ctx)
	if err != nil {
		return nil, err
	}
	paths := make([]string, len(hashes))
	for i, hash := range hashes {
		paths[i] = PathFor(hash)
	}
	return paths, nil
}

func PathFor(hash string) string {
	return world.UploadedImagePrefix + hash
}
