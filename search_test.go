package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestSearchLiteralBasic(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "a.txt"), "hello world\nnothing here\nsay hello again\n")
	writeTestFile(t, filepath.Join(root, "sub", "b.go"), "// hello from go\npackage main\n")

	matches, err := SearchWorkspace(root, "hello", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 3 {
		t.Fatalf("expected 3 matches, got %d: %+v", len(matches), matches)
	}
	// Deterministic order: a.txt lines then sub/b.go, by path/line/col.
	want := []struct {
		path string
		line int
		col  int
		text string
	}{
		{filepath.Join("a.txt"), 1, 0, "hello world"},
		{filepath.Join("a.txt"), 3, 4, "say hello again"},
		{filepath.Join("sub", "b.go"), 1, 3, "// hello from go"},
	}
	for i, w := range want {
		m := matches[i]
		if m.Path != w.path || m.Line != w.line || m.Col != w.col || m.Text != w.text {
			t.Errorf("match %d = %+v, want path=%q line=%d col=%d text=%q", i, m, w.path, w.line, w.col, w.text)
		}
	}
}

func TestSearchLiteralRegexMetacharacters(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "meta.txt"), "a+b (c) [d] $e ^f aabb\nplain ab\n")

	matches, err := SearchWorkspace(root, "a+b (c) [d] $e ^f", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 literal match, got %d: %+v", len(matches), matches)
	}
	if matches[0].Col != 0 || matches[0].Line != 1 {
		t.Fatalf("unexpected match position: %+v", matches[0])
	}
}

func TestSearchCaseSensitivity(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "case.txt"), "Hello\nhello\nHELLO\n")

	insensitive, err := SearchWorkspace(root, "hello", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace insensitive: %v", err)
	}
	if len(insensitive) != 3 {
		t.Fatalf("expected 3 case-insensitive matches, got %d", len(insensitive))
	}
	sensitive, err := SearchWorkspace(root, "hello", SearchOptions{CaseSensitive: true})
	if err != nil {
		t.Fatalf("SearchWorkspace sensitive: %v", err)
	}
	if len(sensitive) != 1 || sensitive[0].Line != 2 {
		t.Fatalf("expected 1 case-sensitive match on line 2, got %+v", sensitive)
	}
}

func TestSearchRegex(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "re.txt"), "foo123\nbar456\nFOO789\nfoo\n")

	matches, err := SearchWorkspace(root, `foo\d+`, SearchOptions{Regex: true})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 regex matches, got %d: %+v", len(matches), matches)
	}
	if matches[0].Line != 1 || matches[1].Line != 3 {
		t.Fatalf("unexpected lines: %+v", matches)
	}
	if matches[0].Col != 0 || matches[0].Text != "foo123" {
		t.Fatalf("unexpected first match: %+v", matches[0])
	}

	// Case-sensitive regex should only hit the lowercase line.
	sensitive, err := SearchWorkspace(root, `foo\d+`, SearchOptions{Regex: true, CaseSensitive: true})
	if err != nil {
		t.Fatalf("SearchWorkspace sensitive regex: %v", err)
	}
	if len(sensitive) != 1 || sensitive[0].Line != 1 {
		t.Fatalf("expected only line 1, got %+v", sensitive)
	}

	// Invalid regex returns an error.
	if _, err := SearchWorkspace(root, `(unclosed`, SearchOptions{Regex: true}); err == nil {
		t.Fatal("expected error for invalid regex")
	}
}

