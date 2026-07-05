// Package git provides thin wrappers around the git command-line tool.
//
// All operations shell out to the git binary rather than using a Go library:
// go-git has incomplete worktree support, and shelling out gives predictable,
// debuggable behavior that matches what a user would run by hand.
package git

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrGitNotInstalled is returned when the git binary cannot be found on PATH.
var ErrGitNotInstalled = errors.New("git is not installed")

// GitExecutor runs git commands. It is an interface so tests can substitute a
// fake implementation, though most tests exercise the real git binary against
// temporary repositories created by internal/git/testutil.
type GitExecutor interface {
	// Run executes "git <args...>" with the working directory set to dir. When
	// dir is empty the current process working directory is used. It returns the
	// trimmed standard output. On failure the error includes git's stderr.
	Run(dir string, args ...string) (string, error)
}

// execExecutor is the default GitExecutor, backed by the git binary.
type execExecutor struct{}

// Run implements GitExecutor using os/exec.
func (execExecutor) Run(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}

	return strings.TrimSpace(stdout.String()), nil
}

// executor is the package-level GitExecutor used by all operations. It is a
// variable so tests may swap in a fake via SetExecutor.
var executor GitExecutor = execExecutor{}

// SetExecutor replaces the package git executor and returns a function that
// restores the previous one. It is intended for tests:
//
//	defer git.SetExecutor(fake)()
func SetExecutor(e GitExecutor) func() {
	prev := executor
	executor = e
	return func() { executor = prev }
}

// run executes a git command through the current package executor.
func run(dir string, args ...string) (string, error) {
	return executor.Run(dir, args...)
}

// IsInstalled reports whether the git binary is available on PATH.
func IsInstalled() bool {
	_, err := exec.LookPath("git")
	return err == nil
}
