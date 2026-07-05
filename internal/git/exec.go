// Package git provides thin wrappers around the git command-line tool.
//
// Following the project decision recorded in CLAUDE.md, lane shells out to the
// git binary via os/exec rather than using a git library. All git invocations
// go through a GitExecutor so that higher-level packages can be tested against a
// fake implementation instead of a real repository.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// ErrGitNotInstalled indicates the git executable could not be located in PATH.
var ErrGitNotInstalled = errors.New("git executable not found in PATH")

// GitExecutor runs git commands and returns their standard output.
//
// The interface exists purely for testability: production code depends on
// GitExecutor, while tests can substitute FakeExecutor.
type GitExecutor interface {
	// Run executes `git <args...>` in the executor's default working
	// directory and returns trimmed standard output.
	Run(ctx context.Context, args ...string) (string, error)

	// RunInDir executes `git <args...>` with the working directory set to
	// dir. An empty dir uses the current process directory.
	RunInDir(ctx context.Context, dir string, args ...string) (string, error)
}

// GitError describes a failed git invocation. It captures enough context to
// produce an actionable message and to let callers inspect the exit code.
type GitError struct {
	// Args are the git arguments that were run (excluding the binary name).
	Args []string
	// Dir is the working directory the command ran in ("" for the current dir).
	Dir string
	// ExitCode is the process exit code, or -1 if the process failed to start.
	ExitCode int
	// Stderr is the trimmed standard error output.
	Stderr string
	// err is the underlying error returned by os/exec.
	err error
}

// Error implements the error interface.
func (e *GitError) Error() string {
	cmd := "git " + strings.Join(e.Args, " ")
	if e.Stderr != "" {
		return fmt.Sprintf("%s: %s", cmd, e.Stderr)
	}
	return fmt.Sprintf("%s: %v", cmd, e.err)
}

// Unwrap exposes the underlying os/exec error for errors.Is / errors.As.
func (e *GitError) Unwrap() error { return e.err }

// CommandExecutor is the default GitExecutor. It runs the real git binary.
type CommandExecutor struct {
	// Path is the git binary to invoke. Defaults to "git" when empty.
	Path string
	// Dir is the default working directory. Empty uses the current directory.
	Dir string
	// Env, when non-nil, replaces the process environment for git commands.
	Env []string
}

// Compile-time assertion that CommandExecutor satisfies GitExecutor.
var _ GitExecutor = (*CommandExecutor)(nil)

// NewCommandExecutor returns a CommandExecutor that runs git in dir. Passing an
// empty dir uses the caller's current working directory.
func NewCommandExecutor(dir string) *CommandExecutor {
	return &CommandExecutor{Path: "git", Dir: dir}
}

// Run implements GitExecutor.
func (e *CommandExecutor) Run(ctx context.Context, args ...string) (string, error) {
	return e.RunInDir(ctx, e.Dir, args...)
}

// RunInDir implements GitExecutor.
func (e *CommandExecutor) RunInDir(ctx context.Context, dir string, args ...string) (string, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	path := e.Path
	if path == "" {
		path = "git"
	}

	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = dir
	if e.Env != nil {
		cmd.Env = e.Env
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	out := strings.TrimRight(stdout.String(), "\n")
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return out, ErrGitNotInstalled
		}
		gitErr := &GitError{
			Args:     args,
			Dir:      dir,
			ExitCode: -1,
			Stderr:   strings.TrimSpace(stderr.String()),
			err:      err,
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			gitErr.ExitCode = exitErr.ExitCode()
		}
		return out, gitErr
	}

	return out, nil
}
