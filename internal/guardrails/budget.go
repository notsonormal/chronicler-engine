package guardrails

import (
	"fmt"
	"sort"
	"strings"
)

// MaxFileLines is the readability limit for one Go file, production or test.
const MaxFileLines = 2000

// SourceFile is a Go file with its `wc -l` line count, blank and comment lines included.
type SourceFile struct {
	Path   string
	Lines  int
	IsTest bool
}

// CheckBudget returns one line per file over MaxFileLines, sorted by path.
func CheckBudget(files []SourceFile) []string {
	var over []SourceFile
	for _, f := range files {
		if f.Lines > MaxFileLines {
			over = append(over, f)
		}
	}
	sort.Slice(over, func(i, j int) bool {
		if over[i].Path != over[j].Path {
			return over[i].Path < over[j].Path
		}
		return over[i].Lines < over[j].Lines
	})
	out := make([]string, len(over))
	for i, f := range over {
		out[i] = fmt.Sprintf("%s: %d lines, the limit is %d: split the file", f.Path, f.Lines, MaxFileLines)
	}
	return out
}

func Sizes(files []SourceFile) string {
	type count struct{ prod, test int }
	counts := map[string]*count{}
	for _, f := range files {
		dir := dirOf(f.Path)
		if counts[dir] == nil {
			counts[dir] = &count{}
		}
		if f.IsTest {
			counts[dir].test += f.Lines
		} else {
			counts[dir].prod += f.Lines
		}
	}
	var dirs []string
	for dir := range counts {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	var b strings.Builder
	for _, dir := range dirs {
		fmt.Fprintf(&b, "%6d prod %6d test  %s\n", counts[dir].prod, counts[dir].test, dir)
	}
	return b.String()
}
