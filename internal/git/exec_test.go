package git

import (
	"testing"

	"github.com/dlinardi/lane/internal/git/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsInstalled(t *testing.T) {
	// git is a prerequisite for running this suite at all.
	assert.True(t, IsInstalled())
}

func TestExecExecutor_Run_Success(t *testing.T) {
	repo := testutil.CreateTempRepo(t)

	out, err := execExecutor{}.Run(repo, "rev-parse", "--is-inside-work-tree")
	require.NoError(t, err)
	assert.Equal(t, "true", out)
}

func TestExecExecutor_Run_Error(t *testing.T) {
	repo := testutil.CreateTempRepo(t)

	_, err := execExecutor{}.Run(repo, "not-a-real-subcommand")
	require.Error(t, err)
	// The error should carry context about which command failed.
	assert.Contains(t, err.Error(), "git not-a-real-subcommand")
}

// fakeExecutor records the last invocation and returns canned output.
type fakeExecutor struct {
	lastDir  string
	lastArgs []string
	out      string
	err      error
}

func (f *fakeExecutor) Run(dir string, args ...string) (string, error) {
	f.lastDir = dir
	f.lastArgs = args
	return f.out, f.err
}

func TestSetExecutor_SwapAndRestore(t *testing.T) {
	fake := &fakeExecutor{out: "hello"}
	restore := SetExecutor(fake)

	out, err := run("/some/dir", "status")
	require.NoError(t, err)
	assert.Equal(t, "hello", out)
	assert.Equal(t, "/some/dir", fake.lastDir)
	assert.Equal(t, []string{"status"}, fake.lastArgs)

	restore()

	// After restore the default executor is back in place.
	_, ok := executor.(execExecutor)
	assert.True(t, ok, "expected default executor after restore")
}
