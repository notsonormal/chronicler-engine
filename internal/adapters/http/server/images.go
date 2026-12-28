package server

import (
	"errors"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/adapters/http/httpkit"
	"github.com/notsonormal/chronicler-engine/internal/application/views"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
)

// immutableImageCache lets browsers keep content-addressed uploads permanently.
const immutableImageCache = "public, max-age=31536000, immutable"

func (s *server) image(w http.ResponseWriter, r *http.Request) {
	hash := r.PathValue("hash")
	img, err := s.Images.Get(r.Context(), hash)
	if err != nil {
		if errors.Is(err, errtext.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		if rl := httpkit.RequestLogFor(w); rl != nil {
			rl.Err = err.Error()
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", img.MIMEType)
	w.Header().Set("Cache-Control", immutableImageCache)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(img.Data)
}

func (s *server) pickableImages(r *http.Request) ([]views.PickableImage, error) {
	images := listSeedImages(s.DataDir, s.SeedDirs, s.SeedDirBase)
	uploads, err := s.Images.ListUploadPaths(r.Context())
	if err != nil {
		return nil, err
	}
	for _, p := range uploads {
		images = append(images, views.PickableImage{Path: p, URL: p, Label: "Upload"})
	}
	return images, nil
}

// imageFiles serves the files of one folder. It refuses a path that names a parent folder
// (also percent-encoded), a backslash, a leading or repeated slash, a null byte, and a file
// that a symlink points out of the folder (visual_sidebar.md scenario 4).
func imageFiles(root string) http.Handler {
	return imageRoots([]string{root})
}

func dataImagesHandler(dataDir string, seedDirs []string, seedDirBase string) http.Handler {
	roots := make([]string, 0, 1+len(seedDirs))
	if dataDir != "" {
		roots = append(roots, filepath.Join(dataDir, "images"))
	}
	for _, dir := range seedDirs {
		if dir != "" {
			roots = append(roots, filepath.Join(resolveSeedDir(seedDirBase, dir), "images"))
		}
	}
	return imageRoots(roots)
}

func resolveSeedDir(base, dir string) string {
	if base == "" || filepath.IsAbs(dir) {
		return dir
	}
	return filepath.Join(base, dir)
}

func imageRoots(roots []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Path
		if !validImageSubpath(name, r.URL.RawPath) {
			http.Error(w, "400 bad image path", http.StatusBadRequest)
			return
		}
		for _, root := range roots {
			resolved, ok, safe := resolveSafeImage(root, name)
			if !safe {
				http.Error(w, "400 bad image path", http.StatusBadRequest)
				return
			}
			if ok {
				serveImageFile(w, r, resolved)
				return
			}
		}
		http.NotFound(w, r)
	})
}

func validImageSubpath(name, rawPath string) bool {
	if name == "" {
		return false
	}
	if strings.Contains(name, "..") || strings.Contains(name, `\`) || strings.Contains(name, "//") ||
		strings.HasPrefix(name, "/") || strings.ContainsRune(name, '\x00') {
		return false
	}
	if rawPath != "" {
		lower := strings.ToLower(rawPath)
		if strings.Contains(lower, "%2e%2e") || strings.Contains(lower, "%2f") ||
			strings.Contains(lower, "%5c") || strings.Contains(lower, "%00") {
			return false
		}
	}
	return true
}

func resolveSafeImage(root, name string) (resolved string, found, safe bool) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, true
		}
		return "", false, false
	}
	candidate := filepath.Join(root, filepath.FromSlash(name))
	realFile, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", false, true
		}
		return "", false, false
	}
	rel, err := filepath.Rel(realRoot, realFile)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false, false
	}
	info, err := os.Stat(realFile)
	if err != nil || !info.Mode().IsRegular() {
		return "", false, true
	}
	return realFile, true, true
}

func serveImageFile(w http.ResponseWriter, r *http.Request, filePath string) {
	f, err := os.Open(filePath)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", imageContentType(filePath))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filepath.Base(filePath), info.ModTime(), f)
}

func imageContentType(filePath string) string {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".json":
		return "application/json"
	default:
		if ct := mime.TypeByExtension(filepath.Ext(filePath)); ct != "" {
			return ct
		}
		return "application/octet-stream"
	}
}

func listSeedImages(dataDir string, seedDirs []string, seedDirBase string) []views.PickableImage {
	seen := map[string]bool{}
	var results []views.PickableImage
	if dataDir != "" {
		collectImagesUnder(filepath.Join(dataDir, "images"), "data/images", seen, &results)
	}
	for _, seedDir := range seedDirs {
		if seedDir == "" {
			continue
		}
		prefix := "data/images"
		if mount, ok := relativeImagesMountPath(seedDir); ok {
			prefix = strings.TrimPrefix(mount, "/")
		} else if isDefaultDataDir(seedDir) {
			continue
		}
		collectImagesUnder(filepath.Join(resolveSeedDir(seedDirBase, seedDir), "images"), prefix, seen, &results)
	}
	sort.Slice(results, func(i, j int) bool { return results[i].Path < results[j].Path })
	return results
}

func isDefaultDataDir(dir string) bool {
	cleaned := path.Clean(filepath.ToSlash(dir))
	return cleaned == "data"
}

func relativeImagesMountPath(seedDir string) (string, bool) {
	if filepath.IsAbs(seedDir) || strings.HasPrefix(seedDir, "/") || strings.HasPrefix(seedDir, `\`) {
		return "", false
	}
	raw := strings.ReplaceAll(seedDir, `\`, "/")
	var segments []string
	for _, part := range strings.Split(raw, "/") {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			return "", false
		}
		segments = append(segments, part)
	}
	if len(segments) == 0 || (len(segments) == 1 && segments[0] == "data") {
		return "", false
	}
	return "/" + strings.Join(segments, "/") + "/images", true
}

func collectImagesUnder(imagesRoot, storedPrefix string, seen map[string]bool, results *[]views.PickableImage) {
	type stackItem struct{ dir, relDir string }
	stack := []stackItem{{dir: imagesRoot}}
	for len(stack) > 0 {
		item := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		entries, err := os.ReadDir(item.dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name := entry.Name()
			if strings.HasPrefix(name, ".") || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			rel := name
			if item.relDir != "" {
				rel = item.relDir + "/" + name
			}
			fullPath := filepath.Join(item.dir, name)
			info, err := os.Lstat(fullPath)
			if err != nil || info.Mode()&os.ModeSymlink != 0 {
				continue
			}
			if info.IsDir() {
				stack = append(stack, stackItem{dir: fullPath, relDir: rel})
				continue
			}
			if info.Mode().IsRegular() && isImageExtension(fullPath) {
				storedPath := storedPrefix + "/" + rel
				if !seen[storedPath] {
					seen[storedPath] = true
					*results = append(*results, views.PickableImage{
						Path:  storedPath,
						URL:   "/" + storedPath,
						Label: rel,
					})
				}
			}
		}
	}
}

func isImageExtension(filePath string) bool {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".png", ".jpg", ".jpeg", ".webp", ".gif", ".svg":
		return true
	default:
		return false
	}
}
