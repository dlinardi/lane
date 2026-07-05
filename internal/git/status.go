package git

import (
	"strconv"
	"strings"
)

// FileStatus is the porcelain status of a single path in the working tree.
type FileStatus struct {
	// Path is the file path relative to the repository root.
	Path string
	// Staged is the index (staged) status code, e.g. 'M', 'A', 'D', or ' '.
	Staged byte
	// Unstaged is the working-tree status code, e.g. 'M', 'D', '?', or ' '.
	Unstaged byte
}

// Status is a snapshot of a repository's working tree.
type Status struct {
	// Branch is the current branch name, or "" when it cannot be determined
	// (for example, on a detached HEAD).
	Branch string
	// Files lists every path with staged or unstaged changes.
	Files []FileStatus
	// Ahead and Behind count commits relative to the upstream branch, when one
	// is configured.
	Ahead  int
	Behind int
}

// Clean reports whether the working tree has no staged or unstaged changes.
func (s *Status) Clean() bool {
	return len(s.Files) == 0
}

// GetStatus returns the working-tree status for the repository at dir.
func GetStatus(dir string) (*Status, error) {
	// -z would be more robust for exotic paths, but porcelain=v1 with newline
	// separation keeps parsing simple and is sufficient for lane's needs.
	out, err := run(dir, "status", "--porcelain=v1", "--branch")
	if err != nil {
		return nil, err
	}
	return parseStatus(out), nil
}

// IsClean reports whether the working tree at dir has no changes.
func IsClean(dir string) (bool, error) {
	s, err := GetStatus(dir)
	if err != nil {
		return false, err
	}
	return s.Clean(), nil
}

// parseStatus parses "git status --porcelain=v1 --branch" output.
func parseStatus(out string) *Status {
	s := &Status{Files: []FileStatus{}}
	if out == "" {
		return s
	}

	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "## ") {
			parseBranchLine(strings.TrimPrefix(line, "## "), s)
			continue
		}

		// A file line is "XY <path>"; the two status codes plus a space.
		if len(line) < 4 {
			continue
		}
		path := line[3:]
		// For renames/copies the path is "old -> new"; keep the new path.
		if idx := strings.Index(path, " -> "); idx != -1 {
			path = path[idx+len(" -> "):]
		}
		s.Files = append(s.Files, FileStatus{
			Staged:   line[0],
			Unstaged: line[1],
			Path:     path,
		})
	}

	return s
}

// parseBranchLine extracts branch name and ahead/behind counts from the
// porcelain "## " header line.
func parseBranchLine(line string, s *Status) {
	// Forms:
	//   main
	//   main...origin/main
	//   main...origin/main [ahead 1, behind 2]
	//   No commits yet on main
	//   HEAD (no branch)
	if strings.HasPrefix(line, "No commits yet on ") {
		s.Branch = strings.TrimPrefix(line, "No commits yet on ")
		return
	}

	branchPart := line
	if idx := strings.Index(line, " ["); idx != -1 {
		branchPart = line[:idx]
		tracking := line[idx+2 : len(line)-1] // strip " [" and trailing "]"
		parseTracking(tracking, s)
	}

	if idx := strings.Index(branchPart, "..."); idx != -1 {
		branchPart = branchPart[:idx]
	}
	s.Branch = strings.TrimSpace(branchPart)
}

// parseTracking parses the "ahead N, behind M" fragment.
func parseTracking(tracking string, s *Status) {
	for _, part := range strings.Split(tracking, ",") {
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
			s.Ahead = n
		case "behind":
			s.Behind = n
		}
	}
}