func TestSearchWholeWord(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "word.txt"), "cat\nconcatenate\ncat_1\ncat-dog\nbobcat\ncat.\n")

	matches, err := SearchWorkspace(root, "cat", SearchOptions{WholeWord: true})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	gotLines := make([]int, 0, len(matches))
	for _, m := range matches {
		gotLines = append(gotLines, m.Line)
	}
	// Matches: line 1 (cat), line 4 (cat-dog), line 6 (cat.); cat_1 is a word.
	wantLines := []int{1, 4, 6}
	if len(gotLines) != len(wantLines) {
		t.Fatalf("whole-word lines = %v, want %v (matches=%+v)", gotLines, wantLines, matches)
	}
	for i := range wantLines {
		if gotLines[i] != wantLines[i] {
			t.Fatalf("whole-word lines = %v, want %v", gotLines, wantLines)
		}
	}

	// Whole-word combined with regex.
	reMatches, err := SearchWorkspace(root, `c.t`, SearchOptions{Regex: true, WholeWord: true})
	if err != nil {
		t.Fatalf("SearchWorkspace regex whole word: %v", err)
	}
	if len(reMatches) != 3 {
		t.Fatalf("expected 3 regex whole-word matches, got %d: %+v", len(reMatches), reMatches)
	}
}

func TestSearchSkipsIgnoredDirsAndFiles(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "keep.txt"), "needle keep\n")
	writeTestFile(t, filepath.Join(root, "node_modules", "pkg", "x.js"), "needle node_modules\n")
	writeTestFile(t, filepath.Join(root, "vendor", "v.go"), "needle vendor\n")
	writeTestFile(t, filepath.Join(root, "bin", "b.txt"), "needle bin\n")
	writeTestFile(t, filepath.Join(root, "dist", "d.txt"), "needle dist\n")
	writeTestFile(t, filepath.Join(root, "build", "b.txt"), "needle build\n")
	writeTestFile(t, filepath.Join(root, ".git", "config"), "needle git\n")
	writeTestFile(t, filepath.Join(root, ".wails", "w.txt"), "needle wails\n")
	writeTestFile(t, filepath.Join(root, ".hidden", "h.txt"), "needle hidden dir\n")
	writeTestFile(t, filepath.Join(root, ".hiddenfile"), "needle hidden file\n")
	writeTestFile(t, filepath.Join(root, "sub", ".secret"), "needle nested hidden\n")
	writeTestFile(t, filepath.Join(root, "sub", "ok.txt"), "needle ok\n")

	matches, err := SearchWorkspace(root, "needle", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("expected 2 matches, got %d: %+v", len(matches), matches)
	}
	paths := []string{matches[0].Path, matches[1].Path}
	want := []string{"keep.txt", filepath.Join("sub", "ok.txt")}
	for i := range want {
		if paths[i] != want[i] {
			t.Errorf("path %d = %q, want %q", i, paths[i], want[i])
		}
	}

	// A hidden root directory itself should still be searched.
	hiddenRoot := filepath.Join(t.TempDir(), ".workspace")
	writeTestFile(t, filepath.Join(hiddenRoot, "inside.txt"), "needle inside\n")
	rootMatches, err := SearchWorkspace(hiddenRoot, "needle", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace hidden root: %v", err)
	}
	if len(rootMatches) != 1 || rootMatches[0].Path != "inside.txt" {
		t.Fatalf("expected hidden root to be searched, got %+v", rootMatches)
	}
}

func TestSearchSkipsBinaryAndLargeFiles(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "text.txt"), "needle text\n")
	// NUL byte makes the file binary.
	writeTestFile(t, filepath.Join(root, "nul.bin"), "needle\x00binary\n")
	// Invalid UTF-8 makes the file binary.
	writeTestFile(t, filepath.Join(root, "invalid.bin"), "needle \xff\xfe bytes\n")

	// A valid UTF-8 file just over 2 MB must be skipped.
	bigLine := "needle " + strings.Repeat("x", 1024) + "\n"
	big := strings.Repeat(bigLine, (maxSearchFileSize/len(bigLine))+2)
	if len(big) <= maxSearchFileSize {
		t.Fatalf("test setup: large file is %d bytes, want > %d", len(big), maxSearchFileSize)
	}
	writeTestFile(t, filepath.Join(root, "large.txt"), big)

	matches, err := SearchWorkspace(root, "needle", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 1 || matches[0].Path != "text.txt" {
		t.Fatalf("expected only text.txt, got %+v", matches)
	}
}

