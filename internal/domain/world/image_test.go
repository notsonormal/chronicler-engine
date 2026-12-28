package world_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func TestAnImageIsValidOnlyWithDataAKnownTypeAndItsOwnHash(t *testing.T) {
	t.Parallel()
	data := []byte("portrait")
	sum := sha256.Sum256(data)
	hash := hex.EncodeToString(sum[:])
	for _, tc := range []struct {
		name string
		img  world.Image
		want string
	}{
		{"valid", world.Image{Hash: hash, MIMEType: world.ImageWebP, Data: data}, ""},
		{"no data", world.Image{Hash: hash, MIMEType: world.ImagePNG}, "empty"},
		{"unknown type", world.Image{Hash: hash, MIMEType: "image/gif", Data: data}, "image/gif"},
		{"upper-case hash", world.Image{Hash: strings.ToUpper(hash), MIMEType: world.ImagePNG, Data: data}, "hash"},
		{"hash of other data", world.Image{Hash: hash, MIMEType: world.ImagePNG, Data: []byte("other")}, "hash"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.img.Validate()
			if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("Validate() = %v, want %q", err, tc.want)
			}
		})
	}
}
