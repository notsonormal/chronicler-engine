package datafiles_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
)

func TestEveryShippedImagePassesTheCheckUnchanged(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..", "data", "images")
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		img, err := catalogue.IntakeImage(data, fmt.Sprintf("image %q", filepath.ToSlash(rel)))
		if err != nil {
			t.Errorf("%s: %v", rel, err)
		} else if !bytes.Equal(img.Data, data) {
			t.Errorf("%s: the check changed the shipped image (%d -> %d bytes)", rel, len(data), len(img.Data))
		}
		count++
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no shipped image was checked")
	}
}
