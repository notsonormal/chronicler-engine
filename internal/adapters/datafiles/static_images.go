package datafiles

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type StaticImageReader struct {
	roots []string
}

func NewStaticImageReader(dataDirs []string) StaticImageReader {
	var roots []string
	for _, dir := range dataDirs {
		if dir != "" {
			roots = append(roots, filepath.Join(dir, "images"))
		}
	}
	return StaticImageReader{roots: roots}
}

var ErrUnsafeStaticImage = errors.New("unsafe static image path")

func ResolveStaticImage(roots []string, rel string) (resolved string, found bool, err error) {
	if rel == "" || strings.Contains(rel, "..") || strings.ContainsRune(rel, '\\') ||
		strings.ContainsRune(rel, '\x00') || strings.HasPrefix(rel, "/") || strings.Contains(rel, "//") {
		return "", false, fmt.Errorf("%w: %s", ErrUnsafeStaticImage, rel)
	}
	for _, root := range roots {
		realRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", false, err
		}
		candidate := filepath.Join(root, filepath.FromSlash(rel))
		realFile, err := filepath.EvalSymlinks(candidate)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", false, err
		}
		relToRoot, err := filepath.Rel(realRoot, realFile)
		if err != nil || relToRoot == ".." || strings.HasPrefix(relToRoot, ".."+string(filepath.Separator)) {
			return "", false, fmt.Errorf("%w: %s", ErrUnsafeStaticImage, rel)
		}
		info, err := os.Stat(realFile)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		return realFile, true, nil
	}
	return "", false, nil
}

func (r StaticImageReader) ReadStaticImage(storedPath string) ([]byte, bool, error) {
	rel, ok := strings.CutPrefix(strings.TrimPrefix(storedPath, "/"), "data/images/")
	if !ok {
		return nil, false, nil
	}
	resolved, found, err := ResolveStaticImage(r.roots, rel)
	if err != nil || !found {
		return nil, false, err
	}
	data, err := os.ReadFile(resolved)
	if err != nil {
		return nil, false, err
	}
	return data, true, nil
}
