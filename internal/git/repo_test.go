package git

import (
	"path/filepath"
	"testing"

	"github.com/dlinardi/lane/internal/git/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsRepo(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	assert.True(t, IsRepo(repo))
	// A subdirectory is still inside the work tree.
	sub := filepath.Join(repo, "nested")
	testutil.WriteFile(t, repo, "nested/keep.txt", "x")
	assert.True(t, IsRepo(sub))

	// A plain temp dir that is not a repo.
	assert.False(t, IsRepo(t.TempDir()))
}

func TestRepoRoot(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	root, err := RepoRoot(repo)
	require.NoError(t, err)

	// git may report a symlink-resolved path (e.g. /private on macOS), so
	// compare the resolved forms.
	wantResolved, err := filepath.EvalSymlinks(repo)
	require.NoError(t, err)
	gotResolved, err := filepath.EvalSymlinks(root)
	require.NoError(t, err)
	assert.Equal(t, wantResolved, gotResolved)
}

func TestRepoRoot_NotARepo(t *testing.T) {
	_, err := RepoRoot(t.TempDir())
	assert.ErrorIs(t, err, ErrNotGitRepo)
}
