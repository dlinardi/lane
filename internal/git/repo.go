package git

import "errors"

// ErrNotGitRepo indicates the given directory is not inside a git repository.
var ErrNotGitRepo = errors.New("not a git repository")

// IsRepo reports whether dir is inside a git working tree.
func IsRepo(dir string) bool {
	out, err := run(dir, "rev-parse", "--is-inside-work-tree")
	return err == nil && out == "true"
}

// RepoRoot returns the absolute path to the top level of the working tree that
// contains dir. It returns ErrNotGitRepo when dir is not inside a repository.
func RepoRoot(dir string) (string, error) {
	out, err := run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", ErrNotGitRepo
	}
	return out, nil
}
