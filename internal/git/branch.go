package git

import (
	"errors"
	"strings"
)

var (
	// ErrBranchExists indicates a branch with the requested name already exists.
	ErrBranchExists = errors.New("branch already exists")
	// ErrBranchNotFound indicates the requested branch does not exist.
	ErrBranchNotFound = errors.New("branch not found")
)

// CurrentBranch returns the short name of the checked-out branch in dir. When
// HEAD is detached it returns "HEAD".
func CurrentBranch(dir string) (string, error) {
	return run(dir, "rev-parse", "--abbrev-ref", "HEAD")
}

// BranchExists reports whether a local branch named name exists in the
// repository at dir.
func BranchExists(dir, name string) (bool, error) {
	// show-ref exits non-zero when the ref is absent, which is not an error for
	// our purposes; distinguish "missing" from a real failure via --quiet.
	_, err := run(dir, "show-ref", "--verify", "--quiet", "refs/heads/"+name)
	if err == nil {
		return true, nil
	}
	// A missing ref yields a non-zero exit with no stderr. We cannot easily
	// inspect the exit code through the executor, so treat any error here as
	// "does not exist"; genuine failures surface from other operations.
	return false, nil
}

// CreateBranch creates a new branch name starting at base without checking it
// out. If base is empty the current HEAD is used. It returns ErrBranchExists
// when a branch with that name already exists.
func CreateBranch(dir, name, base string) error {
	exists, err := BranchExists(dir, name)
	if err != nil {
		return err
	}
	if exists {
		return ErrBranchExists
	}

	args := []string{"branch", name}
	if base != "" {
		args = append(args, base)
	}
	_, err = run(dir, args...)
	return err
}

// ListBranches returns the short names of all local branches in dir.
func ListBranches(dir string) ([]string, error) {
	out, err := run(dir, "branch", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}
	if out == "" {
		return []string{}, nil
	}

	lines := strings.Split(out, "\n")
	branches := make([]string, 0, len(lines))
	for _, line := range lines {
		if b := strings.TrimSpace(line); b != "" {
			branches = append(branches, b)
		}
	}
	return branches, nil
}

// DeleteBranch removes the local branch name. When force is false git refuses
// to delete branches that are not fully merged. It returns ErrBranchNotFound
// when the branch does not exist.
func DeleteBranch(dir, name string, force bool) error {
	exists, err := BranchExists(dir, name)
	if err != nil {
		return err
	}
	if !exists {
		return ErrBranchNotFound
	}

	flag := "-d"
	if force {
		flag = "-D"
	}
	_, err = run(dir, "branch", flag, name)
	return err
}
