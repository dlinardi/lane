// Package testutil provides helpers for creating temporary git repositories in
// tests. All helpers fail the test immediately on error, so callers do not need
// to check return values for setup failures.
package testutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// CreateTempRepo initializes a new git repository in a temporary directory and
// returns its path. The directory is removed automatically when the test ends.
// The repo is configured with a deterministic identity and "main" as the
// initial branch so tests are independent of the host git configuration.
func CreateTempRepo(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()
	gitCmd(t, dir, "init", "-b", "main")
	gitCmd(t, dir, "config", "user.email", "test@example.com")
	gitCmd(t, dir, "config", "user.name", "Test User")
	// Keep commits fast and deterministic regardless of host config.
	gitCmd(t, dir, "config", "commit.gpgsign", "false")

	return dir
}

// CreateCommit writes (or overwrites) a file and commits it with the given
// message, returning the resulting commit SHA. A unique file name is derived
// from the message so repeated calls produce distinct commits.
func CreateCommit(t *testing.T, repoPath, message string) string {
	t.Helper()

	name := "file-" + sanitize(message) + ".txt"
	WriteFile(t, repoPath, name, message)
	gitCmd(t, repoPath, "add", name)
	gitCmd(t, repoPath, "commit", "-m", message)

	return gitOutput(t, repoPath, "rev-parse", "HEAD")
}

// WriteFile writes content to a file at relPath within repoPath, creating any
// parent directories as needed.
func WriteFile(t *testing.T, repoPath, relPath, content string) {
	t.Helper()

	full := filepath.Join(repoPath, relPath)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", relPath, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", relPath, err)
	}
}

// CreateBranch creates a branch at the current HEAD without checking it out.
func CreateBranch(t *testing.T, repoPath, name string) {
	t.Helper()
	gitCmd(t, repoPath, "branch", name)
}

// Git runs an arbitrary git command in repoPath, failing the test on error. It
// is exported so tests can perform setup steps not covered by the other
// helpers.
func Git(t *testing.T, repoPath string, args ...string) string {
	t.Helper()
	return gitOutput(t, repoPath, args...)
}

// gitCmd runs a git command and fails the test on error, discarding output.
func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	_ = gitOutput(t, dir, args...)
}

// gitOutput runs a git command, returning trimmed combined output and failing
// the test on error.
func gitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()

	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return trimTrailingNewline(string(out))
}

// sanitize turns an arbitrary message into a filesystem-safe fragment.
func sanitize(s string) string {
	var b []rune
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b = append(b, r)
		default:
			b = append(b, '-')
		}
	}
	if len(b) == 0 {
		return "empty"
	}
	return string(b)
}

// trimTrailingNewline removes a single trailing newline (and carriage return)
// from git output.
func trimTrailingNewline(s string) string {
	s = trimSuffix(s, "\n")
	s = trimSuffix(s, "\r")
	return s
}

func trimSuffix(s, suffix string) string {
	if len(s) >= len(suffix) && s[len(s)-len(suffix):] == suffix {
		return s[:len(s)-len(suffix)]
	}
	return s
}
