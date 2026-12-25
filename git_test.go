package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func gitTestCmd(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// requireGitRepo creates a temp repo with a local identity, skipping the test
// if git is not installed or `git init` fails.
func requireGitRepo(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not available: %v", err)
	}
	dir := t.TempDir()
	if out, err := gitTestCmd(dir, "init", "-q"); err != nil {
		t.Skipf("git init failed: %v: %s", err, strings.TrimSpace(out))
	}
	config := [][2]string{
		{"user.name", "Panda Test"},
		{"user.email", "panda@example.com"},
		{"commit.gpgsign", "false"},
		{"core.autocrlf", "false"},
	}
	for _, kv := range config {
		if out, err := gitTestCmd(dir, "config", kv[0], kv[1]); err != nil {
			t.Fatalf("git config %s failed: %v: %s", kv[0], err, strings.TrimSpace(out))
		}
	}
	return dir
}

func writeGitTestFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func gitTestSamePath(a, b string) bool {
	if ra, err := filepath.EvalSymlinks(a); err == nil {
		a = ra
	}
	if rb, err := filepath.EvalSymlinks(b); err == nil {
		b = rb
	}
	a = filepath.Clean(a)
	b = filepath.Clean(b)
	return a == b || strings.EqualFold(a, b)
}

func gitTestFindFile(files []GitFileStatus, path string, staged bool) (GitFileStatus, bool) {
	for _, f := range files {
		if f.Path == path && f.Staged == staged {
			return f, true
		}
	}
	return GitFileStatus{}, false
}

func TestGitParseBranchLines(t *testing.T) {
	cases := []struct {
		line   string
		branch string
		ahead  int
		behind int
	}{
		{"## main", "main", 0, 0},
		{"## main...origin/main", "main", 0, 0},
		{"## main...origin/main [ahead 1, behind 2]", "main", 1, 2},
		{"## feature/x...origin/feature/x [behind 3]", "feature/x", 0, 3},
		{"## topic...origin/topic [ahead 4]", "topic", 4, 0},
		{"## No commits yet on main", "main", 0, 0},
		{"## Initial commit on trunk", "trunk", 0, 0},
		{"## HEAD (no branch)", "HEAD", 0, 0},
	}
	for _, tc := range cases {
		branch, ahead, behind := parseGitBranchLine(tc.line)
		if branch != tc.branch || ahead != tc.ahead || behind != tc.behind {
			t.Errorf("parseGitBranchLine(%q) = (%q, %d, %d), want (%q, %d, %d)",
				tc.line, branch, ahead, behind, tc.branch, tc.ahead, tc.behind)
		}
	}
}

func TestGitParseStatusOutput(t *testing.T) {
	out := "## main...origin/main [ahead 1, behind 2]\n" +
		" M modified.txt\n" +
		"M  staged.txt\n" +
		"MM both.txt\n" +
		"R  old.txt -> new.txt\n" +
		"D  gone.txt\n" +
		"?? notes.txt\n" +
		"?? dir/\n" +
		"UU conflict.txt\n" +
		"!! ignored.log\n"

	branch, ahead, behind, files, err := parseGitStatusOutput(out)
	if err != nil {
		t.Fatalf("parseGitStatusOutput: %v", err)
	}
	if branch != "main" || ahead != 1 || behind != 2 {
		t.Fatalf("header parsed as branch=%q ahead=%d behind=%d", branch, ahead, behind)
	}
	want := []GitFileStatus{
		{Path: "modified.txt", Status: "M", Staged: false},
		{Path: "staged.txt", Status: "M", Staged: true},
		{Path: "both.txt", Status: "M", Staged: true},
		{Path: "both.txt", Status: "M", Staged: false},
		{Path: "new.txt", Status: "R", Staged: true},
		{Path: "gone.txt", Status: "D", Staged: true},
		{Path: "notes.txt", Status: "??", Staged: false},
		{Path: "dir/", Status: "??", Staged: false},
		{Path: "conflict.txt", Status: "U", Staged: false},
	}
	if len(files) != len(want) {
		t.Fatalf("got %d files %+v, want %d files %+v", len(files), files, len(want), want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Errorf("file[%d] = %+v, want %+v", i, files[i], want[i])
		}
	}
}

