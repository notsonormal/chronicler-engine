//go:build ignore

// Command small_images writes a one-colour copy of every picture of a folder, with the same
// name, format and pixel size. The browser tests serve these copies in place of data/images/:
// the pages then lay out as with the real pictures, and the browser decodes far fewer bytes.
//
//	go run scripts/small_images.go <pictures> <copies>
//
// It deletes <copies> first, so a changed, new or removed picture never leaves an old copy.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run scripts/small_images.go <pictures> <copies>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "small_images:", err)
		os.Exit(1)
	}
}

func run(from, to string) error {
	if err := os.RemoveAll(to); err != nil {
		return err
	}
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(to, name), 0o755)
		}
		return small(path, filepath.Join(to, name))
	})
}

// small writes the copy of one file. The format comes from the content, not from the name. A
// file that is not a PNG or a JPEG is copied as it is.
func small(from, to string) (err error) {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	config, format, decodeErr := image.DecodeConfig(in)

	out, err := os.Create(to)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()

	bounds := image.Rect(0, 0, config.Width, config.Height)
	grey := color.Gray{Y: 128}
	switch {
	case decodeErr == nil && format == "png":
		// A palette of one colour takes one bit for each pixel, and every pixel is that colour.
		return png.Encode(out, image.NewPaletted(bounds, color.Palette{grey}))
	case decodeErr == nil && format == "jpeg":
		picture := image.NewGray(bounds)
		for i := range picture.Pix {
			picture.Pix[i] = grey.Y
		}
		return jpeg.Encode(out, picture, nil)
	}
	if _, err := in.Seek(0, io.SeekStart); err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return err
}
