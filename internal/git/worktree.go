package git

import (
	"errors"
	"strings"
)

// ErrWorktreeExists indicates a worktree already exists at the target path.
var ErrWorktreeExists = errors.New("worktree already exists")

// Worktree describes a single git worktree as reported by
// "git worktree list --porcelain".
type Worktree struct {
	// Path is the absolute filesystem path of the worktree.
	Path string
	// Branch is the short branch name checked out in the worktree, or "" when
	// the worktree has a detached HEAD or is bare.
	Branch string
	// Head is the commit SHA the worktree points at, or "" for a bare repo.
	Head string
	// Detached reports whether the worktree has a detached HEAD.
	Detached bool
	// Bare reports whether this entry is the bare repository itself.
	Bare bool
}

// CreateWorktree adds a worktree at path checked out to branch. When branch
// already exists the existing branch is checked out and base is ignored;
// otherwise a new branch is created from base (or from HEAD when base is
// empty). It returns ErrWorktreeExists when git reports the path is already
// registered.
func CreateWorktree(repoDir, path, branch, base string) error {
	exists, err := BranchExists(repoDir, branch)
	if err != nil {
		return err
	}

	var args []string
	if exists {
		// Attach the existing branch to the new worktree.
		args = []string{"worktree", "add", path, branch}
	} else {
		// Create a new branch for the worktree.
		args = []string{"worktree", "add", "-b", branch, path}
		if base != "" {
			args = append(args, base)
		}
	}

	if _, err := run(repoDir, args...); err != nil {
		if strings.Contains(err.Error(), "already exists") {
			return ErrWorktreeExists
		}
		return err
	}
	return nil
}

// ListWorktrees returns all worktrees registered for the repository at repoDir.
func ListWorktrees(repoDir string) ([]Worktree, error) {
	out, err := run(repoDir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseWorktreeList(out), nil
}

// parseWorktreeList parses the output of "git worktree list --porcelain".
// Records are separated by blank lines; each attribute is on its own line.
func parseWorktreeList(out string) []Worktree {
	var worktrees []Worktree
	var cur *Worktree

	flush := func() {
		if cur != nil {
			worktrees = append(worktrees, *cur)
			cur = nil
		}
	}

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			flush()
			continue
		}

		key, value, _ := strings.Cut(line, " ")
		switch key {
		case "worktree":
			flush()
			cur = &Worktree{Path: value}
		case "HEAD":
			if cur != nil {
				cur.Head = value
			}
		case "branch":
			if cur != nil {
				cur.Branch = strings.TrimPrefix(value, "refs/heads/")
			}
		case "detached":
			if cur != nil {
				cur.Detached = true
			}
		case "bare":
			if cur != nil {
				cur.Bare = true
			}
		}
	}
	flush()

	return worktrees
}

// RemoveWorktree removes the worktree at path from the repository at repoDir.
// When force is true git removes the worktree even if it contains modified or
// untracked files.
func RemoveWorktree(repoDir, path string, force bool) error {
	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, path)

	_, err := run(repoDir, args...)
	return err
}
