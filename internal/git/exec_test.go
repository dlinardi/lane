package git

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
)

func TestCommandExecutor_Run_Success(t *testing.T) {
	e := NewCommandExecutor("")

	out, err := e.Run(context.Background(), "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(out, "git version") {
		t.Errorf("expected output to start with %q, got %q", "git version", out)
	}
}

func TestCommandExecutor_Run_TrimsTrailingNewline(t *testing.T) {
	e := NewCommandExecutor("")

	out, err := e.Run(context.Background(), "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.HasSuffix(out, "\n") {
		t.Errorf("expected trailing newline to be trimmed, got %q", out)
	}
}

func TestCommandExecutor_RunInDir(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandExecutor("")

	if _, err := e.RunInDir(context.Background(), dir, "init"); err != nil {
		t.Fatalf("git init failed: %v", err)
	}

	out, err := e.RunInDir(context.Background(), dir, "rev-parse", "--is-inside-work-tree")
	if err != nil {
		t.Fatalf("rev-parse failed: %v", err)
	}
	if out != "true" {
		t.Errorf("expected %q, got %q", "true", out)
	}
}

func TestCommandExecutor_DefaultDirUsed(t *testing.T) {
	dir := t.TempDir()

	init := NewCommandExecutor(dir)
	if _, err := init.Run(context.Background(), "init"); err != nil {
		t.Fatalf("git init failed: %v", err)
	}

	// A CommandExecutor bound to dir should run there without RunInDir.
	e := NewCommandExecutor(dir)
	out, err := e.Run(context.Background(), "rev-parse", "--is-inside-work-tree")
	if err != nil {
		t.Fatalf("rev-parse failed: %v", err)
	}
	if out != "true" {
		t.Errorf("expected %q, got %q", "true", out)
	}
}

func TestCommandExecutor_Run_GitError(t *testing.T) {
	dir := t.TempDir()
	e := NewCommandExecutor(dir)

	// Not a git repository, so this should fail with a non-zero exit code.
	_, err := e.Run(context.Background(), "rev-parse", "--git-dir")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var gitErr *GitError
	if !errors.As(err, &gitErr) {
		t.Fatalf("expected *GitError, got %T: %v", err, err)
	}
	if gitErr.ExitCode == 0 {
		t.Errorf("expected non-zero exit code, got %d", gitErr.ExitCode)
	}
	if gitErr.Stderr == "" {
		t.Error("expected stderr to be captured")
	}
	if !strings.Contains(gitErr.Error(), "git rev-parse --git-dir") {
		t.Errorf("expected error message to include the command, got %q", gitErr.Error())
	}
}

func TestCommandExecutor_Run_GitNotInstalled(t *testing.T) {
	e := &CommandExecutor{Path: "lane-nonexistent-git-binary-xyz"}

	_, err := e.Run(context.Background(), "version")
	if !errors.Is(err, ErrGitNotInstalled) {
		t.Fatalf("expected ErrGitNotInstalled, got %v", err)
	}
}

func TestCommandExecutor_NilContext(t *testing.T) {
	e := NewCommandExecutor("")

	// A nil context must not panic; it should behave like context.Background.
	//nolint:staticcheck // intentionally passing nil to verify the guard
	out, err := e.Run(nil, "version")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(out, "git version") {
		t.Errorf("expected git version output, got %q", out)
	}
}

func TestCommandExecutor_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	e := NewCommandExecutor("")
	_, err := e.Run(ctx, "version")
	if err == nil {
		t.Fatal("expected error from cancelled context, got nil")
	}
}

func TestGitError_Unwrap(t *testing.T) {
	underlying := &exec.ExitError{}
	gitErr := &GitError{Args: []string{"status"}, err: underlying}

	if !errors.Is(gitErr, underlying) {
		t.Error("expected errors.Is to find the wrapped error")
	}
}

func TestGitError_Error_NoStderr(t *testing.T) {
	gitErr := &GitError{Args: []string{"status"}, err: errors.New("boom")}
	got := gitErr.Error()
	if got != "git status: boom" {
		t.Errorf("expected %q, got %q", "git status: boom", got)
	}
}
