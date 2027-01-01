package catalogue

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

const (
	// Two max-size images plus 1 MB for the remaining card form fields.
	CardFormBodyLimitBytes = 2*MaxImageBytes + 1024*1024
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
		img, err := IntakeImage(u.Headshot.Data, "headshot image")
		if err != nil {
			return nil, err
		}
		headshot = &img
	}
	if u.Profile != nil {
		img, err := IntakeImage(u.Profile.Data, "profile picture image")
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