func TestSearchMaxResults(t *testing.T) {
	root := t.TempDir()
	var b strings.Builder
	for i := 0; i < 250; i++ {
		b.WriteString("needle line\n")
	}
	writeTestFile(t, filepath.Join(root, "many.txt"), b.String())

	// Default limit is 200.
	matches, err := SearchWorkspace(root, "needle", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 200 {
		t.Fatalf("expected default 200 results, got %d", len(matches))
	}
	if matches[0].Line != 1 || matches[199].Line != 200 {
		t.Fatalf("unexpected first/last lines: %d, %d", matches[0].Line, matches[199].Line)
	}

	// Explicit smaller limit.
	limited, err := SearchWorkspace(root, "needle", SearchOptions{MaxResults: 5})
	if err != nil {
		t.Fatalf("SearchWorkspace limited: %v", err)
	}
	if len(limited) != 5 {
		t.Fatalf("expected 5 results, got %d", len(limited))
	}
	for i, m := range limited {
		if m.Line != i+1 {
			t.Errorf("match %d line = %d, want %d", i, m.Line, i+1)
		}
	}

	// Negative MaxResults falls back to the default.
	negative, err := SearchWorkspace(root, "needle", SearchOptions{MaxResults: -3})
	if err != nil {
		t.Fatalf("SearchWorkspace negative max: %v", err)
	}
	if len(negative) != 200 {
		t.Fatalf("expected 200 results for negative max, got %d", len(negative))
	}
}

func TestSearchOrderingAcrossFiles(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "z.txt"), "needle needle\n")
	writeTestFile(t, filepath.Join(root, "a.txt"), "needle\n")
	writeTestFile(t, filepath.Join(root, "m.txt"), "x\nneedle\n")

	matches, err := SearchWorkspace(root, "needle", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	want := []struct {
		path string
		line int
		col  int
	}{
		{"a.txt", 1, 0},
		{"m.txt", 2, 0},
		{"z.txt", 1, 0},
		{"z.txt", 1, 7},
	}
	if len(matches) != len(want) {
		t.Fatalf("expected %d matches, got %d: %+v", len(want), len(matches), matches)
	}
	for i, w := range want {
		m := matches[i]
		if m.Path != w.path || m.Line != w.line || m.Col != w.col {
			t.Errorf("match %d = %+v, want %+v", i, m, w)
		}
	}
}

func TestSearchNoMatchesAndEmptyQuery(t *testing.T) {
	root := t.TempDir()
	writeTestFile(t, filepath.Join(root, "a.txt"), "nothing to see\n")

	matches, err := SearchWorkspace(root, "missing", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace: %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("expected no matches, got %+v", matches)
	}

	empty, err := SearchWorkspace(root, "", SearchOptions{})
	if err != nil {
		t.Fatalf("SearchWorkspace empty query: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected no matches for empty query, got %+v", empty)
	}

	if _, err := SearchWorkspace(filepath.Join(root, "does-not-exist"), "x", SearchOptions{}); err == nil {
		t.Fatal("expected error for missing root")
	}
}

func TestReplaceInFilePreservesCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "crlf.txt")
	original := "foo bar\r\nsecond foo line\r\nfoo\r\n"
	writeTestFile(t, path, original)

	count, err := ReplaceInFile(path, "foo", "baz", SearchOptions{})
	if err != nil {
		t.Fatalf("ReplaceInFile: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 replacements, got %d", count)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	want := "baz bar\r\nsecond baz line\r\nbaz\r\n"
	if string(got) != want {
		t.Fatalf("got %q, want %q", string(got), want)
	}
}

func TestReplaceInFilePreservesLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "lf.txt")
	writeTestFile(t, path, "alpha\nbeta alpha\n")

	count, err := ReplaceInFile(path, "alpha", "gamma", SearchOptions{})
	if err != nil {
		t.Fatalf("ReplaceInFile: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 replacements, got %d", count)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read result: %v", err)
	}
	if string(got) != "gamma\nbeta gamma\n" {
		t.Fatalf("unexpected content %q", string(got))
	}
}

