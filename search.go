package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// SearchOptions controls how SearchWorkspace and ReplaceInFile match text.
type SearchOptions struct {
	CaseSensitive bool
	Regex         bool
	WholeWord     bool
	MaxResults    int
}

// SearchMatch describes one match found by SearchWorkspace.
type SearchMatch struct {
	Path string // path relative to the searched root
	Line int    // 1-based line number
	Col  int    // 0-based byte column within the line
	Text string // full line text without trailing CR/LF
}

const (
	defaultMaxSearchResults = 200
	maxSearchFileSize       = 2 * 1024 * 1024 // 2 MB
)

var ignoredSearchDirs = map[string]struct{}{
	".git":         {},
	"node_modules": {},
	"vendor":       {},
	"bin":          {},
	"dist":         {},
	"build":        {},
	".wails":       {},
}

// isHiddenName reports whether a file or directory name is hidden.
func isHiddenName(name string) bool {
	return len(name) > 0 && name[0] == '.'
}

// shouldSkipSearchDir reports whether a directory should not be descended into.
func shouldSkipSearchDir(name string) bool {
	if _, ok := ignoredSearchDirs[strings.ToLower(name)]; ok {
		return true
	}
	return isHiddenName(name)
}

// compileSearchPattern turns a query and its options into a matcher.
// Literal queries are quoted so they cannot be interpreted as regex syntax.
func compileSearchPattern(query string, opts SearchOptions) (*regexp.Regexp, error) {
	pattern := query
	if !opts.Regex {
		pattern = regexp.QuoteMeta(query)
	}
	if !opts.CaseSensitive {
		pattern = "(?i)" + pattern
	}
	return regexp.Compile(pattern)
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_'
}

// matchIndices returns the submatch index slices for all non-empty matches
// in line, applying the whole-word filter when requested. Each entry begins
// with the [start, end] byte indices of the match, followed by submatch
// indices so it can be passed to Regexp.ExpandString.
func matchIndices(line string, re *regexp.Regexp, wholeWord bool) [][]int {
	all := re.FindAllStringSubmatchIndex(line, -1)
	if !wholeWord {
		return all
	}
	filtered := all[:0]
	for _, loc := range all {
		start, end := loc[0], loc[1]
		if start == end {
			continue
		}
		if start > 0 && isWordByte(line[start-1]) {
			continue
		}
		if end < len(line) && isWordByte(line[end]) {
			continue
		}
		filtered = append(filtered, loc)
	}
	return filtered
}

// isBinaryData reports whether data looks like a binary file: it contains a
// NUL byte or is not valid UTF-8.
func isBinaryData(data []byte) bool {
	if !utf8.Valid(data) {
		return true
	}
	for _, b := range data {
		if b == 0 {
			return true
		}
	}
	return false
}

// SearchWorkspace searches all eligible files under root and returns matches
// ordered by path, line and column. Paths in the result are relative to root.
func SearchWorkspace(root, query string, opts SearchOptions) ([]SearchMatch, error) {
	if query == "" {
		return nil, nil
	}
	maxResults := opts.MaxResults
	if maxResults <= 0 {
		maxResults = defaultMaxSearchResults
	}
	re, err := compileSearchPattern(query, opts)
	if err != nil {
		return nil, fmt.Errorf("invalid search pattern: %w", err)
	}

	root = filepath.Clean(root)
	results := make([]SearchMatch, 0, 16)

	walkErr := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// Report problems with the root itself; skip unreadable entries.
			if path == root {
				return err
			}
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path == root {
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if shouldSkipSearchDir(name) {
				return filepath.SkipDir
			}
			return nil
		}
		if isHiddenName(name) || !d.Type().IsRegular() {
			return nil
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return nil
		}
		if info.Size() > maxSearchFileSize {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return nil
		}
		if len(data) > maxSearchFileSize || isBinaryData(data) {
			return nil
		}

		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			rel = path
		}

		content := string(data)
		lines := strings.Split(content, "\n")
		for i, line := range lines {
			line = strings.TrimSuffix(line, "\r")
			for _, loc := range matchIndices(line, re, opts.WholeWord) {
				if loc[0] == loc[1] {
					continue
				}
				results = append(results, SearchMatch{
					Path: rel,
					Line: i + 1,
					Col:  loc[0],
					Text: line,
				})
				if len(results) >= maxResults {
					return filepath.SkipAll
				}
			}
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Slice(results, func(i, j int) bool {
		a, b := results[i], results[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Col < b.Col
	})

	if len(results) > maxResults {
		results = results[:maxResults]
	}
	return results, nil
}

// splitLineEnding separates a line segment (as produced by splitting on '\n')
// into its content and its original line ending.
func splitLineEnding(seg string) (content, ending string) {
	if strings.HasSuffix(seg, "\r") {
		return seg[:len(seg)-1], "\r\n"
	}
	return seg, "\n"
}

// ReplaceInFile replaces every match of query in path with replacement,
// preserving the file's original line endings. The file is only written when
// at least one match was replaced. It returns the number of replacements.
func ReplaceInFile(path, query, replacement string, opts SearchOptions) (int, error) {
	if query == "" {
		return 0, nil
	}
	re, err := compileSearchPattern(query, opts)
	if err != nil {
		return 0, fmt.Errorf("invalid search pattern: %w", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	if isBinaryData(data) {
		return 0, nil
	}

	segments := strings.Split(string(data), "\n")
	var out strings.Builder
	out.Grow(len(data))
	count := 0

	for i, seg := range segments {
		last := i == len(segments)-1
		var content, ending string
		if last {
			content, ending = seg, ""
		} else {
			content, ending = splitLineEnding(seg)
		}

		matches := matchIndices(content, re, opts.WholeWord)
		if len(matches) == 0 {
			out.WriteString(content)
			out.WriteString(ending)
			continue
		}

		pos := 0
		for _, loc := range matches {
			start, end := loc[0], loc[1]
			if start < pos || start == end {
				continue
			}
			out.WriteString(content[pos:start])
			if opts.Regex {
				// Support capture group references such as $1 in regex mode.
				out.Write(re.ExpandString(nil, replacement, content, loc))
			} else {
				out.WriteString(replacement)
			}
			pos = end
			count++
		}
		out.WriteString(content[pos:])
		out.WriteString(ending)
	}

	if count == 0 {
		return 0, nil
	}
	mode := fs.FileMode(0o644)
	if info, statErr := os.Stat(path); statErr == nil {
		mode = info.Mode().Perm()
	}
	if err := os.WriteFile(path, []byte(out.String()), mode); err != nil {
		return 0, err
	}
	return count, nil
}
