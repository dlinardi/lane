package git

import (
	"testing"

	"github.com/dlinardi/lane/internal/git/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCurrentBranch(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	branch, err := CurrentBranch(repo)
	require.NoError(t, err)
	assert.Equal(t, "main", branch)
}

func TestBranchExists(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")
	testutil.CreateBranch(t, repo, "feat/lan-1/thing")

	exists, err := BranchExists(repo, "feat/lan-1/thing")
	require.NoError(t, err)
	assert.True(t, exists)

	exists, err = BranchExists(repo, "does-not-exist")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestCreateBranch(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	err := CreateBranch(repo, "feat/lan-2/new", "main")
	require.NoError(t, err)

	exists, err := BranchExists(repo, "feat/lan-2/new")
	require.NoError(t, err)
	assert.True(t, exists)

	// Current branch is unchanged: CreateBranch does not check out.
	cur, err := CurrentBranch(repo)
	require.NoError(t, err)
	assert.Equal(t, "main", cur)
}

func TestCreateBranch_EmptyBaseUsesHead(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	err := CreateBranch(repo, "feat/lan-3/head", "")
	require.NoError(t, err)

	exists, err := BranchExists(repo, "feat/lan-3/head")
	require.NoError(t, err)
	assert.True(t, exists)
}

func TestCreateBranch_AlreadyExists(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")
	testutil.CreateBranch(t, repo, "dup")

	err := CreateBranch(repo, "dup", "main")
	assert.ErrorIs(t, err, ErrBranchExists)
}

func TestListBranches(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")
	testutil.CreateBranch(t, repo, "feat/a")
	testutil.CreateBranch(t, repo, "feat/b")

	branches, err := ListBranches(repo)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"main", "feat/a", "feat/b"}, branches)
}

func TestDeleteBranch(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")
	testutil.CreateBranch(t, repo, "throwaway")

	err := DeleteBranch(repo, "throwaway", false)
	require.NoError(t, err)

	exists, err := BranchExists(repo, "throwaway")
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestDeleteBranch_NotFound(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	err := DeleteBranch(repo, "ghost", false)
	assert.ErrorIs(t, err, ErrBranchNotFound)
}

func TestDeleteBranch_ForceUnmerged(t *testing.T) {
	repo := testutil.CreateTempRepo(t)
	testutil.CreateCommit(t, repo, "initial")

	// Create a branch and give it a unique commit so it is not fully merged.
	testutil.Git(t, repo, "checkout", "-b", "unmerged")
	testutil.CreateCommit(t, repo, "unmerged work")
	testutil.Git(t, repo, "checkout", "main")

	// Non-force delete of an unmerged branch fails.
	err := DeleteBranch(repo, "unmerged", false)
	assert.Error(t, err)

	// Force delete succeeds.
	err = DeleteBranch(repo, "unmerged", true)
	require.NoError(t, err)

	exists, err := BranchExists(repo, "unmerged")
	require.NoError(t, err)
	assert.False(t, exists)
}
