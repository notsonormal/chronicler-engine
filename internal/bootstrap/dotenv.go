package bootstrap

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"runtime"
	"strings"
)

type PathStyle int

const (
	PathPOSIX PathStyle = iota
	PathWindows
)

func hostPathStyle() PathStyle {
	if runtime.GOOS == "windows" {
		return PathWindows
	}
	return PathPOSIX
}

// LoadDotenv reads the first `.env` file found by walking cwd and its parents, then the
// executable's directory and its parents as a fallback for launchers started outside the
// app folder. Existing environment variables (even if empty) keep their values, and
// missing or unreadable `.env` files are not fatal.
func LoadDotenv(cwd, exePath string, lookup func(string) (string, bool), set func(key, value string) error) (string, error) {
	return loadDotenvWith(cwd, exePath, hostPathStyle(), os.ReadFile, lookup, set)
}

func loadDotenvWith(
	cwd, exePath string,
	style PathStyle,
	readFile func(string) ([]byte, error),
	lookup func(string) (string, bool),
	set func(key, value string) error,
) (string, error) {
	for _, candidate := range DotenvCandidates(cwd, exePath, style) {
		text, err := readFile(candidate)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return "", nil
		}
		for key, value := range ParseDotenv(string(text)) {
			if _, has := lookup(key); !has {
				if err := set(key, value); err != nil {
					return candidate, err
				}
			}
		}
		return candidate, nil
	}
	return "", nil
}

func DotenvCandidates(cwd, exePath string, style PathStyle) []string {
	var out []string
	seen := map[string]bool{}
	walk := func(start string) {
		if strings.TrimSpace(start) == "" {
			return
		}
		dir := cleanDir(start, style)
		for {
			candidate := joinEnv(dir, style)
			key := candidate
			if style == PathWindows {
				key = strings.ToLower(candidate)
			}
			if !seen[key] {
				seen[key] = true
				out = append(out, candidate)
			}
			parent := parentDir(dir, style)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	walk(cwd)
	if strings.TrimSpace(exePath) != "" {
		exeClean := cleanDir(exePath, style)
		exeDir := parentDir(exeClean, style)
		if exeDir != exeClean {
			walk(exeDir)
		}
	}
	return out
}

func cleanDir(p string, style PathStyle) string {
	if style == PathPOSIX {
		return path.Clean(p)
	}
	s := strings.ReplaceAll(p, "/", `\`)
	prefix, rest := splitWindowsRoot(s)
	var parts []string
	rooted := strings.HasSuffix(prefix, `\`) || strings.HasPrefix(rest, `\`)
	for seg := range strings.SplitSeq(rest, `\`) {
		switch seg {
		case "", ".":
		case "..":
			if len(parts) > 0 && parts[len(parts)-1] != ".." {
				parts = parts[:len(parts)-1]
			} else if !rooted && prefix == "" {
				parts = append(parts, "..")
			}
		default:
			parts = append(parts, seg)
		}
	}
	joined := strings.Join(parts, `\`)
	if prefix != "" {
		return prefix + joined
	}
	if rooted {
		return `\` + joined
	}
	if joined == "" {
		return "."
	}
	return joined
}

func splitWindowsRoot(s string) (prefix, rest string) {
	if strings.HasPrefix(s, `\\`) {
		body := s[2:]
		server, afterServer, ok := strings.Cut(body, `\`)
		if ok && server != "" {
			share, afterShare, hasShare := strings.Cut(afterServer, `\`)
			if share != "" {
				if hasShare {
					return `\\` + server + `\` + share + `\`, afterShare
				}
				return `\\` + server + `\` + share + `\`, ""
			}
		}
		return `\\`, s[2:]
	}
	if len(s) >= 2 && isASCIILetter(s[0]) && s[1] == ':' {
		if len(s) >= 3 && s[2] == '\\' {
			return s[:2] + `\`, s[3:]
		}
		return s[:2], s[2:]
	}
	return "", s
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func parentDir(dir string, style PathStyle) string {
	if style == PathPOSIX {
		return path.Dir(dir)
	}
	prefix, rest := splitWindowsRoot(dir)
	if prefix != "" && rest == "" {
		return dir
	}
	trimmed := strings.TrimRight(rest, `\`)
	if trimmed == "" {
		if prefix != "" {
			return prefix
		}
		return `\`
	}
	if idx := strings.LastIndexByte(trimmed, '\\'); idx >= 0 {
		if idx == 0 {
			if prefix != "" {
				return prefix
			}
			return `\`
		}
		return prefix + trimmed[:idx]
	}
	if prefix != "" {
		return prefix
	}
	return "."
}

func joinEnv(dir string, style PathStyle) string {
	if style == PathPOSIX {
		return path.Join(dir, ".env")
	}
	if dir == "." || dir == "" {
		return ".env"
	}
	if strings.HasSuffix(dir, `\`) || (len(dir) == 2 && isASCIILetter(dir[0]) && dir[1] == ':') {
		return dir + ".env"
	}
	return dir + `\.env`
}

// ParseDotenv reads KEY=VALUE lines. It strips an optional UTF-8 BOM, skips blank lines,
// `#` comments and lines without `=`. A line may start with `export `. A value is bare
// (trimmed, ends at ` #` or `\t#`), 'single quoted' (literal), or "double quoted"
// (with \n, \r, \t, \", \\ and \$ escapes). A later line for the same key wins.
// A value is literal: `$VAR` is not substituted.
func ParseDotenv(text string) map[string]string {
	text = strings.TrimPrefix(text, "\xef\xbb\xbf")
	out := map[string]string{}
	for line := range strings.SplitSeq(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if after, ok := strings.CutPrefix(line, "export "); ok {
			line = strings.TrimSpace(after)
		} else if after, ok := strings.CutPrefix(line, "export\t"); ok {
			line = strings.TrimSpace(after)
		}
		key, value, found := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" || strings.ContainsAny(key, " \t") {
			continue
		}
		out[key] = parseDotenvValue(strings.TrimSpace(value))
	}
	return out
}

func parseDotenvValue(value string) string {
	switch {
	case strings.HasPrefix(value, "'"):
		if end := strings.Index(value[1:], "'"); end >= 0 {
			return value[1 : 1+end]
		}
	case strings.HasPrefix(value, `"`):
		var b strings.Builder
		for i := 1; i < len(value); i++ {
			switch c := value[i]; {
			case c == '"':
				return b.String()
			case c == '\\' && i+1 < len(value):
				i++
				b.WriteString(unescapeDotenv(value[i]))
			default:
				b.WriteByte(c)
			}
		}
	}
	cut := strings.Index(value, " #")
	if tabCut := strings.Index(value, "\t#"); tabCut >= 0 && (cut < 0 || tabCut < cut) {
		cut = tabCut
	}
	if cut >= 0 {
		value = value[:cut]
	}
	return strings.TrimSpace(value)
}

func unescapeDotenv(c byte) string {
	switch c {
	case 'n':
		return "\n"
	case 'r':
		return "\r"
	case 't':
		return "\t"
	default:
		return string(c)
	}
}
