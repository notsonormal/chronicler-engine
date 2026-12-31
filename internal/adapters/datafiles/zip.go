package datafiles

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"
	"testing/fstest"

	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

type formatFile struct {
	FormatVersion int    `json:"format_version"`
	FormatKind    string `json:"format_kind,omitempty"`
}

func readZipToMapFS(
	raw []byte,
	maxEntries int,
	maxUnpacked int,
	entryLimit func(string) int,
	fileLabel string,
) (fstest.MapFS, error) {
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		return nil, invalidWorldFile("not a valid zip")
	}
	if len(zr.File) == 0 {
		return nil, invalidWorldFile("the zip is empty")
	}
	if len(zr.File) > maxEntries {
		return nil, invalidWorldFile(fmt.Sprintf("the zip has too many files (maximum %d)", maxEntries))
	}

	entries, err := checkZipEntries(zr.File, maxUnpacked, entryLimit, fileLabel)
	if err != nil {
		return nil, err
	}
	memFS := fstest.MapFS{}
	for _, f := range entries {
		data, err := unpackZipEntry(f)
		if err != nil {
			return nil, invalidWorldFile("the zip is damaged")
		}
		memFS[f.Name] = &fstest.MapFile{Data: data}
	}
	return memFS, nil
}

// checkZipEntries runs before any entry is unpacked, so refusing a hostile zip costs no memory.
func checkZipEntries(files []*zip.File, maxUnpacked int, entryLimit func(string) int, fileLabel string) ([]*zip.File, error) {
	entries := make([]*zip.File, 0, len(files))
	seen := make(map[string]bool, len(files))
	var totalUnpacked uint64
	for _, f := range files {
		if f.Mode()&fs.ModeSymlink != 0 {
			return nil, invalidWorldFile(fmt.Sprintf("unsafe link entry %q in %s", f.Name, fileLabel))
		}
		isDir := f.FileInfo().IsDir() || strings.HasSuffix(f.Name, "/")
		if !isSafeZipEntryPath(f.Name, isDir) {
			return nil, invalidWorldFile(fmt.Sprintf("unsafe path %q in %s", f.Name, fileLabel))
		}
		if isDir {
			continue
		}
		if seen[f.Name] {
			return nil, invalidWorldFile(fmt.Sprintf("duplicate file %q in %s", f.Name, fileLabel))
		}
		seen[f.Name] = true

		entryMax := entryLimit(f.Name)
		if f.UncompressedSize64 > uint64(entryMax) {
			return nil, invalidWorldFile(fmt.Sprintf("file %q exceeds the %d MB entry limit", f.Name, entryMax/(1024*1024)))
		}
		totalUnpacked += f.UncompressedSize64
		if totalUnpacked > uint64(maxUnpacked) {
			return nil, invalidWorldFile(fmt.Sprintf("unpacked %s exceeds the %d MB size limit", fileLabel, maxUnpacked/(1024*1024)))
		}
		entries = append(entries, f)
	}
	return entries, nil
}

// unpackZipEntry needs no size limit of its own: archive/zip fails an entry that unpacks to more
// than its listed size.
func unpackZipEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(rc)
	return data, errors.Join(err, rc.Close())
}

func readFormatInfo(memFS fstest.MapFS) (formatFile, error) {
	fmtRaw, err := fs.ReadFile(memFS, "format.json")
	if err != nil {
		return formatFile{}, invalidWorldFile("missing format.json")
	}
	var fmtInfo formatFile
	if err := json.Unmarshal(fmtRaw, &fmtInfo); err != nil {
		return formatFile{}, invalidWorldFile("invalid format.json")
	}
	if fmtInfo.FormatVersion <= 0 {
		return formatFile{}, invalidWorldFile("invalid format version in format.json")
	}
	return fmtInfo, nil
}

func extractSingleWorldKey(memFS fstest.MapFS, fileLabel string) (string, error) {
	worldKeys, err := subdirs(memFS, "worlds")
	if err != nil || len(worldKeys) == 0 {
		return "", invalidWorldFile("missing worlds/ folder")
	}
	if len(worldKeys) != 1 {
		return "", invalidWorldFile(fmt.Sprintf("the %s must contain exactly one World", fileLabel))
	}
	worldKey := worldKeys[0]
	if !world.IsValidWorldFolderName(worldKey) {
		return "", invalidWorldFile(fmt.Sprintf("World key %q is not valid", worldKey))
	}
	return worldKey, nil
}

func collectZipImages(memFS fstest.MapFS) map[string][]byte {
	images := map[string][]byte{}
	for _, name := range slices.Sorted(maps.Keys(memFS)) {
		if strings.HasPrefix(name, "images/") {
			images[name] = memFS[name].Data
		}
	}
	return images
}

func validateWorldManifest(memFS fstest.MapFS, worldKey string) error {
	var m manifest
	if err := readJSON(memFS, path.Join("worlds", worldKey, "world.json"), &m); err != nil {
		return invalidWorldFile(fmt.Sprintf("missing or invalid worlds/%s/world.json", worldKey))
	}
	if m.MapFile != "" {
		mapRel := path.Clean(m.MapFile)
		if strings.Contains(mapRel, "/") || mapRel == "." || mapRel == ".." {
			return invalidWorldFile(fmt.Sprintf("unsafe map_file %q", m.MapFile))
		}
	}
	if m.CharactersDir != "" && m.CharactersDir != worldKey {
		return invalidWorldFile(fmt.Sprintf("characters_dir %q does not match World key %q", m.CharactersDir, worldKey))
	}
	return nil
}

func isSafeZipEntryPath(name string, isDir bool) bool {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\\') ||
		strings.ContainsRune(name, '\x00') || strings.Contains(name, "//") {
		return false
	}
	trimmed := name
	if isDir {
		trimmed = strings.TrimSuffix(trimmed, "/")
		if trimmed == "" {
			return false
		}
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return fs.ValidPath(trimmed)
}

func invalidWorldFile(msg string) error {
	return fmt.Errorf("%w: %s", errtext.ErrInvalidInput, msg)
}

func writeZipJSON(zw *zip.Writer, name string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	return writeZipBytes(zw, name, buf.Bytes())
}

func writeZipBytes(zw *zip.Writer, name string, data []byte) error {
	w, err := zw.Create(name)
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}