func TestReplaceInFileOptions(t *testing.T) {
	dir := t.TempDir()

	// Case-sensitive replacement leaves other casings unchanged.
	casePath := filepath.Join(dir, "case.txt")
	writeTestFile(t, casePath, "Foo foo FOO\n")
	count, err := ReplaceInFile(casePath, "foo", "x", SearchOptions{CaseSensitive: true})
	if err != nil {
		t.Fatalf("ReplaceInFile case-sensitive: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 replacement, got %d", count)
	}
	got, _ := os.ReadFile(casePath)
	if string(got) != "Foo x FOO\n" {
		t.Fatalf("unexpected content %q", string(got))
	}

	// Regex replacement with capture group reference.
	rePath := filepath.Join(dir, "re.txt")
	writeTestFile(t, rePath, "id=12 id=345\n")
	count, err = ReplaceInFile(rePath, `id=(\d+)`, "id:${1}", SearchOptions{Regex: true})
	if err != nil {
		t.Fatalf("ReplaceInFile regex: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 regex replacements, got %d", count)
	}
	got, _ = os.ReadFile(rePath)
	if string(got) != "id:12 id:345\n" {
		t.Fatalf("unexpected regex content %q", string(got))
	}

	// Whole-word replacement.
	wordPath := filepath.Join(dir, "word.txt")
	writeTestFile(t, wordPath, "cat concatenate cat_1 cat-dog cat.\n")
	count, err = ReplaceInFile(wordPath, "cat", "dog", SearchOptions{WholeWord: true})
	if err != nil {
		t.Fatalf("ReplaceInFile whole word: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 whole-word replacements, got %d", count)
	}
	got, _ = os.ReadFile(wordPath)
	if string(got) != "dog concatenate cat_1 dog-dog dog.\n" {
		t.Fatalf("unexpected whole-word content %q", string(got))
	}
}

func TestReplaceInFileNoMatchesDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "same.txt")
	const original = "no match here\r\n"
	writeTestFile(t, path, original)

	// Make the file old and read-only; if ReplaceInFile tried to write, the
	// write would fail or the timestamp would change.
	oldTime := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(path, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	if err := os.Chmod(path, 0o444); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	count, err := ReplaceInFile(path, "absent", "x", SearchOptions{})
	if err != nil {
		t.Fatalf("ReplaceInFile: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected 0 replacements, got %d", count)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if string(got) != original {
		t.Fatalf("content changed: %q", string(got))
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.ModTime().Equal(oldTime) && info.ModTime().Sub(oldTime).Abs() > time.Second {
		t.Fatalf("file was rewritten: modtime %v != %v", info.ModTime(), oldTime)
	}

	// Invalid regex returns an error.
	if _, err := ReplaceInFile(path, "(unclosed", "x", SearchOptions{Regex: true}); err == nil {
		t.Fatal("expected error for invalid regex")
	}
	// Empty query is a no-op.
	count, err = ReplaceInFile(path, "", "x", SearchOptions{})
	if err != nil || count != 0 {
		t.Fatalf("empty query: count=%d err=%v", count, err)
	}
}

func TestReplaceInFilePreservesLineEndingMix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mix.txt")
	writeTestFile(t, path, "a foo\r\nb foo\nc foo\r\nno newline foo")
	count, err := ReplaceInFile(path, "foo", "bar", SearchOptions{})
	if err != nil {
		t.Fatalf("ReplaceInFile: %v", err)
	}
	if count != 4 {
		t.Fatalf("expected 4 replacements, got %d", count)
	}
	got, _ := os.ReadFile(path)
	want := "a bar\r\nb bar\nc bar\r\nno newline bar"
	if string(got) != want {
		t.Fatalf("got %q, want %q", string(got), want)
	}
}
