package git

import (
	"path/filepath"
	"testing"

	"github.com/dlinardi/lane/internal/git/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateWorktree_NewBranch(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	wt := filepath.Join(t.TempDir(), "wt")
	err := CreateWorktree(repo, wt, "feat/lan-4/new", "main")
	require.NoError(t, err)

	assert.DirExists(t, wt)

	// The new branch exists and is checked out in the worktree.
	exists, err := BranchExists(repo, "feat/lan-4/new")
	require.NoError(t, err)
	assert.True(t, exists)

	branch, err := CurrentBranch(wt)
	require.NoError(t, err)
	assert.Equal(t, "feat/lan-4/new", branch)
}

func TestCreateWorktree_ExistingBranch(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")
	testutil.CreateBranch(t, repo, "existing")

	wt := filepath.Join(t.TempDir(), "wt")
	err := CreateWorktree(repo, wt, "existing", "")
	require.NoError(t, err)

	branch, err := CurrentBranch(wt)
	require.NoError(t, err)
	assert.Equal(t, "existing", branch)
}

func TestCreateWorktree_PathExists(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	wt := filepath.Join(t.TempDir(), "wt")
	require.NoError(t, CreateWorktree(repo, wt, "feat/first", "main"))

	// A second add at the same path should surface ErrWorktreeExists.
	err := CreateWorktree(repo, wt, "feat/second", "main")
	assert.ErrorIs(t, err, ErrWorktreeExists)
}

func TestListWorktrees(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	wt := filepath.Join(t.TempDir(), "wt")
	require.NoError(t, CreateWorktree(repo, wt, "feat/listed", "main"))

	worktrees, err := ListWorktrees(repo)
	require.NoError(t, err)
	require.Len(t, worktrees, 2)

	byBranch := make(map[string]Worktree)
	for _, w := range worktrees {
		byBranch[w.Branch] = w
	}

	main, ok := byBranch["main"]
	require.True(t, ok, "main worktree should be listed")
	assert.NotEmpty(t, main.Head)
	assert.False(t, main.Detached)
	assert.False(t, main.Bare)

	added, ok := byBranch["feat/listed"]
	require.True(t, ok, "added worktree should be listed")
	assert.NotEmpty(t, added.Head)

	// Paths resolve to the created locations.
	wantWt, err := filepath.EvalSymlinks(wt)
	require.NoError(t, err)
	gotWt, err := filepath.EvalSymlinks(added.Path)
	require.NoError(t, err)
	assert.Equal(t, wantWt, gotWt)
}

func TestParseWorktreeList(t *testing.T) {
	out := "worktree /home/user/repo\n" +
		"HEAD abc123\n" +
		"branch refs/heads/main\n" +
		"\n" +
		"worktree /home/user/repo--lanes/feat\n" +
		"HEAD def456\n" +
		"branch refs/heads/feat/x\n" +
		"\n" +
		"worktree /home/user/detached\n" +
		"HEAD 789aaa\n" +
		"detached\n"

	got := parseWorktreeList(out)
	require.Len(t, got, 3)

	assert.Equal(t, Worktree{Path: "/home/user/repo", Head: "abc123", Branch: "main"}, got[0])
	assert.Equal(t, Worktree{Path: "/home/user/repo--lanes/feat", Head: "def456", Branch: "feat/x"}, got[1])
	assert.Equal(t, Worktree{Path: "/home/user/detached", Head: "789aaa", Detached: true}, got[2])
}

func TestRemoveWorktree(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	wt := filepath.Join(t.TempDir(), "wt")
	require.NoError(t, CreateWorktree(repo, wt, "feat/remove", "main"))

	err := RemoveWorktree(repo, wt, false)
	require.NoError(t, err)
	assert.NoDirExists(t, wt)

	worktrees, err := ListWorktrees(repo)
	require.NoError(t, err)
	assert.Len(t, worktrees, 1) // only the main worktree remains
}

func TestRemoveWorktree_ForceDirty(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	wt := filepath.Join(t.TempDir(), "wt")
	require.NoError(t, CreateWorktree(repo, wt, "feat/dirty", "main"))

	// Make the worktree dirty with an untracked file.
	testutil.WriteFile(t, wt, "scratch.txt", "uncommitted")

	// Non-force removal refuses to discard changes.
	assert.Error(t, RemoveWorktree(repo, wt, false))

	// Force removal succeeds.
	require.NoError(t, RemoveWorktree(repo, wt, true))
	assert.NoDirExists(t, wt)
}
