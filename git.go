package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// GitFileStatus describes one path reported by git status.
type GitFileStatus struct {
	Path   string // relative to repo root
	Status string // "M", "A", "D", "R", "??" etc
	Staged bool
}

// GitStatus is a snapshot of a repository's working tree and branch state.
type GitStatus struct {
	RepoRoot string
	Branch   string
	Files    []GitFileStatus
	Ahead    int
	Behind   int
}

// runGit runs git with the given arguments in dir, without a shell.
func runGit(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return stdout.String(), nil
}

// gitRepoRoot returns the absolute root of the repository containing dir.
func gitRepoRoot(dir string) (string, error) {
	out, err := runGit(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root := strings.TrimSpace(out)
	if root == "" {
		return "", fmt.Errorf("git: rev-parse returned an empty repository root")
	}
	return filepath.Clean(root), nil
}

// GitStatusFor returns the repository root, current branch, ahead/behind
// counts and file changes for the repository containing root.
func GitStatusFor(root string) (GitStatus, error) {
	repoRoot, err := gitRepoRoot(root)
	if err != nil {
		return GitStatus{}, err
	}
	out, err := runGit(repoRoot, "-c", "core.quotepath=false", "status", "--porcelain=v1", "-b")
	if err != nil {
		return GitStatus{}, err
	}
	branch, ahead, behind, files, err := parseGitStatusOutput(out)
	if err != nil {
		return GitStatus{}, err
	}
	if files == nil {
		files = []GitFileStatus{}
	}
	return GitStatus{
		RepoRoot: repoRoot,
		Branch:   branch,
		Files:    files,
		Ahead:    ahead,
		Behind:   behind,
	}, nil
}

// GitDiffFor returns a unified diff for a tracked file (including staged-only
// changes) or the contents of an untracked file as a preview.
func GitDiffFor(root, relPath string) (string, error) {
	if strings.TrimSpace(relPath) == "" {
		return "", fmt.Errorf("git diff: empty path")
	}
	repoRoot, err := gitRepoRoot(root)
	if err != nil {
		return "", err
	}
	rel := filepath.ToSlash(relPath)

	out, err := runGit(repoRoot, "diff", "--no-color", "--", rel)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) != "" {
		return out, nil
	}

	// No unstaged diff. If the path is untracked, show its contents instead.
	if statusOut, serr := runGit(repoRoot, "status", "--porcelain=v1", "--", rel); serr == nil {
		for _, line := range strings.Split(statusOut, "\n") {
			line = strings.TrimSuffix(line, "\r")
			if len(line) >= 2 && line[0] == '?' && line[1] == '?' {
				full := filepath.Join(repoRoot, filepath.FromSlash(rel))
				data, rerr := os.ReadFile(full)
				if rerr != nil {
					return "", fmt.Errorf("read untracked file %s: %w", rel, rerr)
				}
				return string(data), nil
			}
		}
	}

	// Tracked file with only staged changes.
	staged, err := runGit(repoRoot, "diff", "--cached", "--no-color", "--", rel)
	if err != nil {
		return "", err
	}
	return staged, nil
}

// GitStage stages the given paths (relative to root or the repo root).
func GitStage(root string, paths ...string) error {
	if len(paths) == 0 {
		return fmt.Errorf("git add: no paths given")
	}
	args := make([]string, 0, len(paths)+2)
	args = append(args, "add", "--")
	for _, p := range paths {
		if strings.TrimSpace(p) == "" {
			return fmt.Errorf("git add: empty path")
		}
		args = append(args, filepath.ToSlash(p))
	}
	_, err := runGit(root, args...)
	return err
}

// GitCommit creates a commit with the given message using the repository's
// configured identity.
func GitCommit(root, message string) error {
	if strings.TrimSpace(message) == "" {
		return fmt.Errorf("git commit: empty message")
	}
	_, err := runGit(root, "commit", "-m", message)
	return err
}

// parseGitBranchLine parses the "## ..." header from porcelain v1 -b output.
func parseGitBranchLine(line string) (branch string, ahead, behind int) {
	line = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "##"))
	if i := strings.Index(line, " ["); i >= 0 {
		info := strings.TrimSpace(line[i+2:])
		line = line[:i]
		info = strings.TrimSuffix(info, "]")
		for _, part := range strings.Split(info, ",") {
			fields := strings.Fields(part)
			if len(fields) != 2 {
				continue
			}
			n, err := strconv.Atoi(fields[1])
			if err != nil {
				continue
			}
			switch fields[0] {
			case "ahead":
				ahead = n
			case "behind":
				behind = n
			}
		}
	}
	if i := strings.Index(line, "..."); i >= 0 {
		line = line[:i]
	}
	switch {
	case strings.HasPrefix(line, "No commits yet on "):
		line = strings.TrimPrefix(line, "No commits yet on ")
	case strings.HasPrefix(line, "Initial commit on "):
		line = strings.TrimPrefix(line, "Initial commit on ")
	case line == "HEAD (no branch)":
		line = "HEAD"
	}
	return strings.TrimSpace(line), ahead, behind
}

// parseGitStatusOutput parses `git status --porcelain=v1 -b` output.
func parseGitStatusOutput(out string) (branch string, ahead, behind int, files []GitFileStatus, err error) {
	for _, raw := range strings.Split(out, "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		if raw == "" {
			continue
		}
		if strings.HasPrefix(raw, "##") {
			branch, ahead, behind = parseGitBranchLine(raw)
			continue
		}
		if len(raw) < 3 {
			continue
		}
		x, y := raw[0], raw[1]
		path := parsePorcelainPath(raw[3:])

		if x == '!' && y == '!' {
			continue // ignored
		}
		if x == '?' && y == '?' {
			files = append(files, GitFileStatus{Path: path, Status: "??", Staged: false})
			continue
		}
		if isUnmergedStatus(x, y) {
			files = append(files, GitFileStatus{Path: path, Status: "U", Staged: false})
			continue
		}
		if x != ' ' {
			files = append(files, GitFileStatus{Path: path, Status: string(x), Staged: true})
		}
		if y != ' ' {
			files = append(files, GitFileStatus{Path: path, Status: string(y), Staged: false})
		}
	}
	return branch, ahead, behind, files, nil
}

func isUnmergedStatus(x, y byte) bool {
	switch string([]byte{x, y}) {
	case "DD", "AU", "UD", "UA", "DU", "AA", "UU":
		return true
	}
	return false
}

// parsePorcelainPath extracts the (new) path from a porcelain line's path
// field, handling renames ("old -> new") and git's C-style quoted paths.
func parsePorcelainPath(raw string) string {
	if _, nw, ok := splitRenamePath(raw); ok {
		return unquoteGitPath(nw)
	}
	return unquoteGitPath(raw)
}

func splitRenamePath(s string) (old, nw string, ok bool) {
	if strings.HasPrefix(s, "\"") {
		for i := 1; i < len(s); i++ {
			if s[i] == '\\' {
				i++
				continue
			}
			if s[i] == '"' {
				rest := s[i+1:]
				if strings.HasPrefix(rest, " -> ") {
					return s[:i+1], rest[4:], true
				}
				return "", "", false
			}
		}
		return "", "", false
	}
	if i := strings.Index(s, " -> "); i >= 0 {
		return s[:i], s[i+4:], true
	}
	return "", "", false
}

func unquoteGitPath(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		if unq, err := strconv.Unquote(s); err == nil {
			return unq
		}
		return s[1 : len(s)-1]
	}
	return s
}
