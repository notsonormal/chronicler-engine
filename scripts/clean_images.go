//go:build ignore

// Run it after a change of the image check or after adding a shipped image, so the shipped images match what an upload or import stores.
//
//	go run scripts/clean_images.go <data-folder>...
package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/catalogue"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run scripts/clean_images.go <data-folder>...")
		os.Exit(2)
	}
	failed := false
	for _, folder := range os.Args[1:] {
		if err := cleanDataFolder(folder); err != nil {
			fmt.Fprintln(os.Stderr, "clean_images:", err)
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}

func cleanDataFolder(folder string) error {
	imagesRoot := filepath.Join(folder, "images")
	info, err := os.Stat(imagesRoot)
	if err != nil {
		return fmt.Errorf("%s: %w", imagesRoot, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", imagesRoot)
	}
	var paths []string
	err = filepath.WalkDir(imagesRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !entry.Type().IsRegular() {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return err
	}
	sort.Strings(paths)
	type cleanedImage struct {
		path string
		data []byte
		mode fs.FileMode
	}
	var cleaned []cleanedImage
	changed, unchanged := 0, 0
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		img, err := catalogue.IntakeImage(raw, fmt.Sprintf("image %q", filepath.ToSlash(rel)))
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if bytes.Equal(img.Data, raw) {
			unchanged++
			continue
		}
		if strings.EqualFold(filepath.Ext(path), ".png") && img.MIMEType == world.ImageJPEG {
			return fmt.Errorf("%s: the image check turns this opaque PNG into JPEG; it must be renamed to .jpg (and its references updated) before cleaning", path)
		}
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		cleaned = append(cleaned, cleanedImage{path: path, data: img.Data, mode: info.Mode().Perm()})
		changed++
	}
	for _, item := range cleaned {
		if err := os.WriteFile(item.path, item.data, item.mode); err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, item.path)
		if err != nil {
			return err
		}
		fmt.Printf("cleaned %s\n", filepath.ToSlash(rel))
	}
	fmt.Printf("%s: %d changed, %d unchanged\n", folder, changed, unchanged)
	return nil
}
