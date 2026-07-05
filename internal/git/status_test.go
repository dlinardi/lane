package git

import (
	"testing"

	"github.com/dlinardi/lane/internal/git/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetStatus_Clean(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	s, err := GetStatus(repo)
	require.NoError(t, err)
	assert.True(t, s.Clean())
	assert.Empty(t, s.Files)
	assert.Equal(t, "main", s.Branch)

	clean, err := IsClean(repo)
	require.NoError(t, err)
	assert.True(t, clean)
}

func TestGetStatus_Dirty(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	// Untracked file.
	testutil.WriteFile(t, repo, "untracked.txt", "new")
	// Staged new file.
	testutil.WriteFile(t, repo, "staged.txt", "staged")
	testutil.Git(t, repo, "add", "staged.txt")

	s, err := GetStatus(repo)
	require.NoError(t, err)
	assert.False(t, s.Clean())

	byPath := make(map[string]FileStatus)
	for _, f := range s.Files {
		byPath[f.Path] = f
	}

	untracked, ok := byPath["untracked.txt"]
	require.True(t, ok)
	assert.Equal(t, byte('?'), untracked.Staged)
	assert.Equal(t, byte('?'), untracked.Unstaged)

	staged, ok := byPath["staged.txt"]
	require.True(t, ok)
	assert.Equal(t, byte('A'), staged.Staged)

	clean, err := IsClean(repo)
	require.NoError(t, err)
	assert.False(t, clean)
}

func TestParseStatus(t *testing.T) {
	tests := []struct {
		name       string
		out        string
		wantBranch string
		wantAhead  int
		wantBehind int
		wantFiles  []FileStatus
	}{
		{
			name:       "clean tracked branch",
			out:        "## main...origin/main\n",
			wantBranch: "main",
			wantFiles:  []FileStatus{},
		},
		{
			name:       "ahead and behind",
			out:        "## main...origin/main [ahead 2, behind 3]\n M file.go\n",
			wantBranch: "main",
			wantAhead:  2,
			wantBehind: 3,
			wantFiles:  []FileStatus{{Path: "file.go", Staged: ' ', Unstaged: 'M'}},
		},
		{
			name:       "no upstream",
			out:        "## feat/x\n?? new.txt\n",
			wantBranch: "feat/x",
			wantFiles:  []FileStatus{{Path: "new.txt", Staged: '?', Unstaged: '?'}},
		},
		{
			name:       "no commits yet",
			out:        "## No commits yet on main\n?? first.txt\n",
			wantBranch: "main",
			wantFiles:  []FileStatus{{Path: "first.txt", Staged: '?', Unstaged: '?'}},
		},
		{
			name:       "rename keeps new path",
			out:        "## main\nR  old.txt -> new.txt\n",
			wantBranch: "main",
			wantFiles:  []FileStatus{{Path: "new.txt", Staged: 'R', Unstaged: ' '}},
		},
		{
			name:       "empty output",
			out:        "",
			wantBranch: "",
			wantFiles:  []FileStatus{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := parseStatus(tt.out)
			assert.Equal(t, tt.wantBranch, s.Branch)
			assert.Equal(t, tt.wantAhead, s.Ahead)
			assert.Equal(t, tt.wantBehind, s.Behind)
			assert.Equal(t, tt.wantFiles, s.Files)
		})
	}
}