func TestGitStatusUntrackedAndDiffPreview(t *testing.T) {
	dir := requireGitRepo(t)

	writeGitTestFile(t, dir, "hello.txt", "hello\n")

	st, err := GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor: %v", err)
	}
	if !gitTestSamePath(st.RepoRoot, dir) {
		t.Errorf("RepoRoot = %q, want %q", st.RepoRoot, dir)
	}

	expectedBranch, err := gitTestCmd(dir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		t.Fatalf("symbolic-ref: %v", err)
	}
	expectedBranch = strings.TrimSpace(expectedBranch)
	if st.Branch != expectedBranch {
		t.Errorf("Branch = %q, want %q", st.Branch, expectedBranch)
	}
	if st.Ahead != 0 || st.Behind != 0 {
		t.Errorf("Ahead/Behind = %d/%d, want 0/0", st.Ahead, st.Behind)
	}
	if len(st.Files) != 1 {
		t.Fatalf("Files = %+v, want only the untracked file", st.Files)
	}
	if f := st.Files[0]; f.Path != "hello.txt" || f.Status != "??" || f.Staged {
		t.Errorf("Files[0] = %+v, want {hello.txt ?? false}", f)
	}

	preview, err := GitDiffFor(dir, "hello.txt")
	if err != nil {
		t.Fatalf("GitDiffFor untracked: %v", err)
	}
	if preview != "hello\n" {
		t.Errorf("untracked preview = %q, want %q", preview, "hello\n")
	}
}

func TestGitStageCommitModifyFlow(t *testing.T) {
	dir := requireGitRepo(t)

	writeGitTestFile(t, dir, "hello.txt", "hello\n")
	if err := GitStage(dir, "hello.txt"); err != nil {
		t.Fatalf("GitStage: %v", err)
	}

	st, err := GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor after stage: %v", err)
	}
	f, ok := gitTestFindFile(st.Files, "hello.txt", true)
	if !ok || f.Status != "A" {
		t.Fatalf("after stage, Files = %+v, want staged A hello.txt", st.Files)
	}
	if _, ok := gitTestFindFile(st.Files, "hello.txt", false); ok {
		t.Errorf("unexpected unstaged entry after stage: %+v", st.Files)
	}

	// A staged-only new file should produce a diff via GitDiffFor.
	stagedDiff, err := GitDiffFor(dir, "hello.txt")
	if err != nil {
		t.Fatalf("GitDiffFor staged new file: %v", err)
	}
	if !strings.Contains(stagedDiff, "+hello") {
		t.Errorf("staged new file diff missing content: %q", stagedDiff)
	}

	if err := GitCommit(dir, "initial commit"); err != nil {
		t.Fatalf("GitCommit initial: %v", err)
	}

	st, err = GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor after commit: %v", err)
	}
	if len(st.Files) != 0 {
		t.Errorf("Files after commit = %+v, want clean tree", st.Files)
	}
	if st.Branch == "" {
		t.Error("Branch is empty after commit")
	}

	writeGitTestFile(t, dir, "hello.txt", "hello\nworld\n")
	st, err = GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor after modify: %v", err)
	}
	f, ok = gitTestFindFile(st.Files, "hello.txt", false)
	if !ok || f.Status != "M" {
		t.Fatalf("after modify, Files = %+v, want unstaged M hello.txt", st.Files)
	}

	diff, err := GitDiffFor(dir, "hello.txt")
	if err != nil {
		t.Fatalf("GitDiffFor modified: %v", err)
	}
	if strings.TrimSpace(diff) == "" {
		t.Fatal("diff for modified file is empty")
	}
	if !strings.Contains(diff, "+world") {
		t.Errorf("diff missing added line: %q", diff)
	}

	if err := GitStage(dir, "hello.txt"); err != nil {
		t.Fatalf("GitStage modified: %v", err)
	}
	st, err = GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor after second stage: %v", err)
	}
	f, ok = gitTestFindFile(st.Files, "hello.txt", true)
	if !ok || f.Status != "M" {
		t.Fatalf("after second stage, Files = %+v, want staged M hello.txt", st.Files)
	}

	// Staged-only modification still yields a non-empty diff.
	stagedDiff, err = GitDiffFor(dir, "hello.txt")
	if err != nil {
		t.Fatalf("GitDiffFor staged modification: %v", err)
	}
	if !strings.Contains(stagedDiff, "+world") {
		t.Errorf("staged modification diff missing added line: %q", stagedDiff)
	}

	if err := GitCommit(dir, "second commit"); err != nil {
		t.Fatalf("GitCommit second: %v", err)
	}
	st, err = GitStatusFor(dir)
	if err != nil {
		t.Fatalf("GitStatusFor after second commit: %v", err)
	}
	if len(st.Files) != 0 {
		t.Errorf("Files after second commit = %+v, want clean tree", st.Files)
	}

	countOut, err := gitTestCmd(dir, "rev-list", "--count", "HEAD")
	if err != nil {
		t.Fatalf("rev-list: %v", err)
	}
	if strings.TrimSpace(countOut) != "2" {
		t.Errorf("commit count = %q, want 2", strings.TrimSpace(countOut))
	}
}

func TestGitStatusNotARepo(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("git not available: %v", err)
	}
	dir := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
	if _, err := GitStatusFor(dir); err == nil {
		t.Fatal("GitStatusFor outside a repository succeeded, want error")
	}
}

func TestGitMissingBinary(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := GitStatusFor(t.TempDir()); err == nil {
		t.Fatal("GitStatusFor with git unavailable succeeded, want error")
	}
}
